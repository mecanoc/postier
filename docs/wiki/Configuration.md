Postier reads environment variables. Domains, relays, templates, webhooks and API keys are not here: they go through the API or, on Kubernetes, through custom resources.

| Variable | Default | Role |
|---|---|---|
| `POSTIER_DATABASE_URL` | required | PostgreSQL 16 or later: `postgres://user:password@host:5432/postier` |
| `POSTIER_LISTEN_ADDRESS` | `:8080` | API |
| `POSTIER_INTERNAL_ADDRESS` | `:9090` | `/healthz`, `/readyz` and `/metrics`. Keep it private |
| `POSTIER_LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `POSTIER_AUTO_MIGRATE` | `true` | Updates the database at startup. With `false`, run `postier migrate` before each new version |
| `POSTIER_SHUTDOWN_TIMEOUT` | `25s` | Time given to the work in progress when Postier stops |

## Commands

| Command | Role |
|---|---|
| `postier serve` | Runs Postier |
| `postier migrate` | Updates the database, then stops |
| `postier version` | Prints the version |
