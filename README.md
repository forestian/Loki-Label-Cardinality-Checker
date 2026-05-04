# loki-label-cardinality-checker

`loki-label-checker` is a local Go CLI that scans Loki-related configuration files and warns about risky log label choices before they reach production.

Loki label design is critical. Labels are indexed, so dynamic values such as request IDs, user IDs, session IDs, trace IDs, pod UIDs, container IDs, IP addresses, full paths, and URLs can create high cardinality. High-cardinality labels can increase storage usage, slow queries, and make Loki expensive or unstable to operate.

## Build

```sh
go build -o loki-label-checker .
```

Run from source:

```sh
go run . version
go run . check --file examples/promtail-bad.yaml
```

## Install from GitHub Releases

Download a prebuilt binary from the GitHub Releases page.

Linux/macOS:

```sh
tar -xzf <archive>.tar.gz
chmod +x loki-label-checker
./loki-label-checker version
```

Windows:

Download the Windows archive, extract it, and run:

```powershell
loki-label-checker.exe version
```

## Commands

```sh
loki-label-checker version
loki-label-checker check --file examples/promtail-bad.yaml
loki-label-checker check --dir ./configs
loki-label-checker check --file examples/alloy-bad.alloy --format markdown --output report.md
loki-label-checker check --dir ./configs --fail-on-risk high
```

## Check Flags

| Flag | Default | Description |
|---|---|---|
| `--file` |  | Scan one file |
| `--dir` |  | Scan a directory recursively |
| `--format` | `text` | Output format: `text`, `json`, or `markdown` |
| `--output` |  | Write the report to a file |
| `--fail-on-risk` | `none` | Exit non-zero for `low`, `medium`, or `high` threshold matches |
| `--component` | `auto` | Component: `auto`, `promtail`, `alloy`, `loki`, or `generic` |

Exactly one of `--file` or `--dir` is required.

## Output Examples

Text:

```text
Loki Label Cardinality Checker

Scanned files: 1
Findings: 4

Summary:
- High risk: 3
- Medium risk: 1
- Low risk: 0
```

JSON:

```json
{
  "scanned_files": 1,
  "summary": {
    "high": 3,
    "medium": 1,
    "low": 0
  },
  "findings": []
}
```

Markdown:

```markdown
# Loki Label Cardinality Checker

## Summary

| Risk | Count |
|---|---:|
| High | 3 |
| Medium | 1 |
| Low | 0 |
```

Markdown output is designed to work well in GitHub PR comments.

## Fail On Risk

`--fail-on-risk` controls the process exit code after the report is printed or written.

| Value | Behavior |
|---|---|
| `none` | Never fail due to risk findings |
| `low` | Fail on any low, medium, or high risk finding |
| `medium` | Fail on any medium or high risk finding |
| `high` | Fail on any high risk finding |

## Supported Config Types

- `.yaml`
- `.yml`
- `.alloy`
- `.river`
- `.json`

## Component Detection

By default, `--component auto` infers the component from file names and content:

- `promtail` or `pipeline_stages` means Promtail
- `.alloy`, `.river`, `alloy`, or `loki.process` means Alloy
- `loki` and `limits_config` means Loki
- otherwise the scanner uses generic detection

## Risky Labels

High-risk labels include request, trace, session, user, IP, URL/path, pod UID, and container ID values.

Medium-risk labels include pod, container, instance, host, node, file, stream, and endpoint values.

Low-risk labels such as `cluster`, `namespace`, `app`, `service`, `job`, `environment`, `team`, `level`, and `severity` are usually acceptable when values are bounded and stable. The MVP avoids spamming reports with low-risk informational findings.

## Safe Label Recommendations

Prefer stable, low-cardinality labels:

- `cluster`
- `namespace`
- `app`
- `service`
- `job`
- `environment`
- `team`
- `level`
- `severity`

For high-cardinality values:

- Do not promote the value to a Loki label.
- Keep it inside the log body.
- Query with LogQL filter expressions when needed.
- Consider structured metadata if applicable.
- Keep labels low-cardinality and stable.

## Limitations

- The tool is local-file based and deterministic.
- It does not call Loki, Grafana, Kubernetes, Helm, or cloud APIs.
- Alloy and River files are scanned as text, not parsed with a full River parser.
- Loki server config rarely defines extracted labels directly, so findings are intentionally conservative.
- The scanner uses heuristics and may need local tuning for unusual configuration styles.

## Roadmap

- GitHub Action support
- GitHub PR comment output
- Helm chart scanning
- Kubernetes ConfigMap scanning
- Loki API cardinality analysis
- Grafana Cloud integration
