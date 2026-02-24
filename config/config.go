package config

import (
	"os"

	"github.com/joho/godotenv"
)

// LoadConfig loads environment variables from .env file.
// Falls back to system environment variables if .env is not found.
func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		// handle error or ignore if using system envs
	}
}

// Get retrieves the value of an environment variable by key.
func Get(key string) string {
	return os.Getenv(key)
}
