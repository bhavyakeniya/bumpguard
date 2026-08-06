// Package impact matches breaking-change rules against what the stack
// actually uses and produces the findings that decide the verdict.
package impact

import (
	"fmt"
	"regexp"

	"github.com/bhavyakeniya/bumpguard/internal/grafana"
	"github.com/bhavyakeniya/bumpguard/internal/promql"
	"github.com/bhavyakeniya/bumpguard/internal/rules"
)

// Finding is one rule that affects the stack, with evidence.
type Finding struct {
	Rule    rules.Rule
	Subject string   // the metric/function/flag that matched
	UsedBy  []string // where
	Textual bool     // matched by text scan because the query didn't parse
}

// Grafana runs every grafana_usage rule against the instance's queries.
//
// Queries the parser rejects are NOT ignored: Grafana templating breaks
// parsing, and so do the removed functions we're hunting for (the 3.x parser
// no longer knows holt_winters). Unparseable queries get a conservative
// word-boundary text scan instead, and matches are marked Textual so the
// report can say "verify manually". They are also returned in skipped.
func Grafana(rr []rules.Rule, queries []grafana.Query) (findings []Finding, skipped []grafana.Query) {
	type entry struct {
		usage  promql.Usage
		query  grafana.Query
		parsed bool
	}
	var entries []entry
	for _, q := range queries {
		u, err := promql.Parse(q.Expr)
		if err != nil {
			skipped = append(skipped, q)
			entries = append(entries, entry{query: q})
			continue
		}
		entries = append(entries, entry{usage: u, query: q, parsed: true})
	}

	for _, r := range rr {
		if r.Check != rules.CheckGrafanaUsage {
			continue
		}
		subjects := r.Names
		if r.From != "" {
			subjects = []string{r.From}
		}
		for _, subject := range subjects {
			word := regexp.MustCompile(`\b` + regexp.QuoteMeta(subject) + `\b`)
			var exact, textual []string
			for _, e := range entries {
				switch {
				case e.parsed && usageHit(r.Kind, e.usage, subject):
					exact = append(exact, e.query.Source)
				case !e.parsed && word.MatchString(e.query.Expr):
					textual = append(textual, e.query.Source)
				}
			}
			if len(exact) > 0 {
				findings = append(findings, Finding{Rule: r, Subject: subject, UsedBy: dedupe(exact)})
			}
			if len(textual) > 0 {
				findings = append(findings, Finding{Rule: r, Subject: subject, UsedBy: dedupe(textual), Textual: true})
			}
		}
	}
	return findings, skipped
}

func usageHit(kind string, u promql.Usage, subject string) bool {
	switch kind {
	case rules.MetricRemoved, rules.MetricRenamed:
		return u.Metrics[subject]
	case rules.FunctionRenamed:
		return u.Functions[subject]
	}
	return false
}

// Describe renders a one-line summary of a finding's rule.
func (f Finding) Describe() string {
	var s string
	switch f.Rule.Kind {
	case rules.MetricRemoved:
		s = fmt.Sprintf("metric %s removed in %s", f.Subject, f.Rule.Version)
	case rules.MetricRenamed:
		s = fmt.Sprintf("metric %s renamed to %s in %s", f.Subject, f.Rule.To, f.Rule.Version)
	case rules.FunctionRenamed:
		s = fmt.Sprintf("function %s() renamed to %s() in %s", f.Subject, f.Rule.To, f.Rule.Version)
	case rules.FlagRemoved:
		s = fmt.Sprintf("flag %s removed in %s", f.Subject, f.Rule.Version)
	case rules.FlagRenamed:
		s = fmt.Sprintf("%s renamed to %s in %s", f.Subject, f.Rule.To, f.Rule.Version)
	default:
		s = fmt.Sprintf("%s: %s (%s)", f.Rule.Kind, f.Subject, f.Rule.Version)
	}
	if f.Textual {
		s += " [textual match — query does not parse under the target version's grammar]"
	}
	return s
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
