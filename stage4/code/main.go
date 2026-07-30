package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/google/uuid"
)

func main() {
	message := "today is a beautiful day"

	message = strings.Replace(message, "today", "this year", 1)
	fmt.Printf("MESSAGE: %q\n", message)

	// 1. Generate a random UUID (Version 4)
	// This is the most common variant used for random unique identifiers.
	idV4 := uuid.New()
	fmt.Printf("Generated UUID v4: %s\n", idV4.String())

	// 2. Generate a time-ordered UUID (Version 7)
	// Excellent for database primary keys because they sort sequentially by time.
	idV7, err := uuid.NewV7()
	if err != nil {
		log.Fatalf("failed to generate UUID v7: %v", err)
	}
	fmt.Printf("Generated UUID v7: %s\n", idV7.String())

	// 3. Parse a UUID from a string
	// Validates whether an incoming string is a properly formatted UUID.
	stringInput := "6c84fb90-12c4-11e1-840d-7b25c5ee775a"
	parsedID, err := uuid.Parse(stringInput)
	if err != nil {
		log.Fatalf("invalid UUID string format: %v", err)
	}
	fmt.Printf("Successfully parsed UUID: %s\n", parsedID)
}
