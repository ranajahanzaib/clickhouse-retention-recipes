# Server configuration

Use `../local/storage.xml` for disposable tests and `../r2/storage.xml`
as the remote reference. Install the chosen XML in the server's
`config.d` directory. Keep each server's object prefix and local metadata
separate. Supply R2 credentials through the server environment.

For production, mount hot and warm on separate devices and set
`keep_free_space_bytes` inside each local disk definition. Set
`move_factor` on the policy to reserve capacity through automatic moves.
Review the effect of capacity moves before enabling them. The examples do
not provide replication or an independent backup.
