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
