package forge

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path"
	"strings"
	"time"
)

const commandTimeout = 2 * time.Second

type Discovery struct {
	URI        string `json:"uri"`
	RepoRoot   string `json:"repo_root,omitempty"`
	RemoteName string `json:"remote_name,omitempty"`
	RemoteURL  string `json:"remote_url,omitempty"`
	Source     string `json:"source"`
}

type remoteURLParts struct {
	Scheme string
	Host   string
	Path   string
}

func discoverForgeURI(workDir string, runner commandRunner) (Discovery, error) {
	if runner == nil {
		runner = defaultCommandRunner{}
	}

	root, err := gitOutput(workDir, runner, "rev-parse", "--show-toplevel")
	if err != nil {
		return Discovery{}, errors.New("forge URI is required; set --forge or C2R_FORGE, or run c2r from a git repository with a supported remote")
	}
	root = strings.TrimSpace(root)

	remote, err := selectRemote(root, runner)
	if err != nil {
		return Discovery{}, err
	}

	remoteURL, err := remoteGetURL(root, runner, remote)
	if err != nil {
		return Discovery{}, fmt.Errorf("read git remote %q URL: %w", remote, err)
	}

	discovery, err := inferForgeURIFromRemote(remoteURL)
	if err != nil {
		return Discovery{}, fmt.Errorf("infer forge from git remote %q (%s): %w", remote, redactRemoteURL(remoteURL), err)
	}
	discovery.RepoRoot = root
	discovery.RemoteName = remote
	discovery.RemoteURL = redactRemoteURL(remoteURL)
	discovery.Source = "git:" + remote
	return discovery, nil
}

func selectRemote(repoRoot string, runner commandRunner) (string, error) {
	branch := strings.TrimSpace(gitOutputOrEmpty(repoRoot, runner, "branch", "--show-current"))
	if branch != "" {
		if remote := strings.TrimSpace(gitOutputOrEmpty(repoRoot, runner, "config", "--get", "branch."+branch+".pushRemote")); remote != "" {
			return remote, nil
		}
	}
	if remote := strings.TrimSpace(gitOutputOrEmpty(repoRoot, runner, "config", "--get", "remote.pushDefault")); remote != "" {
		return remote, nil
	}
	if branch != "" {
		if remote := strings.TrimSpace(gitOutputOrEmpty(repoRoot, runner, "config", "--get", "branch."+branch+".remote")); remote != "" && remote != "." {
			return remote, nil
		}
	}

	remotesOutput, err := gitOutput(repoRoot, runner, "remote")
	if err != nil {
		return "", fmt.Errorf("list git remotes: %w", err)
	}
	remotes := splitNonEmptyLines(remotesOutput)
	if containsString(remotes, "origin") {
		return "origin", nil
	}
	if len(remotes) == 1 {
		return remotes[0], nil
	}
	if len(remotes) == 0 {
		return "", errors.New("git repository has no remotes; set --forge or C2R_FORGE")
	}
	return "", fmt.Errorf("git repository has multiple remotes (%s); set --forge or C2R_FORGE", strings.Join(remotes, ", "))
}

