# Week 2026-W48 — top 5 of 19 above threshold

2026-11-23 to 2026-11-29 (UTC).

42 source records (76 saved revisions) → 42 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 32 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 32 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## 1. anthropic — Claude for Microsoft 365 add-in missing for some users

- URL: https://stspg.io/ffdq2qfv8frk
- Window: 2026-11-24 00:10 UTC to now (6d 18h 13m, ongoing)
- Impact: major, status: monitoring
- Components: claude.ai

<a id="ci-b59c3c1d31db38e074111c0b"></a>

- Canonical ID: `ci-b59c3c1d31db38e074111c0b` (1 source records).
  - [anthropic/3vbyqgnswwxq](../../data/2026/W48/anthropic.json); vendor URL: https://stspg.io/ffdq2qfv8frk
- Start time basis: `vendor_reported`.

  - `2026-11-24 00:10` investigating — We are investigating an issue causing the Claude add-in to disappear from Excel, Word, and PowerPoint on Mac for users signed in to Microsoft Office with a personal Microsoft account. Work and school accounts do not appear affected, and Claude's other apps are unaffected. We will provide an update as soon as possible.
  - `2026-11-24 01:31` investigating — We are continuing to investigate an issue causing the Claude add-in to disappear from Excel, Word, and PowerPoint on Mac for users signed in to Microsoft Office with a personal Microsoft account. In the meantime, we recommend using the web versions of Excel, Word, and PowerPoint at office.com, where Claude remains available for many users. Work and school accounts do not appear affected. We will provide another update as soon as possible.
  - `2026-11-25 20:21` identified — We have identified an issue with an upstream provider that is causing the Claude add-in to disappear from Excel, Word, and PowerPoint on Mac for users signed in to Microsoft Office with a personal Microsoft account. We are in contact with them. In the meantime, we recommend using the web versions of Excel, Word, and PowerPoint at office.com, where Claude remains available for many users. We will provide another update as soon as possible.
  - `2026-11-27 19:48` monitoring — Our upstream provider has applied a mitigation for the issue that caused the Claude add-in to disappear from Excel, Word, and PowerPoint on Mac for users signed in to Microsoft Office with a personal Microsoft account, and we are monitoring for recovery. If Claude is still missing, try adding it again from Microsoft Marketplace, or use the web versions of Excel, Word, and PowerPoint at office.com, where Claude remains available for many users. We will provide another update as soon as possible.

## 2. cloudflare — Cloudflare Workers API – Delayed or Inconsistent Responses

- URL: https://www.cloudflarestatus.com/incidents/00dp7cliyqqt
- Window: 2026-11-23 13:52 UTC to 2026-11-24 21:35 UTC (1d 7h 43m)
- Impact: minor, status: resolved
- Components: Workers

<a id="ci-935fe1af73dc60214871a211"></a>

