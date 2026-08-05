package changelog

import (
	"strings"
	"testing"
)

const body = `## What's new

Nice things.

## Breaking changes

- Removed the old UI.
- Renamed --storage.tsdb.retention.

## Bug fixes

- [BUGFIX] Fixed a thing.
- [CHANGE] Default scrape timeout is now 10s.
`

func TestExtractAlarmingSectionAndTaggedLines(t *testing.T) {
	got := Extract("v3.0.0", body)
	if len(got) != 2 {
		t.Fatalf("got %d sections, want 2 (breaking section + tagged changes)", len(got))
	}
	if got[0].Title != "Breaking changes" || !strings.Contains(got[0].Body, "Removed the old UI") {
		t.Fatalf("unexpected first section: %+v", got[0])
	}
	if got[1].Title != "Tagged changes" || !strings.Contains(got[1].Body, "[CHANGE]") {
		t.Fatalf("unexpected second section: %+v", got[1])
	}
	if strings.Contains(got[1].Body, "[BUGFIX]") {
		t.Fatal("bugfix lines must not be flagged for review")
	}
}

func TestExtractCleanNotes(t *testing.T) {
	if got := Extract("v3.1.0", "## Bug fixes\n\n- polish\n"); len(got) != 0 {
		t.Fatalf("clean notes flagged: %+v", got)
	}
}
