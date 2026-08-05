package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bhavyakeniya/bumpguard/internal/changelog"
	"github.com/bhavyakeniya/bumpguard/internal/target"
)

var (
	flagPromURL       string
	flagCurrent       string
	flagTarget        string
	flagMinReleaseAge string
)

// products maps the check argument to its GitHub releases source.
var products = map[string]struct{ owner, repo string }{
	"prometheus": {"prometheus", "prometheus"},
}

var checkCmd = &cobra.Command{
	Use:   "check <product>",
	Short: "Check whether an upgrade is available and safe",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		product, ok := products[args[0]]
		if !ok {
			return fmt.Errorf("unknown product %q (supported: prometheus)", args[0])
		}
		minAge, err := parseAge(flagMinReleaseAge)
		if err != nil {
			return err
		}
		ctx := cmd.Context()

		current, err := target.ResolveCurrent(ctx, flagPromURL, flagCurrent)
		if err != nil {
			return err
		}
		releases, err := target.FetchReleases(ctx, product.owner, product.repo)
		if err != nil {
			return err
		}
		now := time.Now()
		picked, err := target.Pick(releases, current, minAge, now, flagTarget)
		if err != nil {
			return err
		}

		age := now.Sub(picked.PublishedAt).Truncate(24*time.Hour) / (24 * time.Hour)
		fmt.Printf("Current: %s   Target: %s (released %dd ago — passes %s stability gate)\n",
			current, picked.TagName, age, flagMinReleaseAge)

		path := target.Path(releases, current, picked.TagName)
		fmt.Printf("\nUpgrade path crosses %d release(s). Changelog entries needing review:\n\n", len(path))
		found := false
		for _, r := range path {
			for _, s := range changelog.Extract(r.TagName, r.Body) {
				found = true
				fmt.Printf("⚠ %s — %s\n%s\n\n", s.Version, s.Title, indent(s.Body))
			}
		}
		if !found {
			fmt.Println("  none flagged — still skim the full release notes before merging")
		}
		return nil
	},
}

func init() {
	checkCmd.Flags().StringVar(&flagPromURL, "prom-url", "", "base URL of the running Prometheus (for version auto-detection)")
	checkCmd.Flags().StringVar(&flagCurrent, "current", "", "override the currently running version (e.g. v2.53.1)")
	checkCmd.Flags().StringVar(&flagTarget, "target", "", "check against this version instead of the newest gated release")
	checkCmd.Flags().StringVar(&flagMinReleaseAge, "min-release-age", "14d", "how long a release must have been out before it is considered stable (e.g. 14d, 72h)")
	rootCmd.AddCommand(checkCmd)
}

var dayRe = regexp.MustCompile(`^(\d+)d$`)

// parseAge parses durations like "14d" or anything time.ParseDuration accepts.
func parseAge(s string) (time.Duration, error) {
	if m := dayRe.FindStringSubmatch(s); m != nil {
		days, _ := strconv.Atoi(m[1])
		return time.Duration(days) * 24 * time.Hour, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		return 0, fmt.Errorf("invalid --min-release-age %q: use e.g. 14d or 72h", s)
	}
	return d, nil
}

func indent(s string) string {
	return "    " + strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n    ")
}
