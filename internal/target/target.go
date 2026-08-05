// Package target resolves the currently running version of a product and
// picks the newest upgrade target that passes the stability age gate.
package target

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/mod/semver"
)

// Release is a published version of the product, from GitHub releases.
type Release struct {
	TagName     string    `json:"tag_name"`
	Prerelease  bool      `json:"prerelease"`
	Draft       bool      `json:"draft"`
	PublishedAt time.Time `json:"published_at"`
	Body        string    `json:"body"`
}

// ResolveCurrent returns the running version, either from the override or by
// asking the Prometheus build info API.
func ResolveCurrent(ctx context.Context, promURL, override string) (string, error) {
	if override != "" {
		return canonical(override), nil
	}
	if promURL == "" {
		return "", fmt.Errorf("need --prom-url or --current to know the running version")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, promURL+"/api/v1/status/buildinfo", nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("querying prometheus build info: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("prometheus build info: unexpected status %s", resp.Status)
	}
	var body struct {
		Data struct {
			Version string `json:"version"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return "", fmt.Errorf("decoding prometheus build info: %w", err)
	}
	if body.Data.Version == "" {
		return "", fmt.Errorf("prometheus build info returned no version")
	}
	return canonical(body.Data.Version), nil
}

// FetchReleases lists published releases of owner/repo, newest first.
func FetchReleases(ctx context.Context, owner, repo string) ([]Release, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases?per_page=100", owner, repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching releases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching releases: unexpected status %s", resp.Status)
	}
	var releases []Release
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return nil, fmt.Errorf("decoding releases: %w", err)
	}
	return releases, nil
}

// Pick returns the newest stable release that is newer than current and was
// published at least minAge before now. A non-empty override wins if it exists
// in the release list (age gate still reported by the caller via Age).
func Pick(releases []Release, current string, minAge time.Duration, now time.Time, override string) (Release, error) {
	if override != "" {
		want := canonical(override)
		for _, r := range releases {
			if canonical(r.TagName) == want {
				return r, nil
			}
		}
		return Release{}, fmt.Errorf("target %s not found in releases", override)
	}
	var best Release
	for _, r := range releases {
		v := canonical(r.TagName)
		if r.Draft || r.Prerelease || !semver.IsValid(v) || semver.Prerelease(v) != "" {
			continue
		}
		if semver.Compare(v, current) <= 0 {
			continue
		}
		if now.Sub(r.PublishedAt) < minAge {
			continue
		}
		if best.TagName == "" || semver.Compare(v, canonical(best.TagName)) > 0 {
			best = r
		}
	}
	if best.TagName == "" {
		return Release{}, fmt.Errorf("no stable release newer than %s passes the %s age gate", current, minAge)
	}
	return best, nil
}

// Path returns the stable releases between current (exclusive) and target
// (inclusive), oldest first — the versions whose changes apply to the upgrade.
func Path(releases []Release, current, targetTag string) []Release {
	target := canonical(targetTag)
	var path []Release
	for i := len(releases) - 1; i >= 0; i-- {
		v := canonical(releases[i].TagName)
		if releases[i].Draft || releases[i].Prerelease || !semver.IsValid(v) {
			continue
		}
		if semver.Compare(v, current) > 0 && semver.Compare(v, target) <= 0 {
			path = append(path, releases[i])
		}
	}
	return path
}

func canonical(v string) string {
	if v == "" {
		return v
	}
	if v[0] != 'v' {
		v = "v" + v
	}
	return v
}
