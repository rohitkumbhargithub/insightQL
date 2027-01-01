package middleware

import (
	"context"
	"net/http"
	"strings"

	"insightql/backend/internal/services"
	"insightql/backend/internal/utils"
)

type contextKey string

const (
	userIDContextKey   contextKey = "insightql_user_id"
	userRoleContextKey contextKey = "insightql_user_role"
)

// RequireAuth verifies the Bearer JWT token and injects userID & role into context.
func RequireAuth(authService *services.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if !strings.HasPrefix(header, "Bearer ") {
				utils.WriteError(w, http.StatusUnauthorized, "Authentication required")
				return
			}
			token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
			userID, role, err := authService.VerifyToken(token)
			if err != nil {
				utils.WriteError(w, http.StatusUnauthorized, "Invalid or expired session token")
				return
			}
			// Always check live role from DB if available so role changes take effect immediately
			if authService != nil {
				if u, uErr := authService.GetUserByID(r.Context(), userID); uErr == nil && u.Role != "" {
					role = u.Role
				}
			}
			ctx := context.WithValue(r.Context(), userIDContextKey, userID)
			ctx = context.WithValue(ctx, userRoleContextKey, role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAdmin blocks non-admin users with 403 Forbidden.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if GetUserRole(r.Context()) != "admin" {
			utils.WriteError(w, http.StatusForbidden, "Admin role required for this action")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// GetUserID extracts the authenticated user ID from context (0 if not set).
func GetUserID(ctx context.Context) int {
	val, _ := ctx.Value(userIDContextKey).(int)
	return val
}

// GetUserRole extracts the authenticated user role from context.
func GetUserRole(ctx context.Context) string {
	val, _ := ctx.Value(userRoleContextKey).(string)
	return val
}