- Canonical ID: `ci-935fe1af73dc60214871a211` (1 source records).
  - [cloudflare/00dp7cliyqqt](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/00dp7cliyqqt
- Start time basis: `vendor_reported`.

  - `2026-11-23 13:52` investigating — Cloudflare is investigating an issue affecting the Workers API and Workers configuration in the Cloudflare dashboard. Customers may see out-of-date or inconsistent information when viewing or managing Workers. For example, recent deployments or configuration changes may not show up right away. Workers that are already running in production are not affected. We are working to mitigate this problem. More updates to follow shortly.
  - `2026-11-24 01:28` identified — Multiple fixes are underway to address the underlying problem.
  - `2026-11-24 19:25` monitoring — Fixes have been deployed to production and inconsistent reads no longer appear to occurring. Continuing to monitor throughout the remainder of the day.
  - `2026-11-24 21:35` resolved — This incident has been resolved.

## 3. cloudflare — Magic Transit Degraded Performance

- URL: https://www.cloudflarestatus.com/incidents/no721jcnlrbh
- Window: 2026-11-24 11:29 UTC to 2026-11-25 08:16 UTC (20h 47m)
- Impact: major, status: resolved
- Components: Magic Transit

<a id="ci-ca3cb4cc446ab6f4c07e31ba"></a>

- Canonical ID: `ci-ca3cb4cc446ab6f4c07e31ba` (1 source records).
  - [cloudflare/no721jcnlrbh](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/no721jcnlrbh
- Start time basis: `vendor_reported`.

  - `2026-11-24 11:29` investigating — Cloudflare is currently investigating issues related to Magic Transit. A subset of Magic Transit customers have a Cloudflare-managed setting enabled that clears the Don't Fragment (DF) flag. For these customers, the setting is not currently taking effect. As a result, packets with the DF flag set and larger than the tunnel MTU may be dropped. We advise customers to set an MSS clamp on their egress traffic in order to ensure ingress traffic is correctly sized.
  - `2026-11-24 12:58` identified — The issue has been identified and a fix is being implemented.
  - `2026-11-25 08:16` resolved — This incident has been resolved.

## 4. openai — Elevated errors with Codex GitHub reviews and pull request merges

- URL: https://status.openai.com/incidents/01M89RGC3STKK2MT53TXHFMY4H
- Window: 2026-11-25 16:27 UTC to 2026-11-26 14:07 UTC (21h 40m)
- Impact: minor, status: resolved
- Components: —

<a id="ci-69cfe826403e24d20191b709"></a>

- Canonical ID: `ci-69cfe826403e24d20191b709` (1 source records).
  - [openai/01M89RGC3STKK2MT53TXHFMY4H](../../data/2026/W48/openai.json); vendor URL: https://status.openai.com/incidents/01M89RGC3STKK2MT53TXHFMY4H
- Start time basis: `vendor_reported`.

  - `2026-11-25 16:27` identified — Some Codex users may not receive automated reviews on GitHub pull requests or may encounter errors when merging pull requests from Codex. We have identified these failures as related to a GitHub service disruption. We will provide further updates as more information becomes available.
  - `2026-11-25 16:58` monitoring — GitHub reports that the service disruption affecting pull requests and webhooks has been mitigated. We are monitoring Codex automated pull request reviews and merge operations to confirm recovery and stability.
  - `2026-11-26 14:07` resolved — The GitHub service disruption has been resolved. Codex automated GitHub pull request reviews and merges are operating normally

## 5. cloudflare — Elevated R2 Latency

- URL: https://www.cloudflarestatus.com/incidents/ef6928vi0mic
- Window: 2026-11-25 20:08 UTC to 2026-11-26 00:11 UTC (4h 2m)
- Impact: minor, status: resolved
- Components: Pipelines, R2, Stream

<a id="ci-d2d6b03ca76dc44d7ee8d61a"></a>

- Canonical ID: `ci-d2d6b03ca76dc44d7ee8d61a` (1 source records).
  - [cloudflare/ef6928vi0mic](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/ef6928vi0mic
- Start time basis: `vendor_reported`.

  - `2026-11-25 20:08` investigating — We are currently investigating reports of high latency for R2, Stream, and Pipelines. Users may experience elevated latency while using these services.
  - `2026-11-25 20:45` identified — The issue has been identified and a fix is being implemented.
  - `2026-11-25 21:00` monitoring — A fix has been implemented and we are monitoring the results.
  - `2026-11-26 00:11` resolved — This incident has been resolved.

## Also above threshold (14)

- `cloudflare` Issues with Email Routing in France (9h 4m) — https://www.cloudflarestatus.com/incidents/x5ma22sji8wi
- `github` Investigating degraded experiences across GitHub products (56m) — https://stspg.io/5qj9j0p5g4cr
- `cloudflare` Cloudflare Dashboard and Cloudflare API service issues (2h 13m) — https://www.cloudflarestatus.com/incidents/xiqj67vl5pqm
- `anthropic` Elevated errors for multiple models (1h 18m) — https://stspg.io/q2ptbwdjx31m
- `cloudflare` AI Gateway – Elevated errors for Gemini 4 models using Unified Billing (3h 47m) — https://www.cloudflarestatus.com/incidents/filussqshtfq
- `openai` ChatGPT, ChatGPT Work, and Codex Cloud are experiencing elevated conversation errors (4h 24m) — https://status.openai.com/incidents/01M898HVZGXFV2XC4775CG9GF8
- `cloudflare` Elevated R2 errors for buckets in APAC region (3h 13m) — https://www.cloudflarestatus.com/incidents/2quqh864hxdi
- `cloudflare` R2 elevated errors and timeouts for requests from South America (2h 17m) — https://www.cloudflarestatus.com/incidents/k8utv1c3ubf2
- `cloudflare` Email Delivery Delays (2h 2m) — https://www.cloudflarestatus.com/incidents/27xnfvjy0n6j
- `anthropic` Elevated errors for Claude Haiku 5.5 (31m) — https://stspg.io/n7769lzz1dvy
- `grafana` Stack Creation Failing for Grafana Cloud Users in Europe (2h 16m) — https://stspg.io/hmdmbpp6pkpc
- `github` Disruption with Code Completions and Next Edit Suggestions (1h 7m) — https://stspg.io/bk5200jsb13k
- `anthropic` Degraded performance for Claude Fable 5.2 (15m) — https://stspg.io/n4l14k7m49zw
- `circleci` Delays in starting Docker jobs (23m) — https://stspg.io/x01wmr3nq5ft
