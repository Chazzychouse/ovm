# OVM Note Reading — Design Spec

## Overview

Add read-only note management to ovm: vault discovery, markdown/frontmatter parsing, and three commands for listing, inspecting, and querying notes in an Obsidian vault.

## Vault Discovery

- Persistent flag `--vault` / `-v` on the root command
- Defaults to current working directory
- Validates that the path exists and contains a `.obsidian/` directory
- Produces a clear error if validation fails (e.g., "not an Obsidian vault: missing .obsidian/ directory")

## `internal/note` Package

### `Note` Struct

```go
type Note struct {
    FilePath    string
    Title       string         // filename without .md extension
    Frontmatter map[string]any // parsed YAML frontmatter
    Body        string         // everything after the frontmatter
}
```

### Functions

- `Parse(filepath string) (Note, error)` — reads a markdown file, splits frontmatter from body using `---` delimiters, parses YAML into `map[string]any`. If no frontmatter is present, returns an empty map and the full content as body.
- `ListNotes(vaultPath string) ([]Note, error)` — globs `*.md` in the vault root (non-recursive), parses each file via `Parse`.
- `(n Note) Get(key string) (any, bool)` — returns a frontmatter value by key and whether it exists.

### Frontmatter Parsing

- Uses `gopkg.in/yaml.v3`
- Frontmatter is detected by `---` on the first line, closed by a second `---`
- Files without frontmatter are valid — empty map, full content as body

## Commands

### `ovm list`

- Scans the vault for `.md` files (non-recursive)
- Displays a styled table with columns: **Name**, **Tags**, **Aliases**
- Name is the filename without `.md`
- Tags and aliases are read from frontmatter (`tags` and `aliases` keys)
- Empty fields displayed with subtle/dim styling
- Uses Lipgloss for styled output consistent with existing `internal/styles`

### `ovm info <note>`

- Accepts a note name (with or without `.md` extension)
- Displays all frontmatter properties as styled key-value pairs
- Shows a body preview (first ~10 lines) below the frontmatter
- Error if the note is not found

### `ovm get <key> <note>`

- Accepts a frontmatter key and a note name
- Prints the value of that frontmatter property
- For list values (e.g., tags), prints each item on its own line
- For scalar values, prints the value directly
- Error if the note is not found or the key does not exist

## Dependencies

- `gopkg.in/yaml.v3` — YAML frontmatter parsing
- Existing: `charmbracelet/lipgloss`, `spf13/cobra`

## Out of Scope

- Writing/editing frontmatter (set, delete commands)
- Recursive directory scanning
- Note search/filtering
- CSS snippet management
