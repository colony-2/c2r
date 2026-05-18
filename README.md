# c2r

`c2r` creates git repositories across forge backends through
[`jenkins-x/go-scm`](https://pkg.go.dev/github.com/jenkins-x/go-scm/scm).

The main configuration is a single forge URI:

```bash
export C2R_FORGE='github://github.com/colony-2?token=env:GITHUB_TOKEN'
c2r repo create c2r --description 'Cross-forge repository creation for agents'
```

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

The default visibility is `private`. Use `--visibility public` or put
`visibility=public` in the forge URI when creating a public repository.

Inspect the resolved configuration without exposing the token:

```bash
c2r config inspect --json
```
