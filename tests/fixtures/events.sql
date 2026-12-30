-- Fixed event and ingestion times expose late arrivals and duplicate IDs.
-- Replace events.events with an isolated test table before executing.
INSERT INTO events.events VALUES
('00000000-0000-0000-0000-000000000001','2026-01-01 00:00:00',1,'visit','fixture','{}','2026-01-02 00:00:00'),
('00000000-0000-0000-0000-000000000002','2026-01-05 00:00:00',2,'visit','fixture','{}','2026-01-05 00:00:00'),
('00000000-0000-0000-0000-000000000001','2026-01-01 00:00:00',1,'visit','fixture','{}','2026-01-06 00:00:00'),
('00000000-0000-0000-0000-000000000003','2026-02-01 00:00:00',2,'visit','fixture','{}','2026-02-01 00:00:00');
