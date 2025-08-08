package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// EnvHelper provides utility functions for environment variable management
type EnvHelper struct{}

// GetString gets a string environment variable with a default value
func (e *EnvHelper) GetString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetInt gets an integer environment variable with a default value
func (e *EnvHelper) GetInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// GetBool gets a boolean environment variable with a default value
func (e *EnvHelper) GetBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		return strings.ToLower(value) == "true"
	}
	return defaultValue
}

// MustGetString gets a string environment variable or panics if not found
func (e *EnvHelper) MustGetString(key string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	panic(fmt.Sprintf("Environment variable %s is required but not set", key))
}

// PrintEnvInfo prints current environment configuration (for debugging)
func PrintEnvInfo() {
	fmt.Println("=== Environment Configuration ===")
	envVars := []string{
		"MONGO_URL",
		"MONGO_DATABASE",
		"API_HOST",
		"API_PORT",
		"WEB_PORT",
		"ENV",
		"LOG_LEVEL",
		"DEBUG",
	}

	for _, env := range envVars {
		value := os.Getenv(env)
		if value == "" {
			value = "<not set>"
		}
		// Hide sensitive information
		if strings.Contains(strings.ToUpper(env), "PASSWORD") || strings.Contains(strings.ToUpper(env), "SECRET") {
			value = "***hidden***"
		}
		fmt.Printf("%s=%s\n", env, value)
	}
	fmt.Println("================================")
}
