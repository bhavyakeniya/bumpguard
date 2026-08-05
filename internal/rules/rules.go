// Package rules loads curated breaking-change rule packs. A pack describes
// what breaks when crossing a version; checks decide whether YOUR stack is
// affected.
package rules

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/semver"
	"gopkg.in/yaml.v3"
)

//go:embed packs
var embedded embed.FS

// Rule kinds.
const (
	MetricRemoved   = "metric_removed"
	MetricRenamed   = "metric_renamed"
	FunctionRenamed = "function_renamed"
	FlagRemoved     = "flag_removed"
	FlagRenamed     = "flag_renamed"
	BehaviorChange  = "behavior_change" // note-only: always surfaced for review
)

// Checks a rule can request.
const (
	CheckGrafanaUsage = "grafana_usage"
	CheckManifestArgs = "manifest_args"
	CheckNone         = "none"
)

// Rule is one breaking change and how to test whether it affects the stack.
type Rule struct {
	Kind  string   `yaml:"kind"`
	Names []string `yaml:"names,omitempty"` // metric_removed / flag_removed
	From  string   `yaml:"from,omitempty"`  // *_renamed
	To    string   `yaml:"to,omitempty"`    // *_renamed
	Check string   `yaml:"check"`
	Note  string   `yaml:"note,omitempty"`
	Ref   string   `yaml:"ref,omitempty"`

	// Version is stamped from the owning pack at load time.
	Version string `yaml:"-"`
}

// Pack is the breaking changes introduced by one version of one product.
type Pack struct {
	Product  string `yaml:"product"`
	Version  string `yaml:"version"`
	Breaking []Rule `yaml:"breaking"`
}

// Load returns all packs for a product: the embedded ones plus any *.yaml in
// extraDir (which may be empty).
func Load(product, extraDir string) ([]Pack, error) {
	var packs []Pack
	err := fs.WalkDir(embedded, "packs/"+product, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".yaml") {
			return err
		}
		b, err := embedded.ReadFile(path)
		if err != nil {
			return err
		}
		p, err := parse(b, path)
		if err != nil {
			return err
		}
		packs = append(packs, p)
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	if extraDir != "" {
		matches, err := filepath.Glob(filepath.Join(extraDir, "*.yaml"))
		if err != nil {
			return nil, err
		}
		for _, m := range matches {
			b, err := os.ReadFile(m)
			if err != nil {
				return nil, err
			}
			p, err := parse(b, m)
			if err != nil {
				return nil, err
			}
			if p.Product == product {
				packs = append(packs, p)
			}
		}
	}
	return packs, nil
}

// ForPath returns the rules of every pack whose version lies in
// (current, target], i.e. the breaking changes crossed by the upgrade.
func ForPath(packs []Pack, current, target string) []Rule {
	var out []Rule
	for _, p := range packs {
		v := canonical(p.Version)
		if semver.Compare(v, canonical(current)) > 0 && semver.Compare(v, canonical(target)) <= 0 {
			for _, r := range p.Breaking {
				r.Version = v
				out = append(out, r)
			}
		}
	}
	return out
}

func parse(b []byte, src string) (Pack, error) {
	var p Pack
	if err := yaml.Unmarshal(b, &p); err != nil {
		return Pack{}, fmt.Errorf("parsing rule pack %s: %w", src, err)
	}
	if p.Product == "" || p.Version == "" {
		return Pack{}, fmt.Errorf("rule pack %s: product and version are required", src)
	}
	return p, nil
}

func canonical(v string) string {
	if v != "" && v[0] != 'v' {
		return "v" + v
	}
	return v
}
