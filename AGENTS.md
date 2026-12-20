# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

A Go pipeline that collects incidents from fourteen vendor status pages into a git-versioned JSON archive (`data/`) and renders one Markdown fact sheet per ISO week (`weeks/`). No LLM, no database, no API keys. `README.md` describes the product; `PLAN.md` (Russian) holds the design and the reasoning behind every decision, including section 16 on what changed once the code met the live feeds.

## Commands

```bash
make test                       # go test -race ./...
make lint                       # gofmt gate + go vet + golangci-lint (exactly what CI runs)
make cover                      # coverage summary
make collect                    # fetch all sources, merge into data/  (only network step)
make collect SUMMARY=s.txt WARNING=w.txt  # also write the run notes the workflow commits and alerts on
make digest                     # render the week that just closed
make digest WEEK=2026-W34       # render a specific week
make testdata                   # re-capture golden feed responses from live endpoints
```

Single test: `go test ./internal/source -run TestAWSParse -v`. Package: `go test ./internal/archive/...`.

All three binaries take `-now` (RFC 3339) to pin the clock, plus `-config`, `-data`, and `-out`/`-summary`. Pinning the clock is what makes a run reproducible, and tests rely on it.

## Architecture

The pipeline is a straight line, and the two ends are deliberately disconnected:

`config.yaml` → `internal/source` (fetch + normalize) → `internal/archive` (upsert into `data/YYYY/Wnn/<vendor>.json`) → `internal/dedup` (persistent identity registry) → `internal/canonical` (timeline/provenance/integrity manifest) → `internal/score` (rank, build `index.json`) → `internal/render` (`digest.md`, `brief.md`, `summary.txt`). `internal/clock` resolves `-now` for both commands.

`cmd/collect` is the only code that touches the network. `cmd/digest` never fetches, so any past week can be re-rendered with a different threshold or score. Keep it that way. `cmd/digest` prints the rendered week to **stdout** and everything else to stderr — the workflow reads the week from there, so do not add stdout chatter. The `digest` make target is silenced with `@` for the same reason: an echoed recipe line would land in the captured week.

`internal/model` is the canonical vocabulary every other package speaks: `Incident`, `Update`, `Impact`, `Status`, `Score`, `IndexEntry`, `WeekIndex`. Parsers build `Incident` values, call `Finalize()` (derives `Key`, normalizes times to UTC, computes `DurationMinutes`, canonicalizes `Raw`), then `Validate()`, and skip the record on error rather than failing the whole feed.

## Invariants that are easy to break

**The archive is upsert-only.** Statuspage feeds hold ~50 incidents with no pagination (`?page=2` returns the same bytes). An incident missing from a feed fell out of the window; it was not retracted. Never delete on absence.

**Nothing may change on a re-run of the same data.** `archive.merge` compares the *serialized bytes* of old and new records and skips the write when they match; `Raw` is canonicalized (sorted keys, no whitespace) so a vendor reordering its JSON does not look like news; every slice is sorted with a total order. There is intentionally no "last seen" field — it would rewrite the whole archive daily and drown the git history.

The same rule covers the derived files, which carry a timestamp and would otherwise churn forever: `archive.WriteIndex` compares content while *ignoring* `GeneratedAt`, leaves the file alone when only the clock moved, and returns what is actually on disk so the digest quotes that timestamp rather than a fresh one; `cmd/digest.writeIfChanged` does the same for the three Markdown files. `TestUpsertIsIdempotent`, `TestUpsertSkipsUnchangedWeeks`, `TestWriteIndexIgnoresTheClock` and `TestAWSParseIsDeterministic` guard this.

**Source identity is global.** A new key is routed by `StartedAt`, but an existing key retains its original physical path after date corrections. Semantic week membership uses current canonical dates. Enforce collect rebuilds all relevant indices, including old and empty weeks.

**`index.json` is fully derived** from observations, the preserved identity registry, decisions and config. Never regenerate issued canonical IDs by discarding the registry. Use `make dedup-plan`, inspect the report, then `make dedup-apply` after identity-policy changes; use `make dedup-rebuild NOW=...` for derived-only recovery, and `make dedup-validate` to check integrity. The canonical manifest is written last; digest rejects mismatched inputs or outputs. Local mutators share `data/.archive.lock`. `data/` and `weeks/` are written by the scheduled workflows and committed by them — do not hand-edit either; change the code or `config.yaml` and re-render.

