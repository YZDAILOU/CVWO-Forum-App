package httputil

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
)

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Write JSON response: %v", err)
	}
}

func WriteInvalidBody(w http.ResponseWriter, err error) {
	var limitErr *http.MaxBytesError

	if errors.As(err, &limitErr) {
		WriteJSON(w, http.StatusRequestEntityTooLarge, map[string]string{
			"error": "Request body is too large",
		})
		return
	}

	WriteJSON(w, http.StatusBadRequest, map[string]string{
		"error": "Request body contains invalid JSON or unexpected fields",
	})
}

func WriteInvalidCredentials(w http.ResponseWriter) {
	WriteJSON(w, http.StatusUnauthorized, map[string]string{
		"error": "Invalid username or password",
	})
}

func WriteUnauthorized(w http.ResponseWriter) {
	WriteJSON(w, http.StatusUnauthorized, map[string]string{
		"error": "Authentication required",
	})
}

func WriteTopicError(w http.ResponseWriter, err error) {
	status, message := http.StatusInternalServerError, "Could not complete topic operation"
	switch {
	case errors.Is(err, models.ErrTopicNotFound):
		status, message = http.StatusNotFound, "Topic not found"
	case errors.Is(err, models.ErrTopicForbidden):
		status, message = http.StatusForbidden, "Only the topic creator may edit or delete this topic"
	case errors.Is(err, models.ErrTopicHasPosts):
		status, message = http.StatusConflict, "Topic contains active posts and cannot be deleted"
	case errors.Is(err, models.ErrTopicNameTaken):
		status, message = http.StatusConflict, "An active topic already uses that name"
	case errors.Is(err, models.ErrTopicCreatorUnavailable):
		status, message = http.StatusUnauthorized, "Account unavailable; log in with an existing account"
	default:
		log.Printf("Topic operation failed: %v", err)
	}
	WriteJSON(w, status, map[string]string{"error": message})
}

func WritePostError(w http.ResponseWriter, err error) {
	status, message := http.StatusInternalServerError, "Could not complete post operation"
	switch {
	case errors.Is(err, models.ErrPostNotFound):
		status, message = http.StatusNotFound, "Post not found"
	case errors.Is(err, models.ErrPostForbidden):
		status, message = http.StatusForbidden, "Only the post creator may edit or delete this post"
	case errors.Is(err, models.ErrPostTitleTaken):
		status, message = http.StatusConflict, "An active post already uses that name"
	case errors.Is(err, models.ErrPostCreatorUnavailable):
		status, message = http.StatusUnauthorized, "Account unavailable; log in with an existing account"
	default:
		log.Printf("Post operation failed: %v", err)
	}
	WriteJSON(w, status, map[string]string{"error": message})
}

func WriteCommentError(w http.ResponseWriter, err error) {
	status, message := http.StatusInternalServerError, "Could not complete comment operation"
	switch {
	case errors.Is(err, models.ErrCommentNotFound):
		status, message = http.StatusNotFound, "Comment not found"
	case errors.Is(err, models.ErrCommentForbidden):
		status, message = http.StatusForbidden, "Only the comment creator may edit or delete this comment"
	default:
		log.Printf("Comment operation failed: %v", err)
	}
	WriteJSON(w, status, map[string]string{"error": message})
}
