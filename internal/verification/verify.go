package verification

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"retentionrecipes/internal/clickhouse"
	"retentionrecipes/internal/recipes"
	"strings"
	"time"
)

type Assertion struct {
	Name     string `json:"name"`
	Expected string `json:"expected"`
	Observed string `json:"observed"`
	Passed   bool   `json:"passed"`
}
type Report struct {
	Status           string      `json:"status"`
	Error            string      `json:"error,omitempty"`
	Recipe           string      `json:"recipe"`
	Demo             bool        `json:"demo"`
	RecoveryDuration string      `json:"recovery_duration,omitempty"`
	Duration         string      `json:"duration"`
	Assertions       []Assertion `json:"assertions"`
}

func ID() string {
	var b [8]byte
	if _, e := rand.Read(b[:]); e != nil {
		panic(e)
	}
	return "retention_test_" + hex.EncodeToString(b[:])
}
func Run(ctx context.Context, c *clickhouse.Client, r recipes.Recipe) (rep Report, err error) {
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
	query := func(q string) (string, error) { return c.Query(ctx, q) }
	v, e := query("SELECT version()")
	if e != nil {
		return rep, e
	}
	if v != "26.8.70.13" {
		return rep, fmt.Errorf("unsupported server version %s", v)
	}
	disks, e := query("SELECT groupArray(name) FROM system.disks")
	if e != nil {
		return rep, e
	}
	for _, d := range []string{"hot", "warm", "cold"} {
		if !strings.Contains(disks, "'"+d+"'") {
			return rep, fmt.Errorf("missing disk %s", d)
		}
	}
	if os.Getenv("RETENTION_REQUIRE_REMOTE") == "1" {
		typ, e := query("SELECT object_storage_type FROM system.disks WHERE name='cold'")
		if e != nil {
			return rep, e
		}
		if !strings.Contains(strings.ToLower(typ), "s3") {
			return rep, fmt.Errorf("cold disk is not S3 object storage")
		}
	}
	db := ID()
	if _, e = query("CREATE DATABASE " + db); e != nil {
		return rep, e
	}
	defer func() {
		clean, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if _, e := c.Query(clean, "DROP DATABASE IF EXISTS "+db+" SYNC"); e != nil && err == nil {
			err = e
		}
	}()
	if _, e = query(r.SQL(db, "events")); e != nil {
		return rep, e
	}

	// Exercise duplicate IDs, tenant isolation, out-of-order and late arrivals.
	if _, e = query(r.SQL(db, "fixture")); e != nil {
		return rep, e
	}
	// Use explicit tuples to keep fixture ordering and duplicate IDs reproducible.
	fixture := fmt.Sprintf("INSERT INTO %s.fixture SELECT toUUID('00000000-0000-0000-0000-000000000001'), now('UTC') - toIntervalDay(tupleElement(pair,1)), tupleElement(pair,2), 'test','fixture','{}',now('UTC') FROM (SELECT arrayJoin([(toUInt32(1),toUInt64(1)),(toUInt32(5),toUInt64(2)),(toUInt32(2),toUInt64(1)),(toUInt32(1),toUInt64(1))]) AS pair)", db)
	if _, e = query(fixture); e != nil {
		return rep, e
	}
	observed, e := query("SELECT count(), uniqExact(event_id), uniqExact(tenant_id) FROM " + db + ".fixture")
	if e != nil {
		return rep, e
	}
	pass := observed == "4\t1\t2"
	rep.Assertions = append(rep.Assertions, Assertion{"duplicate and tenant fixture", "4\t1\t2", observed, pass})
	if !pass {
		return rep, fmt.Errorf("fixture assertion failed")
	}

	// Check exact event-time boundaries and a mixed-age range using a fixed clock.
	boundary := fmt.Sprintf("WITH toDateTime('2026-01-01 00:00:00','UTC') AS t SELECT countIf(event_time + INTERVAL %d DAY <= t), countIf(event_time + INTERVAL %d DAY <= t), countIf(event_time + INTERVAL %d DAY <= t), dateDiff('second',min(event_time),max(event_time)) FROM (SELECT t - toIntervalSecond(arrayJoin([0, %d, %d, %d])) AS event_time)", r.Hot, r.Hot+r.Warm, r.Delete, r.Hot*86400, (r.Hot+r.Warm)*86400, r.Delete*86400)
	// The boundary fixture includes one row exactly at each threshold.
	obs, e := query(boundary)
	if e != nil {
		return rep, e
	}
	expected := fmt.Sprintf("3\t2\t1\t%d", r.Delete*86400)
	pass = obs == expected
	rep.Assertions = append(rep.Assertions, Assertion{"TTL boundaries and mixed ages", expected, obs, pass})
	if !pass {
		return rep, fmt.Errorf("TTL boundary assertion failed")
	}
	// Each insert creates a separate part, preserving different age ranges.
	for n, days := range []int{1, r.Hot + 1, r.Hot + r.Warm + 1, r.Delete + 2} {
		q := fmt.Sprintf("INSERT INTO %s.events SELECT toUUID('00000000-0000-0000-0000-%012d'), now('UTC') - INTERVAL %d DAY, toUInt64(%d), 'test','fixture','{}',now('UTC')", db, n+1, days, n+1)
		if _, e = query(q); e != nil {
			return rep, e
		}
	}
	deadline := time.NewTimer(120 * time.Second)
	defer deadline.Stop()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		placement, e := query("SELECT groupArray(disk_name) FROM system.parts WHERE active AND database='" + db + "' AND table='events'")
		if e != nil {
			return rep, e
		}
		count, e := query("SELECT count() FROM " + db + ".events")
		if e != nil {
			return rep, e
		}
		ok := strings.Contains(placement, "'hot'") && strings.Contains(placement, "'warm'") && strings.Contains(placement, "'cold'") && count == "3"
		if ok {
			rep.Assertions = append(rep.Assertions, Assertion{"tier placement and expiration", "hot,warm,cold; 3 rows", placement + "; " + count + " rows", true})
			return rep, nil
		}
		select {
		case <-ctx.Done():
			return rep, ctx.Err()
		case <-deadline.C:
			rep.Assertions = append(rep.Assertions, Assertion{"tier placement and expiration", "hot,warm,cold; 3 rows", placement + "; " + count + " rows", false})
			return rep, fmt.Errorf("placement or expiration deadline exceeded")
		case <-tick.C:
		}
	}
}
