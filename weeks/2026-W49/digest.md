# Week 2026-W49

2026-11-30 to 2026-12-06 (UTC). Generated 2026-12-07 17:41.

52 canonical incidents, 21 above threshold.

52 source records (104 saved revisions) → 52 canonical incidents; 0 repeated records grouped; 0 candidate pairs pending review. Rules: `identity-v1`. Counts refer to collected vendor reports, not all real-world outages.

> **2 of 14 sources unavailable: datadog, yandexcloud.**
> Their incidents are missing from this week, and the feeds are
> too shallow and unpaginated to backfill afterwards.
> - `datadog` — last successful fetch 2026-10-29 11:52, 39 days before this snapshot. Error: GET https://status.datadoghq.com/api/v2/incidents.json: status 403
> - `yandexcloud` — last successful fetch 2026-10-29 11:52, 39 days before this snapshot. Error: GET https://status.cloud.yandex.ru/api/incidents?lang=en&page=4: status 403

## Above threshold

| # | Vendor | Incident | Started (UTC) | Duration | Impact | Components | Score |
|---|--------|----------|---------------|----------|--------|------------|-------|
| 1 | openai | [Intermittent errors starting and resuming Codex Cloud tasks](https://status.openai.com/incidents/01M917EE0Y1DMFPWYC5PNV4KP1) | 2026-12-04 19:10 | 2d 22h 27m | none | — | 6340 = 4227 × 1 × 1.5 |
| 2 | digitalocean | [Managed Kubernetes Worker Node Connectivity](https://stspg.io/v5c1nmrzf8v3) | 2026-12-03 13:03 | 2d 10h 54m | minor | Cloud Firewall, Global | 5654 = 3534 × 2 × 0.8 |
| 3 | circleci | [Issues with loading pipeline data](https://stspg.io/24z0y8jyls4w) | 2026-12-04 15:01 | 9h 53m | minor | CircleCI API, CircleCI Insights, CircleCI UI, CircleCI Webhooks, Notifications & Status Updates, Pipelines & Workflows, Smarter Testing | 4151 = 593 × 7 × 1.0 |
| 4 | cloudflare | [Network Performance Issues in Dallas–Fort Worth](https://www.cloudflarestatus.com/incidents/90i6uc320kvj) | 2026-12-02 18:57 | 1d 0h 14m | minor | Network | 2617 = 1454 × 1 × 1.8 |
| 5 | openai | [Elevated error rates in the Agents API](https://status.openai.com/incidents/01M91KSA0G2CSC3N9HSRBXSWJC) | 2026-12-04 22:46 | 20h 34m | major | — | 1851 = 1234 × 1 × 1.5 |
| 6 | cloudflare | [Network Performance Issues in Dallas and Amsterdam](https://www.cloudflarestatus.com/incidents/ocom6bohjq7l) | 2026-12-03 18:25 | 7h 30m | minor | Amsterdam, Netherlands - (AMS), Dallas, United States - (DFW) | 1620 = 450 × 2 × 1.8 |
| 7 | github | [Incident with Webhooks and Actions](https://stspg.io/1vhl5mtky7g3) | 2026-12-02 16:26 | 4h 25m | critical | Actions, Issues, Pull Requests, Webhooks | 1590 = 265 × 4 × 1.5 |
| 8 | cloudflare | [Increased latency and errors for Workflows, Pages, and Workers Builds in WNAM](https://www.cloudflarestatus.com/incidents/u03uuo520xhp) | 2026-12-05 14:08 | 2h 47m | minor | Pages, Workers Builds, Workflows | 902 = 167 × 3 × 1.8 |
| 9 | grafana | [Grafana Assistant - Some Dashboard Searches Return No Results](https://stspg.io/hhypdzwll214) | 2026-12-01 18:13 | 3h 42m | minor | AWS Germany - prod-eu-west-2, AWS US East - prod-us-east-0, AWS US East - prod-us-east-3, GCP US Central - prod-us-central-0 | 888 = 222 × 4 × 1.0 |
| 10 | cloudflare | [R2 elevated 500 errors](https://www.cloudflarestatus.com/incidents/w4ln07q2sqx0) | 2026-11-30 06:00 | 6h 41m | minor | R2 | 722 = 401 × 1 × 1.8 |
| 11 | grafana | [Grafana Cloud - Page loading errors](https://stspg.io/htbhywsh92kj) | 2026-12-04 00:00 | 10h 28m | minor | — | 628 = 628 × 1 × 1.0 |
| 12 | cloudflare | [Cloudflare Observability Dashboard / API](https://www.cloudflarestatus.com/incidents/d8gph0w0uzdx) | 2026-12-04 12:52 | 2h 36m | minor | API, Dashboard | 562 = 156 × 2 × 1.8 |
| 13 | cloudflare | [Elevated R2 latency for North America region](https://www.cloudflarestatus.com/incidents/9g6zesv79jq6) | 2026-12-04 15:36 | 4h 17m | minor | R2 | 463 = 257 × 1 × 1.8 |
| 14 | openai | [Elevated errors in ChatGPT conversations](https://status.openai.com/incidents/01M944191D1M1Z7RX5S060K8Y5) | 2026-12-05 22:08 | 3h 20m | minor | — | 300 = 200 × 1 × 1.5 |
| 15 | cloudflare | [Elevated errors for R2 uploads in Eastern North America](https://www.cloudflarestatus.com/incidents/0s1hpgsin7u8) | 2026-12-01 23:54 | 2h 19m | major | R2 | 250 = 139 × 1 × 1.8 |
| 16 | cloudflare | [Network Performance Issues in Istanbul, Turkey](https://www.cloudflarestatus.com/incidents/nebo0t3d5ylv) | 2026-12-02 06:52 | 2h 8m | minor | Istanbul, Turkey - (IST) | 230 = 128 × 1 × 1.8 |
| 17 | cloudflare | [Network Performance Issues in Seoul, South Korea](https://www.cloudflarestatus.com/incidents/16xh271yzdvu) | 2026-12-01 00:00 | 2h 6m | minor | Seoul, South Korea - (ICN) | 227 = 126 × 1 × 1.8 |
| 18 | github | [Increased latency for GitHub notifications](https://stspg.io/y5qt5d0rtsxh) | 2026-12-01 21:27 | 1h 45m | major | — | 158 = 105 × 1 × 1.5 |
| 19 | openai | [Elevated errors in ChatGPT](https://status.openai.com/incidents/01M8Q3A3E2TK4QGQPWT2TBS7YZ) | 2026-11-30 20:45 | 51m | major | — | 76 = 51 × 1 × 1.5 |
| 20 | github | [Disruption with some GitHub services](https://stspg.io/44r0zc0cdyxh) | 2026-12-03 11:29 | 28m | critical | Copilot AI Model Providers | 42 = 28 × 1 × 1.5 |
| 21 | grafana | [Partial Read Path Outage For Cloud Profiles](https://stspg.io/dz62pfrry836) | 2026-12-03 20:53 | 25m | major | AWS US East (VA) - prod-us-east-3 | 25 = 25 × 1 × 1.0 |

Score is duration in minutes, times component count, times vendor weight.

## Timelines

### 1. openai — Intermittent errors starting and resuming Codex Cloud tasks

- URL: https://status.openai.com/incidents/01M917EE0Y1DMFPWYC5PNV4KP1
- Started: 2026-12-04 19:10 UTC
- Resolved: 2026-12-07 17:38 UTC
- Duration: 2d 22h 27m
- Impact: none, status: resolved
- Components: —
- Canonical incident: [ci-43448b85bc92bef114f19b1d](#ci-43448b85bc92bef114f19b1d)

- `2026-12-04 19:10` **investigating** — We’re investigating intermittent errors when starting or resuming Codex Cloud tasks.
- `2026-12-04 19:40` **monitoring** — Codex Cloud is currently operating normally. We’re monitoring for a recurrence of the intermittent errors that affected starting and resuming cloud tasks. We’re also working on changes to reduce the likelihood and impact of a recurrence.
- `2026-12-07 17:38` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 2. digitalocean — Managed Kubernetes Worker Node Connectivity

- URL: https://stspg.io/v5c1nmrzf8v3
- Started: 2026-12-03 13:03 UTC
- Resolved: 2026-12-05 23:57 UTC
- Duration: 2d 10h 54m
- Impact: minor, status: resolved
- Components: Cloud Firewall, Global
- Canonical incident: [ci-f13e2be049fcf9693667c245](#ci-f13e2be049fcf9693667c245)

- `2026-12-03 13:03` **investigating** — Our Engineering team is currently investigating an issue affecting Managed Kubernetes clusters. Customers may experience connectivity issues with newly provisioned worker nodes, impacting workload deployments and scaling operations. We are actively investigating and working to mitigate the impact. We will share further updates as more information becomes available. We apologize for the inconvenience and will provide further updates as more information becomes available.
- `2026-12-03 19:16` **monitoring** — Our Engineering team has implemented a fix to restore connectivity for newly provisioned Managed Kubernetes worker nodes. Further investigation confirmed that the disruption also affected Droplets added to tag-based Cloud Firewalls and team creation operations. Customers should no longer experience connectivity failures with newly provisioned Managed Kubernetes worker nodes or errors when adding Droplets to tag-based Cloud Firewalls or creating teams. Operations are returning to normal, and our Engineering team is monitoring the affected systems to ensure continued stability. If you continue to experience unexpected behavior, please open a ticket with our Support team through the Cloud Control Panel. We appreciate your patience and will provide another update once full recovery has been confirmed.
- `2026-12-05 23:57` **resolved** — As of approximately 19:11 UTC on December 3, 2026, Managed Kubernetes worker-node connectivity, tag-based Cloud Firewall updates, and team creation have returned to normal operation. From approximately 10:24 UTC to 19:11 UTC on December 3, customers may have experienced connectivity issues with newly provisioned Managed Kubernetes worker nodes, delays applying tag-based Cloud Firewall rules to Droplets, and errors creating teams. The disruption was related to an internal service issue that interrupted resource-tag event processing. Our Engineering team has confirmed that services are operating normally. We apologize for any inconvenience this may have caused. If you continue to experience unexpected behavior, please open a support ticket so our team can investigate further.

### 3. circleci — Issues with loading pipeline data

- URL: https://stspg.io/24z0y8jyls4w
- Started: 2026-12-04 15:01 UTC
- Resolved: 2026-12-05 00:54 UTC
- Duration: 9h 53m
- Impact: minor, status: resolved
- Components: CircleCI API, CircleCI Insights, CircleCI UI, CircleCI Webhooks, Notifications & Status Updates, Pipelines & Workflows, Smarter Testing
- Canonical incident: [ci-124909c2d47c4d53f8fd2c0f](#ci-124909c2d47c4d53f8fd2c0f)

- `2026-12-04 15:01` **investigating** — We are currently having an issue with loading pipeline data. Some pages may be slow when trying to view pipeline data (jobs and pipelines). We are investigating the issue and will share more details when we have them.
- `2026-12-04 15:22` **identified** — We have identified the issue, and are working to resolve it. No work is being lost, just some slowness in reading the data.
- `2026-12-04 15:59` **identified** — Update: We are currently investigating performance issues ingesting data into, and reading data out of, our underlying storage provider. Your workload statuses are delayed, but submitted workloads are still being successfully executed. Please do not retry your workloads. Impacted systems include reading from: - pipeline data - job data - test analytics - credit usage Delayed: - transactional notifications (slack and email) - outbound webhooks Note: Commit statuses and checks are NOT delayed
- `2026-12-04 16:16` **identified** — We are seeing recovery. We have scaled up the underlying data provider infrastructure and are now seeing delays up to 15 minutes in: reading: - pipeline data - job data - test analytics - credit usage sending outbound notifications: - transactional notifications (slack and email) - outbound webhooks
- `2026-12-04 16:56` **identified** — We are continuing to monitor and seeing signs of recovery. Submitted workloads are still being successfully executed without delay. The system is working through its backlog, continuing to lead to delays as much as 15 minutes in: reading: - pipeline data - job data - test analytics - credit usage sending outbound notifications delayed up to 45mins: - transactional notifications (slack and email) - outbound webhooks It is trending towards recovery.
- `2026-12-04 17:29` **identified** — We are continuing to monitor and seeing signs of recovery. Submitted workloads are still being successfully executed without delay. The system is working through its backlog, continuing to lead to delays as much as 15 minutes in: reading: - pipeline data - job data - test analytics - credit usage sending outbound notifications delayed up to 45mins: - transactional notifications (slack and email) - outbound webhooks It is trending towards recovery.
- `2026-12-04 18:09` **identified** — We are continuing to investigate and work on recovery. Submitted workloads are still being successfully executed without delay. Commit statuses and checks are being sent without delay. The system is working through its backlog, continuing to lead to delays as much as 30 minutes in: reading: - pipeline data - job data - test analytics - credit usage sending outbound notifications delayed up to 45mins: - transactional notifications (slack and email) - outbound webhooks
- `2026-12-04 18:53` **identified** — We are continuing to work on recovery. Our internal data processing is still working through a backlog, and delays are currently larger than what we previously estimated. We do not have an estimated time of recovery yet. What to expect: - Submitted workloads (pipelines, workflows and jobs) are still being executed. - Pipeline, workflow and job data may appear in CircleCI with a delay of up to approximately 2 hours. Your work may be running even though it is not yet visible in the UI or API. - Workflows waiting on manual approval may not be visible yet, so they cannot be approved from the UI until they appear. - Links to workflows or jobs (for example from VCS checks) may redirect to the CircleCI home page until the data is available. - Transactional notifications (Slack and email) and outbound webhooks are delayed by up to approximately 2 hours. - Commit statuses and checks are NOT delayed. We have rolled out a change to help the backlog clear faster and are monitoring its effect. Next update in 30 minutes, or sooner if anything changes.
- `2026-12-04 20:08` **identified** — We are continuing to work on recovery. Our internal data processing is still working through a backlog, and delays remain significant. We do not have an estimated time of recovery yet. Delays of up to approximately 2 hours are currently affecting: - Pipeline, workflow and job data, test analytics and credit usage visible in CircleCI - Transactional notifications (Slack and email) and outbound webhooks These delays have begun to decrease slowly, but could change as recovery continues. What to expect: Submitted workloads are still being executed even if they are not yet visible. Commit statuses and checks in your VCS are NOT delayed. We have made changes to our processing systems and are seeing more work complete. We are continuing to work on speeding up recovery. Next update in 30 minutes, or sooner if anything changes.
- `2026-12-04 21:04` **identified** — We have implemented some mitigations and are actively working through the backlog of work. Average delays in updates are down to approximately 45 minutes and reducing. All other expectations remain the same and pipelines continue to run successfully. We will update again in 30 minutes or sooner if we get more clarity on expected recovery time.
- `2026-12-04 21:13` **identified** — We have implemented some mitigations and are actively working through the backlog of work. Average delays in updates are down to approximately 45 minutes and reducing. All other expectations remain the same and pipelines continue to run successfully. We will update again in 30 minutes or sooner if we get more clarity on expected recovery time.
- `2026-12-04 21:47` **identified** — Our backlog of work continues to reduce with the following impacts: - Pipelines pages, MCP results, and API responses are now current. - VCS statuses remain current as has been the case throughout this incident. - Test Analytics and Resource Usage reporting remain delayed but recovering. - Notifications via email and our newer slack integration are delayed by approximately 30 mins and we are actively working to reduce that. We will update again in roughly 30 mins.
- `2026-12-04 22:22` **identified** — Emails and slack updates via our new integration remain delayed with an increase to roughly 80 mins. All other systems and interfaces are current and behaving as expected. Pipelines continue to be executed in a timely fashion. We are currently deploying a mitigation to accelerate processing of the remaining notifications and will continue to post as we see the impact of that change. We will update again in 30 mins or sooner.
- `2026-12-04 23:06` **identified** — Email and slack updates are catching up quickly and delay is now below 10 mins. All other systems and interfaces are current and behaving as expected. Pipelines continue to be executed in a timely fashion. We will update again in 30 mins or sooner.
- `2026-12-04 23:43` **identified** — Email and slack updates are now fully recovered. Outbound webhooks remain delayed. We are working through the webhook backlog now. Outbound webhooks were not noted in our last couple updates but have been delayed during that time. All other systems and interfaces are current and behaving as expected. Pipelines continue to be executed in a timely fashion. We will update again in 30 mins or sooner.
- `2026-12-05 00:04` **monitoring** — Outbound webhooks have recovered and all systems and interfaces are behaving as expected. We will monitor for any further issues and update again in 30 minutes to confirm resolution.
- `2026-12-05 00:54` **resolved** — This incident is now resolved. All systems are operating normally, and email, Slack and outbound webhooks are being sent successfully. Some outbound webhooks were not sent during this incident and will not be resent. If you are missing a downstream action that depends on one, rerun the affected workflow to trigger it. We thank you for your patience while our engineers worked to resolve this issue. Summary: From approximately 14:50 UTC on Dec 4 to 00:00 UTC on Dec 5, we experienced delays in several areas: - Pipeline, workflow and job data, test analytics and resource usage were delayed in the UI, API and reporting. Pipeline pages were current again by about 21:45 UTC. - Email and Slack notifications and outbound webhooks were delayed by more than 2 hours at the peak. Email and Slack recovered by about 23:40 UTC, and outbound webhooks by about 00:00 UTC. - Submitted workloads continued to run throughout, no pipeline or build data was lost, and commit statuses and checks were not delayed.

### 4. cloudflare — Network Performance Issues in Dallas–Fort Worth

- URL: https://www.cloudflarestatus.com/incidents/90i6uc320kvj
- Started: 2026-12-02 18:57 UTC
- Resolved: 2026-12-03 19:11 UTC
- Duration: 1d 0h 14m
- Impact: minor, status: resolved
- Components: Network
- Canonical incident: [ci-82383b509e112b89852ee6dc](#ci-82383b509e112b89852ee6dc)

- `2026-12-02 18:57` **investigating** — Cloudflare is investigating issues with network performance in DFW datacenter. We are working to analyze and mitigate this problem. More updates to follow shortly.
- `2026-12-02 18:58` **identified** — The issue has been identified and a fix is being implemented.
- `2026-12-02 19:48` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-12-03 19:11` **resolved** — This incident has been resolved.

### 5. openai — Elevated error rates in the Agents API

- URL: https://status.openai.com/incidents/01M91KSA0G2CSC3N9HSRBXSWJC
- Started: 2026-12-04 22:46 UTC
- Resolved: 2026-12-05 19:20 UTC
- Duration: 20h 34m
- Impact: major, status: resolved
- Components: —
- Canonical incident: [ci-18d4ebaee24afed52b570530](#ci-18d4ebaee24afed52b570530)

- `2026-12-04 22:46` **investigating** — We’re investigating elevated error rates affecting requests to the Agents API.
- `2026-12-04 23:16` **investigating** — We’re continuing to investigate elevated error rates in the Agents API. We’ll update as we know more.
- `2026-12-04 23:47` **investigating** — We’re continuing to investigate elevated error rates in the Agents API. We’ll update as we know more.
- `2026-12-05 00:29` **monitoring** — We’ve applied a mitigation and error rates in the Agents API have decreased. We’re monitoring to make sure the improvement holds.
- `2026-12-05 19:20` **resolved** — All affected services are operating normally again as of 4:30 PM PST 12/4. We’re sorry for the disruption, and we appreciate your patience.

### 6. cloudflare — Network Performance Issues in Dallas and Amsterdam

- URL: https://www.cloudflarestatus.com/incidents/ocom6bohjq7l
- Started: 2026-12-03 18:25 UTC
- Resolved: 2026-12-04 01:56 UTC
- Duration: 7h 30m
- Impact: minor, status: resolved
- Components: Amsterdam, Netherlands - (AMS), Dallas, United States - (DFW)
- Canonical incident: [ci-012e1152b683758c3d400e46](#ci-012e1152b683758c3d400e46)

- `2026-12-03 18:25` **identified** — Cloudflare has identified issues with network performance in Dallas and Amsterdam region. We are working to mitigate this problem. More updates to follow shortly.
- `2026-12-03 20:34` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-12-04 01:56` **resolved** — This incident has been resolved.

### 7. github — Incident with Webhooks and Actions

- URL: https://stspg.io/1vhl5mtky7g3
- Started: 2026-12-02 16:26 UTC
- Resolved: 2026-12-02 20:51 UTC
- Duration: 4h 25m
- Impact: critical, status: resolved
- Components: Actions, Issues, Pull Requests, Webhooks
- Canonical incident: [ci-81046242075b337543eace4e](#ci-81046242075b337543eace4e)

- `2026-12-02 16:26` **investigating** — We are investigating reports of degraded performance for Actions and Webhooks
- `2026-12-02 16:29` **investigating** — We are investigating delays with Webhooks and Actions workflows.
- `2026-12-02 16:34` **investigating** — Actions is experiencing degraded availability. We are continuing to investigate.
- `2026-12-02 16:50` **investigating** — Actions is experiencing degraded availability. We are continuing to investigate.
- `2026-12-02 16:55` **investigating** — Issues is experiencing degraded performance. We are continuing to investigate.
- `2026-12-02 17:02` **investigating** — We are experiencing degraded performance for GitHub Actions and Notifications, and delays for webhooks, code scanning, Projects, and fine-grained personal access token creation. Some Actions workflow runs may be delayed or fail to start. We have identified a database-related cause and are working on mitigation. We will provide another update within 30 minutes.
- `2026-12-02 17:38` **investigating** — We are deploying a fix for delays affecting GitHub Actions, webhooks, Notifications, Issues, Projects and personal access token creation. Some Actions workflow runs may still be delayed or fail to start, and search results in Issues and Projects may be out of date. Impact to GitHub Enterprise Cloud with Data Residency has been mitigated. We will provide another update within 30 minutes.
- `2026-12-02 17:42` **investigating** — Pull Requests is experiencing degraded performance. We are continuing to investigate.
- `2026-12-02 18:13` **investigating** — We are adding capacity to address the underlying cause of delays affecting GitHub Actions, Notifications, webhooks, Issues, Projects, pull requests and Slack integration. Some background work has been temporarily paused to prevent loss and will be processed once service recovers, so you may see delays before it catches up. Some Actions workflow runs may still be delayed or fail to start. We will provide another update within 30 minutes.
- `2026-12-02 18:23` **investigating** — We identified a cascading failure that caused delays across GitHub Actions, Notifications, webhooks, Issues, Projects, pull requests and Slack integration, and we have applied a mitigation. We are gradually allowing traffic back and are seeing recovery. Paused background work will be processed as service recovers, so some delays may continue while it catches up. We will share an estimated time to resolution as soon as we have one.
- `2026-12-02 18:48` **investigating** — Webhook deliveries have recovered. We are continuing to recover GitHub Actions and Notifications, and some lower-priority Actions processing remains temporarily paused to speed up recovery, so some workflow runs may be delayed. Issues, Projects, pull requests and dashboards may show delayed updates while background work catches up. We will provide another update within 30 minutes.
- `2026-12-02 19:08` **investigating** — Webhooks is operating normally.
- `2026-12-02 19:12` **monitoring** — The degradation affecting Actions, Issues and Pull Requests has been mitigated. We are monitoring to ensure stability.
- `2026-12-02 19:25` **investigating** — Most affected services have recovered, including GitHub Actions, webhooks, code scanning, Issues, Projects, pull requests and dashboards. Notifications are still impacted and we are actively working on recovery. Some workflow-triggering events, including push and pull request events, were not processed during the incident and cannot be replayed automatically. Customers may need to repeat the triggering action by pushing a new commit, updating the pull request, or manually re-running the workflow where applicable. We will provide another update within 30 minutes.
- `2026-12-02 19:52` **investigating** — GitHub Actions has fully recovered, and most other affected services are recovering. Notifications are still delayed, and we are gradually restoring notification processing. Some workflow-triggering events from earlier in the incident were not processed and may need to be repeated by pushing a new commit, updating the pull request, or re-running the workflow. We will provide another update within 30 minutes.
- `2026-12-02 20:31` **investigating** — Notifications are now recovering and we are processing the backlog of delayed notifications. Other affected services, including GitHub Actions, have recovered. Some workflow-triggering events from earlier in the incident were not processed and may need to be repeated by pushing a new commit, updating the pull request, or re-running the workflow. We will provide another update within 30 minutes.
- `2026-12-02 20:51` **resolved** — This incident has been resolved. Thank you for your patience and understanding as we addressed this issue. A detailed root cause analysis will be shared as soon as it is available.

### 8. cloudflare — Increased latency and errors for Workflows, Pages, and Workers Builds in WNAM

- URL: https://www.cloudflarestatus.com/incidents/u03uuo520xhp
- Started: 2026-12-05 14:08 UTC
- Resolved: 2026-12-05 16:55 UTC
- Duration: 2h 47m
- Impact: minor, status: resolved
- Components: Pages, Workers Builds, Workflows
- Canonical incident: [ci-68849c383942df27407cefbe](#ci-68849c383942df27407cefbe)

- `2026-12-05 14:08` **investigating** — We are seeing Increased latency and errors for Workflows in Western North America region (WNAM). We are currently investigating this issue.
- `2026-12-05 14:50` **investigating** — We are seeing increased latency and errors for Workflows in the Western North America region (WNAM). Additionally, some users of Pages and Workers Builds may experience errors when starting builds. We are still investigating this issue.
- `2026-12-05 16:55` **resolved** — This incident has been resolved.

### 9. grafana — Grafana Assistant - Some Dashboard Searches Return No Results

- URL: https://stspg.io/hhypdzwll214
- Started: 2026-12-01 18:13 UTC
- Resolved: 2026-12-01 21:55 UTC
- Duration: 3h 42m
- Impact: minor, status: resolved
- Components: AWS Germany - prod-eu-west-2, AWS US East - prod-us-east-0, AWS US East - prod-us-east-3, GCP US Central - prod-us-central-0
- Canonical incident: [ci-c0c9426e9fab4574b209f6b8](#ci-c0c9426e9fab4574b209f6b8)

- `2026-12-01 18:13` **identified** — We’ve identified an issue where Grafana Assistant dashboard searches return no results for some Grafana Cloud stacks, even when matching dashboards exist. Standard Grafana dashboard search is not affected. We’re validating a fix and will post an update once it’s rolling out. Next update by 20:11 UTC.
- `2026-12-01 20:22` **identified** — We are still validating the fix for the Grafana Assistant dashboard search issue and will post an update once it’s rolling out. Next update by 22:11 UTC.
- `2026-12-01 21:55` **resolved** — A fix has been fully rolled out and dashboard searches are returning results as expected.

### 10. cloudflare — R2 elevated 500 errors

- URL: https://www.cloudflarestatus.com/incidents/w4ln07q2sqx0
- Started: 2026-11-30 06:00 UTC
- Resolved: 2026-11-30 12:41 UTC
- Duration: 6h 41m
- Impact: minor, status: resolved
- Components: R2
- Canonical incident: [ci-38a7bc02c46dc11431d737c7](#ci-38a7bc02c46dc11431d737c7)

- `2026-11-30 14:08` **resolved** — Cloudflare has resolved an issue that caused elevated rates of 500 errors in South Asia on 30 November from 06:00 to 12:41 UTC. Services have returned to normal operation during this time.

### 11. grafana — Grafana Cloud - Page loading errors

- URL: https://stspg.io/htbhywsh92kj
- Started: 2026-12-04 00:00 UTC
- Resolved: 2026-12-04 10:28 UTC
- Duration: 10h 28m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-e31db5f3daebf55c60f0f0da](#ci-e31db5f3daebf55c60f0f0da)

- `2026-12-04 00:00` **investigating** — We observed multiple reports of intermittent loading errors on Grafana Cloud pages for customer instances. The time of impact lasted from approximately 2026-12-03 20:28 UTC to 22:28 UTC. This incident is currently under investigation.
- `2026-12-04 09:01` **investigating** — We are continuing to investigate the issue.
- `2026-12-04 10:28` **resolved** — Between approximately 20:28 UTC and 22:28 UTC on 2026-12-03, some Grafana Cloud pages failed to load for customer instances. The issue has not recurred since then, and this incident is now resolved.

### 12. cloudflare — Cloudflare Observability Dashboard / API

- URL: https://www.cloudflarestatus.com/incidents/d8gph0w0uzdx
- Started: 2026-12-04 12:52 UTC
- Resolved: 2026-12-04 15:29 UTC
- Duration: 2h 36m
- Impact: minor, status: resolved
- Components: API, Dashboard
- Canonical incident: [ci-19c3e53d00252db555809e19](#ci-19c3e53d00252db555809e19)

- `2026-12-04 12:52` **investigating** — Cloudflare is investigating issues with Cloudflare Observability product and related APIs. These issues do not affect the serving of cached files via the Cloudflare CDN, other security features at the Cloudflare Edge, or Workers functionality. Customers using the Observability pages on the Dashboard / Cloudflare APIs are impacted as requests might fail and/or errors may be displayed.
- `2026-12-04 15:29` **resolved** — This incident has been resolved.

### 13. cloudflare — Elevated R2 latency for North America region

- URL: https://www.cloudflarestatus.com/incidents/9g6zesv79jq6
- Started: 2026-12-04 15:36 UTC
- Resolved: 2026-12-04 19:54 UTC
- Duration: 4h 17m
- Impact: minor, status: resolved
- Components: R2
- Canonical incident: [ci-dc4c7551d6cecfebe1afbf10](#ci-dc4c7551d6cecfebe1afbf10)

- `2026-12-04 15:36` **investigating** — Cloudflare is investigating an issue resulting in elevated R2 upstream latency affecting the North America region (WNAM/ENAM). Users may experience increased response times when interacting with R2 storage in this location.
- `2026-12-04 19:15` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-12-04 19:54` **resolved** — This incident has been resolved.

### 14. openai — Elevated errors in ChatGPT conversations

- URL: https://status.openai.com/incidents/01M944191D1M1Z7RX5S060K8Y5
- Started: 2026-12-05 22:08 UTC
- Resolved: 2026-12-06 01:29 UTC
- Duration: 3h 20m
- Impact: minor, status: resolved
- Components: —
- Canonical incident: [ci-b812acced3cfa6a1ec1bc826](#ci-b812acced3cfa6a1ec1bc826)

- `2026-12-05 22:08` **investigating** — We’re investigating elevated error rates affecting some ChatGPT conversations.
- `2026-12-05 22:25` **monitoring** — Error rates for ChatGPT conversations have decreased after mitigation. We’re monitoring to make sure the improvement holds.
- `2026-12-06 01:29` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 15. cloudflare — Elevated errors for R2 uploads in Eastern North America

- URL: https://www.cloudflarestatus.com/incidents/0s1hpgsin7u8
- Started: 2026-12-01 23:54 UTC
- Resolved: 2026-12-02 02:14 UTC
- Duration: 2h 19m
- Impact: major, status: resolved
- Components: R2
- Canonical incident: [ci-ee6b3a4c963048806bc2840b](#ci-ee6b3a4c963048806bc2840b)

- `2026-12-01 23:54` **investigating** — Cloudflare is investigating an increase in errors for Cloudflare R2. Some requests to write objects (for example PutObject and UploadPart) to buckets located in Eastern North America are failing with HTTP 500 or 503 errors, and some requests are slower than normal. Retrying failed requests is likely to succeed. We are working to resolve the issue and will provide an update as soon as more information is available.
- `2026-12-02 01:29` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-12-02 02:14` **resolved** — This incident has been resolved.

### 16. cloudflare — Network Performance Issues in Istanbul, Turkey

- URL: https://www.cloudflarestatus.com/incidents/nebo0t3d5ylv
- Started: 2026-12-02 06:52 UTC
- Resolved: 2026-12-02 09:01 UTC
- Duration: 2h 8m
- Impact: minor, status: resolved
- Components: Istanbul, Turkey - (IST)
- Canonical incident: [ci-a10bc117d6088d9687647d06](#ci-a10bc117d6088d9687647d06)

- `2026-12-02 06:52` **investigating** — Cloudflare is investigating issues with Network Performance in Istanbul, Turkey (IST). We are working to analyze and mitigate this problem. More updates to follow shortly.
- `2026-12-02 07:18` **identified** — The issue has been identified and a fix is being implemented.
- `2026-12-02 07:32` **monitoring** — A fix has been implemented and we are monitoring the results.
- `2026-12-02 09:01` **resolved** — This incident has been resolved.

### 17. cloudflare — Network Performance Issues in Seoul, South Korea

- URL: https://www.cloudflarestatus.com/incidents/16xh271yzdvu
- Started: 2026-12-01 00:00 UTC
- Resolved: 2026-12-01 02:06 UTC
- Duration: 2h 6m
- Impact: minor, status: resolved
- Components: Seoul, South Korea - (ICN)
- Canonical incident: [ci-e305c35f057e53f190bce537](#ci-e305c35f057e53f190bce537)

- `2026-12-01 02:24` **resolved** — Between 2026-12-01 00:00 UTC and 2026-12-01 02:06 UTC, customers may have experienced increased latency for traffic connectivity to Seoul, South Korea. This issue is now resolved

### 18. github — Increased latency for GitHub notifications

- URL: https://stspg.io/y5qt5d0rtsxh
- Started: 2026-12-01 21:27 UTC
- Resolved: 2026-12-01 23:12 UTC
- Duration: 1h 45m
- Impact: major, status: resolved
- Components: —
- Canonical incident: [ci-da85400a3365d755ac5a73f2](#ci-da85400a3365d755ac5a73f2)

- `2026-12-01 21:27` **investigating** — We are investigating reports of impacted performance for some GitHub services.
- `2026-12-01 21:30` **investigating** — We’re investigating increased latency affecting GitHub notifications. We’ll share updates as we learn more.
- `2026-12-01 22:07` **investigating** — We’re continuing to investigate increased latency affecting GitHub notifications. Updates will be provided as we learn more.
- `2026-12-01 22:51` **investigating** — We identified the source of increased GitHub notifications latency and are implementing a mitigation. We will provide another update as more progress is available.
- `2026-12-01 23:12` **investigating** — The issue causing increased latency for GitHub notifications has been resolved, and service has returned to normal.
- `2026-12-01 23:12` **resolved** — This incident has been resolved. Thank you for your patience and understanding as we addressed this issue. A detailed root cause analysis will be shared as soon as it is available.

### 19. openai — Elevated errors in ChatGPT

- URL: https://status.openai.com/incidents/01M8Q3A3E2TK4QGQPWT2TBS7YZ
- Started: 2026-11-30 20:45 UTC
- Resolved: 2026-11-30 21:37 UTC
- Duration: 51m
- Impact: major, status: resolved
- Components: —
- Canonical incident: [ci-96151b78799ee299308d121d](#ci-96151b78799ee299308d121d)

- `2026-11-30 20:45` **investigating** — We’re investigating elevated errors affecting ChatGPT conversations and ChatGPT Work. Some voice conversations may also fail to save to chat history.
- `2026-11-30 20:47` **investigating** — We’re investigating a potential issue for the listed services and checking how it affects users. We’ll share an update when we know more.
- `2026-11-30 21:09` **monitoring** — We’ve applied a mitigation, and ChatGPT conversation error rates have improved. We’re monitoring recovery and continuing to investigate errors in ChatGPT Work and issues saving voice conversations to chat history.
- `2026-11-30 21:11` **monitoring** — We’ve applied a mitigation, and error rates for ChatGPT conversations have decreased. We’re monitoring the affected services to confirm recovery.
- `2026-11-30 21:37` **resolved** — All affected services are operating normally again. We’re sorry for the disruption, and we appreciate your patience.

### 20. github — Disruption with some GitHub services

- URL: https://stspg.io/44r0zc0cdyxh
- Started: 2026-12-03 11:29 UTC
- Resolved: 2026-12-03 11:57 UTC
- Duration: 28m
- Impact: critical, status: resolved
- Components: Copilot AI Model Providers
- Canonical incident: [ci-cdf0c323b8d3df48c9a685bb](#ci-cdf0c323b8d3df48c9a685bb)

- `2026-12-03 11:29` **investigating** — We are investigating reports of degraded availability for Copilot AI Model Providers
- `2026-12-03 11:39` **investigating** — We are investigating elevated error rates affecting GitHub Copilot requests using the MAI Code 2 model. Initial findings suggest that high volumes of uncached input tokens are contributing to capacity constraints and request failures. Our engineering team is actively working on mitigations to reduce the impact and restore service reliability. We will provide further updates as our investigation progresses.
- `2026-12-03 11:43` **investigating** — Copilot AI Model Providers is experiencing degraded availability. We are continuing to investigate.
- `2026-12-03 11:49` **investigating** — Copilot AI Model Providers is experiencing degraded performance. We are continuing to investigate.
- `2026-12-03 11:53` **investigating** — Error rates affecting MAI Code 2 have declined significantly and are now near normal. We’re continuing to monitor for sustained recovery.
- `2026-12-03 11:56` **monitoring** — The degradation affecting Copilot AI Model Providers has been mitigated. We are monitoring to ensure stability.
- `2026-12-03 11:57` **resolved** — This incident has been resolved. Thank you for your patience and understanding as we addressed this issue. A detailed root cause analysis will be shared as soon as it is available.

### 21. grafana — Partial Read Path Outage For Cloud Profiles

- URL: https://stspg.io/dz62pfrry836
- Started: 2026-12-03 20:53 UTC
- Resolved: 2026-12-03 21:18 UTC
- Duration: 25m
- Impact: major, status: resolved
- Components: AWS US East (VA) - prod-us-east-3
- Canonical incident: [ci-3ea524c0b87f0ee0a9b60cf9](#ci-3ea524c0b87f0ee0a9b60cf9)

- `2026-12-03 20:53` **investigating** — We are experiencing a partial outage affecting Grafana Cloud Profiles queries in prod-us-east-3. Customers on this cluster may see errors or timeouts when querying their profiles. Next update by 21:55UTC
- `2026-12-03 21:05` **monitoring** — We have identified the cause and applied changes to the affected cluster. We are seeing Cloud Profiles queries in prod-us-east-3 recover, and we are monitoring to confirm stability. Next update by 22:05 UTC
- `2026-12-03 21:18` **resolved** — This incident has been resolved.

## Below threshold (31)

- `cloudflare` [Cloudflare Tunnel, Cloudflare One Appliance and Cloudflare One Client Registration Issues](https://www.cloudflarestatus.com/incidents/wmdkamb5j18j) — 1h 16m
- `anthropic` [Delays in the arrival of purchased Claude credits](https://stspg.io/k6j638b4nthq) — 1h 13m
- `cloudflare` [Network Performance Issues in Helsinki](https://www.cloudflarestatus.com/incidents/2t8v134lo6g8) — 1h 52m
- `github` [Intermittent Issues with Release Downloads](https://stspg.io/f3bpwqxlk6tb) — 1h 40m
- `cloudflare` [Elevated R2 and Stream Error Rates in Tel Aviv](https://www.cloudflarestatus.com/incidents/pjdo8v7olx8x) — 1h 20m
- `github` [Incident with Actions](https://stspg.io/ty2lj8g7ps5q) — 1h 29m
- `openai` [Delayed sign-in verification in ChatGPT](https://status.openai.com/incidents/01M94FTRJS73YW2AP7XEB4WSES) — 1h 24m
- `openai` [Elevated errors with ChatGPT conversations](https://status.openai.com/incidents/01M8T24AK7PJH9Z9TBXH58SY6X) — 1h 15m
- `cloudflare` [Workers for Platforms deploy errors in Wrangler](https://www.cloudflarestatus.com/incidents/8xps7rlanp4j) — 59m
- `cloudflare` [Network Performance Issues in Eastern North America](https://www.cloudflarestatus.com/incidents/9dgc2jxsnhbv) — 52m
- `cloudflare` [R2 elevated 500 errors](https://www.cloudflarestatus.com/incidents/41yg9vcjbt2a) — 51m
- `cloudflare` [Cloudflare Dashboard and API errors](https://www.cloudflarestatus.com/incidents/9lpxs06u3wc2) — 25m
- `cloudflare` [Cloudflare Workers API errors during script uploads](https://www.cloudflarestatus.com/incidents/zjz0mjlrqcm1) — 16m
- `grafana` [Degraded Query Performance for Grafana Cloud Logs in GCP Belgium](https://stspg.io/fm1ly1m8f7jk) — 1h 23m
- `openai` [Degraded performance with Dots and Chat](https://status.openai.com/incidents/01M8SCPQM8AA90GBT7FDYV7M0Q) — 55m
- `cloudflare` [Elevated R2 errors for buckets in Western North America](https://www.cloudflarestatus.com/incidents/nkg8k3b47m44) — 45m
- `openai` [Errors viewing API usage](https://status.openai.com/incidents/01M8R1HB3Z8JBC95KCZCD4DBJA) — 45m
- `github` [Disruption with some GitHub services](https://stspg.io/y9p49lzj0f3f) — 42m
- `github` [Temporary degradation of Copilot Connectors (Preview)](https://stspg.io/g5s9k33j80fq) — 41m
- `grafana` [Logs: Degraded performance of Alert Rules.](https://stspg.io/9dnd6g88gl16) — 58m
- `openai` [Elevated errors with ChatGPT conversations and Codex thread creation and resumption](https://status.openai.com/incidents/01M8S0Z6V5Y4DN225ZCHTWNE3Z) — 34m
- `cloudflare` [Elevated R2 error rates in Dar es Salaam](https://www.cloudflarestatus.com/incidents/hy3lj647bygg) — 14m
- `cloudflare` [Cloudflare Pages and Workers Builds Outage](https://www.cloudflarestatus.com/incidents/8jwcgfoyvpej) — 10m
- `cloudflare` [Elevated R2 errors in Tel Aviv region](https://www.cloudflarestatus.com/incidents/o8s8o1hjhjmi) — 16m
- `cloudflare` [Network Performance Issues in Western North America](https://www.cloudflarestatus.com/incidents/7a387ufsxmo3) — 15m
- `github` [Disruption with some GitHub services](https://stspg.io/pf9wn8kj0jh1) — 15m
- `cloudflare` [Cloudflare Analytics API Increased Latency](https://www.cloudflarestatus.com/incidents/9j0v2pfm08sk) — 11m
- `cloudflare` [Cloudflare Workers API Availabiity](https://www.cloudflarestatus.com/incidents/24in41ymi5yy) — 9m
- `cloudflare` [Issues with Sending Email on recent workers paid accounts](https://www.cloudflarestatus.com/incidents/d9zakjmbx6h6) — 6m
- `cloudflare` [Network Performance Issues in Paris, France](https://www.cloudflarestatus.com/incidents/sq6rtkl7zldz) — 5m
- `openai` [Elevated errors when loading or resuming conversations in ChatGPT Work and Codex](https://status.openai.com/incidents/01M8PEZ6ST0071XMVZ4067FTR0) — unknown

## Identity and evidence

Source record paths refer to the preserved vendor archive. Unconfirmed candidates remain separate.

<a id="ci-43448b85bc92bef114f19b1d"></a>

- Canonical ID: `ci-43448b85bc92bef114f19b1d` (1 source records).
  - [openai/01M917EE0Y1DMFPWYC5PNV4KP1](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M917EE0Y1DMFPWYC5PNV4KP1
- Start time basis: `vendor_reported`.

<a id="ci-f13e2be049fcf9693667c245"></a>

- Canonical ID: `ci-f13e2be049fcf9693667c245` (1 source records).
  - [digitalocean/xwt4pl9m092s](../../data/2026/W49/digitalocean.json); vendor URL: https://stspg.io/v5c1nmrzf8v3
- Start time basis: `vendor_reported`.

<a id="ci-124909c2d47c4d53f8fd2c0f"></a>

- Canonical ID: `ci-124909c2d47c4d53f8fd2c0f` (1 source records).
  - [circleci/jd568lzt1ryg](../../data/2026/W49/circleci.json); vendor URL: https://stspg.io/24z0y8jyls4w
- Start time basis: `vendor_reported`.

<a id="ci-82383b509e112b89852ee6dc"></a>

- Canonical ID: `ci-82383b509e112b89852ee6dc` (1 source records).
  - [cloudflare/90i6uc320kvj](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/90i6uc320kvj
- Start time basis: `vendor_reported`.

<a id="ci-18d4ebaee24afed52b570530"></a>

- Canonical ID: `ci-18d4ebaee24afed52b570530` (1 source records).
  - [openai/01M91KSA0G2CSC3N9HSRBXSWJC](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M91KSA0G2CSC3N9HSRBXSWJC
- Start time basis: `vendor_reported`.

<a id="ci-012e1152b683758c3d400e46"></a>

- Canonical ID: `ci-012e1152b683758c3d400e46` (1 source records).
  - [cloudflare/ocom6bohjq7l](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/ocom6bohjq7l
- Start time basis: `vendor_reported`.

<a id="ci-81046242075b337543eace4e"></a>

- Canonical ID: `ci-81046242075b337543eace4e` (1 source records).
  - [github/121bhnw0ptrb](../../data/2026/W49/github.json); vendor URL: https://stspg.io/1vhl5mtky7g3
- Start time basis: `vendor_reported`.

<a id="ci-68849c383942df27407cefbe"></a>

- Canonical ID: `ci-68849c383942df27407cefbe` (1 source records).
  - [cloudflare/u03uuo520xhp](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/u03uuo520xhp
- Start time basis: `vendor_reported`.

<a id="ci-c0c9426e9fab4574b209f6b8"></a>

- Canonical ID: `ci-c0c9426e9fab4574b209f6b8` (1 source records).
  - [grafana/tkg63t287h4c](../../data/2026/W49/grafana.json); vendor URL: https://stspg.io/hhypdzwll214
- Start time basis: `vendor_reported`.

<a id="ci-38a7bc02c46dc11431d737c7"></a>

- Canonical ID: `ci-38a7bc02c46dc11431d737c7` (1 source records).
  - [cloudflare/w4ln07q2sqx0](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/w4ln07q2sqx0
- Start time basis: `vendor_reported`.

<a id="ci-e31db5f3daebf55c60f0f0da"></a>

- Canonical ID: `ci-e31db5f3daebf55c60f0f0da` (1 source records).
  - [grafana/0sk9q611b3gm](../../data/2026/W49/grafana.json); vendor URL: https://stspg.io/htbhywsh92kj
- Start time basis: `vendor_reported`.

<a id="ci-19c3e53d00252db555809e19"></a>

- Canonical ID: `ci-19c3e53d00252db555809e19` (1 source records).
  - [cloudflare/d8gph0w0uzdx](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/d8gph0w0uzdx
- Start time basis: `vendor_reported`.

<a id="ci-b10a8e7f82362b2fe06651da"></a>

- Canonical ID: `ci-b10a8e7f82362b2fe06651da` (1 source records).
  - [cloudflare/wmdkamb5j18j](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/wmdkamb5j18j
- Start time basis: `vendor_reported`.

<a id="ci-dc4c7551d6cecfebe1afbf10"></a>

- Canonical ID: `ci-dc4c7551d6cecfebe1afbf10` (1 source records).
  - [cloudflare/9g6zesv79jq6](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/9g6zesv79jq6
- Start time basis: `vendor_reported`.

<a id="ci-b812acced3cfa6a1ec1bc826"></a>

- Canonical ID: `ci-b812acced3cfa6a1ec1bc826` (1 source records).
  - [openai/01M944191D1M1Z7RX5S060K8Y5](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M944191D1M1Z7RX5S060K8Y5
- Start time basis: `vendor_reported`.

<a id="ci-ee6b3a4c963048806bc2840b"></a>

- Canonical ID: `ci-ee6b3a4c963048806bc2840b` (1 source records).
  - [cloudflare/0s1hpgsin7u8](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/0s1hpgsin7u8
- Start time basis: `vendor_reported`.

<a id="ci-a10bc117d6088d9687647d06"></a>

- Canonical ID: `ci-a10bc117d6088d9687647d06` (1 source records).
  - [cloudflare/nebo0t3d5ylv](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/nebo0t3d5ylv
- Start time basis: `vendor_reported`.

<a id="ci-e305c35f057e53f190bce537"></a>

- Canonical ID: `ci-e305c35f057e53f190bce537` (1 source records).
  - [cloudflare/16xh271yzdvu](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/16xh271yzdvu
- Start time basis: `vendor_reported`.

<a id="ci-305cfb8d083decae1145e422"></a>

- Canonical ID: `ci-305cfb8d083decae1145e422` (1 source records).
  - [anthropic/fm226sc92blq](../../data/2026/W49/anthropic.json); vendor URL: https://stspg.io/k6j638b4nthq
- Start time basis: `vendor_reported`.

<a id="ci-907462f4baf14b24a75d0cb3"></a>

- Canonical ID: `ci-907462f4baf14b24a75d0cb3` (1 source records).
  - [cloudflare/2t8v134lo6g8](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/2t8v134lo6g8
- Start time basis: `vendor_reported`.

<a id="ci-da85400a3365d755ac5a73f2"></a>

- Canonical ID: `ci-da85400a3365d755ac5a73f2` (1 source records).
  - [github/r2ffm5ty5sfc](../../data/2026/W49/github.json); vendor URL: https://stspg.io/y5qt5d0rtsxh
- Start time basis: `vendor_reported`.

<a id="ci-423f1b72edde8e14483d2262"></a>

- Canonical ID: `ci-423f1b72edde8e14483d2262` (1 source records).
  - [github/6j7gctcffjyj](../../data/2026/W49/github.json); vendor URL: https://stspg.io/f3bpwqxlk6tb
- Start time basis: `vendor_reported`.

<a id="ci-f3bb5101a8fb74a5f9060551"></a>

- Canonical ID: `ci-f3bb5101a8fb74a5f9060551` (1 source records).
  - [cloudflare/pjdo8v7olx8x](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/pjdo8v7olx8x
- Start time basis: `vendor_reported`.

<a id="ci-1e508a28ac6feb3d309873dc"></a>

- Canonical ID: `ci-1e508a28ac6feb3d309873dc` (1 source records).
  - [github/v78mpshn6902](../../data/2026/W49/github.json); vendor URL: https://stspg.io/ty2lj8g7ps5q
- Start time basis: `vendor_reported`.

<a id="ci-694f218f426d8ce36133344d"></a>

- Canonical ID: `ci-694f218f426d8ce36133344d` (1 source records).
  - [openai/01M94FTRJS73YW2AP7XEB4WSES](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M94FTRJS73YW2AP7XEB4WSES
- Start time basis: `vendor_reported`.

<a id="ci-3a62132ed4a67d651c615e59"></a>

- Canonical ID: `ci-3a62132ed4a67d651c615e59` (1 source records).
  - [openai/01M8T24AK7PJH9Z9TBXH58SY6X](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M8T24AK7PJH9Z9TBXH58SY6X
- Start time basis: `vendor_reported`.

<a id="ci-563c682a967ab8f76e6cc5ff"></a>

- Canonical ID: `ci-563c682a967ab8f76e6cc5ff` (1 source records).
  - [cloudflare/8xps7rlanp4j](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/8xps7rlanp4j
- Start time basis: `vendor_reported`.

<a id="ci-311d4aa376807ea18cea6cfd"></a>

- Canonical ID: `ci-311d4aa376807ea18cea6cfd` (1 source records).
  - [cloudflare/9dgc2jxsnhbv](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/9dgc2jxsnhbv
- Start time basis: `vendor_reported`.

<a id="ci-e2111010e10881c1905fb5fb"></a>

- Canonical ID: `ci-e2111010e10881c1905fb5fb` (1 source records).
  - [cloudflare/41yg9vcjbt2a](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/41yg9vcjbt2a
- Start time basis: `vendor_reported`.

<a id="ci-93a9ab5a4b9aca97767e503c"></a>

- Canonical ID: `ci-93a9ab5a4b9aca97767e503c` (1 source records).
  - [cloudflare/9lpxs06u3wc2](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/9lpxs06u3wc2
- Start time basis: `vendor_reported`.

<a id="ci-b66377063a5219cb61c35339"></a>

- Canonical ID: `ci-b66377063a5219cb61c35339` (1 source records).
  - [cloudflare/zjz0mjlrqcm1](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/zjz0mjlrqcm1
- Start time basis: `vendor_reported`.

<a id="ci-6f04f5bf18d31b91b6f4ef2e"></a>

- Canonical ID: `ci-6f04f5bf18d31b91b6f4ef2e` (1 source records).
  - [grafana/tkbqh1y1rhpf](../../data/2026/W49/grafana.json); vendor URL: https://stspg.io/fm1ly1m8f7jk
- Start time basis: `vendor_reported`.

<a id="ci-702f570d1363e5140220692e"></a>

- Canonical ID: `ci-702f570d1363e5140220692e` (1 source records).
  - [openai/01M8SCPQM8AA90GBT7FDYV7M0Q](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M8SCPQM8AA90GBT7FDYV7M0Q
- Start time basis: `vendor_reported`.

<a id="ci-4d3cfb461fb8b6208f1be5bf"></a>

- Canonical ID: `ci-4d3cfb461fb8b6208f1be5bf` (1 source records).
  - [cloudflare/nkg8k3b47m44](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/nkg8k3b47m44
- Start time basis: `vendor_reported`.

<a id="ci-96151b78799ee299308d121d"></a>

- Canonical ID: `ci-96151b78799ee299308d121d` (1 source records).
  - [openai/01M8Q3A3E2TK4QGQPWT2TBS7YZ](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M8Q3A3E2TK4QGQPWT2TBS7YZ
- Start time basis: `vendor_reported`.

<a id="ci-b4bfb71cd3606f430ececac1"></a>

- Canonical ID: `ci-b4bfb71cd3606f430ececac1` (1 source records).
  - [openai/01M8R1HB3Z8JBC95KCZCD4DBJA](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M8R1HB3Z8JBC95KCZCD4DBJA
- Start time basis: `vendor_reported`.

<a id="ci-163774746bd4aa623353b031"></a>

- Canonical ID: `ci-163774746bd4aa623353b031` (1 source records).
  - [github/fz3np48rbd0h](../../data/2026/W49/github.json); vendor URL: https://stspg.io/y9p49lzj0f3f
- Start time basis: `vendor_reported`.

<a id="ci-dc868f6d91b71e2ab68da885"></a>

- Canonical ID: `ci-dc868f6d91b71e2ab68da885` (1 source records).
  - [github/q0dkk20h8d4g](../../data/2026/W49/github.json); vendor URL: https://stspg.io/g5s9k33j80fq
- Start time basis: `vendor_reported`.

<a id="ci-eb6f2f493268f1420d2d187a"></a>

- Canonical ID: `ci-eb6f2f493268f1420d2d187a` (1 source records).
  - [grafana/ngf5pjbzldbh](../../data/2026/W49/grafana.json); vendor URL: https://stspg.io/9dnd6g88gl16
- Start time basis: `vendor_reported`.

<a id="ci-67deb2df03e56a754d83982e"></a>

- Canonical ID: `ci-67deb2df03e56a754d83982e` (1 source records).
  - [openai/01M8S0Z6V5Y4DN225ZCHTWNE3Z](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M8S0Z6V5Y4DN225ZCHTWNE3Z
- Start time basis: `vendor_reported`.

<a id="ci-97aac3086d2e3d7d54f9d233"></a>

- Canonical ID: `ci-97aac3086d2e3d7d54f9d233` (1 source records).
  - [cloudflare/hy3lj647bygg](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/hy3lj647bygg
- Start time basis: `vendor_reported`.

<a id="ci-cdf0c323b8d3df48c9a685bb"></a>

- Canonical ID: `ci-cdf0c323b8d3df48c9a685bb` (1 source records).
  - [github/1hp0szvgfvx1](../../data/2026/W49/github.json); vendor URL: https://stspg.io/44r0zc0cdyxh
- Start time basis: `vendor_reported`.

<a id="ci-25f265f2207eb8365d7eedd8"></a>

- Canonical ID: `ci-25f265f2207eb8365d7eedd8` (1 source records).
  - [cloudflare/8jwcgfoyvpej](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/8jwcgfoyvpej
- Start time basis: `vendor_reported`.

<a id="ci-742c6ee3f72f0d3c9dedae51"></a>

- Canonical ID: `ci-742c6ee3f72f0d3c9dedae51` (1 source records).
  - [cloudflare/o8s8o1hjhjmi](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/o8s8o1hjhjmi
- Start time basis: `vendor_reported`.

<a id="ci-80e9f4de88c140f02f05063c"></a>

- Canonical ID: `ci-80e9f4de88c140f02f05063c` (1 source records).
  - [cloudflare/7a387ufsxmo3](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/7a387ufsxmo3
- Start time basis: `vendor_reported`.

<a id="ci-3ea524c0b87f0ee0a9b60cf9"></a>

- Canonical ID: `ci-3ea524c0b87f0ee0a9b60cf9` (1 source records).
  - [grafana/12dbhc8pn8ky](../../data/2026/W49/grafana.json); vendor URL: https://stspg.io/dz62pfrry836
- Start time basis: `vendor_reported`.

<a id="ci-fd8a55f870ea4d12853e3907"></a>

- Canonical ID: `ci-fd8a55f870ea4d12853e3907` (1 source records).
  - [github/4vb3myg6142y](../../data/2026/W49/github.json); vendor URL: https://stspg.io/pf9wn8kj0jh1
- Start time basis: `vendor_reported`.

<a id="ci-307ac0f297cc47e09954c160"></a>

- Canonical ID: `ci-307ac0f297cc47e09954c160` (1 source records).
  - [cloudflare/9j0v2pfm08sk](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/9j0v2pfm08sk
- Start time basis: `vendor_reported`.

<a id="ci-645ba8e7eb29942924a00414"></a>

- Canonical ID: `ci-645ba8e7eb29942924a00414` (1 source records).
  - [cloudflare/24in41ymi5yy](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/24in41ymi5yy
- Start time basis: `vendor_reported`.

<a id="ci-eaf3cce0c4305adfe7513274"></a>

- Canonical ID: `ci-eaf3cce0c4305adfe7513274` (1 source records).
  - [cloudflare/d9zakjmbx6h6](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/d9zakjmbx6h6
- Start time basis: `vendor_reported`.

<a id="ci-4cac6cc352eab448f5d74c40"></a>

- Canonical ID: `ci-4cac6cc352eab448f5d74c40` (1 source records).
  - [cloudflare/sq6rtkl7zldz](../../data/2026/W49/cloudflare.json); vendor URL: https://www.cloudflarestatus.com/incidents/sq6rtkl7zldz
- Start time basis: `vendor_reported`.

<a id="ci-af2da5acdf8651b1431ba32d"></a>

- Canonical ID: `ci-af2da5acdf8651b1431ba32d` (1 source records).
  - [openai/01M8PEZ6ST0071XMVZ4067FTR0](../../data/2026/W49/openai.json); vendor URL: https://status.openai.com/incidents/01M8PEZ6ST0071XMVZ4067FTR0
- Start time basis: `vendor_reported`.
- Warning: Vendor resolved_at precedes started_at; duration is unknown, score uses zero duration; decision:unknown-duration-openai-01M8PEZ6ST0071XMVZ4067FTR0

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
