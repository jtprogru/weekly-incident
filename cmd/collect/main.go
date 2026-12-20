// Command collect fetches every configured status feed and merges what it
// finds into the archive.
//
// It runs daily rather than weekly. Feed depth is finite and unpaginated —
// 50 incidents, which is 20 days for Cloudflare — so a weekly cadence would
// leave only two missed runs of slack before data is lost for good.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/jtprogru/weekly-incident/internal/archive"
	"github.com/jtprogru/weekly-incident/internal/canonical"
	"github.com/jtprogru/weekly-incident/internal/clock"
	"github.com/jtprogru/weekly-incident/internal/config"
	"github.com/jtprogru/weekly-incident/internal/model"
	"github.com/jtprogru/weekly-incident/internal/score"
	"github.com/jtprogru/weekly-incident/internal/source"
	"github.com/jtprogru/weekly-incident/internal/storage"
)

func main() {
	var (
		configPath  = flag.String("config", "config.yaml", "path to config.yaml")
		dataDir     = flag.String("data", "data", "archive root directory")
		summaryPath = flag.String("summary", "", "write a one-line run summary here (for the commit message)")
		warningPath = flag.String("warning", "", "write an archive-gap warning here, if there is one (for the alert)")
		resultPath  = flag.String("result", "", "machine-readable source/canonical save status")
		nowFlag     = flag.String("now", "", "override the current time, RFC3339 (for reproducible runs)")
	)
	flag.Parse()

	log.SetFlags(0)
	if err := runWithResult(*configPath, *dataDir, *summaryPath, *warningPath, *nowFlag, *resultPath); err != nil {
		log.Fatalf("collect: %v", err)
	}
}

func run(configPath, dataDir, summaryPath, warningPath, nowFlag string) error {
	return runWithResult(configPath, dataDir, summaryPath, warningPath, nowFlag, "")
}

type RunResult struct {
	SourceSaved    bool `json:"source_saved"`
	CanonicalSaved bool `json:"canonical_saved"`
	SourcesOK      int  `json:"sources_ok"`
	SourcesTotal   int  `json:"sources_total"`
	*Analysis
	FailedPlan *canonical.Plan `json:"failed_plan,omitempty"`
}

// Analysis is absent when reconciliation never produced a plan, not a clean bill of health.
type Analysis struct {
	SourceRecords      int                    `json:"source_records"`
	CanonicalIncidents int                    `json:"canonical_incidents"`
	TimestampAnomalies int                    `json:"timestamp_anomalies"`
	BlockingConflicts  int                    `json:"blocking_conflicts"`
	Diagnostics        []canonical.Diagnostic `json:"diagnostics,omitempty"`
}

func describe(plan canonical.Plan) *Analysis {
	a := &Analysis{SourceRecords: plan.Statistics.SourceRecords, CanonicalIncidents: plan.Statistics.Incidents, BlockingConflicts: len(plan.Conflicts), Diagnostics: plan.Diagnostics}
	for _, d := range plan.Diagnostics {
		action := "inspect_plan"
		if d.Severity == "warning" {
			a.TimestampAnomalies++
			action = "duration_unknown"
		}
		log.Printf("%s canonical: code=%q vendor=%q members=%q canonical_id=%q started_at=%v resolved_at=%v action=%s", strings.ToUpper(d.Severity), d.Code, d.Vendor, d.Members, d.CanonicalID, d.StartedAt, d.ResolvedAt, action)
	}
	log.Printf("canonical: %d source records, %d incidents, %d timestamp anomalies, %d blocking groups", a.SourceRecords, a.CanonicalIncidents, a.TimestampAnomalies, a.BlockingConflicts)
	return a
}

