package routes

import (
	"net/http"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/controllers"
	//"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/middleware"
	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

func registerPostRoutes(router *http.ServeMux, db *pgxpool.Pool, security routeSecurity) {
	controller := &controllers.PostController{
		Posts: &models.PostModel{DB: db},
	}
	//creating the admin check wrapper
	//requireAdmin := middleware.RequireAdmin(&models.UserModel{DB: db})

	//Create post API endpoints. use requireJWT and requireAdmin to protect the endpoints that require authentication and admin access.
	router.Handle("POST /api/posts", security.csrf.Handler(security.requireJWT(http.HandlerFunc(controller.CreatePost))))
}
