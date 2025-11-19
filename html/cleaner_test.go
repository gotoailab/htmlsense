package html

import (
	"strings"
	"testing"
)

func TestNewCleaner(t *testing.T) {
	cleaner := NewCleaner()
	if cleaner == nil {
		t.Fatal("NewCleaner() returned nil")
	}
	if cleaner.removedTags == nil {
		t.Fatal("removedTags is nil")
	}
	if cleaner.removedAttrs == nil {
		t.Fatal("removedAttrs is nil")
	}
}

func TestCleaner_Clean_RemoveTags(t *testing.T) {
	cleaner := NewCleaner()
	
	tests := []struct {
		name     string
		input    string
		notWant  []string // Tags that should not appear in output
	}{
		{
			name:    "remove head tag",
			input:   `<html><head><title>Test</title></head><body>Content</body></html>`,
			notWant: []string{"<head>", "</head>", "<title>", "</title>"},
		},
		{
			name:    "remove style tag",
			input:   `<html><body><style>body { margin: 0; }</style><div>Content</div></body></html>`,
			notWant: []string{"<style>", "</style>"},
		},
		{
			name:    "remove script tag",
			input:   `<html><body><script>console.log('test');</script><div>Content</div></body></html>`,
			notWant: []string{"<script>", "</script>"},
		},
		{
			name:    "remove multiple tags",
			input:   `<html><head><style>css</style></head><body><script>js</script><div>Content</div></body></html>`,
			notWant: []string{"<head>", "</head>", "<style>", "</style>", "<script>", "</script>"},
		},
		{
			name:    "remove svg tag",
			input:   `<html><body><svg viewBox="0 0 24 24"><path d="M1 1"/></svg><div>Content</div></body></html>`,
			notWant: []string{"<svg", "</svg>", "<path", "viewBox"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := cleaner.Clean(tt.input)
			if err != nil {
				t.Fatalf("Clean() error = %v", err)
			}

			lowerResult := strings.ToLower(result)
			for _, tag := range tt.notWant {
				if strings.Contains(lowerResult, strings.ToLower(tag)) {
					t.Errorf("Clean() result contains unwanted tag: %s", tag)
				}
			}

			// Verify body content is preserved
			if !strings.Contains(result, "Content") {
				t.Error("Clean() removed content that should be preserved")
			}
		})
	}
}

