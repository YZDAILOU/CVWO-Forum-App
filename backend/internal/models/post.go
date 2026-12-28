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
