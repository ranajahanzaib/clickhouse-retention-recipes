# ClickHouse Retention Recipe Pack

Versioned, operator-controlled retention policies for self-hosted ClickHouse. Includes SQL, server configuration, a Go CLI and a local operations workbench.

![Retention Workbench overview showing the balanced policy lifecycle](docs/screenshots/overview.png)

The workbench runs locally without a database in demo mode. Its estimates are
modeled and its demo evidence is labeled as simulated.

## Quick start

Install Go 1.27.5 and Docker with Compose. The demo needs only Go.

```sh
make setup
make dev
# Open http://localhost:3000
```

For isolated database tests:

```sh
make up
make test
make verify-recipes
make test-integration
make test-restore
make down
```

The Compose credentials are exclusively for local testing. The three local disks share a filesystem in Compose. Mount separate devices in a real deployment.

## CLI

```sh
go run ./cmd/retentionctl recipes list
go run ./cmd/retentionctl recipes inspect balanced-retention
go run ./cmd/retentionctl recipes validate
go run ./cmd/retentionctl plan --recipe balanced-retention
export CLICKHOUSE_URL=http://localhost:8123
export CLICKHOUSE_USER=retention
export CLICKHOUSE_PASSWORD=local-only
go run ./cmd/retentionctl verify --recipe balanced-retention --confirm > verification.json
go run ./cmd/retentionctl drill --recipe balanced-retention --confirm > drills.json
go run ./cmd/retentionctl inspect --database events --table events
make build
make release
```

Verification creates and drops randomly named test databases. Restore drills retain backup artifacts for inspection. Run only against a dedicated test instance. The confirmation flag authorizes test resource creation and cleanup. CLI output is JSON. Errors exit nonzero. Server credentials are read from environment variables.

## Policies

| Recipe      | Hot | Warm | Cold | Delete |
| ----------- | --: | ---: | ---: | -----: |
| Short-lived |  3d |  11d |  16d |    30d |
| Balanced    |  7d |  23d |  60d |    90d |
| Archive     | 30d |  60d | 275d |   365d |

These are examples. Select thresholds using access patterns, compliance requirements and capacity. Each recipe directory contains a manifest, DDL, fixture and adoption notes. Create the target database first and review the SQL before applying it manually.

## Workbench gallery

### Retention planner

![Planner showing a five-million-event daily volume and modeled tier costs](docs/screenshots/planner.png)

### Recipe SQL

![Balanced retention recipe with its expanded SQL definition](docs/screenshots/recipe-sql.png)

The [CLI transcript](docs/screenshots/cli-example.txt) shows a recipe inspection
and a modeled storage estimate from the local executable.

## Architecture

ClickHouse loads disk and volume definitions from server XML. See `configs/local/storage.xml` and `configs/r2/storage.xml`. The reference R2 endpoint must be an HTTPS S3 API endpoint including a dedicated bucket and unique prefix ending in a slash. Supply R2_ENDPOINT, R2_ACCESS_KEY_ID and R2_SECRET_ACCESS_KEY to the server environment. Restrict credentials to the test bucket. Keep secrets in a secret manager. The manual R2 workflow uses a protected environment and repository secrets. Remote tests require credentials and have not been run by default.

The Go tool uses HTTP. The workbench binds to loopback. Its demo evidence is simulated and clearly labeled. It does not execute SQL from the browser.

## Operations

Read [operations guidance](docs/operations.md) before adoption. See [security](SECURITY.md) for reporting and deployment boundaries.

## Compatibility

Pinned ClickHouse 26.8.70.13 LTS and Go 1.27.5. Server compatibility is checked before verification. Integration tests require an actual ClickHouse server with the supplied XML. Local disk tests cannot establish R2 compatibility. Background scheduling makes timing workload dependent.

To display recorded CLI evidence, save verification output as
`verification.json` and drill output as `drills.json` in a private directory.
Start the workbench with `RETENTION_REPORT_DIR=/absolute/path make dev`.
Reports are read on request. Review failed assertions and CLI exit status.

For read-only live topology inspection, set `RETENTION_LIVE_TOPOLOGY=1`
alongside the ClickHouse connection environment variables before starting
the workbench. The default topology is a reference configuration.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidance.

## License & Custom Work

[![Hire me](https://img.shields.io/badge/Open%20to%20work-work%40withrana.com-brightgreen)](mailto:work@withrana.com) [![LinkedIn](https://img.shields.io/badge/LinkedIn-workwithrana-0A66C2?style=flat&logo=linkedin&logoColor=white)](https://www.linkedin.com/in/workwithrana)
[![Upwork](https://img.shields.io/badge/Upwork-Hire%20Me-14A800?style=flat&logo=upwork&logoColor=white)](https://www.upwork.com/freelancers/~01bbcf6edb91a8df5f)
[![Contra](https://img.shields.io/badge/Contra-Hire%20Me-000000?style=flat)](https://contra.com/ranajahanzaib/)

**License:** MIT, see [LICENSE](LICENSE). Free for personal, academic, and commercial use.

**Author:** Rana Jahanzaib

**Need this built for your stack?** Email me what you’re working on: work@withrana.com
