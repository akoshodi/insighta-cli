# Insighta CLI (Go)

Go-based CLI for Insighta Labs+.

## Install globally

```bash
go install github.com/akoshodi/insighta-cli/cmd/insighta@latest
```

## Configure backend URL

Set `INSIGHTA_API_BASE_URL` or use default `http://localhost:8000`.

## Commands

- `insighta login`
- `insighta logout`
- `insighta whoami`
- `insighta profiles list`
- `insighta profiles get <id>`
- `insighta profiles search <query>`
- `insighta profiles create --name "Harriet Tubman"`
- `insighta profiles export --format csv`

Credentials are stored at `~/.insighta/credentials.json`.
