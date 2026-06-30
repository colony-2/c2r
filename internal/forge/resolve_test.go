package forge

import (
	"context"
	"errors"
	"strings"
	"testing"
)

var errCommandFailed = errors.New("command failed")

type fakeCommandRunner struct {
	responses map[string]fakeCommandResponse
	calls     []string
	inputs    map[string]string
}

type fakeCommandResponse struct {
	output string
	err    error
}

func (f *fakeCommandRunner) Run(_ context.Context, _ string, _ []string, stdin string, name string, args ...string) (string, error) {
	key := commandKey(name, args...)
	f.calls = append(f.calls, key)
	if f.inputs == nil {
		f.inputs = map[string]string{}
	}
	f.inputs[key] = stdin
	resp, ok := f.responses[key]
	if !ok {
		return "", errCommandFailed
	}
	return resp.output, resp.err
}

func commandKey(name string, args ...string) string {
	return name + " " + strings.Join(args, " ")
}

func clearProviderTokenEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"GH_TOKEN",
		"GITHUB_TOKEN",
		"GH_ENTERPRISE_TOKEN",
		"GITHUB_ENTERPRISE_TOKEN",
		"GITLAB_TOKEN",
		"GLAB_TOKEN",
	} {
		t.Setenv(name, "")
	}
}

func TestInferForgeURIFromRemote(t *testing.T) {
	tests := []struct {
		name      string
		remoteURL string
		wantURI   string
	}{
		{
			name:      "github scp",
			remoteURL: "git@github.com:colony-2/c2r.git",
			wantURI:   "github://github.com/colony-2",
		},
		{
			name:      "gitlab subgroup https",
			remoteURL: "https://gitlab.com/group/subgroup/service.git",
			wantURI:   "gitlab://gitlab.com/group/subgroup",
		},
		{
			name:      "gitlab subgroup ssh",
			remoteURL: "ssh://git@gitlab.com/group/subgroup/service.git",
			wantURI:   "gitlab://gitlab.com/group/subgroup",
		},
		{
			name:      "codeberg forgejo",
			remoteURL: "https://codeberg.org/team/project.git",
			wantURI:   "forgejo+https://codeberg.org/team",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			discovery, err := inferForgeURIFromRemote(tt.remoteURL)
			if err != nil {
				t.Fatalf("inferForgeURIFromRemote returned error: %v", err)
			}
			if discovery.URI != tt.wantURI {
				t.Fatalf("URI = %q, want %q", discovery.URI, tt.wantURI)
			}
		})
	}
}

func TestInferForgeURIFromRemoteRejectsUnknownHost(t *testing.T) {
	_, err := inferForgeURIFromRemote("git@git.internal:team/project.git")
	if err == nil {
		t.Fatal("inferForgeURIFromRemote returned nil error")
	}
	if !strings.Contains(err.Error(), "unsupported or private forge host") {
		t.Fatalf("error = %q, want unsupported host message", err.Error())
	}
}

func TestResolveInfersForgeAndGitHubTokenFromGH(t *testing.T) {
	clearProviderTokenEnv(t)
	runner := &fakeCommandRunner{
		responses: map[string]fakeCommandResponse{
			commandKey("git", "rev-parse", "--show-toplevel"):              {output: "/repo\n"},
			commandKey("git", "branch", "--show-current"):                  {output: "main\n"},
			commandKey("git", "config", "--get", "branch.main.pushRemote"): {err: errCommandFailed},
			commandKey("git", "config", "--get", "remote.pushDefault"):     {err: errCommandFailed},
			commandKey("git", "config", "--get", "branch.main.remote"):     {output: "origin\n"},
			commandKey("git", "remote", "get-url", "--push", "origin"):     {output: "git@github.com:colony-2/c2r.git\n"},
			commandKey("gh", "auth", "token", "--hostname", "github.com"):  {output: "secret\n"},
		},
	}

	cfg, err := Resolve(ResolveOptions{WorkDir: "/work", runner: runner})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if cfg.Kind != "github" || cfg.ServerURL != "https://api.github.com" || cfg.Owner != "colony-2" {
		t.Fatalf("resolved config = %#v, want github/api.github.com/colony-2", cfg.Redacted())
	}
	if cfg.Token != "secret" || cfg.TokenSource != "gh:github.com" {
		t.Fatalf("token/source = %q/%q, want secret/gh:github.com", cfg.Token, cfg.TokenSource)
	}
	if cfg.ForgeSource != "git:origin" {
		t.Fatalf("ForgeSource = %q, want git:origin", cfg.ForgeSource)
	}
}

func TestResolveUsesGitCredentialToken(t *testing.T) {
	clearProviderTokenEnv(t)
	runner := &fakeCommandRunner{
		responses: map[string]fakeCommandResponse{
			commandKey("git", "rev-parse", "--show-toplevel"):               {output: "/repo\n"},
			commandKey("git", "branch", "--show-current"):                   {output: "main\n"},
			commandKey("git", "config", "--get", "branch.main.pushRemote"):  {err: errCommandFailed},
			commandKey("git", "config", "--get", "remote.pushDefault"):      {err: errCommandFailed},
			commandKey("git", "config", "--get", "branch.main.remote"):      {output: "origin\n"},
			commandKey("git", "remote", "get-url", "--push", "origin"):      {output: "https://gitlab.com/group/subgroup/service.git\n"},
			commandKey("glab", "auth", "token", "--hostname", "gitlab.com"): {err: errCommandFailed},
			commandKey("git", "credential", "fill"):                         {output: "protocol=https\nhost=gitlab.com\nusername=user\npassword=credential-secret\n\n"},
		},
	}

	cfg, err := Resolve(ResolveOptions{runner: runner})
	if err != nil {
		t.Fatalf("Resolve returned error: %v", err)
	}
	if cfg.Kind != "gitlab" || cfg.Owner != "group/subgroup" {
		t.Fatalf("resolved config = %#v, want gitlab group/subgroup", cfg.Redacted())
	}
	if cfg.Token != "credential-secret" || cfg.TokenSource != "git-credential:gitlab.com" {
		t.Fatalf("token/source = %q/%q, want credential-secret/git-credential:gitlab.com", cfg.Token, cfg.TokenSource)
	}
	if input := runner.inputs[commandKey("git", "credential", "fill")]; !strings.Contains(input, "path=group/subgroup") {
		t.Fatalf("git credential input = %q, want path=group/subgroup", input)
	}
}
