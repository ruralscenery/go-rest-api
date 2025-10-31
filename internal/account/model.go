// internal/account/model.go

package account

import "gorm.io/gorm"

// --- GORM Model ---
type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex" json:"username" doc:"Unique username"`
	Password string `json:"-" doc:"Hashed password"`
	Role     string `json:"role" doc:"User role/scope"` 
}

// --- Huma Schemas ---
type AuthInput struct {
	Body struct {
		Username string `json:"username" example:"jdoe"`
		Password string `json:"password" example:"password123"`
		Role string `json:"role" example:"admin"`
	}
}

type TokenBody struct {
    Token string `json:"token" doc:"Authentication token"`
}

type TokenOutput struct {
	Body TokenBody // ⭐️ Use the named type here
}