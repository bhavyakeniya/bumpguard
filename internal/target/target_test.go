package target

import (
	"testing"
	"time"
)

var now = time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)

func rel(tag string, daysOld int, pre bool) Release {
	return Release{TagName: tag, Prerelease: pre, PublishedAt: now.AddDate(0, 0, -daysOld)}
}

func TestPickNewestGatedStable(t *testing.T) {
	releases := []Release{
		rel("v3.5.0", 3, false),  // too young
		rel("v3.4.0", 40, false), // winner
		rel("v3.4.0-rc.0", 60, true),
		rel("v3.3.0", 90, false),
		rel("v2.53.1", 200, false), // current
	}
	got, err := Pick(releases, "v2.53.1", 14*24*time.Hour, now, "")
	if err != nil {
		t.Fatal(err)
	}
	if got.TagName != "v3.4.0" {
		t.Fatalf("picked %s, want v3.4.0", got.TagName)
	}
}

func TestPickNothingPassesGate(t *testing.T) {
	releases := []Release{rel("v3.5.0", 3, false)}
	if _, err := Pick(releases, "v3.4.0", 14*24*time.Hour, now, ""); err == nil {
		t.Fatal("want error when nothing passes the age gate")
	}
}

func TestPickSkipsPrereleaseTags(t *testing.T) {
	releases := []Release{rel("v3.6.0-beta.1", 50, false)} // stable flag but prerelease semver
	if _, err := Pick(releases, "v3.5.0", 14*24*time.Hour, now, ""); err == nil {
		t.Fatal("want error: only prerelease semver available")
	}
}

func TestPickExplicitTargetIgnoresGate(t *testing.T) {
	releases := []Release{rel("v3.5.0", 3, false)}
	got, err := Pick(releases, "v3.4.0", 14*24*time.Hour, now, "3.5.0")
	if err != nil {
		t.Fatal(err)
	}
	if got.TagName != "v3.5.0" {
		t.Fatalf("picked %s, want v3.5.0", got.TagName)
	}
}

func TestPathOldestFirstWithinRange(t *testing.T) {
	releases := []Release{
		rel("v3.5.0", 3, false),
		rel("v3.4.0", 40, false),
		rel("v3.4.0-rc.0", 60, true),
		rel("v3.3.0", 90, false),
		rel("v2.53.1", 200, false),
	}
	path := Path(releases, "v2.53.1", "v3.4.0")
	want := []string{"v3.3.0", "v3.4.0"}
	if len(path) != len(want) {
		t.Fatalf("path has %d releases, want %d", len(path), len(want))
	}
	for i, w := range want {
		if path[i].TagName != w {
			t.Fatalf("path[%d] = %s, want %s", i, path[i].TagName, w)
		}
	}
}
