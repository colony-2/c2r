package forge

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const defaultVisibility = "private"

// Config is the resolved forge connection used by commands.
type Config struct {
	Kind        string `json:"kind"`
	ServerURL   string `json:"server_url"`
	Owner       string `json:"owner,omitempty"`
	Visibility  string `json:"visibility"`
	Token       string `json:"-"`
	TokenSource string `json:"-"`
	Username    string `json:"username,omitempty"`
	ForgeSource string `json:"-"`
}

// RedactedConfig is safe to write to command output.
type RedactedConfig struct {
	Kind        string `json:"kind"`
	ServerURL   string `json:"server_url"`
	Owner       string `json:"owner,omitempty"`
	Visibility  string `json:"visibility"`
	TokenSet    bool   `json:"token_set"`
	TokenSource string `json:"token_source"`
	Username    string `json:"username,omitempty"`
	ForgeSource string `json:"forge_source,omitempty"`
}

// Redacted returns a copy of the config safe for command output.
func (c Config) Redacted() RedactedConfig {
	return RedactedConfig{
		Kind:        c.Kind,
		ServerURL:   c.ServerURL,
		Owner:       c.Owner,
		Visibility:  c.Visibility,
		TokenSet:    c.Token != "",
		TokenSource: c.TokenSource,
		Username:    c.Username,
		ForgeSource: c.ForgeSource,
	}
}

// Parse resolves a c2r forge URI plus an optional token override.
func Parse(rawURI, tokenOverride string) (Config, error) {
	if strings.TrimSpace(rawURI) == "" {
		return Config{}, errors.New("forge URI is required; set --forge or C2R_FORGE")
	}

	u, err := url.Parse(strings.TrimSpace(rawURI))
	if err != nil {
		return Config{}, fmt.Errorf("parse forge URI: %w", err)
	}
	if u.Scheme == "" {
		return Config{}, errors.New("forge URI must include a scheme such as github://, gitlab://, gitea://, or forgejo://")
	}

	query := u.Query()
	kind, serverScheme, err := kindFromURI(u, query)
	if err != nil {
		return Config{}, err
	}

	owner, serverURL, err := ownerAndServerFromURI(u, kind, serverScheme, query)
	if err != nil {
		return Config{}, err
	}
	if v := strings.TrimSpace(query.Get("owner")); v != "" {
		owner = strings.Trim(v, "/")
	}

	visibility := strings.ToLower(strings.TrimSpace(query.Get("visibility")))
	if visibility == "" {
		visibility = visibilityFromPrivate(query.Get("private"))
	}
	if visibility == "" {
		visibility = defaultVisibility
	}

	tokenRef := strings.TrimSpace(tokenOverride)
	if tokenRef == "" {
		tokenRef = strings.TrimSpace(query.Get("token"))
	}
	if tokenRef == "" {
		tokenRef = strings.TrimSpace(query.Get("token_env"))
		if tokenRef != "" {
			tokenRef = "env:" + tokenRef
		}
	}
	token, tokenSource, err := resolveToken(tokenRef)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Kind:        kind,
		ServerURL:   serverURL,
		Owner:       owner,
		Visibility:  visibility,
		Token:       token,
		TokenSource: tokenSource,
		Username:    strings.TrimSpace(query.Get("username")),
	}, nil
}

func kindFromURI(u *url.URL, query url.Values) (kind, serverScheme string, err error) {
	scheme := strings.ToLower(u.Scheme)
	serverScheme = "https"

	if left, right, ok := strings.Cut(scheme, "+"); ok {
		scheme = left
		switch right {
		case "http", "https":
			serverScheme = right
		default:
			return "", "", fmt.Errorf("unsupported server scheme %q in forge URI", right)
		}
	}

	if scheme == "http" || scheme == "https" {
		serverScheme = scheme
		kind = strings.ToLower(strings.TrimSpace(query.Get("kind")))
		if kind == "" {
			kind = inferKindFromHost(u.Hostname())
		}
		if kind == "" {
			return "", "", errors.New("http forge URIs require kind=github, kind=gitlab, kind=gitea, or kind=forgejo")
		}
		normalized, err := normalizeKind(kind)
		return normalized, serverScheme, err
	}

	kind = scheme
	if v := strings.TrimSpace(query.Get("kind")); v != "" && !strings.EqualFold(v, kind) {
		return "", "", fmt.Errorf("forge URI scheme %q conflicts with kind=%q", kind, v)
	}
	normalized, err := normalizeKind(kind)
	return normalized, serverScheme, err
}

