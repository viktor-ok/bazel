// Package env provides a way to load environment variables
package env

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

func LoadENVS() (string, error) {
	// load .env file
	// especific path because gazel give me error.
	err := godotenv.Load("/home/victor/Workspace/vincitore/bazel/stage5/.env")
	if err != nil {
		return "bad result", fmt.Errorf("error loading .env %v", err)
	}

	// read environment variables using the standard os package.
	port := os.Getenv("PORT")
	dbUser := os.Getenv("DB_USER")

	return fmt.Sprintf("Server port: %s, DB User: %s", port, dbUser), nil
}
