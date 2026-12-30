package recipes

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestManifests(t *testing.T) {
	rs, e := Load()
	if e != nil || len(rs) != 3 {
		t.Fatalf("%v %v", rs, e)
	}
	for _, r := range rs {
		if e = r.Validate(); e != nil {
			t.Fatal(e)
		}
		r.Delete++
		if r.Validate() == nil {
			t.Fatal("accepted ambiguous deletion")
		}
	}
}

func TestPublishedManifestsMatch(t *testing.T) {
	paths, err := filepath.Glob("../../recipes/*/manifest.json")
	if err != nil || len(paths) != 3 {
		t.Fatalf("manifest paths %v %v", paths, err)
	}
	for _, p := range paths {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		var r Recipe
		if e = json.Unmarshal(b, &r); e != nil {
			t.Fatal(e)
		}
		embedded, e := Get(r.ID)
		if e != nil {
			t.Fatal(e)
		}
		a, _ := json.Marshal(r)
		c, _ := json.Marshal(embedded)
		if !bytes.Equal(a, c) {
			t.Fatalf("manifest differs from embedded copy: %s", p)
		}
	}
}
