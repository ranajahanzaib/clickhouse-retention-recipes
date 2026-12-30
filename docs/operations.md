# Operations guide

## TTL semantics

Event time is UTC and determines age. Ingestion time records arrival. Late events can immediately qualify for moves or deletion. MergeTree does not deduplicate event IDs. Out-of-order inserts are supported. A part contains a range of timestamps and movement generally waits for the whole part to qualify. Deletion occurs during TTL processing and is asynchronous. Mixed-age parts can retain expired rows until a merge. Monthly partitions limit merge scope. Neither TTL nor a storage policy guarantees an exact wall-clock deadline.

Inspect placement with

```sql
SELECT disk_name, sum(rows), sum(bytes_on_disk)
FROM system.parts WHERE active AND database = 'events' AND table = 'events'
GROUP BY disk_name;
SELECT * FROM system.storage_policies WHERE policy_name = 'tiered';
SELECT name, path, free_space, total_space FROM system.disks;
```

## Storage

Mount local hot and warm paths on separate devices. Adjust volume capacity and move_factor for operational headroom. The example disables capacity-driven moves with move_factor zero. A full disk can still cause placement failures. Remote storage adds network latency and dependency on object availability. Use a unique R2 prefix per server and disk. Retain local metadata and avoid sharing an object prefix between independent servers. Restrict permissions and verify object operations with the opt-in workflow.

## Sizing

The planner assumes steady arrivals and uses decimal GB. Daily compressed bytes multiplied by tier days gives retained bytes. Costs multiply GB by the monthly tier price. Migration volume counts both tier boundaries. Replication, queries, request charges, egress, backup and merge amplification are excluded.

## Migration and rollback

Create a shadow table with the desired policy. Backfill in bounded partitions, compare counts and checksums, then coordinate a reader and writer cutover. Avoid attaching an aggressive TTL directly to an existing table. TTL changes may trigger large mutations. Keep the original table and a verified independent backup until the cutover is accepted. Removing a TTL cannot restore deleted rows.

## Backup and restore

The configured backups disk is local for the drill. Copy backups to an independent protected destination in production and test restoration. A cold tier remains part of the live table and is not a backup. The CLI restores into a new isolated database and compares counts and checksums. Keep backup artifacts until the recovery exercise is reviewed. Record recovery time and verify schema and timestamp ranges independently before cutover.

## Safety checklist

- Verify backup readability and recovery time.
- Prepare rollback and retain the original table.
- Check free capacity for merges, copies and restores.
- Review replication and independent disk metadata.
- Review destructive TTL changes with the data owner.
- Confirm retention obligations and legal holds.

## Troubleshooting

Check server readiness, storage policy names and disk permissions. Inspect system.merges and system.mutations when TTL processing is delayed. Check system.parts for active part placement. Inspect server logs for remote errors without exposing credentials. If the verification deadline expires, review observed placement and counts before retrying. Do not force production merges without assessing resource usage.

## Recovery failure exercise

On a dedicated R2 test server, deny access to the test bucket or stop its network route. Query cold data and verify the request fails. Restore connectivity and retry the same query, comparing counts and checksums. Preserve the original data and record failures. Never run this exercise against production.

## Compatibility sources

The pinned Go release is listed in the Go release history at
https://go.dev/doc/devel/release#go1.27.5 .
The ClickHouse release is published at
https://github.com/ClickHouse/ClickHouse/releases/tag/v26.8.70.13-lts .
The server image tag was checked against Docker Hub. SQL and XML still require
execution against the pinned server before production adoption.

## Stack and version pinning

The server image is pinned to the official ClickHouse 26.8.70.13 multi-platform
manifest digest `sha256:1412fa78a67352fd3d919534800ae3323ea40019e70c7a834a25930de89c082b`.
The registry manifest includes Linux amd64 and arm64. The Go module and CI
specify 1.27.5. The CLI uses the Go standard library and ClickHouse HTTP.
The workbench uses embedded static JavaScript, CSS and HTML with no build
dependencies. ClickHouse is the only service. R2 is an optional remote tier.

For capacity management, configure `keep_free_space_bytes` on local disks
and review the policy's `move_factor` against available capacity. The
local reference sets move_factor to zero. Adjust it deliberately before
production use because capacity-driven moves can precede TTL thresholds.

The local environment could compile and test Go code with the requested
toolchain. Docker and R2 execution still require infrastructure verification.

## Remote failure drill

The manually triggered R2 workflow runs a disposable labeled container.
Its failure drill writes a cold part, disconnects that container from its
bridge network, checks that the cold read fails, reconnects, and compares
the checksum. The script requires `CONFIRM_R2_FAILURE_DRILL=1` and refuses
unlabeled containers. Run it only on the workflow's dedicated test instance.
The runner needs Docker and GNU timeout. A cached read may make the failure
unobservable and will fail the drill.

## Evidence and releases

Set `RETENTION_REPORT_DIR=reports` when running integration and restore
tests to save successful execution reports. The workbench reads the balanced
verification and drill reports from that directory. Set the same variable
for `make release` to include them in release archives. CI generates evidence
from its local ClickHouse instance. R2 evidence requires the separate workflow.
