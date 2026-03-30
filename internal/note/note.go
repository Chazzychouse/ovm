package note

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/adrg/frontmatter"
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
	content := strings.ReplaceAll(string(data), "\r\n", "\n")

	fm := make(map[string]any)
	body, err := frontmatter.Parse(strings.NewReader(content), &fm)
	if err != nil {
		return Note{}, err
	}

	return Note{
		FilePath:    path,
		Title:       title,
		Frontmatter: fm,
		Body:        string(body),
	}, nil
}

func (n Note) Get(key string) (any, bool) {
	val, ok := n.Frontmatter[key]
	return val, ok
}

func FormatValue(val any) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = fmt.Sprint(item)
		}
		return strings.Join(parts, ", ")
	default:
		return fmt.Sprint(v)
	}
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
