# Security policy

Report vulnerabilities through the repository's private
[security advisory form](../../security/advisories/new). Include the affected
version, reproduction steps and potential impact. Avoid including credentials,
event payloads or other sensitive data.

## Deployment safety

The workbench binds to loopback and has no authentication. Keep it off public
networks. Run destructive verification only against dedicated test instances
with restricted credentials. Use HTTPS for remote storage and restrict access
to dedicated buckets and prefixes. Keep credentials in a secret manager.
