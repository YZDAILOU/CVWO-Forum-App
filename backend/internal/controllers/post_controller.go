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

// Retrieve all posts from DB
func (controller *PostController) List(res http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	posts, err := controller.Posts.List(ctx)
	if err != nil {
		httputil.WritePostError(res, err)
		return
	}

	httputil.WriteJSON(res, http.StatusOK, map[string]any{
		"posts": posts,
	})
}

// Get specific post by ID from URL path parameter.
func (controller *PostController) Get(res http.ResponseWriter, req *http.Request) {
	//Extract post ID from URL path parameter and validate it with pathID function.
	id, ok := pathID(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	post, err := controller.Posts.Get(ctx, id)
	if err != nil {
		httputil.WritePostError(res, err)
		return
	}

	httputil.WriteJSON(res, http.StatusOK, map[string]any{"post": post})
}

// update post
func (controller *PostController) Update(res http.ResponseWriter, req *http.Request) {
	//authenticate user
	userID, ok := authChecker(res, req)
	if !ok {
		return
	}
	//retrieve post ID from URL path parameter
	id, ok := pathID(res, req)
	if !ok {
		return
	}
	//read and validate input from request body
	input, ok := postInputReader(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	post, err := controller.Posts.Update(ctx, id, userID, input.Title, input.Content)
	if err != nil {
		httputil.WritePostError(res, err)
		return
	}
	httputil.WriteJSON(res, http.StatusOK, map[string]any{"post": post})
}

// Delete controller handles the deletion of a post by its ID. It checks for user authentication, retrieves the post ID from the URL path parameter, and calls the Delete method of the PostModel to perform the deletion.
func (controller *PostController) Delete(res http.ResponseWriter, req *http.Request) {
	userID, ok := authChecker(res, req)
	if !ok {
		return
	}
	//retrieve the ID of the post to be deleted from URL path parameter.
	postID, ok := pathID(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	if err := controller.Posts.Delete(ctx, postID, userID); err != nil {
		httputil.WritePostError(res, err)
		return
	}
	httputil.WriteJSON(res, http.StatusNoContent, nil)
}
