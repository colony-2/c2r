package forge

import "testing"

func TestParseGitHubURI(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "secret")

	cfg, err := Parse("github://github.com/colony-2?token=env:GITHUB_TOKEN", "")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if cfg.Kind != "github" {
		t.Fatalf("Kind = %q, want github", cfg.Kind)
	}
	if cfg.ServerURL != "https://api.github.com" {
		t.Fatalf("ServerURL = %q, want https://api.github.com", cfg.ServerURL)
	}
	if cfg.Owner != "colony-2" {
		t.Fatalf("Owner = %q, want colony-2", cfg.Owner)
	}
	if cfg.Token != "secret" {
		t.Fatalf("Token was not resolved from env")
	}
	if cfg.Visibility != "private" {
		t.Fatalf("Visibility = %q, want private", cfg.Visibility)
	}
}

func TestParseGitHubCloudShortcut(t *testing.T) {
	cfg, err := Parse("github://colony-2", "literal:secret")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if cfg.ServerURL != "https://api.github.com" {
		t.Fatalf("ServerURL = %q, want https://api.github.com", cfg.ServerURL)
	}
	if cfg.Owner != "colony-2" {
		t.Fatalf("Owner = %q, want colony-2", cfg.Owner)
	}
}

func TestParseForgejoMapsToGitea(t *testing.T) {
	cfg, err := Parse("forgejo+http://git.internal:3000/team?visibility=public", "literal:secret")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if cfg.Kind != "gitea" {
		t.Fatalf("Kind = %q, want gitea", cfg.Kind)
	}
	if cfg.ServerURL != "http://git.internal:3000" {
		t.Fatalf("ServerURL = %q, want http://git.internal:3000", cfg.ServerURL)
	}
	if cfg.Owner != "team" {
		t.Fatalf("Owner = %q, want team", cfg.Owner)
	}
	if cfg.Visibility != "public" {
		t.Fatalf("Visibility = %q, want public", cfg.Visibility)
	}
}

func TestParseHTTPSRequiresKindWhenHostIsUnknown(t *testing.T) {
	_, err := Parse("https://git.internal/team", "literal:secret")
	if err == nil {
		t.Fatal("Parse returned nil error")
	}
}
