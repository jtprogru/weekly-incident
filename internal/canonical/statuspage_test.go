package canonical

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jtprogru/weekly-incident/internal/archive"
	"github.com/jtprogru/weekly-incident/internal/config"
	"github.com/jtprogru/weekly-incident/internal/dedup"
	"github.com/jtprogru/weekly-incident/internal/model"
	"github.com/jtprogru/weekly-incident/internal/score"
)

func TestStatuspageDurationEvidence(t *testing.T) {
	const raw = `{"id":"one","status":"resolved","started_at":"2026-11-14T00:00:00Z","resolved_at":"2026-11-13T23:59:59Z"}`
	for _, tc := range []struct{ name, raw, warning string }{
		{"reported", raw, "vendor_resolved_before_started"},
		{"fallback", strings.Replace(raw, "started_at", "created_at", 1), "resolved_before_created_fallback"},
		{"wrong incident", strings.Replace(raw, "one", "other", 1), ""},
		{"wrong end", strings.Replace(raw, "23:59:59", "23:59:58", 1), ""},
		{"wrong start", strings.Replace(raw, "00:00:00", "00:00:01", 1), ""},
		{"wrong status", strings.Replace(raw, `"resolved"`, `"investigating"`, 1), ""},
		{"missing evidence", `{}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			end := testNow.Add(-time.Second)
			in := model.Incident{Vendor: "test", NativeID: "one", StartedAt: testNow, ResolvedAt: &end, Status: model.StatusResolved, Impact: model.ImpactMinor, Raw: json.RawMessage(tc.raw)}
			in.Finalize()
			a := archive.New(t.TempDir())
			if _, err := a.Upsert([]model.Incident{in}, testNow); err != nil {
				t.Fatal(err)
			}
			o, err := a.ReadObservations()
			if err != nil {
				t.Fatal(err)
			}
			group := dedup.Group{ID: "ci-test", Members: []string{in.Key}}
			kinds := map[string]config.Kind{"test": config.KindStatuspage}
			c, err := buildGroup(o, group, nil, kinds)
			if err != nil {
				t.Fatal(err)
			}
			if tc.warning == "" {
				if len(c.Conflicts) != 1 || c.DurationUnknown {
					t.Fatalf("unverified dates accepted: %+v", c)
				}
				return
			}
			if len(c.Conflicts) != 0 || !c.DurationUnknown || len(c.Warnings) != 1 || c.Warnings[0] != tc.warning || c.Fields.DurationMinutes != nil || !c.Fields.StartedAt.Equal(testNow) || !c.Fields.ResolvedAt.Equal(end) {
				t.Fatalf("bad duration or evidence: %+v", c)
			}
			p := c.Projection()
			d := config.Digest{MinDurationMinutes: 1, MinImpact: model.ImpactMajor}
			if n, ongoing := p.DurationAt(testNow.Add(time.Hour)); n != 0 || ongoing || score.AboveThreshold(p, d, testNow.Add(time.Hour)) {
				t.Fatal("unknown duration scored as ongoing")
			}
			p.Impact = model.ImpactCritical
			if !score.AboveThreshold(p, d, testNow) {
				t.Fatal("impact threshold bypassed")
			}
			pin := dedup.Decision{ID: "review", Type: "field_override", Members: group.Members, Field: "started_at", Value: testNow.Format(time.RFC3339), ExpectedHashes: map[string]string{in.Key: o.Manifest.Records[in.Key].Revisions[0].Hash}}
			for _, check := range []struct {
				kind   config.Kind
				active []dedup.Decision
			}{{config.KindGCP, nil}, {config.KindStatuspage, []dedup.Decision{pin}}} {
				kinds["test"] = check.kind
				c, err := buildGroup(o, group, check.active, kinds)
				if err != nil || len(c.Conflicts) == 0 {
					t.Fatalf("expected strict policy: %+v %v", c, err)
				}
			}
		})
	}
}