func runWithResult(configPath, dataDir, summaryPath, warningPath, nowFlag, resultPath string) error {
	result := RunResult{}
	saveResult := func() error {
		if resultPath == "" {
			return nil
		}
		return storage.WriteJSON(resultPath, result)
	}
	if err := saveResult(); err != nil {
		return err
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	now, err := clock.Now(nowFlag)
	if err != nil {
		return err
	}

	release, err := storage.Lock(dataDir)
	if err != nil {
		return err
	}
	defer release()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	arc := archive.New(dataDir)
	state, err := arc.LoadState()
	if err != nil {
		return err
	}

	// The gap is reported before anything else runs: it describes data that is
	// already unrecoverable, and nothing later in this run can reveal it.
	if warning := gapWarning(state, cfg, now); warning != "" {
		log.Print(warning)
		if warningPath != "" {
			if err := os.WriteFile(warningPath, []byte(warning+"\n"), 0o644); err != nil {
				return fmt.Errorf("write warning: %w", err)
			}
		}
	}

	fetcher := source.NewFetcher(cfg)
	var (
		incidents []model.Incident
		statuses  []model.SourceStatus
		failed    int
		seen      int
	)

	for _, sc := range cfg.Sources {
		src, err := source.New(sc)
		if err != nil {
			return fmt.Errorf("source %q: %w", sc.Vendor, err)
		}
		st := model.SourceStatus{Vendor: sc.Vendor, FetchedAt: now}

		res, err := src.Fetch(ctx, fetcher)
		switch {
		case err != nil:
			// One dead vendor is a line in the digest, not a failed run. The
			// threshold below decides when it stops being tolerable.
			st.OK = false
			st.Error = err.Error()
			failed++
			log.Printf("%-13s FAILED: %v", sc.Vendor, err)
		default:
			st.OK = true
			st.IncidentsSeen = len(res.Incidents)
			st.ParseErrors = res.ParseErrors
			incidents = append(incidents, res.Incidents...)
			seen += len(res.Incidents)
			state.Sources[sc.Vendor] = now
			// A healthy source says nothing. Fourteen "0 parse errors" lines
			// every day are noise that trains you to skip the log, and the
			// per-source counts are kept in index.json anyway. Only the
			// notable cases speak up.
			if res.ParseErrors > 0 {
				log.Printf("%-13s %d of %d records unparseable and dropped",
					sc.Vendor, res.ParseErrors, len(res.Incidents)+res.ParseErrors)
			}
		}

		// Carry the last good fetch forward so the digest can say how long a
		// dead source has been dead. A source that just answered has already
		// stamped state.Sources with this run's clock.
		if last, ok := state.Sources[sc.Vendor]; ok && !last.IsZero() {
			last := last
			st.LastSuccessAt = &last
		}
		statuses = append(statuses, st)

		if ctx.Err() != nil {
			return ctx.Err()
		}
	}

	stats, err := arc.Upsert(incidents, now)
	if err != nil {
		return err
	}
	state.LastCollectAt = now
	if err := arc.SaveState(state); err != nil {
		return err
	}

	summary := fmt.Sprintf("collect: %d new, %d updated, %d seen, %d/%d sources ok%s",
		stats.Created, stats.Updated, seen, len(cfg.Sources)-failed, len(cfg.Sources), weekSuffix(stats.Weeks))
	log.Print(summary)
	if summaryPath != "" {
		if err := os.WriteFile(summaryPath, []byte(summary+"\n"), 0o644); err != nil {
			return fmt.Errorf("write summary: %w", err)
		}
	}

	result.SourcesTotal = len(cfg.Sources)
	result.SourcesOK = result.SourcesTotal - failed
	result.SourceSaved = true
	if err := saveResult(); err != nil {
		return err
	}
	switch cfg.Dedup.Mode {
	case "enforce":
		p, err := canonical.Prepare(dataDir, cfg, cfg.DecisionsPath(configPath), now, true, false)
		if err != nil {
			return fmt.Errorf("sources saved; canonical reconciliation failed: %w", err)
		}
		result.Analysis = describe(p.Plan)
		if err := canonical.Commit(dataDir, p, cfg, statuses, stats.Weeks); err != nil {
			result.FailedPlan = &p.Plan
			if reportErr := saveResult(); reportErr != nil {
				log.Printf("could not save diagnostics: %v", reportErr)
			}
			return fmt.Errorf("sources saved; canonical build failed: %w", err)
		}
	case "shadow":
		p, err := canonical.Prepare(dataDir, cfg, cfg.DecisionsPath(configPath), now, true, true)
		if err != nil {
			return err
		}
		if err := storage.WriteJSON(filepath.Join(filepath.Dir(configPath), "reports/dedup/shadow.json"), p.Plan); err != nil {
			return err
		}
		if err := writeIndexes(arc, stats.Weeks, statuses, cfg, now); err != nil {
			return err
		}
	default:
		if err := writeIndexes(arc, stats.Weeks, statuses, cfg, now); err != nil {
			return err
		}
	}
	result.CanonicalSaved = true
	if err := saveResult(); err != nil {
		return err
	}

	// Losing more than half the sources points at this side of the wire, not at
	// nine vendors breaking at once.
	if share := float64(failed) / float64(len(cfg.Sources)); share > cfg.Collect.FailThreshold {
		return fmt.Errorf("%d of %d sources failed, over the %.0f%% threshold",
			failed, len(cfg.Sources), cfg.Collect.FailThreshold*100)
	}
	return nil
}

// writeIndexes rebuilds index.json for every week this run changed. A late
// postmortem lands in the week its incident began, so past weeks get rewritten
// too. Weeks the run did not change keep the index they already have, which is
// what stops a daily run from touching every week the feeds still reach.
func writeIndexes(arc *archive.Archive, weeks []archive.Week, statuses []model.SourceStatus, cfg *config.Config, now time.Time) error {
	for _, w := range weeks {
		incidents, err := arc.LoadWeek(w)
		if err != nil {
			return err
		}
		if _, err := arc.WriteIndex(w, score.BuildIndex(w, incidents, statuses, cfg, now)); err != nil {
			return err
		}
	}
	return nil
}

// gapWarning describes a hole the archive cannot fill, or returns empty when
// the run is on schedule. Nothing downstream can detect this after the fact:
// the missing incidents simply never appear.
func gapWarning(state archive.State, cfg *config.Config, now time.Time) string {
	if state.LastCollectAt.IsZero() {
		return ""
	}
	gap := now.Sub(state.LastCollectAt)
	if gap <= time.Duration(cfg.Collect.GapWarnDays)*24*time.Hour {
		return ""
	}
	return fmt.Sprintf("WARNING: %.0f days since the last collect (%s). Feeds hold about 50 "+
		"incidents and have no pagination, so anything that aged out in that window is gone for good.",
		gap.Hours()/24, state.LastCollectAt.Format(time.RFC3339))
}

// weekSuffix names the weeks the run changed. The first collect against empty
// storage backfills whatever the feeds still hold, which reached 72 weeks in
// practice, so long lists collapse to a range rather than filling the commit
// message.
func weekSuffix(weeks []archive.Week) string {
	if len(weeks) == 0 {
		return ""
	}
	ids := make([]string, len(weeks))
	for i, w := range weeks {
		ids[i] = w.String()
	}
	sort.Strings(ids)
	if len(ids) > 4 {
		return fmt.Sprintf(" (%d weeks, %s..%s)", len(ids), ids[0], ids[len(ids)-1])
	}
	return " (" + strings.Join(ids, ", ") + ")"
}
