# bumpguard

[![ci](https://github.com/bhavyakeniya/bumpguard/actions/workflows/ci.yaml/badge.svg)](https://github.com/bhavyakeniya/bumpguard/actions/workflows/ci.yaml)

**Upgrade preflight for your observability stack.**

Renovate tells you a new version exists. `bumpguard` tells you whether it's safe for *your* stack — before you merge.

```
$ bumpguard check prometheus --prom-url http://prometheus:9090 \
    --grafana-url http://grafana:3000 --manifest deploy.yaml

Current: v2.53.1   Target: v3.13.1 (released 26d ago — passes 14d stability gate)

Grafana impact (14 of 17 queries parsed; 3 matched by text scan only):
  ✗ BLOCKED  function holt_winters() renamed to double_exponential_smoothing() in v3.0.0
             → dashboard "Node Overview", panel "Load forecast"
             → alert rule "Load forecast burn"

Manifest impact (1 file(s) scanned):
  ✗ BLOCKED  flag --storage.tsdb.retention removed in v3.0.0
             → deploy.yaml:13

Behavior changes needing human review:
  ⚠ v3.0.0  "le" and "quantile" label values are normalized on ingestion ...

Verdict: BLOCKED — fix the findings above first. The merge is yours either way.
```

## Why

Every platform team fears the same upgrade: the new version is out, the changelog is long, and somewhere in there is the one line that breaks a dashboard, an alert, or a scrape config. Existing tools stop at "a new version exists" (Renovate, Dependabot) or cover only Kubernetes API deprecations (Pluto, Kubepug). Nobody cross-references a release's breaking changes against what **your stack actually uses**.

## How it works

1. **Detect** the running version (live Prometheus API or `--current`) and pick the newest release that passes a stability age gate (`--min-release-age 14d` — only versions that have survived contact with the rest of the world).
2. **Walk the upgrade path** and collect breaking changes from curated, machine-readable [rule packs](internal/rules/packs) — the same model Pluto uses for Kubernetes APIs, applied to application upgrades. Bring your own packs with `--rules-dir`.
3. **Cross-check them against your stack**:
   - `--grafana-url` — every PromQL expression in your dashboards, template variables, and alert rules, parsed with Prometheus's own parser. Queries the new grammar rejects (removed functions, Grafana templating) are text-scanned and flagged for manual verification instead of being silently skipped.
   - `--manifest` — your deployment YAML / config files, scanned for removed and renamed flags (understands comma-separated `--enable-feature` lists; won't confuse `--storage.tsdb.retention` with `--storage.tsdb.retention.time`).
4. **Verdict**: `CLEAR` or `BLOCKED` with the exact evidence (dashboard panel, alert rule name, file:line). Exit codes are CI-friendly: **0** clear, **1** blocked, **2** error. `--json` for machines. The final merge is always yours.

## Install

```
go install github.com/bhavyakeniya/bumpguard@latest
```

## Usage

```
bumpguard check prometheus \
  --prom-url http://prometheus:9090 \      # or --current v2.53.1
  --grafana-url http://grafana:3000 \      # token via $GRAFANA_TOKEN or --grafana-token
  --manifest k8s/prometheus.yaml \         # repeatable
  --min-release-age 14d \
  --json                                   # machine-readable report
```

Run it in CI before a version-bump PR merges: exit code 1 means the upgrade breaks something you actually use.

## Roadmap

- [x] Version resolution, stability age gate, changelog extraction
- [x] Rule packs with a curated Prometheus 3.0 pack
- [x] Grafana impact check (dashboards, template variables, alert rules)
- [x] Manifest/flag impact check with file:line evidence
- [x] `--json`, CI-friendly exit codes
- [ ] Loki & Thanos rule packs
- [ ] goreleaser binaries + brew tap
- [ ] Renovate-companion mode (run as a status check on version-bump PRs)

Rule packs are deliberately community-friendly: one YAML file per product version. PRs welcome.

## License

MIT
