package impact

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/bhavyakeniya/bumpguard/internal/rules"
)

// Manifests runs every manifest_args rule against the given files (Kubernetes
// YAML, helm values, systemd units — anything textual that carries the
// product's flags and config). Evidence is file:line.
func Manifests(rr []rules.Rule, paths []string) ([]Finding, error) {
	type file struct {
		path  string
		lines []string
	}
	var files []file
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("reading manifest: %w", err)
		}
		files = append(files, file{p, strings.Split(string(b), "\n")})
	}

	var findings []Finding
	for _, r := range rr {
		if r.Check != rules.CheckManifestArgs {
			continue
		}
		subjects := r.Names
		if r.From != "" {
			subjects = []string{r.From}
		}
		for _, subject := range subjects {
			match := matcherFor(subject)
			var evidence []string
			for _, f := range files {
				for i, line := range f.lines {
					if match(line) {
						evidence = append(evidence, fmt.Sprintf("%s:%d", f.path, i+1))
					}
				}
			}
			if len(evidence) > 0 {
				findings = append(findings, Finding{Rule: r, Subject: subject, UsedBy: evidence})
			}
		}
	}
	return findings, nil
}

// flagChar is the set of characters a flag name may continue with; a flag
// match must NOT be followed by one, so --storage.tsdb.retention does not
// match inside --storage.tsdb.retention.time.
const flagChar = `A-Za-z0-9.\-`

// matcherFor builds a line matcher for one subject.
//
//   - "--enable-feature=xyz" matches the feature xyz inside any
//     --enable-feature list, including comma-separated ones.
//   - other "--flag" subjects match the exact flag not followed by more
//     flag characters.
//   - bare words (config fields like scrape_classic_histograms) match on
//     word boundaries.
func matcherFor(subject string) func(string) bool {
	if feature, ok := strings.CutPrefix(subject, "--enable-feature="); ok {
		list := regexp.MustCompile(`--enable-feature[=\s]+"?([A-Za-z0-9,_\-]+)`)
		return func(line string) bool {
			for _, m := range list.FindAllStringSubmatch(line, -1) {
				for _, f := range strings.Split(m[1], ",") {
					if f == feature {
						return true
					}
				}
			}
			return false
		}
	}
	var re *regexp.Regexp
	if strings.HasPrefix(subject, "--") {
		re = regexp.MustCompile(regexp.QuoteMeta(subject) + `([^` + flagChar + `]|$)`)
	} else {
		re = regexp.MustCompile(`\b` + regexp.QuoteMeta(subject) + `\b`)
	}
	return re.MatchString
}
