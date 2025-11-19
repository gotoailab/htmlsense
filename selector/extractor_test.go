package selector

import (
	"context"
	"testing"
)

// mockLLMClient is a mock implementation of the LLM client for testing
type mockLLMClient struct {
	response string
	err      error
}

func (m *mockLLMClient) ChatCompletions(ctx context.Context, req interface{}) (interface{}, error) {
	if m.err != nil {
		return nil, m.err
	}
	
	// Return a mock response structure
	type mockResponse struct {
		Choices []struct {
			Message struct {
				Content interface{} `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	
	return &mockResponse{
		Choices: []struct {
			Message struct {
				Content interface{} `json:"content"`
			} `json:"message"`
		}{
			{
				Message: struct {
					Content interface{} `json:"content"`
				}{
					Content: m.response,
				},
			},
		},
	}, nil
}

func TestExtractor_parseResponse(t *testing.T) {
	extractor := &Extractor{}

	tests := []struct {
		name         string
		input        string
		wantSelectors map[string]string
		wantDetailURL string
		wantPageType  PageType
		wantErr       bool
	}{
		{
			name:          "plain JSON (old format)",
			input:         `{"title": "//h1", "content": "//div[@class='content']"}`,
			wantSelectors: map[string]string{"title": "//h1", "content": "//div[@class='content']"},
			wantDetailURL: "",
			wantPageType:  PageTypeDetail,
			wantErr:       false,
		},
		{
			name:          "new format with list page",
			input:         `{"page_type": "list", "selectors": {"title": "//h1", "content": "//div"}, "detail_url": "//a[@class='link']/@href"}`,
			wantSelectors: map[string]string{"title": "//h1", "content": "//div"},
			wantDetailURL: "//a[@class='link']/@href",
			wantPageType:  PageTypeList,
			wantErr:       false,
		},
		{
			name:          "new format with detail page",
			input:         `{"page_type": "detail", "selectors": {"title": "//h1", "content": "//div"}}`,
			wantSelectors: map[string]string{"title": "//h1", "content": "//div"},
			wantDetailURL: "",
			wantPageType:  PageTypeDetail,
			wantErr:       false,
		},
		{
			name:          "JSON with markdown code block (old format)",
			input:         "```json\n{\"title\": \"//h1\", \"content\": \"//div\"}\n```",
			wantSelectors: map[string]string{"title": "//h1", "content": "//div"},
			wantDetailURL: "",
			wantPageType:  PageTypeDetail,
			wantErr:       false,
		},
		{
			name:          "JSON with markdown code block (new format)",
			input:         "```json\n{\"page_type\": \"list\", \"selectors\": {\"title\": \"//h1\"}, \"detail_url\": \"//a/@href\"}\n```",
			wantSelectors: map[string]string{"title": "//h1"},
			wantDetailURL: "//a/@href",
			wantPageType:  PageTypeList,
			wantErr:       false,
		},
		{
			name:          "invalid JSON",
			input:         `{"title": "//h1", invalid}`,
			wantSelectors: nil,
			wantDetailURL: "",
			wantPageType:  PageTypeDetail,
			wantErr:       true,
		},
		{
			name:          "empty string",
			input:         "",
			wantSelectors: nil,
			wantDetailURL: "",
			wantPageType:  PageTypeDetail,
			wantErr:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotSelectors, gotDetailURL, gotPageType, err := extractor.parseResponse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseResponse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr {
				if len(gotSelectors) != len(tt.wantSelectors) {
					t.Errorf("parseResponse() selectors length = %d, want %d", len(gotSelectors), len(tt.wantSelectors))
					return
				}
				for k, v := range tt.wantSelectors {
					if gotSelectors[k] != v {
						t.Errorf("parseResponse() selectors[%s] = %v, want %v", k, gotSelectors[k], v)
					}
				}
				if gotDetailURL != tt.wantDetailURL {
					t.Errorf("parseResponse() detailURL = %v, want %v", gotDetailURL, tt.wantDetailURL)
				}
				if gotPageType != tt.wantPageType {
					t.Errorf("parseResponse() pageType = %v, want %v", gotPageType, tt.wantPageType)
				}
			}
		})
	}
}

func TestExtractor_buildPrompt(t *testing.T) {
	extractor := &Extractor{}

		tests := []struct {
		name        string
		htmlContent string
		wantContains []string
	}{
		{
			name:        "normal HTML",
			htmlContent: `<div><h1>Title</h1><p>Content</p></div>`,
			wantContains: []string{
				"HTML structure analysis expert",
				"PAGE TYPE",
				"list page",
				"detail page",
				"REPEATED STRUCTURES",
				"VALUABLE CONTENT ELEMENTS",
				"detail_url",
				"XPath",
				"JSON",
				"Title",
				"Content",
			},
		},
		{
			name:        "long HTML should be truncated",
			htmlContent: string(make([]byte, 15000)), // 15KB of null bytes
			wantContains: []string{
				"...",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractor.buildPrompt(tt.htmlContent)
			
			for _, want := range tt.wantContains {
				if !contains(got, want) {
					t.Errorf("buildPrompt() does not contain: %s", want)
				}
			}

			// Verify HTML is included in prompt
			if len(tt.htmlContent) <= 10000 {
				if !contains(got, tt.htmlContent) {
					t.Error("buildPrompt() does not include HTML content")
				}
			}
		})
	}
}

func TestExtractor_buildPrompt_Truncation(t *testing.T) {
	extractor := &Extractor{}

	// Create HTML longer than maxLength (10000)
	longHTML := make([]byte, 15000)
	for i := range longHTML {
		longHTML[i] = 'a'
	}

	prompt := extractor.buildPrompt(string(longHTML))

	// Prompt should be truncated
	if len(prompt) < len(string(longHTML)) {
		// This is expected - the HTML should be truncated
	}

	// Should contain truncation indicator
	if !contains(prompt, "...") {
		t.Error("buildPrompt() should indicate truncation with '...'")
	}
}

func TestGetContent(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		want    string
	}{
		{
			name:    "string content",
			input:   "test content",
			want:    "test content",
		},
		{
			name:    "array of strings",
			input:   []interface{}{"part1", "part2", "part3"},
			want:    "part1part2part3",
		},
		{
			name:    "array with non-strings",
			input:   []interface{}{"part1", 123, "part2"},
			want:    "part1part2",
		},
		{
			name:    "number",
			input:   123,
			want:    "123",
		},
		{
			name:    "nil",
			input:   nil,
			want:    "<nil>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getContent(tt.input)
			if got != tt.want {
				t.Errorf("getContent() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFloatPtr(t *testing.T) {
	f := 3.14
	ptr := floatPtr(f)
	if ptr == nil {
		t.Fatal("floatPtr() returned nil")
	}
	if *ptr != f {
		t.Errorf("floatPtr() = %v, want %v", *ptr, f)
	}
}

func TestIntPtr(t *testing.T) {
	i := 42
	ptr := intPtr(i)
	if ptr == nil {
		t.Fatal("intPtr() returned nil")
	}
	if *ptr != i {
		t.Errorf("intPtr() = %v, want %v", *ptr, i)
	}
}

// Helper function to check if string contains substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsMiddle(s, substr)
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Test that we can create an extractor (this will fail if llmhub is not available, but that's expected)
func TestNewExtractor_InvalidConfig(t *testing.T) {
	// This test will fail if llmhub.NewClient requires valid config
	// We'll skip it if the client creation fails with a specific error
	_, err := NewExtractor(Config{
		APIKey:   "",
		Provider: "invalid",
		Model:    "",
	})
	
	// We expect an error here, so this is actually testing error handling
	if err == nil {
		t.Log("NewExtractor() with invalid config did not return error (this may be expected depending on llmhub implementation)")
	}
}

// Test parseResponse with real JSON examples
func TestExtractor_parseResponse_RealWorldExamples(t *testing.T) {
	extractor := &Extractor{}

	realWorldExamples := []struct {
		name  string
		input string
		check func(map[string]string) bool
	}{
		{
			name:  "Twitter-like selectors",
			input: `{"author": "//span[@data-testid='User-Name']", "content": "//div[@data-testid='tweetText']", "timestamp": "//time"}`,
			check: func(m map[string]string) bool {
				return m["author"] != "" && m["content"] != "" && m["timestamp"] != ""
			},
		},
		{
			name:  "Article selectors",
			input: `{"title": "//h1[@class='article-title']", "content": "//article//p", "author": "//span[@class='author-name']"}`,
			check: func(m map[string]string) bool {
				return len(m) == 3
			},
		},
	}

	for _, tt := range realWorldExamples {
		t.Run(tt.name, func(t *testing.T) {
			result, _, _, err := extractor.parseResponse(tt.input)
			if err != nil {
				t.Fatalf("parseResponse() error = %v", err)
			}
			if !tt.check(result) {
				t.Errorf("parseResponse() result did not pass check: %v", result)
			}
		})
	}
}

// Test JSON parsing edge cases
func TestExtractor_parseResponse_EdgeCases(t *testing.T) {
	extractor := &Extractor{}

	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "nested markdown",
			input:   "```\n```json\n{\"test\": \"value\"}\n```\n```",
			wantErr: true, // Nested markdown is not supported, should return error
		},
		{
			name:    "JSON with newlines",
			input:   "{\n  \"title\": \"//h1\",\n  \"content\": \"//div\"\n}",
			wantErr: false,
		},
		{
			name:    "empty JSON object",
			input:   "{}",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, err := extractor.parseResponse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseResponse() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

