// internal/account/controller.go

package account

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/golang-jwt/jwt/v5" // Use a real JWT library
	"golang.org/x/crypto/bcrypt"   // For password hashing
	"gorm.io/gorm"
)

// --- Placeholders (In a real app, use environment variables) ---
var jwtSecret = []byte("super-secret-key-replace-me")

// AccountController holds dependencies.
type AccountController struct {
	API huma.API
	DB  *gorm.DB
}

// RegisterRoutes registers all account and auth endpoints.
func (c *AccountController) RegisterRoutes() {
	log.Println("Registering Account/Auth routes...")
	
	huma.Register(c.API, huma.Operation{
		OperationID: "register",
		Method:      http.MethodPost,
		Path:        "/auth/register",
		Summary:     "Register a new user account",
		Tags:        []string{"Auth"},
	}, c.Register)

	huma.Register(c.API, huma.Operation{
		OperationID: "login",
		Method:      http.MethodPost,
		Path:        "/auth/login",
		Summary:     "Authenticate and get a JWT",
		Tags:        []string{"Auth"},
	}, c.Login)
}

// --- Utility Functions ---

// internal/account/controller.go (Updated utility)

// Define custom claims struct that embeds standard JWT claims
type AuthClaims struct {
	Role string `json:"role"` // ⭐️ NEW: Custom Role/Scope field
	jwt.RegisteredClaims
}

func generateJWT(userID uint, role string) (string, error) { // ⭐️ Updated signature
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &AuthClaims{ // Use the new custom claims struct
		Role: role, // Assign the role
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(int(userID)),
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

// --- Handler Methods ---

// POST /auth/register
func (c *AccountController) Register(ctx context.Context, input *AuthInput) (*struct{}, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Body.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to hash password")
	}

	user := User{
		Username: input.Body.Username,
		Password: string(hashedPassword),
		Role: input.Body.Role,
	}

	if result := c.DB.Create(&user); result.Error != nil {
		// Handle unique constraint violation (username already taken)
		if result.RowsAffected == 0 { 
			return nil, huma.Error400BadRequest("Username already exists")
		}
		return nil, huma.Error500InternalServerError("Database error during registration")
	}

	log.Printf("User registered: %s", user.Username)
	return &struct{}{}, nil
}

// POST /auth/login
func (c *AccountController) Login(ctx context.Context, input *AuthInput) (*TokenOutput, error) {
	var user User
	
	// 1. Find user by username
	result := c.DB.Where("username = ?", input.Body.Username).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, huma.Error401Unauthorized("Invalid credentials")
		}
		return nil, huma.Error500InternalServerError("Database error during login")
	}

	// 2. Compare password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Body.Password)); err != nil {
		return nil, huma.Error401Unauthorized("Invalid credentials")
	}

	// 3. Generate JWT
	tokenString, err := generateJWT(user.Model.ID, user.Role)
	if err != nil {
		return nil, huma.Error500InternalServerError("Failed to generate token")
	}

	return &TokenOutput{
        Body: TokenBody{
            Token: tokenString,
	}}, nil
}