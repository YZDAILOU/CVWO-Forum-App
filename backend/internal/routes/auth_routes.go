package routes

import (
    "net/http"

    "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/controllers"
    // "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/middleware"
    "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
    "github.com/jackc/pgx/v5/pgxpool"
)

func registerAuthRoutes(router *http.ServeMux, db *pgxpool.Pool,  security routeSecurity){
    controller := &controllers.AuthController{
        Users: &models.UserModel{DB: db},
        JWTKey:        security.key,
        SecureCookies: security.secureCookies,
    }
    //requireJWT setup to secure those endpoints that need authentication, ensuring that only requests with valid JWT tokens can access them.
    // requireJWT := middleware.RequireJWT(security.key)
    router.Handle("POST /api/auth/register", security.csrf.Handler(http.HandlerFunc(controller.Register)))
    router.Handle("POST /api/auth/login", security.csrf.Handler(http.HandlerFunc(controller.Login)))

}
