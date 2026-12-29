package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const externalBuilderSource = `package probe
import s "strings"
var many string
var repeated string
func init() {
	const special = "\x00\xff"
	var b s.Builder
	for i := 0; b.Len() < 8; i++ {
		if i%3 == 0 { b.WriteString(special) } else { b.WriteString("abc") }
	}
	many=b.String()
	repeated=s.Repeat(special,8/len(special))
}
func peer() (string,string) { return many,repeated }
`

func TestExternalStringInitShape(t *testing.T) {
	const source = externalBuilderSource
	check := func(s string) map[string]string {
		c, p := lexicalTestRecordProbe(t, map[string][]byte{"fixture_test.go": []byte(s)})
		f := p.Files[0]
		var got map[string]string
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "init" {
				res := c.planExternalStringInit(p, f, fn)
				if len(res) != 0 {
					got = map[string]string{}
					for v, data := range res {
						got[v.Name()] = string(data)
					}
				}
				break
			}
		}
		return got
	}
	if got := check(source); got["many"] != "\x00\xffabcabc" || got["repeated"] != "\x00\xff\x00\xff\x00\xff\x00\xff" {
		t.Fatalf("raw result: %q", got)
	}
	overshoot := strings.NewReplacer(`"\x00\xff"`, `"é"`, `"abc"`, `"ab"`, "< 8", "< 3", "%3", "%2", "8/len", "3/len").Replace(source)
	if got := check(overshoot); got["many"] != "éab" || got["repeated"] != "é" {
		t.Fatalf("overshoot result: %q", got)
	}
	for name, witness := range map[string]string{
		"nonprogress":    strings.Replace(source, `WriteString("abc")`, `WriteString("")`, 1),
		"wrong-receiver": strings.Replace(source, `b.WriteString("abc")`, `func(){ x:=&b; x.WriteString("abc") }()`, 1),
		"observer-init":  source + `var leakage = many`,
		"mutation":       strings.Replace(source, `return many,repeated`, `many = ""; return many,repeated`, 1),
		"address":        strings.Replace(source, `return many,repeated`, `_ = &many; return many,repeated`, 1),
		"large":          strings.Replace(source, `b.Len() < 8`, `b.Len() < 900000`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if got := check(witness); got != nil {
				t.Fatalf("unsafe init accepted: %q", got)
			}
		})
	}
}

// Exercise the real active file selection without editing the installed SDK.
// Only strings is private. The other packages remain read-only inputs to go list.
func TestExternalStringInitPublication(t *testing.T) {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("pinned stock strings profile")
	}
	t.Setenv("GOCOMPILEDEBUG", "")
	for _, form := range []string{"builder", "repeat"} {
		for _, phase := range []string{"unchanged", "before-stage", "before-rename", "added", "cgo", "excluded"} {
			t.Run(form+"/"+phase, func(t *testing.T) {
				sdk := t.TempDir()
				root := filepath.Join(sdk, "src")
				dir := filepath.Join(root, "strings")
				if err := os.Mkdir(root, 0700); err != nil {
					t.Fatal(err)
				}
				for _, part := range []string{"bin", "pkg", "lib"} {
					if err := os.Symlink(filepath.Join(runtime.GOROOT(), part), filepath.Join(sdk, part)); err != nil {
						t.Fatal(err)
					}
				}
				src := filepath.Join(runtime.GOROOT(), "src")
				entries, err := os.ReadDir(src)
				if err != nil {
					t.Fatal(err)
				}
				for _, entry := range entries {
					if entry.Name() == "strings" {
						continue
					}
					if err := os.Symlink(filepath.Join(src, entry.Name()), filepath.Join(root, entry.Name())); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.CopyFS(dir, os.DirFS(filepath.Join(src, "strings"))); err != nil {
					t.Fatal(err)
				}
				list := externalUnitList(sdk, "strings")
				if phase == "cgo" {
					list.Env = append(list.Env, "CGO_ENABLED=1")
				}
				rows, err := readOrdinaryRebuiltInputs(list, "strings")
				if err != nil {
					t.Fatal(err)
				}
				row := rows["strings"]
				row.Export = "checked"
				fs := token.NewFileSet()
				c := &Compiler{root: root, fs: fs, heapGoRoot: sdk, heapProfileName: heapMode,
					heapCGOEnabled:         phase == "cgo",
					externalStringInitRows: []GoPackage{row}, files: map[string][]byte{}}
				source := externalBuilderSource
				if form == "repeat" {
					source = "package probe\nimport \"strings\"\nvar label = strings.Repeat(\"x\", 2)\n"
				}
				p := checkedExternalUnitProofPackage(t, fs, map[string]string{filepath.Join(root, "probe_test.go"): source})
				p.externalOwner = &Package{Type: types.NewPackage("pilot", "pilot")}
				c.checkExternalTests(p, false, true)
				if form == "builder" {
					if len(p.externalStringInits) != 2 {
						t.Fatal("missing folded Builder and Repeat")
					}
				} else {
					spec := p.Files[0].Decls[1].(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
					e := Emitter{c: c, p: p, test: true}
					v := p.Info.Defs[spec.Names[0]].(*types.Var)
					if got, ok := e.constantExternalRepeat(v, spec); !ok || string(got) != "xx" {
						t.Fatal("missing folded declaration")
					}
				}
				if c.externalUnitSDK != nil {
					t.Fatal("expected independent strings check")
				}
				path := filepath.Join(dir, "strings.go")
				change := phase
				revised := "package strings\n"
				if phase == "added" || phase == "cgo" {
					path = filepath.Join(dir, "extra.go")
					change = "before-rename"
				}
				if phase == "cgo" || phase == "excluded" {
					revised = "//go:build cgo\n\n" + revised
				}
				if phase == "excluded" {
					if err := os.WriteFile(filepath.Join(dir, "extra.go"), []byte(revised), 0600); err != nil {
						t.Fatal(err)
					}
					change = "unchanged"
				}
				checkExternalPublication(t, c, path, revised, change,
					"external unit input changed after capture: strings")
			})
		}
	}
}
