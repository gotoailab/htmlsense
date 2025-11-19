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
		htmlFile         = flag.String("html", "", "Path to HTML file (or use stdin with -)")
		output           = flag.String("output", "json", "Output format: json, text")
		scopeXPath       = flag.String("scope", "", "Optional XPath to limit extraction scope")
		extractData      = flag.Bool("extract-data", false, "Extract actual data instead of just selectors")
		saveIntermediate = flag.String("save-intermediate", "", "Directory to save intermediate results (simplified.html, selectors.json, data.json)")
		apiKey           = flag.String("api-key", "", "LLM API key (or set HTMLSENSE_API_KEY env var)")
		provider         = flag.String("provider", "openai", "LLM provider (openai, etc.)")
		model            = flag.String("model", "gpt-4", "LLM model name")
		showVersion      = flag.Bool("version", false, "Show version information")
		help             = flag.Bool("help", false, "Show help information")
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

	// Extract selectors or data
	ctx := context.Background()

	// If save-intermediate is specified, use WithResult methods
	if *saveIntermediate != "" {
		var result *htmlsense.ExtractionResult
		if *extractData {
			// Extract data with intermediate results
			if *scopeXPath != "" {
				result, err = extractor.ExtractDataWithResult(ctx, htmlContent, *scopeXPath)
			} else {
				result, err = extractor.ExtractDataWithResult(ctx, htmlContent)
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error extracting data: %v\n", err)
				os.Exit(1)
			}

			// Save intermediate results to files
			if err := saveIntermediateResults(*saveIntermediate, result, true); err != nil {
				fmt.Fprintf(os.Stderr, "Error saving intermediate results: %v\n", err)
				os.Exit(1)
			}

			// Output data to stdout
			if err := outputData(result.Data, *output); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
				os.Exit(1)
			}
		} else {
			// Extract selectors with intermediate results
			if *scopeXPath != "" {
				result, err = extractor.ExtractSelectorsWithResult(ctx, htmlContent, *scopeXPath)
			} else {
				result, err = extractor.ExtractSelectorsWithResult(ctx, htmlContent)
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error extracting selectors: %v\n", err)
				os.Exit(1)
			}

			// Save intermediate results to files
			if err := saveIntermediateResults(*saveIntermediate, result, false); err != nil {
				fmt.Fprintf(os.Stderr, "Error saving intermediate results: %v\n", err)
				os.Exit(1)
			}

			// Output selectors to stdout (include page type and detail URL)
			if err := outputResultsWithMetadata(result, *output); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
				os.Exit(1)
			}
		}
	} else {
		// Normal extraction without saving intermediate results
		if *extractData {
			// Extract actual data
			var data []map[string]string
			if *scopeXPath != "" {
				data, err = extractor.ExtractData(ctx, htmlContent, *scopeXPath)
			} else {
				data, err = extractor.ExtractData(ctx, htmlContent)
			}

			if err != nil {
				fmt.Fprintf(os.Stderr, "Error extracting data: %v\n", err)
				os.Exit(1)
			}

			// Output data
			if err := outputData(data, *output); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
				os.Exit(1)
			}
		} else {
			// Extract selectors only
			var fullResult *htmlsense.ExtractionResult
			if *scopeXPath != "" {
				fullResult, err = extractor.ExtractSelectorsWithResult(ctx, htmlContent, *scopeXPath)
			} else {
				fullResult, err = extractor.ExtractSelectorsWithResult(ctx, htmlContent)
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error extracting selectors: %v\n", err)
				os.Exit(1)
			}

			// Output selectors with metadata
			if err := outputResultsWithMetadata(fullResult, *output); err != nil {
				fmt.Fprintf(os.Stderr, "Error writing output: %v\n", err)
				os.Exit(1)
			}
		}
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

func outputResultsWithMetadata(result *htmlsense.ExtractionResult, format string) error {
	switch strings.ToLower(format) {
	case "json":
		return outputJSONWithMetadata(result)
	case "text":
		return outputTextWithMetadata(result)
	default:
		return fmt.Errorf("unsupported output format: %s (supported: json, text)", format)
	}
}

func outputJSON(selectors map[string]string) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(selectors)
}

