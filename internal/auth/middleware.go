// internal/auth/middleware.go (Corrected and Simplified)

package auth

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Define a key for storing the UserID in the context
type ContextKey string

const UserIDKey ContextKey = "UserID"
const UserRoleKey ContextKey = "UserRole"

// CheckRole checks if the user's role in the context matches the required role.
func CheckRole(ctx context.Context, requiredRole string) bool {
	userRole, ok := ctx.Value(UserRoleKey).(string)
	if !ok || userRole == "" {
		return false // Role is missing or not a string
	}
	return userRole == requiredRole
}

// JWTAuthMiddleware validates JWT and sets UserID in context.
func JWTAuthMiddleware(jwtSecret []byte) gin.HandlerFunc {

	// ⭐️ Helper function to write a standardized error response
	writeError := func(c *gin.Context, status int, title string, detail ...string) {
		c.JSON(status, gin.H{
			"status": status,
			"title":  title,
			"detail": strings.Join(detail, " "), // Concatenate any details
		})
		c.Abort()
	}

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			writeError(c, http.StatusUnauthorized, "Authorization header required")
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			writeError(c, http.StatusUnauthorized, "Invalid token format")
			return
		}
		tokenString := parts[1]

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				// ⭐️ FIX: Return a standard error indicating the signing method failure
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			// Note: In a production app, you might distinguish between Expired and Invalid
			writeError(c, http.StatusUnauthorized, "Invalid or expired token", err.Error())
			return
		}

		// Extract User ID and Role from claims
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			userIDStr := claims["sub"].(string)
			userRoleStr, _ := claims["role"].(string) // ⭐️ Extract Role

			// Set the user ID and Role in the request context
			ctx := context.WithValue(c.Request.Context(), UserIDKey, userIDStr)
			ctx = context.WithValue(ctx, UserRoleKey, userRoleStr) // ⭐️ Set Role
			c.Request = c.Request.WithContext(ctx)
		} else {
			writeError(c, http.StatusUnauthorized, "Invalid token claims")
			c.Abort()
			return
		}

		c.Next() // Token valid, proceed to handler
	}
}
