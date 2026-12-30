package integration_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"retentionrecipes/internal/clickhouse"
	"retentionrecipes/internal/recipes"
	"retentionrecipes/internal/verification"
	"testing"
	"time"
)

func TestRecipes(t *testing.T) {
	if os.Getenv("CLICKHOUSE_TEST") != "1" {
		t.Skip("set CLICKHOUSE_TEST=1")
	}
	rs, e := recipes.Load()
	if e != nil {
		t.Fatal(e)
	}
	for _, r := range rs {
		t.Run(r.ID, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			report, e := verification.Run(ctx, clickhouse.FromEnv(), r)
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
					name := "verification"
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
		})
	}
}
