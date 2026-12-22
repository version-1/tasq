package tq

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

type workflowAddContent struct {
	Frontmatter map[string]any
	Body        string
	Checksum    string
}

func parseWorkflowAddContent(content string) (workflowAddContent, error) {
	frontMatter, body, ok := splitWorkflowContent(content)
	if !ok {
		return workflowAddContent{}, usageError("workflow front matter is required")
	}
	var parsed map[string]any
	if err := yaml.Unmarshal([]byte(frontMatter), &parsed); err != nil {
		return workflowAddContent{}, fmt.Errorf("parse workflow front matter: %w", err)
	}
	if parsed == nil {
		return workflowAddContent{}, usageError("workflow front matter must be a YAML object")
	}
	sum := sha256.Sum256([]byte(content))
	return workflowAddContent{
		Frontmatter: parsed,
		Body:        body,
		Checksum:    fmt.Sprintf("%x", sum),
	}, nil
}

func splitWorkflowContent(content string) (string, string, bool) {
	if !strings.HasPrefix(content, "---\n") {
		return "", "", false
	}
	rest := strings.TrimPrefix(content, "---\n")
	frontMatter, body, ok := strings.Cut(rest, "\n---\n")
	return frontMatter, body, ok
}
