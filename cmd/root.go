package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type rootOptions struct {
	forgeURI string
	token    string
	json     bool
}

var rootOpts rootOptions

func newRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "c2r",
		Short: "Create and inspect git repositories across forge backends",
		Long: `c2r creates git repositories across forge backends through jenkins-x/go-scm.

Configure the target forge with C2R_FORGE or --forge:
  github://github.com/colony-2?token=env:GITHUB_TOKEN
  gitlab://gitlab.com/my-group?token=env:GITLAB_TOKEN
  gitea+http://localhost:3000/my-org?token=env:GITEA_TOKEN

When no forge URI is configured, c2r tries to infer one from the current
git repository remote for supported public hosts such as github.com,
gitlab.com, and codeberg.org.

Tokens can be provided through --token, C2R_TOKEN, or a token query value.
Token references support env:NAME, file:/path, literal:VALUE, or a raw value.
When no explicit token is set, c2r tries supported local auth sources such as
provider CLIs and git credential helpers.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.PersistentFlags().StringVar(&rootOpts.forgeURI, "forge", os.Getenv("C2R_FORGE"), "forge URI; defaults to C2R_FORGE, then current git remote")
	cmd.PersistentFlags().StringVar(&rootOpts.token, "token", os.Getenv("C2R_TOKEN"), "token value or reference; defaults to C2R_TOKEN")
	cmd.PersistentFlags().BoolVar(&rootOpts.json, "json", false, "write JSON output")

	cmd.AddCommand(newRepoCommand())
	cmd.AddCommand(newConfigCommand())
	return cmd
}

// Execute runs the CLI.
func Execute() {
	if err := newRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
