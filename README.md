# Forgejo SDK for Go

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](https://opensource.org/licenses/MIT)
![release-badge](https://codeberg.org/mvdkleijn/forgejo-sdk/badges/release.svg)
![status-badge](https://codeberg.org/mvdkleijn/forgejo-sdk/badges/workflows/integration.yml/badge.svg)

![stars-badge](https://codeberg.org/mvdkleijn/forgejo-sdk/badges/stars.svg)
![issues-badge](https://codeberg.org/mvdkleijn/forgejo-sdk/badges/issues/open.svg)
![prs-badge](https://codeberg.org/mvdkleijn/forgejo-sdk/badges/pulls/closed.svg)
[![Go Report Card](https://goreportcard.com/badge/codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3)](https://goreportcard.com/report/codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3)
[![GoDoc](https://godoc.org/codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3?status.svg)](https://godoc.org/codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3)

This project acts as a client SDK implementation written in Go to interact with the Forgejo API implementation. For further informations take a look at the current [documentation](https://pkg.go.dev/codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3).

Note: function arguments are escaped by the SDK.

## Use it

```go
import "codeberg.org/mvdkleijn/forgejo-sdk/forgejo/v3"
```

## CLI

The repository includes `forgejo-cli`, a command-line wrapper around the SDK.

### Install

```bash
make install
# or
go install ./cmd/forgejo-cli/
```

The binary is installed to `$GOBIN` (or `$GOPATH/bin`).

### Configuration

Configuration is loaded in this order (later sources do not override explicit CLI flags unless the flag was set):

1. `.env` in the current directory (or `--config <path>`)
2. Environment variables with prefix `FORGEJO_` (e.g. `FORGEJO_URL`, `FORGEJO_TOKEN`)
3. Command-line flags (only when explicitly changed)

Copy `.env.example` to `.env` and fill in your values:

```bash
cp .env.example .env
```

Required settings:

| Key | Env variable | Flag | Description |
|-----|--------------|------|-------------|
| `url` | `FORGEJO_URL` | `--url` | Forgejo instance URL |
| `token` | `FORGEJO_TOKEN` | `--token` | API access token |
| `username` | `FORGEJO_USERNAME` | `--username` | Basic auth username (with password) |
| `password` | `FORGEJO_PASSWORD` | `--password` | Basic auth password |

Configuration errors (missing URL or credentials) are reported separately from API errors.

### Commands

| Command | Description |
|---------|-------------|
| `version` | Check connectivity and print server version |
| `user whoami` | Show authenticated user |
| `org list` | List your organizations (`--filter`) |
| `org get <name>` | Get organization details |
| `org create <name>` | Create an organization |
| `repo list` | List your repositories (`--filter`) |
| `repo get <owner>/<repo>` | Get repository details |
| `repo create <name>` | Create a user or org repository (`--owner`) |
| `key list` | List your SSH public keys |
| `key add` | Add SSH key from local machine (`--from-local`, default) |

Add `--json` to any command for JSON output.

### Examples

```bash
# From project root with .env present
forgejo-cli version
forgejo-cli user whoami

# Create organization and repository
forgejo-cli org create my-org --full-name "My Organization"
forgejo-cli repo create my-app --owner my-org --description "My app"

# Add SSH key from ~/.ssh (id_ed25519.pub, id_rsa.pub, or id_ecdsa.pub)
forgejo-cli key add

# Override config via flags
forgejo-cli --url https://codeberg.org --token "$TOKEN" repo list --json
```

### SDK vs CLI

SDK example — create a repository:

```go
client, err := forgejo.NewClient("http://localhost:3000", forgejo.SetToken("your-token"))
if err != nil {
    log.Fatal(err)
}
repo, _, err := client.CreateRepo(forgejo.CreateRepoOption{
    Name:     "my-app",
    AutoInit: true,
})
```

Same operation via CLI:

```bash
forgejo-cli repo create my-app --auto-init
```

SDK example — add SSH key:

```go
key, _, err := client.CreatePublicKey(forgejo.CreateKeyOption{
    Title: "laptop",
    Key:   string(pubKeyBytes),
})
```

Same operation via CLI:

```bash
forgejo-cli key add --title laptop
```

## Version Requirements
 * go >= 1.25
 * forgejo >= 11.0.10
 
 **Please note:** that the SDK might or might not work with lower versions of Forgejo
 depending on what part of the SDK you use, but it was tested against this one.

## Contributing

Fork -> Patch -> Push -> Pull Request

## License

This project is under the MIT License. See the [LICENSE](LICENSE) file for the full license text.
