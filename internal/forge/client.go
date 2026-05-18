package forge

import (
	"fmt"
	"net/http"

	"github.com/jenkins-x/go-scm/scm"
	"github.com/jenkins-x/go-scm/scm/driver/gitea"
	"github.com/jenkins-x/go-scm/scm/driver/github"
	"github.com/jenkins-x/go-scm/scm/driver/gitlab"
	"github.com/jenkins-x/go-scm/scm/transport"
)

// NewClient creates a go-scm client from a c2r Config.
func NewClient(cfg Config) (*scm.Client, error) {
	if err := validateServerURL(cfg.ServerURL); err != nil {
		return nil, fmt.Errorf("invalid server URL: %w", err)
	}
	if cfg.ServerURL == "" {
		return nil, fmt.Errorf("forge kind %q requires a server URL", cfg.Kind)
	}

	var client *scm.Client
	var err error
	switch cfg.Kind {
	case "github":
		client, err = github.New(cfg.ServerURL)
		if err == nil && cfg.Token != "" {
			client.Client = &http.Client{
				Transport: &transport.BearerToken{Token: cfg.Token},
			}
		}
	case "gitlab":
		client, err = gitlab.New(cfg.ServerURL)
		if err == nil && cfg.Token != "" {
			client.Client = &http.Client{
				Transport: &transport.PrivateToken{Token: cfg.Token},
			}
		}
	case "gitea":
		client, err = gitea.NewWithToken(cfg.ServerURL, cfg.Token)
	default:
		return nil, fmt.Errorf("unsupported forge kind %q", cfg.Kind)
	}
	if err != nil {
		return nil, err
	}
	if cfg.Username != "" {
		client.Username = cfg.Username
	}
	return client, nil
}
