# SecretSync

A CLI tool for automated secret rotation with HashiCorp Vault.

SecretSync reads, rotates, and writes secrets in Vault using configurable strategies — designed for teams that need automated credential rotation without the complexity of enterprise solutions.

## Features

- **Read & rotate secrets** in HashiCorp Vault (KV2 engine)
- **Multiple rotation strategies** — random hex, UUID (extensible)
- **Audit trail** — logs old/new values with timestamps
- **Docker Compose dev setup** — one command to spin up Vault locally
- **CI/CD ready** — GitHub Actions pipeline with tests and linting

## Quick Start

```bash
# Start local Vault
make docker-up

# Set environment
export VAULT_ADDR=http://127.0.0.1:8200
export VAULT_TOKEN=dev-root-token

# Build and run
make build
make run
```

## Project Structure

```
cmd/secretsync/     → CLI entrypoint
internal/vault/     → Vault client wrapper
internal/rotation/  → Rotation strategies
internal/config/    → Configuration loading
deployments/        → Dockerfile, docker-compose
```

## Testing

```bash
make test    # run all tests with race detection
make lint    # run golangci-lint
```

## Roadmap

- [ ] Cobra CLI with subcommands (read, rotate, list, watch)
- [ ] AppRole authentication (not just token)
- [ ] Cron-based scheduled rotation
- [ ] Slack/webhook notifications on rotation
- [ ] Helm chart for Kubernetes deployment
- [ ] Multi-engine support (KV1, Transit, Database)

## License

MIT
