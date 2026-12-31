# Internal Engineering Platform Integration

PR Maven CLI can be a local evidence-producing step in an internal build platform. The Stage 1 CLI reads Maven artifacts from disk and emits the same report contract whether it runs on a developer machine, a self-hosted CI runner, or inside a private build environment. It does not retrieve PR metadata from a provider or decide whether a PR should merge.

## Local Workstation

Install a version of `prmaven` using the [installation guide](installation.md), then run Maven in the project workspace. After the build, collect JSON without treating a finding as a malformed report:

```sh
report_dir=$(mktemp -d)
report="$report_dir/prmaven-report.json"
status=0
prmaven why -project . -format json -output "$report" || status=$?
printf 'Analyzer exit: %s\nReport: %s\n' "$status" "$report"
```

A fresh directory prevents a failed analysis from accidentally reusing an earlier report. Exit `0` means no findings, exit `1` means findings **or** an analysis/write failure, and exit `2` means invalid usage. A missing, incomplete, or invalid report is an analyzer failure, not evidence that Maven passed. See the [usage guide](usage.md) for the exit contract.

Validate the report against the matching release's [JSON Schema](../schema/prmaven-report.schema.json) with a locally installed Draft 2020-12 validator before ingesting it. For example, with Python available, an internal tool can group validated findings by module without relying on the text renderer:

```sh
python3 - "$report" <<'PY'
import json
import sys
from collections import Counter

with open(sys.argv[1], encoding="utf-8") as source:
    report = json.load(source)
counts = Counter(finding["modulePath"] for finding in report["findings"])
for module, count in sorted(counts.items()):
    print(f"{module}: {count}")
PY
```

Use the [JSON contract](json-contract.md) to consume fields; ignore additive unknown fields. `findings[].id` identifies evidence in the report, not a globally unique build or incident: associate results with your own repository, revision, and build identifier. Use the root-relative `modulePath` and `reportPath` rather than the absolute `projectRoot` as display or grouping keys.

## Self-Hosted CI Runner

Provision a pinned CLI and validator in the runner image or approved internal package mirror. Use an isolated workspace with the POMs and reports produced by the same Maven invocation. For example, in a shell step:

```sh
maven_status=0
mvn -B verify || maven_status=$?
report_dir=$(mktemp -d)
report="$report_dir/prmaven-report.json"
analyzer_status=0
prmaven why -project . -format json -output "$report" || analyzer_status=$?
printf 'Maven exit: %s; analyzer exit: %s\n' "$maven_status" "$analyzer_status"
printf 'Report candidate: %s\n' "$report"
exit "$maven_status"
```

Configure the CI system to collect the candidate path even if the build fails, and validate it before publishing an internal artifact or dashboard entry. Keep the analyzer status separate from the Maven status. In particular, zero findings in a valid report only means there were no supported findings in the available artifacts; compilation or infrastructure failures may not produce those artifacts. Missing or invalid JSON should produce an explicit unavailable/failed analysis state. The original Maven status remains the build gate. The [GitHub Actions example](../examples/github-actions/triage-maven-failures.yml) demonstrates the same separation on one provider; no provider API is required for the CLI itself.

## Privacy and Data Flow

- The CLI has no telemetry, provider token, AI-provider, or required network dependency during report analysis. Installing packages and running Maven may still access configured dependency repositories.
- Keep raw reports and output inside the organization until they have been reviewed according to its data-handling rules. Messages, reproduction commands, module names and `projectRoot` can expose internal paths or information present in source artifacts. Local processing does not automatically redact them.
- Enforce artifact access, retention, and any redaction in the surrounding platform. Treat report content as data: display reproduction commands for a developer to evaluate, rather than automatically executing them.
- Do not send reports to any external service merely because the CLI produces machine-readable output. An optional internal consumer is separate from the CLI; future native provider adapters are covered by the [integration scope](integrations.md).
