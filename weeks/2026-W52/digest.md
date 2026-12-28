# Week 2026-W52

2026-12-21 to 2026-12-27 (UTC). Generated 2026-12-28 14:57.

18 canonical incidents, 8 above threshold.

18 source records (27 saved revisions) → 18 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 60 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 60 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## Above threshold

| # | Vendor | Incident | Started (UTC) | Duration | Impact | Components | Score |
|---|--------|----------|---------------|----------|--------|------------|-------|
| 1 | cloudflare | [Increased latency and cache purge delays in London, UK](https://www.cloudflarestatus.com/incidents/hbkppuwxmyjw) | 2026-12-23 03:12 | 4h 17m | minor | CDN Cache Purge, CDN/Cache, London, United Kingdom - (LHR) | 1388 = 257 × 3 × 1.8 |
| 2 | grafana | [Delayed personal notifications in IRM (prod-eu-west-0)](https://stspg.io/5y6n64n59qr9) | 2026-12-23 09:26 | 6h 34m | minor | GCP Belgium - prod-eu-west-0, Incident Management and Response (IRM) | 788 = 394 × 2 × 1.0 |
| 3 | grafana | [Degraded Metrics (Mimir) query performance in GCP us-central1](https://stspg.io/0w13cdhxgw57) | 2026-12-27 11:30 | 6h 9m | none | GCP US Central - prod-us-central-0: Querying, GCP US Central - prod-us-central-5: Querying | 738 = 369 × 2 × 1.0 |
| 4 | grafana | [Elevated errors on Logs (Loki) queries in GCP us-central1](https://stspg.io/dl0c2g5x31bd) | 2026-12-27 11:33 | 6h 7m | none | GCP US Central - prod-us-central-0, GCP US Central - prod-us-central-5 | 734 = 367 × 2 × 1.0 |
| 5 | cloudflare | [Increased HTTP Errors in Amsterdam](https://www.cloudflarestatus.com/incidents/afbqfnpw4xve) | 2026-12-21 14:27 | 3h 54m | minor | Amsterdam, Netherlands - (AMS) | 421 = 234 × 1 × 1.8 |
| 6 | cloudflare | [Network Performance Issues in Queretaro, Mexico](https://www.cloudflarestatus.com/incidents/pjzreomy4hq0) | 2026-12-23 18:52 | 2h 26m | none | Queretaro, Mexico - (QRO) | 263 = 146 × 1 × 1.8 |
| 7 | grafana | [Fleet management Degraded performance](https://stspg.io/5pvd9yf8vgrh) | 2026-12-21 20:39 | 4h 7m | minor | Fleet Management | 247 = 247 × 1 × 1.0 |
| 8 | github | [Missing Code Scanning/Quality runs on some PRs](https://stspg.io/zcn5640kpqlf) | 2026-12-22 16:30 | 12m | critical | — | 18 = 12 × 1 × 1.5 |

Score is duration in minutes, times component count, times vendor weight.

## Timelines

### 1. cloudflare — Increased latency and cache purge delays in London, UK

- URL: https://www.cloudflarestatus.com/incidents/hbkppuwxmyjw
- Started: 2026-12-23 03:12 UTC
- Resolved: 2026-12-23 07:30 UTC
- Duration: 4h 17m
- Impact: minor, status: resolved
- Components: CDN Cache Purge, CDN/Cache, London, United Kingdom - (LHR)
- Canonical incident: [ci-dc08ac74e3997afc81ccb831](#ci-dc08ac74e3997afc81ccb831)

- `2026-12-23 03:12` **monitoring** — Between 02:22 and 03:04 UTC, some customers experienced increased latency and delayed cache purges in London, UK. A fix is in place and we are monitoring the results.
- `2026-12-23 07:30` **resolved** — This incident has been resolved.

### 2. grafana — Delayed personal notifications in IRM (prod-eu-west-0)

- URL: https://stspg.io/5y6n64n59qr9
- Started: 2026-12-23 09:26 UTC
- Resolved: 2026-12-23 16:01 UTC
- Duration: 6h 34m
- Impact: minor, status: resolved
- Components: GCP Belgium - prod-eu-west-0, Incident Management and Response (IRM)
- Canonical incident: [ci-22d2e1947dea3cd08c328c59](#ci-22d2e1947dea3cd08c328c59)

- `2026-12-23 09:26` **identified** — We are investigating delays to personal notifications and escalations in Grafana IRM in the prod-eu-west-0 region. Starting at approximately 08:00 UTC, a high volume of alerts from a single stack caused Microsoft Teams notification traffic to exceed rate limits and created a backlog. Between approximately 08:01 and 08:23 UTC, personal notifications and escalations were delayed by around one minute for some customers. Processing has since returned to normal. We have not confirmed any permanent notification loss, and we have not seen ongoing impact to other customers. We are working to clear the backlog and continuing to monitor notification delivery. We will continue to asses and updated accordingly.
- `2026-12-23 10:35` **identified** — We are continuing to work on a backlog of notification retries in Grafana IRM in the prod-eu-west-0 region
- `2026-12-23 11:40` **monitoring** — General alert notification and escalation processing is operating normally. We continue to observe delays affecting some Microsoft Teams notifications and updates to existing Teams alert messages. The backlog is gradually decreasing, and we are continuing to monitor recovery. We have not confirmed any permanent notification loss.
- `2026-12-23 12:46` **monitoring** — There are no changes since our last update. General alert notification and escalation processing continues to operate normally. We continue to observe delays affecting some Microsoft Teams notifications and updates to existing Teams alert messages. The backlog is gradually decreasing, and we are continuing to monitor recovery. We have not confirmed any permanent notification loss. We will continue to asses and update accordingly.
- `2026-12-23 13:54` **monitoring** — The backlog continues to decrease, and general alert notification and escalation processing remains healthy. Most of the remaining delays affect updates to existing Microsoft Teams alert messages. Some personal Teams notifications may still experience delays if they require a retry. We continue to monitor recovery and have not confirmed any permanent notification loss.
- `2026-12-23 15:48` **monitoring** — The backlog continues to decrease, and general alert notification and escalation processing remains healthy. We have identified a small number of personal Microsoft Teams notifications that failed after exhausting all delivery retries during the original incident. Most remaining retries relate to updates to existing Teams alert messages. We continue to monitor recovery and assess the remaining customer impact.
- `2026-12-23 16:01` **resolved** — This incident has been resolved.

### 3. grafana — Degraded Metrics (Mimir) query performance in GCP us-central1

- URL: https://stspg.io/0w13cdhxgw57
- Started: 2026-12-27 11:30 UTC
- Resolved: 2026-12-27 17:39 UTC
- Duration: 6h 9m
- Impact: none, status: resolved
- Components: GCP US Central - prod-us-central-0: Querying, GCP US Central - prod-us-central-5: Querying
- Canonical incident: [ci-008e349a30d62455b04f747a](#ci-008e349a30d62455b04f747a)

- `2026-12-27 11:30` **investigating** — We are investigating an issue affecting the read path of Grafana Cloud Metrics (Mimir) for stacks hosted in the prod-us-central-0 and prod-us-central-5 clusters (GCP us-central1)
- `2026-12-27 12:19` **monitoring** — The issue affecting Grafana Cloud in the prod-us-central-0 and prod-us-central-5 clusters (GCP us-central1) has been resolved. We are now monitoring to confirm that service remains stable. The issue was caused by a problem with our cloud provider's infrastructure, which led to temporary unavailability of some services in the region.
- `2026-12-27 17:39` **resolved** — This incident has been resolved. Thank you for your patience.

### 4. grafana — Elevated errors on Logs (Loki) queries in GCP us-central1

- URL: https://stspg.io/dl0c2g5x31bd
- Started: 2026-12-27 11:33 UTC
- Resolved: 2026-12-27 17:40 UTC
- Duration: 6h 7m
- Impact: none, status: resolved
- Components: GCP US Central - prod-us-central-0, GCP US Central - prod-us-central-5
- Canonical incident: [ci-27e3f245a0e7fa50f32a4925](#ci-27e3f245a0e7fa50f32a4925)

- `2026-12-27 11:33` **investigating** — We are investigating an issue affecting the read path of Grafana Cloud Logs (Loki) in the prod-us-central-0 and prod-us-central-5 clusters (GCP us-central1).
- `2026-12-27 12:23` **monitoring** — The issue affecting Grafana Cloud Logs (Loki) in the prod-us-central-0 and prod-us-central-5 clusters (GCP us-central1) has been resolved and we are monitoring to confirm that service remains stable. The incident was caused by excessive disk latency resulting from an incident with our cloud provider. It affected the read path and parts of the write path.
- `2026-12-27 17:40` **resolved** — This incident has been resolved. Thank you for your patience.

### 5. cloudflare — Increased HTTP Errors in Amsterdam

- URL: https://www.cloudflarestatus.com/incidents/afbqfnpw4xve
- Started: 2026-12-21 14:27 UTC
- Resolved: 2026-12-21 18:22 UTC
- Duration: 3h 54m
- Impact: minor, status: resolved
- Components: Amsterdam, Netherlands - (AMS)
- Canonical incident: [ci-ef6fcc56ac855b30b0348a81](#ci-ef6fcc56ac855b30b0348a81)

- `2026-12-21 14:27` **investigating** — Cloudflare is investigating an increased level of HTTP errors in Amsterdam (AMS). We are working to analyse and mitigate this problem. More updates to follow shortly.
- `2026-12-21 14:40` **monitoring** — A fix has been implemented and we are monitoring the results. Impact was observed between 13:35 and 13:51 UTC.
- `2026-12-21 18:22` **resolved** — This incident has been resolved.

### 6. cloudflare — Network Performance Issues in Queretaro, Mexico

- URL: https://www.cloudflarestatus.com/incidents/pjzreomy4hq0
- Started: 2026-12-23 18:52 UTC
- Resolved: 2026-12-23 21:18 UTC
- Duration: 2h 26m
- Impact: none, status: resolved
- Components: Queretaro, Mexico - (QRO)
- Canonical incident: [ci-bc6a4b56c0f03c7bc20452a9](#ci-bc6a4b56c0f03c7bc20452a9)

- `2026-12-24 06:56` **resolved** — Between 18:52 and 21:18 UTC on December 23, 2026. Cloudflare experienced issues with network performance in Queretaro, Mexico. This resulted in elevated 5xx errors, latency and connection timeouts for traffic passing through this location. This incident has been resolved.

### 7. grafana — Fleet management Degraded performance

- URL: https://stspg.io/5pvd9yf8vgrh
- Started: 2026-12-21 20:39 UTC
- Resolved: 2026-12-22 00:46 UTC
- Duration: 4h 7m
- Impact: minor, status: resolved
- Components: Fleet Management
- Canonical incident: [ci-add6f7b5d52fcea85e2a4cea](#ci-add6f7b5d52fcea85e2a4cea)

- `2026-12-21 20:39` **investigating** — We are investigating degraded performance for Fleet Management in prod-us-west-0. Some collectors may time out or be slow when fetching their configuration from Fleet Management. We are investigating and will share another update as soon as we have more information.
- `2026-12-21 22:55` **investigating** — We are continuing to investigate this issue.
- `2026-12-22 00:46` **resolved** — This incident has been resolved.

### 8. github — Missing Code Scanning/Quality runs on some PRs

- URL: https://stspg.io/zcn5640kpqlf
- Started: 2026-12-22 16:30 UTC
- Resolved: 2026-12-22 16:43 UTC
- Duration: 12m
- Impact: critical, status: resolved
- Components: —
- Canonical incident: [ci-a58c6c1214e38c72e5ff6085](#ci-a58c6c1214e38c72e5ff6085)

- `2026-12-22 16:30` **investigating** — We are investigating reports of impacted performance for some GitHub services.
- `2026-12-22 16:31` **monitoring** — The degradation has been mitigated. We are monitoring to ensure stability.
- `2026-12-22 16:43` **monitoring** — Some PRs were seeing Code Scanning/Quality runs missing due to internal errors. We’ve rolled back the change contributing to elevated error rates and have observed full recovery of runs.
- `2026-12-22 16:43` **resolved** — This incident has been resolved. Thank you for your patience and understanding as we addressed this issue. A detailed root cause analysis will be shared as soon as it is available.

## Below threshold (10)

- `cloudflare` [Durable Objects and Downstream Service Errors in Western North America](https://www.cloudflarestatus.com/incidents/h3h17rt2ph5g) — 40m
- `anthropic` [Some Claude Code on the web and Claude Cowork sessions unresponsive](https://stspg.io/228ghwd6fym2) — 1h 52m
- `cloudflare` [Dashboard unavailable for some users](https://www.cloudflarestatus.com/incidents/v17wnpxzsg3p) — 1h 13m
- `cloudflare` [Cloudflare Email Sending Setup Issues](https://www.cloudflarestatus.com/incidents/ajr2y78eq34b) — 1h 5m
- `stripe` [Elevated Swish errors](https://stspg.io/4d67gsp4mmbv) — 1h 34m
- `stripe` [Elevated Swish errors](https://stspg.io/4trp81xnprx4) — 54m
- `cloudflare` [Increased HTTP 522 Errors in Frankfurt, Germany](https://www.cloudflarestatus.com/incidents/dhbos9v47xo3) — 36m
- `cloudflare` [Dashboard unavailable for some users](https://www.cloudflarestatus.com/incidents/51k7cxbjprwx) — 33m
- `cloudflare` [AI Gateway TypeSafe Jev models returning 503 errors](https://www.cloudflarestatus.com/incidents/k05f87xs977v) — 30m
- `cloudflare` [Elevated errors when creating Workers with static assets](https://www.cloudflarestatus.com/incidents/hv3mif375if3) — 20m

## Identity and evidence

Source record paths refer to the preserved vendor archive. Unconfirmed candidates remain separate.

<a id="ci-dc08ac74e3997afc81ccb831"></a>

- Canonical ID: `ci-dc08ac74e3997afc81ccb831` (1 source records).
  - [cloudflare/hbkppuwxmyjw](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/hbkppuwxmyjw
- Start time basis: `vendor_reported`.

<a id="ci-22d2e1947dea3cd08c328c59"></a>

- Canonical ID: `ci-22d2e1947dea3cd08c328c59` (1 source records).
  - [grafana/xrkw99dxbf5d](../../data/2026/W52/grafana.json); vendor URL: https://stspg.io/5y6n64n59qr9
- Start time basis: `vendor_reported`.

<a id="ci-008e349a30d62455b04f747a"></a>

- Canonical ID: `ci-008e349a30d62455b04f747a` (1 source records).
  - [grafana/9sp0djzgpxms](../../data/2026/W52/grafana.json); vendor URL: https://stspg.io/0w13cdhxgw57
- Start time basis: `vendor_reported`.

<a id="ci-27e3f245a0e7fa50f32a4925"></a>

- Canonical ID: `ci-27e3f245a0e7fa50f32a4925` (1 source records).
  - [grafana/xgk515f2kxc3](../../data/2026/W52/grafana.json); vendor URL: https://stspg.io/dl0c2g5x31bd
- Start time basis: `vendor_reported`.

<a id="ci-e180bdaaf805036ba0546eed"></a>

- Canonical ID: `ci-e180bdaaf805036ba0546eed` (1 source records).
  - [cloudflare/h3h17rt2ph5g](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/h3h17rt2ph5g
- Start time basis: `vendor_reported`.

<a id="ci-ef6fcc56ac855b30b0348a81"></a>

- Canonical ID: `ci-ef6fcc56ac855b30b0348a81` (1 source records).
  - [cloudflare/afbqfnpw4xve](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/afbqfnpw4xve
- Start time basis: `vendor_reported`.

<a id="ci-b2f43c6fb9016f65ceb1c44b"></a>

- Canonical ID: `ci-b2f43c6fb9016f65ceb1c44b` (1 source records).
  - [anthropic/vvbkfxvwkx5m](../../data/2026/W52/anthropic.json); vendor URL: https://stspg.io/228ghwd6fym2
- Start time basis: `vendor_reported`.

<a id="ci-bc6a4b56c0f03c7bc20452a9"></a>

- Canonical ID: `ci-bc6a4b56c0f03c7bc20452a9` (1 source records).
  - [cloudflare/pjzreomy4hq0](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/pjzreomy4hq0
- Start time basis: `vendor_reported`.

<a id="ci-add6f7b5d52fcea85e2a4cea"></a>

- Canonical ID: `ci-add6f7b5d52fcea85e2a4cea` (1 source records).
  - [grafana/z9kv3xxmq4yx](../../data/2026/W52/grafana.json); vendor URL: https://stspg.io/5pvd9yf8vgrh
- Start time basis: `vendor_reported`.

<a id="ci-23bd03f3fa0cd1864fc66d64"></a>

- Canonical ID: `ci-23bd03f3fa0cd1864fc66d64` (1 source records).
  - [cloudflare/v17wnpxzsg3p](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/v17wnpxzsg3p
- Start time basis: `vendor_reported`.

<a id="ci-d62352f6dcfc677a75142c43"></a>

- Canonical ID: `ci-d62352f6dcfc677a75142c43` (1 source records).
  - [cloudflare/ajr2y78eq34b](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/ajr2y78eq34b
- Start time basis: `vendor_reported`.

<a id="ci-624728a5c5881e3750045c53"></a>

- Canonical ID: `ci-624728a5c5881e3750045c53` (1 source records).
  - [stripe/flmqk6qgs9wp](../../data/2026/W52/stripe.json); vendor URL: https://stspg.io/4d67gsp4mmbv
- Start time basis: `vendor_reported`.

<a id="ci-b12f4cf158747e49060716ac"></a>

- Canonical ID: `ci-b12f4cf158747e49060716ac` (1 source records).
  - [stripe/1wjwg9ytpg7z](../../data/2026/W52/stripe.json); vendor URL: https://stspg.io/4trp81xnprx4
- Start time basis: `vendor_reported`.

<a id="ci-43daf45efcd7a945754d90cc"></a>

- Canonical ID: `ci-43daf45efcd7a945754d90cc` (1 source records).
  - [cloudflare/dhbos9v47xo3](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/dhbos9v47xo3
- Start time basis: `vendor_reported`.

<a id="ci-357e8d5251fe3e3882a47d48"></a>

- Canonical ID: `ci-357e8d5251fe3e3882a47d48` (1 source records).
  - [cloudflare/51k7cxbjprwx](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/51k7cxbjprwx
- Start time basis: `vendor_reported`.

<a id="ci-d1ec4a746a3401b8d6eeddc0"></a>

- Canonical ID: `ci-d1ec4a746a3401b8d6eeddc0` (1 source records).
  - [cloudflare/k05f87xs977v](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/k05f87xs977v
- Start time basis: `vendor_reported`.

<a id="ci-8eff423e7b6b266d7a531b07"></a>

- Canonical ID: `ci-8eff423e7b6b266d7a531b07` (1 source records).
  - [cloudflare/hv3mif375if3](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/hv3mif375if3
- Start time basis: `vendor_reported`.

<a id="ci-a58c6c1214e38c72e5ff6085"></a>

- Canonical ID: `ci-a58c6c1214e38c72e5ff6085` (1 source records).
  - [github/m2td10j57zfm](../../data/2026/W52/github.json); vendor URL: https://stspg.io/zcn5640kpqlf
- Start time basis: `vendor_reported`.

## Sources

| Vendor | Status | Source records seen | Parse errors |
|--------|--------|----------------|--------------|
| anthropic | ok | 50 | 0 |
| atlassian | ok | 34 | 0 |
| aws | ok | 7 | 0 |
| circleci | ok | 50 | 0 |
| cloudflare | ok | 50 | 0 |
| datadog | FETCH FAILED: GET https://status.datadoghq.com/api/v2/incidents.json: status 403 | 0 | 0 |
| digitalocean | ok | 50 | 0 |
| gcp | ok | 8 | 0 |
| github | ok | 50 | 0 |
| grafana | ok | 50 | 0 |
| openai | ok | 25 | 0 |
| slack | ok | 14 | 0 |
| stripe | ok | 50 | 0 |
| yandexcloud | FETCH FAILED: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403 | 0 | 0 |
