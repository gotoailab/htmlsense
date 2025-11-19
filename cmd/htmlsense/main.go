package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/gotoailab/htmlsense"
)

const (
	version = "0.1.0"
)

func main() {
	var (
		htmlFile    = flag.String("html", "", "Path to HTML file (or use stdin with -)")
		output      = flag.String("output", "json", "Output format: json, text")
		scopeXPath  = flag.String("scope", "", "Optional XPath to limit extraction scope")
		apiKey      = flag.String("api-key", "", "LLM API key (or set HTMLSENSE_API_KEY env var)")
		provider    = flag.String("provider", "openai", "LLM provider (openai, etc.)")
		model       = flag.String("model", "gpt-4", "LLM model name")
		showVersion = flag.Bool("version", false, "Show version information")
		help        = flag.Bool("help", false, "Show help information")
	)

	flag.Parse()

	if *showVersion {
		fmt.Printf("htmlsense version %s\n", version)
		os.Exit(0)
	}

	if *help {
		printUsage()
		os.Exit(0)
	}

	// Read HTML content
	htmlContent, err := readHTML(*htmlFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading HTML: %v\n", err)
		os.Exit(1)
	}

	if htmlContent == "" {
		fmt.Fprintf(os.Stderr, "Error: HTML content is empty\n")
		os.Exit(1)
	}

	// Get API key from flag or environment variable
	apiKeyValue := *apiKey
	if apiKeyValue == "" {
		apiKeyValue = os.Getenv("HTMLSENSE_API_KEY")
	}

	if apiKeyValue == "" {
		fmt.Fprintf(os.Stderr, "Error: API key is required. Set it with -api-key flag or HTMLSENSE_API_KEY environment variable\n")
		os.Exit(1)
	}

	// Create extractor
	config := htmlsense.Config{
		APIKey:   apiKeyValue,
		Provider: *provider,
		Model:    *model,
	}

	extractor, err := htmlsense.NewExtractor(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating extractor: %v\n", err)
		os.Exit(1)
	}

	// Extract selectors
	ctx := context.Background()
	var selectors map[string]string

	if *scopeXPath != "" {
		selectors, err = extractor.ExtractSelectors(ctx, htmlContent, *scopeXPath)
	} else {
		selectors, err = extractor.ExtractSelectors(ctx, htmlContent)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error extracting selectors: %v\n", err)
		os.Exit(1)
	}

	// Output results
	if err := outputResults(selectors, *output); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
		os.Exit(1)
	}
}

func readHTML(htmlFile string) (string, error) {
	var reader io.Reader

	if htmlFile == "" || htmlFile == "-" {
		// Read from stdin
		reader = os.Stdin
	} else {
		// Read from file
		file, err := os.Open(htmlFile)
		if err != nil {
			return "", fmt.Errorf("failed to open file: %w", err)
		}
		defer file.Close()
		reader = file
	}

	content, err := io.ReadAll(reader)
	if err != nil {
		return "", fmt.Errorf("failed to read content: %w", err)
	}

	return string(content), nil
}

func outputResults(selectors map[string]string, format string) error {
	switch strings.ToLower(format) {
	case "json":
		return outputJSON(selectors)
	case "text":
		return outputText(selectors)
	default:
		return fmt.Errorf("unsupported output format: %s (supported: json, text)", format)
	}
}

func outputJSON(selectors map[string]string) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(selectors)
}

func outputText(selectors map[string]string) error {
	if len(selectors) == 0 {
		fmt.Println("No selectors found.")
		return nil
	}

	fmt.Println("Extracted selector mappings:")
	for key, xpath := range selectors {
		fmt.Printf("  %s: %s\n", key, xpath)
	}

	return nil
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `htmlsense - Extract XPath selectors from HTML using LLM

Usage:
  htmlsense [flags] -html <file> | htmlsense [flags] < <file>

Flags:
  -html string
        Path to HTML file (use "-" for stdin)
  -output string
        Output format: json, text (default "json")
  -scope string
        Optional XPath to limit extraction scope
  -api-key string
        LLM API key (or set HTMLSENSE_API_KEY env var)
  -provider string
        LLM provider (default "openai")
  -model string
        LLM model name (default "gpt-4")
  -version
        Show version information
  -help
        Show this help message

Examples:
  # Extract from file
  htmlsense -html page.html -api-key YOUR_KEY

  # Extract from stdin
  cat page.html | htmlsense -html - -api-key YOUR_KEY

  # Extract with scope
  htmlsense -html page.html -scope "//div[@class='container']" -api-key YOUR_KEY

  # Output as text
  htmlsense -html page.html -output text -api-key YOUR_KEY

  # Use environment variable for API key
  export HTMLSENSE_API_KEY=YOUR_KEY
  htmlsense -html page.html

Environment Variables:
  HTMLSENSE_API_KEY    LLM API key (can be used instead of -api-key flag)

`)
}

