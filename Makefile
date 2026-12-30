.PHONY: setup up down test test-integration test-restore verify-recipes dev build release
setup:
	go version
up:
	docker compose up -d --wait
down:
	docker compose down
test:
	go test ./...
test-integration:
	CLICKHOUSE_TEST=1 CLICKHOUSE_USER=retention CLICKHOUSE_PASSWORD=local-only go test -count=1 -timeout 15m ./tests/integration
test-restore:
	CLICKHOUSE_TEST=1 CLICKHOUSE_USER=retention CLICKHOUSE_PASSWORD=local-only go test -count=1 -timeout 15m ./tests/restore
verify-recipes:
	go run ./cmd/retentionctl recipes validate
dev:
	go run ./cmd/retentionctl serve
build:
	mkdir -p build
	go build -o build/retentionctl ./cmd/retentionctl
release:
	sh scripts/release.sh

.PHONY: build-web
build-web:
	sh scripts/build-web.sh
