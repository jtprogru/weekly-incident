"""Render the last collect attempt without fetching or re-running reconciliation."""

import html
import json
import os
import subprocess
from pathlib import Path


report = Path('reports/collect')
report.mkdir(parents=True, exist_ok=True)
result = report / 'result.json'
data = json.loads(result.read_text()) if result.exists() else {}
plan = data.pop('failed_plan', None)
if plan is not None:
    (report / 'plan.json').write_text(json.dumps(plan, indent=2) + '\n')
    result.write_text(json.dumps(data, indent=2) + '\n')


def text(value):
    # External IDs must not introduce HTML or new lines in GitHub output files.
    return html.escape(' '.join(str(value).split())[:120])


def label(d):
    return f"{text(', '.join(d['members']))}: {text(d['code'])}"


published = os.environ['PUBLISHED'] == 'yes'
failed = os.environ['OUTCOME'] == 'failure'
issues = data.get('diagnostics', [])
errors = [d for d in issues if d['severity'] == 'error']
warnings = [d for d in issues if d['severity'] == 'warning']
summary = ['## Collection report', '', '| Metric | Value |', '|---|---|']
if data.get('sources_total'):
    summary.append(f"| Available sources | {data['sources_ok']}/{data['sources_total']} |")
for key in ('source_records', 'canonical_incidents', 'timestamp_anomalies',
            'blocking_conflicts', 'source_saved', 'canonical_saved'):
    summary.append(f"| {key} | {data.get(key, 'not evaluated')} |")
summary.append(f'| Git publication | {published} |')
if issues:
    summary.extend(['', '### Data quality', '', '<pre>'])
    for d in issues[:100]:
        summary.append(f"{d['severity']} {text(d['canonical_id'])} {label(d)} "
                       f"({text(d['started_at'])} → {text(d.get('resolved_at', '—'))})")
    if len(issues) > 100:
        summary.append('See result.json for the full list.')
    summary.append('</pre>')

outputs = {}
if warnings:
    outputs['warnings'] = 'yes'
if failed:
    if not published:
        reason = 'No confirmed Git publication. Check the source save and push steps.'
    elif errors:
        reason = f"Sources published; {data['blocking_conflicts']} blocking groups. " + '; '.join(map(label, errors[:2]))
    elif not data.get('canonical_saved'):
        reason = 'Sources published; canonical reconciliation or write failed. See collect log.'
    else:
        reason = 'Archive published; check the source failure threshold and collect log.'
    outputs['failure'] = reason
    summary.extend(['', '<pre>', reason, '</pre>'])
elif published and data.get('canonical_saved') and 'timestamp_anomalies' in data:
    # The checkout may have been reset on retry. Compare with that attempt's parent.
    current = {(d['members'][0], d['code']) for d in warnings}
    try:
        before = json.loads(subprocess.check_output(['git', 'show', os.environ['BASE'] + ':data/canonical/incidents.json']))
        previous = {(c['members'][0], code) for c in before if c.get('duration_unknown')
                    and not c.get('field_decisions', {}).get('duration_unknown') for code in c['warnings']}
    except (subprocess.CalledProcessError, json.JSONDecodeError, KeyError, TypeError, IndexError):
        summary.append('\nPrevious canonical view unavailable; new-warning alerts suppressed.')
        previous = current
    new = [d for d in warnings if (d['members'][0], d['code']) not in previous]
    if new:
        outputs['alert'] = f'{len(new)} new: ' + '; '.join(map(label, new[:3]))
    if previous - current:
        summary.extend(['', '### No longer flagged', '', '<pre>'])
        summary.extend(text(key) for key, _ in sorted(previous - current)[:100])
        summary.append('</pre>')

body = '\n'.join(summary) + '\n'
(report / 'summary.md').write_text(body)
with open(os.environ['GITHUB_STEP_SUMMARY'], 'a') as f:
    f.write(body)
with open(os.environ['GITHUB_OUTPUT'], 'a') as f:
    for key, value in outputs.items():
        print(f'{key}={value}', file=f)
