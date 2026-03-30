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
			name := fmt.Sprintf("%-30s", n.Title)
			tags := note.FormatValue(n.Frontmatter["tags"])
			aliases := note.FormatValue(n.Frontmatter["aliases"])

			if tags == "" {
				tags = styles.Subtle.Render(fmt.Sprintf("%-30s", "—"))
			} else {
				tags = fmt.Sprintf("%-30s", tags)
			}
			if aliases == "" {
				aliases = styles.Subtle.Render(fmt.Sprintf("%-30s", "—"))
			} else {
				aliases = fmt.Sprintf("%-30s", aliases)
			}

			fmt.Printf("%s %s %s\n", name, tags, aliases)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
