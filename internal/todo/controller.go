// internal/todo/controller.go

package todo

import (
	"context"
	"rest-api/internal/auth"
	"rest-api/pkg/humautil"
	"log"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"gorm.io/gorm"
)

// TodoController holds dependencies (DB connection) and handler methods.
type TodoController struct {
	API huma.API
	DB  *gorm.DB // The GORM database connection
}

// RegisterRoutes registers all ToDo endpoints.
func (c *TodoController) RegisterRoutes() {
	log.Println("Registering ToDo routes...")

	huma.Register(c.API, huma.Operation{
		OperationID: "create-todo",
		Method:      http.MethodPost,
		Path:        "/todos",
		Summary:     "Create a new ToDo item",
		Tags:        []string{"Todos"},
		Security:    auth.RequiredSecurity,
		// Errors:      []int{404},
	}, c.CreateTodo)

	huma.Register(c.API, huma.Operation{
		OperationID: "get-todo",
		Method:      http.MethodGet,
		Path:        "/todos/{id}",
		Summary:     "Get a specific ToDo item",
		Tags:        []string{"Todos"},
		Security:    auth.RequiredSecurity,
		Errors:      []int{403, 404},
	}, c.GetTodo)

	huma.Register(c.API, huma.Operation{
		OperationID: "list-todos",
		Method:      http.MethodGet,
		Path:        "/todos", // Note: No {id} here
		Summary:     "List all ToDo items",
		Tags:        []string{"Todos"},
		Security:    auth.RequiredSecurity,
	}, c.ListTodos)

	huma.Register(c.API, huma.Operation{
		OperationID: "edit-todo",
		Method:      http.MethodPut, // PUT method for updates
		Path:        "/todos/{id}",
		Summary:     "Update an existing ToDo item",
		Tags:        []string{"Todos"},
		Security:    auth.RequiredSecurity,
		Responses: map[string]*huma.Response{
			// 1. 200 OK Response (Success with body)
			humautil.StatusKey(http.StatusOK): { // "200"
				Description: "Resource created or updated and returned.",
				Content: map[string]*huma.MediaType{
					"application/json": {
						Schema: &huma.Schema{
							// Ref: "#/components/schemas/ErrorModel",
							Ref: "#/components/schemas/Todo",
						},
					},
				},
			},

			// 2. 204 No Content Response (Success without body)
			humautil.StatusKey(http.StatusNoContent): { // "204"
				Description: "Successfully updated the resource (no content returned).",
				// Content field is omitted for 204
			},

			// 3. 404 Not Found Response (Error)
			humautil.StatusKey(http.StatusNotFound): humautil.ErrorResponse(
				http.StatusNotFound,
				"The specified resource was not found.",
			),

			// (422 and 500 will still be auto-documented by Huma's defaults)
		},
	}, c.EditTodo)

	huma.Register(c.API, huma.Operation{
		OperationID: "delete-todo",
		Method:      http.MethodDelete,
		Path:        "/todos/{id}",
		Summary:     "Delete a ToDo item",
		Tags:        []string{"Todos"},
		Security:    auth.RequiredSecurity,
		Responses: map[string]*huma.Response{
			// Key is the status code as a string
			"204": {
				// Description is set here instead of Status field
				Description: "Successfully deleted the ToDo item.",
			},
			// Key is the 404 status code as a string
			"404": humautil.ErrorResponse(http.StatusNotFound, "The specified ToDo item was not found."),
		},
	}, c.DeleteTodo)
}

// Handler Method: POST /todos
func (c *TodoController) CreateTodo(ctx context.Context, input *TodoInput) (*TodoOutput, error) {
	newTodo := Todo{
		Title:   input.Body.Title,
		Content: input.Body.Content,
		IsDone:  false,
	}

	// ⭐️ GORM: Create (Insert) the new record
	if err := c.DB.Create(&newTodo).Error; err != nil {
		return nil, huma.Error500InternalServerError("Database error during creation", err)
	}

	log.Printf("Created Todo with ID: %d", newTodo.ID)
	return &TodoOutput{Body: newTodo}, nil
}

// Handler Method: GET /todos/{id}
func (c *TodoController) GetTodo(ctx context.Context, req *IDRequest) (*TodoOutput, error) {
	var todo Todo

	// ⭐️ GORM: Find the record by primary key (ID)
	result := c.DB.First(&todo, req.ID)

	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, huma.Error404NotFound("Todo item not found")
		}
		return nil, huma.Error500InternalServerError("Database error during fetch", result.Error)
	}

	return &TodoOutput{Body: todo}, nil
}

func (c *TodoController) ListTodos(ctx context.Context, input *struct{}) (*TodoListOutput, error) {
	var todos []Todo

	// ⭐️ GORM: Find all records (SELECT * FROM todos)
	if err := c.DB.Find(&todos).Error; err != nil {
		return nil, huma.Error500InternalServerError(
			"Failed to retrieve todo list.",
			err)
	}

	// Return 200 OK with the list
	return &TodoListOutput{Body: todos}, nil
}

func (c *TodoController) EditTodo(ctx context.Context, input *EditTodoInput) (*TodoOutput, error) {

	var todo Todo

	// 1. Use input.ID (from the embedded IDRequest)
	result := c.DB.First(&todo, input.ID)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, huma.Error404NotFound("Todo item not found to update")
		}
		return nil, huma.Error500InternalServerError(
			"Database error during fetch for update",
			result.Error)
	}

	// 2. Use input.Body (from the embedded TodoInput)
	todo.Title = input.Body.Title
	todo.Content = input.Body.Content

	// 3. Save the changes
	if err := c.DB.Save(&todo).Error; err != nil {
		return nil, huma.Error500InternalServerError(
			"Failed to save updates to the ToDo item.",
			err)
	}

	log.Printf("Updated Todo with ID: %d", todo.ID)
	return &TodoOutput{Body: todo}, nil
}

// Handler Method: DELETE /todos/{id}
func (c *TodoController) DeleteTodo(ctx context.Context, req *IDRequest) (*DeleteOutput, error) {
	log.Printf("Deleting ToDo item with ID: %d", req.ID)

	if !auth.CheckRole(ctx, "admin") {
        return nil, huma.Error403Forbidden("Insufficient permissions. Admin role required.")
    }

	// ⭐️ GORM: Delete the record. GORM soft-deletes by default due to gorm.Model.
	result := c.DB.Delete(&Todo{}, req.ID)

	if result.Error != nil {
		return nil, huma.Error500InternalServerError("Database error during deletion", result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, huma.Error404NotFound("Todo item not found to delete")
	}

	// Return 204 No Content
	return &DeleteOutput{}, nil
}
