package impact

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bhavyakeniya/bumpguard/internal/rules"
)

const deployment = `apiVersion: apps/v1
kind: Deployment
spec:
  template:
    spec:
      containers:
        - name: prometheus
          args:
            - --config.file=/etc/prometheus/prometheus.yml
            - --storage.tsdb.retention=15d
            - --enable-feature=exemplar-storage,agent
`

var manifestRules = []rules.Rule{
	{Kind: rules.FlagRemoved, Names: []string{"--storage.tsdb.retention", "--alertmanager.timeout"}, Check: rules.CheckManifestArgs, Version: "v3.0.0"},
	{Kind: rules.FlagRemoved, Names: []string{"--enable-feature=agent", "--enable-feature=utf8-names"}, Check: rules.CheckManifestArgs, Version: "v3.0.0"},
	{Kind: rules.FlagRenamed, From: "scrape_classic_histograms", To: "always_scrape_classic_histograms", Check: rules.CheckManifestArgs, Version: "v3.0.0"},
}

func write(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestManifestsFindsRemovedFlagAndFeature(t *testing.T) {
	p := write(t, "deploy.yaml", deployment)
	findings, err := Manifests(manifestRules, []string{p})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 2 {
		t.Fatalf("got %d findings, want 2: %+v", len(findings), findings)
	}
	if findings[0].Subject != "--storage.tsdb.retention" || !strings.HasSuffix(findings[0].UsedBy[0], ":10") {
		t.Fatalf("unexpected retention finding: %+v", findings[0])
	}
	if findings[1].Subject != "--enable-feature=agent" {
		t.Fatalf("comma-separated feature list not matched: %+v", findings[1])
	}
}

func TestManifestsNewFlagNameDoesNotMatchOldRule(t *testing.T) {
	p := write(t, "deploy.yaml", "args:\n  - --storage.tsdb.retention.time=15d\n  - --enable-feature=exemplar-storage\n")
	findings, err := Manifests(manifestRules, []string{p})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("new-style flags flagged as old: %+v", findings)
	}
}

func TestManifestsConfigFieldRename(t *testing.T) {
	old := write(t, "prometheus.yml", "scrape_configs:\n  - job_name: x\n    scrape_classic_histograms: true\n")
	findings, err := Manifests(manifestRules, []string{old})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 || findings[0].Subject != "scrape_classic_histograms" {
		t.Fatalf("config rename not found: %+v", findings)
	}

	renamed := write(t, "prometheus2.yml", "scrape_configs:\n  - job_name: x\n    always_scrape_classic_histograms: true\n")
	findings, err = Manifests(manifestRules, []string{renamed})
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 0 {
		t.Fatalf("renamed field wrongly matched old name: %+v", findings)
	}
}
