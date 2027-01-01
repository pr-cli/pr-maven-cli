# CI Artifact Directory Fixture Contract

A CI job often checks out source and downloads Maven reports into separate directories. The Stage 3 fixtures for [#93](https://github.com/pr-cli/pr-maven-cli/issues/93) test whether those reports can still identify the correct module and reproduce the same failure.

The current CLI scans a single project directory. The separate artifact input belongs to [#36](https://github.com/pr-cli/pr-maven-cli/issues/36). No CI account, archive download, Maven installation or provider client is needed to exercise the fixtures.

## Mirrored reports

Start with [the multi-module failure demo](../demo/multi-module-failure). In a temporary directory, copy the POMs into `source/` and the XML files into `artifacts/`, keeping their paths relative to the demo root.

```text
source/
  pom.xml
  payment-api/pom.xml
  payment-core/pom.xml
artifacts/
  payment-api/target/failsafe-reports/TEST-dev.prmaven.demo.PaymentApiIT.xml
  payment-core/target/surefire-reports/TEST-dev.prmaven.demo.PaymentRoundingTest.xml
```

Use the source reactor as the authority for module paths. Here the modules are `.`, `payment-api` and `payment-core`. A POM packaged with the reports cannot add a source module.

| Input | Expected result |
| --- | --- |
| Original demo | Three modules, two reports and two findings |
| Source alone | Three modules, zero reports and zero findings |
| Mirrored Failsafe report | `payment-api` and `mvn -pl payment-api -am -Dit.test=PaymentApiIT verify` |
| Mirrored Surefire report | `payment-core` and `mvn -pl payment-core -am -Dtest=PaymentRoundingTest test` |

[The layout test](../pkg/prmaven/ci_artifact_fixture_test.go) exercises source discovery and artifact parsing separately. It checks that each relative report path maps to a discovered source module and that each finding keeps its original ID and reproduction command. This is a parser-level check. It does not require a new CLI flag.

```sh
go test ./pkg/prmaven -run 'TestCIArtifactFixtureLayout|TestFixtureIntegrity' -v
```

## Mapping cases for the separate input

For each case, start in a fresh temporary directory. Discover the source modules once. Match the **entire** module prefix of an artifact-relative path after removing a recognized report suffix. Normalize path separators to `/` in expectations. Keep the full nested module path for Maven's `-pl` argument, even when the POM's artifact ID differs.

A second source fixture can declare `billing/client` and `support/client` in its root POM, with artifact IDs `billing-client` and `support-client`. Reuse the same sanitized Surefire XML in both modules. In the table, `TEST-X.xml` stands for that file.

| Path under the artifact root | Expected mapping or diagnostic |
| --- | --- |
| `billing/client/target/surefire-reports/TEST-X.xml` | Exact module `billing/client` |
| `support/client/surefire-reports/TEST-X.xml` | The uploader dropped `target/` but retained the full module path. Expect `support/client`. |
| `billing/client/checkstyle-result.xml` | The uploader retained the module path and a known report name. Expect `billing/client`. |
| `target/surefire-reports/TEST-X.xml` | In a mirrored layout, the explicit root `target/` maps to `.`. The command omits `-pl`. |
| `client/surefire-reports/TEST-X.xml` | Ambiguous basename. Both source modules end in `client`. |
| `surefire-reports/TEST-X.xml` | A flattened upload lost the module prefix. No evidence that the root owns this report. |
| `removed/target/surefire-reports/TEST-X.xml` | Unknown source module, for example after a rename. |
| `job-7/billing/client/target/surefire-reports/TEST-X.xml` | Unknown prefix. Selecting `job-7/` as the artifact root makes the remaining path an exact match. |

For an ambiguous or unknown path, identify the relative path and reason in a diagnostic. Keep independent mapped findings. Never choose a module by directory enumeration order, class name, XML filename or the first matching basename. Suppress module-specific reproduction advice for unresolved input.

## Integration checks for #36

- Run the mirrored pair in both file creation orders. Expect the same sorted finding IDs, module paths and commands as the demo.
- Combine the two nested modules with one flattened report. Expect both mapped results to survive, with distinct IDs despite identical test names. Do not count the ambiguous copy as a third module failure.
- Test an empty artifact directory separately from a missing directory. An empty directory supplies no reports. An explicitly requested missing directory requires an input diagnostic.
- Keep `projectRoot` anchored to the source checkout. The [JSON contract](json-contract.md) defines `reportPath` relative to that checkout. With sibling roots, a physical relative path starts with `../artifacts/`. Do not silently reinterpret existing paths as artifact-relative or expose a CI worker's absolute paths in golden files.
- Re-run the existing single-root tests with no artifact input. Keep the text and JSON goldens unchanged.

Follow the [fixture guidelines](fixtures.md) for sanitized Maven 3.9.x reports. Keep generated copies under the test's temporary directory.
