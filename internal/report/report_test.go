package report

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/bhavyakeniya/bumpguard/internal/impact"
	"github.com/bhavyakeniya/bumpguard/internal/rules"
)

func TestJSONShapeAndVerdict(t *testing.T) {
	r := &Report{
		Product:           "prometheus",
		Current:           "v2.53.1",
		Target:            "v3.13.1",
		TargetPublishedAt: time.Date(2026, 7, 10, 0, 0, 0, 0, time.UTC),
		MinReleaseAge:     "14d",
		GrafanaChecked:    true,
		QueriesTotal:      3,
		QueriesParsed:     2,
		Verdict:           Clear,
	}
	r.Add([]impact.Finding{{
		Rule:    rules.Rule{Kind: rules.FunctionRenamed, From: "holt_winters", To: "double_exponential_smoothing", Check: rules.CheckGrafanaUsage, Version: "v3.0.0"},
		Subject: "holt_winters",
		UsedBy:  []string{`dashboard "A", panel "1"`},
		Textual: true,
	}})

	if r.Verdict != Blocked {
		t.Fatalf("verdict = %s, want BLOCKED after findings", r.Verdict)
	}
	b, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var round map[string]any
	if err := json.Unmarshal(b, &round); err != nil {
		t.Fatal(err)
	}
	findings := round["findings"].([]any)
	f := findings[0].(map[string]any)
	if f["subject"] != "holt_winters" || f["renamed_to"] != "double_exponential_smoothing" || f["textual"] != true {
		t.Fatalf("unexpected finding json: %v", f)
	}
	if round["verdict"] != "BLOCKED" {
		t.Fatalf("verdict json = %v", round["verdict"])
	}
}

func TestJSONEmptyArraysNotNull(t *testing.T) {
	r := &Report{Verdict: Clear}
	b, err := r.JSON()
	if err != nil {
		t.Fatal(err)
	}
	var round map[string]any
	json.Unmarshal(b, &round)
	if _, ok := round["findings"].([]any); !ok {
		t.Fatalf("findings must be [] not null: %s", b)
	}
	if _, ok := round["review"].([]any); !ok {
		t.Fatalf("review must be [] not null: %s", b)
	}
}
