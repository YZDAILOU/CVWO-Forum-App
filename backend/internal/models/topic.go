package models

import (
    "context"
    "errors"
    "time"
    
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

//Create new topic in the database and return the created topic.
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

//List all topics in the database with pagination, returns array of topics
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

//List all topics in the database with pagination, returns array of topics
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