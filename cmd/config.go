package cmd

import (
	"encoding/json"
	"fmt"

	"github.com/colony-2/c2r/internal/forge"
	"github.com/spf13/cobra"
)

func newConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Inspect c2r forge configuration",
	}

	cmd.AddCommand(newConfigInspectCommand())
	return cmd
}

func newConfigInspectCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "inspect",
		Short: "Parse and display the resolved forge configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := forge.Resolve(forge.ResolveOptions{
				ForgeURI:      rootOpts.forgeURI,
				TokenOverride: rootOpts.token,
			})
			if err != nil {
				return err
			}
			out := cfg.Redacted()
			if rootOpts.json {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(out)
			}
			tokenState := "unset"
			if out.TokenSet {
				tokenState = "set"
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "kind=%s server=%s owner=%s visibility=%s token=%s token_source=%s forge_source=%s\n",
				out.Kind, out.ServerURL, out.Owner, out.Visibility, tokenState, out.TokenSource, out.ForgeSource)
			return err
		},
	}
}
