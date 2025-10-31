package main

import (
	"rest-api/internal/account"
	"rest-api/internal/auth"
	handler "rest-api/internal/helloworld"
	"rest-api/internal/todo"
	"log"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var jwtSecret = []byte("super-secret-key-replace-me")

// initializeDB sets up the GORM connection and runs migrations
func initializeDB() *gorm.DB {
	// Use an in-memory database for quick testing, or "test.db" for persistent file
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// AutoMigrate the Todo model
	err = db.AutoMigrate(&todo.Todo{}, &account.User{})
	if err != nil {
		log.Fatalf("Failed to perform auto migration: %v", err)
	}

	log.Println("Database connection established and 'todos' table migrated.")
	return db
}

func register_router(router *gin.Engine, db *gorm.DB) {
	cfgV1 := huma.DefaultConfig("V1 API", "1.0.0")
	cfgV1.DocsPath = "/docs"
	cfgV1.OpenAPI.Servers = []*huma.Server{
		{URL: "/api/v1", Description: "API Version 1"},
	}
	
	cfgV1.OpenAPI.Components.SecuritySchemes = auth.BearerAuthScheme

	v1Group := router.Group("/api/v1")
	v1Group.Use(auth.ConditionalJWTMiddleware(jwtSecret))
	apiV1 := humagin.NewWithGroup(router, v1Group, cfgV1)

	helloCtrl := &handler.HelloController{API: apiV1}
	helloCtrl.RegisterRoutes()

	accountCtrl := &account.AccountController{API: apiV1, DB: db}
	accountCtrl.RegisterRoutes()

	// ⭐️ Register all routes for the ToDo domain outside of main()
	todoCtrl := &todo.TodoController{API: apiV1, DB: db}
	todoCtrl.RegisterRoutes()
}

func main() {
	// Set Gin mode to release to suppress unnecessary logs
	// gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// 1. Initialize Database
	db := initializeDB()

	register_router(router, db)

	log.Println("API running at http://localhost:8080/docs")

	router.Run(":8000")
}
