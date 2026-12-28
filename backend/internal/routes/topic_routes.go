package routes

import (
	"net/http"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/controllers"
	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/middleware"
	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

func registerTopicRoutes(router *http.ServeMux, db *pgxpool.Pool, security routeSecurity) {
	controller := &controllers.TopicController{
		Topics: &models.TopicModel{DB: db},
	}
	//creating the admin check wrapper
	requireAdmin := middleware.RequireAdmin(&models.UserModel{DB: db})

	//Create topic API endpoints. use requireJWT and requireAdmin to protect the endpoints that require authentication and admin access.
	router.Handle("POST /api/topics", security.csrf.Handler(security.requireJWT(http.HandlerFunc(controller.Create))))
	router.Handle("GET /api/topics", security.csrf.Handler(http.HandlerFunc(controller.List)))
	router.Handle("GET /api/topics/{id}", security.csrf.Handler(http.HandlerFunc(controller.Get)))
	router.Handle("PUT /api/topics/{id}", security.csrf.Handler(security.requireJWT(requireAdmin(http.HandlerFunc(controller.Update)))))
	router.Handle("DELETE /api/topics/{id}", security.csrf.Handler(security.requireJWT(requireAdmin(http.HandlerFunc(controller.Delete)))))
}
