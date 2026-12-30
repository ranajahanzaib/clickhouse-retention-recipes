CREATE TABLE events.events (
 event_id UUID, event_time DateTime('UTC'), tenant_id UInt64,
 event_type LowCardinality(String), source LowCardinality(String),
 payload String, ingested_at DateTime('UTC') DEFAULT now()
) ENGINE = MergeTree
PARTITION BY toYYYYMM(event_time)
ORDER BY (tenant_id,event_time,event_id)
TTL event_time + INTERVAL 30 DAY TO VOLUME 'warm',
    event_time + INTERVAL 90 DAY TO VOLUME 'cold',
    event_time + INTERVAL 365 DAY DELETE
SETTINGS storage_policy = 'tiered', ttl_only_drop_parts = 0;
