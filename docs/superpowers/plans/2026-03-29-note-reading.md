# Note Reading Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add read-only note management to ovm — vault discovery, frontmatter parsing, and commands for listing/inspecting/querying notes.

**Architecture:** Single `internal/note` package handles all markdown parsing and frontmatter extraction. Three new Cobra commands (`list`, `info`, `get`) in `cmd/`. Vault path resolved via `--vault`/`-v` persistent flag on the root command, defaulting to cwd.

**Tech Stack:** Go 1.26, Cobra, Lipgloss v2, gopkg.in/yaml.v3

---

## File Structure

| Action | File | Responsibility |
|--------|------|----------------|
| Create | `internal/note/note.go` | Note struct, Parse, ListNotes, Get |
| Create | `internal/note/note_test.go` | Tests for parsing, listing, getting |
| Create | `testdata/valid.md` | Test fixture: note with frontmatter |
| Create | `testdata/no-frontmatter.md` | Test fixture: note without frontmatter |
| Create | `testdata/empty.md` | Test fixture: empty file |
| Modify | `cmd/root.go` | Add `--vault`/`-v` flag with validation |
| Create | `cmd/list.go` | `ovm list` command |
| Create | `cmd/info.go` | `ovm info <note>` command |
| Create | `cmd/get.go` | `ovm get <key> <note>` command |

---

### Task 1: Add yaml.v3 dependency

**Files:**
- Modify: `go.mod`

- [ ] **Step 1: Add the dependency**

Run:
```bash
cd /home/chazzy/projects/ovm && go get gopkg.in/yaml.v3
```

- [ ] **Step 2: Verify it was added**

Run:
```bash
grep yaml go.mod
```
Expected: `gopkg.in/yaml.v3 v3.x.x`

- [ ] **Step 3: Commit**

```bash
git add go.mod go.sum
git commit -m "chore: add gopkg.in/yaml.v3 dependency"
```

---

### Task 2: Create test fixtures

**Files:**
- Create: `testdata/valid.md`
- Create: `testdata/no-frontmatter.md`
- Create: `testdata/empty.md`

- [ ] **Step 1: Create testdata directory and fixtures**

Create `testdata/valid.md`:
```markdown
---
aliases:
  - hello-world
tags:
  - billy/badass
cssclasses:
  - wide-page
---
# Hello World

This is a test note with frontmatter.
```

Create `testdata/no-frontmatter.md`:
```markdown
# No Frontmatter

This note has no YAML frontmatter at all.
```

Create `testdata/empty.md` as an empty file.

- [ ] **Step 2: Commit**

```bash
git add testdata/
git commit -m "test: add note parsing test fixtures"
```

---

### Task 3: Implement Note struct and Parse function (TDD)

**Files:**
- Create: `internal/note/note.go`
- Create: `internal/note/note_test.go`

- [ ] **Step 1: Write failing tests for Parse**

Create `internal/note/note_test.go`:
```go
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run:
```bash
cd /home/chazzy/projects/ovm && go test ./internal/note/...
```
Expected: compilation error — package doesn't exist yet.

- [ ] **Step 3: Implement Note struct and Parse**

Create `internal/note/note.go`:
```go
package note

