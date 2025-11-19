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
	result, err := e.ExtractSelectorsWithResult(ctx, htmlContent, scopeXPath...)
	if err != nil {
		return nil, err
	}
	return result.ValidSelectors, nil
}

// ExtractSelectorsWithResult extracts selector mappings from HTML and returns intermediate results
// If scopeXPath is provided, extraction will be limited to the DOM subtree matched by that XPath
func (e *Extractor) ExtractSelectorsWithResult(ctx context.Context, htmlContent string, scopeXPath ...string) (*ExtractionResult, error) {
	result := &ExtractionResult{}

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
	result.SimplifiedHTML = simplifiedHTML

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
	rawContent := strings.TrimSpace(getContent(resp.Choices[0].Message.Content))
	selectors, detailURLXPath, pageType, err := e.parseResponse(rawContent)
	if err != nil {
		return nil, fmt.Errorf("failed to parse LLM response: %w", err)
	}
	result.RawSelectors = selectors
	result.DetailURLXPath = detailURLXPath
	result.PageType = pageType

	// Validate XPath selectors against the working HTML (scoped or original)
	validator, err := NewValidator(workingHTML)
	if err != nil {
		// If validation fails, return selectors anyway (validation is best-effort)
		result.ValidSelectors = selectors
		return result, nil
	}

	// Filter out invalid selectors
	validSelectors := validator.FilterValidSelectors(selectors)
	result.ValidSelectors = validSelectors

	// If all selectors were invalid, return an error
	if len(validSelectors) == 0 && len(selectors) > 0 {
		return nil, fmt.Errorf("all XPath selectors are invalid or do not match any nodes in the HTML")
	}

	return result, nil
}

// ExtractData extracts actual data from HTML using extracted selectors
// First extracts selectors, then extracts data using those selectors
// Returns []map[string]string where each map represents a row of data
func (e *Extractor) ExtractData(ctx context.Context, htmlContent string, scopeXPath ...string) ([]map[string]string, error) {
	result, err := e.ExtractDataWithResult(ctx, htmlContent, scopeXPath...)
	if err != nil {
		return nil, err
	}
	return result.Data, nil
}

// ExtractDataWithResult extracts actual data from HTML and returns intermediate results
// First extracts selectors, then extracts data using those selectors
func (e *Extractor) ExtractDataWithResult(ctx context.Context, htmlContent string, scopeXPath ...string) (*ExtractionResult, error) {
	// First extract selectors with intermediate results
	result, err := e.ExtractSelectorsWithResult(ctx, htmlContent, scopeXPath...)
	if err != nil {
		return nil, fmt.Errorf("failed to extract selectors: %w", err)
	}

	if len(result.ValidSelectors) == 0 {
		result.Data = []map[string]string{}
		return result, nil
	}

	// Get working HTML (scoped or original)
	workingHTML := htmlContent
	if len(scopeXPath) > 0 && scopeXPath[0] != "" {
		scopedHTML, err := e.extractScope(htmlContent, scopeXPath[0])
		if err != nil {
			return nil, fmt.Errorf("failed to extract scope from XPath '%s': %w", scopeXPath[0], err)
		}
		workingHTML = scopedHTML
	}

	// Extract data using the selectors
	dataExtractor, err := NewDataExtractor(workingHTML)
	if err != nil {
		return nil, fmt.Errorf("failed to create data extractor: %w", err)
	}

	data, err := dataExtractor.ExtractData(result.ValidSelectors)
	if err != nil {
		return nil, fmt.Errorf("failed to extract data: %w", err)
	}

	result.Data = data
	return result, nil
}

