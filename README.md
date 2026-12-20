# weekly-incident

[![ci](https://github.com/jtprogru/weekly-incident/actions/workflows/ci.yml/badge.svg)](https://github.com/jtprogru/weekly-incident/actions/workflows/ci.yml)
[![collect](https://github.com/jtprogru/weekly-incident/actions/workflows/collect.yml/badge.svg)](https://github.com/jtprogru/weekly-incident/actions/workflows/collect.yml)
[![digest](https://github.com/jtprogru/weekly-incident/actions/workflows/digest.yml/badge.svg)](https://github.com/jtprogru/weekly-incident/actions/workflows/digest.yml)
[![Go](https://img.shields.io/badge/go-1.26-00ADD8?logo=go&logoColor=white)](go.mod)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

Collects incidents from fourteen vendor status pages into a versioned JSON archive, and renders one Markdown fact sheet per ISO week.

It exists to feed a weekly write-up. The code gathers and ranks; a human decides what the story of the week is and writes it. There is no LLM anywhere in the pipeline, no network access in the render step, and no API key needed to run any of it.

## What it produces

```
data/2026/W34/github.json      source records; original location retained, upsert-only
data/observations/            immutable snapshots and ordered source revisions
data/identity/registry.json   persistent canonical IDs, aliases, merge/split journal
data/canonical/               derived incidents and integrity manifest
dedup/decisions.yaml           reviewed identity and field decisions
data/2026/W34/index.json       scored summary of the week, fully derived
data/state.json                last successful collect, per source
weeks/2026-W34/digest.md       the fact sheet: scored table, timelines, source health
weeks/2026-W34/brief.md        top incidents with update bodies truncated
weeks/2026-W34/summary.txt     the Telegram notification, already in HTML
```

A rendered week is in [`weeks/2026-W33/digest.md`](weeks/2026-W33/digest.md); the same week as a Telegram message is [`summary.txt`](weeks/2026-W33/summary.txt).

Every incident keeps the vendor's original payload in its `raw` field. A normalization mistake found six months from now can be repaired from the archive without asking a single vendor for anything.

The first run backfilled everything the feeds still held: 511 incidents across 72 ISO weeks, the oldest dated 2019. Everything since then arrives one daily run at a time.

## Sources

Ten vendors serve the Atlassian Statuspage v2 schema and share one parser: GitHub, Cloudflare, Datadog, Atlassian, Stripe, OpenAI, Anthropic, Grafana, CircleCI, DigitalOcean. Four need their own: Slack, GCP, AWS, Yandex Cloud.

Adding a vendor on the Statuspage schema is one entry in `config.yaml`. Adding one on a new schema is a file in `internal/source` and a case in the dispatcher.

A few endpoints are not where you would guess. `status.stripe.com` answers 404; the live host is `www.stripestatus.com`. `status.anthropic.com` redirects to `status.claude.com`. AWS still serves `status.aws.amazon.com/rss/all.rss` despite the documentation pointing at a replacement that only reports current state. Yandex Cloud is fetched through its former address, `status.cloud.yandex.ru`: a cold request to `status.yandex.cloud` itself is answered 403 by Yandex's antirobot, while the old host redirects to the same endpoint and gets through.

A source that stops answering is a mark in the week, not a failed job. The digest and the brief open with a note naming the unavailable vendors, how long each has been silent and the fetch error, because a vendor that is missing leaves no trace of itself in the incident list; the Telegram summary carries the same ages in one line. Source outages alone turn `collect` red only when more than `fail_threshold` of the sources are unreachable, and an archive gap is alerted without failing the run.

## Running it

Go 1.26 and nothing else. No database, no credentials, no services to start.

```bash
make collect              # fetch every source, merge into data/
make digest               # render the week that just closed
make digest WEEK=2026-W34 # render a specific week
make test lint            # go test -race; gofmt, go vet, golangci-lint
make cover build fmt      # the rest of the targets; make help lists them
```

`collect` is the only thing that touches the network. `digest` reads the archive alone, so a week can be re-rendered with a different threshold or a different score without re-fetching anything.

Both accept `-config`, `-data` and `-now` (RFC 3339); pinning the clock is what makes a run reproducible, and the tests rely on it. `digest` also takes `-week` and `-out`, and prints the rendered week to stdout with everything else on stderr, which is how the workflow learns which week it just built. `collect` also takes `-result` for separate source/canonical persistence status, diagnostics and the failed plan when available. Missing analysis counters mean reconciliation did not produce a plan, not zero conflicts. It takes `-summary` for the commit message and `-warning` for the archive-gap alert, both written only when there is something to say.

Parser tests run offline against feed responses captured in `testdata/`. When a vendor changes its schema and a test fails, re-capture with `make testdata` instead of editing the golden by hand.

## Scheduling

`collect.yml` runs daily at 06:00 UTC. Daily rather than weekly, because vendor feeds hold a fixed number of incidents and Statuspage has no pagination: `?page=2` returns the same bytes. Fifty incidents is 62 days of history for GitHub but only 20 for Cloudflare, so a weekly cadence would leave two missed runs of slack before data is lost permanently. The daily commit doubles as the repository activity that keeps GitHub from disabling the schedule after 60 idle days.

`digest.yml` runs Mondays at 07:00 UTC and covers the week that just closed. It also accepts a week by hand through `workflow_dispatch`.

Both write to `main` and share a `concurrency: archive` group; if a push still loses a race, the job resyncs onto the new tip and re-runs itself. Collect merges upsert-only and digest reads only the archive, so the second pass lands exactly what the first one would have.

`ci.yml` gates every push and pull request on `make lint`, `make test` and `make dedup-validate`, so the gate is `gofmt -l`, `go vet`, golangci-lint and `go test -race` — the same four checks a developer runs locally, from the same targets. The scheduled workflows call `make collect` and `make digest` for the same reason: the only thing CI adds is the git plumbing around them.

The collect job summary lists timestamp warnings and blocking groups. Check the run's `collect-…` artifact for `result.json` and `summary.md` (14 days for warnings, 30 days for failures). A failed canonical commit also includes `plan.json`; review a fresh local plan before applying. Telegram reports new timestamp warnings only, compared with the last published canonical view. Resolved warnings appear only in the summary.

All three need `TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID` as repository secrets for [notiflow](https://github.com/jtprogru/notiflow) notifications: the week's summary on Monday, a failure alert from either job, and a separate alert when `collect` finds the archive going stale. That last one matters more than it looks — a gap in the archive is silent damage, and the incidents that aged out of the feeds are gone for good.

## Deduplication and historical rebuilds

The checked-in configuration uses `dedup.mode: enforce`. Source records and
snapshots remain intact; indexes and releases count canonical incidents.
Identity resolution runs across all weeks before selecting the reporting week.
The 2026-11-14 migration preserved 1,195 source records from 14 vendors and
produced 1,194 canonical incidents across 84 weeks. After reconciling upstream
`ae88b6b`, the archive contains 1,210 source records, 1,353 saved revisions and
1,209 canonical incidents; all prior snapshots and IDs are retained. This is a count under the
current rules, not proof that every semantic duplicate has been found.

```bash
make dedup-audit NOW=2026-11-14T00:00:00Z  # candidates and evidence only
make dedup-plan NOW=2026-11-14T00:00:00Z   # preview decisions, fields, scores, tops
# Inspect reports/dedup/plan.md and plan.json before applying.
make dedup-apply                         # refuses stale or edited plans
make dedup-rebuild NOW=2026-11-14T00:00:00Z # all weeks, no notifications
make dedup-validate                      # hashes, membership, decisions, builder
```

Use a suitable fixed `NOW` for a new review. `apply` uses the time inside its
plan; it does not silently substitute today's clock. The Make targets use
`data`, `config.yaml`, `weeks` and `reports/dedup`; the binary accepts explicit
paths for a copy of the archive. Full commands, decision examples, recovery and
rollback are in [DEDUPLICATION.md](DEDUPLICATION.md). The completed checklist is
in [DEDUPLICATION_PLAN.md](DEDUPLICATION_PLAN.md); migration evidence is in
[DEDUPLICATION_VALIDATION.md](DEDUPLICATION_VALIDATION.md).

`audit-v1` proposes candidates from repeated source keys, event URLs, update IDs
and exact timestamp/body matches. AWS's common status URL is excluded. Audit
never merges anything. `identity-v1` permits automatic AWS merges only for an
unambiguous containment of at least two distinct non-template updates on the
same service-region, without contradictory closure evidence. Other candidates
require decisions in `dedup/decisions.yaml`. Similar titles alone and
cross-vendor correlations do not create identity groups. Fuzzy rules are not
enabled.

`off` renders source records; `shadow` additionally writes a comparison without
saving identity decisions; `enforce` renders the validated canonical view.
Changing rules or decisions requires `plan`/`apply`. A damaged derived artifact
blocks digest generation until rebuilt. Collect saves source observations first
and reports source/canonical success separately so its workflow can preserve
source data even when reconciliation fails.

## The score

`duration_minutes × max(1, component_count) × vendor_weight`.

Every multiplier is printed next to the row it produced, so the ordering can be explained without reading the code. An unresolved incident is measured against render time and marked `ongoing`.

A single resolved Statuspage card with inverted dates gets unknown duration automatically only when its raw ID, status, onset (or creation fallback) and resolution confirm the normalized values. Merged, edited or ambiguous timelines still require review. Their duration contribution to the score is zero, their original timestamps are preserved, and the digest shows a warning; zero contribution does not mean a zero-minute outage. Components with the same display name may have different vendor IDs, so their source multiplicity is retained.

The score sorts and suggests; it does not decide. Picking the incident of the week is an editorial call.

An incident earns a full entry in the digest if it ran at least `min_duration_minutes` **or** its impact is at least `min_impact`. The disjunction is deliberate: a four-minute critical outage says more than a two-day minor degradation. Everything else collapses into a one-line tail, and nothing is ever dropped from `data/`.

## Known limitations

**Azure is absent.** It has no machine-readable history. Its RSS feed reports only active events and was empty when measured.

**Scheduled maintenances are not collected.** Different endpoint, different semantics, and almost never material for a write-up. A maintenance that turns into an outage gets a real incident from the vendor anyway.

**History before the first run is unrecoverable.** The backfill got whatever the feeds happened to hold that day, which is deep for GitHub and shallow for Cloudflare. Feed depth is finite and unpaginated, so a long gap between runs leaves a permanent hole; that is why `collect` warns when the archive goes stale.

**AWS, Slack and Yandex Cloud use undocumented endpoints.** They can change shape or disappear without notice.

**Yandex Cloud is reached through a redirect that is observed, not understood.** The 403 on a direct request and the pass through the old host were measured from one European address on 2026-10-12. Nothing explains the difference, so this is the source most likely to go dark, and the first thing to re-check when it does.

**Yandex Cloud has two severity levels in practice.** `Minor` and `Unavailable`. The second covers anything from one service to a whole availability zone and is recorded as `major`.

**Yandex Cloud names every affected service.** A zone-wide outage lists eighty-odd components and the score multiplies by that count, so such an incident outscores the rest of its week dozens of times over. The ordering is right; the margin says nothing.

**AWS incidents have no stable identifier.** The key is derived from the first update visible in the feed, so a chain sitting on the boundary of the 50-item window can be re-keyed and land in the archive twice. Both source records are retained, while the canonical layer groups chains meeting the narrow AWS containment rule. Inconclusive chains remain separate.

**AWS start times are approximate.** The archive records the first update that reached the feed. The true onset appears only in prose inside the final summary ("Starting August 14 7:33 PM PDT"), which is not worth parsing with a regex.

**Slack and AWS report no severity.** Their incidents carry `impact: unknown` and can only clear the digest threshold on duration.

**GCP publishes sparsely.** Four incidents in the half-year before this was written, but each arrives with a full postmortem.

## Data and licensing

The code is MIT licensed. The incident data is collected from public vendor status pages; the wording of those updates belongs to the vendors who wrote it. What gets published elsewhere are the facts — who, what, when, how long, which components — with a link to the source. Direct quotes stay short and in quotation marks.

The crawler sends a `User-Agent` naming this repository, and makes fourteen requests a day.

`data/` and `weeks/` are written by the scheduled workflows and committed by them. Do not hand-edit either: change the code or `config.yaml` and re-render.

## Layout

```
cmd/collect      fetch and merge
cmd/digest       render a week from the validated canonical view
cmd/dedup        audit, plan/apply, validate, rebuild
internal/model   source Incident, Update, Score, WeekIndex, canonical metadata
internal/dedup   candidates, decisions, stable identities and aliases
internal/canonical timelines, field provenance, manifests, score comparisons
internal/storage atomic writes and local archive lock
internal/config  config.yaml
internal/source  statuspage.go, slack.go, gcp.go, awsrss.go, yandexcloud.go
internal/archive ISO weeks, global upsert, immutable observations, state
internal/clock   -now, so a run can be pinned to a moment
internal/score   ranking and the week index
internal/render  digest.md, brief.md, the Telegram notification
testdata         captured feed responses; refresh with make testdata
scripts          fetch-testdata.sh
.github/workflows ci, collect, digest
PLAN.md          the design, including the reasoning behind each decision
```
