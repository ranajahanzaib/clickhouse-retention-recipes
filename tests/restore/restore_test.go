package restore_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"retentionrecipes/internal/clickhouse"
	"retentionrecipes/internal/recipes"
	"retentionrecipes/internal/restore"
	"testing"
	"time"
)

func TestBackupRestore(t *testing.T) {
	if os.Getenv("CLICKHOUSE_TEST") != "1" {
		t.Skip("set CLICKHOUSE_TEST=1")
	}
	r, e := recipes.Get("balanced-retention")
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	report, e := restore.Drill(ctx, clickhouse.FromEnv(), r)
	t.Logf("%+v", report)
	if e == nil {
		if dir := os.Getenv("RETENTION_REPORT_DIR"); dir != "" {
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
			data, err := json.MarshalIndent(report, "", "  ")
			if err != nil {
				t.Fatal(err)
			}
			name := "drills"
			if name == "verification" {
				dataPath := filepath.Join(dir, name+"-"+r.ID+".json")
				if err = os.WriteFile(dataPath, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			if name == "drills" || r.ID == "balanced-retention" {
				if err = os.WriteFile(filepath.Join(dir, name+".json"), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if e != nil {
		t.Fatal(e)
	}
}
