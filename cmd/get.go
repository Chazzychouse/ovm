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
