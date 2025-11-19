package main

import (
	"context"
	"fmt"
	"log"

	"github.com/gotoailab/htmlsense"
)

func main() {
	// Configure htmlsense
	config := htmlsense.Config{
		APIKey:   "your-api-key-here",
		Provider: "openai",
		Model:    "gpt-4",
	}

	// Create extractor
	extractor, err := htmlsense.NewExtractor(config)
	if err != nil {
		log.Fatalf("failed to create extractor: %v", err)
	}

	// Example HTML (using Twitter post as example)
	htmlContent := `
	<html>
		<head>
			<title>Twitter Post</title>
			<style>body { margin: 0; }</style>
			<script>console.log('test');</script>
		</head>
		<body>
			<div class="tweet">
				<div class="author">@username</div>
				<div class="content">This is a tweet content</div>
				<div class="timestamp">2024-01-01 12:00:00</div>
			</div>
		</body>
	</html>
	`

	// Extract selectors
	ctx := context.Background()
	
	// Option 1: Extract from entire HTML
	selectors, err := extractor.ExtractSelectors(ctx, htmlContent)
	if err != nil {
		log.Fatalf("failed to extract selectors: %v", err)
	}
	
	// Option 2: Extract from a specific scope (e.g., only within a container)
	// selectors, err := extractor.ExtractSelectors(ctx, htmlContent, "//div[@class='tweet']")
	// if err != nil {
	// 	log.Fatalf("failed to extract selectors: %v", err)
	// }

	// Print results
	fmt.Println("Extracted selector mappings:")
	for key, xpath := range selectors {
		fmt.Printf("  %s: %s\n", key, xpath)
	}
}