func TestCleaner_Clean_RemoveAttributes(t *testing.T) {
	cleaner := NewCleaner()

	tests := []struct {
		name     string
		input    string
		notWant  []string // Attributes that should not appear in output
		want     []string // Attributes that should be preserved
	}{
		{
			name:    "remove img src attribute",
			input:   `<html><body><img src="image.jpg" alt="test" class="img-class" id="img-id"/></body></html>`,
			notWant: []string{`src="image.jpg"`, `srcset`},
			want:    []string{`alt="test"`, `class="img-class"`, `id="img-id"`},
		},
		{
			name:    "remove event handlers",
			input:   `<html><body><div onclick="alert('test')" onerror="handle()" class="test" id="test-id">Content</div></body></html>`,
			notWant: []string{`onclick="alert('test')"`, `onerror="handle()"`, `style=`},
			want:    []string{`class="test"`, `id="test-id"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := cleaner.Clean(tt.input)
			if err != nil {
				t.Fatalf("Clean() error = %v", err)
			}

			lowerResult := strings.ToLower(result)
			for _, attr := range tt.notWant {
				if strings.Contains(lowerResult, strings.ToLower(attr)) {
					t.Errorf("Clean() result contains unwanted attribute: %s", attr)
				}
			}

			for _, attr := range tt.want {
				if !strings.Contains(result, attr) {
					t.Errorf("Clean() removed attribute that should be preserved: %s", attr)
				}
			}
		})
	}
}

func TestCleaner_Clean_PreserveStructure(t *testing.T) {
	cleaner := NewCleaner()

	input := `<html>
		<body>
			<div class="container" id="main">
				<h1 class="title">Title</h1>
				<p class="content">Content here</p>
				<span id="footer">Footer</span>
			</div>
		</body>
	</html>`

	result, err := cleaner.Clean(input)
	if err != nil {
		t.Fatalf("Clean() error = %v", err)
	}

	// Verify structure is preserved
	wantElements := []string{"<div", "class=\"container\"", "id=\"main\"", "<h1", "class=\"title\"", "Title", "<p", "class=\"content\"", "Content here", "<span", "id=\"footer\"", "Footer"}
	for _, elem := range wantElements {
		if !strings.Contains(result, elem) {
			t.Errorf("Clean() removed element that should be preserved: %s", elem)
		}
	}
}

func TestCleaner_Clean_InvalidHTML(t *testing.T) {
	cleaner := NewCleaner()

	// HTML parser is quite lenient, but we can test with empty input
	_, err := cleaner.Clean("")
	if err != nil {
		t.Errorf("Clean() with empty input should not return error, got: %v", err)
	}
}

func TestCleaner_filterAttrs(t *testing.T) {
	cleaner := NewCleaner()

	// This is an internal function, but we can test it indirectly through Clean
	input := `<div onclick="test" class="test" id="test" style="color:red">Content</div>`
	result, err := cleaner.Clean(input)
	if err != nil {
		t.Fatalf("Clean() error = %v", err)
	}

	// Verify onclick and style are removed
	if strings.Contains(result, "onclick") {
		t.Error("filterAttrs() did not remove onclick attribute")
	}
	if strings.Contains(result, "style=") {
		t.Error("filterAttrs() did not remove style attribute")
	}

	// Verify class and id are preserved
	if !strings.Contains(result, `class="test"`) {
		t.Error("filterAttrs() removed class attribute that should be preserved")
	}
	if !strings.Contains(result, `id="test"`) {
		t.Error("filterAttrs() removed id attribute that should be preserved")
	}
}

func TestCleaner_Clean_RemoveAdditionalAttributes(t *testing.T) {
	cleaner := NewCleaner()

	tests := []struct {
		name     string
		input    string
		notWant  []string // Attributes that should not appear in output
		want     []string // Attributes that should be preserved
	}{
		{
			name:    "remove tabindex, draggable, dir, lang",
			input:   `<div tabindex="0" draggable="true" dir="ltr" lang="zh" class="test" id="test">Content</div>`,
			notWant: []string{`tabindex="0"`, `draggable="true"`, `dir="ltr"`, `lang="zh"`},
			want:    []string{`class="test"`, `id="test"`},
		},
		{
			name:    "remove aria attributes",
			input:   `<div aria-hidden="true" aria-expanded="false" aria-haspopup="menu" aria-labelledby="id1 id2" class="test">Content</div>`,
			notWant: []string{`aria-hidden="true"`, `aria-expanded="false"`, `aria-haspopup="menu"`, `aria-labelledby="id1 id2"`},
			want:    []string{`class="test"`},
		},
		{
			name:    "remove href",
			input:   `<a href="/test" class="link" id="link-id">Link</a>`,
			notWant: []string{`href="/test"`},
			want:    []string{`class="link"`, `id="link-id"`},
		},
		{
			name:    "remove empty alt from img",
			input:   `<img alt="" class="img" id="img-id"/>`,
			notWant: []string{`alt=""`},
			want:    []string{`class="img"`, `id="img-id"`},
		},
		{
			name:    "keep non-empty alt from img",
			input:   `<img alt="Image description" class="img" id="img-id"/>`,
			notWant: []string{},
			want:    []string{`alt="Image description"`, `class="img"`, `id="img-id"`},
		},
		{
			name:    "remove svg element completely",
			input:   `<div><svg viewBox="0 0 24 24" class="icon" id="icon-id"><path d="M1 1"/></svg><span>Text</span></div>`,
			notWant: []string{`<svg`, `</svg>`, `<path`, `viewBox`},
			want:    []string{`<div>`, `<span>Text</span>`, `</div>`},
		},
		{
			name:    "remove datetime from time",
			input:   `<time datetime="2025-01-01" class="time" id="time-id">Jan 1</time>`,
			notWant: []string{`datetime="2025-01-01"`},
			want:    []string{`class="time"`, `id="time-id"`},
		},
		{
			name:    "remove type from button",
			input:   `<button type="button" class="btn" id="btn-id">Click</button>`,
			notWant: []string{`type="button"`},
			want:    []string{`class="btn"`, `id="btn-id"`},
		},
		{
			name:    "keep aria-label and role",
			input:   `<div aria-label="Important" role="button" class="test" id="test-id">Content</div>`,
			notWant: []string{},
			want:    []string{`aria-label="Important"`, `role="button"`, `class="test"`, `id="test-id"`},
		},
		{
			name:    "keep data-testid",
			input:   `<div data-testid="test-element" class="test" id="test-id">Content</div>`,
			notWant: []string{},
			want:    []string{`data-testid="test-element"`, `class="test"`, `id="test-id"`},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := cleaner.Clean(tt.input)
			if err != nil {
				t.Fatalf("Clean() error = %v", err)
			}

			lowerResult := strings.ToLower(result)
			for _, attr := range tt.notWant {
				if strings.Contains(lowerResult, strings.ToLower(attr)) {
					t.Errorf("Clean() result contains unwanted attribute: %s", attr)
				}
			}

			for _, attr := range tt.want {
				if !strings.Contains(result, attr) {
					t.Errorf("Clean() removed attribute that should be preserved: %s", attr)
				}
			}
		})
	}
}

