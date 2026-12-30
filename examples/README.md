# Examples

Run the planner without a database

```sh
go run ./cmd/retentionctl plan --recipe balanced-retention --events 5000000 --bytes 800 --compression 2 --format text
```

Here bytes is the uncompressed event size and compression is the ratio of
uncompressed to compressed bytes. Omit compression when supplying compressed
bytes. To run a drill, start the dedicated test instance with `make up`
and set the environment variables shown in the root README.
