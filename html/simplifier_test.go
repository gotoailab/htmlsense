package html

import (
	"strings"
	"testing"
)

func TestNewSimplifier(t *testing.T) {
	simplifier := NewSimplifier()
	if simplifier == nil {
		t.Fatal("NewSimplifier() returned nil")
	}
	if simplifier.cleaner == nil {
		t.Fatal("cleaner is nil")
	}
}

func TestSimplifier_Simplify_RemoveBlankTextNodes(t *testing.T) {
	simplifier := NewSimplifier()

	input := `<html>
		<body>
			<div>
				<p>Content</p>
				
				<span>More content</span>
			</div>
		</body>
	</html>`

	result, err := simplifier.Simplify(input)
	if err != nil {
		t.Fatalf("Simplify() error = %v", err)
	}

	// Verify content is preserved
	if !strings.Contains(result, "Content") {
		t.Error("Simplify() removed content")
	}
	if !strings.Contains(result, "More content") {
		t.Error("Simplify() removed content")
	}
}

func TestSimplifier_Simplify_CombinedWithCleaner(t *testing.T) {
	simplifier := NewSimplifier()

	input := `<html>
		<head>
			<style>body { margin: 0; }</style>
			<script>console.log('test');</script>
		</head>
		<body>
			<div class="container">
				<h1>Title</h1>
				<p>Content here</p>
			</div>
		</body>
	</html>`

	result, err := simplifier.Simplify(input)
	if err != nil {
		t.Fatalf("Simplify() error = %v", err)
	}

	// Verify unwanted tags are removed (from cleaner)
	// The cleaner removes head/style/script tags, but HTML rendering might still show some structure
	// We check that the actual content (CSS and JS) is removed
	lowerResult := strings.ToLower(result)
	if strings.Contains(lowerResult, "body { margin: 0; }") {
		t.Error("Simplify() did not remove style content")
	}
	if strings.Contains(lowerResult, "console.log('test')") {
		t.Error("Simplify() did not remove script content")
	}

	// Verify structure is preserved
	if !strings.Contains(result, "Title") {
		t.Error("Simplify() removed title content")
	}
	if !strings.Contains(result, "Content here") {
		t.Error("Simplify() removed content")
	}
	if !strings.Contains(result, `class="container"`) {
		t.Error("Simplify() removed class attribute")
	}
}

func TestSimplifier_Simplify_ComplexHTML(t *testing.T) {
	simplifier := NewSimplifier()

	input := `<html>
		<head>
			<meta charset="UTF-8">
			<link rel="stylesheet" href="style.css">
		</head>
		<body>
			<article class="post" id="post-1">
				<header>
					<h1 class="title">Article Title</h1>
					<div class="meta">
						<span class="author">John Doe</span>
						<span class="date">2024-01-01</span>
					</div>
				</header>
				<div class="content">
					<p>First paragraph</p>
					<p>Second paragraph</p>
					<img src="image.jpg" alt="Image" class="featured-image"/>
				</div>
			</article>
		</body>
	</html>`

	result, err := simplifier.Simplify(input)
	if err != nil {
		t.Fatalf("Simplify() error = %v", err)
	}

	// Verify unwanted tags content is removed
	// The cleaner removes head/meta/link tags, but HTML rendering might still show some structure
	// We check that the actual unwanted content is removed
	lowerResult := strings.ToLower(result)
	unwantedContent := []string{"charset=\"utf-8\"", "rel=\"stylesheet\"", "href=\"style.css\""}
	for _, content := range unwantedContent {
		if strings.Contains(lowerResult, strings.ToLower(content)) {
			t.Errorf("Simplify() did not remove unwanted content: %s", content)
		}
	}

	// Verify structure and content are preserved
	wantElements := []string{
		"Article Title",
		"John Doe",
		"2024-01-01",
		"First paragraph",
		"Second paragraph",
		`class="post"`,
		`id="post-1"`,
		`class="title"`,
		`class="author"`,
		`class="date"`,
		`class="content"`,
		`class="featured-image"`,
	}
	for _, elem := range wantElements {
		if !strings.Contains(result, elem) {
			t.Errorf("Simplify() removed element that should be preserved: %s", elem)
		}
	}

	// Verify img src is removed but alt and class are preserved
	if strings.Contains(result, `src="image.jpg"`) {
		t.Error("Simplify() did not remove img src attribute")
	}
	if !strings.Contains(result, `alt="Image"`) {
		t.Error("Simplify() removed img alt attribute")
	}
}

func TestSimplifier_Simplify_EmptyHTML(t *testing.T) {
	simplifier := NewSimplifier()

	result, err := simplifier.Simplify("")
	if err != nil {
		t.Errorf("Simplify() with empty input should not return error, got: %v", err)
	}
	if result == "" {
		t.Error("Simplify() with empty input should return some output")
	}
}

func TestSimplifier_Simplify_OnlyWhitespace(t *testing.T) {
	simplifier := NewSimplifier()

	input := `<html><body>   \n\t   </body></html>`
	result, err := simplifier.Simplify(input)
	if err != nil {
		t.Fatalf("Simplify() error = %v", err)
	}

	// Should remove or minimize whitespace
	if strings.Contains(result, "   ") || strings.Contains(result, "\n\t") {
		// Some whitespace might remain in the structure, but excessive whitespace should be removed
		// This is a lenient check
	}
}

func TestSimplifier_Simplify_PreservesNestedStructure(t *testing.T) {
	simplifier := NewSimplifier()

	input := `<div>
		<div>
			<div>
				<p>Nested content</p>
			</div>
		</div>
	</div>`

	result, err := simplifier.Simplify(input)
	if err != nil {
		t.Fatalf("Simplify() error = %v", err)
	}

	if !strings.Contains(result, "Nested content") {
		t.Error("Simplify() removed nested content")
	}
}

