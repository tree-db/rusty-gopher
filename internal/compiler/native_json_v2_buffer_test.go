package compiler

import "testing"

func TestCanonicalJSONV2BufferPackages(t *testing.T) {
	const root = "/pinned/go"
	canonical := func() []GoPackage {
		var rows []GoPackage
		for path, spec := range stockJSONV2BufferPackages {
			p := GoPackage{ImportPath: path, Name: spec.name, Dir: root + "/src/" + path, Goroot: true, Standard: true, DepOnly: true}
			for name := range spec.files {
				p.GoFiles = append(p.GoFiles, name)
			}
			rows = append(rows, p)
		}
		return rows
	}
	if !canonicalJSONV2BufferPackages(root, canonical()) {
		t.Fatal("canonical active stock graph refused")
	}
	const delegated = "encoding/json/jsontext"
	bad := map[string]func(*GoPackage){
		"supplemental-source": func(p *GoPackage) { p.GoFiles = append(p.GoFiles, "extra.go") },
		"missing-source":      func(p *GoPackage) { p.GoFiles = p.GoFiles[1:] },
		"repeated-source":     func(p *GoPackage) { p.GoFiles[0] = p.GoFiles[1] },
		"alternate-origin":    func(p *GoPackage) { p.Dir = "/elsewhere/jsontext" },
		"alternate-import":    func(p *GoPackage) { p.ImportMap = map[string]string{"bytes": "other/bytes"} },
		"ignored-source":      func(p *GoPackage) { p.IgnoredGoFiles = []string{"alternate.go"} },
		"test-variant":        func(p *GoPackage) { p.ForTest = delegated },
	}
	for name, mutate := range bad {
		t.Run(name, func(t *testing.T) {
			rows := canonical()
			for i := range rows {
				if rows[i].ImportPath == delegated {
					mutate(&rows[i])
				}
			}
			if canonicalJSONV2BufferPackages(root, rows) {
				t.Fatal("unproved delegated encoder accepted")
			}
		})
	}
	rows := canonical()
	var alternate GoPackage
	for _, p := range rows {
		if !isJSONV2BufferListRow(p) {
			t.Fatalf("missed selected dependency %s", p.ImportPath)
		}
		if p.ImportPath == delegated {
			alternate = p
		}
	}
	alternate.ImportPath += " [" + delegated + ".test]"
	if !isJSONV2BufferListRow(alternate) || canonicalJSONV2BufferPackages(root, append(rows, alternate)) {
		t.Fatal("alternate encoder row was ignored")
	}
	if canonicalJSONV2BufferPackages(root, rows[1:]) || isJSONV2BufferListRow(GoPackage{ImportPath: "encoding/json"}) {
		t.Fatal("incomplete graph or unrelated v1 package accepted")
	}
}
