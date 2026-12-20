package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jtprogru/weekly-incident/internal/storage"
)

func TestCollectReport(t *testing.T) {
	script, err := filepath.Abs("../../scripts/collect-report.py")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	write := func(name, text string) {
		t.Helper()
		if err := storage.Write(filepath.Join(root, name), []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	write("data/canonical/incidents.json", `[{"duration_unknown":true,"members":["test/known"],"warnings":["bad_dates"]}]`)
	for _, args := range [][]string{{"init", "-q"}, {"add", "data"}, {"-c", "user.name=test", "-c", "user.email=test@example.invalid", "commit", "-qm", "base"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git: %v %s", err, out)
		}
	}
	const result = "reports/collect/result.json"
	report := func(outcome, payload string) string {
		t.Helper()
		write(result, payload)
		write("output", "")
		cmd := exec.Command("python3", script)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "BASE=HEAD", "PUBLISHED=yes", "OUTCOME="+outcome, "GITHUB_OUTPUT=output", "GITHUB_STEP_SUMMARY=summary")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("report: %v %s", err, out)
		}
		return read("output")
	}
	const known = `{"canonical_saved":true,"timestamp_anomalies":1,"diagnostics":[{"severity":"warning","code":"bad_dates","canonical_id":"ci-one","members":["test/known"],"started_at":"start"}]}`
	if out := report("success", known); out != "warnings=yes\n" {
		t.Fatalf("alert repeated: %q", out)
	}
	if out := report("success", strings.Replace(known, "test/known", `test/<b>\nattack=1`, 1)); !strings.Contains(out, "alert=1 new: test/&lt;b&gt;") || strings.Contains(out, "\nattack=") {
		t.Fatalf("unsafe output: %q", out)
	}
	if out := report("success", `{"canonical_saved":true,"timestamp_anomalies":0}`); out != "" || !strings.Contains(read("reports/collect/summary.md"), "No longer flagged") {
		t.Fatal("unexpected recovery alert or missing summary")
	}
	out := report("failure", `{"canonical_saved":false,"blocking_conflicts":1,"diagnostics":[{"severity":"error","code":"field:status","members":["test/one","test/two"],"canonical_id":"ci-one","started_at":"start"}],"failed_plan":{"conflicts":{"ci-one":["field:status"]}}}`)
	if !strings.Contains(out, "test/one, test/two: field:status") || strings.Contains(read(result), "failed_plan") || !strings.Contains(read("reports/collect/plan.json"), "field:status") {
		t.Fatalf("missing diagnostics: %q", out)
	}
}
