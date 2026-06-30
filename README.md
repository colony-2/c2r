# c2r

`c2r` creates git repositories across forge backends through
[`jenkins-x/go-scm`](https://pkg.go.dev/github.com/jenkins-x/go-scm/scm).

The main configuration is a single forge URI:

```bash
export C2R_FORGE='github://github.com/colony-2?token=env:GITHUB_TOKEN'
c2r repo create c2r --description 'Cross-forge repository creation for agents'
```

If `C2R_FORGE` and `--forge` are unset, `c2r` tries to infer the forge URI
from the current git repository remote. For example, a remote of
`git@github.com:colony-2/c2r.git` resolves to:

```text
github://github.com/colony-2
```

Inference is limited to supported public forge hosts such as `github.com`,
`gitlab.com`, and `codeberg.org`. For private domains, set the forge explicitly
so `c2r` knows whether the server is GitHub Enterprise, GitLab, Gitea, or
Forgejo.

Useful URI forms:

```text
github://github.com/OWNER?token=env:GITHUB_TOKEN
github://OWNER?token=env:GITHUB_TOKEN
gitlab://gitlab.com/GROUP?token=env:GITLAB_TOKEN
gitea+http://localhost:3000/ORG?token=env:GITEA_TOKEN
forgejo+https://git.example.com/ORG?token=env:FORGEJO_TOKEN
https://git.example.com/ORG?kind=gitea&token=env:GITEA_TOKEN
```

Tokens can also be passed separately:

```bash
export C2R_FORGE='github://github.com/colony-2'
export C2R_TOKEN="$GITHUB_TOKEN"
c2r repo create example --json
```

When no explicit token is configured, `c2r` tries local auth sources without
writing tokens into the inferred forge URI:

- provider environment variables such as `GH_TOKEN`, `GITHUB_TOKEN`,
  `GITLAB_TOKEN`, and `GLAB_TOKEN`
- `gh auth token --hostname HOST` for GitHub
- `glab auth token --hostname HOST` for GitLab when available
- `git credential fill` with terminal prompts disabled

The default visibility is `private`. Use `--visibility public` or put
`visibility=public` in the forge URI when creating a public repository.

Inspect the resolved configuration without exposing the token:

```bash
c2r config inspect --json
```
