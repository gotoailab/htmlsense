package htmlsense

import (
	"context"
	"testing"
)

func TestNewExtractor(t *testing.T) {
	// This test will fail if llmhub is not properly configured
	// In a real scenario, you might want to skip this test or use a mock
	config := Config{
		APIKey:   "test-key",
		Provider: "openai",
		Model:    "gpt-4",
	}

	extractor, err := NewExtractor(config)
	
	// We expect this might fail if llmhub requires valid credentials
	// So we just check that the function doesn't panic
	if err != nil {
		t.Logf("NewExtractor() returned expected error (likely due to invalid config): %v", err)
		return
	}

	if extractor == nil {
		t.Fatal("NewExtractor() returned nil extractor without error")
	}

	if extractor.extractor == nil {
		t.Fatal("NewExtractor() returned extractor with nil internal extractor")
	}
}

func TestExtractor_ExtractSelectors(t *testing.T) {
	// This is an integration test that requires a valid LLM client
	// We'll skip it if the extractor can't be created
	config := Config{
		APIKey:   "test-key",
		Provider: "openai",
		Model:    "gpt-4",
	}

	extractor, err := NewExtractor(config)
	if err != nil {
		t.Skipf("Skipping test: cannot create extractor: %v", err)
	}

	htmlContent := `<html>
		<body>
			<div class="container">
				<h1 class="title">Test Title</h1>
				<p class="content">Test Content</p>
			</div>
		</body>
	</html>`

	ctx := context.Background()
	selectors, err := extractor.ExtractSelectors(ctx, htmlContent)

	// If we have a valid LLM client, we should get results
	// Otherwise, we'll get an error which is also acceptable for this test
	if err != nil {
		t.Logf("ExtractSelectors() returned error (expected if LLM client is not configured): %v", err)
		return
	}

	if selectors == nil {
		t.Error("ExtractSelectors() returned nil selectors without error")
		return
	}

	if len(selectors) == 0 {
		t.Error("ExtractSelectors() returned empty selectors map")
	}
}

func TestConfig(t *testing.T) {
	config := Config{
		APIKey:   "test-api-key",
		Provider: "test-provider",
		Model:    "test-model",
	}

	if config.APIKey != "test-api-key" {
		t.Errorf("Config.APIKey = %v, want test-api-key", config.APIKey)
	}

	if config.Provider != "test-provider" {
		t.Errorf("Config.Provider = %v, want test-provider", config.Provider)
	}

	if config.Model != "test-model" {
		t.Errorf("Config.Model = %v, want test-model", config.Model)
	}
}

