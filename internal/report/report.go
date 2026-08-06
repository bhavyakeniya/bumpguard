// Package report is the machine-readable result of a check.
package report

import (
	"encoding/json"
	"time"

	"github.com/bhavyakeniya/bumpguard/internal/impact"
)

// Verdicts.
const (
	Clear   = "CLEAR"
	Blocked = "BLOCKED"
)

// Finding is one confirmed impact on the stack.
type Finding struct {
	Kind      string   `json:"kind"`
	Subject   string   `json:"subject"`
	RenamedTo string   `json:"renamed_to,omitempty"`
	Version   string   `json:"version"`
	Check     string   `json:"check"`
	Note      string   `json:"note,omitempty"`
	Ref       string   `json:"ref,omitempty"`
	Evidence  []string `json:"evidence"`
	Textual   bool     `json:"textual,omitempty"`
}

// Review is a note-only breaking change a human must read.
type Review struct {
	Version string `json:"version"`
	Note    string `json:"note"`
	Ref     string `json:"ref,omitempty"`
}

// Report is the full result of one check run.
type Report struct {
	Product           string    `json:"product"`
	Current           string    `json:"current"`
	Target            string    `json:"target"`
	TargetPublishedAt time.Time `json:"target_published_at"`
	MinReleaseAge     string    `json:"min_release_age"`
	GrafanaChecked    bool      `json:"grafana_checked"`
	QueriesTotal      int       `json:"queries_total,omitempty"`
	QueriesParsed     int       `json:"queries_parsed,omitempty"`
	ManifestsChecked  int       `json:"manifests_checked"`
	Findings          []Finding `json:"findings"`
	Review            []Review  `json:"review"`
	Verdict           string    `json:"verdict"`
}

// Add converts impact findings and updates the verdict.
func (r *Report) Add(ff []impact.Finding) {
	for _, f := range ff {
		r.Findings = append(r.Findings, Finding{
			Kind:      f.Rule.Kind,
			Subject:   f.Subject,
			RenamedTo: f.Rule.To,
			Version:   f.Rule.Version,
			Check:     f.Rule.Check,
			Note:      f.Rule.Note,
			Ref:       f.Rule.Ref,
			Evidence:  f.UsedBy,
			Textual:   f.Textual,
		})
	}
	if len(r.Findings) > 0 {
		r.Verdict = Blocked
	}
}

// JSON renders the report for machines.
func (r *Report) JSON() ([]byte, error) {
	if r.Findings == nil {
		r.Findings = []Finding{}
	}
	if r.Review == nil {
		r.Review = []Review{}
	}
	return json.MarshalIndent(r, "", "  ")
}
