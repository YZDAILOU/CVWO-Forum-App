package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/httputil"
	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
)

type PostController struct {
	Posts *models.PostModel
}

type postInput struct {
	Title   string
	Content string
	TopicID string
}

// Create new post.
func (controller *PostController) CreatePost(res http.ResponseWriter, req *http.Request) {
	// Authenticate user and get the userID and read input from request body.
	userID, ok := authChecker(res, req)
	if !ok {
		return
	}
	input, ok := postInputReader(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	// Call the CreatePost method of the PostModel to create a new post in the database.
	post, err := controller.Posts.Create(ctx, input.TopicID, userID, input.Title, input.Content)
	if err != nil {
		httputil.WritePostError(res, err)
		return
	}
	httputil.WriteJSON(res, http.StatusCreated, map[string]any{"post": post})
}
