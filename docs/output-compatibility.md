# Output compatibility

Use `-format json` for automation. Pin the CLI release in CI and keep its [report schema](../schema/prmaven-report.schema.json) alongside the job that reads the report.

## Commands, streams and exit codes

`fails` (the default) and `why` analyze local Maven artifacts without provider credentials or network access. Keep the [documented commands](usage.md), flag meanings and defaults compatible across upgrades.

- `-project` defaults to the current directory. `-module` narrows findings by module path or artifact ID. The module list and report count still describe the analyzed project.
- Text is the default. `-format json` selects one JSON report. New formats require explicit selection.
- Reports go to stdout unless `-output` selects a file. Diagnostics go to stderr. A file creation failure does not redirect the report back to stdout.

| Exit | Meaning | Consumer action |
| --- | --- | --- |
| 0 | Analysis completed with no findings, or help/version succeeded. | Expect a report only for analysis commands. |
| 1 | Analysis found issues, or analysis or output failed. | Check diagnostics and validate this run's report before using the findings. |
| 2 | Invalid usage. | Check the command and flags. |

For example, `prmaven why -project demo/multi-module-failure -format json` exits 1 with two findings. Running against `demo/no-failure` with an output path whose parent is missing also exits 1, with a diagnostic and no report. Use a fresh output path per run so a previous report cannot mask an error.

## What can change

| Change | Compatibility expectation |
| --- | --- |
| Adjust text wording or spacing | Review the [deterministic output](deterministic-output.md) and update affected golden files with the change. Scripts should read JSON. |
| Add an optional JSON field | Existing reports stay valid. Readers should tolerate absent optional fields and ignore unknown keys. |
| Add a value to a closed enum | Review existing validators and consumers with exhaustive switches. For example, a new `confidence` value would fail the current schema. |
| Remove, rename or repurpose a field, change its type, or make it required | Treat this as a breaking change, including when the key stays the same but its meaning changes. |

Preserve the [JSON contract](json-contract.md) for `Report`, `Summary`, `Module` and `Finding`. Keep finding IDs stable for unchanged evidence, use slash-separated paths and allow `projectRoot` to vary by checkout. Read object members by name. The CLI emits deterministic ordering, but a reader should tolerate reordered keys.

## Deprecation before v1.0.0

During `v0.x`, prefer an additive migration. For example, introduce a replacement field alongside the old one and let readers fall back to the old field while they support both versions.

1. Identify the affected command, flag, exit code, stream or field in the issue and PR. Explain who needs to change their integration.
2. Document the replacement, an old-to-new example and the affected versions in the relevant guide and [release notes](release.md). Keep any warning out of the JSON report.
3. Test both the existing use case and the replacement with local fixtures. Update the schema, examples and golden output together where applicable.
4. If a break is unavoidable, call it out explicitly before release and give migration instructions. A deprecation notice alone does not set a removal date.
