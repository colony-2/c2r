package forge

import (
	"context"
	"net/url"
	"os"
	"strings"
)

func fillLocalToken(cfg Config, runner commandRunner) Config {
	if cfg.Token != "" {
		return cfg
	}
	if runner == nil {
		runner = defaultCommandRunner{}
	}

	auth := authTarget(cfg)
	if auth.Host == "" {
		return cfg
	}

	if token, source := providerEnvToken(cfg.Kind, auth.Host); token != "" {
		cfg.Token = token
		cfg.TokenSource = source
		return cfg
	}

	if token, source := providerCLIToken(cfg.Kind, auth.Host, runner); token != "" {
		cfg.Token = token
		cfg.TokenSource = source
		return cfg
	}

	if token, source := gitCredentialToken(auth, cfg.Owner, cfg.Username, runner); token != "" {
		cfg.Token = token
		cfg.TokenSource = source
		return cfg
	}

	return cfg
}

type credentialTarget struct {
	Protocol string
	Host     string
}

func authTarget(cfg Config) credentialTarget {
	u, err := url.Parse(cfg.ServerURL)
	if err != nil {
		return credentialTarget{}
	}
	host := u.Host
	if cfg.Kind == "github" && strings.EqualFold(host, "api.github.com") {
		host = "github.com"
	}
	protocol := strings.ToLower(u.Scheme)
	if protocol == "" {
		protocol = "https"
	}
	return credentialTarget{Protocol: protocol, Host: host}
}

func providerEnvToken(kind, host string) (string, string) {
	var names []string
	switch kind {
	case "github":
		if strings.EqualFold(host, "github.com") {
			names = []string{"GH_TOKEN", "GITHUB_TOKEN"}
		} else {
			names = []string{"GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN"}
		}
	case "gitlab":
		names = []string{"GITLAB_TOKEN", "GLAB_TOKEN"}
	default:
		return "", ""
	}

	for _, name := range names {
		if token := strings.TrimSpace(os.Getenv(name)); token != "" {
			return token, "env:" + name
		}
	}
	return "", ""
}

func providerCLIToken(kind, host string, runner commandRunner) (string, string) {
	switch kind {
	case "github":
		token := runCredentialCommand(runner, "", nil, "", "gh", "auth", "token", "--hostname", host)
		if token != "" {
			return token, "gh:" + host
		}
	case "gitlab":
		token := runCredentialCommand(runner, "", nil, "", "glab", "auth", "token", "--hostname", host)
		if token != "" {
			return token, "glab:" + host
		}
	}
	return "", ""
}

func gitCredentialToken(target credentialTarget, owner, username string, runner commandRunner) (string, string) {
	inputs := []string{gitCredentialInput(target, owner, username)}
	if owner != "" {
		inputs = append(inputs, gitCredentialInput(target, "", username))
	}

	env := []string{
		"GIT_TERMINAL_PROMPT=0",
		"GCM_INTERACTIVE=never",
	}
	for _, input := range inputs {
		out := runCredentialCommand(runner, "", env, input, "git", "credential", "fill")
		if password := parseCredentialPassword(out); password != "" {
			return password, "git-credential:" + target.Host
		}
	}
	return "", ""
}

func gitCredentialInput(target credentialTarget, owner, username string) string {
	var b strings.Builder
	b.WriteString("protocol=")
	b.WriteString(target.Protocol)
	b.WriteString("\n")
	b.WriteString("host=")
	b.WriteString(target.Host)
	b.WriteString("\n")
	if owner != "" {
		b.WriteString("path=")
		b.WriteString(strings.Trim(owner, "/"))
		b.WriteString("\n")
	}
	if username != "" {
		b.WriteString("username=")
		b.WriteString(username)
		b.WriteString("\n")
	}
	b.WriteString("\n")
	return b.String()
}

func parseCredentialPassword(output string) string {
	for _, line := range strings.Split(output, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if ok && key == "password" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func runCredentialCommand(runner commandRunner, dir string, env []string, stdin string, name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	out, err := runner.Run(ctx, dir, env, stdin, name, args...)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}
