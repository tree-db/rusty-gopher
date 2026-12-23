package compiler

import "testing"

func TestOriginalStringsProjectedDependencyUsesCertifiedVariant(t *testing.T) {
	const root = "/pinned/go/src"
	environment := GoPackage{
		ImportPath: "internal/testenv [strings.test]", Name: "testenv", ForTest: "strings",
		Standard: true, Goroot: true, Dir: root + "/internal/testenv",
		GoFiles:   []string{"testenv_unix.go", "testenv.go", "exec.go", "opt.go", "testenv_notwin.go"},
		Imports:   []string{"strings [strings.test]"},
		ImportMap: map[string]string{"strings": "strings [strings.test]"},
	}
	asan := GoPackage{
		ImportPath: "internal/asan", Name: "asan", Standard: true, Goroot: true,
		Dir: root + "/internal/asan", GoFiles: []string{"doc.go", "noasan.go"},
	}
	if !checkedOriginalStringsProjectedDependency(root, "internal/testenv", environment) ||
		!checkedOriginalStringsProjectedDependency(root, "internal/asan", asan) {
		t.Fatal("rejected the expected testenv test variant or ordinary noasan package")
	}
	for _, tc := range []struct {
		name   string
		mutate func(*GoPackage)
	}{
		{"ordinary export instead of checked test variant", func(p *GoPackage) { p.ImportPath, p.ForTest = "internal/testenv", "" }},
		{"wrong tested owner", func(p *GoPackage) { p.ForTest = "other" }},
		{"ordinary strings qualification", func(p *GoPackage) { p.ImportMap = map[string]string{"strings": "strings"} }},
		{"missing augmented import edge", func(p *GoPackage) { p.Imports = []string{"strings"} }},
		{"changed physical directory", func(p *GoPackage) { p.Dir = "/other/go/src/internal/testenv" }},
		{"unexpected active implementation", func(p *GoPackage) { p.GoFiles = append(p.GoFiles, "other.go") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := environment
			tc.mutate(&p)
			if checkedOriginalStringsProjectedDependency(root, "internal/testenv", p) {
				t.Fatal("accepted a different dependency boundary")
			}
		})
	}
	asan.ForTest = "strings"
	if checkedOriginalStringsProjectedDependency(root, "internal/asan", asan) {
		t.Fatal("accepted an augmented asan package instead of ordinary noasan")
	}
}
