package selector

import (
	"testing"
)

func TestNewDataExtractor(t *testing.T) {
	htmlContent := `<html><body><div class="test">Content</div></body></html>`
	
	extractor, err := NewDataExtractor(htmlContent)
	if err != nil {
		t.Fatalf("NewDataExtractor() error = %v", err)
	}
	
	if extractor == nil {
		t.Fatal("NewDataExtractor() returned nil")
	}
	if extractor.htmlDoc == nil {
		t.Fatal("extractor.htmlDoc is nil")
	}
}

func TestDataExtractor_ExtractData(t *testing.T) {
	htmlContent := `<html>
		<body>
			<div class="item">
				<h2 class="title">Item 1 Title</h2>
				<p class="content">Item 1 Content</p>
				<span class="author">Author 1</span>
			</div>
			<div class="item">
				<h2 class="title">Item 2 Title</h2>
				<p class="content">Item 2 Content</p>
				<span class="author">Author 2</span>
			</div>
		</body>
	</html>`
	
	extractor, err := NewDataExtractor(htmlContent)
	if err != nil {
		t.Fatalf("NewDataExtractor() error = %v", err)
	}

	selectors := map[string]string{
		"title":   "//h2[@class='title']",
		"content": "//p[@class='content']",
		"author":  "//span[@class='author']",
	}

	data, err := extractor.ExtractData(selectors)
	if err != nil {
		t.Fatalf("ExtractData() error = %v", err)
	}

	if len(data) != 2 {
		t.Errorf("ExtractData() returned %d rows, want 2", len(data))
	}

	// Check first row
	if data[0]["title"] != "Item 1 Title" {
		t.Errorf("ExtractData() row 0 title = %v, want 'Item 1 Title'", data[0]["title"])
	}
	if data[0]["content"] != "Item 1 Content" {
		t.Errorf("ExtractData() row 0 content = %v, want 'Item 1 Content'", data[0]["content"])
	}
	if data[0]["author"] != "Author 1" {
		t.Errorf("ExtractData() row 0 author = %v, want 'Author 1'", data[0]["author"])
	}

	// Check second row
	if data[1]["title"] != "Item 2 Title" {
		t.Errorf("ExtractData() row 1 title = %v, want 'Item 2 Title'", data[1]["title"])
	}
	if data[1]["content"] != "Item 2 Content" {
		t.Errorf("ExtractData() row 1 content = %v, want 'Item 2 Content'", data[1]["content"])
	}
	if data[1]["author"] != "Author 2" {
		t.Errorf("ExtractData() row 1 author = %v, want 'Author 2'", data[1]["author"])
	}
}

func TestDataExtractor_ExtractData_UnequalRows(t *testing.T) {
	htmlContent := `<html>
		<body>
			<div class="item">
				<h2 class="title">Item 1 Title</h2>
				<p class="content">Item 1 Content</p>
			</div>
			<div class="item">
				<h2 class="title">Item 2 Title</h2>
				<p class="content">Item 2 Content</p>
			</div>
			<div class="item">
				<h2 class="title">Item 3 Title</h2>
			</div>
		</body>
	</html>`
	
	extractor, err := NewDataExtractor(htmlContent)
	if err != nil {
		t.Fatalf("NewDataExtractor() error = %v", err)
	}

	selectors := map[string]string{
		"title":   "//h2[@class='title']",
		"content": "//p[@class='content']",
	}

	data, err := extractor.ExtractData(selectors)
	if err != nil {
		t.Fatalf("ExtractData() error = %v", err)
	}

	// Should have 3 rows (based on title count)
	if len(data) != 3 {
		t.Errorf("ExtractData() returned %d rows, want 3", len(data))
	}

	// Third row should have empty content
	if data[2]["content"] != "" {
		t.Errorf("ExtractData() row 2 content = %v, want empty string", data[2]["content"])
	}
}

func TestDataExtractor_ExtractData_EmptySelectors(t *testing.T) {
	htmlContent := `<html><body><div>Content</div></body></html>`
	
	extractor, err := NewDataExtractor(htmlContent)
	if err != nil {
		t.Fatalf("NewDataExtractor() error = %v", err)
	}

	data, err := extractor.ExtractData(map[string]string{})
	if err != nil {
		t.Fatalf("ExtractData() error = %v", err)
	}

	if len(data) != 0 {
		t.Errorf("ExtractData() with empty selectors returned %d rows, want 0", len(data))
	}
}

func TestDataExtractor_ExtractData_InvalidXPath(t *testing.T) {
	htmlContent := `<html><body><div>Content</div></body></html>`
	
	extractor, err := NewDataExtractor(htmlContent)
	if err != nil {
		t.Fatalf("NewDataExtractor() error = %v", err)
	}

	selectors := map[string]string{
		"valid":   "//div",
		"invalid": "//div[@class='nonexistent']",
	}

	data, err := extractor.ExtractData(selectors)
	if err != nil {
		t.Fatalf("ExtractData() error = %v", err)
	}

	// Should still return data, with empty values for invalid xpath
	if len(data) == 0 {
		t.Error("ExtractData() should return data even with invalid xpath")
	}

	// Invalid xpath should have empty values
	if data[0]["invalid"] != "" {
		t.Errorf("ExtractData() invalid xpath should return empty string, got %v", data[0]["invalid"])
	}
}

