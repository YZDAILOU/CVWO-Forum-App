package models

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Post struct {
	ID        string    `json:"id"`
	TopicID   string    `json:"topic_id"`
	AuthorID  string    `json:"author_id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PostModel struct {
	DB *pgxpool.Pool
}

var ErrPostUnavailable = errors.New("post does not exist or is deleted")
var ErrPostAuthorUnavailable = errors.New("post author no longer exists")
var ErrPostNotFound = errors.New("post not found")
var ErrPostForbidden = errors.New("only the post creator may perform this action")
var ErrPostTitleTaken = errors.New("an active post already uses that title")
var ErrPostCreatorUnavailable = errors.New("post creator account no longer exists")

// Create post function
func (model *PostModel) Create(ctx context.Context, topicID, authorID, title, content string) (Post, error) {
	//check if topic exist first, if not return error
	var topicExists bool
	err := model.DB.QueryRow(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM public.topics
            WHERE id = $1 AND deleted_at IS NULL
        )
    `, topicID).Scan(&topicExists)

	if err != nil {
		return Post{}, err
	}
	if !topicExists {
		return Post{}, ErrPostUnavailable
	}

	//if topic exists, insert post into posts table
	var post Post
	err = model.DB.QueryRow(ctx, `
        WITH active_topic AS (
            SELECT id
            FROM public.topics
            WHERE id = $1 AND deleted_at IS NULL
            FOR SHARE
        )
        INSERT INTO public.posts (topic_id, author_id, title, content)
        SELECT id, $2, $3, $4
        FROM active_topic
        RETURNING id::text, topic_id::text, author_id::text,
                  title, content, created_at, updated_at
    `, topicID, authorID, title, content).Scan(
		&post.ID,
		&post.TopicID,
		&post.AuthorID,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
		&post.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return Post{}, ErrPostUnavailable
	}

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" &&
			pgErr.ConstraintName == "posts_author_id_fkey" {
			return Post{}, ErrPostAuthorUnavailable
		}
		return Post{}, err
	}
	return post, nil
}

// List all posts in the database with pagination, returns array of posts
func (model *PostModel) List(ctx context.Context) ([]Post, error) {
	rows, err := model.DB.Query(ctx, `
        SELECT id::text, topic_id::text, author_id::text, title, content, created_at, updated_at
        FROM public.posts
        WHERE deleted_at IS NULL
        ORDER BY created_at DESC, id DESC
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	//Create post array to store all posts
	posts := make([]Post, 0)
	//looping all the rows, and append them into the posts array
	for rows.Next() {
		var post Post
		err := rows.Scan(&post.ID, &post.TopicID, &post.AuthorID, &post.Title, &post.Content, &post.CreatedAt, &post.UpdatedAt)

		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return posts, nil
}

// Get specific post by ID from URL path parameter.
func (model *PostModel) Get(ctx context.Context, id string) (Post, error) {
	var post Post
	err := model.DB.QueryRow(ctx, `
        SELECT id::text, topic_id::text, author_id::text, title, content, created_at, updated_at
        FROM public.posts
        WHERE deleted_at IS NULL AND id = $1
    `, id).Scan(&post.ID, &post.TopicID, &post.AuthorID, &post.Title, &post.Content, &post.CreatedAt, &post.UpdatedAt)

	if err != nil {
		return Post{}, err
	}

	return post, nil
}

// update post
func (model *PostModel) Update(ctx context.Context, id, userID, title, content string) (Post, error) {
	var authorID string
	//check if the post even exists and get the author ID
	err := model.DB.QueryRow(ctx, `
        SELECT author_id::text
        FROM public.posts
        WHERE id = $1 AND deleted_at IS NULL
    `, id).Scan(&authorID)

	if errors.Is(err, pgx.ErrNoRows) {
		return Post{}, ErrPostNotFound
	}
	if err != nil {
		return Post{}, err
	}

	//Reject users who do not own the post.
	if authorID != userID {
		return Post{}, ErrPostForbidden
	}

	var post Post
	//Update the post in the database and return the updated post.
	err = model.DB.QueryRow(ctx, `
        UPDATE public.posts
        SET title = $2, content = $3
        WHERE id = $1
          AND author_id = $4
          AND deleted_at IS NULL
        RETURNING id::text, author_id::text, title, content,
                  created_at, updated_at
    `, id, title, content, userID).Scan(&post.ID, &post.AuthorID, &post.Title, &post.Content,
		&post.CreatedAt, &post.UpdatedAt)

	if err != nil {
		return Post{}, err
	}

	return post, nil
}

// Delete post in the database
func (model *PostModel) Delete(ctx context.Context, id, userID string) error {

	// Check whether the post exists.
	var postID string

	err := model.DB.QueryRow(ctx, `
        SELECT id::text
        FROM public.posts
        WHERE id = $1
          AND deleted_at IS NULL
    `, id).Scan(&postID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrPostNotFound
	}
	if err != nil {
		return err
	}

	// Soft-delete the post and record the user and reason.
	result, err := model.DB.Exec(ctx, `
        UPDATE public.posts
        SET deleted_at = now(),
            deleted_by = $2
        WHERE id = $1
          AND deleted_at IS NULL
    `, id, userID)

	if err != nil {
		return err
	}

	// Another request might already have deleted the post.
	if result.RowsAffected() == 0 {
		return ErrPostNotFound
	}

	return nil
}
