# bumpguard

**Upgrade preflight for your observability stack.**

Renovate tells you a new version exists. `bumpguard` tells you whether it's safe for *your* stack — before you merge.

```
$ bumpguard check prometheus --current v2.53.1 --min-release-age 14d

Current: v2.53.1   Target: v3.13.1 (released 26d ago — passes 14d stability gate)

Upgrade path crosses 41 release(s). Changelog entries needing review:

⚠ v3.0.0 — Tagged changes
    * [CHANGE] Remove deprecated storage.tsdb.allow-overlapping-blocks, alertmanager.timeout,
      and storage.tsdb.retention flags. #14640, #14643
    * [CHANGE] Scraping: normalize "le" and "quantile" label values upon ingestion. #15164
    ...
```

## Why

Every platform team fears the same upgrade: the new version is out, the changelog is long, and somewhere in there is the one line that breaks a dashboard, an alert, or a scrape config. Existing tools stop at "a new version exists" (Renovate, Dependabot) or cover only Kubernetes API deprecations (Pluto, Kubepug). Nobody cross-references a release's breaking changes against what **your stack actually uses**.

`bumpguard` will:

1. **Detect** the running version (live API or flag) and pick the newest release that passes a stability age gate (`--min-release-age 14d` — only versions that have survived contact with the rest of the world).
2. **Walk the upgrade path** and collect breaking changes from curated, machine-readable rule packs plus changelog analysis.
3. **Cross-check them against your stack** — e.g. Prometheus 3.x removes a metric → which Grafana dashboards and alert rules query it?
4. **Give a verdict**: `CLEAR` or `BLOCKED`, with the exact evidence. Exit codes are CI-friendly (0 clear, 1 blocked, 2 error). The final merge is always yours.

## Status

Early development — building in public.

- [x] Version resolution, GitHub release fetch, stability age gate
- [x] Changelog breaking-change extraction (display-only)
- [x] Rule packs (`metric_removed`, `flag_renamed`, …) with a curated Prometheus 3.0 pack
- [x] Grafana impact check: PromQL from dashboards, template variables & alert rules, parsed with Prometheus's own parser (textual fallback for queries the new grammar rejects)
- [x] Verdicts with CI-friendly exit codes: 0 CLEAR, 1 BLOCKED, 2 error
- [ ] Manifest/flag impact check
- [ ] `--json` output
- [ ] v0.1.0

## Install

```
go install github.com/bhavyakeniya/bumpguard@latest
```

## License

MIT
