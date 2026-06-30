package cmd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/colony-2/c2r/internal/forge"
	"github.com/jenkins-x/go-scm/scm"
	"github.com/spf13/cobra"
)

type repoCreateOptions struct {
	owner       string
	description string
	homepage    string
	visibility  string
	dryRun      bool
	idempotent  bool
}

type repoCreateOutput struct {
	Created    bool             `json:"created"`
	DryRun     bool             `json:"dry_run,omitempty"`
	Kind       string           `json:"kind"`
	ServerURL  string           `json:"server_url"`
	Owner      string           `json:"owner"`
	Name       string           `json:"name"`
	Visibility string           `json:"visibility"`
	Repository *repositoryBrief `json:"repository,omitempty"`
	Response   *responseBrief   `json:"response,omitempty"`
}

type repositoryBrief struct {
	ID        string `json:"id,omitempty"`
	FullName  string `json:"full_name,omitempty"`
	Namespace string `json:"namespace,omitempty"`
	Name      string `json:"name,omitempty"`
	Private   bool   `json:"private"`
	Clone     string `json:"clone,omitempty"`
	CloneSSH  string `json:"clone_ssh,omitempty"`
	Link      string `json:"link,omitempty"`
	Branch    string `json:"branch,omitempty"`
}

type responseBrief struct {
	Status    int    `json:"status,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

func newRepoCreateCommand() *cobra.Command {
	opts := repoCreateOptions{
		idempotent: true,
	}
	cmd := &cobra.Command{
		Use:     "create <name|owner/name>",
		Aliases: []string{"new"},
		Short:   "Create a repository on the configured forge",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRepoCreate(cmd, opts, args[0])
		},
	}

	cmd.Flags().StringVar(&opts.owner, "owner", "", "owner, group, or organization override")
	cmd.Flags().StringVar(&opts.description, "description", "", "repository description")
	cmd.Flags().StringVar(&opts.homepage, "homepage", "", "repository homepage URL")
	cmd.Flags().StringVar(&opts.visibility, "visibility", "", "repository visibility: private or public")
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false, "show what would be created without calling the forge")
	cmd.Flags().BoolVar(&opts.idempotent, "idempotent", true, "return an existing repository instead of failing when it already exists")
	return cmd
}

func runRepoCreate(cmd *cobra.Command, opts repoCreateOptions, rawName string) error {
	cfg, err := forge.Resolve(forge.ResolveOptions{
		ForgeURI:      rootOpts.forgeURI,
		TokenOverride: rootOpts.token,
	})
	if err != nil {
		return err
	}

	owner, name, err := resolveOwnerAndName(cfg.Owner, opts.owner, rawName)
	if err != nil {
		return err
	}
	if owner == "" {
		return errors.New("owner is required; set it in the forge URI path, pass --owner, or use owner/name")
	}

	visibility := opts.visibility
	if visibility == "" {
		visibility = cfg.Visibility
	}
	private, err := parseVisibility(visibility)
	if err != nil {
		return err
	}

	out := repoCreateOutput{
		Kind:       cfg.Kind,
		ServerURL:  cfg.ServerURL,
		Owner:      owner,
		Name:       name,
		Visibility: visibility,
		DryRun:     opts.dryRun,
	}

	if opts.dryRun {
		return writeRepoCreateOutput(cmd, out)
	}
	if cfg.Token == "" {
		return errors.New("token is required for repository creation; set --token, C2R_TOKEN, token=env:NAME in the forge URI, or sign in with a supported local credential helper")
	}

	client, err := forge.NewClient(cfg)
	if err != nil {
		return err
	}

	ctx := context.Background()
	fullName := forge.JoinRepo(owner, name)
	if opts.idempotent {
		repo, res, findErr := client.Repositories.Find(ctx, fullName)
		if findErr == nil {
			out.Created = false
			out.Repository = briefRepository(repo)
			out.Response = briefResponse(res)
			return writeRepoCreateOutput(cmd, out)
		}
		if !isNotFound(findErr, res) {
			return fmt.Errorf("checking for existing repository %q: %w", fullName, findErr)
		}
	}

	input := &scm.RepositoryInput{
		Namespace:   owner,
		Name:        name,
		Description: opts.description,
		Homepage:    opts.homepage,
		Private:     private,
	}
	repo, res, err := client.Repositories.Create(ctx, input)
	if err != nil {
		return fmt.Errorf("creating repository %q: %w", fullName, err)
	}

	out.Created = true
	out.Repository = briefRepository(repo)
	out.Response = briefResponse(res)
	return writeRepoCreateOutput(cmd, out)
}

func writeRepoCreateOutput(cmd *cobra.Command, out repoCreateOutput) error {
	if rootOpts.json {
		return json.NewEncoder(cmd.OutOrStdout()).Encode(out)
	}

	action := "created"
	if out.DryRun {
		action = "would create"
	} else if !out.Created {
		action = "exists"
	}
	_, err := fmt.Fprintf(cmd.OutOrStdout(), "%s %s %s/%s (%s)\n", action, out.Kind, out.Owner, out.Name, out.Visibility)
	if err != nil || out.Repository == nil || out.Repository.Link == "" {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s\n", out.Repository.Link)
	return err
}

func resolveOwnerAndName(configOwner, ownerOverride, rawName string) (string, string, error) {
	rawName = strings.TrimSpace(rawName)
	if rawName == "" {
		return "", "", errors.New("repository name is required")
	}

	owner := strings.Trim(strings.TrimSpace(configOwner), "/")
	if ownerOverride != "" {
		owner = strings.Trim(strings.TrimSpace(ownerOverride), "/")
	}

	name := strings.Trim(rawName, "/")
	if strings.Contains(name, "/") {
		if ownerOverride != "" {
			return "", "", errors.New("repository name must not include an owner when --owner is set")
		}
		parts := strings.Split(name, "/")
		name = parts[len(parts)-1]
		owner = strings.Join(parts[:len(parts)-1], "/")
	}

	if name == "" {
		return "", "", errors.New("repository name is required")
	}
	return owner, name, nil
}

func parseVisibility(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "private":
		return true, nil
	case "public":
		return false, nil
	case "internal":
		return false, errors.New("visibility internal is not supported by go-scm RepositoryInput yet")
	default:
		return false, fmt.Errorf("unsupported visibility %q; expected private or public", value)
	}
}

func isNotFound(err error, res *scm.Response) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, scm.ErrNotFound) {
		return true
	}
	if res != nil && res.Status == http.StatusNotFound {
		return true
	}
	return strings.EqualFold(err.Error(), http.StatusText(http.StatusNotFound))
}

func briefRepository(repo *scm.Repository) *repositoryBrief {
	if repo == nil {
		return nil
	}
	return &repositoryBrief{
		ID:        repo.ID,
		FullName:  repo.FullName,
		Namespace: repo.Namespace,
		Name:      repo.Name,
		Private:   repo.Private,
		Clone:     repo.Clone,
		CloneSSH:  repo.CloneSSH,
		Link:      repo.Link,
		Branch:    repo.Branch,
	}
}

func briefResponse(res *scm.Response) *responseBrief {
	if res == nil {
		return nil
	}
	return &responseBrief{
		Status:    res.Status,
		RequestID: res.ID,
	}
}
