package compiler

import (
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfficialRundirCanonicalImports(t *testing.T) {
	goVersion, err := exec.Command("go", "version").Output()
	if err != nil || strings.TrimSpace(string(goVersion)) != "go version go1.26.3 linux/amd64" {
		t.Skip("requires the pinned Go 1.26.3 linux/amd64 toolchain")
	}
	goRoot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(strings.TrimSpace(string(goRoot)), "test", "typeparam")
	if _, err := os.Stat(root); os.IsNotExist(err) {
		t.Skip("requires the pinned Go source/test tree")
	}
	for _, caseName := range []string{"aliasimp", "minimp", "valimp", "structinit", "issue49524", "factimp", "issue48094", "dedup", "issue50121b", "issue50552", "issue50598", "issue51250a", "issue51423", "mapimp", "issue48462"} {
		t.Run(caseName, func(t *testing.T) {
			c := loadOfficialRundir(root, caseName)
			if caseName == "issue51423" {
				a, b := c.pkgs["test/a"], c.pkgs["test/b"]
				if a == nil || b == nil || c.pkgs["main"] != nil || !a.DepOnly || b.DepOnly ||
					a.Name != "a" || a.Type.Name() != "a" || b.Name != "b" || b.Type.Name() != "b" ||
					len(a.Files) != 1 || len(b.Files) != 1 {
					t.Fatalf("expected the original b library root and a dependency: %v", c.keys())
				}
				if fn, ok := b.Type.Scope().Lookup("main").(*types.Func); !ok || fn.Pkg() != b.Type {
					t.Fatal("original b library did not retain its ordinary main function")
				}
				imports := b.Files[0].Imports
				if len(imports) != 1 || imports[0].Path.Value != `"./a"` || b.ImportMap["./a"] != "test/a" {
					t.Fatal("original library lost its relative import of the a dependency")
				}
				// The shared check below verifies the exact typed import object.
			}
			if caseName == "issue48094" {
				p := c.pkgs["test/a"]
				for _, file := range p.Files {
					for _, raw := range file.Decls {
						f, ok := raw.(*ast.FuncDecl)
						if !ok {
							continue
						}
						fn := p.Info.Defs[f.Name].(*types.Func)
						plan := c.planABISize(p, f, fn.Type().(*types.Signature))
						// Unlike int64 and int8, an admitted Go string
						// distinguishes size (two words) from alignment.
						want := int64(16)
						if f.Name.Name == "G" {
							want = 8
						}
						if plan == nil || !plan.direct || plan.value(types.Typ[types.String]) != want {
							t.Fatalf("wrong checked layout operation for %s: want %d", f.Name, want)
						}
					}
				}
			}
			if caseName == "mapimp" || caseName == "issue48462" {
				p := c.pkgs["main"]
				want := map[string]bool{"fmt": true, "reflect": true}
				if caseName == "mapimp" {
					want["strconv"] = true
				}
				for _, spec := range p.Files[0].Imports {
					path := strings.Trim(spec.Path.Value, "\"")
					if path == "./a" {
						continue // The relative binding is checked below.
					}
					imported, ok := p.Info.Implicits[spec].(*types.PkgName)
					if !want[path] || !ok || imported.Imported().Path() != path || c.pkgs[path] != nil {
						t.Fatalf("wrong stock export binding for %s", path)
					}
					delete(want, path)
				}
				if len(want) != 0 || !c.standardFmtErrors {
					t.Fatalf("missing checked stock export roots: %v", want)
				}
			}
			if len(c.pkgs) != len(officialRundirCases[caseName]) {
				t.Fatalf("package identities: %v", c.keys())
			}
			for id, p := range c.pkgs {
				if p.Type.Path() != id {
					t.Fatalf("package %s typed as %s", id, p.Type.Path())
				}
				for _, file := range p.Files {
					for _, spec := range file.Imports {
						switch spec.Path.Value {
						case `"./a"`, `"./b"`, `"./c"`, `"./d"`, `"./a0"`, `"./a1"`, `"./a2"`:
							id := p.ImportMap[spec.Path.Value[1:len(spec.Path.Value)-1]]
							want := c.pkgs[id]
							name, ok := p.Info.Implicits[spec].(*types.PkgName)
							if !ok || want == nil || name.Imported() != want.Type {
								t.Fatalf("%s did not resolve to the canonical typed package", spec.Path.Value)
							}
							called := false
							ast.Inspect(file, func(n ast.Node) bool {
								sel, ok := n.(*ast.SelectorExpr)
								if ok && p.Info.Uses[sel.Sel] != nil && p.Info.Uses[sel.Sel].Pkg() == want.Type {
									called = true
								}
								return true
							})
							if !called {
								t.Fatalf("no typed selector in %s referred to %s", p.ImportPath, id)
							}
						}
					}
				}
			}
		})
	}
}

func TestOfficialRundirRejectsModifiedBytesAndExtraCase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.go")
	if err := os.WriteFile(path, []byte("package a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, trial := range []struct {
		run        func()
		diagnostic string
	}{
		{func() { rundirRead(path, officialRundirCases["valimp"][0][0].digest) }, "pinned source differs: a.go"},
		{func() { loadOfficialRundir(".", "listimp") }, "select aliasimp, bug191, dedup, factimp, issue31636, issue48094, issue48462, issue49524, issue50121b, issue50552, issue50598, issue51250a, issue51423, mapimp, minimp, valimp, or structinit"},
	} {
		func() {
			defer func() {
				r, ok := recover().(Reject)
				if !ok || r.Code != "official-rundir" || r.Detail != trial.diagnostic {
					t.Fatalf("unexpected rejection: %#v", r)
				}
			}()
			trial.run()
		}()
	}
}

func TestOfficialRundirRequiresAbsentOutput(t *testing.T) {
	root := t.TempDir()
	requireAbsentRundirOutput(root, "minimp")
	for _, trial := range []struct {
		name   string
		make   func(string) error
		detail string
	}{
		{"empty-file", func(path string) error { return os.WriteFile(path, nil, 0600) }, "unexpected expected-output sibling: minimp.out"},
		{"dangling-link", func(path string) error { return os.Symlink("missing.out", path) }, "unexpected expected-output sibling: minimp.out"},
		{"inspecting-error", func(path string) error { return os.Symlink(filepath.Base(path), path) }, "could not inspect expected-output sibling: minimp.out"},
	} {
		t.Run(trial.name, func(t *testing.T) {
			d := t.TempDir()
			path := filepath.Join(d, "minimp.out")
			if trial.name == "inspecting-error" {
				path = filepath.Join(d, "loop")
			}
			if err := trial.make(path); err != nil {
				t.Fatal(err)
			}
			if trial.name == "inspecting-error" {
				d = path
			}
			defer func() {
				r, ok := recover().(Reject)
				if !ok || r.Code != "official-rundir" || r.Detail != trial.detail {
					t.Fatalf("unexpected rejection: %#v", r)
				}
			}()
			requireAbsentRundirOutput(d, "minimp")
		})
	}
}
