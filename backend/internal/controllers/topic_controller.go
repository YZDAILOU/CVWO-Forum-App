package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/httputil"
	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
)

type TopicController struct {
	Topics *models.TopicModel
}

type topicInput struct {
	Name        string
	Description string
}

// Create new topic.
func (controller *TopicController) Create(res http.ResponseWriter, req *http.Request) {
	userID, ok := authChecker(res, req)
	if !ok {
		return
	}
	input, ok := inputReader(res, req)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()
	topic, err := controller.Topics.Create(ctx, userID, input.Name, input.Description)
	if err != nil {
		httputil.WriteTopicError(res, err)
		return
	}
	httputil.WriteJSON(res, http.StatusCreated, map[string]any{"topic": topic})
}

// Retrieve all topics from DB
func (controller *TopicController) List(res http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	topics, err := controller.Topics.List(ctx)
	if err != nil {
		httputil.WriteTopicError(res, err)
		return
	}

	httputil.WriteJSON(res, http.StatusOK, map[string]any{
		"topics": topics,
	})
}

// Get specific topic by ID from URL path parameter.
func (controller *TopicController) Get(res http.ResponseWriter, req *http.Request) {
	//Extract topic ID from URL path parameter and validate it with topicPathID function.
	id, ok := topicPathID(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	topic, err := controller.Topics.Get(ctx, id)
	if err != nil {
		httputil.WriteTopicError(res, err)
		return
	}

	httputil.WriteJSON(res, http.StatusOK, map[string]any{"topic": topic})
}

func (controller *TopicController) Update(res http.ResponseWriter, req *http.Request) {
	//authenticate user
	userID, ok := authChecker(res, req)
	if !ok {
		return
	}
	//retrieve topic ID from URL path parameter
	id, ok := topicPathID(res, req)
	if !ok {
		return
	}
	//read and validate input from request body
	input, ok := inputReader(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	topic, err := controller.Topics.Update(ctx, id, userID, input.Name, input.Description)
	if err != nil {
		httputil.WriteTopicError(res, err)
		return
	}
	httputil.WriteJSON(res, http.StatusOK, map[string]any{"topic": topic})
}

// Delete controller handles the deletion of a topic by its ID. It checks for user authentication, retrieves the topic ID from the URL path parameter, and calls the Delete method of the TopicModel to perform the deletion.
func (controller *TopicController) Delete(res http.ResponseWriter, req *http.Request) {
	userID, ok := authChecker(res, req)
	if !ok {
		return
	}
	//retrieve the ID of the topic to be deleted from URL path parameter.
	topicID, ok := topicPathID(res, req)
	if !ok {
		return
	}

	ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
	defer cancel()

	if err := controller.Topics.Delete(ctx, topicID, userID); err != nil {
		httputil.WriteTopicError(res, err)
		return
	}
	httputil.WriteJSON(res, http.StatusNoContent, nil)
}