func remoteGetURL(repoRoot string, runner commandRunner, remote string) (string, error) {
	if out, err := gitOutput(repoRoot, runner, "remote", "get-url", "--push", remote); err == nil && strings.TrimSpace(out) != "" {
		return strings.TrimSpace(out), nil
	}
	out, err := gitOutput(repoRoot, runner, "remote", "get-url", remote)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

func inferForgeURIFromRemote(rawRemoteURL string) (Discovery, error) {
	parts, err := parseRemoteURL(rawRemoteURL)
	if err != nil {
		return Discovery{}, err
	}

	repoPath := normalizeRepoPath(parts.Path)
	pathParts := strings.Split(repoPath, "/")
	if len(pathParts) < 2 {
		return Discovery{}, fmt.Errorf("remote path %q does not include owner and repository", repoPath)
	}
	owner := strings.Join(pathParts[:len(pathParts)-1], "/")
	host := strings.ToLower(parts.Host)
	hostWithoutPort := host
	if h, _, ok := strings.Cut(host, ":"); ok {
		hostWithoutPort = h
	}

	switch hostWithoutPort {
	case "github.com", "api.github.com":
		return Discovery{URI: "github://github.com/" + escapeOwnerPath(owner)}, nil
	case "gitlab.com":
		return Discovery{URI: "gitlab://gitlab.com/" + escapeOwnerPath(owner)}, nil
	case "codeberg.org":
		return Discovery{URI: "forgejo+https://codeberg.org/" + escapeOwnerPath(owner)}, nil
	default:
		return Discovery{}, fmt.Errorf("unsupported or private forge host %q; set --forge or C2R_FORGE with kind=github, kind=gitlab, kind=gitea, or kind=forgejo", parts.Host)
	}
}

func parseRemoteURL(raw string) (remoteURLParts, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return remoteURLParts{}, errors.New("remote URL is empty")
	}
	if parts, ok := parseSCPRemoteURL(raw); ok {
		return parts, nil
	}

	u, err := url.Parse(raw)
	if err != nil {
		return remoteURLParts{}, fmt.Errorf("parse remote URL: %w", err)
	}
	if u.Scheme == "" || u.Host == "" {
		return remoteURLParts{}, fmt.Errorf("remote URL %q is not a supported git remote URL", redactRemoteURL(raw))
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "ssh", "git":
	default:
		return remoteURLParts{}, fmt.Errorf("remote URL scheme %q is not supported for forge discovery", u.Scheme)
	}
	return remoteURLParts{
		Scheme: strings.ToLower(u.Scheme),
		Host:   u.Host,
		Path:   u.EscapedPath(),
	}, nil
}

func parseSCPRemoteURL(raw string) (remoteURLParts, bool) {
	if strings.Contains(raw, "://") || strings.HasPrefix(raw, "/") {
		return remoteURLParts{}, false
	}
	colon := strings.Index(raw, ":")
	if colon <= 0 {
		return remoteURLParts{}, false
	}
	if slash := strings.Index(raw, "/"); slash >= 0 && slash < colon {
		return remoteURLParts{}, false
	}

	left := raw[:colon]
	repoPath := raw[colon+1:]
	if repoPath == "" {
		return remoteURLParts{}, false
	}
	if _, host, ok := strings.Cut(left, "@"); ok {
		left = host
	}
	if left == "" {
		return remoteURLParts{}, false
	}
	return remoteURLParts{Scheme: "ssh", Host: left, Path: repoPath}, true
}

func normalizeRepoPath(value string) string {
	value = strings.TrimSpace(value)
	if unescaped, err := url.PathUnescape(value); err == nil {
		value = unescaped
	}
	value = strings.Trim(value, "/")
	value = strings.TrimSuffix(value, ".git")
	value = path.Clean("/" + value)
	value = strings.Trim(value, "/")
	if value == "." {
		return ""
	}
	return value
}

func escapeOwnerPath(owner string) string {
	parts := strings.Split(owner, "/")
	for i, part := range parts {
		parts[i] = url.PathEscape(part)
	}
	return strings.Join(parts, "/")
}

func redactRemoteURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return raw
	}
	if parts, ok := parseSCPRemoteURL(raw); ok {
		return parts.Host + ":" + normalizeRepoPath(parts.Path)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	u.User = nil
	return u.String()
}

func gitOutput(workDir string, runner commandRunner, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
	defer cancel()
	return runner.Run(ctx, workDir, nil, "", "git", args...)
}

func gitOutputOrEmpty(workDir string, runner commandRunner, args ...string) string {
	out, err := gitOutput(workDir, runner, args...)
	if err != nil {
		return ""
	}
	return out
}

func splitNonEmptyLines(value string) []string {
	lines := strings.Split(value, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
