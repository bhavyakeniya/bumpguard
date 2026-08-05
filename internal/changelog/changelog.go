// Package changelog extracts sections of release notes that a human must
// review before upgrading. Display-only: never a source for verdicts.
package changelog

import (
	"regexp"
	"strings"
)

var (
	heading = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
	// Words that mark a section as needing human eyes.
	alarming = regexp.MustCompile(`(?i)breaking|deprecat|remov|incompatib|migration|upgrade note`)
	// Change-list prefixes like [CHANGE] or [BREAKING] used by Prometheus-style changelogs.
	changeLine = regexp.MustCompile(`^\s*[-*]?\s*\[(CHANGE|BREAKING|FEATURE: BREAKING)\]`)
)

// Section is a slice of release notes needing human review.
type Section struct {
	Version string
	Title   string
	Body    string
}

// Extract returns the parts of a release-notes body that look like breaking
// changes: markdown sections with an alarming heading, plus individual
// [CHANGE]/[BREAKING]-tagged lines outside such sections.
func Extract(version, body string) []Section {
	var out []Section
	lines := strings.Split(body, "\n")

	var cur *Section
	var curLevel int
	var looseChanges []string
	flush := func() {
		if cur != nil {
			cur.Body = strings.TrimSpace(cur.Body)
			out = append(out, *cur)
			cur = nil
		}
	}
	for _, line := range lines {
		if m := heading.FindStringSubmatch(line); m != nil {
			level, title := len(m[1]), strings.TrimSpace(m[2])
			if cur != nil && level <= curLevel {
				flush()
			}
			if cur == nil && alarming.MatchString(title) {
				cur = &Section{Version: version, Title: title}
				curLevel = level
				continue
			}
		}
		if cur != nil {
			cur.Body += line + "\n"
		} else if changeLine.MatchString(line) {
			looseChanges = append(looseChanges, strings.TrimSpace(line))
		}
	}
	flush()
	if len(looseChanges) > 0 {
		out = append(out, Section{
			Version: version,
			Title:   "Tagged changes",
			Body:    strings.Join(looseChanges, "\n"),
		})
	}
	return out
}
