package models

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Topic struct {
	ID          string    `json:"id"`
	CreatedBy   string    `json:"created_by"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type TopicModel struct {
	DB *pgxpool.Pool
}

var ErrTopicNotFound = errors.New("topic not found")
var ErrTopicForbidden = errors.New("only the topic creator may perform this action")
var ErrTopicHasPosts = errors.New("topic contains active posts")
var ErrTopicNameTaken = errors.New("an active topic already uses that name")
var ErrTopicCreatorUnavailable = errors.New("topic creator account no longer exists")

// Create new topic in the database and return the created topic.
func (model *TopicModel) Create(ctx context.Context, creatorID, name, description string) (Topic, error) {
	var topic Topic

	err := model.DB.QueryRow(ctx, `
        INSERT INTO public.topics (created_by, name, description)
        VALUES ($1, $2, $3)
        RETURNING id::text, created_by::text, name, description, created_at, updated_at
    `, creatorID, name, description).Scan(&topic.ID, &topic.CreatedBy, &topic.Name, &topic.Description, &topic.CreatedAt, &topic.UpdatedAt)

	if err != nil {
		return Topic{}, err
	}

	return topic, nil
}

// List all topics in the database with pagination, returns array of topics
func (model *TopicModel) List(ctx context.Context) ([]Topic, error) {
	rows, err := model.DB.Query(ctx, `
        SELECT id::text, created_by::text, name, description, created_at, updated_at
        FROM public.topics
        WHERE deleted_at IS NULL
        ORDER BY created_at DESC, id DESC
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	//Create topic array to store all topic
	topics := make([]Topic, 0)
	//looping all the rows, and append them into the topics array
	for rows.Next() {
		var topic Topic
		err := rows.Scan(&topic.ID, &topic.CreatedBy, &topic.Name,
			&topic.Description, &topic.CreatedAt, &topic.UpdatedAt)

		if err != nil {
			return nil, err
		}

		topics = append(topics, topic)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return topics, nil
}

// List all topics in the database with pagination, returns array of topics
func (model *TopicModel) Get(ctx context.Context, id string) (Topic, error) {
	var topic Topic
	err := model.DB.QueryRow(ctx, `
        SELECT id::text, created_by::text, name, description, created_at, updated_at
        FROM public.topics
        WHERE deleted_at IS NULL AND id = $1
    `, id).Scan(&topic.ID, &topic.CreatedBy, &topic.Name,
		&topic.Description, &topic.CreatedAt, &topic.UpdatedAt)

	if err != nil {
		return Topic{}, err
	}

	return topic, nil
}

// Update topic in the database and return the updated topic.
func (model *TopicModel) Update(ctx context.Context, id, userID, name, description string) (Topic, error) {
	var creatorID string
	//check if the topic even exists and get the creator ID
	err := model.DB.QueryRow(ctx, `
        SELECT created_by::text
        FROM public.topics
        WHERE id = $1 AND deleted_at IS NULL
    `, id).Scan(&creatorID)

	if errors.Is(err, pgx.ErrNoRows) {
		return Topic{}, ErrTopicNotFound
	}
	if err != nil {
		return Topic{}, err
	}

	//Reject users who do not own the topic.
	if creatorID != userID {
		return Topic{}, ErrTopicForbidden
	}

	var topic Topic
	//Update the topic in the database and return the updated topic.
	err = model.DB.QueryRow(ctx, `
        UPDATE public.topics
        SET name = $2, description = $3
        WHERE id = $1
          AND created_by = $4
          AND deleted_at IS NULL
        RETURNING id::text, created_by::text, name, description,
                  created_at, updated_at
    `, id, name, description, userID).Scan(&topic.ID, &topic.CreatedBy, &topic.Name,
		&topic.Description, &topic.CreatedAt, &topic.UpdatedAt)

	if err != nil {
		return Topic{}, err
	}

	return topic, nil
}

// Delete topic in the database
func (model *TopicModel) Delete(ctx context.Context, id, userID string) error {

	// Check whether the topic exists.
	var topicID string

	err := model.DB.QueryRow(ctx, `
        SELECT id::text
        FROM public.topics
        WHERE id = $1
          AND deleted_at IS NULL
    `, id).Scan(&topicID)

	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTopicNotFound
	}
	if err != nil {
		return err
	}

	// Check whether the topic contains active posts.
	var hasPosts bool

	err = model.DB.QueryRow(ctx, `
        SELECT EXISTS (
            SELECT 1
            FROM public.posts
            WHERE topic_id = $1
              AND deleted_at IS NULL
        )
    `, id).Scan(&hasPosts)

	if err != nil {
		return err
	}
	if hasPosts {
		return ErrTopicHasPosts
	}

	// Soft-delete the topic and record the user and reason.
	result, err := model.DB.Exec(ctx, `
        UPDATE public.topics
        SET deleted_at = now(),
            deleted_by = $2
        WHERE id = $1
          AND deleted_at IS NULL
    `, id, userID)

	if err != nil {
		return err
	}

	// Another request might already have deleted the topic.
	if result.RowsAffected() == 0 {
		return ErrTopicNotFound
	}

	return nil
}
