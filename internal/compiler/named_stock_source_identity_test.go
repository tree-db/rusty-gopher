package compiler

import (
	"strings"
	"testing"
)

func TestNamedStockSourceImportIdentity(t *testing.T) {
	canonical := "encoding/base64"
	base, augmented := namedGoPackage, namedGoPackage+" ["+namedGoPackage+".test]"
	n := &namedStockTests{canonical: GoPackage{ImportPath: canonical}}
	fresh := func() map[string]GoPackage {
		return map[string]GoPackage{
			base:                        {ImportPath: base},
			augmented:                   {ImportPath: augmented, Imports: []string{"testing"}},
			namedGoPackage + ".test":    {ImportPath: namedGoPackage + ".test", Imports: []string{augmented, "testing/internal/testdeps"}},
			"testing":                   {ImportPath: "testing"},
			"testing/internal/testdeps": {ImportPath: "testing/internal/testdeps", Imports: []string{"internal/fuzz"}},
			"internal/fuzz":             {ImportPath: "internal/fuzz", Imports: []string{"encoding/json"}},
			"encoding/json":             {ImportPath: "encoding/json", Imports: []string{canonical}},
			canonical:                   {ImportPath: canonical},
		}
	}
	if err := n.checkSourceImportIdentity(fresh()); err != nil {
		t.Fatalf("disjoint generated harness was included: %v", err)
	}
	for _, test := range []struct {
		title  string
		mutate func(map[string]GoPackage)
		reason string
	}{
		{"source direct", func(rows map[string]GoPackage) {
			p := rows[base]
			p.Imports = []string{canonical}
			rows[base] = p
		}, "ordinary stock package import path"},
		{"retained test transitive", func(rows map[string]GoPackage) {
			p := rows[augmented]
			p.Imports = append(p.Imports, "encoding/json")
			rows[augmented] = p
		}, "ordinary stock package import path"},
		{"resolved rebuilt variant", func(rows map[string]GoPackage) {
			p := rows[augmented]
			p.ImportMap = map[string]string{"testing": canonical + " [" + namedGoPackage + ".test]"}
			rows[augmented] = p
		}, "ordinary stock package import path"},
		{"missing metadata", func(rows map[string]GoPackage) { delete(rows, "testing") }, "missing authenticated named-file source dependency"},
	} {
		t.Run(test.title, func(t *testing.T) {
			rows := fresh()
			test.mutate(rows)
			if err := n.checkSourceImportIdentity(rows); err == nil || !strings.Contains(err.Error(), test.reason) {
				t.Fatalf("wrong identity disposition: %v", err)
			}
		})
	}
}
