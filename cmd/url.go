package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// urlCmd represents the url command
var urlCmd = &cobra.Command{
	Use:   "url",
	Short: "Print the web URL",
	Long: `Print the web URL of the Git repository in the current working directory,
including the current branch path when there is one (e.g. https://github.com/zhaochunqi/git-open/tree/main).
The URL is printed bare, one per line, so it can be used in scripts.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		webURL, err := resolveURL()
		if err != nil {
			return err
		}

		fmt.Fprintln(cmd.OutOrStdout(), webURL)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(urlCmd)
}
