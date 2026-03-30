package note

import (
	"testing"
)

func TestParse_ValidFrontmatter(t *testing.T) {
	n, err := Parse("../../testdata/valid.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if n.Title != "valid" {
		t.Errorf("expected title %q, got %q", "valid", n.Title)
	}

	tags, ok := n.Frontmatter["tags"]
	if !ok {
		t.Fatal("expected tags in frontmatter")
	}
	tagList, ok := tags.([]any)
	if !ok {
		t.Fatalf("expected tags to be []any, got %T", tags)
	}
	if len(tagList) != 1 || tagList[0] != "billy/badass" {
		t.Errorf("unexpected tags: %v", tagList)
	}

	aliases, ok := n.Frontmatter["aliases"]
	if !ok {
		t.Fatal("expected aliases in frontmatter")
	}
	aliasList, ok := aliases.([]any)
	if !ok {
		t.Fatalf("expected aliases to be []any, got %T", aliases)
	}
	if len(aliasList) != 1 || aliasList[0] != "hello-world" {
		t.Errorf("unexpected aliases: %v", aliasList)
	}

	if n.Body == "" {
		t.Error("expected non-empty body")
	}
}

func TestParse_NoFrontmatter(t *testing.T) {
	n, err := Parse("../../testdata/no-frontmatter.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(n.Frontmatter) != 0 {
		t.Errorf("expected empty frontmatter, got %v", n.Frontmatter)
	}

	if n.Body == "" {
		t.Error("expected non-empty body")
	}
}

func TestParse_EmptyFile(t *testing.T) {
	n, err := Parse("../../testdata/empty.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(n.Frontmatter) != 0 {
		t.Errorf("expected empty frontmatter, got %v", n.Frontmatter)
	}

	if n.Body != "" {
		t.Errorf("expected empty body, got %q", n.Body)
	}
}

func TestGet_ExistingKey(t *testing.T) {
	n, err := Parse("../../testdata/valid.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	val, ok := n.Get("tags")
	if !ok {
		t.Fatal("expected key to exist")
	}
	tagList, ok := val.([]any)
	if !ok {
		t.Fatalf("expected []any, got %T", val)
	}
	if len(tagList) != 1 {
		t.Errorf("expected 1 tag, got %d", len(tagList))
	}
}

func TestGet_MissingKey(t *testing.T) {
	n, err := Parse("../../testdata/valid.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, ok := n.Get("nonexistent")
	if ok {
		t.Error("expected key to not exist")
	}
}

func TestListNotes(t *testing.T) {
	notes, err := ListNotes("../../testdata")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(notes) != 5 {
		t.Fatalf("expected 5 notes, got %d", len(notes))
	}

	titles := make(map[string]bool)
	for _, n := range notes {
		titles[n.Title] = true
	}

	for _, expected := range []string{"valid", "no-frontmatter", "empty", "frontmatter-no-trailing-newline", "crlf"} {
		if !titles[expected] {
			t.Errorf("expected note %q in list", expected)
		}
	}
}

func TestParse_FrontmatterNoTrailingNewline(t *testing.T) {
	n, err := Parse("../../testdata/frontmatter-no-trailing-newline.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	val, ok := n.Frontmatter["title"]
	if !ok {
		t.Fatal("expected title in frontmatter")
	}
	if val != "no trailing newline" {
		t.Errorf("expected %q, got %q", "no trailing newline", val)
	}

	if n.Body != "" {
		t.Errorf("expected empty body, got %q", n.Body)
	}
}

func TestParse_CRLF(t *testing.T) {
	n, err := Parse("../../testdata/crlf.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	val, ok := n.Frontmatter["title"]
	if !ok {
		t.Fatal("expected title in frontmatter")
	}
	if val != "crlf test" {
		t.Errorf("expected %q, got %q", "crlf test", val)
	}

	if n.Body == "" {
		t.Error("expected non-empty body")
	}
}

func TestListNotes_InvalidPath(t *testing.T) {
	_, err := ListNotes("/nonexistent/path")
	if err == nil {
		t.Error("expected error for invalid path")
	}
}
