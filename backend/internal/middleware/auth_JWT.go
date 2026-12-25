package middleware

import (
    "context"
    "net/http"

    "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/httputil"
    "github.com/golang-jwt/jwt/v5"
)

const (
    CookieName  = "forum_access_token"
    JWTIssuer   = "cvwo-forum"
    JWTAudience = "cvwo-forum-api"
)

type userIDContextKey struct{}

// UserID reads the identity set by RequireJWT. Never take it from a request body.
func UserID(ctx context.Context) (string, bool) {
    id, ok := ctx.Value(userIDContextKey{}).(string)
    return id, ok && id != ""
}

// RequireJWT verifies a cookie's JWT without querying the database.
func RequireJWT(key []byte) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
			//Check if cookie is present and valid
            res.Header().Set("Cache-Control", "no-store")
            cookie, err := req.Cookie(CookieName)
            if err != nil || cookie.Value == "" {
                httputil.WriteJSON(res, http.StatusUnauthorized, map[string]string{
                    "error": "Authentication required",
                })
                return
            }

            claims := &jwt.RegisteredClaims{}
            token, err := jwt.ParseWithClaims(
                cookie.Value,
                claims,
                func(_ *jwt.Token) (any, error) { return key, nil },
                jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
                jwt.WithExpirationRequired(),
                jwt.WithIssuer(JWTIssuer),
                jwt.WithAudience(JWTAudience),
                jwt.WithIssuedAt(),
            )
            if err != nil || token == nil || !token.Valid || claims.Subject == "" {
                httputil.WriteJSON(res, http.StatusUnauthorized, map[string]string{
                    "error": "Authentication required",
                })
                return
            }

            ctx := context.WithValue(req.Context(), userIDContextKey{}, claims.Subject)
            next.ServeHTTP(res, req.WithContext(ctx))
        })
    }
}
