package note

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type Note struct {
	FilePath    string
	Title       string
	Frontmatter map[string]any
	Body        string
}

func Parse(path string) (Note, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Note{}, err
	}

	title := strings.TrimSuffix(filepath.Base(path), ".md")
	content := string(data)
	frontmatter := make(map[string]any)
	body := content

	if hasFrontmatter(content) {
		end := strings.Index(content[4:], "\n---\n")
		if end != -1 {
			yamlStr := content[4 : 4+end]
			if err := yaml.Unmarshal([]byte(yamlStr), &frontmatter); err != nil {
				return Note{}, err
			}
			body = content[4+end+5:]
		}
	}

	return Note{
		FilePath:    path,
		Title:       title,
		Frontmatter: frontmatter,
		Body:        body,
	}, nil
}

func (n Note) Get(key string) (any, bool) {
	val, ok := n.Frontmatter[key]
	return val, ok
}

func ListNotes(vaultPath string) ([]Note, error) {
	if _, err := os.Stat(vaultPath); err != nil {
		return nil, err
	}

	pattern := filepath.Join(vaultPath, "*.md")
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return nil, err
	}

	var notes []Note
	for _, match := range matches {
		n, err := Parse(match)
		if err != nil {
			return nil, fmt.Errorf("parsing %s: %w", match, err)
		}
		notes = append(notes, n)
	}

	return notes, nil
}

func hasFrontmatter(content string) bool {
	return strings.HasPrefix(content, "---\n")
}
