# Contributing

Contributions to recipes, tests, documentation and the workbench are welcome.

## Development

Install Go 1.27.5 and Docker Compose. Node.js is needed only to validate the
static frontend during development.

```sh
make test
make verify-recipes
make build-web
make up
make test-integration
make test-restore
make down
```

Database tests create and remove isolated test databases. Run them against the
dedicated Compose instance. The optional R2 workflow requires a dedicated
bucket and restricted credentials.

## Changes

- Include tests for behavior changes.
- Keep published and embedded recipe manifests consistent.
- Update the SQL, documentation and verification tests when changing a policy.
- Format Go files with `gofmt` and use descriptive Conventional Commit messages.
- Describe the motivation, verification steps and any compatibility changes in
  the pull request.

Use GitHub issues for reproducible bugs and feature requests. Follow the
[security policy](SECURITY.md) for vulnerabilities and the
[Code of Conduct](CODE_OF_CONDUCT.md) in community spaces.
