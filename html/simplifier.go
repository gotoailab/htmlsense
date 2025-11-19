package html

import (
	"bytes"
	"strings"

	"golang.org/x/net/html"
)

// Simplifier is responsible for simplifying HTML structure to make it more suitable for LLM analysis
type Simplifier struct {
	cleaner *Cleaner
}

// NewSimplifier creates a new HTML simplifier
func NewSimplifier() *Simplifier {
	return &Simplifier{
		cleaner: NewCleaner(),
	}
}

// Simplify simplifies HTML document
func (s *Simplifier) Simplify(htmlContent string) (string, error) {
	// First clean HTML
	cleaned, err := s.cleaner.Clean(htmlContent)
	if err != nil {
		return "", err
	}

	// Parse cleaned HTML
	doc, err := html.Parse(strings.NewReader(cleaned))
	if err != nil {
		return "", err
	}

	// Further simplify: remove blank text nodes, compress structure
	simplifiedDoc := s.simplifyNode(doc)

	// Convert to string
	var buf bytes.Buffer
	err = html.Render(&buf, simplifiedDoc)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

// simplifyNode recursively simplifies nodes
func (s *Simplifier) simplifyNode(n *html.Node) *html.Node {
	// If it's a text node, check if it's empty
	if n.Type == html.TextNode {
		text := strings.TrimSpace(n.Data)
		if text == "" {
			return nil
		}
		return &html.Node{
			Type: html.TextNode,
			Data: text,
		}
	}

	// Create new node
	newNode := &html.Node{
		Type:     n.Type,
		DataAtom: n.DataAtom,
		Data:     n.Data,
		Attr:     n.Attr,
	}

	// Recursively process child nodes
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		simplifiedChild := s.simplifyNode(child)
		if simplifiedChild != nil {
			newNode.AppendChild(simplifiedChild)
		}
	}

	// If node has no child nodes and is an element node, keep it (may be a self-closing tag)
	return newNode
}

