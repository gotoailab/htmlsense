package selector

// PageType represents the type of page
type PageType string

const (
	PageTypeList   PageType = "list"   // List page (contains multiple items)
	PageTypeDetail PageType = "detail" // Detail page (single item view)
)

// ExtractionResult contains all intermediate and final results from extraction
type ExtractionResult struct {
	SimplifiedHTML string            // Simplified HTML after cleaning
	PageType       PageType          // Page type: "list" or "detail"
	DetailURLXPath string            // XPath for extracting detail URLs (only for list pages)
	RawSelectors   map[string]string // Raw selectors from LLM (before validation)
	ValidSelectors map[string]string // Valid selectors after validation
	Data           []map[string]string // Extracted data (if ExtractData was called)
}

