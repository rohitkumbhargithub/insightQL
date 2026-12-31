package middleware

import (
	"context"
	"net/http"
	"strings"

	"insightql/backend/internal/services"
	"insightql/backend/internal/utils"
)

type contextKey string

const userIDContextKey contextKey = "insightql_user_id"

// RequireAuth verifies the Bearer JWT token and injects userID into context.
func RequireAuth(authService *services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				utils.WriteError(w, http.StatusUnauthorized, "Authentication required")
				return
			}
			token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			userID, err := authService.VerifyToken(token)
			if err != nil {
				utils.WriteError(w, http.StatusUnauthorized, "Invalid or expired session token")
				return
			}
			ctx := context.WithValue(r.Context(), userIDContextKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserID extracts the authenticated user ID from context (0 if not set).
func GetUserID(ctx context.Context) int {
	val, _ := ctx.Value(userIDContextKey).(int)
	return val
}
