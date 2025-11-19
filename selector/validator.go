package selector

import (
	"fmt"
	"strings"

	"github.com/antchfx/htmlquery"
	"golang.org/x/net/html"
)

// Validator validates XPath selectors against HTML content
type Validator struct {
	htmlDoc *html.Node
}

// NewValidator creates a new XPath validator
func NewValidator(htmlContent string) (*Validator, error) {
	doc, err := htmlquery.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	return &Validator{
		htmlDoc: doc,
	}, nil
}

// ValidateXPath validates if an XPath expression is valid and can match nodes in the HTML
func (v *Validator) ValidateXPath(xpath string) error {
	if strings.TrimSpace(xpath) == "" {
		return fmt.Errorf("xpath is empty")
	}

	// Try to evaluate the XPath expression
	nodes, err := htmlquery.QueryAll(v.htmlDoc, xpath)
	if err != nil {
		return fmt.Errorf("invalid xpath expression '%s': %w", xpath, err)
	}

	// Check if the XPath matches at least one node
	if len(nodes) == 0 {
		return fmt.Errorf("xpath '%s' does not match any nodes in the HTML", xpath)
	}

	return nil
}

// ValidateSelectors validates a map of selectors (element name -> xpath)
// Returns a map of invalid selectors with their error messages
func (v *Validator) ValidateSelectors(selectors map[string]string) map[string]error {
	invalid := make(map[string]error)

	for elementName, xpath := range selectors {
		if err := v.ValidateXPath(xpath); err != nil {
			invalid[elementName] = err
		}
	}

	return invalid
}

// FilterValidSelectors filters out invalid selectors and returns only valid ones
func (v *Validator) FilterValidSelectors(selectors map[string]string) map[string]string {
	valid := make(map[string]string)

	for elementName, xpath := range selectors {
		if err := v.ValidateXPath(xpath); err == nil {
			valid[elementName] = xpath
		}
	}

	return valid
}

// GetMatchCount returns the number of nodes matched by an XPath expression
func (v *Validator) GetMatchCount(xpath string) (int, error) {
	nodes, err := htmlquery.QueryAll(v.htmlDoc, xpath)
	if err != nil {
		return 0, fmt.Errorf("invalid xpath expression '%s': %w", xpath, err)
	}
	return len(nodes), nil
}

