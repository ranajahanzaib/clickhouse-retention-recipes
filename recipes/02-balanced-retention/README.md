# balanced-retention v1.0.0

Hot 7 days, warm 23 days, cold 60 days. Delete at 90 days by event time.

Load the server storage XML first. Run the isolated verification and restore drills described in the root README. For existing tables, create a shadow table, backfill and compare before switching readers. Stop TTL merges and restore from a verified backup if deletion has occurred. TTL changes cannot recover deleted rows.

Placement and deletion depend on background part processing. Capacity pressure can move parts earlier.
