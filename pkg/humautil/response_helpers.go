package humautil

import (
	"strconv"
	"github.com/danielgtaylor/huma/v2"
)

// ErrorResponse creates a standard huma.Response definition for documenting non-2xx statuses.
// It automatically references the global ErrorModel schema.
func ErrorResponse(status int, description string) *huma.Response {
	return &huma.Response{
		Description: description,
		Content: map[string]*huma.MediaType{
			"application/json": {
				Schema: &huma.Schema{
					// Use the $ref mechanism to point to the registered ErrorModel component.
					Ref: "#/components/schemas/ErrorModel", 
				},
			},
		},
	}
}

// StatusKey converts an integer HTTP status code to the required string key for documentation maps.
func StatusKey(status int) string {
    return strconv.Itoa(status)
}
