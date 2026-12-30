package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"retentionrecipes/internal/clickhouse"
	"retentionrecipes/internal/recipes"
	"retentionrecipes/internal/reporting"
	"retentionrecipes/internal/restore"
	"retentionrecipes/internal/verification"
	"retentionrecipes/internal/workbench"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if e := run(ctx, os.Args[1:]); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
func output(v any) { e := json.NewEncoder(os.Stdout); e.SetIndent("", "  "); _ = e.Encode(v) }
func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: retentionctl recipes|plan|verify|drill|inspect|report|serve")
	}
	if args[0] == "recipes" {
		if len(args) < 2 {
			return fmt.Errorf("specify list, inspect or validate")
		}
		rs, e := recipes.Load()
		if e != nil {
			return e
		}
		switch args[1] {
		case "list", "validate":
			output(rs)
			return nil
		case "inspect":
			if len(args) != 3 {
				return fmt.Errorf("specify recipe ID")
			}
			r, e := recipes.Get(args[2])
			if e == nil {
				output(r)
			}
			return e
		}
		return fmt.Errorf("unknown recipes command")
	}
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	id := f.String("recipe", "balanced-retention", "recipe ID")
	port := f.Int("port", 3000, "localhost port")
	db := f.String("database", "events", "database")
	table := f.String("table", "events", "table")
	format := f.String("format", "json", "output format: json or text")
	events := f.Float64("events", 1e6, "daily events")
	size := f.Float64("bytes", 500, "bytes per event")
	compression := f.Float64("compression", 1, "compression ratio for uncompressed input")
	hotCost := f.Float64("hot-cost", .023, "monthly hot cost per GB")
	warmCost := f.Float64("warm-cost", .012, "monthly warm cost per GB")
	coldCost := f.Float64("cold-cost", .01, "monthly cold cost per GB")
	reportFile := f.String("file", "", "recorded report JSON file")
	confirm := f.Bool("confirm", false, "authorize isolated test resources and backup")
	if e := f.Parse(args[1:]); e != nil {
		return e
	}
	if *format != "json" && *format != "text" {
		return fmt.Errorf("unsupported format")
	}
	printResult := func(v any) {
		if *format == "text" {
			b, _ := json.MarshalIndent(v, "", "  ")
			fmt.Println(string(b))
		} else {
			output(v)
		}
	}
	switch args[0] {
	case "serve":
		s := &http.Server{Addr: fmt.Sprintf("127.0.0.1:%d", *port), Handler: workbench.Handler(), ReadHeaderTimeout: 5 * time.Second}
		go func() {
			<-ctx.Done()
			c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = s.Shutdown(c)
		}()
		fmt.Println("Listening on http://" + s.Addr)
		return s.ListenAndServe()
	case "plan":
		r, e := recipes.Get(*id)
		if e != nil {
			return e
		}
		p, e := reporting.Calculate(reporting.PlanInput{Events: *events, Bytes: *size, Compression: *compression, Hot: float64(r.Hot), Warm: float64(r.Warm), Cold: float64(r.Cold), HotCost: *hotCost, WarmCost: *warmCost, ColdCost: *coldCost})
		if e == nil {
			if *format == "text" {
				fmt.Printf("Modeled storage %.2f GB, monthly $%.2f, savings $%.2f\n", p.TotalGB, p.Monthly, p.Savings)
			} else {
				printResult(p)
			}
		}
		return e
	case "verify", "drill":
		if !*confirm {
			return fmt.Errorf("use --confirm to authorize isolated test database creation and cleanup")
		}
		r, e := recipes.Get(*id)
		if e != nil {
			return e
		}
		var rep verification.Report
		if args[0] == "verify" {
			rep, e = verification.Run(ctx, clickhouse.FromEnv(), r)
		} else {
			rep, e = restore.Drill(ctx, clickhouse.FromEnv(), r)
		}
		printResult(rep)
		return e
	case "inspect":
		for _, s := range []string{*db, *table} {
			if !identifier(s) {
				return fmt.Errorf("invalid identifier")
			}
		}
		v, e := clickhouse.FromEnv().Query(ctx, "SELECT disk_name, sum(rows) AS rows FROM system.parts WHERE active AND database='"+*db+"' AND table='"+*table+"' GROUP BY disk_name FORMAT JSON")
		if e == nil {
			fmt.Println(v)
		}
		return e
	case "report":
		if *reportFile == "" {
			return fmt.Errorf("provide --file with a recorded report")
		}
		b, e := os.ReadFile(*reportFile)
		if e != nil {
			return e
		}
		var rep verification.Report
		if e = json.Unmarshal(b, &rep); e != nil {
			return fmt.Errorf("invalid report JSON")
		}
		printResult(rep)
		return nil
	}
	return fmt.Errorf("unknown command")
}
func identifier(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		if !(c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || i > 0 && c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
