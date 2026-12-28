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
func topicPathID(res http.ResponseWriter, req *http.Request) (string, bool) {
	topic_id := req.PathValue("id")
	var value pgtype.UUID
	if err := value.Scan(topic_id); err != nil || !value.Valid {
		httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
			"error": "Topic ID must be a valid UUID",
		})
		return "", false
	}
	return topic_id, true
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
