package workbench

import (
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"retentionrecipes/configs"
	"retentionrecipes/internal/clickhouse"
	"retentionrecipes/internal/recipes"
	"retentionrecipes/internal/reporting"
	"retentionrecipes/internal/verification"
	"retentionrecipes/web"
	"strings"
	"time"
)

func Handler() http.Handler {
	mux := http.NewServeMux()
	send := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { send(w, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /api/v1/recipes", func(w http.ResponseWriter, r *http.Request) {
		v, e := recipes.Load()
		if e != nil {
			http.Error(w, e.Error(), 500)
			return
		}
		send(w, v)
	})
	mux.HandleFunc("GET /api/v1/recipes/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, e := recipes.Get(r.PathValue("id"))
		if e != nil {
			http.NotFound(w, r)
			return
		}
		local, _ := configs.Files.ReadFile("local/storage.xml")
		remote, _ := configs.Files.ReadFile("r2/storage.xml")
		send(w, map[string]any{"recipe": v, "sql": v.SQL("events", "events"), "local_xml": string(local), "r2_xml": string(remote)})
	})
	mux.HandleFunc("POST /api/v1/plan", func(w http.ResponseWriter, r *http.Request) {
		var i reporting.PlanInput
		d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		d.DisallowUnknownFields()
		if d.Decode(&i) != nil {
			http.Error(w, "invalid input", 400)
			return
		}
		p, e := reporting.Calculate(i)
		if e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		send(w, p)
	})
	mux.HandleFunc("GET /api/v1/topology", func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("RETENTION_LIVE_TOPOLOGY") == "1" {
			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()
			c := clickhouse.FromEnv()
			disks, e := c.Query(ctx, "SELECT name,type FROM system.disks FORMAT JSON")
			if e != nil {
				http.Error(w, "ClickHouse topology unavailable", 502)
				return
			}
			policies, e := c.Query(ctx, "SELECT policy_name,volume_name,disks FROM system.storage_policies FORMAT JSON")
			if e != nil {
				http.Error(w, "ClickHouse policies unavailable", 502)
				return
			}
			var d, p json.RawMessage
			if json.Unmarshal([]byte(disks), &d) != nil || json.Unmarshal([]byte(policies), &p) != nil {
				http.Error(w, "invalid topology response", 502)
				return
			}
			send(w, map[string]any{"mode": "live", "disks": d, "policies": p})
			return
		}
		send(w, map[string]any{"mode": "reference", "volumes": []string{"hot", "warm", "cold"}, "backup": "backups"})
	})
	demo := verification.Report{Recipe: "balanced-retention", Demo: true, Duration: "example", Assertions: []verification.Assertion{{Name: "placement example", Expected: "hot, warm, cold", Observed: "simulated", Passed: false}}}
	for _, path := range []string{"/api/v1/verification", "/api/v1/drills"} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			dir := os.Getenv("RETENTION_REPORT_DIR")
			if dir != "" {
				name := "verification.json"
				if path == "/api/v1/drills" {
					name = "drills.json"
				}
				b, e := os.ReadFile(filepath.Join(dir, name))
				if e == nil && len(b) < 1<<20 {
					var report verification.Report
					if json.Unmarshal(b, &report) == nil && !report.Demo && len(report.Assertions) > 0 {
						send(w, report)
						return
					}
				}
			}
			if path == "/api/v1/drills" {
				drill := verification.Report{Recipe: "balanced-retention", Demo: true, Duration: "example", RecoveryDuration: "example", Assertions: []verification.Assertion{
					{Name: "Cold accessibility", Expected: "matching count and checksum", Observed: "simulated", Passed: false},
					{Name: "Restored schema and data", Expected: "matching schema, timestamps and checksum", Observed: "simulated", Passed: false},
				}}
				send(w, drill)
				return
			}
			send(w, demo)
		})
	}
	mux.HandleFunc("GET /api/v1/reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if id != "verification" && id != "drills" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/api/v1/"+id, http.StatusSeeOther)
	})
	sub, _ := fs.Sub(web.Assets, "assets")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; object-src 'none'; frame-ancestors 'none'")
		if strings.Contains(r.URL.Path, "..") {
			http.Error(w, "invalid path", 400)
			return
		}

		mux.ServeHTTP(w, r)
	})
}
