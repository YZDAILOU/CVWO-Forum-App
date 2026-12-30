package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/httputil"
	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
)

type CommentController struct {
	Comments *models.CommentModel
}

type commentInput struct {
	Content string
	PostID  string
}

// Create new comment.
func (controller *CommentController) CreateComment(res http.ResponseWriter, req *http.Request) {
	// Authenticate user and get the userID and read input from request body. UserID is used as the authorID for the comment.
	userID, ok := authChecker(res, req)
	if !ok {
		return
	}
	input, ok := commentInputReader(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	// Call the CreateComment method of the CommentModel to create a new comment in the database.
	comment, err := controller.Comments.Create(ctx, input.PostID, userID, input.Content)
	if err != nil {
		httputil.WriteCommentError(res, err)
		return
	}
	httputil.WriteJSON(res, http.StatusCreated, map[string]any{"comment": comment})
}

// Retrieve all comments belonging to a specific post from DB via path URL parameter.
func (controller *CommentController) ListPostComments(res http.ResponseWriter, req *http.Request) {
	//Extract post ID from URL path parameter.
	postID, ok := pathID(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	comments, err := controller.Comments.ListPostComments(ctx, postID)
	if err != nil {
		httputil.WriteCommentError(res, err)
		return
	}

	httputil.WriteJSON(res, http.StatusOK, map[string]any{
		"comments": comments,
	})
}

// update comment
func (controller *CommentController) UpdateComment(res http.ResponseWriter, req *http.Request) {
	//authenticate user
	userID, ok := authChecker(res, req)
	if !ok {
		return
	}
	//retrieve comment ID from URL path parameter
	id, ok := pathID(res, req)
	if !ok {
		return
	}
	//read and validate input from request body
	input, ok := commentInputReader(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	comment, err := controller.Comments.Update(ctx, id, userID, input.Content)
	if err != nil {
		httputil.WriteCommentError(res, err)
		return
	}
	httputil.WriteJSON(res, http.StatusOK, map[string]any{"comment": comment})
}

// delete comment
func (controller *CommentController) DeleteComment(res http.ResponseWriter, req *http.Request) {
	userID, ok := authChecker(res, req)
	if !ok {
		return
	}
	//retrieve the ID of the comment to be deleted from URL path parameter.
	commentID, ok := pathID(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	comment, err := controller.Comments.Delete(ctx, commentID, userID)
	if err != nil {
		httputil.WriteCommentError(res, err)
		return
	}
	httputil.WriteJSON(res, http.StatusNoContent, map[string]any{"comment": comment})
}
