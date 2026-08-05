// Package promql extracts metric and function names from PromQL expressions
// using the official Prometheus parser — no hand-rolled parsing.
package promql

import (
	"github.com/prometheus/prometheus/model/labels"
	"github.com/prometheus/prometheus/promql/parser"
)

// Usage is what one expression touches.
type Usage struct {
	Metrics   map[string]bool
	Functions map[string]bool
}

var p = parser.NewParser(parser.Options{EnableExperimentalFunctions: true})

// Parse extracts the metrics and functions used by expr. Grafana expressions
// may contain template variables ($rate_interval etc.) the parser rejects;
// callers should treat an error as "unknown", not "unused".
func Parse(expr string) (Usage, error) {
	node, err := p.ParseExpr(expr)
	if err != nil {
		return Usage{}, err
	}
	u := Usage{Metrics: map[string]bool{}, Functions: map[string]bool{}}
	parser.Inspect(node, func(n parser.Node, _ []parser.Node) error {
		switch v := n.(type) {
		case *parser.VectorSelector:
			if v.Name != "" {
				u.Metrics[v.Name] = true
			}
			for _, m := range v.LabelMatchers {
				if m.Name == labels.MetricName && m.Type == labels.MatchEqual {
					u.Metrics[m.Value] = true
				}
			}
		case *parser.Call:
			u.Functions[v.Func.Name] = true
		}
		return nil
	})
	return u, nil
}
