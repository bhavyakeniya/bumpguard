package impact

import (
	"testing"

	"github.com/bhavyakeniya/bumpguard/internal/grafana"
	"github.com/bhavyakeniya/bumpguard/internal/rules"
)

var testRules = []rules.Rule{
	{Kind: rules.MetricRemoved, Names: []string{"old_metric_total"}, Check: rules.CheckGrafanaUsage, Version: "v3.0.0"},
	{Kind: rules.FunctionRenamed, From: "holt_winters", To: "double_exponential_smoothing", Check: rules.CheckGrafanaUsage, Version: "v3.0.0"},
	{Kind: rules.FlagRemoved, Names: []string{"--old-flag"}, Check: rules.CheckManifestArgs, Version: "v3.0.0"},
}

func TestGrafanaBlocksOnUsage(t *testing.T) {
	queries := []grafana.Query{
		{Expr: `sum(old_metric_total)`, Source: `dashboard "A", panel "1"`},
		{Expr: `holt_winters(node_load1[10m:1m], 0.5, 0.5)`, Source: `alert rule "smooth"`},
		{Expr: `up`, Source: `dashboard "B", panel "2"`},
	}
	findings, skipped := Grafana(testRules, queries)
	// holt_winters no longer parses under the 3.x parser: it must be caught
	// by the textual fallback, not silently skipped.
	if len(skipped) != 1 {
		t.Fatalf("want 1 unparseable query, got %d", len(skipped))
	}
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	if findings[0].Subject != "old_metric_total" || findings[0].Textual {
		t.Fatalf("unexpected first finding: %+v", findings[0])
	}
	if findings[1].Subject != "holt_winters" || !findings[1].Textual {
		t.Fatalf("holt_winters should be a textual finding: %+v", findings[1])
	}
}

func TestGrafanaCleanStack(t *testing.T) {
	findings, _ := Grafana(testRules, []grafana.Query{{Expr: "up", Source: "x"}})
	if len(findings) != 0 {
		t.Fatalf("clean stack produced findings: %+v", findings)
	}
}

func TestGrafanaSkipsUnparseable(t *testing.T) {
	queries := []grafana.Query{{Expr: `rate(foo[$__rate_interval])`, Source: "templated"}}
	findings, skipped := Grafana(testRules, queries)
	if len(findings) != 0 {
		t.Fatalf("unexpected findings: %+v", findings)
	}
	if len(skipped) != 1 {
		t.Fatalf("templated query should be reported as skipped, got %d", len(skipped))
	}
}

func TestGrafanaIgnoresManifestRules(t *testing.T) {
	queries := []grafana.Query{{Expr: "up", Source: "x"}}
	findings, _ := Grafana([]rules.Rule{testRules[2]}, queries)
	if len(findings) != 0 {
		t.Fatalf("manifest rule must not produce grafana findings: %+v", findings)
	}
}
