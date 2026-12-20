# Week 2026-W50 — top 5 of 18 above threshold

2026-12-07 to 2026-12-13 (UTC).

47 source records (122 saved revisions) → 47 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 51 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 51 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## 1. slack — Hybrid Post-Quantum Encryption Updates

- URL: https://slack-status.com/2026-12/fba5a1806dc01de1
- Window: 2026-12-08 22:21 UTC to 2026-12-17 19:20 UTC (8d 20h 59m)
- Impact: unknown, status: resolved
- Components: Connectivity

<a id="ci-ff8870551d70220748f2b12b"></a>

- Canonical ID: `ci-ff8870551d70220748f2b12b` (1 source records).
  - [slack/1584](../../data/2026/W50/slack.json); vendor URL: https://slack-status.com/2026-12/fba5a1806dc01de1
- Start time basis: `vendor_reported`.

  - `2026-12-08 22:21` unknown — Slack is updating how connections are encrypted, using hybrid post-quantum encryption to protect your data against future threats. The rollout will be gradual and starts Wednesday December 9th 2026. It will happen in phases over the course of the next two weeks and we will be posting updates here throughout. Reach out to our support team for any further questions. What you might see if something needs updating Slack not loading or connecting Issues that come and go while the rollout is in progress No action is required for most customers, but here are a few things worth confirming ahead of the change. If any of these apply to you, updating may help avoid disruption: You allowlist Slack by IP addressWe recommend allowlisting by domain instead: https://my.slack.com/help/urls or allowlisting…
  - `2026-12-09 17:25` unknown — We have started rolling out our updates. For any additional questions reach out to our support team. We anticipate that most customers will not see any impact. We will be posting meaningful updates here throughout.
  - `2026-12-11 12:46` unknown — We're continuing our phased rollout and have now reached the Asia-Pacific region, with the latest change applied at 11:12 UTC on December 11, 2026. Service health remains stable. Some Windows users may see a short delay or a "can't open this location" prompt when opening Slack links from other desktop apps. Access isn't blocked, and we're assessing options to remove the delay. From December 8 until 21:18 UTC on December 10, some desktop users had trouble loading file content, such as video previews. We resolved this issue at 21:18 UTC on December 10. We'll be back with another update once we have news to share.
  - `2026-12-11 15:29` unknown — We've now applied this phase of the rollout to all planned regions, completing the final region at 13:03 UTC on December 11. Service health remains stable. We're pausing further changes to monitor, and the next phase is planned to begin on December 14 at 17:00 UTC. Some customers may still see brief delays connecting to Slack. We'll provide an update when the next phase begins on December 14 at 17:00 UTC, or sooner if additional information becomes available.
  - `2026-12-14 23:31` unknown — The next phase of rollout has commenced. As we closely monitor the environment some users may have experienced slower responses in the Asia-Pacific or EMEA regions intermittently for a total of 12 minutes between December 12 and December 14. We are managing capacity to keep the service health stable, and have not seen slow response times return. We'll provide an update when the next phase begins on December 15, or sooner if additional information becomes available.
  - `2026-12-15 22:47` unknown — Our phased rollout continues. The final phase began on December 15 and has reached regions in Africa and Europe. We applied the latest change at 20:05 UTC and began the South America region at 21:58 UTC. Some users in Asia-Pacific may have seen slower responses for up to 8 minutes around 00:00 UTC on December 15. We've added capacity in affected regions and continue to monitor service health. We'll provide an update once the final rollout is complete or if additional information becomes available.
  - `2026-12-17 02:18` unknown — Our encryption upgrade is now complete, and Slack is working as expected across every region, including Asia-Pacific. Users in Asia-Pacific haven't had any more slow responses since we added capacity. We'll keep monitoring and share a final update once we're confident everything is stable.
  - `2026-12-17 19:20` unknown — We've finished our encryption updates across all regions, and Slack is working as expected. Some users in Asia-Pacific may have seen brief delays when Slack opened a new connection, and we resolved this by spreading connections more evenly across our systems. If you're still having trouble connecting, ask your network administrator to make sure your network settings support Slack's latest connection updates. Thanks for your patience while we sorted this out.

## 2. cloudflare — Increased HTTP Errors in a few locations in the Middle East and Africa