import (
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

	if strings.HasPrefix(content, "---\n") {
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
```

- [ ] **Step 4: Run tests to verify they pass**

Run:
```bash
cd /home/chazzy/projects/ovm && go test ./internal/note/... -v
```
Expected: all 3 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/note/ testdata/
git commit -m "feat: add Note struct and Parse function with tests"
```

---

### Task 4: Implement Get method (TDD)

**Files:**
- Modify: `internal/note/note.go`
- Modify: `internal/note/note_test.go`

- [ ] **Step 1: Write failing test for Get**

Append to `internal/note/note_test.go`:
```go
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
```

- [ ] **Step 2: Run tests to verify they fail**

Run:
```bash
cd /home/chazzy/projects/ovm && go test ./internal/note/... -v
```
Expected: compilation error — `n.Get` undefined.

- [ ] **Step 3: Implement Get**

Add to `internal/note/note.go`:
```go
func (n Note) Get(key string) (any, bool) {
	val, ok := n.Frontmatter[key]
	return val, ok
}
```

- [ ] **Step 4: Run tests to verify they pass**

Run:
```bash
cd /home/chazzy/projects/ovm && go test ./internal/note/... -v
```
Expected: all 5 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/note/
git commit -m "feat: add Get method for frontmatter lookup"
```

---

### Task 5: Implement ListNotes (TDD)

**Files:**
- Modify: `internal/note/note.go`
- Modify: `internal/note/note_test.go`

- [ ] **Step 1: Write failing test for ListNotes**

Append to `internal/note/note_test.go`:
```go
func TestListNotes(t *testing.T) {
	notes, err := ListNotes("../../testdata")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(notes) != 3 {
		t.Fatalf("expected 3 notes, got %d", len(notes))
	}

	titles := make(map[string]bool)
	for _, n := range notes {
		titles[n.Title] = true
	}

	for _, expected := range []string{"valid", "no-frontmatter", "empty"} {
		if !titles[expected] {
			t.Errorf("expected note %q in list", expected)
		}
	}
}

func TestListNotes_InvalidPath(t *testing.T) {
	_, err := ListNotes("/nonexistent/path")
	if err == nil {
		t.Error("expected error for invalid path")
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run:
```bash
cd /home/chazzy/projects/ovm && go test ./internal/note/... -v
```
Expected: compilation error — `ListNotes` undefined.

- [ ] **Step 3: Implement ListNotes**

Add to `internal/note/note.go`:
```go
func ListNotes(vaultPath string) ([]Note, error) {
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
```

Also add `"fmt"` to the imports in `note.go`.

- [ ] **Step 4: Run tests to verify they pass**

Run:
```bash
cd /home/chazzy/projects/ovm && go test ./internal/note/... -v
```
Expected: all 7 tests PASS.

- [ ] **Step 5: Commit**

```bash
git add internal/note/
git commit -m "feat: add ListNotes to scan vault for markdown files"
```

---

### Task 6: Add --vault/-v flag to root command

**Files:**
- Modify: `cmd/root.go`

- [ ] **Step 1: Add the persistent flag with validation**

Replace the contents of `cmd/root.go` with:
```go
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/chazzy/ovm/internal/styles"
	"github.com/spf13/cobra"
)

var vaultPath string

var rootCmd = &cobra.Command{
	Use:   "ovm",
	Short: "Obsidian vault manager",
	Long:  styles.Title.Render("ovm") + styles.Subtle.Render(" — manage your Obsidian vaults from the terminal"),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Name() == "version" {
			return nil
		}

		info, err := os.Stat(filepath.Join(vaultPath, ".obsidian"))
		if err != nil || !info.IsDir() {
			return fmt.Errorf("not an Obsidian vault: missing .obsidian/ directory in %s", vaultPath)
		}

		return nil
	},
}

func init() {
	cwd, _ := os.Getwd()
	rootCmd.PersistentFlags().StringVarP(&vaultPath, "vault", "v", cwd, "path to Obsidian vault")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, styles.Error.Render(err.Error()))
		os.Exit(1)
	}
}
```

- [ ] **Step 2: Verify it builds**

Run:
```bash
cd /home/chazzy/projects/ovm && go build .
```
Expected: no errors.

- [ ] **Step 3: Test the flag manually**

Run:
```bash
cd /home/chazzy/projects/ovm && ./ovm version
```
Expected: prints version (no vault validation for version command).

Run:
```bash
cd /home/chazzy/projects/ovm && ./ovm list
```
Expected: error about missing `.obsidian/` directory (since cwd is the project root, not a vault).

Run:
```bash
cd /home/chazzy/projects/ovm && ./ovm -v ./ovm-vault list
```
Expected: no vault validation error (the `list` command doesn't exist yet, so cobra will show help or an unknown command error — that's fine, we just want the vault check to pass).

- [ ] **Step 4: Commit**

```bash
git add cmd/root.go
git commit -m "feat: add --vault/-v persistent flag with .obsidian validation"
```

---

### Task 7: Implement `ovm list` command

**Files:**
- Create: `cmd/list.go`

- [ ] **Step 1: Create the list command**

Create `cmd/list.go`:
```go
package cmd

import (
	"fmt"
	"strings"

	"github.com/chazzy/ovm/internal/note"
	"github.com/chazzy/ovm/internal/styles"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List notes in the vault",
	RunE: func(cmd *cobra.Command, args []string) error {
		notes, err := note.ListNotes(vaultPath)
		if err != nil {
			return err
		}

		if len(notes) == 0 {
			fmt.Println(styles.Subtle.Render("No notes found."))
			return nil
		}

		header := fmt.Sprintf("%-30s %-30s %-30s", "Name", "Tags", "Aliases")
		fmt.Println(styles.Bold.Render(header))
		fmt.Println(styles.Subtle.Render(strings.Repeat("─", 90)))

		for _, n := range notes {
			name := n.Title
			tags := formatList(n.Frontmatter["tags"])
			aliases := formatList(n.Frontmatter["aliases"])

			if tags == "" {
				tags = styles.Subtle.Render("—")
			}
			if aliases == "" {
				aliases = styles.Subtle.Render("—")
			}

			fmt.Printf("%-30s %-30s %-30s\n", name, tags, aliases)
		}

		return nil
	},
}

func formatList(val any) string {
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

func init() {
	rootCmd.AddCommand(listCmd)
}
```

- [ ] **Step 2: Build and test manually**

Run:
```bash
cd /home/chazzy/projects/ovm && go build . && ./ovm -v ./ovm-vault list
```
Expected: table showing "Hello World" with tags `billy/badass` and aliases `hello-world`, and "suck-it-bitch" with dashes for empty fields.

- [ ] **Step 3: Commit**

```bash
git add cmd/list.go
git commit -m "feat: add ovm list command with styled table output"
```

---

### Task 8: Implement `ovm info <note>` command

**Files:**
- Create: `cmd/info.go`

- [ ] **Step 1: Create the info command**

Create `cmd/info.go`:
```go
package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/chazzy/ovm/internal/note"
	"github.com/chazzy/ovm/internal/styles"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info <note>",
	Short: "Show note details",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		if !strings.HasSuffix(name, ".md") {
			name += ".md"
		}

		path := filepath.Join(vaultPath, name)
		n, err := note.Parse(path)
		if err != nil {
			return fmt.Errorf("could not read note %q: %w", args[0], err)
		}

		fmt.Println(styles.Title.Render(n.Title))
		fmt.Println()

		if len(n.Frontmatter) > 0 {
			fmt.Println(styles.Bold.Render("Frontmatter"))
			fmt.Println(styles.Subtle.Render(strings.Repeat("─", 40)))
			for key, val := range n.Frontmatter {
				valStr := formatValue(val)
				fmt.Printf("  %s: %s\n", styles.Bold.Render(key), valStr)
			}
			fmt.Println()
		} else {
			fmt.Println(styles.Subtle.Render("No frontmatter."))
			fmt.Println()
		}

		if n.Body != "" {
			fmt.Println(styles.Bold.Render("Preview"))
			fmt.Println(styles.Subtle.Render(strings.Repeat("─", 40)))
			lines := strings.SplitN(n.Body, "\n", 11)
			if len(lines) > 10 {
				lines = lines[:10]
			}
			for _, line := range lines {
				fmt.Println("  " + line)
			}
		}

		return nil
	},
}

func formatValue(val any) string {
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

func init() {
	rootCmd.AddCommand(infoCmd)
}
```

- [ ] **Step 2: Build and test manually**

Run:
```bash
cd /home/chazzy/projects/ovm && go build . && ./ovm -v ./ovm-vault info "Hello World"
```
Expected: shows title "Hello World", frontmatter (aliases, tags), and body preview.

Run:
```bash
cd /home/chazzy/projects/ovm && ./ovm -v ./ovm-vault info suck-it-bitch
```
Expected: shows title, "No frontmatter.", and empty/minimal body.

- [ ] **Step 3: Commit**

```bash
git add cmd/info.go
git commit -m "feat: add ovm info command to show note details"
```

---

### Task 9: Implement `ovm get <key> <note>` command

**Files:**
- Create: `cmd/get.go`

- [ ] **Step 1: Create the get command**

Create `cmd/get.go`:
```go
package cmd

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/chazzy/ovm/internal/note"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get <key> <note>",
	Short: "Get a frontmatter property",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		key := args[0]
		name := args[1]
		if !strings.HasSuffix(name, ".md") {
			name += ".md"
		}

		path := filepath.Join(vaultPath, name)
		n, err := note.Parse(path)
		if err != nil {
			return fmt.Errorf("could not read note %q: %w", args[1], err)
		}

		val, ok := n.Get(key)
		if !ok {
			return fmt.Errorf("key %q not found in %q", key, args[1])
		}

		switch v := val.(type) {
		case []any:
			for _, item := range v {
				fmt.Println(item)
			}
		default:
			fmt.Println(v)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(getCmd)
}
```

- [ ] **Step 2: Build and test manually**

Run:
```bash
cd /home/chazzy/projects/ovm && go build . && ./ovm -v ./ovm-vault get tags "Hello World"
```
Expected:
```
billy/badass
```

Run:
```bash
cd /home/chazzy/projects/ovm && ./ovm -v ./ovm-vault get aliases "Hello World"
```
Expected:
```
hello-world
```

Run:
```bash
cd /home/chazzy/projects/ovm && ./ovm -v ./ovm-vault get nonexistent "Hello World"
```
Expected: error message about key not found.

- [ ] **Step 3: Commit**

```bash
git add cmd/get.go
git commit -m "feat: add ovm get command for frontmatter property lookup"
```
