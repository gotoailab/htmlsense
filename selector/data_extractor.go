package selector

import (
	"fmt"
	"strings"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

// DataExtractor extracts actual data from HTML using XPath selectors
type DataExtractor struct {
	htmlDoc *html.Node
}

// NewDataExtractor creates a new data extractor
func NewDataExtractor(htmlContent string) (*DataExtractor, error) {
	doc, err := htmlquery.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	return &DataExtractor{
		htmlDoc: doc,
	}, nil
}

// ExtractData extracts data from HTML using the provided XPath selectors
// Returns []map[string]string where each map represents a row of data
// Keys are the field names (from selectors map), values are the extracted text content
func (d *DataExtractor) ExtractData(selectors map[string]string) ([]map[string]string, error) {
	if len(selectors) == 0 {
		return []map[string]string{}, nil
	}

	// Find the maximum number of rows by checking which selector matches the most nodes
	maxRows := 0
	for _, xpath := range selectors {
		nodes, err := htmlquery.QueryAll(d.htmlDoc, xpath)
		if err != nil {
			continue // Skip invalid xpaths
		}
		if len(nodes) > maxRows {
			maxRows = len(nodes)
		}
	}

	if maxRows == 0 {
		return []map[string]string{}, nil
	}

	// Extract data for each row
	rows := make([]map[string]string, maxRows)
	for i := 0; i < maxRows; i++ {
		rows[i] = make(map[string]string)
	}

	// For each field, extract values
	for fieldName, xpath := range selectors {
		nodes, err := htmlquery.QueryAll(d.htmlDoc, xpath)
		if err != nil {
			// If xpath is invalid, set empty string for all rows
			for i := 0; i < maxRows; i++ {
				rows[i][fieldName] = ""
			}
			continue
		}

		// Extract text content from each node
		for i := 0; i < maxRows; i++ {
			if i < len(nodes) {
				text := extractTextContent(nodes[i])
				rows[i][fieldName] = strings.TrimSpace(text)
			} else {
				// If this field has fewer matches, set empty string
				rows[i][fieldName] = ""
			}
		}
	}

	return rows, nil
}

// extractTextContent extracts text content from a node and its children
func extractTextContent(node *html.Node) string {
	var text strings.Builder
	extractTextRecursive(node, &text)
	return text.String()
}

// extractTextRecursive recursively extracts text from a node
func extractTextRecursive(n *html.Node, text *strings.Builder) {
	if n == nil {
		return
	}

	if n.Type == html.TextNode {
		text.WriteString(n.Data)
	}

	for child := n.FirstChild; child != nil; child = child.NextSibling {
		extractTextRecursive(child, text)
	}
}