- URL: https://www.cloudflarestatus.com/incidents/fcxza02y1yhq
- Window: 2026-12-10 14:57 UTC to 2026-12-11 01:06 UTC (10h 8m)
- Impact: minor, status: resolved
- Components: Abidjan, Côte d’Ivoire - (ABJ), Beirut, Lebanon - (BEY), Lagos, Nigeria - (LOS), Luanda, Angola - (LAD)

<a id="ci-e0b7796cd5136374b8aaefe5"></a>

- Canonical ID: `ci-e0b7796cd5136374b8aaefe5` (1 source records).
  - [cloudflare/fcxza02y1yhq](../../data/2026/W50/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/fcxza02y1yhq
- Start time basis: `vendor_reported`.

  - `2026-12-10 14:57` identified — Cloudflare identified an issue that caused an increased level of HTTP errors in Beirut, Lebanon (BEY), Luanda, Angola (LAD), and Lagos, Nigeria (LOS) between 14:13 and 15:40 UTC on December 10, 2026. During this time, customers may have experienced HTTP errors.
  - `2026-12-10 16:48` identified — We are continuing to work on a fix for the issue.
  - `2026-12-10 21:49` monitoring — A fix has been implemented and we are monitoring the results.
  - `2026-12-11 01:06` resolved — This incident has been resolved.

## 3. digitalocean — AMS3 Network Connectivity

- URL: https://stspg.io/yzqznjf8kv5b
- Window: 2026-12-10 09:21 UTC to 2026-12-10 15:57 UTC (6h 35m)
- Impact: minor, status: resolved
- Components: AMS3, AMS3, AMS3, AMS3, AMS3, AMS3, Amsterdam

<a id="ci-cc76cee5935558aabf6b0a7d"></a>

- Canonical ID: `ci-cc76cee5935558aabf6b0a7d` (1 source records).
  - [digitalocean/35b72d67n9qw](../../data/2026/W50/digitalocean.json); vendor URL: https://stspg.io/yzqznjf8kv5b
- Start time basis: `vendor_reported`.

  - `2026-12-10 09:21` investigating — As of 07:35 UTC, our Engineering team is investigating reports of networking connectivity issues in our AMS3 regions. Users may have experienced packet loss/latency, timeouts, and related issues with Droplet-based services in these region, including Droplets, Managed Kubernetes, and Managed Database. We will share an update once we have further information.
  - `2026-12-10 10:19` identified — Our Engineering team has identified contributing factors affecting the network connectivity of Droplets, Managed Kubernetes, Managed Databases, DNS, and Load Balancers in the AMS3 region. The team is actively working to implement a fix. During this time, customers may continue to experience service unavailability, packet loss, and connectivity issues affecting their Droplets, DNS services, and load-balanced applications. We will share another update as soon as more information becomes available.
  - `2026-12-10 10:45` monitoring — Our Engineering team has implemented mitigations for the connectivity issues affecting Droplets, DNS, and Load Balancer in the AMS3 region. Customers should now be able to access their virtual machines, experience normal DNS resolution, and reach load-balanced applications. We are currently monitoring the situation to ensure that the service has returned to normal operation and remains stable. We appreciate your patience and will provide an update once the issue is fully confirmed as resolved.
  - `2026-12-10 12:13` identified — Our Engineering team has identified contributing factors affecting the network connectivity degradation in AMS3 and is actively working on a fix. Following our earlier mitigation, we have observed further impact. At this time, users with Droplets, Managed Kubernetes, App Platform, Load Balancers, VPC Networking, Managed Databases, and Block Storage Volumes in the AMS3 region may continue to experience packet loss, increased latency, and timeouts. We have also received customer reports of failures connecting to Managed Databases over VPC, extending the known impact beyond NAT Gateways. We will share another update as soon as more information becomes available.
  - `2026-12-10 14:23` monitoring — Our Engineering team has mitigated the network connectivity degradation in AMS3 and is monitoring the situation. At this time, customers using Droplets, Managed Kubernetes, App Platform, Load Balancers, VPC Networking, Managed Databases, and Block Storage Volumes in AMS3 should no longer experience packet loss, increased latency, or timeouts. We will post an update once the issue is fully resolved.
  - `2026-12-10 15:57` resolved — As of approximately 14:05 UTC on December 10, 2026, network connectivity in the AMS3 region has returned to normal operation. From approximately 07:35 UTC to 14:05 UTC, customers with Droplets, Managed Kubernetes, App Platform, Load Balancers, VPC Networking, Managed Databases, and Block Storage Volumes in AMS3 may have experienced packet loss, increased latency, and connection timeouts, including failures connecting to Managed Databases over VPC. Our Engineering team has confirmed that services are operating normally and have been stable since mitigation. If you continue to experience unexpected behavior, please open a support ticket so our team can investigate further.

## 4. openai — Elevated error rates in ChatGPT, Codex

- URL: https://status.openai.com/incidents/01M9RNR3B60NGC52DM88NQ673R
- Window: 2026-12-13 21:43 UTC to 2026-12-14 17:27 UTC (19h 44m)
- Impact: minor, status: resolved
- Components: —

<a id="ci-fd8e6e98bcba97a6baa936ba"></a>

- Canonical ID: `ci-fd8e6e98bcba97a6baa936ba` (1 source records).
  - [openai/01M9RNR3B60NGC52DM88NQ673R](../../data/2026/W50/openai.json); vendor URL: https://status.openai.com/incidents/01M9RNR3B60NGC52DM88NQ673R
- Start time basis: `vendor_reported`.

  - `2026-12-13 21:43` identified — We have identified that users are experiencing elevated errors for the impacted services. We are working on implementing a mitigation.
  - `2026-12-13 21:56` monitoring — We’ve applied a mitigation and are monitoring the affected services to confirm recovery.
  - `2026-12-14 14:19` identified — We have identified that users are experiencing elevated errors for the impacted services. We are working on implementing a mitigation.
  - `2026-12-14 14:27` monitoring — We’ve applied a mitigation and are monitoring the affected services to confirm recovery.
  - `2026-12-14 17:27` resolved — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

## 5. openai — Elevated errors with ChatGPT conversations

- URL: https://status.openai.com/incidents/01M9771AXPCZWVY3RR7NRE11N6
- Window: 2026-12-07 02:58 UTC to 2026-12-07 17:33 UTC (14h 34m)
- Impact: minor, status: resolved
- Components: —

<a id="ci-03931ad072241f3eacf2acc4"></a>

- Canonical ID: `ci-03931ad072241f3eacf2acc4` (1 source records).
  - [openai/01M9771AXPCZWVY3RR7NRE11N6](../../data/2026/W50/openai.json); vendor URL: https://status.openai.com/incidents/01M9771AXPCZWVY3RR7NRE11N6
- Start time basis: `vendor_reported`.

  - `2026-12-07 02:58` identified — We have identified that users are experiencing elevated errors for the impacted services. We are working on implementing a mitigation.
  - `2026-12-07 03:01` monitoring — We’ve applied a mitigation and are monitoring the affected services to confirm recovery.
  - `2026-12-07 17:33` resolved — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

## Also above threshold (13)

- `cloudflare` Unable to Change CNI Configuration (5h 53m) — https://www.cloudflarestatus.com/incidents/nmqedpx9x5rc
- `cloudflare` SSL Certificate Provisioning Delays (4h 40m) — https://www.cloudflarestatus.com/incidents/xgmf2gi54roi
- `cloudflare` Temporary Audit logs ingestion issues (4h 35m) — https://www.cloudflarestatus.com/incidents/1nr1elmmgf2x
- `cloudflare` Increased HTTP Errors from Los Angeles, USA (2h 0m) — https://www.cloudflarestatus.com/incidents/t434k4xonhkg
- `anthropic` Elevated errors for multiple models (51m) — https://stspg.io/cqvbn61lxbwh
- `stripe` Elevated PromptPay errors (4h 2m) — https://stspg.io/tdvs7ywxdsky
- `anthropic` Elevated errors for Claude Fable 5.2, Claude Mythos 5.2 and Claude Opus 5.5 fast mode (27m) — https://stspg.io/pdz23zjf7lbg
- `github` Disruption with GitHub Actions (40m) — https://stspg.io/cnznxb68y8n8
- `grafana` PostgreSQL Datasources Failing (1h 29m) — https://stspg.io/007ykps5jv08
- `github` Disruption with some GitHub services (15m) — https://stspg.io/63dlnl09zxzw
- `grafana` Grafana Cloud Logs: query failures in prod-us-central-5 (1h 5m) — https://stspg.io/d07s453vnc5b
- `grafana` Metrics read path outage affecting cortex-dedicated-14 (27m) — https://stspg.io/4nstywvyqhcw
- `grafana` Grafana Cloud Logs: Degraded Reads and Writes (4m) — https://stspg.io/831mqct4bkjx
