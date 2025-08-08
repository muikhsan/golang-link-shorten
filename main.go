package main

import (
	"log"

	"golang-link-shorten/internal/config"
	"golang-link-shorten/internal/handler"
	"golang-link-shorten/internal/repository"
	"golang-link-shorten/internal/service"
	"golang-link-shorten/web"

	"github.com/joho/godotenv"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

func main() {
	// Load .env file if it exists (ignore error if file doesn't exist)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	var c config.Config
	conf.MustLoad("etc/shortener-api.yaml", &c)

	// Override configuration with environment variables
	c.LoadFromEnv()

	// Validate configuration
	c.Validate()

	// Log configuration (without sensitive data)
	log.Printf("Starting URL Shortener Service...")
	log.Printf("Environment: %s", c.App.Environment)
	log.Printf("API Server: %s:%d", c.Host, c.Port)
	log.Printf("Web Server Port: %d", c.Web.Port)
	log.Printf("MongoDB Database: %s", c.Mongo.Database)
	if c.App.Debug {
		log.Printf("Debug mode enabled")
	}

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	// Initialize MongoDB repository
	repo, err := repository.NewMongoRepository(c.Mongo.URL, c.Mongo.Database)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer repo.Close()

	// Initialize service layer
	svc := service.NewUrlService(repo)

	// Initialize handlers
	handler.RegisterHandlers(server, svc)

	// Start web server (Fiber) in a separate goroutine
	go web.StartWebServer(c.Web.Port, svc)

	log.Printf("Starting API server at %s:%d...", c.Host, c.Port)
	server.Start()
}
