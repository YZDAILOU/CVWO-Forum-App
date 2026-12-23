package routes

import (
    "net/http"

    "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/controllers"
    "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
    "github.com/jackc/pgx/v5/pgxpool"
)

func RegisterAuthRoutes(router *http.ServeMux, db *pgxpool.Pool) {
    controller := &controllers.AuthController{
        Users: &models.UserModel{DB: db},
    }
	//Registration API endpoint, which will be handled by the Register method in the AuthController
    router.HandleFunc("POST /api/auth/register", controller.Register)
}
