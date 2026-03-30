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
