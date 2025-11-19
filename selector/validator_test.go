package selector

import (
	"testing"
)

func TestNewValidator(t *testing.T) {
	htmlContent := `<html><body><div class="test">Content</div></body></html>`
	
	validator, err := NewValidator(htmlContent)
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}
	
	if validator == nil {
		t.Fatal("NewValidator() returned nil")
	}
	if validator.htmlDoc == nil {
		t.Fatal("validator.htmlDoc is nil")
	}
}

func TestValidator_ValidateXPath(t *testing.T) {
	htmlContent := `<html>
		<body>
			<div class="container">
				<h1 class="title">Test Title</h1>
				<p class="content">Test Content</p>
				<span class="author">Author Name</span>
			</div>
		</body>
	</html>`
	
	validator, err := NewValidator(htmlContent)
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	tests := []struct {
		name    string
		xpath   string
		wantErr bool
	}{
		{
			name:    "valid xpath matching title",
			xpath:   "//h1[@class='title']",
			wantErr: false,
		},
		{
			name:    "valid xpath matching content",
			xpath:   "//p[@class='content']",
			wantErr: false,
		},
		{
			name:    "valid xpath matching author",
			xpath:   "//span[@class='author']",
			wantErr: false,
		},
		{
			name:    "valid xpath matching container",
			xpath:   "//div[@class='container']",
			wantErr: false,
		},
		{
			name:    "invalid xpath - empty",
			xpath:   "",
			wantErr: true,
		},
		{
			name:    "invalid xpath - whitespace only",
			xpath:   "   ",
			wantErr: true,
		},
		{
			name:    "invalid xpath - syntax error",
			xpath:   "//div[@class='unclosed",
			wantErr: true,
		},
		{
			name:    "xpath that doesn't match any nodes",
			xpath:   "//div[@class='nonexistent']",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateXPath(tt.xpath)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateXPath() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidator_ValidateSelectors(t *testing.T) {
	htmlContent := `<html>
		<body>
			<h1 class="title">Title</h1>
			<p class="content">Content</p>
		</body>
	</html>`
	
	validator, err := NewValidator(htmlContent)
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	selectors := map[string]string{
		"title":   "//h1[@class='title']",
		"content": "//p[@class='content']",
		"invalid": "//div[@class='nonexistent']",
		"empty":   "",
	}

	invalid := validator.ValidateSelectors(selectors)

	// Should have 2 invalid selectors
	if len(invalid) != 2 {
		t.Errorf("ValidateSelectors() invalid count = %d, want 2", len(invalid))
	}

	// Check specific invalid selectors
	if _, ok := invalid["invalid"]; !ok {
		t.Error("ValidateSelectors() should mark 'invalid' as invalid")
	}
	if _, ok := invalid["empty"]; !ok {
		t.Error("ValidateSelectors() should mark 'empty' as invalid")
	}

	// Valid selectors should not be in invalid map
	if _, ok := invalid["title"]; ok {
		t.Error("ValidateSelectors() should not mark 'title' as invalid")
	}
	if _, ok := invalid["content"]; ok {
		t.Error("ValidateSelectors() should not mark 'content' as invalid")
	}
}

func TestValidator_FilterValidSelectors(t *testing.T) {
	htmlContent := `<html>
		<body>
			<h1 class="title">Title</h1>
			<p class="content">Content</p>
		</body>
	</html>`
	
	validator, err := NewValidator(htmlContent)
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	selectors := map[string]string{
		"title":   "//h1[@class='title']",
		"content": "//p[@class='content']",
		"invalid": "//div[@class='nonexistent']",
		"empty":   "",
	}

	valid := validator.FilterValidSelectors(selectors)

	// Should have 2 valid selectors
	if len(valid) != 2 {
		t.Errorf("FilterValidSelectors() valid count = %d, want 2", len(valid))
	}

	// Check specific valid selectors
	if _, ok := valid["title"]; !ok {
		t.Error("FilterValidSelectors() should include 'title'")
	}
	if _, ok := valid["content"]; !ok {
		t.Error("FilterValidSelectors() should include 'content'")
	}

	// Invalid selectors should not be in valid map
	if _, ok := valid["invalid"]; ok {
		t.Error("FilterValidSelectors() should not include 'invalid'")
	}
	if _, ok := valid["empty"]; ok {
		t.Error("FilterValidSelectors() should not include 'empty'")
	}
}

func TestValidator_GetMatchCount(t *testing.T) {
	htmlContent := `<html>
		<body>
			<div class="item">Item 1</div>
			<div class="item">Item 2</div>
			<div class="item">Item 3</div>
			<div class="other">Other</div>
		</body>
	</html>`
	
	validator, err := NewValidator(htmlContent)
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}

	tests := []struct {
		name      string
		xpath     string
		wantCount int
		wantErr   bool
	}{
		{
			name:      "match multiple items",
			xpath:     "//div[@class='item']",
			wantCount: 3,
			wantErr:   false,
		},
		{
			name:      "match single item",
			xpath:     "//div[@class='other']",
			wantCount: 1,
			wantErr:   false,
		},
		{
			name:      "match no items",
			xpath:     "//div[@class='nonexistent']",
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:      "invalid xpath",
			xpath:     "//div[@class='unclosed",
			wantCount: 0,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			count, err := validator.GetMatchCount(tt.xpath)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetMatchCount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && count != tt.wantCount {
				t.Errorf("GetMatchCount() count = %d, want %d", count, tt.wantCount)
			}
		})
	}
}

func TestValidator_EmptyHTML(t *testing.T) {
	validator, err := NewValidator("")
	if err != nil {
		t.Fatalf("NewValidator() with empty HTML should not error, got: %v", err)
	}

	// Any xpath should not match
	err = validator.ValidateXPath("//div")
	if err == nil {
		t.Error("ValidateXPath() with empty HTML should return error")
	}
}

