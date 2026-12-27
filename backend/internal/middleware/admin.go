package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/httputil"
	"github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
	"github.com/jackc/pgx/v5"
)

// RequireAdmin must run after RequireJWT, which supplies the verified user ID.
func RequireAdmin(users *models.UserModel) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			res.Header().Set("Cache-Control", "no-store")
			userID, ok := UserID(req.Context())
			if !ok {
				httputil.WriteUnauthorized(res)
				return
			}

			ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
			role, status, err := users.GetRoleAndStatus(ctx, userID)
			cancel()
			if errors.Is(err, pgx.ErrNoRows) {
				httputil.WriteUnauthorized(res)
				return
			}
			if err != nil {
				log.Printf("Admin account lookup failed: %v", err)
				httputil.WriteJSON(res, http.StatusInternalServerError, map[string]string{
					"error": "Could not verify permissions",
				})
				return
			}
			if status != "active" {
				httputil.WriteJSON(res, http.StatusForbidden, map[string]string{
					"error": "Your account is suspended",
				})
				return
			}
			if role != "admin" {
				httputil.WriteJSON(res, http.StatusForbidden, map[string]string{
					"error": "Admin access required",
				})
				return
			}

			next.ServeHTTP(res, req)
		})
	}
}
