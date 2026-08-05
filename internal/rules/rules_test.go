package rules

import "testing"

func TestLoadEmbeddedPrometheusPack(t *testing.T) {
	packs, err := Load("prometheus", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(packs) == 0 {
		t.Fatal("no embedded prometheus packs loaded")
	}
	found := false
	for _, p := range packs {
		if p.Version == "3.0.0" {
			found = true
			if len(p.Breaking) == 0 {
				t.Fatal("3.0.0 pack has no rules")
			}
		}
	}
	if !found {
		t.Fatal("missing prometheus 3.0.0 pack")
	}
}

func TestForPathFiltersByVersionRange(t *testing.T) {
	packs := []Pack{
		{Product: "prometheus", Version: "3.0.0", Breaking: []Rule{{Kind: MetricRemoved, Check: CheckGrafanaUsage}}},
		{Product: "prometheus", Version: "4.0.0", Breaking: []Rule{{Kind: FlagRemoved, Check: CheckManifestArgs}}},
	}
	if got := ForPath(packs, "v2.53.1", "v3.13.1"); len(got) != 1 || got[0].Kind != MetricRemoved {
		t.Fatalf("2.53->3.13 should cross only the 3.0.0 pack, got %+v", got)
	}
	if got := ForPath(packs, "v3.0.0", "v3.13.1"); len(got) != 0 {
		t.Fatalf("3.0->3.13 crosses nothing, got %+v", got)
	}
	if got := ForPath(packs, "v2.0.0", "v4.0.0"); len(got) != 2 {
		t.Fatalf("2.0->4.0 crosses both packs, got %+v", got)
	}
}

func TestRuleVersionStamped(t *testing.T) {
	packs := []Pack{{Product: "p", Version: "3.0.0", Breaking: []Rule{{Kind: MetricRemoved}}}}
	got := ForPath(packs, "v2.0.0", "v3.0.0")
	if got[0].Version != "v3.0.0" {
		t.Fatalf("rule version = %q, want v3.0.0", got[0].Version)
	}
}
