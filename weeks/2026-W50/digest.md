# Week 2026-W50

2026-12-07 to 2026-12-13 (UTC). Generated 2026-12-20 11:17.

47 canonical incidents, 18 above threshold.

47 source records (122 saved revisions) → 47 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 51 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 51 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## Above threshold

| # | Vendor | Incident | Started (UTC) | Duration | Impact | Components | Score |
|---|--------|----------|---------------|----------|--------|------------|-------|
| 1 | slack | [Hybrid Post-Quantum Encryption Updates](https://slack-status.com/2026-12/fba5a1806dc01de1) | 2026-12-08 22:21 | 8d 20h 59m | unknown | Connectivity | 15335 = 12779 × 1 × 1.2 |
| 2 | cloudflare | [Increased HTTP Errors in a few locations in the Middle East and Africa](https://www.cloudflarestatus.com/incidents/fcxza02y1yhq) | 2026-12-10 14:57 | 10h 8m | minor | Abidjan, Côte d’Ivoire - (ABJ), Beirut, Lebanon - (BEY), Lagos, Nigeria - (LOS), Luanda, Angola - (LAD) | 4378 = 608 × 4 × 1.8 |
| 3 | digitalocean | [AMS3 Network Connectivity](https://stspg.io/yzqznjf8kv5b) | 2026-12-10 09:21 | 6h 35m | minor | AMS3, AMS3, AMS3, AMS3, AMS3, AMS3, Amsterdam | 2212 = 395 × 7 × 0.8 |
| 4 | openai | [Elevated error rates in ChatGPT, Codex](https://status.openai.com/incidents/01M9RNR3B60NGC52DM88NQ673R) | 2026-12-13 21:43 | 19h 44m | minor | — | 1776 = 1184 × 1 × 1.5 |
| 5 | openai | [Elevated errors with ChatGPT conversations](https://status.openai.com/incidents/01M9771AXPCZWVY3RR7NRE11N6) | 2026-12-07 02:58 | 14h 34m | minor | — | 1311 = 874 × 1 × 1.5 |
| 6 | cloudflare | [Unable to Change CNI Configuration](https://www.cloudflarestatus.com/incidents/nmqedpx9x5rc) | 2026-12-08 18:14 | 5h 53m | minor | Cloud Network Interconnect (CNI) | 635 = 353 × 1 × 1.8 |
| 7 | cloudflare | [SSL Certificate Provisioning Delays](https://www.cloudflarestatus.com/incidents/xgmf2gi54roi) | 2026-12-10 11:53 | 4h 40m | minor | — | 504 = 280 × 1 × 1.8 |
| 8 | cloudflare | [Temporary Audit logs ingestion issues](https://www.cloudflarestatus.com/incidents/1nr1elmmgf2x) | 2026-12-09 14:10 | 4h 35m | minor | Audit Logs | 495 = 275 × 1 × 1.8 |
| 9 | cloudflare | [Increased HTTP Errors from Los Angeles, USA](https://www.cloudflarestatus.com/incidents/t434k4xonhkg) | 2026-12-09 12:12 | 2h 0m | minor | Los Angeles, United States - (LAX), Network | 432 = 120 × 2 × 1.8 |
| 10 | anthropic | [Elevated errors for multiple models](https://stspg.io/cqvbn61lxbwh) | 2026-12-07 07:30 | 51m | critical | Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai | 306 = 51 × 4 × 1.5 |
| 11 | stripe | [Elevated PromptPay errors](https://stspg.io/tdvs7ywxdsky) | 2026-12-08 05:24 | 4h 2m | none | Acquirers and payment methods | 290 = 242 × 1 × 1.2 |
| 12 | anthropic | [Elevated errors for Claude Fable 5.2, Claude Mythos 5.2 and Claude Opus 5.5 fast mode](https://stspg.io/pdz23zjf7lbg) | 2026-12-11 00:49 | 27m | major | Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai | 162 = 27 × 4 × 1.5 |
| 13 | github | [Disruption with GitHub Actions](https://stspg.io/cnznxb68y8n8) | 2026-12-07 19:29 | 40m | critical | Actions, Pages | 120 = 40 × 2 × 1.5 |
| 14 | grafana | [PostgreSQL Datasources Failing](https://stspg.io/007ykps5jv08) | 2026-12-08 20:15 | 1h 29m | major | Integrations | 89 = 89 × 1 × 1.0 |
| 15 | github | [Disruption with some GitHub services](https://stspg.io/63dlnl09zxzw) | 2026-12-10 17:16 | 15m | critical | Actions, Issues, Pull Requests | 68 = 15 × 3 × 1.5 |
| 16 | grafana | [Grafana Cloud Logs: query failures in prod-us-central-5](https://stspg.io/d07s453vnc5b) | 2026-12-11 10:07 | 1h 5m | critical | GCP US Central - prod-us-central-5 | 65 = 65 × 1 × 1.0 |
| 17 | grafana | [Metrics read path outage affecting cortex-dedicated-14](https://stspg.io/4nstywvyqhcw) | 2026-12-10 20:47 | 27m | major | GCP US Central - prod-us-central-5: Querying | 27 = 27 × 1 × 1.0 |
| 18 | grafana | [Grafana Cloud Logs: Degraded Reads and Writes](https://stspg.io/831mqct4bkjx) | 2026-12-07 22:37 | 4m | major | AWS Japan - prod-ap-northeast-0 | 4 = 4 × 1 × 1.0 |

Score is duration in minutes, times component count, times vendor weight.

## Timelines

### 1. slack — Hybrid Post-Quantum Encryption Updates

- URL: https://slack-status.com/2026-12/fba5a1806dc01de1
- Started: 2026-12-08 22:21 UTC
- Resolved: 2026-12-17 19:20 UTC
- Duration: 8d 20h 59m
- Impact: unknown, status: resolved
- Components: Connectivity
- Canonical incident: [ci-ff8870551d70220748f2b12b](#ci-ff8870551d70220748f2b12b)

- `2026-12-08 22:21` **unknown** — Slack is updating how connections are encrypted, using hybrid post-quantum encryption to protect your data against future threats. The rollout will be gradual and starts Wednesday December 9th 2026. It will happen in phases over the course of the next two weeks and we will be posting updates here throughout. Reach out to our support team for any further questions. What you might see if something needs updating Slack not loading or connecting Issues that come and go while the rollout is in progress No action is required for most customers, but here are a few things worth confirming ahead of the change. If any of these apply to you, updating may help avoid disruption: You allowlist Slack by IP addressWe recommend allowlisting by domain instead: https://my.slack.com/help/urls or allowlisting the AWS ranges outlined here https://docs.aws.amazon.com/vpc/latest/userguide/aws-ip-ranges.html A corporate proxy or security gateway inspects traffic between your people and Slack You run older older TLS libraries that only use SHA-1
- `2026-12-09 17:25` **unknown** — We have started rolling out our updates. For any additional questions reach out to our support team. We anticipate that most customers will not see any impact. We will be posting meaningful updates here throughout.
- `2026-12-11 12:46` **unknown** — We're continuing our phased rollout and have now reached the Asia-Pacific region, with the latest change applied at 11:12 UTC on December 11, 2026. Service health remains stable. Some Windows users may see a short delay or a "can't open this location" prompt when opening Slack links from other desktop apps. Access isn't blocked, and we're assessing options to remove the delay. From December 8 until 21:18 UTC on December 10, some desktop users had trouble loading file content, such as video previews. We resolved this issue at 21:18 UTC on December 10. We'll be back with another update once we have news to share.
- `2026-12-11 15:29` **unknown** — We've now applied this phase of the rollout to all planned regions, completing the final region at 13:03 UTC on December 11. Service health remains stable. We're pausing further changes to monitor, and the next phase is planned to begin on December 14 at 17:00 UTC. Some customers may still see brief delays connecting to Slack. We'll provide an update when the next phase begins on December 14 at 17:00 UTC, or sooner if additional information becomes available.
- `2026-12-14 23:31` **unknown** — The next phase of rollout has commenced. As we closely monitor the environment some users may have experienced slower responses in the Asia-Pacific or EMEA regions intermittently for a total of 12 minutes between December 12 and December 14. We are managing capacity to keep the service health stable, and have not seen slow response times return. We'll provide an update when the next phase begins on December 15, or sooner if additional information becomes available.
- `2026-12-15 22:47` **unknown** — Our phased rollout continues. The final phase began on December 15 and has reached regions in Africa and Europe. We applied the latest change at 20:05 UTC and began the South America region at 21:58 UTC. Some users in Asia-Pacific may have seen slower responses for up to 8 minutes around 00:00 UTC on December 15. We've added capacity in affected regions and continue to monitor service health. We'll provide an update once the final rollout is complete or if additional information becomes available.
- `2026-12-17 02:18` **unknown** — Our encryption upgrade is now complete, and Slack is working as expected across every region, including Asia-Pacific. Users in Asia-Pacific haven't had any more slow responses since we added capacity. We'll keep monitoring and share a final update once we're confident everything is stable.
- `2026-12-17 19:20` **unknown** — We've finished our encryption updates across all regions, and Slack is working as expected. Some users in Asia-Pacific may have seen brief delays when Slack opened a new connection, and we resolved this by spreading connections more evenly across our systems. If you're still having trouble connecting, ask your network administrator to make sure your network settings support Slack's latest connection updates. Thanks for your patience while we sorted this out.

### 2. cloudflare — Increased HTTP Errors in a few locations in the Middle East and Africa

- URL: https://www.cloudflarestatus.com/incidents/fcxza02y1yhq
- Started: 2026-12-10 14:57 UTC
- Resolved: 2026-12-11 01:06 UTC
- Duration: 10h 8m
- Impact: minor, status: resolved
- Components: Abidjan, Côte d’Ivoire - (ABJ), Beirut, Lebanon - (BEY), Lagos, Nigeria - (LOS), Luanda, Angola - (LAD)
- Canonical incident: [ci-e0b7796cd5136374b8aaefe5](#ci-e0b7796cd5136374b8aaefe5)

- `2026-12-10 14:57` **identified** — Cloudflare identified an issue that caused an increased level of HTTP errors in Beirut, Lebanon (BEY), Luanda, Angola (LAD), and Lagos, Nigeria (LOS) between 14:13 and 15:40 UTC on December 10, 2026. During this time, customers may have experienced HTTP errors.
- `2026-12-10 16:48` **identified** — We are continuing to work on a fix for the issue.
- `2026-12-10 21:49` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-12-11 01:06` **resolved** — This incident has been resolved.

### 3. digitalocean — AMS3 Network Connectivity

- URL: https://stspg.io/yzqznjf8kv5b
- Started: 2026-12-10 09:21 UTC
- Resolved: 2026-12-10 15:57 UTC
- Duration: 6h 35m
- Impact: minor, status: resolved
- Components: AMS3, AMS3, AMS3, AMS3, AMS3, AMS3, Amsterdam
- Canonical incident: [ci-cc76cee5935558aabf6b0a7d](#ci-cc76cee5935558aabf6b0a7d)

- `2026-12-10 09:21` **investigating** — As of 07:35 UTC, our Engineering team is investigating reports of networking connectivity issues in our AMS3 regions. Users may have experienced packet loss/latency, timeouts, and related issues with Droplet-based services in these region, including Droplets, Managed Kubernetes, and Managed Database. We will share an update once we have further information.
- `2026-12-10 10:19` **identified** — Our Engineering team has identified contributing factors affecting the network connectivity of Droplets, Managed Kubernetes, Managed Databases, DNS, and Load Balancers in the AMS3 region. The team is actively working to implement a fix. During this time, customers may continue to experience service unavailability, packet loss, and connectivity issues affecting their Droplets, DNS services, and load-balanced applications. We will share another update as soon as more information becomes available.
- `2026-12-10 10:45` **monitoring** — Our Engineering team has implemented mitigations for the connectivity issues affecting Droplets, DNS, and Load Balancer in the AMS3 region. Customers should now be able to access their virtual machines, experience normal DNS resolution, and reach load-balanced applications. We are currently monitoring the situation to ensure that the service has returned to normal operation and remains stable. We appreciate your patience and will provide an update once the issue is fully confirmed as resolved.
- `2026-12-10 12:13` **identified** — Our Engineering team has identified contributing factors affecting the network connectivity degradation in AMS3 and is actively working on a fix. Following our earlier mitigation, we have observed further impact. At this time, users with Droplets, Managed Kubernetes, App Platform, Load Balancers, VPC Networking, Managed Databases, and Block Storage Volumes in the AMS3 region may continue to experience packet loss, increased latency, and timeouts. We have also received customer reports of failures connecting to Managed Databases over VPC, extending the known impact beyond NAT Gateways. We will share another update as soon as more information becomes available.
- `2026-12-10 14:23` **monitoring** — Our Engineering team has mitigated the network connectivity degradation in AMS3 and is monitoring the situation. At this time, customers using Droplets, Managed Kubernetes, App Platform, Load Balancers, VPC Networking, Managed Databases, and Block Storage Volumes in AMS3 should no longer experience packet loss, increased latency, or timeouts. We will post an update once the issue is fully resolved.
- `2026-12-10 15:57` **resolved** — As of approximately 14:05 UTC on December 10, 2026, network connectivity in the AMS3 region has returned to normal operation. From approximately 07:35 UTC to 14:05 UTC, customers with Droplets, Managed Kubernetes, App Platform, Load Balancers, VPC Networking, Managed Databases, and Block Storage Volumes in AMS3 may have experienced packet loss, increased latency, and connection timeouts, including failures connecting to Managed Databases over VPC. Our Engineering team has confirmed that services are operating normally and have been stable since mitigation. If you continue to experience unexpected behavior, please open a support ticket so our team can investigate further.

### 4. openai — Elevated error rates in ChatGPT, Codex

- URL: https://status.openai.com/incidents/01M9RNR3B60NGC52DM88NQ673R
- Started: 2026-12-13 21:43 UTC
- Resolved: 2026-12-14 17:27 UTC
- Duration: 19h 44m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-fd8e6e98bcba97a6baa936ba](#ci-fd8e6e98bcba97a6baa936ba)

- `2026-12-13 21:43` **identified** — We have identified that users are experiencing elevated errors for the impacted services. We are working on implementing a mitigation.
- `2026-12-13 21:56` **monitoring** — We’ve applied a mitigation and are monitoring the affected services to confirm recovery.
- `2026-12-14 14:19` **identified** — We have identified that users are experiencing elevated errors for the impacted services. We are working on implementing a mitigation.
- `2026-12-14 14:27` **monitoring** — We’ve applied a mitigation and are monitoring the affected services to confirm recovery.
- `2026-12-14 17:27` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 5. openai — Elevated errors with ChatGPT conversations

- URL: https://status.openai.com/incidents/01M9771AXPCZWVY3RR7NRE11N6
- Started: 2026-12-07 02:58 UTC
- Resolved: 2026-12-07 17:33 UTC
- Duration: 14h 34m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-03931ad072241f3eacf2acc4](#ci-03931ad072241f3eacf2acc4)

- `2026-12-07 02:58` **identified** — We have identified that users are experiencing elevated errors for the impacted services. We are working on implementing a mitigation.
- `2026-12-07 03:01` **monitoring** — We’ve applied a mitigation and are monitoring the affected services to confirm recovery.
- `2026-12-07 17:33` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 6. cloudflare — Unable to Change CNI Configuration

- URL: https://www.cloudflarestatus.com/incidents/nmqedpx9x5rc
- Started: 2026-12-08 18:14 UTC
- Resolved: 2026-12-09 00:07 UTC
- Duration: 5h 53m
- Impact: minor, status: resolved
- Components: Cloud Network Interconnect (CNI)
- Canonical incident: [ci-36efc4b2db0e91e658baf324](#ci-36efc4b2db0e91e658baf324)

- `2026-12-08 18:14` **investigating** — Cloudflare is aware of, and investigating an issue with CNI configurations. Existing CNIs are unaffected but modifications are failing.
- `2026-12-08 18:16` **identified** — The issue has been identified and a fix is being implemented.
- `2026-12-08 19:54` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-12-09 00:07` **resolved** — This incident has been resolved.

### 7. cloudflare — SSL Certificate Provisioning Delays

- URL: https://www.cloudflarestatus.com/incidents/xgmf2gi54roi
- Started: 2026-12-10 11:53 UTC
- Resolved: 2026-12-10 16:33 UTC
- Duration: 4h 40m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-78c4133e9344809728991d19](#ci-78c4133e9344809728991d19)

- `2026-12-10 11:53` **investigating** — Cloudflare is investigating delays in provisioning SSL certificates specific to Google. New SSL certificate provisioning is taking up to 120 minutes. SSL certificates already in production remain unaffected and are operating normally.
- `2026-12-10 12:42` **identified** — The issue has been identified and a fix is being implemented.
- `2026-12-10 16:33` **resolved** — This incident has been resolved.

### 8. cloudflare — Temporary Audit logs ingestion issues

- URL: https://www.cloudflarestatus.com/incidents/1nr1elmmgf2x
- Started: 2026-12-09 14:10 UTC
- Resolved: 2026-12-09 18:45 UTC
- Duration: 4h 35m
- Impact: minor, status: resolved
- Components: Audit Logs
- Canonical incident: [ci-5bca98154a4914dccb49770c](#ci-5bca98154a4914dccb49770c)

- `2026-12-09 21:58` **resolved** — Cloudflare experienced temporary ingestion issues for our Audit Logs v1 product between 14:10 to 18:45UTC on 9th December 2026. Ingestion is now restored, logs not ingested during the affected period will be backfilled.

### 9. cloudflare — Increased HTTP Errors from Los Angeles, USA

- URL: https://www.cloudflarestatus.com/incidents/t434k4xonhkg
- Started: 2026-12-09 12:12 UTC
- Resolved: 2026-12-09 14:12 UTC
- Duration: 2h 0m
- Impact: minor, status: resolved
- Components: Los Angeles, United States - (LAX), Network
- Canonical incident: [ci-82fba6ad4fe75387418c9fb7](#ci-82fba6ad4fe75387418c9fb7)

- `2026-12-09 14:44` **resolved** — Cloudflare is aware of and has resolved an increased level of HTTP errors originating from our Los Angeles, USA (LAX) datacenter. This occurred between 12:12 and 14:12 UTC.

### 10. anthropic — Elevated errors for multiple models

- URL: https://stspg.io/cqvbn61lxbwh
- Started: 2026-12-07 07:30 UTC
- Resolved: 2026-12-07 08:21 UTC
- Duration: 51m
- Impact: critical, status: resolved
- Components: Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai
- Canonical incident: [ci-db6477a21753da7942350873](#ci-db6477a21753da7942350873)

- `2026-12-07 07:30` **investigating** — We are currently investigating this issue.
- `2026-12-07 08:03` **identified** — We have identified the cause of elevated errors on requests to multiple Claude models, most models have recovered. We will provide an update as soon as possible.
- `2026-12-07 08:21` **resolved** — The issue affecting claude.ai, the Claude API, Claude Code, and Claude Cowork has been resolved. Impact occurred from 23:16 PT on December 6 / 07:16 UTC on December 7 to 00:09 PT / 08:09 UTC on December 7.

### 11. stripe — Elevated PromptPay errors

- URL: https://stspg.io/tdvs7ywxdsky
- Started: 2026-12-08 05:24 UTC
- Resolved: 2026-12-08 09:27 UTC
- Duration: 4h 2m
- Impact: none, status: resolved
- Components: Acquirers and payment methods
- Canonical incident: [ci-880e3d79b76af128a02ac140](#ci-880e3d79b76af128a02ac140)

- `2026-12-08 05:24` **investigating** — As of 01:50 UTC on December 8, we’ve seen elevated errors on PromptPay payments. We’re continuing to investigate.
- `2026-12-08 07:43` **identified** — Our upstream processing partner has confirmed an issue affecting PromptPay payments and is working on a fix. We’ll share further updates here as they become available.
- `2026-12-08 09:27` **resolved** — From 01:55 to 08:10 UTC on December 8th, we saw PromptPay payments through one processing partner expire instead of completing. This issue was external to Stripe and is now resolved.

### 12. anthropic — Elevated errors for Claude Fable 5.2, Claude Mythos 5.2 and Claude Opus 5.5 fast mode

- URL: https://stspg.io/pdz23zjf7lbg
- Started: 2026-12-11 00:49 UTC
- Resolved: 2026-12-11 01:17 UTC
- Duration: 27m
- Impact: major, status: resolved
- Components: Claude API (api.anthropic.com), Claude Code, Claude Cowork, claude.ai
- Canonical incident: [ci-5058c0e2e51fcbb4500604cf](#ci-5058c0e2e51fcbb4500604cf)

- `2026-12-11 00:49` **investigating** — We are investigating elevated errors on requests to Claude Fable 5.2 and Claude Mythos 5.2, and to Claude Opus 5.5 in fast mode. We will provide an update as soon as possible.
- `2026-12-11 00:52` **monitoring** — A fix has been deployed for Claude Mythos 5.2 and Claude Fable 5.2 and we are monitoring for recovery.
- `2026-12-11 01:17` **resolved** — The issue affecting Claude Mythos 5.2 and Claude Fable 5.2 has been resolved. Impact occurred from December 10 4:26pm PT / December 11 00:26 UTC to December 10 4:48pm PT / December 11 00:48 UTC.

### 13. github — Disruption with GitHub Actions

- URL: https://stspg.io/cnznxb68y8n8
- Started: 2026-12-07 19:29 UTC
- Resolved: 2026-12-07 20:09 UTC
- Duration: 40m
- Impact: critical, status: resolved
- Components: Actions, Pages
- Canonical incident: [ci-40f8f9856b27223b1ef37d80](#ci-40f8f9856b27223b1ef37d80)

- `2026-12-07 19:29` **investigating** — We are investigating reports of degraded availability for Actions
- `2026-12-07 19:32` **investigating** — We are investigating an issue affecting GitHub Actions on GitHub.com. Users may experience failures or delays when queueing and running workflows. We are actively working to resolve the issue and will provide an update as soon as more information is available.
- `2026-12-07 19:33` **investigating** — Pages is experiencing degraded performance. We are continuing to investigate.
- `2026-12-07 19:42` **investigating** — We have applied mitigations for the GitHub Actions and GitHub Pages disruption on GitHub.com and are observing recovery. Users may still see delays while we work through the remaining backlog. We will share another update as recovery progresses.
- `2026-12-07 19:56` **monitoring** — The degradation affecting Actions and Pages has been mitigated. We are monitoring to ensure stability.
- `2026-12-07 19:58` **monitoring** — The issue affecting GitHub Actions and GitHub Pages on GitHub.com has been mitigated, and services have returned to normal operation. We are continuing to monitor to confirm stability before resolving the incident.
- `2026-12-07 20:09` **resolved** — On December 7, 2026, from 19:11 to 19:59 UTC, GitHub Actions and GitHub Pages experienced degraded performance on github.com. Most new Actions workflow runs could not be queued until 19:33 UTC. Between 19:11 and 19:55 UTC, 13.82% of recorded workflow runs were delayed and 0.06% failed with infrastructure errors. GitHub Pages deployment volume fell by about 96% between 19:12 and 19:33 UTC, but existing sites remained available. <br /><br />A database routing component that Actions uses to create workflow runs stalled and left database transactions open. Each new workflow run writes to more than one database partition. As a result, a brief lock on one partition caused database connections across all partitions to fill up. Automatic retries kept those connections in use after the original problem cleared. We restored service by temporarily slowing the processing of incoming workflow events, then gradually increasing the rate as the backlog cleared. We’ve since shortened database transaction timeouts and changed how Actions handles failed writes to reduce load during similar disruptions.

### 14. grafana — PostgreSQL Datasources Failing

- URL: https://stspg.io/007ykps5jv08
- Started: 2026-12-08 20:15 UTC
- Resolved: 2026-12-08 21:44 UTC
- Duration: 1h 29m
- Impact: major, status: resolved
- Components: Integrations
- Canonical incident: [ci-58bdff61361c59e1ec905d7f](#ci-58bdff61361c59e1ec905d7f)

- `2026-12-08 20:15` **investigating** — We are currently investigating an issue which is causing the PostgreSQL datasource to fail with an sslkey error. We will provide an update as we have more to share. Next update by 21:15 UTC
- `2026-12-08 20:56` **monitoring** — We are in the process of rolling out a fix for this issue. Next update by: 22:15 UTC
- `2026-12-08 21:11` **monitoring** — The fix has been rolled out, and we observe no additional errors. We will continue to monitor.
- `2026-12-08 21:44` **resolved** — Postgres data sources failed with 'unable to read sslkey' errors. The fix was successfully rolled out, and we have not seen any additional errors. This incident is resolved.

### 15. github — Disruption with some GitHub services

- URL: https://stspg.io/63dlnl09zxzw
- Started: 2026-12-10 17:16 UTC
- Resolved: 2026-12-10 17:32 UTC
- Duration: 15m
- Impact: critical, status: resolved
- Components: Actions, Issues, Pull Requests
- Canonical incident: [ci-f6cdafc1c8ae59a99835b9e0](#ci-f6cdafc1c8ae59a99835b9e0)

- `2026-12-10 17:16` **investigating** — We are investigating reports of impacted performance for some GitHub services.
- `2026-12-10 17:19` **investigating** — Pull Requests is experiencing degraded availability. We are continuing to investigate.
- `2026-12-10 17:20` **investigating** — Issues is experiencing degraded availability. We are continuing to investigate.
- `2026-12-10 17:23` **investigating** — Actions is experiencing degraded performance. We are continuing to investigate.
- `2026-12-10 17:26` **investigating** — Issues is experiencing degraded performance. We are continuing to investigate.
- `2026-12-10 17:28` **monitoring** — The degradation affecting Actions, Issues and Pull Requests has been mitigated. We are monitoring to ensure stability.
- `2026-12-10 17:31` **monitoring** — A database failover resolved the issue, the issue is resolved. The RCA will contain more details.
- `2026-12-10 17:32` **resolved** — On December 10, 2026, between 17:04 and 17:17 UTC, some requests to GitHub.com and the GitHub API failed. During this time, nearly all attempts to submit pull request reviews and comments on GitHub.com failed, and about half of Git LFS API requests and OAuth token requests failed. 5.8% of pull request API requests, 4.3% of GitHub Actions API requests and 0.2% of Issues requests returned errors. Overall, 1.7% of requests to GitHub.com returned errors. Git operations were not affected.<br /><br />An update to tools on our database servers was redeployed several times in a short period. Because of a specific difference in how our database servers in one cloud region are configured, each redeploy of a tools package briefly slowed their operating system disks. On one database cluster in this region, each slowdown caused the proxy that manages its database connections to back up. At the same time, that proxy was handling many more new connections than usual. An internal service that provides Copilot settings had lost access to its cache and slowed down, so requests to GitHub.com that call it hit our request timeout, which restarts the worker process handling the request. As those processes came back, they reconnected to our databases, and a routine deployment rolling out at the same time added more connections. The proxy backed up three times within five minutes. It recovered the first two times but not the third. We mitigated the incident by failing over that database cluster at 17:17 UTC.<br /><br />We are fixing how tools are deployed to our database servers so that repeated deployments no longer slow their disks, and we are investigating why the Copilot settings service lost access to its cache. We are also reviewing how deployments and autoscaling add new database connections while our systems are recovering from an incident like this one.

### 16. grafana — Grafana Cloud Logs: query failures in prod-us-central-5

- URL: https://stspg.io/d07s453vnc5b
- Started: 2026-12-11 10:07 UTC
- Resolved: 2026-12-11 11:12 UTC
- Duration: 1h 5m
- Impact: critical, status: resolved
- Components: GCP US Central - prod-us-central-5
- Canonical incident: [ci-edf6ac636ae7d411c5d730f3](#ci-edf6ac636ae7d411c5d730f3)

- `2026-12-11 10:07` **investigating** — Starting at approximately 09:41 GMT, some Grafana Cloud Logs customers in the prod-us-central-5 region are experiencing failures when querying their logs. Most queries to affected stacks are failing or returning errors. Our engineers are actively investigating and working to restore service. We'll post another update as soon as we have more information.
- `2026-12-11 10:31` **monitoring** — Service has recovered. Between approximately 09:41 and 09:53 GMT, Grafana Cloud Logs customers in the prod-us-central-5 region experienced failures when querying their logs. Queries have been succeeding normally since 09:53 GMT, and we are continuing to monitor to confirm that service remains stable. Our engineers are now working to identify the root cause. We will post a final update once the incident is resolved.
- `2026-12-11 11:12` **resolved** — This incident has been resolved. Between approximately 09:41 and 09:53 GMT, Grafana Cloud Logs customers in the prod-us-central-5 region experienced failures when querying their logs. Log queries have been operating normally since 09:53 GMT. The issue was caused by a resource-intensive query pattern that led to memory exhaustion in a component of the log query path, which caused queries to fail for other customers in the region. Service recovered once those queries stopped. We are working on changes to reduce the memory used by this type of query and to add further protections against recurrence. We apologise for the disruption.

### 17. grafana — Metrics read path outage affecting cortex-dedicated-14

- URL: https://stspg.io/4nstywvyqhcw
- Started: 2026-12-10 20:47 UTC
- Resolved: 2026-12-10 21:14 UTC
- Duration: 27m
- Impact: major, status: resolved
- Components: GCP US Central - prod-us-central-5: Querying
- Canonical incident: [ci-93f9bff0fe19c82f7cadfcb3](#ci-93f9bff0fe19c82f7cadfcb3)

- `2026-12-10 20:47` **investigating** — We are currently investigating this issue.
- `2026-12-10 21:14` **resolved** — This incident has been resolved.

### 18. grafana — Grafana Cloud Logs: Degraded Reads and Writes

- URL: https://stspg.io/831mqct4bkjx
- Started: 2026-12-07 22:37 UTC
- Resolved: 2026-12-07 22:42 UTC
- Duration: 4m
- Impact: major, status: resolved
- Components: AWS Japan - prod-ap-northeast-0
- Canonical incident: [ci-2b3d6468e63f058036a528e0](#ci-2b3d6468e63f058036a528e0)

- `2026-12-07 22:37` **investigating** — We are currently investigating an incident impacting some customers who use IP-based access restrictions. Impacted users may see failed log queries and ingestion. We will share more information as it becomes available. Next update by 21:40 UTC
- `2026-12-07 22:42` **resolved** — This incident is resolved. It occurred between 12:00-22:30 UTC. During this period only customers using “IP range-based access control for access policies” were impacted. Those impacted saw complete write failures.

## Below threshold (29)

- `cloudflare` [Increased Errors for Durable Objects and Downstream Services in Paris datacenter](https://www.cloudflarestatus.com/incidents/iobqz9kw2ahz) — 21m
- `grafana` [Grafana Cloud: AWS IoT SiteWise data source queries failing](https://stspg.io/3rs00n75072h) — 1h 46m
- `cloudflare` [Cloudflare Network Interconnect Performance Issues](https://www.cloudflarestatus.com/incidents/sx0zydi694sa) — 1h 53m
- `openai` [Elevated errors with Codex and ChatGPT conversations](https://status.openai.com/incidents/01M9HNXJMJS7GX6CTBV93TCCWH) — 1h 55m
- `stripe` [Elevated MobilePay errors](https://stspg.io/n76mnqd65zk7) — 1h 8m
- `github` [Incident with Webhooks](https://stspg.io/33nzwkgs8tkx) — 1h 47m
- `cloudflare` [Delayed Domain Registration](https://www.cloudflarestatus.com/incidents/elh0a0nqx1s3) — 1h 26m
- `cloudflare` [Stream Subscription Update Issue](https://www.cloudflarestatus.com/incidents/bo4qdywxb4v1) — 40m
- `cloudflare` [Cloudflare Dashboard issues in EU region](https://www.cloudflarestatus.com/incidents/g80h2zlfznd0) — 1h 18m
- `cloudflare` [Increased HTTP Errors in Oran, Algeria](https://www.cloudflarestatus.com/incidents/4x5x2l0xduu8) — 1h 12m
- `cloudflare` [Increased HTTP Errors from Karachi, Pakistan](https://www.cloudflarestatus.com/incidents/b5j7tkb3urz5) — 29m
- `openai` [Elevated errors with ChatGPT web and Codex Web](https://status.openai.com/incidents/01M9FMQASSJSZ0Q3SJ4NW2ZMPN) — 1h 8m
- `cloudflare` [Elevated latency and 5xx errors in Auckland](https://www.cloudflarestatus.com/incidents/s2g82n3biqra) — 27m
- `github` [Incident with Copilot](https://stspg.io/1c77lncpsvrs) — 58m
- `anthropic` [Some users unable to make purchases in the Claude iOS app](https://stspg.io/w8qh6bxhn3vr) — 54m
- `cloudflare` [Temporary disruption in logpush delivery](https://www.cloudflarestatus.com/incidents/q0xt1rlnok88) — 40m
- `grafana` [Degraded ingestion performance on Azure US Central (us-central-7)](https://stspg.io/v8822wqjwgn8) — 1h 7m
- `cloudflare` [Access Configuration Update Delays](https://www.cloudflarestatus.com/incidents/uyxfli4eltgp) — 36m
- `grafana` [Synthetic Monitoring – checks using secrets failing (AWS US East, VA)](https://stspg.io/k4jf9d57r3dm) — 32m
- `openai` [Elevated errors with ChatGPT conversations on Business, Education and Team plans, and Work](https://status.openai.com/incidents/01M9JGQ2Q4W0YCBJ9Y7MK83G1A) — 42m
- `cloudflare` [Increased errors with Cloudflare Workers and Pages Uploads](https://www.cloudflarestatus.com/incidents/snoxwzsrkfqo) — 16m
- `cloudflare` [Degraded R2 download performance in Western North America](https://www.cloudflarestatus.com/incidents/wwzyc199f9ae) — 27m
- `circleci` [Some ARM Gen2 Docker jobs delayed](https://stspg.io/dqm2d0b36rqj) — 31m
- `cloudflare` [Elevated R2 error rates in Eastern North America region](https://www.cloudflarestatus.com/incidents/j1mkfnyzehvm) — 15m
- `cloudflare` [Consumer WARP Errors](https://www.cloudflarestatus.com/incidents/rrefzjyk20ah) — 9m
- `cloudflare` [Network Performance Issues in Paris, France](https://www.cloudflarestatus.com/incidents/21nr44vfl9we) — 4m
- `openai` [Elevated errors with ChatGPT conversations](https://status.openai.com/incidents/01M9A77Y1ESXC8R0B0SV7Q3M8F) — 4m
- `slack` [Audit log events delayed in the Audit Logs UI and API](https://slack-status.com/2026-12/bfe04fba28e0254d) — 0m
- `github` [Incident with Multiple GitHub Services](https://stspg.io/hq5y3z9g58bs) — 0m

## Identity and evidence

Source record paths refer to the preserved vendor archive. Unconfirmed candidates remain separate.

<a id="ci-ff8870551d70220748f2b12b"></a>

- Canonical ID: `ci-ff8870551d70220748f2b12b` (1 source records).
  - [slack/1584](../../data/2026/W50/slack.json); vendor URL: https://slack-status.com/2026-12/fba5a1806dc01de1
- Start time basis: `vendor_reported`.

<a id="ci-e0b7796cd5136374b8aaefe5"></a>

- Canonical ID: `ci-e0b7796cd5136374b8aaefe5` (1 source records).
  - [cloudflare/fcxza02y1yhq](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/fcxza02y1yhq
- Start time basis: `vendor_reported`.

<a id="ci-cc76cee5935558aabf6b0a7d"></a>

- Canonical ID: `ci-cc76cee5935558aabf6b0a7d` (1 source records).
  - [digitalocean/35b72d67n9qw](../../data/2026/W50/digitalocean.json); vendor URL: https://stspg.io/yzqznjf8kv5b
- Start time basis: `vendor_reported`.

<a id="ci-fd8e6e98bcba97a6baa936ba"></a>

- Canonical ID: `ci-fd8e6e98bcba97a6baa936ba` (1 source records).
  - [openai/01M9RNR3B60NGC52DM88NQ673R](../../data/2026/W50/openai.json); vendor URL: https://status.openai.com/incidents/01M9RNR3B60NGC52DM88NQ673R
- Start time basis: `vendor_reported`.

<a id="ci-03931ad072241f3eacf2acc4"></a>

- Canonical ID: `ci-03931ad072241f3eacf2acc4` (1 source records).
  - [openai/01M9771AXPCZWVY3RR7NRE11N6](../../data/2026/W50/openai.json); vendor URL: https://status.openai.com/incidents/01M9771AXPCZWVY3RR7NRE11N6
- Start time basis: `vendor_reported`.

<a id="ci-36efc4b2db0e91e658baf324"></a>

- Canonical ID: `ci-36efc4b2db0e91e658baf324` (1 source records).
  - [cloudflare/nmqedpx9x5rc](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/nmqedpx9x5rc
- Start time basis: `vendor_reported`.

<a id="ci-78c4133e9344809728991d19"></a>

- Canonical ID: `ci-78c4133e9344809728991d19` (1 source records).
  - [cloudflare/xgmf2gi54roi](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/xgmf2gi54roi
- Start time basis: `vendor_reported`.

<a id="ci-5bca98154a4914dccb49770c"></a>

- Canonical ID: `ci-5bca98154a4914dccb49770c` (1 source records).
  - [cloudflare/1nr1elmmgf2x](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/1nr1elmmgf2x
- Start time basis: `vendor_reported`.

<a id="ci-82fba6ad4fe75387418c9fb7"></a>

- Canonical ID: `ci-82fba6ad4fe75387418c9fb7` (1 source records).
  - [cloudflare/t434k4xonhkg](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/t434k4xonhkg
- Start time basis: `vendor_reported`.

<a id="ci-db6477a21753da7942350873"></a>

- Canonical ID: `ci-db6477a21753da7942350873` (1 source records).
  - [anthropic/ghh37vs48662](../../data/2026/W50/anthropic.json); vendor URL: https://stspg.io/cqvbn61lxbwh
- Start time basis: `vendor_reported`.

<a id="ci-880e3d79b76af128a02ac140"></a>

- Canonical ID: `ci-880e3d79b76af128a02ac140` (1 source records).
  - [stripe/sh0mywz5tp0k](../../data/2026/W50/stripe.json); vendor URL: https://stspg.io/tdvs7ywxdsky
- Start time basis: `vendor_reported`.

<a id="ci-74870cf3c3f335aa2ff96f94"></a>

- Canonical ID: `ci-74870cf3c3f335aa2ff96f94` (1 source records).
  - [cloudflare/iobqz9kw2ahz](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/iobqz9kw2ahz
- Start time basis: `vendor_reported`.

<a id="ci-3a4aa1a6812f8470c584d836"></a>

- Canonical ID: `ci-3a4aa1a6812f8470c584d836` (1 source records).
  - [grafana/06jxr7gq7rn6](../../data/2026/W50/grafana.json); vendor URL: https://stspg.io/3rs00n75072h
- Start time basis: `vendor_reported`.

<a id="ci-ab88000ebc6e3048dbf02e32"></a>

- Canonical ID: `ci-ab88000ebc6e3048dbf02e32` (1 source records).
  - [cloudflare/sx0zydi694sa](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/sx0zydi694sa
- Start time basis: `vendor_reported`.

<a id="ci-de2dc7009fba04167b644f13"></a>

- Canonical ID: `ci-de2dc7009fba04167b644f13` (1 source records).
  - [openai/01M9HNXJMJS7GX6CTBV93TCCWH](../../data/2026/W50/openai.json); vendor URL: https://status.openai.com/incidents/01M9HNXJMJS7GX6CTBV93TCCWH
- Start time basis: `vendor_reported`.

<a id="ci-7b220334db9a379d28e4d172"></a>

- Canonical ID: `ci-7b220334db9a379d28e4d172` (1 source records).
  - [stripe/3ds5p0c4l5ww](../../data/2026/W50/stripe.json); vendor URL: https://stspg.io/n76mnqd65zk7
- Start time basis: `vendor_reported`.

<a id="ci-5058c0e2e51fcbb4500604cf"></a>

- Canonical ID: `ci-5058c0e2e51fcbb4500604cf` (1 source records).
  - [anthropic/ny2cxjf1b0hr](../../data/2026/W50/anthropic.json); vendor URL: https://stspg.io/pdz23zjf7lbg
- Start time basis: `vendor_reported`.

<a id="ci-f3be40093c889b1c081da03a"></a>

- Canonical ID: `ci-f3be40093c889b1c081da03a` (1 source records).
  - [github/3frb6d8ttxj6](../../data/2026/W50/github.json); vendor URL: https://stspg.io/33nzwkgs8tkx
- Start time basis: `vendor_reported`.

<a id="ci-9570c2c0012a51612beb32ab"></a>

- Canonical ID: `ci-9570c2c0012a51612beb32ab` (1 source records).
  - [cloudflare/elh0a0nqx1s3](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/elh0a0nqx1s3
- Start time basis: `vendor_reported`.

<a id="ci-5c0afb6ae9be2b84775aa479"></a>

- Canonical ID: `ci-5c0afb6ae9be2b84775aa479` (1 source records).
  - [cloudflare/bo4qdywxb4v1](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/bo4qdywxb4v1
- Start time basis: `vendor_reported`.

<a id="ci-ca8cd8337f343e1594a19a38"></a>

- Canonical ID: `ci-ca8cd8337f343e1594a19a38` (1 source records).
  - [cloudflare/g80h2zlfznd0](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/g80h2zlfznd0
- Start time basis: `vendor_reported`.

<a id="ci-5d9d89fc9c1ee8679f7f8f6e"></a>

- Canonical ID: `ci-5d9d89fc9c1ee8679f7f8f6e` (1 source records).
  - [cloudflare/4x5x2l0xduu8](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/4x5x2l0xduu8
- Start time basis: `vendor_reported`.

<a id="ci-40f8f9856b27223b1ef37d80"></a>

- Canonical ID: `ci-40f8f9856b27223b1ef37d80` (1 source records).
  - [github/53t083fsgv4t](../../data/2026/W50/github.json); vendor URL: https://stspg.io/cnznxb68y8n8
- Start time basis: `vendor_reported`.

<a id="ci-5b0cf73107fea2fff554fe74"></a>

- Canonical ID: `ci-5b0cf73107fea2fff554fe74` (1 source records).
  - [cloudflare/b5j7tkb3urz5](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/b5j7tkb3urz5
- Start time basis: `vendor_reported`.

<a id="ci-729779a60aae7aedbdc7b81b"></a>

- Canonical ID: `ci-729779a60aae7aedbdc7b81b` (1 source records).
  - [openai/01M9FMQASSJSZ0Q3SJ4NW2ZMPN](../../data/2026/W50/openai.json); vendor URL: https://status.openai.com/incidents/01M9FMQASSJSZ0Q3SJ4NW2ZMPN
- Start time basis: `vendor_reported`.

<a id="ci-01e7eb4e2bd4d283b0a81e0c"></a>

- Canonical ID: `ci-01e7eb4e2bd4d283b0a81e0c` (1 source records).
  - [cloudflare/s2g82n3biqra](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/s2g82n3biqra
- Start time basis: `vendor_reported`.

<a id="ci-58bdff61361c59e1ec905d7f"></a>

- Canonical ID: `ci-58bdff61361c59e1ec905d7f` (1 source records).
  - [grafana/c7twjhwr6tw6](../../data/2026/W50/grafana.json); vendor URL: https://stspg.io/007ykps5jv08
- Start time basis: `vendor_reported`.

<a id="ci-30ef72d695e889ab4d4bf2bc"></a>

- Canonical ID: `ci-30ef72d695e889ab4d4bf2bc` (1 source records).
  - [github/t1q0vzcsl87y](../../data/2026/W50/github.json); vendor URL: https://stspg.io/1c77lncpsvrs
- Start time basis: `vendor_reported`.

<a id="ci-31ce510ea2fc4e7f3f62d51f"></a>

- Canonical ID: `ci-31ce510ea2fc4e7f3f62d51f` (1 source records).
  - [anthropic/9hy5kp9hjyd2](../../data/2026/W50/anthropic.json); vendor URL: https://stspg.io/w8qh6bxhn3vr
- Start time basis: `vendor_reported`.

<a id="ci-f02e61f98820b0fda99a7652"></a>

- Canonical ID: `ci-f02e61f98820b0fda99a7652` (1 source records).
  - [cloudflare/q0xt1rlnok88](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/q0xt1rlnok88
- Start time basis: `vendor_reported`.

<a id="ci-f6cdafc1c8ae59a99835b9e0"></a>

- Canonical ID: `ci-f6cdafc1c8ae59a99835b9e0` (1 source records).
  - [github/07jlls0lbzmr](../../data/2026/W50/github.json); vendor URL: https://stspg.io/63dlnl09zxzw
- Start time basis: `vendor_reported`.

<a id="ci-e499db0332baf64ce35ac4ff"></a>

- Canonical ID: `ci-e499db0332baf64ce35ac4ff` (1 source records).
  - [grafana/y590sp3g4kd4](../../data/2026/W50/grafana.json); vendor URL: https://stspg.io/v8822wqjwgn8
- Start time basis: `vendor_reported`.

<a id="ci-edf6ac636ae7d411c5d730f3"></a>

- Canonical ID: `ci-edf6ac636ae7d411c5d730f3` (1 source records).
  - [grafana/p42xv1pzllx8](../../data/2026/W50/grafana.json); vendor URL: https://stspg.io/d07s453vnc5b
- Start time basis: `vendor_reported`.

<a id="ci-334a4dfd630069aa8f687d21"></a>

- Canonical ID: `ci-334a4dfd630069aa8f687d21` (1 source records).
  - [cloudflare/uyxfli4eltgp](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/uyxfli4eltgp
- Start time basis: `vendor_reported`.

<a id="ci-c70e37261df9d92b5077e4b7"></a>

- Canonical ID: `ci-c70e37261df9d92b5077e4b7` (1 source records).
  - [grafana/yf563tv5g5z4](../../data/2026/W50/grafana.json); vendor URL: https://stspg.io/k4jf9d57r3dm
- Start time basis: `vendor_reported`.

<a id="ci-b14a1628f25107f4bdf99e36"></a>

- Canonical ID: `ci-b14a1628f25107f4bdf99e36` (1 source records).
  - [openai/01M9JGQ2Q4W0YCBJ9Y7MK83G1A](../../data/2026/W50/openai.json); vendor URL: https://status.openai.com/incidents/01M9JGQ2Q4W0YCBJ9Y7MK83G1A
- Start time basis: `vendor_reported`.

<a id="ci-4785939b98dd10f6c3ef4885"></a>

- Canonical ID: `ci-4785939b98dd10f6c3ef4885` (1 source records).
  - [cloudflare/snoxwzsrkfqo](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/snoxwzsrkfqo
- Start time basis: `vendor_reported`.

<a id="ci-5ca8be0492cf83efaa433e84"></a>

- Canonical ID: `ci-5ca8be0492cf83efaa433e84` (1 source records).
  - [cloudflare/wwzyc199f9ae](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/wwzyc199f9ae
- Start time basis: `vendor_reported`.

<a id="ci-e66c1b8f88084fe9b5acef34"></a>

- Canonical ID: `ci-e66c1b8f88084fe9b5acef34` (1 source records).
  - [circleci/2dwz8ny2sds7](../../data/2026/W50/circleci.json); vendor URL: https://stspg.io/dqm2d0b36rqj
- Start time basis: `vendor_reported`.

<a id="ci-93f9bff0fe19c82f7cadfcb3"></a>

- Canonical ID: `ci-93f9bff0fe19c82f7cadfcb3` (1 source records).
  - [grafana/jvvhb5wshsn7](../../data/2026/W50/grafana.json); vendor URL: https://stspg.io/4nstywvyqhcw
- Start time basis: `vendor_reported`.

<a id="ci-e994fbcd2c9729099f237835"></a>

- Canonical ID: `ci-e994fbcd2c9729099f237835` (1 source records).
  - [cloudflare/j1mkfnyzehvm](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/j1mkfnyzehvm
- Start time basis: `vendor_reported`.

<a id="ci-1383379246f597158cf75681"></a>

- Canonical ID: `ci-1383379246f597158cf75681` (1 source records).
  - [cloudflare/rrefzjyk20ah](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/rrefzjyk20ah
- Start time basis: `vendor_reported`.

<a id="ci-806326292d5f7e32c2429c92"></a>

- Canonical ID: `ci-806326292d5f7e32c2429c92` (1 source records).
  - [cloudflare/21nr44vfl9we](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/21nr44vfl9we
- Start time basis: `vendor_reported`.

<a id="ci-c7ab22749f752d0698647170"></a>

- Canonical ID: `ci-c7ab22749f752d0698647170` (1 source records).
  - [openai/01M9A77Y1ESXC8R0B0SV7Q3M8F](../../data/2026/W50/openai.json); vendor URL: https://status.openai.com/incidents/01M9A77Y1ESXC8R0B0SV7Q3M8F
- Start time basis: `vendor_reported`.

<a id="ci-2b3d6468e63f058036a528e0"></a>

- Canonical ID: `ci-2b3d6468e63f058036a528e0` (1 source records).
  - [grafana/731mhqd106d0](../../data/2026/W50/grafana.json); vendor URL: https://stspg.io/831mqct4bkjx
- Start time basis: `vendor_reported`.

<a id="ci-81612f66c32d7f7e2bbc3be9"></a>

- Canonical ID: `ci-81612f66c32d7f7e2bbc3be9` (1 source records).
  - [slack/1585](../../data/2026/W50/slack.json); vendor URL: https://slack-status.com/2026-12/bfe04fba28e0254d
- Start time basis: `vendor_reported`.

<a id="ci-694c8b1e035d8bb396dc2f27"></a>

- Canonical ID: `ci-694c8b1e035d8bb396dc2f27` (1 source records).
  - [github/b88q5hs9vljn](../../data/2026/W50/github.json); vendor URL: https://stspg.io/hq5y3z9g58bs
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
| slack | ok | 19 | 0 |
| stripe | ok | 50 | 0 |
| yandexcloud | FETCH FAILED: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403 | 0 | 0 |
