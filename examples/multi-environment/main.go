package main

import (
	"context"
	"fmt"
	"log"
	"os"

	owlvigil "github.com/Syrovex/owlvigil-sdk-go"
	"github.com/Syrovex/owlvigil-sdk-go/examples/internal/envfile"
	"github.com/Syrovex/owlvigil-sdk-go/management"
)

func main() {
	if err := envfile.Load(); err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// Example 1: Production environment (default)
	fmt.Println("=== Production Environment (Default) ===")
	prodClient := management.NewClient(
		owlvigil.WithAPIKey(os.Getenv("OWLVIGIL_API_KEY")),
	)
	fmt.Printf("Base URL: %s\n\n", prodClient.BaseURL())

	// Example 2: Local development environment
	fmt.Println("=== Local Development Environment ===")
	localClient := management.NewClient(
		owlvigil.WithEnvironment(owlvigil.EnvironmentLocal),
		owlvigil.WithAPIKey(os.Getenv("OWLVIGIL_LOCAL_API_KEY")),
	)
	fmt.Printf("Base URL: %s\n\n", localClient.BaseURL())

	// Example 3: Using environment variable
	fmt.Println("=== Environment from OWLVIGIL_ENV ===")
	// Set: export OWLVIGIL_ENV=local
	envClient := management.NewClient(
		owlvigil.WithEnvironmentFromEnv(),
		owlvigil.WithAPIKey(os.Getenv("OWLVIGIL_API_KEY")),
	)
	fmt.Printf("Base URL: %s\n", envClient.BaseURL())
	fmt.Printf("OWLVIGIL_ENV: %s\n\n", os.Getenv("OWLVIGIL_ENV"))

	// Example 4: Test API call (if an API key is available)
	if apiKey := os.Getenv("OWLVIGIL_API_KEY"); apiKey != "" {
		fmt.Println("=== Testing API Call ===")
		workspaces, _, err := prodClient.ListWorkspaces(ctx, management.ListOptions{Limit: 5})
		if err != nil {
			log.Printf("API call failed: %v\n", err)
		} else {
			fmt.Printf("Found %d workspaces\n", len(workspaces.Items))
		}
	}
}
