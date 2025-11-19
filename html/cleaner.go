package html

import (
	"strings"

	"golang.org/x/net/html"
)

// Cleaner is responsible for cleaning HTML documents
type Cleaner struct {
	// List of tags to remove
	removedTags map[string]bool
	// List of attributes to remove (grouped by tag)
	removedAttrs map[string]map[string]bool
}

// NewCleaner creates a new HTML cleaner
func NewCleaner() *Cleaner {
	return &Cleaner{
		removedTags: map[string]bool{
			"head":   true,
			"style":  true,
			"script": true,
			"meta":   true,
			"link":   true,
			"noscript": true,
		},
		removedAttrs: map[string]map[string]bool{
			"img": {
				"src":    true,
				"srcset": true,
			},
			"*": {
				"onclick":     true,
				"onerror":     true,
				"onload":      true,
				"style":       true,
				"class":       false, // Keep class, may be useful for structure recognition
				"id":          false, // Keep id
			},
		},
	}
}

// Clean cleans HTML document by removing unwanted tags and attributes
func (c *Cleaner) Clean(htmlContent string) (string, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return "", err
	}

	// Clean document
	cleanedDoc := c.cleanNode(doc)

	// Convert cleaned document to string
	var buf strings.Builder
	err = html.Render(&buf, cleanedDoc)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

// cleanNode recursively cleans nodes
func (c *Cleaner) cleanNode(n *html.Node) *html.Node {
	// If it's a tag that needs to be removed, return nil (but keep root node)
	if n.Type == html.ElementNode && c.removedTags[strings.ToLower(n.Data)] {
		return nil
	}

	// Create new node
	newNode := &html.Node{
		Type:     n.Type,
		DataAtom: n.DataAtom,
		Data:     n.Data,
		Attr:     c.filterAttrs(n),
	}

	// Recursively process child nodes
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		cleanedChild := c.cleanNode(child)
		if cleanedChild != nil {
			newNode.AppendChild(cleanedChild)
		}
	}

	// If node is completely removed (no child nodes and is element node), but keep text nodes
	if n.Type == html.ElementNode && newNode.FirstChild == nil {
		// Keep empty element nodes, may be useful for structure recognition
	}

	return newNode
}

// filterAttrs filters attributes
func (c *Cleaner) filterAttrs(n *html.Node) []html.Attribute {
	if n.Type != html.ElementNode {
		return n.Attr
	}

	tagName := strings.ToLower(n.Data)
	var filtered []html.Attribute

	for _, attr := range n.Attr {
		attrKey := strings.ToLower(attr.Key)
		shouldRemove := false
		
		// Check tag-specific attribute removal rules
		if tagAttrs, ok := c.removedAttrs[tagName]; ok {
			if remove, exists := tagAttrs[attrKey]; exists && remove {
				shouldRemove = true
			}
		}

		// Check global attribute removal rules (if tag-specific rules don't cover it)
		if !shouldRemove {
			if globalAttrs, ok := c.removedAttrs["*"]; ok {
				if remove, exists := globalAttrs[attrKey]; exists && remove {
					shouldRemove = true
				}
			}
		}

		if !shouldRemove {
			filtered = append(filtered, attr)
		}
	}

	return filtered
}

