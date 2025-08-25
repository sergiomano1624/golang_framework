package main

import (
	"context"
	"fmt"
	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"
	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"
	_ "hybrid-go-framework/docs" // Import generated docs
	"hybrid-go-framework/internal/cache"
	"hybrid-go-framework/internal/controllers"
	"hybrid-go-framework/internal/database"
	"hybrid-go-framework/internal/graphql/generated"
	"hybrid-go-framework/internal/graphql/resolver"
	"hybrid-go-framework/internal/middleware"
	"hybrid-go-framework/internal/repositories"
	"hybrid-go-framework/internal/services"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// @title Hybrid Go Framework API
// @version 1.0
// @description A hybrid Go framework with REST and GraphQL APIs for managing tests
// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load environment variables
	if err := database.LoadEnv(); err != nil {
		log.Fatalf("Failed to load .env: %v", err)
	}

	// Initialize database
	db, err := database.NewConnection()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Initialize Redis
	redisWrapper, err := cache.NewRedisClient()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}
	defer redisWrapper.Close()

	// Initialize repository and service
	testRepo := repositories.NewTestRepository(db, redisWrapper.Client())
	testService := services.NewTestService(testRepo)
	testController := controllers.NewTestController(testService)

	// Set up Gin router
	r := gin.Default()
	r.Use(middleware.CORS())
	r.Use(middleware.RequestTimeout(10 * time.Second))

	// REST API routes
	api := r.Group("/")
	{
		tests := api.Group("/tests")
		{
			tests.POST("", testController.CreateTest)
			tests.GET("", testController.GetTests)
			tests.GET("/:id", testController.GetTestByID)
			tests.PUT("/:id", testController.UpdateTest)
			tests.DELETE("/:id", testController.DeleteTest)
		}
	}

	// GraphQL routes
	r.POST("/graphql", graphqlHandler(&testService))
	r.GET("/playground", playgroundHandler())

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// Start server
	port := database.GetEnv("PORT", "8080")
	server := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	go func() {
		fmt.Printf("Starting server on :%s\n", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	fmt.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	fmt.Println("Server exited")
}

func graphqlHandler(testService *services.TestService) gin.HandlerFunc {
	resolver := &resolver.Resolver{TestService: testService}
	h := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{Resolvers: resolver}))
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}

func playgroundHandler() gin.HandlerFunc {
	h := playground.Handler("GraphQL", "/graphql")
	return func(c *gin.Context) {
		h.ServeHTTP(c.Writer, c.Request)
	}
}