func outputJSONWithMetadata(result *htmlsense.ExtractionResult) error {
	output := map[string]interface{}{
		"page_type":       string(result.PageType),
		"selectors":       result.ValidSelectors,
	}
	if result.DetailURLXPath != "" {
		output["detail_url"] = result.DetailURLXPath
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(output)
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

func outputTextWithMetadata(result *htmlsense.ExtractionResult) error {
	fmt.Printf("Page Type: %s\n", string(result.PageType))
	if result.DetailURLXPath != "" {
		fmt.Printf("Detail URL XPath: %s\n", result.DetailURLXPath)
	}
	fmt.Println()

	if len(result.ValidSelectors) == 0 {
		fmt.Println("No selectors found.")
		return nil
	}

	fmt.Println("Extracted selector mappings:")
	for key, xpath := range result.ValidSelectors {
		fmt.Printf("  %s: %s\n", key, xpath)
	}

	return nil
}

func outputData(data []map[string]string, format string) error {
	switch strings.ToLower(format) {
	case "json":
		return outputDataJSON(data)
	case "text":
		return outputDataText(data)
	default:
		return fmt.Errorf("unsupported output format: %s (supported: json, text)", format)
	}
}

func outputDataJSON(data []map[string]string) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(data)
}

func outputDataText(data []map[string]string) error {
	if len(data) == 0 {
		fmt.Println("No data found.")
		return nil
	}

	// Get all field names from the first row
	if len(data) == 0 {
		return nil
	}

	fieldNames := make([]string, 0, len(data[0]))
	for fieldName := range data[0] {
		fieldNames = append(fieldNames, fieldName)
	}

	// Print header
	fmt.Println("Extracted data:")
	fmt.Println()

	// Print each row
	for i, row := range data {
		fmt.Printf("Row %d:\n", i+1)
		for _, fieldName := range fieldNames {
			value := row[fieldName]
			if value == "" {
				value = "(empty)"
			}
			fmt.Printf("  %s: %s\n", fieldName, value)
		}
		if i < len(data)-1 {
			fmt.Println()
		}
	}

	return nil
}

func saveIntermediateResults(outputDir string, result *htmlsense.ExtractionResult, hasData bool) error {
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Save simplified HTML
	simplifiedPath := fmt.Sprintf("%s/simplified.html", outputDir)
	if err := os.WriteFile(simplifiedPath, []byte(result.SimplifiedHTML), 0644); err != nil {
		return fmt.Errorf("failed to write simplified.html: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Saved simplified HTML to: %s\n", simplifiedPath)

	// Save selectors (raw and valid) with page type and detail URL
	selectorsData := map[string]interface{}{
		"page_type":       string(result.PageType),
		"raw_selectors":   result.RawSelectors,
		"valid_selectors": result.ValidSelectors,
	}
	if result.DetailURLXPath != "" {
		selectorsData["detail_url"] = result.DetailURLXPath
	}
	selectorsJSON, err := json.MarshalIndent(selectorsData, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal selectors: %w", err)
	}
	selectorsPath := fmt.Sprintf("%s/selectors.json", outputDir)
	if err := os.WriteFile(selectorsPath, selectorsJSON, 0644); err != nil {
		return fmt.Errorf("failed to write selectors.json: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Saved selectors to: %s\n", selectorsPath)

	// Save data if available
	if hasData {
		dataJSON, err := json.MarshalIndent(result.Data, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal data: %w", err)
		}
		dataPath := fmt.Sprintf("%s/data.json", outputDir)
		if err := os.WriteFile(dataPath, dataJSON, 0644); err != nil {
			return fmt.Errorf("failed to write data.json: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Saved extracted data to: %s\n", dataPath)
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
  -extract-data
        Extract actual data instead of just selectors (returns table data)
  -save-intermediate string
        Directory to save intermediate results (simplified.html, selectors.json, data.json)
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

  # Extract actual data (table format)
  htmlsense -html page.html -extract-data -api-key YOUR_KEY

  # Extract data with scope
  htmlsense -html page.html -extract-data -scope "//div[@class='container']" -api-key YOUR_KEY

  # Save intermediate results to directory
  htmlsense -html page.html -save-intermediate ./output -api-key YOUR_KEY

  # Extract data and save intermediate results
  htmlsense -html page.html -extract-data -save-intermediate ./output -api-key YOUR_KEY

  # Use environment variable for API key
  export HTMLSENSE_API_KEY=YOUR_KEY
  htmlsense -html page.html

Environment Variables:
  HTMLSENSE_API_KEY    LLM API key (can be used instead of -api-key flag)

`)
}

