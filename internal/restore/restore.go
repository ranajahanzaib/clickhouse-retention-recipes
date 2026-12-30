package restore

import (
	"context"
	"fmt"
	"regexp"
	"retentionrecipes/internal/clickhouse"
	"retentionrecipes/internal/recipes"
	"retentionrecipes/internal/verification"
	"strings"
	"time"
)

// Drill uses isolated databases and the server's configured backups disk.
func Drill(ctx context.Context, c *clickhouse.Client, r recipes.Recipe) (rep verification.Report, err error) {
	start := time.Now()
	rep.Recipe = r.ID
	defer func() {
		rep.Duration = time.Since(start).String()
		if err != nil {
			rep.Status = "failed"
			rep.Error = err.Error()
		} else {
			rep.Status = "passed"
		}
	}()
	db := verification.ID()
	recovered := verification.ID()
	backup := verification.ID()
	q := func(s string) (string, error) { return c.Query(ctx, s) }
	if _, err = q("CREATE DATABASE " + db); err != nil {
		return
	}
	defer func() {
		clean, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		for _, d := range []string{recovered, db} {
			if _, e := c.Query(clean, "DROP DATABASE IF EXISTS "+d+" SYNC"); e != nil && err == nil {
				err = e
			}
		}
	}()
	if _, err = q(r.SQL(db, "events")); err != nil {
		return
	}
	if _, err = q(fmt.Sprintf("INSERT INTO %s.events SELECT toUUID('00000000-0000-0000-0000-000000000001'),now('UTC') - INTERVAL 1 DAY,toUInt64(1),'test','fixture','{}',now('UTC')", db)); err != nil {
		return
	}
	signature := func(d string) (string, error) {
		return q("SELECT count(), min(event_time), max(event_time), min(ingested_at), max(ingested_at), groupBitXor(cityHash64(event_id,event_time,tenant_id,event_type,source,payload,ingested_at)) FROM " + d + ".events")
	}
	original, e := signature(db)
	if e != nil {
		err = e
		return
	}
	// Exercise cold accessibility independently of background TTL scheduling.
	parts, e := q("SELECT name FROM system.parts WHERE active AND database='" + db + "' AND table='events' FORMAT TSV")
	if e != nil {
		err = e
		return
	}
	if parts == "" {
		err = fmt.Errorf("no active part for cold drill")
		return
	}
	for _, part := range strings.Split(parts, "\n") {
		if !regexp.MustCompile(`^[a-zA-Z0-9_]+$`).MatchString(part) {
			err = fmt.Errorf("unexpected part name")
			return
		}
		if _, err = q("ALTER TABLE " + db + ".events MOVE PART '" + part + "' TO VOLUME 'cold'"); err != nil {
			return
		}
	}
	cold, e := q("SELECT count(), min(event_time), max(event_time), min(ingested_at), max(ingested_at), groupBitXor(cityHash64(event_id,event_time,tenant_id,event_type,source,payload,ingested_at)) FROM " + db + ".events")
	if e != nil {
		err = e
		return
	}
	placement, e := q("SELECT groupUniqArray(disk_name) FROM system.parts WHERE active AND database='" + db + "' AND table='events'")
	if e != nil {
		err = e
		return
	}
	passed := cold == original && strings.Contains(placement, "'cold'")
	rep.Assertions = append(rep.Assertions, verification.Assertion{Name: "cold accessibility", Expected: original + " on cold", Observed: cold + " " + placement, Passed: passed})
	if !passed {
		err = fmt.Errorf("cold accessibility mismatch")
		return
	}

	if _, err = q("BACKUP TABLE " + db + ".events TO Disk('backups', '" + backup + "')"); err != nil {
		return
	}
	if _, err = q("CREATE DATABASE " + recovered); err != nil {
		return
	}
	restoreStart := time.Now()
	if _, err = q("RESTORE TABLE " + db + ".events AS " + recovered + ".events FROM Disk('backups', '" + backup + "')"); err != nil {
		return
	}
	rep.RecoveryDuration = time.Since(restoreStart).String()
	schema := func(d string) (string, error) {
		return q("SELECT name,type,default_kind,default_expression FROM system.columns WHERE database='" + d + "' AND table='events' ORDER BY position FORMAT TSV")
	}
	before, e := schema(db)
	if e != nil {
		err = e
		return
	}
	after, e := schema(recovered)
	if e != nil {
		err = e
		return
	}
	rep.Assertions = append(rep.Assertions, verification.Assertion{Name: "restored schema", Expected: before, Observed: after, Passed: before != "" && before == after})
	if before == "" || before != after {
		err = fmt.Errorf("restored schema mismatch")
		return
	}
	actual, e := signature(recovered)
	if e != nil {
		err = e
		return
	}
	rep.Assertions = append(rep.Assertions, verification.Assertion{Name: "restored count and checksum", Expected: original, Observed: actual, Passed: original == actual})
	if original != actual {
		err = fmt.Errorf("restore checksum mismatch")
	}
	// Backups are intentionally retained for inspection.
	return
}
