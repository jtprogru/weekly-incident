# Week 2026-W49 — top 5 of 21 above threshold

2026-11-30 to 2026-12-06 (UTC).

52 source records (104 saved revisions) → 52 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 39 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 39 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## 1. openai — Intermittent errors starting and resuming Codex Cloud tasks

- URL: https://status.openai.com/incidents/01M917EE0Y1DMFPWYC5PNV4KP1
- Window: 2026-12-04 19:10 UTC to 2026-12-07 17:38 UTC (2d 22h 27m)
- Impact: none, status: resolved
- Components: —

<a id="ci-43448b85bc92bef114f19b1d"></a>

- Canonical ID: `ci-43448b85bc92bef114f19b1d` (1 source records).
  - [openai/01M917EE0Y1DMFPWYC5PNV4KP1](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M917EE0Y1DMFPWYC5PNV4KP1
- Start time basis: `vendor_reported`.

  - `2026-12-04 19:10` investigating — We’re investigating intermittent errors when starting or resuming Codex Cloud tasks.
  - `2026-12-04 19:40` monitoring — Codex Cloud is currently operating normally. We’re monitoring for a recurrence of the intermittent errors that affected starting and resuming cloud tasks. We’re also working on changes to reduce the likelihood and impact of a recurrence.
  - `2026-12-07 17:38` resolved — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

## 2. digitalocean — Managed Kubernetes Worker Node Connectivity

- URL: https://stspg.io/v5c1nmrzf8v3
- Window: 2026-12-03 13:03 UTC to 2026-12-05 23:57 UTC (2d 10h 54m)
- Impact: minor, status: resolved
- Components: Cloud Firewall, Global

<a id="ci-f13e2be049fcf9693667c245"></a>

- Canonical ID: `ci-f13e2be049fcf9693667c245` (1 source records).
  - [digitalocean/xwt4pl9m092s](../../data/2026/W49/digitalocean.json); vendor URL: https://stspg.io/v5c1nmrzf8v3
- Start time basis: `vendor_reported`.

  - `2026-12-03 13:03` investigating — Our Engineering team is currently investigating an issue affecting Managed Kubernetes clusters. Customers may experience connectivity issues with newly provisioned worker nodes, impacting workload deployments and scaling operations. We are actively investigating and working to mitigate the impact. We will share further updates as more information becomes available. We apologize for the inconvenience and will provide further updates as more information becomes available.
  - `2026-12-03 19:16` monitoring — Our Engineering team has implemented a fix to restore connectivity for newly provisioned Managed Kubernetes worker nodes. Further investigation confirmed that the disruption also affected Droplets added to tag-based Cloud Firewalls and team creation operations. Customers should no longer experience connectivity failures with newly provisioned Managed Kubernetes worker nodes or errors when adding Droplets to tag-based Cloud Firewalls or creating teams. Operations are returning to normal, and our Engineering team is monitoring the affected systems to ensure continued stability. If you continue to experience unexpected behavior, please open a ticket with our Support team through the Cloud Control Panel. We appreciate your patience and will provide another update once full recovery has been…
  - `2026-12-05 23:57` resolved — As of approximately 19:11 UTC on December 3, 2026, Managed Kubernetes worker-node connectivity, tag-based Cloud Firewall updates, and team creation have returned to normal operation. From approximately 10:24 UTC to 19:11 UTC on December 3, customers may have experienced connectivity issues with newly provisioned Managed Kubernetes worker nodes, delays applying tag-based Cloud Firewall rules to Droplets, and errors creating teams. The disruption was related to an internal service issue that interrupted resource-tag event processing. Our Engineering team has confirmed that services are operating normally. We apologize for any inconvenience this may have caused. If you continue to experience unexpected behavior, please open a support ticket so our team can investigate further.

## 3. circleci — Issues with loading pipeline data

- URL: https://stspg.io/24z0y8jyls4w
- Window: 2026-12-04 15:01 UTC to 2026-12-05 00:54 UTC (9h 53m)
- Impact: minor, status: resolved
- Components: CircleCI API, CircleCI Insights, CircleCI UI, CircleCI Webhooks, Notifications & Status Updates, Pipelines & Workflows, Smarter Testing

<a id="ci-124909c2d47c4d53f8fd2c0f"></a>

- Canonical ID: `ci-124909c2d47c4d53f8fd2c0f` (1 source records).
  - [circleci/jd568lzt1ryg](../../data/2026/W49/circleci.json); vendor URL: https://stspg.io/24z0y8jyls4w
- Start time basis: `vendor_reported`.

  - `2026-12-04 15:01` investigating — We are currently having an issue with loading pipeline data. Some pages may be slow when trying to view pipeline data (jobs and pipelines). We are investigating the issue and will share more details when we have them.
  - `2026-12-04 15:22` identified — We have identified the issue, and are working to resolve it. No work is being lost, just some slowness in reading the data.
  - `2026-12-04 15:59` identified — Update: We are currently investigating performance issues ingesting data into, and reading data out of, our underlying storage provider. Your workload statuses are delayed, but submitted workloads are still being successfully executed. Please do not retry your workloads. Impacted systems include reading from: - pipeline data - job data - test analytics - credit usage Delayed: - transactional notifications (slack and email) - outbound webhooks Note: Commit statuses and checks are NOT delayed
  - `2026-12-04 16:16` identified — We are seeing recovery. We have scaled up the underlying data provider infrastructure and are now seeing delays up to 15 minutes in: reading: - pipeline data - job data - test analytics - credit usage sending outbound notifications: - transactional notifications (slack and email) - outbound webhooks
  - `2026-12-04 16:56` identified — We are continuing to monitor and seeing signs of recovery. Submitted workloads are still being successfully executed without delay. The system is working through its backlog, continuing to lead to delays as much as 15 minutes in: reading: - pipeline data - job data - test analytics - credit usage sending outbound notifications delayed up to 45mins: - transactional notifications (slack and email) - outbound webhooks It is trending towards recovery.
  - `2026-12-04 17:29` identified — We are continuing to monitor and seeing signs of recovery. Submitted workloads are still being successfully executed without delay. The system is working through its backlog, continuing to lead to delays as much as 15 minutes in: reading: - pipeline data - job data - test analytics - credit usage sending outbound notifications delayed up to 45mins: - transactional notifications (slack and email) - outbound webhooks It is trending towards recovery.
  - `2026-12-04 18:09` identified — We are continuing to investigate and work on recovery. Submitted workloads are still being successfully executed without delay. Commit statuses and checks are being sent without delay. The system is working through its backlog, continuing to lead to delays as much as 30 minutes in: reading: - pipeline data - job data - test analytics - credit usage sending outbound notifications delayed up to 45mins: - transactional notifications (slack and email) - outbound webhooks
  - `2026-12-04 18:53` identified — We are continuing to work on recovery. Our internal data processing is still working through a backlog, and delays are currently larger than what we previously estimated. We do not have an estimated time of recovery yet. What to expect: - Submitted workloads (pipelines, workflows and jobs) are still being executed. - Pipeline, workflow and job data may appear in CircleCI with a delay of up to approximately 2 hours. Your work may be running even though it is not yet visible in the UI or API. - Workflows waiting on manual approval may not be visible yet, so they cannot be approved from the UI until they appear. - Links to workflows or jobs (for example from VCS checks) may redirect to the CircleCI home page until the data is available. - Transactional notifications (Slack and email) and out…
  - `2026-12-04 20:08` identified — We are continuing to work on recovery. Our internal data processing is still working through a backlog, and delays remain significant. We do not have an estimated time of recovery yet. Delays of up to approximately 2 hours are currently affecting: - Pipeline, workflow and job data, test analytics and credit usage visible in CircleCI - Transactional notifications (Slack and email) and outbound webhooks These delays have begun to decrease slowly, but could change as recovery continues. What to expect: Submitted workloads are still being executed even if they are not yet visible. Commit statuses and checks in your VCS are NOT delayed. We have made changes to our processing systems and are seeing more work complete. We are continuing to work on speeding up recovery. Next update in 30 minu…
  - `2026-12-04 21:04` identified — We have implemented some mitigations and are actively working through the backlog of work. Average delays in updates are down to approximately 45 minutes and reducing. All other expectations remain the same and pipelines continue to run successfully. We will update again in 30 minutes or sooner if we get more clarity on expected recovery time.
  - `2026-12-04 21:13` identified — We have implemented some mitigations and are actively working through the backlog of work. Average delays in updates are down to approximately 45 minutes and reducing. All other expectations remain the same and pipelines continue to run successfully. We will update again in 30 minutes or sooner if we get more clarity on expected recovery time.
  - `2026-12-04 21:47` identified — Our backlog of work continues to reduce with the following impacts: - Pipelines pages, MCP results, and API responses are now current. - VCS statuses remain current as has been the case throughout this incident. - Test Analytics and Resource Usage reporting remain delayed but recovering. - Notifications via email and our newer slack integration are delayed by approximately 30 mins and we are actively working to reduce that. We will update again in roughly 30 mins.
  - `2026-12-04 22:22` identified — Emails and slack updates via our new integration remain delayed with an increase to roughly 80 mins. All other systems and interfaces are current and behaving as expected. Pipelines continue to be executed in a timely fashion. We are currently deploying a mitigation to accelerate processing of the remaining notifications and will continue to post as we see the impact of that change. We will update again in 30 mins or sooner.
  - `2026-12-04 23:06` identified — Email and slack updates are catching up quickly and delay is now below 10 mins. All other systems and interfaces are current and behaving as expected. Pipelines continue to be executed in a timely fashion. We will update again in 30 mins or sooner.
  - `2026-12-04 23:43` identified — Email and slack updates are now fully recovered. Outbound webhooks remain delayed. We are working through the webhook backlog now. Outbound webhooks were not noted in our last couple updates but have been delayed during that time. All other systems and interfaces are current and behaving as expected. Pipelines continue to be executed in a timely fashion. We will update again in 30 mins or sooner.
  - `2026-12-05 00:04` monitoring — Outbound webhooks have recovered and all systems and interfaces are behaving as expected. We will monitor for any further issues and update again in 30 minutes to confirm resolution.
  - `2026-12-05 00:54` resolved — This incident is now resolved. All systems are operating normally, and email, Slack and outbound webhooks are being sent successfully. Some outbound webhooks were not sent during this incident and will not be resent. If you are missing a downstream action that depends on one, rerun the affected workflow to trigger it. We thank you for your patience while our engineers worked to resolve this issue. Summary: From approximately 14:50 UTC on Dec 4 to 00:00 UTC on Dec 5, we experienced delays in several areas: - Pipeline, workflow and job data, test analytics and resource usage were delayed in the UI, API and reporting. Pipeline pages were current again by about 21:45 UTC. - Email and Slack notifications and outbound webhooks were delayed by more than 2 hours at the peak. Email and Slack reco…

## 4. cloudflare — Network Performance Issues in Dallas–Fort Worth

- URL: https://www.cloudflarestatus.com/incidents/90i6uc320kvj
- Window: 2026-12-02 18:57 UTC to 2026-12-03 19:11 UTC (1d 0h 14m)
- Impact: minor, status: resolved
- Components: Network

<a id="ci-82383b509e112b89852ee6dc"></a>

- Canonical ID: `ci-82383b509e112b89852ee6dc` (1 source records).
  - [cloudflare/90i6uc320kvj](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/90i6uc320kvj
- Start time basis: `vendor_reported`.

  - `2026-12-02 18:57` investigating — Cloudflare is investigating issues with network performance in DFW datacenter. We are working to analyze and mitigate this problem. More updates to follow shortly.
  - `2026-12-02 18:58` identified — The issue has been identified and a fix is being implemented.
  - `2026-12-02 19:48` monitoring — A fix has been implemented and we are monitoring the results.
  - `2026-12-03 19:11` resolved — This incident has been resolved.

## 5. openai — Elevated error rates in the Agents API

- URL: https://status.openai.com/incidents/01M91KSA0G2CSC3N9HSRBXSWJC
- Window: 2026-12-04 22:46 UTC to 2026-12-05 19:20 UTC (20h 34m)
- Impact: major, status: resolved
- Components: —

<a id="ci-18d4ebaee24afed52b570530"></a>

- Canonical ID: `ci-18d4ebaee24afed52b570530` (1 source records).
  - [openai/01M91KSA0G2CSC3N9HSRBXSWJC](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M91KSA0G2CSC3N9HSRBXSWJC
- Start time basis: `vendor_reported`.

  - `2026-12-04 22:46` investigating — We’re investigating elevated error rates affecting requests to the Agents API.
  - `2026-12-04 23:16` investigating — We’re continuing to investigate elevated error rates in the Agents API. We’ll update as we know more.
  - `2026-12-04 23:47` investigating — We’re continuing to investigate elevated error rates in the Agents API. We’ll update as we know more.
  - `2026-12-05 00:29` monitoring — We’ve applied a mitigation and error rates in the Agents API have decreased. We’re monitoring to make sure the improvement holds.
  - `2026-12-05 19:20` resolved — All affected services are operating normally again as of 4:30 PM PST 12/4. We’re sorry for the disruption, and we appreciate your patience.

## Also above threshold (16)

- `cloudflare` Network Performance Issues in Dallas and Amsterdam (7h 30m) — https://www.cloudflarestatus.com/incidents/ocom6bohjq7l
- `github` Incident with Webhooks and Actions (4h 25m) — https://stspg.io/1vhl5mtky7g3
- `cloudflare` Increased latency and errors for Workflows, Pages, and Workers Builds in WNAM (2h 47m) — https://www.cloudflarestatus.com/incidents/u03uuo520xhp
- `grafana` Grafana Assistant - Some Dashboard Searches Return No Results (3h 42m) — https://stspg.io/hhypdzwll214
- `cloudflare` R2 elevated 500 errors (6h 41m) — https://www.cloudflarestatus.com/incidents/w4ln07q2sqx0
- `grafana` Grafana Cloud - Page loading errors (10h 28m) — https://stspg.io/htbhywsh92kj
- `cloudflare` Cloudflare Observability Dashboard / API (2h 36m) — https://www.cloudflarestatus.com/incidents/d8gph0w0uzdx
- `cloudflare` Elevated R2 latency for North America region (4h 17m) — https://www.cloudflarestatus.com/incidents/9g6zesv79jq6
- `openai` Elevated errors in ChatGPT conversations (3h 20m) — https://status.openai.com/incidents/01M944191D1M1Z7RX5S060K8Y5
- `cloudflare` Elevated errors for R2 uploads in Eastern North America (2h 19m) — https://www.cloudflarestatus.com/incidents/0s1hpgsin7u8
- `cloudflare` Network Performance Issues in Istanbul, Turkey (2h 8m) — https://www.cloudflarestatus.com/incidents/nebo0t3d5ylv
- `cloudflare` Network Performance Issues in Seoul, South Korea (2h 6m) — https://www.cloudflarestatus.com/incidents/16xh271yzdvu
- `github` Increased latency for GitHub notifications (1h 45m) — https://stspg.io/y5qt5d0rtsxh
- `openai` Elevated errors in ChatGPT (51m) — https://status.openai.com/incidents/01M8Q3A3E2TK4QGQPWT2TBS7YZ
- `github` Disruption with some GitHub services (28m) — https://stspg.io/44r0zc0cdyxh
- `grafana` Partial Read Path Outage For Cloud Profiles (25m) — https://stspg.io/dz62pfrry836
