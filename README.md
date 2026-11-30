# semver-cli
[![build](https://github.com/JFWenisch/semver-cli/actions/workflows/build-go.yml/badge.svg?branch=main)](https://github.com/JFWenisch/semver-cli/actions/workflows/build-go.yml) ![Version](https://img.shields.io/github/v/release/jfwenisch/semver-cli) ![License](https://img.shields.io/github/license/jfwenisch/semver-cli)   ![Maintainability](https://img.shields.io/codeclimate/maintainability/JFWenisch/semver-cli)
 ![Size](https://img.shields.io/github/repo-size/jfwenisch/semver-cli) 

semver-cli is an application that eases the creation of tags and releases during CI. semver cli is written in go using cobra.

## Quick start
```
# Get the latest tag found in the repository (local & remote)
$ semver-cli tags list --latest
v11.22.33

# Output the tag on minor changes
$ semver-cli tags bump --type minor --prefix v --dry-run
v11.23.0
```
## Usage
Given a version number MAJOR.MINOR.PATCH, increment the:

- **MAJOR** version when you make incompatible API changes,
- **MINOR** version when you add functionality in a backwards compatible manner, and
- **PATCH** version when you make backwards compatible bug fixes.




```
$ semver-cli tags bump -h
Funcitionality to identify and/or create the next tag in relation to semver conventions

Usage:
  semver-cli tags bump [flags]

Flags:
  -d, --dry-run                   Outputs the next determined version without creating it
  -h, --help                      help for bump
      --api-url string            API base URL for --release (default: detected from CI environment)
  -p, --prefix string             The prefix for tagging e.g. 'v'
      --platform string           Platform for --release: 'github', 'forgejo' or 'gitlab' (default: detected from CI environment)
      --release                   Also creates a release (with changelog from conventional commits) on GitHub, Forgejo or GitLab
      --token string              API token for --release (default: GITHUB_TOKEN / CI_JOB_TOKEN)
  -r, --release-branches string   Comma seperated list of release branches. When command is executed on a non-release branch, a pre-release version is created' (default "main,master")
  -t, --type string               Bump type: 'major', 'minor', 'patch' or 'detect' (derive from conventional commits)
```
### Conventional Commits (`--type detect`)
With `--type detect` the bump is derived from all commits since the latest release tag, following [Conventional Commits 1.0.0](https://www.conventionalcommits.org):

| Commit | Bump |
|---|---|
| `fix: ...`, `fix(scope): ...` | patch |
| `feat: ...`, `feat(scope): ...` | minor |
| `type!: ...` or a `BREAKING CHANGE:` / `BREAKING-CHANGE:` footer | major |

The highest bump wins; minor resets patch to 0, major resets minor and patch. Other types (`chore`, `docs`, ...) don't trigger a release; if no releasable commit is found the command exits with an error.

### Non-release branches
On a branch that is not in `--release-branches`, the version of the latest release tag is kept and a pre-release suffix with the slugified branch name is added, e.g. `feature/test` with latest tag `1.0.0` gives `1.0.0-feature-test.1`, then `1.0.0-feature-test.2`, ...

## CI usage & releases
`tags bump` creates the tag and pushes it to `origin` (only that tag) unless `--dry-run` is given. Adding `--release` additionally creates a release for the new tag whose description is a changelog generated from the conventional commits since the previous tag (breaking changes, features, fixes). Releases created on a non-release branch are marked as pre-release (GitHub/Forgejo).

The platform, API URL and project are detected from the variables set by the runner; `--platform`, `--api-url` and `--token` override them.

| Platform | Detected by | API / project | Token |
|---|---|---|---|
| GitHub Actions | `GITHUB_ACTIONS` | `GITHUB_API_URL`, `GITHUB_REPOSITORY` | `GITHUB_TOKEN` (must be passed via `env:`) |
| Forgejo Actions | `FORGEJO_ACTIONS` / `GITEA_ACTIONS` | `GITHUB_API_URL`, `GITHUB_REPOSITORY` | `GITHUB_TOKEN` (must be passed via `env:`) |
| GitLab CI | `GITLAB_CI` | `CI_API_V4_URL`, `CI_PROJECT_ID` | `CI_JOB_TOKEN`, or `GITLAB_TOKEN` / `--token` |

The runner needs the full history and tags (commits are analysed since the last tag) and permission to push.

GitHub / Forgejo:
```yaml
permissions:
  contents: write
steps:
  - uses: actions/checkout@v4
    with:
      fetch-depth: 0
  - run: semver-cli tags bump --type detect --prefix v --release
    env:
      GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

GitLab (the job token cannot push; use a project access token with `write_repository` for the push, e.g. by setting the `origin` URL, and `CI_JOB_TOKEN` is used for the release):
```yaml
release:
  variables:
    GIT_DEPTH: 0
  script:
    - semver-cli tags bump --type detect --prefix v --release
```

## Build
```
go get -d -v ./...
go install -v ./...
go build
```

