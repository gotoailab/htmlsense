package htmlsense

import (
	"context"

	"github.com/gotoailab/htmlsense/selector"
)

// Config is the configuration structure
type Config struct {
	APIKey   string
	Provider string
	Model    string
}

// Extractor is the selector extractor
type Extractor struct {
	extractor *selector.Extractor
}

// NewExtractor creates a new selector extractor
func NewExtractor(cfg Config) (*Extractor, error) {
	ext, err := selector.NewExtractor(selector.Config{
		APIKey:   cfg.APIKey,
		Provider: cfg.Provider,
		Model:    cfg.Model,
	})
	if err != nil {
		return nil, err
	}

	return &Extractor{
		extractor: ext,
	}, nil
}

// ExtractSelectors extracts selector mappings from HTML
// Returns a map where keys are element names (e.g., "title", "content") and values are XPath selectors
// If scopeXPath is provided, extraction will be limited to the DOM subtree matched by that XPath
func (e *Extractor) ExtractSelectors(ctx context.Context, htmlContent string, scopeXPath ...string) (map[string]string, error) {
	return e.extractor.ExtractSelectors(ctx, htmlContent, scopeXPath...)
}

