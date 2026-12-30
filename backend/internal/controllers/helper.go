package controllers

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/httputil"
	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/middleware"
	"github.com/jackc/pgx/v5/pgtype"
)

// ============================Helper Function=========================
func pathID(res http.ResponseWriter, req *http.Request) (string, bool) {
	id := req.PathValue("id")
	var value pgtype.UUID
	if err := value.Scan(id); err != nil || !value.Valid {
		httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
			"error": "Topic ID must be a valid UUID",
		})
		return "", false
	}
	return id, true
}

// JWT checker, Authenticate user creating topic.
func authChecker(w http.ResponseWriter, r *http.Request) (string, bool) {
	id, ok := middleware.UserID(r.Context())
	if !ok {
		httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
	}
	return id, ok
}

func inputReader(res http.ResponseWriter, req *http.Request) (topicInput, bool) {
	var input topicInput
	//check content type
	mediaType, _, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		httputil.WriteJSON(res, http.StatusUnsupportedMediaType, map[string]string{
			"error": "Content-Type must be application/json",
		})
		return input, false
	}

	req.Body = http.MaxBytesReader(res, req.Body, 32*1024)
	defer req.Body.Close()

	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
	}

	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&body); err != nil {
		httputil.WriteInvalidBody(res, err)
		return input, false
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		httputil.WriteInvalidBody(res, err)
		return input, false
	}

	if body.Name == nil || body.Description == nil {
		httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
			"error": "name and description are required;",
		})
		return input, false
	}

	input.Name = strings.TrimSpace(*body.Name)
	if body.Description != nil {
		input.Description = *body.Description
	}

	//Check name length after trimming.
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 100 {
		httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
			"error": "Name must contain 1-100 characters after trimming",
		})
		return input, false
	}

	//check descriuption length
	if utf8.RuneCountInString(input.Description) > 1000 {
		httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
			"error": "Description must not exceed 1000 characters",
		})
		return input, false
	}
	return input, true
}

func postInputReader(res http.ResponseWriter, req *http.Request) (postInput, bool) {
	var input postInput
	//check content type
	mediaType, _, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		httputil.WriteJSON(res, http.StatusUnsupportedMediaType, map[string]string{
			"error": "Content-Type must be application/json",
		})
		return input, false
	}

	req.Body = http.MaxBytesReader(res, req.Body, 32*1024)
	defer req.Body.Close()

	var body struct {
		Title   *string `json:"title"`
		Content *string `json:"content"`
		TopicID *string `json:"topic_id"`
	}

	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&body); err != nil {
		httputil.WriteInvalidBody(res, err)
		return input, false
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		httputil.WriteInvalidBody(res, err)
		return input, false
	}

	if body.Title == nil || body.Content == nil || body.TopicID == nil {
		httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
			"error": "title, content and topic_id are required",
		})
		return input, false
	}

	//assign the values to the input struct after trimming whitespace
	input.Title = strings.TrimSpace(*body.Title)
	input.Content = *body.Content
	input.TopicID = strings.TrimSpace(*body.TopicID)

	// Reject an empty or invalid topic UUID.
	var topicUUID pgtype.UUID
	if err := topicUUID.Scan(input.TopicID); err != nil || !topicUUID.Valid {
		httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
			"error": "topic_id must be a valid UUID",
		})
		return input, false
	}

	return input, true
}

func commentInputReader(res http.ResponseWriter, req *http.Request) (commentInput, bool) {
	var input commentInput
	//check content type
	mediaType, _, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		httputil.WriteJSON(res, http.StatusUnsupportedMediaType, map[string]string{
			"error": "Content-Type must be application/json",
		})
		return input, false
	}

	req.Body = http.MaxBytesReader(res, req.Body, 32*1024)
	defer req.Body.Close()

	var body struct {
		Content *string `json:"content"`
		PostID  *string `json:"post_id"`
	}

	decoder := json.NewDecoder(req.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&body); err != nil {
		httputil.WriteInvalidBody(res, err)
		return input, false
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		httputil.WriteInvalidBody(res, err)
		return input, false
	}

	if body.PostID == nil || body.Content == nil {
		httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
			"error": "post_id and content are required",
		})
		return input, false
	}

	//assign the values to the input struct after trimming whitespace
	input.PostID = strings.TrimSpace(*body.PostID)
	input.Content = *body.Content

	// Reject an empty or invalid post UUID.
	var postUUID pgtype.UUID
	if err := postUUID.Scan(input.PostID); err != nil || !postUUID.Valid {
		httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
			"error": "post_id must be a valid UUID",
		})
		return input, false
	}

	return input, true
}
