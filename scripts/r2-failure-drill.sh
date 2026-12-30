#!/bin/sh
# Run only against the disposable, labeled R2 workflow container.
set -eu
container=retention-r2
label=$(docker inspect -f '{{ index .Config.Labels "retention.disposable" }}' "$container")
[ "$label" = true ] || { echo "Refusing unlabeled container" >&2; exit 1; }
[ "${CONFIRM_R2_FAILURE_DRILL:-}" = 1 ] || { echo "Explicit confirmation required" >&2; exit 1; }
db="retention_failure_$(date +%s)_$$"
disconnected=0
query() {
 docker exec "$container" clickhouse-client --user retention --password local-only --query "$1"
}
cleanup() {
 if [ "$disconnected" = 1 ]; then docker network connect bridge "$container" || true; fi
 query "DROP DATABASE IF EXISTS $db SYNC" || true
}
trap cleanup EXIT
query "CREATE DATABASE $db"
query "CREATE TABLE $db.events (id UInt64, payload String) ENGINE=MergeTree ORDER BY id SETTINGS storage_policy='tiered'"
query "INSERT INTO $db.events SELECT number, hex(SHA256(toString(number))) FROM numbers(10000)"
parts=$(query "SELECT name FROM system.parts WHERE active AND database='$db' AND table='events'")
[ -n "$parts" ] || { echo "FAIL: no parts" >&2; exit 1; }
for part in $parts; do
 case "$part" in *[!a-zA-Z0-9_]*) exit 1 ;; esac
 query "ALTER TABLE $db.events MOVE PART '$part' TO VOLUME 'cold'"
done
placement=$(query "SELECT countIf(disk_name != 'cold') FROM system.parts WHERE active AND database='$db' AND table='events'")
[ "$placement" = 0 ] || { echo "FAIL: not on cold" >&2; exit 1; }
signature="SELECT count(), sum(cityHash64(payload)) FROM $db.events"
original=$(query "$signature")
[ -n "$original" ] || exit 1
docker network disconnect bridge "$container"
disconnected=1
# The query reads payload bytes from cold storage. A successful read is a failed drill.
if timeout 60 docker exec "$container" clickhouse-client --user retention --password local-only --query "$signature" >/dev/null 2>&1; then
 echo "FAIL: cold query unexpectedly succeeded while disconnected" >&2
 exit 1
else
 status=$?
 [ "$status" != 124 ] || { echo "FAIL: query timed out without a surfaced error" >&2; exit 1; }
fi
docker network connect bridge "$container"
disconnected=0
restored=$(query "$signature")
[ "$original" = "$restored" ] || { echo "FAIL: checksum mismatch after reconnect" >&2; exit 1; }
echo "PASS: cold read failed while disconnected and matched after reconnect"
