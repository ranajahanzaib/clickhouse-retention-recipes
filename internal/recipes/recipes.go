package recipes

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed data/*
var files embed.FS

type Recipe struct {
	ID          string   `json:"id"`
	Version     string   `json:"version"`
	Supported   []string `json:"supported_versions"`
	Description string   `json:"description"`
	Hot         int      `json:"hot_days"`
	Warm        int      `json:"warm_days"`
	Cold        int      `json:"cold_days"`
	Delete      int      `json:"delete_days"`
	Disks       []string `json:"disks"`
	Volumes     []string `json:"volumes"`
	Config      string   `json:"configuration"`
	Behavior    string   `json:"behavior"`
	Limitations string   `json:"limitations"`
	Tests       []string `json:"tests"`
}

func Load() ([]Recipe, error) {
	paths, err := fs.Glob(files, "data/*.json")
	if err != nil {
		return nil, err
	}
	var out []Recipe
	seen := map[string]bool{}
	for _, p := range paths {
		b, e := files.ReadFile(p)
		if e != nil {
			return nil, e
		}
		var r Recipe
		if e = json.Unmarshal(b, &r); e != nil {
			return nil, e
		}
		if e = r.Validate(); e != nil {
			return nil, fmt.Errorf("%s: %w", p, e)
		}
		if seen[r.ID] {
			return nil, fmt.Errorf("duplicate recipe %s", r.ID)
		}
		seen[r.ID] = true
		out = append(out, r)
	}
	return out, nil
}
func (r Recipe) Validate() error {
	if r.Description == "" || strings.Join(r.Disks, ",") != "hot,warm,cold" || r.ID == "" || strings.Trim(r.ID, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" || r.Version == "" || r.Hot <= 0 || r.Warm <= 0 || r.Cold <= 0 || r.Delete != r.Hot+r.Warm+r.Cold || len(r.Supported) != 1 || r.Supported[0] != "26.8.70.13" || strings.Join(r.Volumes, ",") != "hot,warm,cold" || r.Config == "" || r.Behavior == "" || r.Limitations == "" || len(r.Tests) == 0 {
		return fmt.Errorf("invalid recipe %s", r.ID)
	}
	return nil
}
func Get(id string) (Recipe, error) {
	rs, e := Load()
	if e != nil {
		return Recipe{}, e
	}
	for _, r := range rs {
		if r.ID == id {
			return r, nil
		}
	}
	return Recipe{}, fmt.Errorf("unknown recipe")
}
func (r Recipe) SQL(db, table string) string {
	return fmt.Sprintf(`CREATE TABLE %s.%s (
    event_id UUID,
    event_time DateTime('UTC'),
    tenant_id UInt64,
    event_type LowCardinality(String),
    source LowCardinality(String),
    payload String,
    ingested_at DateTime('UTC') DEFAULT now()
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(event_time)
ORDER BY (tenant_id, event_time, event_id)
TTL event_time + INTERVAL %d DAY TO VOLUME 'warm',
    event_time + INTERVAL %d DAY TO VOLUME 'cold',
    event_time + INTERVAL %d DAY DELETE
SETTINGS storage_policy = 'tiered', ttl_only_drop_parts = 0`, db, table, r.Hot, r.Hot+r.Warm, r.Delete)
}
