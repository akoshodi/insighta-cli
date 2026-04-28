# insighta-cli

[![CI](https://github.com/akoshodi/insighta-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/akoshodi/insighta-cli/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A Go command-line interface for [Insighta Labs+](https://profiles-api.duckdns.org). Authenticate via GitHub OAuth2 with PKCE, then browse, search, and manage demographic profiles directly from your terminal.

---

## Table of Contents

- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Authentication](#authentication)
- [Commands](#commands)
- [Examples](#examples)
- [Credentials Storage](#credentials-storage)
- [Project Structure](#project-structure)
- [CI](#ci)

---

## Prerequisites

- Go 1.23 or later
- A running instance of [profiles-api](https://github.com/akoshodi/profiles-api) (or use the live URL)

---

## Installation

**Install directly with Go:**

```bash
go install github.com/akoshodi/insighta-cli/cmd/insighta@latest
```

**Build from source:**

```bash
git clone https://github.com/akoshodi/insighta-cli.git
cd insighta-cli
go build -o insighta ./cmd/insighta
```

---

## Configuration

| Environment variable | Description | Default |
|---|---|---|
| `INSIGHTA_API_BASE_URL` | Backend API URL | `http://localhost:8000` |

Set the variable to point at the live API or a custom deployment:

```bash
export INSIGHTA_API_BASE_URL=https://profiles-api.duckdns.org
```

---

## Authentication

`insighta` uses **GitHub OAuth2 with PKCE** so your GitHub credentials never touch the CLI.

```bash
insighta login
```

This will:

1. Generate a PKCE `code_verifier` and `code_challenge`
2. Open the GitHub authorisation URL in your default browser
3. Start a temporary local callback server on `localhost:8888`
4. Exchange the authorisation code and store tokens securely

To end your session:

```bash
insighta logout
```

---

## Commands

### Auth

| Command | Description |
|---|---|
| `insighta login` | Authenticate via GitHub OAuth2 PKCE |
| `insighta logout` | Revoke all active tokens and remove local credentials |
| `insighta whoami` | Print the currently authenticated user |

### Profiles

| Command | Description |
|---|---|
| `insighta profiles list` | List profiles (paginated) |
| `insighta profiles list --page 2 --limit 20` | Paginate results |
| `insighta profiles get <id>` | Get a single profile by UUID |
| `insighta profiles search "<query>"` | Natural-language profile search |
| `insighta profiles create --name "<name>"` | Create a new profile (admin only) |
| `insighta profiles delete <id>` | Delete a profile by UUID (admin only) |
| `insighta profiles export --format csv` | Export all profiles as CSV |

### Admin

| Command | Description |
|---|---|
| `insighta admin users` | List all users and their roles |
| `insighta admin role <user-id> <role>` | Assign a role (`admin` or `analyst`) |

---

## Examples

```bash
# Log in
insighta login

# Who am I?
insighta whoami

# List first 10 profiles
insighta profiles list

# Get a specific profile
insighta profiles get 019571a2-1c3b-7a4e-9f2d-3b8c1e5d7f90

# Natural language search
insighta profiles search "young males from nigeria"
insighta profiles search "females above 30"
insighta profiles search "seniors in south africa"

# Create a profile (requires admin role)
insighta profiles create --name "Harriet Tubman"

# Export all profiles to CSV
insighta profiles export --format csv > profiles.csv

# Promote a user to admin
insighta admin role <user-id> admin
```

---

## Credentials Storage

Tokens are written to `~/.insighta/credentials.json` with file permissions `0600` (owner read/write only). The directory is created with permissions `0700`.

```json
{
  "access_token": "...",
  "refresh_token": "...",
  "username": "akoshodi",
  "email": "akoshodi@gmail.com"
}
```

The CLI transparently refreshes the access token (3-minute expiry) using the refresh token before making API calls. If the refresh token has also expired, it prompts you to run `insighta login` again.

---

## Project Structure

```
insighta-cli/
├── cmd/
│   └── insighta/
│       └── main.go          # Binary entrypoint
├── internal/
│   ├── api/
│   │   └── client.go        # Typed HTTP client for profiles-api
│   ├── auth/
│   │   └── oauth.go         # PKCE OAuth2 browser + local callback flow
│   ├── commands/
│   │   └── commands.go      # Command implementations (list, get, search, …)
│   └── config/
│       └── config.go        # Config loading and credential persistence
├── go.mod
└── README.md
```

---

## CI

GitHub Actions runs `go vet` and `go build` on every push and pull request to `main`.

See [`.github/workflows/ci.yml`](.github/workflows/ci.yml).

