package cmd

import "github.com/spf13/cobra"

func newRepoCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "repo",
		Aliases: []string{"repository"},
		Short:   "Work with repositories",
	}

	cmd.AddCommand(newRepoCreateCommand())
	return cmd
}
