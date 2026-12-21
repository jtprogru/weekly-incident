# Week 2026-W51

2026-12-14 to 2026-12-20 (UTC). Generated 2026-12-21 16:26.

36 canonical incidents, 20 above threshold.

36 source records (53 saved revisions) → 36 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 53 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 53 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## Above threshold

| # | Vendor | Incident | Started (UTC) | Duration | Impact | Components | Score |
|---|--------|----------|---------------|----------|--------|------------|-------|
| 1 | cloudflare | [Incorrect geo location for some Cloudflare WARP users](https://www.cloudflarestatus.com/incidents/qknwl1v68721) | 2026-12-18 07:25 | 3d 9h 0m (ongoing) | minor | WARP | 8748 = 4860 × 1 × 1.8 |
| 2 | grafana | [Frontend Observability degraded performance in prod-eu-west-3](https://stspg.io/g7r7hx8lmdyf) | 2026-12-14 12:51 | 1d 18h 36m | major | Azure Netherlands - prod-eu-west-3, Azure Netherlands - prod-eu-west-3 | 5112 = 2556 × 2 × 1.0 |
| 3 | anthropic | [Some users unable to sign in with Apple on the Claude iOS app](https://stspg.io/l42xrw8rf59h) | 2026-12-19 17:55 | 1d 22h 30m (ongoing) | minor | claude.ai | 4185 = 2790 × 1 × 1.5 |
| 4 | openai | [Delays opening and sharing files in ChatGPT](https://status.openai.com/incidents/01M9VE1PE09RNXST33PT0ZTXPT) | 2026-12-14 23:26 | 1d 6h 23m | minor | — | 2734 = 1823 × 1 × 1.5 |
| 5 | cloudflare | [Increased HTTP Response Times](https://www.cloudflarestatus.com/incidents/kd9clyqk8rp5) | 2026-12-17 17:15 | 23h 57m | minor | CDN/Cache | 2587 = 1437 × 1 × 1.8 |
| 6 | cloudflare | [Network Performance Issues in São Paulo, Brazil](https://www.cloudflarestatus.com/incidents/1se6byabmz0c) | 2026-12-19 19:35 | 20h 18m | minor | São Paulo, Brazil - (GRU) | 2192 = 1218 × 1 × 1.8 |
| 7 | cloudflare | [Network Performance Issues in Asia Pacific](https://www.cloudflarestatus.com/incidents/yjleq6nkou95) | 2026-12-17 12:29 | 16h 56m | minor | Network | 1829 = 1016 × 1 × 1.8 |
| 8 | openai | [Issue creating new support requests](https://status.openai.com/incidents/01MA37A2APHTRAC9CNQQN6MNJP) | 2026-12-18 00:02 | 11h 5m | none | — | 998 = 665 × 1 × 1.5 |
| 9 | openai | [Some private plugin skills may not load in ChatGPT](https://status.openai.com/incidents/01M9XP3AVEKE64AMNNWTR9T4TC) | 2026-12-15 20:25 | 10h 32m | minor | — | 948 = 632 × 1 × 1.5 |
| 10 | grafana | [Cost Managment and Billing Dashboards Loading Indefinitely](https://stspg.io/pf4rqfvt1hq5) | 2026-12-14 16:03 | 12h 35m | major | Cost Management and Billing | 755 = 755 × 1 × 1.0 |
| 11 | cloudflare | [AI Gateway Meta models returning 503 errors](https://www.cloudflarestatus.com/incidents/v7x1svm4k0n6) | 2026-12-15 16:23 | 6h 59m | minor | AI Gateway | 754 = 419 × 1 × 1.8 |
| 12 | grafana | [Delayed Product Activation for Newly Created Stacks in prod-eu-west-4](https://stspg.io/bt1mzt6nlzlb) | 2026-12-18 16:28 | 4h 2m | minor | AWS Germany - prod-eu-west-4, AWS UK - prod-gb-south-1 | 484 = 242 × 2 × 1.0 |
| 13 | stripe | [Card payment failures in Mexico](https://stspg.io/sn7zdsn01jb6) | 2026-12-15 16:34 | 3h 4m | none | Acquirers and payment methods, Global payments | 442 = 184 × 2 × 1.2 |
| 14 | openai | [Elevated errors with Responses API background mode](https://status.openai.com/incidents/01M9WHGEF3X6GW7EP189WBZ7A3) | 2026-12-15 09:46 | 4h 2m | minor | — | 363 = 242 × 1 × 1.5 |
| 15 | openai | [Elevated errors and latency across several APIs](https://status.openai.com/incidents/01MA8FJX2WRMQ34T4AB3ATABZZ) | 2026-12-20 01:03 | 2h 42m | major | — | 243 = 162 × 1 × 1.5 |
| 16 | openai | [Elevated errors across ChatGPT plans (Plus, Pro, Business, Team)](https://status.openai.com/incidents/01MA4ZBEKATQ731FN6HPE08YQ9) | 2026-12-18 16:21 | 2h 7m | minor | — | 190 = 127 × 1 × 1.5 |
| 17 | anthropic | [Elevated errors for Claude Mythos 5.2 and Claude Fable 5.2](https://stspg.io/k6r9sjm5jcsg) | 2026-12-18 15:27 | 31m | major | Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai | 186 = 31 × 4 × 1.5 |
| 18 | grafana | [Fleet Management pipeline updates failing for some customers](https://stspg.io/xh6gbhyb9kmv) | 2026-12-14 11:36 | 2h 15m | major | Fleet Management | 135 = 135 × 1 × 1.0 |
| 19 | grafana | [Various Errors in prod-us-east-0](https://stspg.io/v3c4ps0lfcm4) | 2026-12-17 20:28 | 1h 36m | critical | AWS US East (OH) - prod-us-east-0 | 96 = 96 × 1 × 1.0 |
| 20 | grafana | [Issues Accessing Grafana prod-eu-west-0](https://stspg.io/33qjlxx66t6x) | 2026-12-15 17:16 | 51m | critical | GCP Belgium - prod-eu-west-0 | 51 = 51 × 1 × 1.0 |

Score is duration in minutes, times component count, times vendor weight.

## Timelines

### 1. cloudflare — Incorrect geo location for some Cloudflare WARP users

- URL: https://www.cloudflarestatus.com/incidents/qknwl1v68721
- Started: 2026-12-18 07:25 UTC
- Resolved: ongoing
- Duration: 3d 9h 0m
- Impact: minor, status: investigating
- Components: WARP
- Canonical incident: [ci-4cfba627f8889a3bd8b92b18](#ci-4cfba627f8889a3bd8b92b18)

- `2026-12-18 07:25` **investigating** — Cloudflare is investigating issues with customers using Cloudflare WARP dedicated egress IPs being incorrectly geolocated by some third party services.

### 2. grafana — Frontend Observability degraded performance in prod-eu-west-3

- URL: https://stspg.io/g7r7hx8lmdyf
- Started: 2026-12-14 12:51 UTC
- Resolved: 2026-12-16 07:27 UTC
- Duration: 1d 18h 36m
- Impact: major, status: resolved
- Components: Azure Netherlands - prod-eu-west-3, Azure Netherlands - prod-eu-west-3
- Canonical incident: [ci-485b33d5c0b795fcdb5387b0](#ci-485b33d5c0b795fcdb5387b0)

- `2026-12-14 12:51` **investigating** — We are investigating intermittent increased latency affecting Frontend Observability in the prod-eu-west-3 region, starting at approximately 10:55 UTC. Users may experience slower responses when using Frontend Observability. Our engineering team is actively working to identify the cause. We will provide an update as more information becomes available.
- `2026-12-14 13:33` **investigating** — We are continuing to investigate intermittent increased latency affecting Frontend Observability in the prod-eu-west-3 region. Some requests may take several seconds longer than usual to complete. Our engineering and infrastructure teams are actively working on this issue. We will provide another update as more information becomes available.
- `2026-12-14 14:07` **investigating** — We are continuing to investigate intermittent increased latency affecting Frontend Observability in the prod-eu-west-3 region. Our engineering and infrastructure teams are actively working to identify the cause. We will provide another update as more information becomes available.
- `2026-12-14 14:36` **identified** — We have identified that the increased latency affecting Frontend Observability in the prod-eu-west-3 region is caused by a DNS issue with our upstream cloud provider. We have engaged the provider and are actively monitoring the situation. Some requests in the Frontend Observability app may be slower than usual. Telemetry data ingestion is not affected. We will provide another update as more information becomes available.
- `2026-12-14 15:14` **identified** — We have identified that a DNS issue with our upstream cloud provider is causing increased latency in the prod-eu-west-3 region. Frontend Observability users may experience slower responses in the app, and Machine Learning prediction queries may take longer than usual to complete. Telemetry data ingestion for Frontend Observability is not affected. We have engaged the provider and are actively monitoring the situation. We will provide another update as more information becomes available.
- `2026-12-14 16:23` **identified** — Our upstream cloud provider has confirmed an ongoing DNS issue in the prod-eu-west-3 region and is working on a mitigation. Frontend Observability users may continue to experience slower responses in the app, and Machine Learning prediction queries may take longer than usual to complete. Telemetry data ingestion for Frontend Observability is not affected. We are in contact with the provider and will provide another update as more information becomes available.
- `2026-12-14 17:26` **identified** — Our upstream cloud provider has confirmed an ongoing DNS issue in the prod-eu-west-3 region and is working on a mitigation. Frontend Observability users may continue to experience slower responses in the app, and Machine Learning prediction queries may take longer than usual to complete. Telemetry data ingestion for Frontend Observability is not affected. We are in contact with the provider and will provide another update as more information becomes available.
- `2026-12-14 19:16` **monitoring** — Our upstream cloud provider has reported signs of recovery from the DNS issue in their West Europe region. Since 16:10 UTC, DNS resolution errors in our affected cluster have returned to normal levels. We are monitoring to confirm that latency in Frontend Observability and AI and Machine Learning prediction queries has fully returned to normal.
- `2026-12-14 20:50` **monitoring** — Our upstream cloud provider has reported signs of recovery from the DNS issue in their West Europe region. Since 16:10 UTC, DNS resolution errors in our affected cluster have returned to normal levels. We are monitoring to confirm that latency in Frontend Observability and AI and Machine Learning prediction queries has fully returned to normal.
- `2026-12-14 21:45` **monitoring** — Our upstream cloud provider has reported signs of recovery from the DNS issue in their West Europe region. Since 16:10 UTC, DNS resolution errors in our affected cluster have returned to normal levels. We are monitoring to confirm that latency in Frontend Observability and AI and Machine Learning prediction queries has fully returned to normal.
- `2026-12-15 03:08` **monitoring** — We are still monitoring to confirm that latency in Frontend Observability and AI and Machine Learning prediction queries has fully returned to normal.
- `2026-12-15 08:33` **monitoring** — We are continuing to monitor Frontend Observability and AI and Machine Learning prediction queries in the prod-eu-west-3 region following the resolution of the DNS issue with our upstream cloud provider. We will provide another update once we have confirmed that latency has fully returned to normal.
- `2026-12-15 09:52` **monitoring** — Frontend Observability in the prod-eu-west-3 region has fully recovered, and latency has been back to normal since 16:10 UTC on 14 December. Some Machine Learning prediction queries in the region may still experience intermittent increased latency. Our engineering teams are verifying this and we will provide another update as more information becomes available.
- `2026-12-15 11:27` **identified** — We have observed a recurrence of the DNS issue with our upstream cloud provider in the prod-eu-west-3 region. Since approximately 10:50 UTC, some Machine Learning prediction queries in the region may take longer than usual to complete. Our engineering teams are working on this with the provider. We will provide another update as more information becomes available.
- `2026-12-15 17:19` **identified** — We are continuing to work on the recurring DNS issue with our upstream cloud provider in the prod-eu-west-3 region. Some Machine Learning prediction queries in the region may still take longer than usual to complete. Frontend Observability is not affected. We will provide another update as more information becomes available.
- `2026-12-15 19:39` **identified** — We are continuing to work on the recurring DNS issue with our upstream cloud provider in the prod-eu-west-3 region. Some Machine Learning prediction queries in the region may still take longer than usual to complete. Frontend Observability is not affected. We will provide another update as more information becomes available.
- `2026-12-16 07:27` **resolved** — This incident has been resolved. A DNS issue with our upstream cloud provider caused intermittent increased latency for Frontend Observability and Machine Learning prediction queries in the prod-eu-west-3 region, starting at approximately 10:55 UTC on 14 December, with a brief recurrence affecting Machine Learning on 15 December. Frontend Observability telemetry data ingestion was not affected. The provider has mitigated the issue and latency has returned to normal for both services.

### 3. anthropic — Some users unable to sign in with Apple on the Claude iOS app

- URL: https://stspg.io/l42xrw8rf59h
- Started: 2026-12-19 17:55 UTC
- Resolved: ongoing
- Duration: 1d 22h 30m
- Impact: minor, status: investigating
- Components: claude.ai
- Canonical incident: [ci-cff848178da5a279a1b0a2e2](#ci-cff848178da5a279a1b0a2e2)

- `2026-12-19 17:55` **investigating** — We are investigating an issue with Sign in with Apple on the Claude iOS app, which is causing some sign-in attempts to fail. Sign in with Apple on claude.ai in a web browser is not affected. We will provide an update as soon as possible.
- `2026-12-19 19:56` **investigating** — We are continuing to investigate an issue with Sign in with Apple on the Claude iOS app. Some sign-in attempts are still failing, and trying again often works. We will provide an update as soon as possible.
- `2026-12-20 04:11` **investigating** — Some attempts to sign in with Apple in the Claude iOS app are still failing, and trying again often works. We are continuing to investigate. We will post an update when this changes.

### 4. openai — Delays opening and sharing files in ChatGPT

- URL: https://status.openai.com/incidents/01M9VE1PE09RNXST33PT0ZTXPT
- Started: 2026-12-14 23:26 UTC
- Resolved: 2026-12-16 05:50 UTC
- Duration: 1d 6h 23m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-6a7be8ea37cec75043e1607a](#ci-6a7be8ea37cec75043e1607a)

- `2026-12-14 23:26` **investigating** — We’ve identified an issue delaying access to some uploaded files in ChatGPT, including attachments in Pages and files in shared conversations. Affected files may remain in a processing state or be temporarily unavailable to open or share after upload. We’re working to reduce processing delays and restore access to affected files.
- `2026-12-15 01:35` **monitoring** — We’ve applied a mitigation and are monitoring the affected services to confirm recovery.
- `2026-12-16 05:50` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 5. cloudflare — Increased HTTP Response Times

- URL: https://www.cloudflarestatus.com/incidents/kd9clyqk8rp5
- Started: 2026-12-17 17:15 UTC
- Resolved: 2026-12-18 17:12 UTC
- Duration: 23h 57m
- Impact: minor, status: resolved
- Components: CDN/Cache
- Canonical incident: [ci-e6334616e5258441bf95ebf3](#ci-e6334616e5258441bf95ebf3)

- `2026-12-17 17:15` **investigating** — Cloudflare is investigating an issue causing increased response times for some HTTP requests across multiple data centers. Visitors to affected websites and applications may experience intermittent slow loading times. Additionally, some R2 requests may fail with a 409 status code. We are working to resolve the issue and will provide further updates as more information becomes available.
- `2026-12-18 02:33` **identified** — We're deploying a fix starting Friday 18 December 2026 at 06:00 UTC. While the fix is being deployed, you might see: Brief slow requests: a small share of requests may take 2–10 seconds to start responding. This can include cached content. 499 status codes in your logs: visitors with short timeouts may abandon a slow request. A visitor that retries will succeed.
- `2026-12-18 17:12` **resolved** — This incident has been resolved.

### 6. cloudflare — Network Performance Issues in São Paulo, Brazil

- URL: https://www.cloudflarestatus.com/incidents/1se6byabmz0c
- Started: 2026-12-19 19:35 UTC
- Resolved: 2026-12-20 15:53 UTC
- Duration: 20h 18m
- Impact: minor, status: resolved
- Components: São Paulo, Brazil - (GRU)
- Canonical incident: [ci-44fee88410a2bce56c930357](#ci-44fee88410a2bce56c930357)

- `2026-12-19 19:35` **investigating** — Cloudflare is investigating an issue affecting network performance in São Paulo, Brazil (GRU). We are working to resolve this issue.
- `2026-12-19 21:21` **identified** — The issue has been identified and a fix is being implemented.
- `2026-12-20 07:36` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-12-20 15:53` **resolved** — This incident has been resolved.

### 7. cloudflare — Network Performance Issues in Asia Pacific

- URL: https://www.cloudflarestatus.com/incidents/yjleq6nkou95
- Started: 2026-12-17 12:29 UTC
- Resolved: 2026-12-18 05:26 UTC
- Duration: 16h 56m
- Impact: minor, status: resolved
- Components: Network
- Canonical incident: [ci-754c304adbe8f74d702e0a30](#ci-754c304adbe8f74d702e0a30)

- `2026-12-17 12:29` **investigating** — Cloudflare is investigating network performance degradation affecting parts of the Asia Pacific region. We are working to identify the cause and mitigate the impact. We will provide further updates as more information becomes available.
- `2026-12-17 12:52` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-12-18 05:26` **resolved** — This incident has been resolved.

### 8. openai — Issue creating new support requests

- URL: https://status.openai.com/incidents/01MA37A2APHTRAC9CNQQN6MNJP
- Started: 2026-12-18 00:02 UTC
- Resolved: 2026-12-18 11:08 UTC
- Duration: 11h 5m
- Impact: none, status: resolved
- Components: —
- Canonical incident: [ci-955cdda70c2aed39b88a6c6c](#ci-955cdda70c2aed39b88a6c6c)

- `2026-12-18 00:02` **investigating** — We’re investigating an issue that is preventing new support cases from being created. In the meantime, please send support requests to **[support@openai.com](mailto:support@openai.com)**. Emails are being queued for processing, and response times may be longer than usual. If you’ve already emailed us, there’s no need to resend your request.
- `2026-12-18 00:31` **identified** — We’ve identified the issue preventing new support cases from being created and are working to restore service. Please continue to email [support@openai.com](mailto:support@openai.com) for assistance. Emails are being queued for processing, and response times may be longer than usual. If you’ve already emailed us, there’s no need to resend your request.
- `2026-12-18 01:12` **monitoring** — We’ve applied a fix, and new support requests are being processed again. We’re monitoring to ensure full recovery and working through the backlog of requests affected by this incident. Response times may be longer than usual while we address the backlog.
- `2026-12-18 02:16` **monitoring** — New support requests are being processed again. We continue to monitor service stability and investigate the impact on requests submitted during the disruption. Response times may be longer than usual. We will provide further updates as more information becomes available.
- `2026-12-18 04:06` **monitoring** — New support requests continue to be processed. We are working to identify and recover requests affected by the earlier disruption. Some customers may experience longer response times than usual. We will provide further updates as our recovery efforts progress.
- `2026-12-18 11:08` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 9. openai — Some private plugin skills may not load in ChatGPT

- URL: https://status.openai.com/incidents/01M9XP3AVEKE64AMNNWTR9T4TC
- Started: 2026-12-15 20:25 UTC
- Resolved: 2026-12-16 06:57 UTC
- Duration: 10h 32m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-583c2e93d2872f9270f606be](#ci-583c2e93d2872f9270f606be)

- `2026-12-15 20:25` **identified** — We are aware of an issue that may prevent ChatGPT from loading instructions for some private plugin skills, even when they appear installed. We have identified the root cause and are rolling out a fix. We will provide another update as the rollout progresses.
- `2026-12-16 01:56` **identified** — We’ve started rolling out a fix. Some users may still have trouble loading private plugin skills while the rollout continues. We’ll share another update as the rollout progresses.
- `2026-12-16 06:57` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 10. grafana — Cost Managment and Billing Dashboards Loading Indefinitely

- URL: https://stspg.io/pf4rqfvt1hq5
- Started: 2026-12-14 16:03 UTC
- Resolved: 2026-12-15 04:39 UTC
- Duration: 12h 35m
- Impact: major, status: resolved
- Components: Cost Management and Billing
- Canonical incident: [ci-a5380c956bef1af8b305e9c8](#ci-a5380c956bef1af8b305e9c8)

- `2026-12-14 16:03` **investigating** — We are currently investigating an issue causing the CMAB dashboards to load indefinitely. Next update by 17:00 UTC
- `2026-12-14 16:39` **identified** — The issue has been identified, and we are working on a fix. Next update by 17:30 UTC
- `2026-12-14 17:27` **monitoring** — A fix has been merged, and we are monitoring the release. Next update by 18:30 UTC
- `2026-12-14 18:14` **monitoring** — We are continuing to monitor the release. Next update by 19:30 UTC
- `2026-12-14 19:17` **monitoring** — We are continuing to monitor the release.
- `2026-12-14 20:50` **monitoring** — We are continuing to monitor the release.
- `2026-12-14 21:44` **monitoring** — We are continuing to monitor the release.
- `2026-12-15 03:08` **monitoring** — We are continuing to monitor the release.
- `2026-12-15 04:39` **resolved** — This incident has been resolved.

### 11. cloudflare — AI Gateway Meta models returning 503 errors

- URL: https://www.cloudflarestatus.com/incidents/v7x1svm4k0n6
- Started: 2026-12-15 16:23 UTC
- Resolved: 2026-12-15 23:22 UTC
- Duration: 6h 59m
- Impact: minor, status: resolved
- Components: AI Gateway
- Canonical incident: [ci-efa48cd4519214cda892de13](#ci-efa48cd4519214cda892de13)

- `2026-12-15 16:23` **investigating** — We are currently investigating an issue where requests to Meta models through AI Gateway unified billing are returning 503 errors. Our team is currently investigating this issue.
- `2026-12-15 23:22` **resolved** — This incident has been resolved.

### 12. grafana — Delayed Product Activation for Newly Created Stacks in prod-eu-west-4

- URL: https://stspg.io/bt1mzt6nlzlb
- Started: 2026-12-18 16:28 UTC
- Resolved: 2026-12-18 20:31 UTC
- Duration: 4h 2m
- Impact: minor, status: resolved
- Components: AWS Germany - prod-eu-west-4, AWS UK - prod-gb-south-1
- Canonical incident: [ci-c3ab0c9a0cb390a623b36710](#ci-c3ab0c9a0cb390a623b36710)

- `2026-12-18 16:28` **investigating** — We are investigating an issue affecting newly created Grafana Cloud stacks in prod-eu-west-4. Customers creating a new stack in this region may be unable to use some products, including Cloud App Platform apps, until activation completes, which may take longer than usual. Existing stacks are not known to be affected. Next update by 17:30 UTC.
- `2026-12-18 17:31` **identified** — We have identified the likely cause of delayed product activation for newly created Grafana Cloud stacks in prod-eu-west-4 and have applied a mitigation. Some newly created stacks may still wait longer than usual before products such as Cloud App Platform apps become available. Existing stacks are not known to be affected. Our teams are working on a longer-term fix. Next update by 19:30 UTC.
- `2026-12-18 19:16` **identified** — A mitigation has been applied and delayed product activation for newly created Grafana Cloud stacks in prod-eu-west-4 has recovered. prod-gb-south-1 is also impacted, and we are working on applying the same mitigation now. We are monitoring to confirm new stacks activate normally. Existing stacks are not known to be affected. Next update by 21:30 UTC.
- `2026-12-18 20:31` **resolved** — Between 16:28 UTC and 20:08 UTC on 18 December, newly created Grafana Cloud stacks in the impacted regions experienced delayed product activation. Some products, such as Cloud App Platform apps, took longer than usual to become available. The issue has been mitigated and service is fully restored. Thank you for your patience.

### 13. stripe — Card payment failures in Mexico

- URL: https://stspg.io/sn7zdsn01jb6
- Started: 2026-12-15 16:34 UTC
- Resolved: 2026-12-15 19:39 UTC
- Duration: 3h 4m
- Impact: none, status: resolved
- Components: Acquirers and payment methods, Global payments
- Canonical incident: [ci-180a9c26126a5adb6d6c19d8](#ci-180a9c26126a5adb6d6c19d8)

- `2026-12-15 16:34` **identified** — We’re currently seeing some card payments in Mexico fail, including Terminal, 3D Secure, and Installment payments. We’ve traced this to a partner outage and are rerouting eligible payments. This issue is external to Stripe. We will provide further updates once recovery is observed.
- `2026-12-15 19:39` **resolved** — From 11:45 UTC–16:25 UTC, we saw elevated card authorization errors in Mexico, including Terminal, 3D Secure, and Installment payments. We rerouted eligible payments. This was due to a Partner-side issue external to Stripe. This issue is now resolved.

### 14. openai — Elevated errors with Responses API background mode

- URL: https://status.openai.com/incidents/01M9WHGEF3X6GW7EP189WBZ7A3
- Started: 2026-12-15 09:46 UTC
- Resolved: 2026-12-15 13:48 UTC
- Duration: 4h 2m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-4b76a45fcbde305b66c7298c](#ci-4b76a45fcbde305b66c7298c)

- `2026-12-15 09:46` **investigating** — We’re investigating a potential issue for the listed services and checking how it affects users. We’ll share an update when we know more.
- `2026-12-15 10:20` **identified** — We’re continuing to work on the mitigation. Thank you for your patience.
- `2026-12-15 10:48` **monitoring** — We’ve applied a mitigation and are monitoring the affected services to confirm recovery.
- `2026-12-15 13:48` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 15. openai — Elevated errors and latency across several APIs

- URL: https://status.openai.com/incidents/01MA8FJX2WRMQ34T4AB3ATABZZ
- Started: 2026-12-20 01:03 UTC
- Resolved: 2026-12-20 03:45 UTC
- Duration: 2h 42m
- Impact: major, status: resolved
- Components: —
- Canonical incident: [ci-3661f71479f943283b8fbfb6](#ci-3661f71479f943283b8fbfb6)

- `2026-12-20 01:03` **investigating** — We’re investigating elevated errors affecting Live session creation, Realtime call creation, and some Moderations API requests. Some Embeddings and Chat Completions requests are also taking longer than usual. We’ll provide another update within 30 minutes.
- `2026-12-20 01:18` **monitoring** — We’ve implemented a mitigation, and error rates and latency have improved across the affected APIs. We’re continuing to monitor to confirm that the improvement holds.
- `2026-12-20 03:45` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 16. openai — Elevated errors across ChatGPT plans (Plus, Pro, Business, Team)

- URL: https://status.openai.com/incidents/01MA4ZBEKATQ731FN6HPE08YQ9
- Started: 2026-12-18 16:21 UTC
- Resolved: 2026-12-18 18:29 UTC
- Duration: 2h 7m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-8b4e17dbf5825e2ad60bef95](#ci-8b4e17dbf5825e2ad60bef95)

- `2026-12-18 16:21` **investigating** — We’re investigating a potential issue for the listed services and checking how it affects users. We’ll share an update when we know more.
- `2026-12-18 18:29` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.
- `2026-12-18 20:19` **investigating** — We’re investigating a potential issue for the listed services and checking how it affects users. We’ll share an update when we know more.
- `2026-12-18 20:38` **resolved** — ChatGPT conversations are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 17. anthropic — Elevated errors for Claude Mythos 5.2 and Claude Fable 5.2

- URL: https://stspg.io/k6r9sjm5jcsg
- Started: 2026-12-18 15:27 UTC
- Resolved: 2026-12-18 15:59 UTC
- Duration: 31m
- Impact: major, status: resolved
- Components: Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai
- Canonical incident: [ci-d4b2bcac7b75d64375054dbe](#ci-d4b2bcac7b75d64375054dbe)

- `2026-12-18 15:27` **identified** — We are investigating elevated errors on requests to Claude Fable 5.2 and Claude Mythos 5.2. We will provide an update as soon as possible.
- `2026-12-18 15:32` **monitoring** — A fix has been deployed for the issue affecting Claude services and we are monitoring for recovery.
- `2026-12-18 15:59` **resolved** — The issue affecting Claude Fable 5.2 and Claude Mythos 5.2 has been resolved. Impact occurred from 07:08 PT / 15:08 UTC to 07:27 PT / 15:27 UTC.

### 18. grafana — Fleet Management pipeline updates failing for some customers

- URL: https://stspg.io/xh6gbhyb9kmv
- Started: 2026-12-14 11:36 UTC
- Resolved: 2026-12-14 13:52 UTC
- Duration: 2h 15m
- Impact: major, status: resolved
- Components: Fleet Management
- Canonical incident: [ci-4432f55db0fc133a0c4805b6](#ci-4432f55db0fc133a0c4805b6)

- `2026-12-14 11:36` **identified** — We have identified an issue where creating or updating pipelines in Fleet Management fails with an error for some customers. A fix is being rolled out, and we will provide an update as soon as it is complete.
- `2026-12-14 12:59` **monitoring** — A fix has been deployed and pipeline creation and updates in Fleet Management are working again. We are monitoring the results.
- `2026-12-14 13:52` **resolved** — Between 09:43 and 12:35 UTC, some requests to save or sync pipelines in Fleet Management failed with an error for some customers. A fix has been deployed and this incident has been resolved.

### 19. grafana — Various Errors in prod-us-east-0

- URL: https://stspg.io/v3c4ps0lfcm4
- Started: 2026-12-17 20:28 UTC
- Resolved: 2026-12-17 22:04 UTC
- Duration: 1h 36m
- Impact: critical, status: resolved
- Components: AWS US East (OH) - prod-us-east-0
- Canonical incident: [ci-28f991e712b58daf6483818a](#ci-28f991e712b58daf6483818a)

- `2026-12-17 20:28` **investigating** — We are currently investigating various datasource and internal errors in prod-us-east-0. Next update by 21:00 UTC
- `2026-12-17 20:46` **investigating** — We are continuing to investigate errors affecting datasource queries in Grafana Cloud (prod-us-east-0). Customers may see failed queries and errors in dashboards and Explore. Next update by 21:15 UTC.
- `2026-12-17 21:07` **identified** — We have identified the cause of the errors affecting datasource queries in Grafana Cloud prod-us-east-0 and have applied a mitigation. We are monitoring for recovery. Customers may still see failed queries and errors in dashboards and Explore. Next update by 21:45 UTC.
- `2026-12-17 21:40` **monitoring** — A mitigation has been applied for the errors affecting datasource queries, and we are no longer seeing elevated error rates. We are continuing to monitor to confirm that queries are succeeding for all customers in the region. Customers who still see failed queries or errors in dashboards and Explore may need to refresh. Next update by 22:15 UTC
- `2026-12-17 22:04` **resolved** — Between 20:28 and 21:36 UTC, Grafana Cloud datasource queries in AWS US East (OH) - prod-us-east-0 returned errors, and customers may have seen failed queries in dashboards and Explore. The issue has been mitigated and error rates have remained normal since. Service is fully restored. Thank you for your patience.

### 20. grafana — Issues Accessing Grafana prod-eu-west-0

- URL: https://stspg.io/33qjlxx66t6x
- Started: 2026-12-15 17:16 UTC
- Resolved: 2026-12-15 18:08 UTC
- Duration: 51m
- Impact: critical, status: resolved
- Components: GCP Belgium - prod-eu-west-0
- Canonical incident: [ci-7d4bf0d313d14e00efcac422](#ci-7d4bf0d313d14e00efcac422)

- `2026-12-15 17:16` **investigating** — We are currently investigating an issue causing access issues for Grafana users in the impacted region. Next update by 18:30 UTC
- `2026-12-15 17:17` **monitoring** — The underlying issue has been resolved, and we are beginning to see recovery. We will continue to monitor. Next update by 18:30 UTC
- `2026-12-15 18:08` **resolved** — This incident has been resolved. A deployment change caused the Auth API to go down in prod-eu-west-0. A fix was implemented shortly after.

## Below threshold (16)

- `cloudflare` [R2 performance issues in Chicago, Illinois](https://www.cloudflarestatus.com/incidents/6owxhywx68cl) — 1h 20m
- `cloudflare` [Magic Transit packet loss in São Paulo](https://www.cloudflarestatus.com/incidents/228mnyxy3xlo) — 1h 51m
- `cloudflare` [Elevated write errors for R2 Object Storage](https://www.cloudflarestatus.com/incidents/p99730j8ttvg) — 1h 35m
- `openai` [Elevated errors with ChatGPT conversations](https://status.openai.com/incidents/01MA2FKGW2GF5JCKBP5WPB5PNC) — 1h 17m
- `cloudflare` [PagerDuty Alert Delivery Delays](https://www.cloudflarestatus.com/incidents/t5adk43k0vij) — 1h 1m
- `openai` [Elevated error rates across ChatGPT, Codex](https://status.openai.com/incidents/01M9VJT5YX934SDTK57YZT3N62) — 54m
- `openai` [Issues with Codex reviews, ChatGPT Automations, and API webhooks](https://status.openai.com/incidents/01MA5BNV2RZZF6BR4WXDGV5ECD) — 50m
- `cloudflare` [Increased latency and packet loss in Mumbai and New Delhi.](https://www.cloudflarestatus.com/incidents/2m7q8p369qhi) — 20m
- `github` [Disruption with some GitHub services due to Docker outage](https://stspg.io/hg6l0hwynzn8) — 42m
- `cloudflare` [Network Performance Issues in Luoyang Beijiao, China](https://www.cloudflarestatus.com/incidents/7ylz2503s1lg) — 34m
- `cloudflare` [Cloudflare Workers API Error](https://www.cloudflarestatus.com/incidents/opouehn312z5) — 13m
- `openai` [Elevated errors with ChatGPT Work conversations](https://status.openai.com/incidents/01MA3JF2R6SXKN7GE5E1319J6Q) — 10m
- `circleci` [Error creating pipelines due to bad deployment](https://stspg.io/x8vsfg507467) — 0m
- `openai` [Elevated error rates for GPT-5.4 Scale Tier API requests in the US region](https://status.openai.com/incidents/01M9VARJQ2DT0ARA9MM5PCSP4H) — unknown
- `github` [Incident with GitHub Services](https://stspg.io/bnq8nqh1cvg9) — unknown
- `github` [Incident with GitHub services](https://stspg.io/jt93n27lr5hb) — unknown

## Identity and evidence

Source record paths refer to the preserved vendor archive. Unconfirmed candidates remain separate.

<a id="ci-4cfba627f8889a3bd8b92b18"></a>

- Canonical ID: `ci-4cfba627f8889a3bd8b92b18` (1 source records).
  - [cloudflare/qknwl1v68721](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/qknwl1v68721
- Start time basis: `vendor_reported`.

<a id="ci-485b33d5c0b795fcdb5387b0"></a>

- Canonical ID: `ci-485b33d5c0b795fcdb5387b0` (1 source records).
  - [grafana/w9h3jrs2vmy7](../../data/2026/W51/grafana.json); vendor URL: https://stspg.io/g7r7hx8lmdyf
- Start time basis: `vendor_reported`.

<a id="ci-cff848178da5a279a1b0a2e2"></a>

- Canonical ID: `ci-cff848178da5a279a1b0a2e2` (1 source records).
  - [anthropic/km1ylh66ddcx](../../data/2026/W51/anthropic.json); vendor URL: https://stspg.io/l42xrw8rf59h
- Start time basis: `vendor_reported`.

<a id="ci-6a7be8ea37cec75043e1607a"></a>

- Canonical ID: `ci-6a7be8ea37cec75043e1607a` (1 source records).
  - [openai/01M9VE1PE09RNXST33PT0ZTXPT](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01M9VE1PE09RNXST33PT0ZTXPT
- Start time basis: `vendor_reported`.

<a id="ci-e6334616e5258441bf95ebf3"></a>

- Canonical ID: `ci-e6334616e5258441bf95ebf3` (1 source records).
  - [cloudflare/kd9clyqk8rp5](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/kd9clyqk8rp5
- Start time basis: `vendor_reported`.

<a id="ci-44fee88410a2bce56c930357"></a>

- Canonical ID: `ci-44fee88410a2bce56c930357` (1 source records).
  - [cloudflare/1se6byabmz0c](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/1se6byabmz0c
- Start time basis: `vendor_reported`.

<a id="ci-754c304adbe8f74d702e0a30"></a>

- Canonical ID: `ci-754c304adbe8f74d702e0a30` (1 source records).
  - [cloudflare/yjleq6nkou95](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/yjleq6nkou95
- Start time basis: `vendor_reported`.

<a id="ci-955cdda70c2aed39b88a6c6c"></a>

- Canonical ID: `ci-955cdda70c2aed39b88a6c6c` (1 source records).
  - [openai/01MA37A2APHTRAC9CNQQN6MNJP](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01MA37A2APHTRAC9CNQQN6MNJP
- Start time basis: `vendor_reported`.

<a id="ci-583c2e93d2872f9270f606be"></a>

- Canonical ID: `ci-583c2e93d2872f9270f606be` (1 source records).
  - [openai/01M9XP3AVEKE64AMNNWTR9T4TC](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01M9XP3AVEKE64AMNNWTR9T4TC
- Start time basis: `vendor_reported`.

<a id="ci-a5380c956bef1af8b305e9c8"></a>

- Canonical ID: `ci-a5380c956bef1af8b305e9c8` (1 source records).
  - [grafana/ph01pgnhrfr6](../../data/2026/W51/grafana.json); vendor URL: https://stspg.io/pf4rqfvt1hq5
- Start time basis: `vendor_reported`.

<a id="ci-efa48cd4519214cda892de13"></a>

- Canonical ID: `ci-efa48cd4519214cda892de13` (1 source records).
  - [cloudflare/v7x1svm4k0n6](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/v7x1svm4k0n6
- Start time basis: `vendor_reported`.

<a id="ci-c3ab0c9a0cb390a623b36710"></a>

- Canonical ID: `ci-c3ab0c9a0cb390a623b36710` (1 source records).
  - [grafana/7chzvv1cmqcm](../../data/2026/W51/grafana.json); vendor URL: https://stspg.io/bt1mzt6nlzlb
- Start time basis: `vendor_reported`.

<a id="ci-180a9c26126a5adb6d6c19d8"></a>

- Canonical ID: `ci-180a9c26126a5adb6d6c19d8` (1 source records).
  - [stripe/ywd6bttqkfcf](../../data/2026/W51/stripe.json); vendor URL: https://stspg.io/sn7zdsn01jb6
- Start time basis: `vendor_reported`.

<a id="ci-4b76a45fcbde305b66c7298c"></a>

- Canonical ID: `ci-4b76a45fcbde305b66c7298c` (1 source records).
  - [openai/01M9WHGEF3X6GW7EP189WBZ7A3](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01M9WHGEF3X6GW7EP189WBZ7A3
- Start time basis: `vendor_reported`.

<a id="ci-3fb1f34d464f0bb12a6e15fd"></a>

- Canonical ID: `ci-3fb1f34d464f0bb12a6e15fd` (1 source records).
  - [cloudflare/6owxhywx68cl](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/6owxhywx68cl
- Start time basis: `vendor_reported`.

<a id="ci-3661f71479f943283b8fbfb6"></a>

- Canonical ID: `ci-3661f71479f943283b8fbfb6` (1 source records).
  - [openai/01MA8FJX2WRMQ34T4AB3ATABZZ](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01MA8FJX2WRMQ34T4AB3ATABZZ
- Start time basis: `vendor_reported`.

<a id="ci-a99e3a9413bbc93642aa3fd2"></a>

- Canonical ID: `ci-a99e3a9413bbc93642aa3fd2` (1 source records).
  - [cloudflare/228mnyxy3xlo](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/228mnyxy3xlo
- Start time basis: `vendor_reported`.

<a id="ci-8b4e17dbf5825e2ad60bef95"></a>

- Canonical ID: `ci-8b4e17dbf5825e2ad60bef95` (1 source records).
  - [openai/01MA4ZBEKATQ731FN6HPE08YQ9](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01MA4ZBEKATQ731FN6HPE08YQ9
- Start time basis: `vendor_reported`.

<a id="ci-d4b2bcac7b75d64375054dbe"></a>

- Canonical ID: `ci-d4b2bcac7b75d64375054dbe` (1 source records).
  - [anthropic/2bh29nlrjdcv](../../data/2026/W51/anthropic.json); vendor URL: https://stspg.io/k6r9sjm5jcsg
- Start time basis: `vendor_reported`.

<a id="ci-6c3b7ab92357010d4c30cef6"></a>

- Canonical ID: `ci-6c3b7ab92357010d4c30cef6` (1 source records).
  - [cloudflare/p99730j8ttvg](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/p99730j8ttvg
- Start time basis: `vendor_reported`.

<a id="ci-4432f55db0fc133a0c4805b6"></a>

- Canonical ID: `ci-4432f55db0fc133a0c4805b6` (1 source records).
  - [grafana/b15p6bp25hnh](../../data/2026/W51/grafana.json); vendor URL: https://stspg.io/xh6gbhyb9kmv
- Start time basis: `vendor_reported`.

<a id="ci-c93648a3d89fb82ff8e3c649"></a>

- Canonical ID: `ci-c93648a3d89fb82ff8e3c649` (1 source records).
  - [openai/01MA2FKGW2GF5JCKBP5WPB5PNC](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01MA2FKGW2GF5JCKBP5WPB5PNC
- Start time basis: `vendor_reported`.

<a id="ci-4949cfec006eda29245f1379"></a>

- Canonical ID: `ci-4949cfec006eda29245f1379` (1 source records).
  - [cloudflare/t5adk43k0vij](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/t5adk43k0vij
- Start time basis: `vendor_reported`.

<a id="ci-28f991e712b58daf6483818a"></a>

- Canonical ID: `ci-28f991e712b58daf6483818a` (1 source records).
  - [grafana/06jtdlzh21tq](../../data/2026/W51/grafana.json); vendor URL: https://stspg.io/v3c4ps0lfcm4
- Start time basis: `vendor_reported`.

<a id="ci-11eb053deb16c6d7d11fb7f5"></a>

- Canonical ID: `ci-11eb053deb16c6d7d11fb7f5` (1 source records).
  - [openai/01M9VJT5YX934SDTK57YZT3N62](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01M9VJT5YX934SDTK57YZT3N62
- Start time basis: `vendor_reported`.

<a id="ci-8359952068fb7210c1c51793"></a>

- Canonical ID: `ci-8359952068fb7210c1c51793` (1 source records).
  - [openai/01MA5BNV2RZZF6BR4WXDGV5ECD](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01MA5BNV2RZZF6BR4WXDGV5ECD
- Start time basis: `vendor_reported`.

<a id="ci-ab9486e8e21252855ffaacd3"></a>

- Canonical ID: `ci-ab9486e8e21252855ffaacd3` (1 source records).
  - [cloudflare/2m7q8p369qhi](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/2m7q8p369qhi
- Start time basis: `vendor_reported`.

<a id="ci-b78bf0bb117ad18d4781a9ac"></a>

- Canonical ID: `ci-b78bf0bb117ad18d4781a9ac` (1 source records).
  - [github/d3qyz0m9fr1n](../../data/2026/W51/github.json); vendor URL: https://stspg.io/hg6l0hwynzn8
- Start time basis: `vendor_reported`.

<a id="ci-14c7ab6779859ad7e426313f"></a>

- Canonical ID: `ci-14c7ab6779859ad7e426313f` (1 source records).
  - [cloudflare/7ylz2503s1lg](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/7ylz2503s1lg
- Start time basis: `vendor_reported`.

<a id="ci-7d4bf0d313d14e00efcac422"></a>

- Canonical ID: `ci-7d4bf0d313d14e00efcac422` (1 source records).
  - [grafana/jr33rrrlc2kr](../../data/2026/W51/grafana.json); vendor URL: https://stspg.io/33qjlxx66t6x
- Start time basis: `vendor_reported`.

<a id="ci-dfc98e46d5d9bf5bdb5949d2"></a>

- Canonical ID: `ci-dfc98e46d5d9bf5bdb5949d2` (1 source records).
  - [cloudflare/opouehn312z5](../../data/2026/W51/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/opouehn312z5
- Start time basis: `vendor_reported`.

<a id="ci-383b77491a95a178065bc600"></a>

- Canonical ID: `ci-383b77491a95a178065bc600` (1 source records).
  - [openai/01MA3JF2R6SXKN7GE5E1319J6Q](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01MA3JF2R6SXKN7GE5E1319J6Q
- Start time basis: `vendor_reported`.

<a id="ci-31eeef6e06342c04d63f0972"></a>

- Canonical ID: `ci-31eeef6e06342c04d63f0972` (1 source records).
  - [circleci/dj9zlvg7bp2t](../../data/2026/W51/circleci.json); vendor URL: https://stspg.io/x8vsfg507467
- Start time basis: `vendor_reported`.

<a id="ci-fc87beb303c4c1c64e5dad69"></a>

- Canonical ID: `ci-fc87beb303c4c1c64e5dad69` (1 source records).
  - [openai/01M9VARJQ2DT0ARA9MM5PCSP4H](../../data/2026/W51/openai.json); vendor URL: https://status.openai.com/incidents/01M9VARJQ2DT0ARA9MM5PCSP4H
- Start time basis: `created_at_fallback`.
- Warning: resolved_before_created_fallback

<a id="ci-d227ffb0bbf535ff1be96a6a"></a>

- Canonical ID: `ci-d227ffb0bbf535ff1be96a6a` (1 source records).
  - [github/0vblkkm11jp4](../../data/2026/W51/github.json); vendor URL: https://stspg.io/bnq8nqh1cvg9
- Start time basis: `vendor_reported`.
- Warning: vendor_resolved_before_started

<a id="ci-9a9a765858b56d549d9502c7"></a>

- Canonical ID: `ci-9a9a765858b56d549d9502c7` (1 source records).
  - [github/clgx3d626whl](../../data/2026/W51/github.json); vendor URL: https://stspg.io/jt93n27lr5hb
- Start time basis: `vendor_reported`.
- Warning: vendor_resolved_before_started

## Sources

| Vendor | Status | Source records seen | Parse errors |
|--------|--------|----------------|--------------|
| anthropic | ok | 50 | 0 |
| atlassian | ok | 34 | 0 |
| aws | ok | 6 | 0 |
| circleci | ok | 50 | 0 |
| cloudflare | ok | 50 | 0 |
| datadog | FETCH FAILED: GET https://status.datadoghq.com/api/v2/incidents.json: status 403 | 0 | 0 |
| digitalocean | ok | 50 | 0 |
| gcp | ok | 8 | 0 |
| github | ok | 50 | 0 |
| grafana | ok | 50 | 0 |
| openai | ok | 25 | 0 |
| slack | ok | 15 | 0 |
| stripe | ok | 50 | 0 |
| yandexcloud | FETCH FAILED: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403 | 0 | 0 |
