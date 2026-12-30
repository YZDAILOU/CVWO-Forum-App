package models

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Comment struct {
	ID        string    `json:"id"`
	PostID    string    `json:"post_id"`
	AuthorID  string    `json:"author_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CommentModel struct {
	DB *pgxpool.Pool
}

var ErrCommentUnavailable = errors.New("comment does not exist or is deleted")
var ErrCommentAuthorUnavailable = errors.New("comment author no longer exists")
var ErrCommentNotFound = errors.New("comment not found")
var ErrCommentForbidden = errors.New("only the comment creator may perform this action")
var ErrCommentTitleTaken = errors.New("an active comment already uses that title")
var ErrCommentCreatorUnavailable = errors.New("comment creator account no longer exists")

// Create comment function
func (model *CommentModel) Create(ctx context.Context, postID, authorID, content string) (Comment, error) {
	//check if post exist first, if not return error
	var postExists bool
	err := model.DB.QueryRow(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM public.posts
            WHERE id = $1 AND deleted_at IS NULL
        )
    `, postID).Scan(&postExists)

	if err != nil {
		return Comment{}, err
	}
	if !postExists {
		return Comment{}, ErrCommentUnavailable
	}

	//if post exists, insert comment into comments table
	var comment Comment
	err = model.DB.QueryRow(ctx, `
        WITH active_post AS (
            SELECT id
            FROM public.posts
            WHERE id = $1 AND deleted_at IS NULL
            FOR SHARE
        )
        INSERT INTO public.comments (post_id, author_id, content)
        SELECT id, $2, $3
        FROM active_post
        RETURNING id::text, post_id::text, author_id::text,
                  content, created_at, updated_at
    `, postID, authorID, content).Scan(
		&comment.ID,
		&comment.PostID,
		&comment.AuthorID,
		&comment.Content,
		&comment.CreatedAt,
		&comment.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return Comment{}, ErrCommentUnavailable
	}

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" &&
			pgErr.ConstraintName == "posts_author_id_fkey" {
			return Comment{}, ErrCommentAuthorUnavailable
		}
		return Comment{}, err
	}
	return comment, nil
}

// List all comments belonging to a specific post
func (model *CommentModel) ListPostComments(ctx context.Context, postID string) ([]Comment, error) {
	rows, err := model.DB.Query(ctx, `
        SELECT id::text, post_id::text, author_id::text, content, created_at, updated_at
        FROM public.comments
        WHERE post_id = $1 AND deleted_at IS NULL
        ORDER BY created_at DESC, id DESC
    `, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	//Create comment array to store all comments
	comments := make([]Comment, 0)
	//looping all the rows, and append them into the comments array
	for rows.Next() {
		var comment Comment
		err := rows.Scan(&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content, &comment.CreatedAt, &comment.UpdatedAt)

		if err != nil {
			return nil, err
		}

		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return comments, nil
}

// update comment
func (model *CommentModel) Update(ctx context.Context, id, userID, content string) (Comment, error) {
	var authorID string
	//check if the comment even exists and get the author ID
	err := model.DB.QueryRow(ctx, `
        SELECT author_id::text
        FROM public.comments
        WHERE id = $1 AND deleted_at IS NULL
    `, id).Scan(&authorID)

	if errors.Is(err, pgx.ErrNoRows) {
		return Comment{}, ErrCommentNotFound
	}
	if err != nil {
		return Comment{}, err
	}

	//Reject users who do not own the comment.
	if authorID != userID {
		return Comment{}, ErrCommentForbidden
	}

	var comment Comment
	//Update the comment in the database and return the updated comment.
	err = model.DB.QueryRow(ctx, `
        UPDATE public.comments
        SET content = $2
        WHERE id = $1
          AND author_id = $3
          AND deleted_at IS NULL
        RETURNING id::text, post_id::text, author_id::text, content, created_at, updated_at
    `, id, content, userID).Scan(&comment.ID, &comment.PostID, &comment.AuthorID, &comment.Content, &comment.CreatedAt, &comment.UpdatedAt)

	if err != nil {
		return Comment{}, err
	}

	return comment, nil
}

// Delete comment in the database
func (model *CommentModel) Delete(ctx context.Context, id, userID string) (Comment, error) {

	var authorID string
	//check if the comment even exists and get the author ID
	err := model.DB.QueryRow(ctx, `
        SELECT author_id::text
        FROM public.comments
        WHERE id = $1 AND deleted_at IS NULL
    `, id).Scan(&authorID)

	if errors.Is(err, pgx.ErrNoRows) {
		return Comment{}, ErrCommentNotFound
	}

	if err != nil {
		return Comment{}, err
	}

	//Reject users who do not own the comment.
	if authorID != userID {
		return Comment{}, ErrCommentForbidden
	}

	// Soft-delete the comment and record the user and reason.
	result, err := model.DB.Exec(ctx, `
        UPDATE public.comments
        SET deleted_at = now(),
            deleted_by = $2
        WHERE id = $1
          AND deleted_at IS NULL
    `, id, userID)

	if err != nil {
		return Comment{}, err
	}

	// Another request might already have deleted the post.
	if result.RowsAffected() == 0 {
		return Comment{}, ErrPostNotFound
	}

	return Comment{}, nil
}