// buildPrompt builds the prompt to send to LLM
func (e *Extractor) buildPrompt(htmlContent string) string {
	// Limit HTML length to avoid exceeding token limits
	maxLength := 10000
	if len(htmlContent) > maxLength {
		htmlContent = htmlContent[:maxLength] + "..."
	}

	return fmt.Sprintf(`You are an HTML structure analysis expert. Your task is to analyze the following HTML code and identify:
1. The PAGE TYPE (list page or detail page)
2. REPEATED STRUCTURES and VALUABLE CONTENT ELEMENTS for web scraping
3. DETAIL URL SELECTORS (if it's a list page)

Page Type Identification:
- LIST PAGE: Contains multiple repeated items (e.g., article list, product list, post feed, search results). Look for patterns where similar structures appear multiple times.
- DETAIL PAGE: Contains a single item's full content (e.g., article detail, product detail, single post view). Usually has more complete content and fewer repeated structures.

Key Focus:
1. First, determine if this is a LIST PAGE or DETAIL PAGE by analyzing the structure
2. Look for REPEATED PATTERNS in the HTML structure - elements that appear multiple times with similar structure (e.g., list items, cards, posts, articles, etc.)
3. Identify VALUABLE CONTENT ELEMENTS that are meaningful for data extraction:
   - Text content (titles, descriptions, summaries)
   - Metadata (authors, dates, categories, tags)
   - Structured data (prices, ratings, counts)
   - Navigation elements (links, buttons)
4. For LIST PAGES: Identify the XPath selector that can extract detail URLs for each list item (usually a link's href attribute within each repeated item)
5. Common element types include: title, content, description, author, date, price, rating, image, link, etc.
6. Focus on elements that would be useful for scraping - avoid decorative elements, navigation menus, footers, etc.

Requirements:
1. Analyze the HTML structure and determine if it's a "list" or "detail" page
2. Identify repeated patterns or valuable content elements
3. For each identified element, generate an accurate XPath selector that can reliably match it
4. The XPath should be specific enough to target the element but flexible enough to work with similar structures
5. Element names should be descriptive (e.g., "title", "content", "author", "date", "price", "image", etc.)
6. For LIST PAGES: Provide a "detail_url" XPath selector that can extract the URL to the detail page for each list item
7. The return format must be a valid JSON object with the following structure:
   {
     "page_type": "list" or "detail",
     "selectors": {
       "element_name": "xpath_selector",
       ...
     },
     "detail_url": "xpath_selector"  // Only present if page_type is "list"
   }
8. Return only JSON, do not include any other explanatory text

Note: This is NOT limited to any specific website type. Focus on identifying ANY repeated structures and valuable content elements in the provided HTML.

HTML code:
`+"```"+`html
%s
`+"```"+`

Please return the analysis result in JSON format:`, htmlContent)
}

// LLMResponse represents the structured response from LLM
type LLMResponse struct {
	PageType  string            `json:"page_type"`
	Selectors map[string]string `json:"selectors"`
	DetailURL string            `json:"detail_url,omitempty"` // Optional, only for list pages
}

// parseResponse parses the LLM response
func (e *Extractor) parseResponse(content string) (map[string]string, string, PageType, error) {
	// Try to extract JSON (may contain markdown code blocks)
	content = strings.TrimSpace(content)

	// Remove possible markdown code block markers
	cleanedContent := content
	if strings.HasPrefix(cleanedContent, "```json") {
		cleanedContent = strings.TrimPrefix(cleanedContent, "```json")
		cleanedContent = strings.TrimSuffix(cleanedContent, "```")
		cleanedContent = strings.TrimSpace(cleanedContent)
	} else if strings.HasPrefix(cleanedContent, "```") {
		cleanedContent = strings.TrimPrefix(cleanedContent, "```")
		cleanedContent = strings.TrimSuffix(cleanedContent, "```")
		cleanedContent = strings.TrimSpace(cleanedContent)
	}

	// Try to parse as new format first (with page_type and selectors)
	var llmResp LLMResponse
	err := json.Unmarshal([]byte(cleanedContent), &llmResp)
	if err == nil && llmResp.Selectors != nil {
		// New format detected
		pageType := PageTypeDetail
		if llmResp.PageType == "list" {
			pageType = PageTypeList
		} else if llmResp.PageType == "detail" {
			pageType = PageTypeDetail
		} else if llmResp.DetailURL != "" {
			// If detail_url is provided, it's likely a list page
			pageType = PageTypeList
		}
		return llmResp.Selectors, llmResp.DetailURL, pageType, nil
	}

	// Fallback to old format (plain selectors map) for backward compatibility
	var selectors map[string]string
	err = json.Unmarshal([]byte(cleanedContent), &selectors)
	if err != nil {
		return nil, "", PageTypeDetail, fmt.Errorf("invalid JSON response: %w", err)
	}

	// For old format, default to detail page
	return selectors, "", PageTypeDetail, nil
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
