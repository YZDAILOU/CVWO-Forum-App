package routes

import (
	"net/http"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/controllers"
	//"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/middleware"
	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

func registerCommentRoutes(router *http.ServeMux, db *pgxpool.Pool, security routeSecurity) {
	controller := &controllers.CommentController{
		Comments: &models.CommentModel{DB: db},
	}
	//creating the admin check wrapper
	//requireAdmin := middleware.RequireAdmin(&models.UserModel{DB: db})

	//Comment API endpoints. use requireJWT and requireAdmin to protect the endpoints that require authentication and admin access.
	router.Handle("POST /api/comments", security.csrf.Handler(security.requireJWT(http.HandlerFunc(controller.CreateComment))))
	router.Handle("PUT /api/comments/{id}", security.csrf.Handler(security.requireJWT(http.HandlerFunc(controller.UpdateComment))))
	router.Handle("DELETE /api/comments/{id}", security.csrf.Handler(security.requireJWT(http.HandlerFunc(controller.DeleteComment))))
	router.Handle("GET /api/posts/{id}/comments", security.csrf.Handler(http.HandlerFunc(controller.ListPostComments)))

}
