// internal/auth/conditional_middleware.go

package auth

import (
    "strings"
	"github.com/gin-gonic/gin"
)

// List of public paths (relative to the group path /api/v1)
var publicPaths = []string{
    // ⭐️ FIX: Includes all Huma documentation assets for the /docs path
    "/api/v1/docs", 
    "/api/v1/openapi.json",
	"/api/v1/openapi.yaml", 
    
    // Authentication endpoints (must be public)
    "/api/v1/auth/login",
    "/api/v1/auth/register",

    // Other known public endpoints
    "/api/v1/hello/", 
}

// Check if a given request path starts with any of the public prefixes.
func isPublic(path string) bool {
    // The path comes from the Gin context, which is already prefixed with /api/v1/
    // We check if it matches a known public route.
	for _, p := range publicPaths {
        if strings.HasPrefix(path, p) {
            return true
        }
    }
    return false
}

// ConditionalJWTMiddleware applies JWT check only to non-public routes.
func ConditionalJWTMiddleware(jwtSecret []byte) gin.HandlerFunc {
    // Get the standard JWT middleware handler
    jwtHandler := JWTAuthMiddleware(jwtSecret) 

	return func(c *gin.Context) {
        // The c.Request.URL.Path will contain the full path, e.g., /api/v1/docs

        // ⭐️ If the path is public, skip the JWT check entirely.
        if isPublic(c.Request.URL.Path) {
            c.Next()
            return
        }

        // ⭐️ If the path is NOT public, execute the standard JWT check.
        jwtHandler(c)
	}
}