// internal/todo/model.go

package todo

import (
	"time"

	"gorm.io/gorm"
)

// --- GORM Model ---
type Todo struct {
    // ⭐️ FIX: Override the embedded gorm.Model fields with explicit JSON tags
	ID        uint           `json:"id" gorm:"primarykey" example:"42" doc:"Unique ID"`
	CreatedAt time.Time      `json:"created_at" example:"2025-10-30T13:43:38Z"`
	UpdatedAt time.Time      `json:"updated_at" example:"2025-10-30T13:43:38Z"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"` // Keep DeletedAt hidden from JSON response

    // Custom fields use consistent snake_case or camelCase (we'll use camelCase here for example)
	Title     string         `json:"title" example:"Buy milk" doc:"The item title"`
	Content   *string        `json:"content,omitempty" doc:"The item content (optional)"`
	IsDone    bool           `json:"isDone" example:"false" doc:"Completion status"`
}

// --- Huma Schemas (Input) ---
type TodoInput struct {
	Body struct {
		Title   string  `json:"title" example:"Buy milk" binding:"required"`
		Content *string `json:"content,omitempty" validate:"max=255"`
	}
}

// --- Huma Schemas (Output) ---
type TodoOutput struct {
	Body Todo
}

type TodoListOutput struct {
    Body []Todo // A slice of the Todo struct
}

type DeleteOutput struct{}

type IDRequest struct {
	ID int `path:"id" example:"1" doc:"The ID of the ToDo item"`
}

type EditTodoInput struct {
	// 1. Path Parameter (embedded)
	IDRequest 
    
	// 2. Request Body (embedded or nested)
	TodoInput
}