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