**`ImpactUnknown` ranks below `none`.** Slack and AWS report no severity; treating them as severe would flood the digest. They clear the threshold on duration only.

**Threshold is a disjunction:** `duration >= min_duration_minutes` OR `impact >= min_impact`. A four-minute critical outage beats a two-day minor degradation. Nothing is ever dropped from `data/` — sub-threshold incidents collapse into a one-line tail in the digest.

**A dead source is a mark, not a failure.** A vendor that stops answering leaves no trace in the incident list, so the digest and the brief open with a note naming the unavailable vendors, how long each has been silent, and the fetch error. The age comes from `SourceStatus.LastSuccessAt`, copied out of `data/state.json` at collect time, and is always measured against `idx.GeneratedAt` — never the wall clock, or re-rendering a settled week would rewrite it. Source outages alone fail `collect` only when more than `fail_threshold` of the sources are unreachable; an archive gap (`gap_warn_days`) is logged, written to `-warning` and alerted, but it never changes the exit code, because the run that is still working can record everything after the hole.

## Adding a vendor

On the Statuspage v2 schema: one entry in `config.yaml` (`vendor`, `kind: statuspage`, `url`, `weight`). Nothing else.

On a new schema: a file in `internal/source`, a `Kind` constant in `internal/config`, a case in `source.New`, the kind added to `Validate`, a golden capture in `testdata/`, and a parse test. `weight` is editorial, not technical — how much the audience cares, not how reliable the vendor is.

## Tests and goldens

Parser tests run offline against captured feed responses in `testdata/`, one per source kind. When a vendor changes its schema and a test fails, re-capture with `make testdata` rather than editing the golden by hand — the point is that the tests describe the feeds as they really are. `scripts/fetch-testdata.sh` trims the captures, except the AWS feed, which stays whole because its grouping logic needs several chains.

## Endpoint and parser gotchas

`status.stripe.com` 404s; the live host is `www.stripestatus.com`. `status.anthropic.com` redirects to `status.claude.com`, which is configured directly. AWS still serves the undocumented `rss/all.rss`; the documented replacement is a current-state snapshot with no history.

The AWS feed emits *updates*, not incidents. The epoch in its `guid` is the item's own `pubDate`, not the event start, so chains are grouped by service key and cut at a `[RESOLVED]` headline or a gap wider than 24h. Its key is derived from the first visible update, which means a chain straddling the 50-item boundary can be re-keyed and duplicated — preserved as source evidence and resolved by the narrow `identity-v1` containment rule when unambiguous. See DEDUPLICATION.md for the lifecycle and review-only cases.

Yandex Cloud's `/api/incidents` is undocumented and was read out of the status board's frontend bundle. Three things in its URL are deliberate, so do not "clean it up". The host is the board's former address, `status.cloud.yandex.ru`: a cold request to `status.yandex.cloud` gets a 403 from Yandex's antirobot, and the old host redirects there and passes. `page` is cumulative — `page=N` returns the newest 10×(N+1) incidents — so depth is that number, not a loop. `installation=ru` must stay out: it silently drops incidents filed without an installation, the zone-wide outages among them.

The Yandex Cloud parser drops `services[].icon` from `Raw` on purpose (inline SVG, three quarters of the response), takes impact from `maxLevelId` rather than `levelId`, and falls back to the last comment when a resolved incident has no `endDate`. PLAN.md section 18 has the measurements.

## Deduplication invariants

Snapshots and source records are retained. An identical fetch does not add revisions; A → B → A adds three revisions backed by two immutable payloads. Canonical projections must not call `Finalize()`, which would replace their ID with a source key. `different_incident` applies across whole groups; ambiguous aliases fail resolution. Field overrides pin every member’s current snapshot and become stale when that evidence changes. Do not fabricate timestamps to resolve negative durations: `duration_unknown: true` preserves dates, scores zero duration and is never ongoing. Only a single resolved Statuspage card whose raw ID, status and dates confirm the inversion, with no timeline overrides or conflicts, qualifies automatically. Otherwise require pinned review. Retire a reviewed duration pin explicitly with `retire_duration_override` and `supersedes` for the same members. Component display names are not IDs: never collapse distinct components solely by name.

Collect writes `-result` with independent `source_saved` and `canonical_saved` flags. `scripts/collect-publish.sh` stages only source files after canonical failure; a source-only commit keeps the job red. Test retry with mock remotes, never send notifications during historical rebuild. Full plan and verification: DEDUPLICATION_PLAN.md and DEDUPLICATION_VALIDATION.md.
