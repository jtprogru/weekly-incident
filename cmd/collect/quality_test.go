package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jtprogru/weekly-incident/internal/canonical"
	"github.com/jtprogru/weekly-incident/internal/config"
	"github.com/jtprogru/weekly-incident/internal/storage"
)

func TestCollectTimestampLifecycle(t *testing.T) {
	var body atomic.Value
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, body.Load())
	}))
	defer server.Close()
	root := t.TempDir()
	data, result := filepath.Join(root, "data"), filepath.Join(root, "result.json")
	cp, dp := filepath.Join(root, "config.yaml"), filepath.Join(root, "decisions.yaml")
	if err := storage.Write(cp, []byte("dedup:\n  mode: enforce\n  decisions: decisions.yaml\nsources:\n  - vendor: github\n    kind: statuspage\n    url: "+server.URL+"\n")); err != nil {
		t.Fatal(err)
	}
	if err := storage.Write(dp, []byte("schema_version: 1\ndecisions: []\n")); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.Load(cp)
	if err != nil {
		t.Fatal(err)
	}
	now := "2026-11-14T00:00:00Z"
	at, _ := time.Parse(time.RFC3339, now)
	collect := func(payload string, success bool) RunResult {
		t.Helper()
		body.Store(payload)
		err := runWithResult(cp, data, "", "", now, result)
		var r RunResult
		if readErr := storage.Read(result, &r); readErr != nil {
			t.Fatal(readErr)
		}
		if (err == nil) != success || !r.SourceSaved || r.CanonicalSaved != success {
			t.Fatalf("result %+v, error %v", r, err)
		}
		return r
	}
	if r := collect(statuspageBody, false); r.Analysis != nil || r.FailedPlan != nil {
		t.Fatal("missing registry was reported as completed analysis")
	}
	p, err := canonical.Prepare(data, cfg, dp, at, true, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := canonical.Apply(data, cfg, dp, p.Plan); err != nil {
		t.Fatal(err)
	}
	bad := strings.Replace(statuspageBody, `"started_at":"2026-11-12T00`, `"created_at":"2026-11-12T02`, 1)
	for range 2 {
		r := collect(bad, true)
		if r.TimestampAnomalies != 1 || r.BlockingConflicts != 0 || len(r.Diagnostics) != 1 || r.Diagnostics[0].Code != "resolved_before_created_fallback" || r.Diagnostics[0].CanonicalID != p.Incidents[0].ID {
			t.Fatalf("unexpected analysis: %+v", r.Analysis)
		}
	}
	loaded, err := canonical.Load(data, cfg, dp)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Observations.Manifest.Records["github/one"].Revisions) != 2 || !loaded.Incidents[0].DurationUnknown {
		t.Fatal("duplicate revision or missing warning")
	}
	blocked := collect(strings.Replace(bad, `"status":"resolved"`, `"status":"monitoring"`, 1), false)
	if blocked.BlockingConflicts != 1 || blocked.FailedPlan == nil || blocked.Diagnostics[0].Code != "resolved_before_started" {
		t.Fatal("blocking diagnostic or failed plan lost")
	}
	if _, err := canonical.Load(data, cfg, dp); err == nil || !strings.Contains(err.Error(), "source archive, observations") {
		t.Fatalf("stale inputs not identified: %v", err)
	}
	if r := collect(statuspageBody, true); r.TimestampAnomalies != 0 || r.FailedPlan != nil {
		t.Fatal("stale failure after correction")
	}
	loaded, err = canonical.Load(data, cfg, dp)
	if err != nil {
		t.Fatal(err)
	}
	c := loaded.Incidents[0]
	if c.ID != p.Incidents[0].ID || c.DurationUnknown || len(c.Warnings) != 0 || c.Fields.DurationMinutes == nil || *c.Fields.DurationMinutes != 60 || c.SourceVersions != 4 {
		t.Fatalf("correction lost history or retained anomaly: %+v", c)
	}
}
