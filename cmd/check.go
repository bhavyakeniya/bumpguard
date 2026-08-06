package cmd

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bhavyakeniya/bumpguard/internal/changelog"
	"github.com/bhavyakeniya/bumpguard/internal/grafana"
	"github.com/bhavyakeniya/bumpguard/internal/impact"
	"github.com/bhavyakeniya/bumpguard/internal/report"
	"github.com/bhavyakeniya/bumpguard/internal/rules"
	"github.com/bhavyakeniya/bumpguard/internal/target"
)

var (
	flagPromURL       string
	flagCurrent       string
	flagTarget        string
	flagMinReleaseAge string
	flagGrafanaURL    string
	flagGrafanaToken  string
	flagRulesDir      string
	flagManifests     []string
	flagChangelog     bool
	flagJSON          bool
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

		packs, err := rules.Load(args[0], flagRulesDir)
		if err != nil {
			return err
		}
		pathRules := rules.ForPath(packs, current, picked.TagName)

		rep := &report.Report{
			Product:           args[0],
			Current:           current,
			Target:            picked.TagName,
			TargetPublishedAt: picked.PublishedAt,
			MinReleaseAge:     flagMinReleaseAge,
			ManifestsChecked:  len(flagManifests),
			Verdict:           report.Clear,
		}
		for _, r := range pathRules {
			if r.Check == rules.CheckNone && r.Note != "" {
				rep.Review = append(rep.Review, report.Review{Version: r.Version, Note: strings.TrimSpace(r.Note), Ref: r.Ref})
			}
		}

		var grafanaFindings, manifestFindings []impact.Finding
		if flagGrafanaURL != "" {
			gc := &grafana.Client{BaseURL: strings.TrimRight(flagGrafanaURL, "/"), Token: flagGrafanaToken}
			queries, err := gc.Queries(ctx)
			if err != nil {
				return err
			}
			var skipped []grafana.Query
			grafanaFindings, skipped = impact.Grafana(pathRules, queries)
			rep.GrafanaChecked = true
			rep.QueriesTotal = len(queries)
			rep.QueriesParsed = len(queries) - len(skipped)
			rep.Add(grafanaFindings)
		}
		if len(flagManifests) > 0 {
			manifestFindings, err = impact.Manifests(pathRules, flagManifests)
			if err != nil {
				return err
			}
			rep.Add(manifestFindings)
		}

		if flagJSON {
			b, err := rep.JSON()
			if err != nil {
				return err
			}
			fmt.Println(string(b))
		} else {
			printHuman(rep, pathRules, grafanaFindings, manifestFindings, releases, now)
		}
		if rep.Verdict == report.Blocked {
			os.Exit(1)
		}
		return nil
	},
}

func printHuman(rep *report.Report, pathRules []rules.Rule, grafanaFindings, manifestFindings []impact.Finding, releases []target.Release, now time.Time) {
	age := now.Sub(rep.TargetPublishedAt).Truncate(24*time.Hour) / (24 * time.Hour)
	fmt.Printf("Current: %s   Target: %s (released %dd ago — passes %s stability gate)\n",
		rep.Current, rep.Target, age, rep.MinReleaseAge)

	if rep.GrafanaChecked {
		fmt.Printf("\nGrafana impact (%d of %d queries parsed", rep.QueriesParsed, rep.QueriesTotal)
		if rep.QueriesParsed < rep.QueriesTotal {
			fmt.Printf("; %d matched by text scan only", rep.QueriesTotal-rep.QueriesParsed)
		}
		fmt.Println("):")
		printFindings(grafanaFindings)
	} else if hasCheck(pathRules, rules.CheckGrafanaUsage) {
		fmt.Println("\n⚠ this upgrade has Grafana-checkable breaking changes — pass --grafana-url to verify them")
	}

	if rep.ManifestsChecked > 0 {
		fmt.Printf("\nManifest impact (%d file(s) scanned):\n", rep.ManifestsChecked)
		printFindings(manifestFindings)
	} else if hasCheck(pathRules, rules.CheckManifestArgs) {
		fmt.Println("\n⚠ this upgrade removes or renames flags — pass --manifest <file> to check yours")
	}

	if len(rep.Review) > 0 {
		fmt.Println("\nBehavior changes needing human review:")
		for _, r := range rep.Review {
			fmt.Printf("  ⚠ %s  %s\n", r.Version, r.Note)
		}
	}
	printChangelog(releases, rep.Current, rep.Target)

	if rep.Verdict == report.Blocked {
		fmt.Println("\nVerdict: BLOCKED — fix the findings above first. The merge is yours either way.")
	} else {
		fmt.Println("\nVerdict: CLEAR — no automated check found breakage. Review the ⚠ items and merge when ready.")
	}
}

