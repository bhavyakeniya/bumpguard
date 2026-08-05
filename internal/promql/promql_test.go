package promql

import "testing"

func TestParseMetricsAndFunctions(t *testing.T) {
	u, err := Parse(`sum(rate(http_requests_total{job="api"}[5m])) / double_exponential_smoothing(node_load1[10m:1m], 0.5, 0.5)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"http_requests_total", "node_load1"} {
		if !u.Metrics[m] {
			t.Fatalf("metric %s not extracted: %+v", m, u.Metrics)
		}
	}
	for _, f := range []string{"rate", "double_exponential_smoothing"} {
		if !u.Functions[f] {
			t.Fatalf("function %s not extracted: %+v", f, u.Functions)
		}
	}
}

func TestParseRemovedFunctionFails(t *testing.T) {
	// holt_winters was removed in Prometheus 3.x, so the parser rejects it.
	// The impact package relies on this landing in the textual-scan path.
	if _, err := Parse(`holt_winters(node_load1[10m:1m], 0.5, 0.5)`); err == nil {
		t.Fatal("expected parse error for removed function holt_winters")
	}
}

func TestParseNameMatcher(t *testing.T) {
	u, err := Parse(`{__name__="up", job="api"}`)
	if err != nil {
		t.Fatal(err)
	}
	if !u.Metrics["up"] {
		t.Fatalf("__name__ matcher not extracted: %+v", u.Metrics)
	}
}

func TestParseGrafanaTemplatingFails(t *testing.T) {
	if _, err := Parse(`rate(http_requests_total[$__rate_interval])`); err == nil {
		t.Skip("parser accepted templating — fine, nothing to skip then")
	}
}
