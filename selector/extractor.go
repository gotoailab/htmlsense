package selector

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/antchfx/htmlquery"
	"github.com/gotoailab/htmlsense/html"
	"github.com/gotoailab/llmhub"
	htmlpkg "golang.org/x/net/html"
)

// Extractor is responsible for extracting selector mappings from HTML
type Extractor struct {
	llmClient  *llmhub.Client
	simplifier *html.Simplifier
}

// Config is the configuration structure
type Config struct {
	APIKey   string
	Provider string
	Model    string
}

// NewExtractor creates a new selector extractor
func NewExtractor(cfg Config) (*Extractor, error) {
	client, err := llmhub.NewClient(llmhub.ClientConfig{
		APIKey:   cfg.APIKey,
		Provider: llmhub.Provider(cfg.Provider),
		Model:    cfg.Model,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create LLM client: %w", err)
	}

	return &Extractor{
		llmClient:  client,
		simplifier: html.NewSimplifier(),
	}, nil
}

// ExtractSelectors extracts selector mappings from HTML
// If scopeXPath is provided, extraction will be limited to the DOM subtree matched by that XPath
func (e *Extractor) ExtractSelectors(ctx context.Context, htmlContent string, scopeXPath ...string) (map[string]string, error) {
	// If scopeXPath is provided, extract the DOM subtree first
	workingHTML := htmlContent
	if len(scopeXPath) > 0 && scopeXPath[0] != "" {
		scopedHTML, err := e.extractScope(htmlContent, scopeXPath[0])
		if err != nil {
			return nil, fmt.Errorf("failed to extract scope from XPath '%s': %w", scopeXPath[0], err)
		}
		workingHTML = scopedHTML
	}

	// Simplify HTML
	simplifiedHTML, err := e.simplifier.Simplify(workingHTML)
	if err != nil {
		return nil, fmt.Errorf("failed to simplify HTML: %w", err)
	}

	// Build LLM prompt
	prompt := e.buildPrompt(simplifiedHTML)

	// Call LLM
	resp, err := e.llmClient.ChatCompletions(ctx, llmhub.ChatCompletionRequest{
		Messages: []llmhub.ChatMessage{
			{Role: "user", Content: prompt},
		},
		Temperature: floatPtr(0.7),
		MaxTokens:   intPtr(2000),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get LLM response: %w", err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("no response from LLM")
	}

	// Parse response
	content := strings.TrimSpace(getContent(resp.Choices[0].Message.Content))
	selectors, err := e.parseResponse(content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %w", err)
	}

	// Validate XPath selectors against the working HTML (scoped or original)
	validator, err := NewValidator(workingHTML)
	if err != nil {
		// If validation fails, return selectors anyway (validation is best-effort)
		return selectors, nil
	}

	// Filter out invalid selectors
	validSelectors := validator.FilterValidSelectors(selectors)

	// If all selectors were invalid, return an error
	if len(validSelectors) == 0 && len(selectors) > 0 {
		return nil, fmt.Errorf("all XPath selectors are invalid or do not match any nodes in the HTML")
	}

	return validSelectors, nil
}

// buildPrompt builds the prompt to send to LLM
func (e *Extractor) buildPrompt(htmlContent string) string {
	// Limit HTML length to avoid exceeding token limits
	maxLength := 10000
	if len(htmlContent) > maxLength {
		htmlContent = htmlContent[:maxLength] + "..."
	}

	return fmt.Sprintf(`You are an HTML structure analysis expert. Your task is to analyze the following HTML code and identify REPEATED STRUCTURES and VALUABLE CONTENT ELEMENTS that are worth extracting for web scraping purposes.

Key Focus:
1. Look for REPEATED PATTERNS in the HTML structure - elements that appear multiple times with similar structure (e.g., list items, cards, posts, articles, etc.)
2. Identify VALUABLE CONTENT ELEMENTS that are meaningful for data extraction - these are typically elements that contain:
   - Text content (titles, descriptions, summaries)
   - Metadata (authors, dates, categories, tags)
   - Structured data (prices, ratings, counts)
   - Navigation elements (links, buttons)
3. Common element types include: title, content, description, author, date, price, rating, image, link, etc.
4. Focus on elements that would be useful for scraping - avoid decorative elements, navigation menus, footers, etc.

Requirements:
1. Analyze the HTML structure and identify repeated patterns or valuable content elements
2. For each identified element, generate an accurate XPath selector that can reliably match it
3. The XPath should be specific enough to target the element but flexible enough to work with similar structures
4. Element names should be descriptive (e.g., "title", "content", "author", "date", "price", "image", etc.)
5. The return format must be a valid JSON object, formatted as: {"element_name": "xpath_selector", ...}
6. Return only JSON, do not include any other explanatory text

Note: This is NOT limited to any specific website type (like Twitter). Focus on identifying ANY repeated structures and valuable content elements in the provided HTML.

HTML code:
`+"```"+`html
%s
`+"```"+`

Please return the selector mapping in JSON format:`, htmlContent)
}

// parseResponse parses the LLM response
func (e *Extractor) parseResponse(content string) (map[string]string, error) {
	// Try to extract JSON (may contain markdown code blocks)
	content = strings.TrimSpace(content)

	// Remove possible markdown code block markers
	if strings.HasPrefix(content, "```json") {
		content = strings.TrimPrefix(content, "```json")
		content = strings.TrimSuffix(content, "```")
		content = strings.TrimSpace(content)
	} else if strings.HasPrefix(content, "```") {
		content = strings.TrimPrefix(content, "```")
		content = strings.TrimSuffix(content, "```")
		content = strings.TrimSpace(content)
	}

	// Parse JSON
	var selectors map[string]string
	err := json.Unmarshal([]byte(content), &selectors)
	if err != nil {
		return nil, fmt.Errorf("invalid JSON response: %w", err)
	}

	return selectors, nil
}

// extractScope extracts a DOM subtree from HTML using the given XPath
// Returns the HTML string representation of the matched nodes
func (e *Extractor) extractScope(htmlContent string, xpath string) (string, error) {
	// Parse the HTML
	doc, err := htmlquery.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	// Query nodes using XPath
	nodes, err := htmlquery.QueryAll(doc, xpath)
	if err != nil {
		return "", fmt.Errorf("invalid XPath expression '%s': %w", xpath, err)
	}

	if len(nodes) == 0 {
		return "", fmt.Errorf("XPath '%s' does not match any nodes", xpath)
	}

	// If multiple nodes matched, create a wrapper element to contain them all
	// Otherwise, just render the single node
	var result strings.Builder
	
	if len(nodes) == 1 {
		// Single node: render it directly
		err = htmlpkg.Render(&result, nodes[0])
		if err != nil {
			return "", fmt.Errorf("failed to render node: %w", err)
		}
	} else {
		// Multiple nodes: wrap them in a container
		result.WriteString("<div>")
		for _, node := range nodes {
			var buf bytes.Buffer
			err = htmlpkg.Render(&buf, node)
			if err != nil {
				return "", fmt.Errorf("failed to render node: %w", err)
			}
			result.WriteString(buf.String())
		}
		result.WriteString("</div>")
	}

	return result.String(), nil
}

// Helper functions
func floatPtr(f float64) *float64 {
	return &f
}

func intPtr(i int) *int {
	return &i
}

func getContent(content interface{}) string {
	switch v := content.(type) {
	case string:
		return v
	case []interface{}:
		var parts []string
		for _, part := range v {
			if str, ok := part.(string); ok {
				parts = append(parts, str)
			}
		}
		return strings.Join(parts, "")
	default:
		return fmt.Sprintf("%v", content)
	}
}
