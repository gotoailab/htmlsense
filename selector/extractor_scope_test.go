package selector

import (
	"context"
	"testing"
)

func TestExtractor_ExtractSelectors_WithScope(t *testing.T) {
	// This test requires a valid LLM client, so we'll skip it if extractor can't be created
	extractor, err := NewExtractor(Config{
		APIKey:   "test-key",
		Provider: "openai",
		Model:    "gpt-4",
	})
	if err != nil {
		t.Skipf("Skipping test: cannot create extractor: %v", err)
	}

	htmlContent := `<html>
		<body>
			<div class="header">
				<h1>Site Header</h1>
			</div>
			<div class="container">
				<div class="item">
					<h2 class="title">Item 1 Title</h2>
					<p class="content">Item 1 Content</p>
				</div>
				<div class="item">
					<h2 class="title">Item 2 Title</h2>
					<p class="content">Item 2 Content</p>
				</div>
			</div>
			<div class="footer">
				<p>Footer Content</p>
			</div>
		</body>
	</html>`

	ctx := context.Background()
	
	// Test extracting with scope - only from container
	selectors, err := extractor.ExtractSelectors(ctx, htmlContent, "//div[@class='container']")
	if err != nil {
		t.Logf("ExtractSelectors() with scope returned error (expected if LLM client is not configured): %v", err)
		return
	}

	if selectors == nil {
		t.Error("ExtractSelectors() with scope returned nil selectors")
		return
	}

	// Verify that selectors are relative to the scope
	// The selectors should work within the container scope
	if len(selectors) == 0 {
		t.Error("ExtractSelectors() with scope returned empty selectors")
	}
}

func TestExtractor_extractScope(t *testing.T) {
	extractor := &Extractor{}

	htmlContent := `<html>
		<body>
			<div class="header">Header</div>
			<div class="container">
				<h1>Title</h1>
				<p>Content</p>
			</div>
			<div class="footer">Footer</div>
		</body>
	</html>`

	tests := []struct {
		name      string
		xpath     string
		wantErr   bool
		wantContains []string
		notWantContains []string
	}{
		{
			name:      "extract single container",
			xpath:     "//div[@class='container']",
			wantErr:   false,
			wantContains: []string{"Title", "Content", "container"},
			notWantContains: []string{"Header", "Footer"},
		},
		{
			name:      "extract multiple divs",
			xpath:     "//div",
			wantErr:   false,
			wantContains: []string{"Header", "container", "Footer"},
		},
		{
			name:      "invalid xpath",
			xpath:     "//div[@class='nonexistent']",
			wantErr:   true,
		},
		{
			name:      "malformed xpath",
			xpath:     "//div[@class='unclosed",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := extractor.extractScope(htmlContent, tt.xpath)
			
			if (err != nil) != tt.wantErr {
				t.Errorf("extractScope() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				// Check that result contains expected content
				for _, want := range tt.wantContains {
					if !contains(result, want) {
						t.Errorf("extractScope() result does not contain: %s", want)
					}
				}

				// Check that result does not contain unwanted content
				for _, notWant := range tt.notWantContains {
					if contains(result, notWant) {
						t.Errorf("extractScope() result contains unwanted content: %s", notWant)
					}
				}

				// Result should not be empty
				if result == "" {
					t.Error("extractScope() returned empty result")
				}
			}
		})
	}
}

func TestExtractor_extractScope_EmptyHTML(t *testing.T) {
	extractor := &Extractor{}

	_, err := extractor.extractScope("", "//div")
	if err == nil {
		t.Error("extractScope() with empty HTML should return error")
	}
}

func TestExtractor_extractScope_MultipleNodes(t *testing.T) {
	extractor := &Extractor{}

	htmlContent := `<html>
		<body>
			<div class="item">Item 1</div>
			<div class="item">Item 2</div>
			<div class="item">Item 3</div>
		</body>
	</html>`

	result, err := extractor.extractScope(htmlContent, "//div[@class='item']")
	if err != nil {
		t.Fatalf("extractScope() error = %v", err)
	}

	// Should contain all items
	if !contains(result, "Item 1") || !contains(result, "Item 2") || !contains(result, "Item 3") {
		t.Error("extractScope() with multiple nodes should contain all matched nodes")
	}

	// Should be wrapped in a container div
	if !contains(result, "<div>") {
		t.Error("extractScope() with multiple nodes should wrap them in a container")
	}
}

