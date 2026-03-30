package cmd

import (
	"fmt"
	"os"

	"github.com/chazzy/ovm/internal/styles"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "ovm",
	Short: "Obsidian vault manager",
	Long:  styles.Title.Render("ovm") + styles.Subtle.Render(" — manage your Obsidian vaults from the terminal"),
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, styles.Error.Render(err.Error()))
		os.Exit(1)
	}
}
