# Week 2026-W52 — top 5 of 8 above threshold

2026-12-21 to 2026-12-27 (UTC).

18 source records (27 saved revisions) → 18 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 60 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 60 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## 1. cloudflare — Increased latency and cache purge delays in London, UK

- URL: https://www.cloudflarestatus.com/incidents/hbkppuwxmyjw
- Window: 2026-12-23 03:12 UTC to 2026-12-23 07:30 UTC (4h 17m)
- Impact: minor, status: resolved
- Components: CDN Cache Purge, CDN/Cache, London, United Kingdom - (LHR)

<a id="ci-dc08ac74e3997afc81ccb831"></a>

- Canonical ID: `ci-dc08ac74e3997afc81ccb831` (1 source records).
  - [cloudflare/hbkppuwxmyjw](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/hbkppuwxmyjw
- Start time basis: `vendor_reported`.

  - `2026-12-23 03:12` monitoring — Between 02:22 and 03:04 UTC, some customers experienced increased latency and delayed cache purges in London, UK. A fix is in place and we are monitoring the results.
  - `2026-12-23 07:30` resolved — This incident has been resolved.

## 2. grafana — Delayed personal notifications in IRM (prod-eu-west-0)

- URL: https://stspg.io/5y6n64n59qr9
- Window: 2026-12-23 09:26 UTC to 2026-12-23 16:01 UTC (6h 34m)
- Impact: minor, status: resolved
- Components: GCP Belgium - prod-eu-west-0, Incident Management and Response (IRM)

<a id="ci-22d2e1947dea3cd08c328c59"></a>

- Canonical ID: `ci-22d2e1947dea3cd08c328c59` (1 source records).
  - [grafana/xrkw99dxbf5d](../../data/2026/W52/grafana.json); vendor URL: https://stspg.io/5y6n64n59qr9
- Start time basis: `vendor_reported`.

  - `2026-12-23 09:26` identified — We are investigating delays to personal notifications and escalations in Grafana IRM in the prod-eu-west-0 region. Starting at approximately 08:00 UTC, a high volume of alerts from a single stack caused Microsoft Teams notification traffic to exceed rate limits and created a backlog. Between approximately 08:01 and 08:23 UTC, personal notifications and escalations were delayed by around one minute for some customers. Processing has since returned to normal. We have not confirmed any permanent notification loss, and we have not seen ongoing impact to other customers. We are working to clear the backlog and continuing to monitor notification delivery. We will continue to asses and updated accordingly.
  - `2026-12-23 10:35` identified — We are continuing to work on a backlog of notification retries in Grafana IRM in the prod-eu-west-0 region
  - `2026-12-23 11:40` monitoring — General alert notification and escalation processing is operating normally. We continue to observe delays affecting some Microsoft Teams notifications and updates to existing Teams alert messages. The backlog is gradually decreasing, and we are continuing to monitor recovery. We have not confirmed any permanent notification loss.
  - `2026-12-23 12:46` monitoring — There are no changes since our last update. General alert notification and escalation processing continues to operate normally. We continue to observe delays affecting some Microsoft Teams notifications and updates to existing Teams alert messages. The backlog is gradually decreasing, and we are continuing to monitor recovery. We have not confirmed any permanent notification loss. We will continue to asses and update accordingly.
  - `2026-12-23 13:54` monitoring — The backlog continues to decrease, and general alert notification and escalation processing remains healthy. Most of the remaining delays affect updates to existing Microsoft Teams alert messages. Some personal Teams notifications may still experience delays if they require a retry. We continue to monitor recovery and have not confirmed any permanent notification loss.
  - `2026-12-23 15:48` monitoring — The backlog continues to decrease, and general alert notification and escalation processing remains healthy. We have identified a small number of personal Microsoft Teams notifications that failed after exhausting all delivery retries during the original incident. Most remaining retries relate to updates to existing Teams alert messages. We continue to monitor recovery and assess the remaining customer impact.
  - `2026-12-23 16:01` resolved — This incident has been resolved.

## 3. grafana — Degraded Metrics (Mimir) query performance in GCP us-central1

- URL: https://stspg.io/0w13cdhxgw57
- Window: 2026-12-27 11:30 UTC to 2026-12-27 17:39 UTC (6h 9m)
- Impact: none, status: resolved
- Components: GCP US Central - prod-us-central-0: Querying, GCP US Central - prod-us-central-5: Querying

<a id="ci-008e349a30d62455b04f747a"></a>

- Canonical ID: `ci-008e349a30d62455b04f747a` (1 source records).
  - [grafana/9sp0djzgpxms](../../data/2026/W52/grafana.json); vendor URL: https://stspg.io/0w13cdhxgw57
- Start time basis: `vendor_reported`.

  - `2026-12-27 11:30` investigating — We are investigating an issue affecting the read path of Grafana Cloud Metrics (Mimir) for stacks hosted in the prod-us-central-0 and prod-us-central-5 clusters (GCP us-central1)
  - `2026-12-27 12:19` monitoring — The issue affecting Grafana Cloud in the prod-us-central-0 and prod-us-central-5 clusters (GCP us-central1) has been resolved. We are now monitoring to confirm that service remains stable. The issue was caused by a problem with our cloud provider's infrastructure, which led to temporary unavailability of some services in the region.
  - `2026-12-27 17:39` resolved — This incident has been resolved. Thank you for your patience.

## 4. grafana — Elevated errors on Logs (Loki) queries in GCP us-central1

- URL: https://stspg.io/dl0c2g5x31bd
- Window: 2026-12-27 11:33 UTC to 2026-12-27 17:40 UTC (6h 7m)
- Impact: none, status: resolved
- Components: GCP US Central - prod-us-central-0, GCP US Central - prod-us-central-5

<a id="ci-27e3f245a0e7fa50f32a4925"></a>

- Canonical ID: `ci-27e3f245a0e7fa50f32a4925` (1 source records).
  - [grafana/xgk515f2kxc3](../../data/2026/W52/grafana.json); vendor URL: https://stspg.io/dl0c2g5x31bd
- Start time basis: `vendor_reported`.

  - `2026-12-27 11:33` investigating — We are investigating an issue affecting the read path of Grafana Cloud Logs (Loki) in the prod-us-central-0 and prod-us-central-5 clusters (GCP us-central1).
  - `2026-12-27 12:23` monitoring — The issue affecting Grafana Cloud Logs (Loki) in the prod-us-central-0 and prod-us-central-5 clusters (GCP us-central1) has been resolved and we are monitoring to confirm that service remains stable. The incident was caused by excessive disk latency resulting from an incident with our cloud provider. It affected the read path and parts of the write path.
  - `2026-12-27 17:40` resolved — This incident has been resolved. Thank you for your patience.

## 5. cloudflare — Increased HTTP Errors in Amsterdam

- URL: https://www.cloudflarestatus.com/incidents/afbqfnpw4xve
- Window: 2026-12-21 14:27 UTC to 2026-12-21 18:22 UTC (3h 54m)
- Impact: minor, status: resolved
- Components: Amsterdam, Netherlands - (AMS)

<a id="ci-ef6fcc56ac855b30b0348a81"></a>

- Canonical ID: `ci-ef6fcc56ac855b30b0348a81` (1 source records).
  - [cloudflare/afbqfnpw4xve](../../data/2026/W52/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/afbqfnpw4xve
- Start time basis: `vendor_reported`.

  - `2026-12-21 14:27` investigating — Cloudflare is investigating an increased level of HTTP errors in Amsterdam (AMS). We are working to analyse and mitigate this problem. More updates to follow shortly.
  - `2026-12-21 14:40` monitoring — A fix has been implemented and we are monitoring the results. Impact was observed between 13:35 and 13:51 UTC.
  - `2026-12-21 18:22` resolved — This incident has been resolved.

## Also above threshold (3)

- `cloudflare` Network Performance Issues in Queretaro, Mexico (2h 26m) — https://www.cloudflarestatus.com/incidents/pjzreomy4hq0
- `grafana` Fleet management Degraded performance (4h 7m) — https://stspg.io/5pvd9yf8vgrh
- `github` Missing Code Scanning/Quality runs on some PRs (12m) — https://stspg.io/zcn5640kpqlf
