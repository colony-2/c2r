package forge

import "strings"

// ResolveOptions controls high-level forge resolution for CLI commands.
type ResolveOptions struct {
	ForgeURI      string
	TokenOverride string
	WorkDir       string

	runner commandRunner
}

// Resolve returns a Config from an explicit forge URI or, when unset, the
// current git repository remote. Missing tokens are filled from local auth when
// possible, but discovered tokens are never written back into the forge URI.
func Resolve(opts ResolveOptions) (Config, error) {
	runner := opts.runner
	if runner == nil {
		runner = defaultCommandRunner{}
	}

	rawURI := strings.TrimSpace(opts.ForgeURI)
	forgeSource := "explicit"
	if rawURI == "" {
		discovery, err := discoverForgeURI(opts.WorkDir, runner)
		if err != nil {
			return Config{}, err
		}
		rawURI = discovery.URI
		forgeSource = discovery.Source
	}

	cfg, err := Parse(rawURI, opts.TokenOverride)
	if err != nil {
		return Config{}, err
	}
	cfg.ForgeSource = forgeSource
	return fillLocalToken(cfg, runner), nil
}
