package main

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
)

// Request/Response Structs
type HelloRequest struct {
	Name string `path:"name" example:"world"`
}
type HelloBody struct {
	Message string `json:"message"`
}
type HelloOutput struct {
	Body HelloBody
}

func main() {
	r := gin.Default()

	// --- 1. Configure Huma BASE API (for /docs UI and overall spec) ---
	baseCfg := huma.DefaultConfig("Combined V1 & V2 API", "1.0.0")
	baseCfg.DocsPath = "/docs"

    // Optional: Set a single server URL for the main documentation UI to use
    baseCfg.OpenAPI.Servers = []*huma.Server{
		{URL: "http://localhost:8080/api/v2", Description: "Main Server V1"},
		{URL: "http://localhost:8080/api/v1", Description: "Main Server V2"},
	}

	// Initialize the BASE API. This is what registers the /docs route.
	_ = humagin.New(r, baseCfg)
	
	// --- 2. Create V1 Group API Instance ---
    // Create a NEW, independent config for V1 routes' base path
    cfgV1 := huma.DefaultConfig("V1 API", "1.0.0")
    // Set the Server URL to the V1 path. This sets the prefix in the generated spec.
    cfgV1.OpenAPI.Servers = []*huma.Server{
		{URL: "/api/v1", Description: "API Version 1"},
	}
    
	v1Group := r.Group("/api/v1")
	// Create the V1 sub-API using the full 3-argument signature
	apiV1 := humagin.NewWithGroup(r, v1Group, cfgV1)

	// --- 3. Create V2 Group API Instance ---
    // Create a NEW, independent config for V2 routes' base path
    cfgV2 := huma.DefaultConfig("V2 API", "2.0.0")
    // Set the Server URL to the V2 path. This sets the prefix in the generated spec.
    cfgV2.OpenAPI.Servers = []*huma.Server{
		{URL: "/api/v2", Description: "API Version 2"},
	}

	v2Group := r.Group("/api/v2")
	// Create the V2 sub-API using the full 3-argument signature
	apiV2 := humagin.NewWithGroup(r, v2Group, cfgV2)

	// --- 4. Register Operations ---

	// V1 Endpoints (Registered on apiV1)
	huma.Register(apiV1, huma.Operation{
		OperationID: "get-v1-hello",
		Method: http.MethodGet,
		Path: "/hello/{name}",
		Summary: "Say hello V1",
		Tags: []string{"V1"},
	}, func(ctx context.Context, req *HelloRequest) (*HelloOutput, error) {
		return &HelloOutput{Body: HelloBody{Message: "Hello V1, " + req.Name + "!"}}, nil
	})
    
	// V2 Endpoints (Registered on apiV2)
	huma.Register(apiV2, huma.Operation{
		OperationID: "get-v2-hello",
		Method: http.MethodGet,
		Path: "/hello/{name}",
		Summary: "Say hello V2",
		Tags: []string{"V2"},
	}, func(ctx context.Context, req *HelloRequest) (*HelloOutput, error) {
		return &HelloOutput{Body: HelloBody{Message: "Hello V2, " + req.Name + "!"}}, nil
	})

	// Run server
	r.Run(":8080")
}