func printFindings(ff []impact.Finding) {
	if len(ff) == 0 {
		fmt.Println("  ✓ nothing you use is broken by this upgrade")
		return
	}
	for _, f := range ff {
		fmt.Printf("  ✗ BLOCKED  %s\n", f.Describe())
		for _, u := range f.UsedBy {
			fmt.Printf("             → %s\n", u)
		}
		if f.Rule.Note != "" {
			fmt.Printf("             note: %s\n", strings.TrimSpace(f.Rule.Note))
		}
	}
}

func printChangelog(releases []target.Release, current, targetTag string) {
	path := target.Path(releases, current, targetTag)
	var sections []changelog.Section
	for _, r := range path {
		sections = append(sections, changelog.Extract(r.TagName, r.Body)...)
	}
	if len(sections) == 0 {
		return
	}
	fmt.Printf("\nChangelog entries on the upgrade path (%d releases) worth a skim:\n", len(path))
	for _, s := range sections {
		if flagChangelog {
			fmt.Printf("  ⚠ %s — %s\n    %s\n", s.Version, s.Title, strings.ReplaceAll(strings.TrimSpace(s.Body), "\n", "\n    "))
		} else {
			fmt.Printf("  ⚠ %s — %s (%d lines)\n", s.Version, s.Title, strings.Count(s.Body, "\n")+1)
		}
	}
	if !flagChangelog {
		fmt.Println("  (full text: re-run with --changelog)")
	}
}

func init() {
	checkCmd.Flags().StringVar(&flagPromURL, "prom-url", "", "base URL of the running Prometheus (for version auto-detection)")
	checkCmd.Flags().StringVar(&flagCurrent, "current", "", "override the currently running version (e.g. v2.53.1)")
	checkCmd.Flags().StringVar(&flagTarget, "target", "", "check against this version instead of the newest gated release")
	checkCmd.Flags().StringVar(&flagMinReleaseAge, "min-release-age", "14d", "how long a release must have been out before it is considered stable (e.g. 14d, 72h)")
	checkCmd.Flags().StringVar(&flagGrafanaURL, "grafana-url", "", "Grafana base URL — enables the dashboard/alert impact check")
	checkCmd.Flags().StringVar(&flagGrafanaToken, "grafana-token", os.Getenv("GRAFANA_TOKEN"), "Grafana service account token (defaults to $GRAFANA_TOKEN)")
	checkCmd.Flags().StringArrayVar(&flagManifests, "manifest", nil, "manifest/config file to scan for removed or renamed flags (repeatable)")
	checkCmd.Flags().StringVar(&flagRulesDir, "rules-dir", "", "directory with additional rule pack *.yaml files")
	checkCmd.Flags().BoolVar(&flagChangelog, "changelog", false, "print full changelog sections instead of a summary")
	checkCmd.Flags().BoolVar(&flagJSON, "json", false, "emit a JSON report instead of human output")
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

func hasCheck(rr []rules.Rule, check string) bool {
	for _, r := range rr {
		if r.Check == check {
			return true
		}
	}
	return false
}
