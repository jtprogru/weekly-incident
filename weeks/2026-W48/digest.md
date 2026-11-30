# Week 2026-W48

2026-11-23 to 2026-11-29 (UTC). Generated 2026-11-30 18:24.

42 canonical incidents, 19 above threshold.

42 source records (76 saved revisions) → 42 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 32 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 32 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## Above threshold

| # | Vendor | Incident | Started (UTC) | Duration | Impact | Components | Score |
|---|--------|----------|---------------|----------|--------|------------|-------|
| 1 | anthropic | [Claude for Microsoft 365 add-in missing for some users](https://stspg.io/ffdq2qfv8frk) | 2026-11-24 00:10 | 6d 18h 13m (ongoing) | major | claude.ai | 14600 = 9733 × 1 × 1.5 |
| 2 | cloudflare | [Cloudflare Workers API – Delayed or Inconsistent Responses](https://www.cloudflarestatus.com/incidents/00dp7cliyqqt) | 2026-11-23 13:52 | 1d 7h 43m | minor | Workers | 3425 = 1903 × 1 × 1.8 |
| 3 | cloudflare | [Magic Transit Degraded Performance](https://www.cloudflarestatus.com/incidents/no721jcnlrbh) | 2026-11-24 11:29 | 20h 47m | major | Magic Transit | 2245 = 1247 × 1 × 1.8 |
| 4 | openai | [Elevated errors with Codex GitHub reviews and pull request merges](https://status.openai.com/incidents/01M89RGC3STKK2MT53TXHFMY4H) | 2026-11-25 16:27 | 21h 40m | minor | — | 1950 = 1300 × 1 × 1.5 |
| 5 | cloudflare | [Elevated R2 Latency](https://www.cloudflarestatus.com/incidents/ef6928vi0mic) | 2026-11-25 20:08 | 4h 2m | minor | Pipelines, R2, Stream | 1307 = 242 × 3 × 1.8 |
| 6 | cloudflare | [Issues with Email Routing in France](https://www.cloudflarestatus.com/incidents/x5ma22sji8wi) | 2026-11-24 13:38 | 9h 4m | minor | Email Routing | 979 = 544 × 1 × 1.8 |
| 7 | github | [Investigating degraded experiences across GitHub products](https://stspg.io/5qj9j0p5g4cr) | 2026-11-25 15:55 | 56m | critical | API Requests, Actions, Git Operations, Issues, Packages, Pages, Pull Requests, Webhooks | 672 = 56 × 8 × 1.5 |
| 8 | cloudflare | [Cloudflare Dashboard and Cloudflare API service issues](https://www.cloudflarestatus.com/incidents/xiqj67vl5pqm) | 2026-11-26 16:03 | 2h 13m | major | API, Dashboard | 479 = 133 × 2 × 1.8 |
| 9 | anthropic | [Elevated errors for multiple models](https://stspg.io/q2ptbwdjx31m) | 2026-11-23 09:49 | 1h 18m | major | Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai | 468 = 78 × 4 × 1.5 |
| 10 | cloudflare | [AI Gateway – Elevated errors for Gemini 4 models using Unified Billing](https://www.cloudflarestatus.com/incidents/filussqshtfq) | 2026-11-26 14:19 | 3h 47m | minor | AI Gateway | 409 = 227 × 1 × 1.8 |
| 11 | openai | [ChatGPT, ChatGPT Work, and Codex Cloud are experiencing elevated conversation errors](https://status.openai.com/incidents/01M898HVZGXFV2XC4775CG9GF8) | 2026-11-25 11:48 | 4h 24m | minor | — | 396 = 264 × 1 × 1.5 |
| 12 | cloudflare | [Elevated R2 errors for buckets in APAC region](https://www.cloudflarestatus.com/incidents/2quqh864hxdi) | 2026-11-25 16:50 | 3h 13m | minor | R2 | 347 = 193 × 1 × 1.8 |
| 13 | cloudflare | [R2 elevated errors and timeouts for requests from South America](https://www.cloudflarestatus.com/incidents/k8utv1c3ubf2) | 2026-11-24 21:54 | 2h 17m | minor | R2 | 247 = 137 × 1 × 1.8 |
| 14 | cloudflare | [Email Delivery Delays](https://www.cloudflarestatus.com/incidents/27xnfvjy0n6j) | 2026-11-28 07:21 | 2h 2m | critical | Dashboard | 220 = 122 × 1 × 1.8 |
| 15 | anthropic | [Elevated errors for Claude Haiku 5.5](https://stspg.io/n7769lzz1dvy) | 2026-11-24 17:19 | 31m | major | Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai | 186 = 31 × 4 × 1.5 |
| 16 | grafana | [Stack Creation Failing for Grafana Cloud Users in Europe](https://stspg.io/hmdmbpp6pkpc) | 2026-11-26 16:26 | 2h 16m | major | Grafana.com | 136 = 136 × 1 × 1.0 |
| 17 | github | [Disruption with Code Completions and Next Edit Suggestions](https://stspg.io/bk5200jsb13k) | 2026-11-25 00:08 | 1h 7m | critical | — | 100 = 67 × 1 × 1.5 |
| 18 | anthropic | [Degraded performance for Claude Fable 5.2](https://stspg.io/n4l14k7m49zw) | 2026-11-27 10:34 | 15m | major | Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai | 90 = 15 × 4 × 1.5 |
| 19 | circleci | [Delays in starting Docker jobs](https://stspg.io/x01wmr3nq5ft) | 2026-11-24 16:01 | 23m | critical | Docker Jobs | 23 = 23 × 1 × 1.0 |

Score is duration in minutes, times component count, times vendor weight.

## Timelines

### 1. anthropic — Claude for Microsoft 365 add-in missing for some users

- URL: https://stspg.io/ffdq2qfv8frk
- Started: 2026-11-24 00:10 UTC
- Resolved: ongoing
- Duration: 6d 18h 13m
- Impact: major, status: monitoring
- Components: claude.ai
- Canonical incident: [ci-b59c3c1d31db38e074111c0b](#ci-b59c3c1d31db38e074111c0b)

- `2026-11-24 00:10` **investigating** — We are investigating an issue causing the Claude add-in to disappear from Excel, Word, and PowerPoint on Mac for users signed in to Microsoft Office with a personal Microsoft account. Work and school accounts do not appear affected, and Claude's other apps are unaffected. We will provide an update as soon as possible.
- `2026-11-24 01:31` **investigating** — We are continuing to investigate an issue causing the Claude add-in to disappear from Excel, Word, and PowerPoint on Mac for users signed in to Microsoft Office with a personal Microsoft account. In the meantime, we recommend using the web versions of Excel, Word, and PowerPoint at office.com, where Claude remains available for many users. Work and school accounts do not appear affected. We will provide another update as soon as possible.
- `2026-11-25 20:21` **identified** — We have identified an issue with an upstream provider that is causing the Claude add-in to disappear from Excel, Word, and PowerPoint on Mac for users signed in to Microsoft Office with a personal Microsoft account. We are in contact with them. In the meantime, we recommend using the web versions of Excel, Word, and PowerPoint at office.com, where Claude remains available for many users. We will provide another update as soon as possible.
- `2026-11-27 19:48` **monitoring** — Our upstream provider has applied a mitigation for the issue that caused the Claude add-in to disappear from Excel, Word, and PowerPoint on Mac for users signed in to Microsoft Office with a personal Microsoft account, and we are monitoring for recovery. If Claude is still missing, try adding it again from Microsoft Marketplace, or use the web versions of Excel, Word, and PowerPoint at office.com, where Claude remains available for many users. We will provide another update as soon as possible.

### 2. cloudflare — Cloudflare Workers API – Delayed or Inconsistent Responses

- URL: https://www.cloudflarestatus.com/incidents/00dp7cliyqqt
- Started: 2026-11-23 13:52 UTC
- Resolved: 2026-11-24 21:35 UTC
- Duration: 1d 7h 43m
- Impact: minor, status: resolved
- Components: Workers
- Canonical incident: [ci-935fe1af73dc60214871a211](#ci-935fe1af73dc60214871a211)

- `2026-11-23 13:52` **investigating** — Cloudflare is investigating an issue affecting the Workers API and Workers configuration in the Cloudflare dashboard. Customers may see out-of-date or inconsistent information when viewing or managing Workers. For example, recent deployments or configuration changes may not show up right away. Workers that are already running in production are not affected. We are working to mitigate this problem. More updates to follow shortly.
- `2026-11-24 01:28` **identified** — Multiple fixes are underway to address the underlying problem.
- `2026-11-24 19:25` **monitoring** — Fixes have been deployed to production and inconsistent reads no longer appear to occurring. Continuing to monitor throughout the remainder of the day.
- `2026-11-24 21:35` **resolved** — This incident has been resolved.

### 3. cloudflare — Magic Transit Degraded Performance

- URL: https://www.cloudflarestatus.com/incidents/no721jcnlrbh
- Started: 2026-11-24 11:29 UTC
- Resolved: 2026-11-25 08:16 UTC
- Duration: 20h 47m
- Impact: major, status: resolved
- Components: Magic Transit
- Canonical incident: [ci-ca3cb4cc446ab6f4c07e31ba](#ci-ca3cb4cc446ab6f4c07e31ba)

- `2026-11-24 11:29` **investigating** — Cloudflare is currently investigating issues related to Magic Transit. A subset of Magic Transit customers have a Cloudflare-managed setting enabled that clears the Don't Fragment (DF) flag. For these customers, the setting is not currently taking effect. As a result, packets with the DF flag set and larger than the tunnel MTU may be dropped. We advise customers to set an MSS clamp on their egress traffic in order to ensure ingress traffic is correctly sized.
- `2026-11-24 12:58` **identified** — The issue has been identified and a fix is being implemented.
- `2026-11-25 08:16` **resolved** — This incident has been resolved.

### 4. openai — Elevated errors with Codex GitHub reviews and pull request merges

- URL: https://status.openai.com/incidents/01M89RGC3STKK2MT53TXHFMY4H
- Started: 2026-11-25 16:27 UTC
- Resolved: 2026-11-26 14:07 UTC
- Duration: 21h 40m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-69cfe826403e24d20191b709](#ci-69cfe826403e24d20191b709)

- `2026-11-25 16:27` **identified** — Some Codex users may not receive automated reviews on GitHub pull requests or may encounter errors when merging pull requests from Codex. We have identified these failures as related to a GitHub service disruption. We will provide further updates as more information becomes available.
- `2026-11-25 16:58` **monitoring** — GitHub reports that the service disruption affecting pull requests and webhooks has been mitigated. We are monitoring Codex automated pull request reviews and merge operations to confirm recovery and stability.
- `2026-11-26 14:07` **resolved** — The GitHub service disruption has been resolved. Codex automated GitHub pull request reviews and merges are operating normally

### 5. cloudflare — Elevated R2 Latency

- URL: https://www.cloudflarestatus.com/incidents/ef6928vi0mic
- Started: 2026-11-25 20:08 UTC
- Resolved: 2026-11-26 00:11 UTC
- Duration: 4h 2m
- Impact: minor, status: resolved
- Components: Pipelines, R2, Stream
- Canonical incident: [ci-d2d6b03ca76dc44d7ee8d61a](#ci-d2d6b03ca76dc44d7ee8d61a)

- `2026-11-25 20:08` **investigating** — We are currently investigating reports of high latency for R2, Stream, and Pipelines. Users may experience elevated latency while using these services.
- `2026-11-25 20:45` **identified** — The issue has been identified and a fix is being implemented.
- `2026-11-25 21:00` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-11-26 00:11` **resolved** — This incident has been resolved.

### 6. cloudflare — Issues with Email Routing in France

- URL: https://www.cloudflarestatus.com/incidents/x5ma22sji8wi
- Started: 2026-11-24 13:38 UTC
- Resolved: 2026-11-24 22:42 UTC
- Duration: 9h 4m
- Impact: minor, status: resolved
- Components: Email Routing
- Canonical incident: [ci-7770fe3309aa784cef38dcb6](#ci-7770fe3309aa784cef38dcb6)

- `2026-11-24 13:38` **identified** — Cloudflare is investigating issues with Email Routing in France. Some SPF records may intermittently fail to resolve. Impact is restricted to email forwarding functionality and does not affect any connectivity, security, CDN or Area1 functionality, nor does it affect Email Routing outside of France. We are working to mitigate this problem. More updates to follow shortly.
- `2026-11-24 14:50` **identified** — We are continuing to work on a fix for the issue.
- `2026-11-24 22:04` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-11-24 22:42` **resolved** — This incident has been resolved.

### 7. github — Investigating degraded experiences across GitHub products

- URL: https://stspg.io/5qj9j0p5g4cr
- Started: 2026-11-25 15:55 UTC
- Resolved: 2026-11-25 16:52 UTC
- Duration: 56m
- Impact: critical, status: resolved
- Components: API Requests, Actions, Git Operations, Issues, Packages, Pages, Pull Requests, Webhooks
- Canonical incident: [ci-f5d31ea876bbed30a13975ae](#ci-f5d31ea876bbed30a13975ae)

- `2026-11-25 15:55` **investigating** — We are investigating reports of degraded performance for Actions and Webhooks
- `2026-11-25 15:56` **investigating** — Pull Requests is experiencing degraded performance. We are continuing to investigate.
- `2026-11-25 15:57` **investigating** — Pages is experiencing degraded performance. We are continuing to investigate.
- `2026-11-25 15:58` **investigating** — Issues is experiencing degraded availability. We are continuing to investigate.
- `2026-11-25 15:58` **investigating** — Issues is experiencing degraded performance. We are continuing to investigate.
- `2026-11-25 16:05` **investigating** — Git Operations is experiencing degraded availability. We are continuing to investigate.
- `2026-11-25 16:05` **investigating** — Pull Requests is experiencing degraded availability. We are continuing to investigate.
- `2026-11-25 16:07` **investigating** — Actions is experiencing degraded availability. We are continuing to investigate.
- `2026-11-25 16:07` **investigating** — Issues is experiencing degraded availability. We are continuing to investigate.
- `2026-11-25 16:08` **investigating** — Packages is experiencing degraded availability. We are continuing to investigate.
- `2026-11-25 16:08` **investigating** — Git Operations is experiencing degraded performance. We are continuing to investigate.
- `2026-11-25 16:10` **investigating** — Pull Requests is experiencing degraded availability. We are continuing to investigate.
- `2026-11-25 16:11` **investigating** — Pages is experiencing degraded availability. We are continuing to investigate.
- `2026-11-25 16:14` **investigating** — We are investigating increased failures due to high database load and are working on mitigations to reduce load and restore service.
- `2026-11-25 16:21` **investigating** — API Requests is experiencing degraded performance. We are continuing to investigate.
- `2026-11-25 16:25` **investigating** — The degradation affecting Git Operations has been mitigated. We are monitoring to ensure stability.
- `2026-11-25 16:25` **investigating** — We’ve updated our database load distribution and are starting to see recovery. We are continuing to monitor.
- `2026-11-25 16:28` **investigating** — The degradation affecting Pages has been mitigated. We are monitoring to ensure stability.
- `2026-11-25 16:28` **investigating** — Issues is experiencing degraded performance. We are continuing to investigate.
- `2026-11-25 16:31` **investigating** — Pull Requests is experiencing degraded availability. We are continuing to investigate.
- `2026-11-25 16:32` **investigating** — The degradation affecting Issues has been mitigated. We are monitoring to ensure stability.
- `2026-11-25 16:33` **investigating** — The degradation affecting API Requests has been mitigated. We are monitoring to ensure stability.
- `2026-11-25 16:36` **monitoring** — The degradation affecting Actions, Packages, Pull Requests and Webhooks has been mitigated. We are monitoring to ensure stability.
- `2026-11-25 16:44` **monitoring** — The degradation has been mitigated. We are monitoring to ensure stability.
- `2026-11-25 16:45` **monitoring** — The degradation has been mitigated. We are monitoring to ensure stability.
- `2026-11-25 16:47` **monitoring** — The degradation has been mitigated. We are monitoring to ensure stability.
- `2026-11-25 16:48` **monitoring** — The degradation has been mitigated. We are monitoring to ensure stability.
- `2026-11-25 16:52` **resolved** — This incident has been resolved. Thank you for your patience and understanding as we addressed this issue. A detailed root cause analysis will be shared as soon as it is available.

### 8. cloudflare — Cloudflare Dashboard and Cloudflare API service issues

- URL: https://www.cloudflarestatus.com/incidents/xiqj67vl5pqm
- Started: 2026-11-26 16:03 UTC
- Resolved: 2026-11-26 18:17 UTC
- Duration: 2h 13m
- Impact: major, status: resolved
- Components: API, Dashboard
- Canonical incident: [ci-1b831e16179a879196e52429](#ci-1b831e16179a879196e52429)

- `2026-11-26 16:03` **investigating** — Cloudflare is investigating issues with Cloudflare Dashboard and related APIs. These issues do not affect the serving of cached files via the Cloudflare CDN or other security features at the Cloudflare Edge. Customers using the Dashboard / Cloudflare APIs are impacted as requests might fail and/or errors may be displayed.
- `2026-11-26 16:39` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-11-26 18:17` **resolved** — This incident has been resolved.

### 9. anthropic — Elevated errors for multiple models

- URL: https://stspg.io/q2ptbwdjx31m
- Started: 2026-11-23 09:49 UTC
- Resolved: 2026-11-23 11:07 UTC
- Duration: 1h 18m
- Impact: major, status: resolved
- Components: Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai
- Canonical incident: [ci-f78ca8dfad9ba99839df429c](#ci-f78ca8dfad9ba99839df429c)

- `2026-11-23 09:49` **investigating** — We are investigating elevated errors on requests to Claude Fable 5.2, Sonnet 5.5, Opus 5.5, Mythos 5.2, Haiku 5.5 and other Claude models. We will provide an update as soon as possible.
- `2026-11-23 09:56` **identified** — We have identified the cause of elevated errors on requests to Claude Mythos 5.2, Claude Fable 5.2, Claude Opus 5.5, Claude Sonnet 5.5, Claude Haiku 5.5, and other Claude models and are working on a fix. We will provide an update as soon as possible.
- `2026-11-23 10:07` **monitoring** — A fix has been deployed for the issue affecting Claude services and we are monitoring for recovery.
- `2026-11-23 11:07` **resolved** — The issue affecting Claude services has been resolved. Impact occurred from 01:39 PT / 09:39 UTC to 01:56 PT / 09:56 UTC.

### 10. cloudflare — AI Gateway – Elevated errors for Gemini 4 models using Unified Billing

- URL: https://www.cloudflarestatus.com/incidents/filussqshtfq
- Started: 2026-11-26 14:19 UTC
- Resolved: 2026-11-26 18:07 UTC
- Duration: 3h 47m
- Impact: minor, status: resolved
- Components: AI Gateway
- Canonical incident: [ci-5e42d3044a84f1a8f11037f7](#ci-5e42d3044a84f1a8f11037f7)

- `2026-11-26 14:19` **investigating** — Cloudflare is investigating elevated errors affecting AI Gateway requests to Gemini 4 models (gemini-4-argon, gemini-4-carbon, gemini-4-hydrogen, gemini-4-neon) routed through Google Vertex AI with Unified Billing. We are working to understand the full impact and mitigate this problem. More updates to follow shortly.
- `2026-11-26 15:36` **identified** — The issue has been identified and a fix is being implemented.
- `2026-11-26 16:39` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-11-26 18:07` **resolved** — This incident has been resolved.

### 11. openai — ChatGPT, ChatGPT Work, and Codex Cloud are experiencing elevated conversation errors

- URL: https://status.openai.com/incidents/01M898HVZGXFV2XC4775CG9GF8
- Started: 2026-11-25 11:48 UTC
- Resolved: 2026-11-25 16:12 UTC
- Duration: 4h 24m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-996350de65ff00e139a7693d](#ci-996350de65ff00e139a7693d)

- `2026-11-25 11:48` **identified** — We have identified that users are experiencing elevated errors for the impacted services. We are working on implementing a mitigation.
- `2026-11-25 11:56` **identified** — We have identified that users are experiencing elevated errors for ChatGPT and ChatGPT Work, as well as cloud Codex threads. We have identified the issue and are working on implementing a mitigation.
- `2026-11-25 13:07` **identified** — We are seeing improvements following our mitigations. Some users may continue to experience elevated errors across ChatGPT, ChatGPT Work, and Codex cloud threads. We are continuing to work toward full recovery.
- `2026-11-25 13:22` **monitoring** — We have applied mitigations and are seeing recovery across ChatGPT, ChatGPT Work, and Codex cloud threads. We are monitoring the affected services to ensure continued stability. Our investigation into the underlying cause remains ongoing.
- `2026-11-25 16:12` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 12. cloudflare — Elevated R2 errors for buckets in APAC region

- URL: https://www.cloudflarestatus.com/incidents/2quqh864hxdi
- Started: 2026-11-25 16:50 UTC
- Resolved: 2026-11-25 20:03 UTC
- Duration: 3h 13m
- Impact: minor, status: resolved
- Components: R2
- Canonical incident: [ci-847e5b6869082691a64bf9bc](#ci-847e5b6869082691a64bf9bc)

- `2026-11-25 16:50` **investigating** — Requests to R2 buckets in APAC region may experience elevated errors. We are currently investigating this issue.
- `2026-11-25 17:23` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-11-25 20:03` **resolved** — This incident has been resolved.

### 13. cloudflare — R2 elevated errors and timeouts for requests from South America

- URL: https://www.cloudflarestatus.com/incidents/k8utv1c3ubf2
- Started: 2026-11-24 21:54 UTC
- Resolved: 2026-11-25 00:12 UTC
- Duration: 2h 17m
- Impact: minor, status: resolved
- Components: R2
- Canonical incident: [ci-13594b0b411a7a70f8b5592f](#ci-13594b0b411a7a70f8b5592f)

- `2026-11-24 21:54` **investigating** — We are investigating elevated errors and read timeouts affecting R2 requests originating from South America. Our team is actively working to identify and resolve the issue.
- `2026-11-25 00:12` **resolved** — This incident has been resolved.

### 14. cloudflare — Email Delivery Delays

- URL: https://www.cloudflarestatus.com/incidents/27xnfvjy0n6j
- Started: 2026-11-28 07:21 UTC
- Resolved: 2026-11-28 09:23 UTC
- Duration: 2h 2m
- Impact: critical, status: resolved
- Components: Dashboard
- Canonical incident: [ci-4a3adff5d58e85b8ff5472fc](#ci-4a3adff5d58e85b8ff5472fc)

- `2026-11-28 07:21` **investigating** — Cloudflare is investigating a delay in our ability to send emails. This includes password reset, mFA token emails. We are working to resolve the issue. More updates to follow shortly.
- `2026-11-28 08:33` **investigating** — We are continuing to investigate the issue.
- `2026-11-28 09:13` **identified** — The issue has been identified and a fix is being implemented.
- `2026-11-28 09:23` **resolved** — This incident has been resolved.

### 15. anthropic — Elevated errors for Claude Haiku 5.5

- URL: https://stspg.io/n7769lzz1dvy
- Started: 2026-11-24 17:19 UTC
- Resolved: 2026-11-24 17:50 UTC
- Duration: 31m
- Impact: major, status: resolved
- Components: Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai
- Canonical incident: [ci-1d83d57ba3fb29edba09f8e6](#ci-1d83d57ba3fb29edba09f8e6)

- `2026-11-24 17:19` **investigating** — We are investigating elevated errors on requests to Claude Haiku 5.5. We will provide an update as soon as possible.
- `2026-11-24 17:27` **monitoring** — A fix has been deployed for the issue affecting Claude services and we are monitoring for recovery.
- `2026-11-24 17:50` **resolved** — The issue affecting Claude services has been resolved. Impact occurred from 09:09 PT / 17:09 UTC to 09:27 PT / 17:27 UTC.

### 16. grafana — Stack Creation Failing for Grafana Cloud Users in Europe

- URL: https://stspg.io/hmdmbpp6pkpc
- Started: 2026-11-26 16:26 UTC
- Resolved: 2026-11-26 18:42 UTC
- Duration: 2h 16m
- Impact: major, status: resolved
- Components: Grafana.com
- Canonical incident: [ci-6242265d06724ea7c19a2535](#ci-6242265d06724ea7c19a2535)

- `2026-11-26 16:26` **investigating** — We are investigating an issue preventing the creation of new Grafana Cloud stacks from users who attempt to create a Stack located in Europe. Existing stacks are not affected. Next update by 17:20 UTC.
- `2026-11-26 16:34` **identified** — We have identified the cause of this issue and are working on a resolution. Customers located in Europe may be unable to create new Grafana Cloud stacks, in any region. Customers in other locations can create stacks normally. Next update by 17:20 UTC.
- `2026-11-26 16:47` **monitoring** — A fix has been implemented, and customers located in Europe can create new Grafana Cloud stacks again. We are monitoring to confirm that stack creation is working normally. Next update by 17:45 UTC.
- `2026-11-26 17:42` **monitoring** — A fix has been implemented, and customers located in Europe can create new Grafana Cloud stacks again. We are continuing to monitor to confirm that stack creation is working normally. Next update by 18:45 UTC.
- `2026-11-26 18:42` **resolved** — Resolved - A critical incident caused stack creation to fail for users located in the EU, while US users were unaffected. An investigation traced the cause to a Cloudflare API outage that returned 504 gateway timeouts to the EU production environment, with the pooled-org jobs that failed during the outage later revived once the calls succeeded again. Cloudflare resolved the incident and the team has confirmed the problem is resolved.

### 17. github — Disruption with Code Completions and Next Edit Suggestions

- URL: https://stspg.io/bk5200jsb13k
- Started: 2026-11-25 00:08 UTC
- Resolved: 2026-11-25 01:15 UTC
- Duration: 1h 7m
- Impact: critical, status: resolved
- Components: —
- Canonical incident: [ci-c67e4e6894c94f548f264acd](#ci-c67e4e6894c94f548f264acd)

- `2026-11-25 00:08` **investigating** — We are investigating reports of impacted performance for some GitHub services.
- `2026-11-25 00:41` **investigating** — We are investigating reports of issues with Code Completions and Next Edit Suggestions. We will continue to keep users updated on progress towards mitigation.
- `2026-11-25 01:05` **investigating** — We've applied a mitigation to fix the issues with Code Completion and Next Edit Suggestions. We are seeing improvements in telemetry and are monitoring for full recovery.
- `2026-11-25 01:15` **resolved** — This incident has been resolved. Thank you for your patience and understanding as we addressed this issue. A detailed root cause analysis will be shared as soon as it is available.

### 18. anthropic — Degraded performance for Claude Fable 5.2

- URL: https://stspg.io/n4l14k7m49zw
- Started: 2026-11-27 10:34 UTC
- Resolved: 2026-11-27 10:49 UTC
- Duration: 15m
- Impact: major, status: resolved
- Components: Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai
- Canonical incident: [ci-3c4bdb1b71ab4775fe855546](#ci-3c4bdb1b71ab4775fe855546)

- `2026-11-27 10:34` **identified** — We are investigating elevated errors on requests to Claude Fable 5.2. We will provide an update as soon as possible.
- `2026-11-27 10:34` **identified** — We have identified the cause of elevated errors on requests to Claude Fable 5.2 and are working on a fix. We will provide an update as soon as possible.
- `2026-11-27 10:40` **monitoring** — A fix has been deployed for the issue affecting Claude services and we are monitoring for recovery.
- `2026-11-27 10:49` **resolved** — The issue affecting claude.ai has been resolved. Impact occurred from 02:20 PT / 10:20 UTC to 02:40 PT / 10:40 UTC.

### 19. circleci — Delays in starting Docker jobs

- URL: https://stspg.io/x01wmr3nq5ft
- Started: 2026-11-24 16:01 UTC
- Resolved: 2026-11-24 16:25 UTC
- Duration: 23m
- Impact: critical, status: resolved
- Components: Docker Jobs
- Canonical incident: [ci-eb57701695345214ffab19ed](#ci-eb57701695345214ffab19ed)

- `2026-11-24 16:01` **investigating** — We are experiencing delays in starting Docker jobs. We are investigating.
- `2026-11-24 16:14` **monitoring** — We have identified the issue, and are seeing recovery. No work was lost, just delayed.
- `2026-11-24 16:25` **resolved** — This incident has been resolved.

## Below threshold (23)

- `cloudflare` [Elevated Errors for Cloudflare Workers Subrequests](https://www.cloudflarestatus.com/incidents/j7ihgms4mvhb) — 52m
- `cloudflare` [Firewall Configuration Delay](https://www.cloudflarestatus.com/incidents/xufkpdtfdglk) — 1h 47m
- `cloudflare` [Increased Errors for Durable Objects in Seattle](https://www.cloudflarestatus.com/incidents/idlaxmxz4unz) — 1h 0m
- `github` [LFS degradation for some customers](https://stspg.io/ywpzwl4yl621) — 1h 36m
- `cloudflare` [Some customers cannot create monitors](https://www.cloudflarestatus.com/incidents/vk87u9j2g6if) — 1h 6m
- `stripe` [Elevated MobilePay errors](https://stspg.io/n5d9mz131902) — 41m
- `cloudflare` [Increased HTTP 530 Errors in Seattle](https://www.cloudflarestatus.com/incidents/kwqke6nmketa) — 44m
- `cloudflare` [Elevated error rates on subset of R2 requests](https://www.cloudflarestatus.com/incidents/l6xx47tc04v3) — 44m
- `openai` [Elevated errors with GPT-6 conversations on paid ChatGPT plans](https://status.openai.com/incidents/01M84HKHX73RF7HTVZQ2A9GFXP) — 48m
- `cloudflare` [RealTimeKit Recording Delays](https://www.cloudflarestatus.com/incidents/mkudgr09g9ax) — 39m
- `cloudflare` [Increased HTTP 5xx Errors in Bangkok, Thailand region](https://www.cloudflarestatus.com/incidents/gi1o8ptw764t) — 33m
- `cloudflare` [Availability issues affecting Workers AI Deepgram models](https://www.cloudflarestatus.com/incidents/l5uf6ck9jgpb) — 30m
- `github` [Degraded Availability for MAI Code 2 in Copilot](https://stspg.io/d5wbprv122kh) — 29m
- `cloudflare` [Increased HTTP 5xx Errors in Brussels](https://www.cloudflarestatus.com/incidents/pnfv9wfy2q4y) — 11m
- `github` [Incident with Actions](https://stspg.io/16fzv2z31r0q) — 26m
- `cloudflare` [Elevated latency in Frankfurt](https://www.cloudflarestatus.com/incidents/nosp2iizzvc7) — 10m
- `cloudflare` [Elevated number of 5xx errors in Frankfurt](https://www.cloudflarestatus.com/incidents/lqojvojhdcjv) — 10m
- `circleci` [Issues logging in for BitBucket users](https://stspg.io/lsklslsk9s9h) — 32m
- `cloudflare` [Cloudflare Billing Issues](https://www.cloudflarestatus.com/incidents/qlwszxx4667e) — 8m
- `cloudflare` [Cloudflare University website unavailable](https://www.cloudflarestatus.com/incidents/955xa7dtx0ca) — 16m
- `github` [MAI Code 2 Degredation](https://stspg.io/djn1brd9cmzj) — 5m
- `cloudflare` [Workers AI - Deepseek Flash increased errors](https://www.cloudflarestatus.com/incidents/6crqy1zulybd) — 1m
- `anthropic` [Elevated errors for multiple models](https://stspg.io/z0c74vfltddb) — 0m

## Identity and evidence

Source record paths refer to the preserved vendor archive. Unconfirmed candidates remain separate.

<a id="ci-b59c3c1d31db38e074111c0b"></a>

- Canonical ID: `ci-b59c3c1d31db38e074111c0b` (1 source records).
  - [anthropic/3vbyqgnswwxq](../../data/2026/W48/anthropic.json); vendor URL: https://stspg.io/ffdq2qfv8frk
- Start time basis: `vendor_reported`.

<a id="ci-935fe1af73dc60214871a211"></a>

- Canonical ID: `ci-935fe1af73dc60214871a211` (1 source records).
  - [cloudflare/00dp7cliyqqt](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/00dp7cliyqqt
- Start time basis: `vendor_reported`.

<a id="ci-ca3cb4cc446ab6f4c07e31ba"></a>

- Canonical ID: `ci-ca3cb4cc446ab6f4c07e31ba` (1 source records).
  - [cloudflare/no721jcnlrbh](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/no721jcnlrbh
- Start time basis: `vendor_reported`.

<a id="ci-69cfe826403e24d20191b709"></a>

- Canonical ID: `ci-69cfe826403e24d20191b709` (1 source records).
  - [openai/01M89RGC3STKK2MT53TXHFMY4H](../../data/2026/W48/openai.json); vendor URL: https://status.openai.com/incidents/01M89RGC3STKK2MT53TXHFMY4H
- Start time basis: `vendor_reported`.

<a id="ci-d2d6b03ca76dc44d7ee8d61a"></a>

- Canonical ID: `ci-d2d6b03ca76dc44d7ee8d61a` (1 source records).
  - [cloudflare/ef6928vi0mic](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/ef6928vi0mic
- Start time basis: `vendor_reported`.

<a id="ci-7770fe3309aa784cef38dcb6"></a>

- Canonical ID: `ci-7770fe3309aa784cef38dcb6` (1 source records).
  - [cloudflare/x5ma22sji8wi](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/x5ma22sji8wi
- Start time basis: `vendor_reported`.

<a id="ci-f5d31ea876bbed30a13975ae"></a>

- Canonical ID: `ci-f5d31ea876bbed30a13975ae` (1 source records).
  - [github/qn8mfv6q5hlx](../../data/2026/W48/github.json); vendor URL: https://stspg.io/5qj9j0p5g4cr
- Start time basis: `vendor_reported`.

<a id="ci-1b831e16179a879196e52429"></a>

- Canonical ID: `ci-1b831e16179a879196e52429` (1 source records).
  - [cloudflare/xiqj67vl5pqm](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/xiqj67vl5pqm
- Start time basis: `vendor_reported`.

<a id="ci-f78ca8dfad9ba99839df429c"></a>

- Canonical ID: `ci-f78ca8dfad9ba99839df429c` (1 source records).
  - [anthropic/yzs0s90d8fm8](../../data/2026/W48/anthropic.json); vendor URL: https://stspg.io/q2ptbwdjx31m
- Start time basis: `vendor_reported`.

<a id="ci-6cff43ccb872c38135c09d7d"></a>

- Canonical ID: `ci-6cff43ccb872c38135c09d7d` (1 source records).
  - [cloudflare/j7ihgms4mvhb](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/j7ihgms4mvhb
- Start time basis: `vendor_reported`.

<a id="ci-5e42d3044a84f1a8f11037f7"></a>

- Canonical ID: `ci-5e42d3044a84f1a8f11037f7` (1 source records).
  - [cloudflare/filussqshtfq](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/filussqshtfq
- Start time basis: `vendor_reported`.

<a id="ci-996350de65ff00e139a7693d"></a>

- Canonical ID: `ci-996350de65ff00e139a7693d` (1 source records).
  - [openai/01M898HVZGXFV2XC4775CG9GF8](../../data/2026/W48/openai.json); vendor URL: https://status.openai.com/incidents/01M898HVZGXFV2XC4775CG9GF8
- Start time basis: `vendor_reported`.

<a id="ci-0b5011be8facc3de712119d4"></a>

- Canonical ID: `ci-0b5011be8facc3de712119d4` (1 source records).
  - [cloudflare/xufkpdtfdglk](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/xufkpdtfdglk
- Start time basis: `vendor_reported`.

<a id="ci-847e5b6869082691a64bf9bc"></a>

- Canonical ID: `ci-847e5b6869082691a64bf9bc` (1 source records).
  - [cloudflare/2quqh864hxdi](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/2quqh864hxdi
- Start time basis: `vendor_reported`.

<a id="ci-13594b0b411a7a70f8b5592f"></a>

- Canonical ID: `ci-13594b0b411a7a70f8b5592f` (1 source records).
  - [cloudflare/k8utv1c3ubf2](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/k8utv1c3ubf2
- Start time basis: `vendor_reported`.

<a id="ci-4a3adff5d58e85b8ff5472fc"></a>

- Canonical ID: `ci-4a3adff5d58e85b8ff5472fc` (1 source records).
  - [cloudflare/27xnfvjy0n6j](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/27xnfvjy0n6j
- Start time basis: `vendor_reported`.

<a id="ci-a995307aeb6b6f3b25a23956"></a>

- Canonical ID: `ci-a995307aeb6b6f3b25a23956` (1 source records).
  - [cloudflare/idlaxmxz4unz](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/idlaxmxz4unz
- Start time basis: `vendor_reported`.

<a id="ci-1d83d57ba3fb29edba09f8e6"></a>

- Canonical ID: `ci-1d83d57ba3fb29edba09f8e6` (1 source records).
  - [anthropic/fbvlx4wx4zx5](../../data/2026/W48/anthropic.json); vendor URL: https://stspg.io/n7769lzz1dvy
- Start time basis: `vendor_reported`.

<a id="ci-d43d31d2ea1e5a5189f91927"></a>

- Canonical ID: `ci-d43d31d2ea1e5a5189f91927` (1 source records).
  - [github/m0wvf9pt3l0l](../../data/2026/W48/github.json); vendor URL: https://stspg.io/ywpzwl4yl621
- Start time basis: `vendor_reported`.

<a id="ci-6242265d06724ea7c19a2535"></a>

- Canonical ID: `ci-6242265d06724ea7c19a2535` (1 source records).
  - [grafana/x69sj7kpdnzp](../../data/2026/W48/grafana.json); vendor URL: https://stspg.io/hmdmbpp6pkpc
- Start time basis: `vendor_reported`.

<a id="ci-93497f3aa3da98481fddd23c"></a>

- Canonical ID: `ci-93497f3aa3da98481fddd23c` (1 source records).
  - [cloudflare/vk87u9j2g6if](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/vk87u9j2g6if
- Start time basis: `vendor_reported`.

<a id="ci-c67e4e6894c94f548f264acd"></a>

- Canonical ID: `ci-c67e4e6894c94f548f264acd` (1 source records).
  - [github/m0wx9qml7yjh](../../data/2026/W48/github.json); vendor URL: https://stspg.io/bk5200jsb13k
- Start time basis: `vendor_reported`.

<a id="ci-b7a8a6a3ab4cd7798dcd70a4"></a>

- Canonical ID: `ci-b7a8a6a3ab4cd7798dcd70a4` (1 source records).
  - [stripe/v59bpmjvwstb](../../data/2026/W48/stripe.json); vendor URL: https://stspg.io/n5d9mz131902
- Start time basis: `vendor_reported`.

<a id="ci-3c4bdb1b71ab4775fe855546"></a>

- Canonical ID: `ci-3c4bdb1b71ab4775fe855546` (1 source records).
  - [anthropic/0x1yvzkfmmxj](../../data/2026/W48/anthropic.json); vendor URL: https://stspg.io/n4l14k7m49zw
- Start time basis: `vendor_reported`.

<a id="ci-04ae44d099e015cb0199d20b"></a>

- Canonical ID: `ci-04ae44d099e015cb0199d20b` (1 source records).
  - [cloudflare/kwqke6nmketa](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/kwqke6nmketa
- Start time basis: `vendor_reported`.

<a id="ci-b2c216f9cdafdf7ab9dd1a63"></a>

- Canonical ID: `ci-b2c216f9cdafdf7ab9dd1a63` (1 source records).
  - [cloudflare/l6xx47tc04v3](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/l6xx47tc04v3
- Start time basis: `vendor_reported`.

<a id="ci-54f88c09192b0e7859d41c6a"></a>

- Canonical ID: `ci-54f88c09192b0e7859d41c6a` (1 source records).
  - [openai/01M84HKHX73RF7HTVZQ2A9GFXP](../../data/2026/W48/openai.json); vendor URL: https://status.openai.com/incidents/01M84HKHX73RF7HTVZQ2A9GFXP
- Start time basis: `vendor_reported`.

<a id="ci-5dcb2b25ce55379d92b15ca9"></a>

- Canonical ID: `ci-5dcb2b25ce55379d92b15ca9` (1 source records).
  - [cloudflare/mkudgr09g9ax](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/mkudgr09g9ax
- Start time basis: `vendor_reported`.

<a id="ci-19d09debfff5924783d936f6"></a>

- Canonical ID: `ci-19d09debfff5924783d936f6` (1 source records).
  - [cloudflare/gi1o8ptw764t](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/gi1o8ptw764t
- Start time basis: `vendor_reported`.

<a id="ci-c284f293de2dd18ae3ad02e9"></a>

- Canonical ID: `ci-c284f293de2dd18ae3ad02e9` (1 source records).
  - [cloudflare/l5uf6ck9jgpb](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/l5uf6ck9jgpb
- Start time basis: `vendor_reported`.

<a id="ci-c0a7fa7435159c6c8a85f7ca"></a>

- Canonical ID: `ci-c0a7fa7435159c6c8a85f7ca` (1 source records).
  - [github/d56dzxzzlw0b](../../data/2026/W48/github.json); vendor URL: https://stspg.io/d5wbprv122kh
- Start time basis: `vendor_reported`.

<a id="ci-50b13eda4ec253504256f775"></a>

- Canonical ID: `ci-50b13eda4ec253504256f775` (1 source records).
  - [cloudflare/pnfv9wfy2q4y](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/pnfv9wfy2q4y
- Start time basis: `vendor_reported`.

<a id="ci-111f63c4994c1895e2f13f58"></a>

- Canonical ID: `ci-111f63c4994c1895e2f13f58` (1 source records).
  - [github/0fj57jwq889s](../../data/2026/W48/github.json); vendor URL: https://stspg.io/16fzv2z31r0q
- Start time basis: `vendor_reported`.

<a id="ci-d27030769a36e56ca4d79b41"></a>

- Canonical ID: `ci-d27030769a36e56ca4d79b41` (1 source records).
  - [cloudflare/nosp2iizzvc7](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/nosp2iizzvc7
- Start time basis: `vendor_reported`.

<a id="ci-468a31165827dc5b91b76134"></a>

- Canonical ID: `ci-468a31165827dc5b91b76134` (1 source records).
  - [cloudflare/lqojvojhdcjv](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/lqojvojhdcjv
- Start time basis: `vendor_reported`.

<a id="ci-a8e1742927cc5a716868643f"></a>

- Canonical ID: `ci-a8e1742927cc5a716868643f` (1 source records).
  - [circleci/shx3q3z0y3g1](../../data/2026/W48/circleci.json); vendor URL: https://stspg.io/lsklslsk9s9h
- Start time basis: `vendor_reported`.

<a id="ci-af878c237722f7f4c010fe79"></a>

- Canonical ID: `ci-af878c237722f7f4c010fe79` (1 source records).
  - [cloudflare/qlwszxx4667e](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/qlwszxx4667e
- Start time basis: `vendor_reported`.

<a id="ci-ddc3beb29ac9e97680a4d69e"></a>

- Canonical ID: `ci-ddc3beb29ac9e97680a4d69e` (1 source records).
  - [cloudflare/955xa7dtx0ca](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/955xa7dtx0ca
- Start time basis: `vendor_reported`.

<a id="ci-eb57701695345214ffab19ed"></a>

- Canonical ID: `ci-eb57701695345214ffab19ed` (1 source records).
  - [circleci/v6cg1xq1wtq1](../../data/2026/W48/circleci.json); vendor URL: https://stspg.io/x01wmr3nq5ft
- Start time basis: `vendor_reported`.

<a id="ci-71bb5c755ebb237f09594adf"></a>

- Canonical ID: `ci-71bb5c755ebb237f09594adf` (1 source records).
  - [github/189rrqcfhc75](../../data/2026/W48/github.json); vendor URL: https://stspg.io/djn1brd9cmzj
- Start time basis: `vendor_reported`.

<a id="ci-634b031e3ca2945ea0110b8c"></a>

- Canonical ID: `ci-634b031e3ca2945ea0110b8c` (1 source records).
  - [cloudflare/6crqy1zulybd](../../data/2026/W48/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/6crqy1zulybd
- Start time basis: `vendor_reported`.

<a id="ci-46258e7f50f93a801457c52c"></a>

- Canonical ID: `ci-46258e7f50f93a801457c52c` (1 source records).
  - [anthropic/yl30wkjblcm6](../../data/2026/W48/anthropic.json); vendor URL: https://stspg.io/z0c74vfltddb
- Start time basis: `vendor_reported`.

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
| slack | ok | 24 | 0 |
| stripe | ok | 50 | 0 |
| yandexcloud | FETCH FAILED: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403 | 0 | 0 |
