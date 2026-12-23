//go:build gojq_whole_dependency_probe

package compiler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// This is an explicitly tagged source/type-custody probe over the whole
// unchanged command. It is not a GoJQ original test and does not run the
// command or claim that its Rust lowering has finished. The caller must
// supply the exact A-baseline authenticated source and private Go cache.
func TestOriginalGoJQWholeTimefmtMaterialization(t *testing.T) {
	root := os.Getenv("GO2RUST_PINNED_GOJQ_SOURCE")
	pin := os.Getenv("GO2RUST_PINNED_GOJQ_WHOLE_PIN")
	if !filepath.IsAbs(root) || !filepath.IsAbs(pin) {
		t.Fatal("requires the authenticated original GoJQ source and whole dependency pin")
	}
	if os.Getenv("TZ") != "UTC" || os.Getenv("GOWORK") != "off" ||
		os.Getenv("GOPROXY") != "off" || os.Getenv("GOSUMDB") != "off" ||
		os.Getenv("GOFLAGS") != "" || !filepath.IsAbs(os.Getenv("GOMODCACHE")) {
		t.Fatal("requires bounded offline Go metadata under the selected UTC profile")
	}
	c := load(root, heapMode, "./cmd/gojq", "", "omit", false, nil, false, false, nil, nil, nil, nil, pin)
	s := c.externalSource
	const module = "github.com/itchyny/timefmt-go"
	if s == nil || s.loaded == nil || s.loaded.pkg != c.pkgs[module] ||
		s.loaded.lang != "go1.20" || s.appGoVersion != "1.21" ||
		len(s.loaded.pkg.Files) != 3 || len(s.loaded.raw) != 3 ||
		!s.wholeInitDone || s.wholeInit == nil || len(s.wholeInit.decls) != 5 {
		t.Fatal("the three authenticated provider files and five actual pure table initializers were not retained")
	}
	if got := wholeExternalDigest(c.files["licenses/external/LICENSE"]); got != "ed76be872cfa9127de7290be8aaf7d2400790e69d684bc655b020481eba0c95a" {
		t.Fatalf("the exact original MIT notice is not escrowed: %s", got)
	}
	var proof struct {
		Selected []string       `json:"selected_production_files"`
		Inactive []string       `json:"inactive_original_dependency_tests"`
		Calls    map[string]int `json:"direct_resolved_calls"`
	}
	if err := json.Unmarshal(s.receipt, &proof); err != nil {
		t.Fatal(err)
	}
	if !wholeExternalSet(proof.Selected, []string{"format.go", "parse.go", "timefmt.go"}) ||
		!wholeExternalSet(proof.Inactive, []string{"diff_test.go", "format_test.go", "parse_test.go"}) ||
		len(proof.Calls) != 2 || proof.Calls["github.com/itchyny/gojq::Format"] != 2 ||
		proof.Calls["github.com/itchyny/gojq::Parse"] != 1 {
		t.Fatalf("the live original caller/provider identity changed: %s", s.receipt)
	}
	t.Logf("verified original command dependency source and typed uses only: %s", s.receipt)
}
