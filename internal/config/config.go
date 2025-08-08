package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Mongo struct {
		URL      string
		Database string
	}
	Web struct {
		Port int
	}
	App struct {
		Environment string
		LogLevel    string
		Debug       bool
	}
}

// LoadFromEnv loads configuration from environment variables and overrides defaults
func (c *Config) LoadFromEnv() {
	// MongoDB configuration
	if mongoURL := os.Getenv("MONGO_URL"); mongoURL != "" {
		c.Mongo.URL = mongoURL
		log.Printf("Using MongoDB URL from environment")
	}
	if mongoDb := os.Getenv("MONGO_DATABASE"); mongoDb != "" {
		c.Mongo.Database = mongoDb
		log.Printf("Using MongoDB database: %s", mongoDb)
	}

	// API configuration
	if apiPort := os.Getenv("API_PORT"); apiPort != "" {
		if port, err := strconv.Atoi(apiPort); err == nil {
			c.Port = port
			log.Printf("Using API port from environment: %d", port)
		} else {
			log.Printf("Invalid API_PORT value: %s, using default", apiPort)
		}
	}
	if apiHost := os.Getenv("API_HOST"); apiHost != "" {
		c.Host = apiHost
		log.Printf("Using API host from environment: %s", apiHost)
	}

	// Web configuration
	if webPort := os.Getenv("WEB_PORT"); webPort != "" {
		if port, err := strconv.Atoi(webPort); err == nil {
			c.Web.Port = port
			log.Printf("Using web port from environment: %d", port)
		} else {
			log.Printf("Invalid WEB_PORT value: %s, using default", webPort)
		}
	}

	// Application configuration
	if env := os.Getenv("ENV"); env != "" {
		c.App.Environment = env
	}
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		c.App.LogLevel = logLevel
	}
	if debug := os.Getenv("DEBUG"); debug != "" {
		c.App.Debug = strings.ToLower(debug) == "true"
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.Mongo.URL == "" {
		log.Fatal("MongoDB URL is required")
	}
	if c.Mongo.Database == "" {
		log.Fatal("MongoDB database name is required")
	}
	if c.Port <= 0 || c.Port > 65535 {
		log.Fatal("Invalid API port number")
	}
	if c.Web.Port <= 0 || c.Web.Port > 65535 {
		log.Fatal("Invalid web port number")
	}
	return nil
}