func normalizeKind(kind string) (string, error) {
	kind = strings.ToLower(strings.TrimSpace(kind))
	switch kind {
	case "github", "gitlab", "gitea":
		return kind, nil
	case "forgejo":
		return "gitea", nil
	default:
		return "", fmt.Errorf("unsupported forge kind %q; supported kinds are github, gitlab, gitea, and forgejo", kind)
	}
}

func ownerAndServerFromURI(u *url.URL, kind, serverScheme string, query url.Values) (owner, serverURL string, err error) {
	path := strings.Trim(u.EscapedPath(), "/")
	if path != "" {
		unescaped, err := url.PathUnescape(path)
		if err != nil {
			return "", "", fmt.Errorf("parse owner path: %w", err)
		}
		owner = strings.Trim(unescaped, "/")
	}

	host := u.Host
	if host == "" && (u.Scheme == "http" || u.Scheme == "https") {
		return "", "", errors.New("forge URI must include a host")
	}

	if usesCloudDefault(kind, host, owner) {
		owner = host
		host = ""
	}

	if explicit := strings.TrimSpace(query.Get("server")); explicit != "" {
		serverURL = explicit
	} else if host != "" {
		serverURL = (&url.URL{
			Scheme: serverScheme,
			Host:   host,
		}).String()
	} else {
		serverURL = defaultServer(kind)
	}

	serverURL = normalizeServerURL(kind, strings.TrimRight(serverURL, "/"))
	return owner, serverURL, nil
}

func usesCloudDefault(kind, host, owner string) bool {
	if owner != "" || host == "" {
		return false
	}
	if strings.Contains(host, ".") || strings.Contains(host, ":") {
		return false
	}
	return kind == "github" || kind == "gitlab"
}

func defaultServer(kind string) string {
	switch kind {
	case "github":
		return "https://api.github.com"
	case "gitlab":
		return "https://gitlab.com"
	default:
		return ""
	}
}

func normalizeServerURL(kind, serverURL string) string {
	if kind != "github" || serverURL == "" {
		return serverURL
	}
	if strings.HasPrefix(serverURL, "https://api.github.com") || strings.HasPrefix(serverURL, "http://api.github.com") {
		return "https://api.github.com"
	}
	if strings.HasPrefix(serverURL, "https://github.com") || strings.HasPrefix(serverURL, "http://github.com") {
		return "https://api.github.com"
	}
	if strings.Contains(serverURL, "/api/") {
		return serverURL
	}
	return strings.TrimRight(serverURL, "/") + "/api/v3"
}

func inferKindFromHost(host string) string {
	host = strings.ToLower(host)
	switch host {
	case "github.com", "api.github.com":
		return "github"
	case "gitlab.com":
		return "gitlab"
	default:
		return ""
	}
}

func visibilityFromPrivate(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "true", "1", "yes":
		return "private"
	case "false", "0", "no":
		return "public"
	default:
		return ""
	}
}

func resolveToken(ref string) (token, source string, err error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", "unset", nil
	}

	prefix, value, hasPrefix := strings.Cut(ref, ":")
	if !hasPrefix {
		return ref, "literal", nil
	}

	switch strings.ToLower(prefix) {
	case "env":
		if value == "" {
			return "", "", errors.New("token env reference is missing a variable name")
		}
		token = os.Getenv(value)
		if token == "" {
			return "", "", fmt.Errorf("token environment variable %s is unset or empty", value)
		}
		return token, "env:" + value, nil
	case "file":
		if value == "" {
			return "", "", errors.New("token file reference is missing a path")
		}
		data, err := os.ReadFile(filepath.Clean(value))
		if err != nil {
			return "", "", fmt.Errorf("read token file: %w", err)
		}
		return strings.TrimSpace(string(data)), "file:" + value, nil
	case "literal":
		return value, "literal", nil
	default:
		return ref, "literal", nil
	}
}

// JoinRepo joins an owner and repository name in the format go-scm expects.
func JoinRepo(owner, name string) string {
	owner = strings.Trim(owner, "/")
	name = strings.Trim(name, "/")
	if owner == "" {
		return name
	}
	if name == "" {
		return owner
	}
	return owner + "/" + name
}

func validateServerURL(value string) error {
	if value == "" {
		return nil
	}
	u, err := url.Parse(value)
	if err != nil {
		return err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("server URL must use http or https, got %q", u.Scheme)
	}
	if u.Host == "" {
		return errors.New("server URL must include a host")
	}
	if _, _, err := net.SplitHostPort(u.Host); err != nil && strings.Contains(u.Host, ":") {
		return fmt.Errorf("server URL has invalid host/port: %w", err)
	}
	return nil
}
