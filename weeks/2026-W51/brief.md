# Week 2026-W51 — top 5 of 20 above threshold

2026-12-14 to 2026-12-20 (UTC).

36 source records (53 saved revisions) → 36 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 53 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 53 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## 1. cloudflare — Incorrect geo location for some Cloudflare WARP users

- URL: https://www.cloudflarestatus.com/incidents/qknwl1v68721
- Window: 2026-12-18 07:25 UTC to now (3d 9h 0m, ongoing)
- Impact: minor, status: investigating
- Components: WARP

<a id="ci-4cfba627f8889a3bd8b92b18"></a>

- Canonical ID: `ci-4cfba627f8889a3bd8b92b18` (1 source records).
  - [cloudflare/qknwl1v68721](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/qknwl1v68721
- Start time basis: `vendor_reported`.

  - `2026-12-18 07:25` investigating — Cloudflare is investigating issues with customers using Cloudflare WARP dedicated egress IPs being incorrectly geolocated by some third party services.

## 2. grafana — Frontend Observability degraded performance in prod-eu-west-3

- URL: https://stspg.io/g7r7hx8lmdyf
- Window: 2026-12-14 12:51 UTC to 2026-12-16 07:27 UTC (1d 18h 36m)
- Impact: major, status: resolved
- Components: Azure Netherlands - prod-eu-west-3, Azure Netherlands - prod-eu-west-3

<a id="ci-485b33d5c0b795fcdb5387b0"></a>

- Canonical ID: `ci-485b33d5c0b795fcdb5387b0` (1 source records).
  - [grafana/w9h3jrs2vmy7](../../data/2026/W51/grafana.json); vendor URL: https://stspg.io/g7r7hx8lmdyf
- Start time basis: `vendor_reported`.

  - `2026-12-14 12:51` investigating — We are investigating intermittent increased latency affecting Frontend Observability in the prod-eu-west-3 region, starting at approximately 10:55 UTC. Users may experience slower responses when using Frontend Observability. Our engineering team is actively working to identify the cause. We will provide an update as more information becomes available.
  - `2026-12-14 13:33` investigating — We are continuing to investigate intermittent increased latency affecting Frontend Observability in the prod-eu-west-3 region. Some requests may take several seconds longer than usual to complete. Our engineering and infrastructure teams are actively working on this issue. We will provide another update as more information becomes available.
  - `2026-12-14 14:07` investigating — We are continuing to investigate intermittent increased latency affecting Frontend Observability in the prod-eu-west-3 region. Our engineering and infrastructure teams are actively working to identify the cause. We will provide another update as more information becomes available.
  - `2026-12-14 14:36` identified — We have identified that the increased latency affecting Frontend Observability in the prod-eu-west-3 region is caused by a DNS issue with our upstream cloud provider. We have engaged the provider and are actively monitoring the situation. Some requests in the Frontend Observability app may be slower than usual. Telemetry data ingestion is not affected. We will provide another update as more information becomes available.
  - `2026-12-14 15:14` identified — We have identified that a DNS issue with our upstream cloud provider is causing increased latency in the prod-eu-west-3 region. Frontend Observability users may experience slower responses in the app, and Machine Learning prediction queries may take longer than usual to complete. Telemetry data ingestion for Frontend Observability is not affected. We have engaged the provider and are actively monitoring the situation. We will provide another update as more information becomes available.
  - `2026-12-14 16:23` identified — Our upstream cloud provider has confirmed an ongoing DNS issue in the prod-eu-west-3 region and is working on a mitigation. Frontend Observability users may continue to experience slower responses in the app, and Machine Learning prediction queries may take longer than usual to complete. Telemetry data ingestion for Frontend Observability is not affected. We are in contact with the provider and will provide another update as more information becomes available.
  - `2026-12-14 17:26` identified — Our upstream cloud provider has confirmed an ongoing DNS issue in the prod-eu-west-3 region and is working on a mitigation. Frontend Observability users may continue to experience slower responses in the app, and Machine Learning prediction queries may take longer than usual to complete. Telemetry data ingestion for Frontend Observability is not affected. We are in contact with the provider and will provide another update as more information becomes available.
  - `2026-12-14 19:16` monitoring — Our upstream cloud provider has reported signs of recovery from the DNS issue in their West Europe region. Since 16:10 UTC, DNS resolution errors in our affected cluster have returned to normal levels. We are monitoring to confirm that latency in Frontend Observability and AI and Machine Learning prediction queries has fully returned to normal.
  - `2026-12-14 20:50` monitoring — Our upstream cloud provider has reported signs of recovery from the DNS issue in their West Europe region. Since 16:10 UTC, DNS resolution errors in our affected cluster have returned to normal levels. We are monitoring to confirm that latency in Frontend Observability and AI and Machine Learning prediction queries has fully returned to normal.
  - `2026-12-14 21:45` monitoring — Our upstream cloud provider has reported signs of recovery from the DNS issue in their West Europe region. Since 16:10 UTC, DNS resolution errors in our affected cluster have returned to normal levels. We are monitoring to confirm that latency in Frontend Observability and AI and Machine Learning prediction queries has fully returned to normal.
  - `2026-12-15 03:08` monitoring — We are still monitoring to confirm that latency in Frontend Observability and AI and Machine Learning prediction queries has fully returned to normal.
  - `2026-12-15 08:33` monitoring — We are continuing to monitor Frontend Observability and AI and Machine Learning prediction queries in the prod-eu-west-3 region following the resolution of the DNS issue with our upstream cloud provider. We will provide another update once we have confirmed that latency has fully returned to normal.
  - `2026-12-15 09:52` monitoring — Frontend Observability in the prod-eu-west-3 region has fully recovered, and latency has been back to normal since 16:10 UTC on 14 December. Some Machine Learning prediction queries in the region may still experience intermittent increased latency. Our engineering teams are verifying this and we will provide another update as more information becomes available.
  - `2026-12-15 11:27` identified — We have observed a recurrence of the DNS issue with our upstream cloud provider in the prod-eu-west-3 region. Since approximately 10:50 UTC, some Machine Learning prediction queries in the region may take longer than usual to complete. Our engineering teams are working on this with the provider. We will provide another update as more information becomes available.
  - `2026-12-15 17:19` identified — We are continuing to work on the recurring DNS issue with our upstream cloud provider in the prod-eu-west-3 region. Some Machine Learning prediction queries in the region may still take longer than usual to complete. Frontend Observability is not affected. We will provide another update as more information becomes available.
  - `2026-12-15 19:39` identified — We are continuing to work on the recurring DNS issue with our upstream cloud provider in the prod-eu-west-3 region. Some Machine Learning prediction queries in the region may still take longer than usual to complete. Frontend Observability is not affected. We will provide another update as more information becomes available.
  - `2026-12-16 07:27` resolved — This incident has been resolved. A DNS issue with our upstream cloud provider caused intermittent increased latency for Frontend Observability and Machine Learning prediction queries in the prod-eu-west-3 region, starting at approximately 10:55 UTC on 14 December, with a brief recurrence affecting Machine Learning on 15 December. Frontend Observability telemetry data ingestion was not affected. The provider has mitigated the issue and latency has returned to normal for both services.

## 3. anthropic — Some users unable to sign in with Apple on the Claude iOS app

- URL: https://stspg.io/l42xrw8rf59h
- Window: 2026-12-19 17:55 UTC to now (1d 22h 30m, ongoing)
- Impact: minor, status: investigating
- Components: claude.ai

<a id="ci-cff848178da5a279a1b0a2e2"></a>

- Canonical ID: `ci-cff848178da5a279a1b0a2e2` (1 source records).
  - [anthropic/km1ylh66ddcx](../../data/2026/W51/anthropic.json); vendor URL: https://stspg.io/l42xrw8rf59h
- Start time basis: `vendor_reported`.

  - `2026-12-19 17:55` investigating — We are investigating an issue with Sign in with Apple on the Claude iOS app, which is causing some sign-in attempts to fail. Sign in with Apple on claude.ai in a web browser is not affected. We will provide an update as soon as possible.
  - `2026-12-19 19:56` investigating — We are continuing to investigate an issue with Sign in with Apple on the Claude iOS app. Some sign-in attempts are still failing, and trying again often works. We will provide an update as soon as possible.
  - `2026-12-20 04:11` investigating — Some attempts to sign in with Apple in the Claude iOS app are still failing, and trying again often works. We are continuing to investigate. We will post an update when this changes.

## 4. openai — Delays opening and sharing files in ChatGPT

- URL: https://status.openai.com/incidents/01M9VE1PE09RNXST33PT0ZTXPT
- Window: 2026-12-14 23:26 UTC to 2026-12-16 05:50 UTC (1d 6h 23m)
- Impact: minor, status: resolved
- Components: —

<a id="ci-6a7be8ea37cec75043e1607a"></a>

- Canonical ID: `ci-6a7be8ea37cec75043e1607a` (1 source records).
  - [openai/01M9VE1PE09RNXST33PT0ZTXPT](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01M9VE1PE09RNXST33PT0ZTXPT
- Start time basis: `vendor_reported`.

  - `2026-12-14 23:26` investigating — We’ve identified an issue delaying access to some uploaded files in ChatGPT, including attachments in Pages and files in shared conversations. Affected files may remain in a processing state or be temporarily unavailable to open or share after upload. We’re working to reduce processing delays and restore access to affected files.
  - `2026-12-15 01:35` monitoring — We’ve applied a mitigation and are monitoring the affected services to confirm recovery.
  - `2026-12-16 05:50` resolved — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

## 5. cloudflare — Increased HTTP Response Times

- URL: https://www.cloudflarestatus.com/incidents/kd9clyqk8rp5
- Window: 2026-12-17 17:15 UTC to 2026-12-18 17:12 UTC (23h 57m)
- Impact: minor, status: resolved
- Components: CDN/Cache

<a id="ci-e6334616e5258441bf95ebf3"></a>

- Canonical ID: `ci-e6334616e5258441bf95ebf3` (1 source records).
  - [cloudflare/kd9clyqk8rp5](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/kd9clyqk8rp5
- Start time basis: `vendor_reported`.

  - `2026-12-17 17:15` investigating — Cloudflare is investigating an issue causing increased response times for some HTTP requests across multiple data centers. Visitors to affected websites and applications may experience intermittent slow loading times. Additionally, some R2 requests may fail with a 409 status code. We are working to resolve the issue and will provide further updates as more information becomes available.
  - `2026-12-18 02:33` identified — We're deploying a fix starting Friday 18 December 2026 at 06:00 UTC. While the fix is being deployed, you might see: Brief slow requests: a small share of requests may take 2–10 seconds to start responding. This can include cached content. 499 status codes in your logs: visitors with short timeouts may abandon a slow request. A visitor that retries will succeed.
  - `2026-12-18 17:12` resolved — This incident has been resolved.

## Also above threshold (15)

- `cloudflare` Network Performance Issues in São Paulo, Brazil (20h 18m) — https://www.cloudflarestatus.com/incidents/1se6byabmz0c
- `cloudflare` Network Performance Issues in Asia Pacific (16h 56m) — https://www.cloudflarestatus.com/incidents/yjleq6nkou95
- `openai` Issue creating new support requests (11h 5m) — https://status.openai.com/incidents/01MA37A2APHTRAC9CNQQN6MNJP
- `openai` Some private plugin skills may not load in ChatGPT (10h 32m) — https://status.openai.com/incidents/01M9XP3AVEKE64AMNNWTR9T4TC
- `grafana` Cost Managment and Billing Dashboards Loading Indefinitely (12h 35m) — https://stspg.io/pf4rqfvt1hq5
- `cloudflare` AI Gateway Meta models returning 503 errors (6h 59m) — https://www.cloudflarestatus.com/incidents/v7x1svm4k0n6
- `grafana` Delayed Product Activation for Newly Created Stacks in prod-eu-west-4 (4h 2m) — https://stspg.io/bt1mzt6nlzlb
- `stripe` Card payment failures in Mexico (3h 4m) — https://stspg.io/sn7zdsn01jb6
- `openai` Elevated errors with Responses API background mode (4h 2m) — https://status.openai.com/incidents/01M9WHGEF3X6GW7EP189WBZ7A3
- `openai` Elevated errors and latency across several APIs (2h 42m) — https://status.openai.com/incidents/01MA8FJX2WRMQ34T4AB3ATABZZ
- `openai` Elevated errors across ChatGPT plans (Plus, Pro, Business, Team) (2h 7m) — https://status.openai.com/incidents/01MA4ZBEKATQ731FN6HPE08YQ9
- `anthropic` Elevated errors for Claude Mythos 5.2 and Claude Fable 5.2 (31m) — https://stspg.io/k6r9sjm5jcsg
- `grafana` Fleet Management pipeline updates failing for some customers (2h 15m) — https://stspg.io/xh6gbhyb9kmv
- `grafana` Various Errors in prod-us-east-0 (1h 36m) — https://stspg.io/v3c4ps0lfcm4
- `grafana` Issues Accessing Grafana prod-eu-west-0 (51m) — https://stspg.io/33qjlxx66t6x
