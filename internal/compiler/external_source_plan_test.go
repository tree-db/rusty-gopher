package compiler

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func externalMustRefuse(t *testing.T, want string, run func()) {
	t.Helper()
	defer func() {
		r, ok := recover().(Reject)
		if !ok || r.Code != externalSourceFeature || !strings.Contains(r.Detail, want) {
			t.Errorf("wanted %s receipt containing %q, got %#v", externalSourceFeature, want, r)
		}
	}()
	run()
}

func TestExternalSourceCut(t *testing.T) {
	rows := map[string]GoPackage{
		"test.invalid/app":        {ImportPath: "test.invalid/app", Imports: []string{"test.invalid/use", "test.invalid/dependency"}},
		"test.invalid/dependency": {ImportPath: "test.invalid/dependency", Imports: []string{"cmp"}},
		"test.invalid/use":        {ImportPath: "test.invalid/use", Imports: []string{"test.invalid/middle"}},
		"test.invalid/middle":     {ImportPath: "test.invalid/middle"},
		"cmp":                     {ImportPath: "cmp"},
	}
	p := &externalSourcePlan{rows: rows}
	source := map[string]*Package{"test.invalid/app": {}, "test.invalid/dependency": {}}
	p.checkCut(source)
	rows["test.invalid/middle"] = GoPackage{ImportPath: "test.invalid/middle", Imports: []string{"test.invalid/alias"},
		ImportMap: map[string]string{"test.invalid/alias": "test.invalid/dependency"}}
	externalMustRefuse(t, "test.invalid/middle -> test.invalid/dependency", func() { p.checkCut(source) })
}

func TestExternalSourceZip(t *testing.T) {
	const pkg = "test.invalid/dependency"
	const source = "package dependency\n"
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, err := z.Create(pkg + "@v1.2.3/dep.go")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte(source)); err != nil {
		t.Fatal(err)
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	pin := externalSourcePin{Package: pkg, Module: pkg, Version: "v1.2.3",
		Sum: "h1:QMzSrzcESGmvA729lcQAdo2KxS1Knm91lXsDQ10HyoY=", GoFiles: map[string]string{"dep.go": externalSHA([]byte(source))}}
	got := externalZipFiles(b.Bytes(), pin)
	if string(got["dep.go"]) != source {
		t.Fatalf("wrong authenticated source: %q", got["dep.go"])
	}
	t.Run("wrong file SHA", func(t *testing.T) {
		pin.GoFiles["dep.go"] = externalSHA([]byte("modified"))
		externalMustRefuse(t, "Go file pin mismatch", func() { externalZipFiles(b.Bytes(), pin) })
		pin.GoFiles["dep.go"] = externalSHA([]byte(source))
	})
	t.Run("wrong module h1", func(t *testing.T) {
		pin.Sum = "h1:AMzSrzcESGmvA729lcQAdo2KxS1Knm91lXsDQ10HyoY="
		externalMustRefuse(t, "module zip", func() { externalZipFiles(b.Bytes(), pin) })
	})
}

type externalTestImporter map[string]*types.Package

func (i externalTestImporter) Import(path string) (*types.Package, error) { return i[path], nil }

func externalTestPackage(t *testing.T, fset *token.FileSet, path, body string, imp types.Importer) *Package {
	t.Helper()
	file, err := parser.ParseFile(fset, "/source/"+path+".go", body, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	tp, err := (&types.Config{Importer: imp}).Check(path, fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	return &Package{GoPackage: GoPackage{ImportPath: path}, Type: tp, Info: info, Files: []*ast.File{file}}
}

func TestExternalSourceTypedClosure(t *testing.T) {
	const dep = "test.invalid/dependency"
	const app = "test.invalid/app"
	for _, x := range []struct{ name, body, want string }{
		{"direct alias", `func f() string { return selected.Ordered("x") }`, ""},
		{"generic function value", `func f() string { fun := selected.Ordered[string]; return fun("x") }`, "direct typed call"},
		{"dynamic reached body", `func f() string { return selected.Dynamic(func(s string) string { return s }) }`, "dynamic dependency calls"},
		{"stock function value", `func f() int { return selected.StockValue() }`, "dependency function values"},
		{"forwarded function value", `func f() func(int,int) int { return selected.Forward(func(a,b int) int { return a }) }`, "dependency function values"},
		{"channel range", `func f() { selected.ChannelRange() }`, "dependency range requires"},
		{"different package object", `func f() string { return selected.Ordered("x") }`, "one canonical Go package"},
	} {
		t.Run(x.name, func(t *testing.T) {
			fset := token.NewFileSet()
			cmp := externalTestPackage(t, fset, "cmp", `package cmp; func Compare(a,b int) int { return 0 }`, nil)
			src := `package dep
import "cmp"
func Leaf[T ~string](x T) T { return x }
func Ordered[T ~string](x T) T { return Leaf(x) }
func Other() int { return cmp.Compare(1,2) }
func Dynamic(f func(string) string) string { return f("x") }
func Forward(f func(int,int) int) func(int,int) int { return f }
func StockValue() int { _ = Forward(cmp.Compare); return 1 }
func ChannelRange() { for range make(chan int) {} }`
			deps := externalTestImporter{"cmp": cmp.Type}
			owner := externalTestPackage(t, fset, dep, src, deps)
			tp := owner.Type
			if x.name == "different package object" {
				tp = externalTestPackage(t, fset, dep, src, deps).Type
			}
			caller := externalTestPackage(t, fset, app, `package app; import selected "`+dep+`"; `+x.body, externalTestImporter{dep: tp})
			c := &Compiler{fs: fset, pkgs: map[string]*Package{dep: owner, app: caller}}
			plan := &externalSourcePlan{pin: externalSourcePin{Package: dep}}
			if x.want != "" {
				externalMustRefuse(t, x.want, func() { plan.retain(c) })
				return
			}
			plan.retain(c)
			var got struct {
				Retained    []string `json:"retained_declarations"`
				Unavailable []string `json:"unavailable_declarations"`
			}
			if err := json.Unmarshal(plan.receipt, &got); err != nil {
				t.Fatal(err)
			}
			if strings.Join(got.Retained, ",") != "Leaf,Ordered" || strings.Join(got.Unavailable, ",") != "ChannelRange,Dynamic,Forward,Other,StockValue" ||
				len(owner.Files[0].Decls) != 3 || owner.Type.Scope().Lookup("Other") == nil {
				t.Fatalf("unexpected source projection or lost original type check: %s", plan.receipt)
			}
		})
	}
}

func TestExternalSourceNoSideEffects(t *testing.T) {
	for text, want := range map[string]string{
		"var _ = 1":        "globals",
		"func init() {}":   "init",
		"import _ \"cmp\"": "side-effect",
		"//go:linkname thing elsewhere\nfunc thing() {}": "directives",
		"// +build linux\n\nfunc simple() {}":            "directives",
	} {
		t.Run(want, func(t *testing.T) {
			file, err := parser.ParseFile(token.NewFileSet(), "donor.go", "package donor\n"+text, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			externalMustRefuse(t, want, func() { externalFileCheck(file) })
		})
	}
}

func TestExternalSourceCompleteArchiveInventory(t *testing.T) {
	const module = "test.invalid/leaf"
	const version = "v1.2.3"
	files := map[string][]byte{
		"first.go":         []byte("package leaf\nfunc First() {}\n"),
		"second.go":        []byte("package leaf\nfunc Second() {}\n"),
		"ordinary_test.go": []byte("package leaf\n"),
	}
	for _, tc := range []struct {
		name, exclude, alternate, want string
	}{
		{"complete production inventory", "", "", ""},
		{"missing ordinary archive file pin", "second.go", "", "unpinned or alternate"},
		{"ambiguous platform filename", "", "second_linux.go", "unpinned or alternate"},
		{"native sidecar filename", "", "second.syso", "non-Go dependency package member"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			z := zip.NewWriter(&b)
			list := []string{"first.go", "ordinary_test.go", "second.go"}
			if tc.alternate != "" {
				list[2] = tc.alternate
			}
			digest := sha256.New()
			pin := externalSourcePin{Package: module, Module: module, Version: version, GoFiles: map[string]string{}}
			for _, name := range list {
				raw := files[name]
				if name == tc.alternate {
					raw = files["second.go"]
				}
				entry := module + "@" + version + "/" + name
				f, err := z.Create(entry)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := f.Write(raw); err != nil {
					t.Fatal(err)
				}
				fmt.Fprintf(digest, "%s  %s\n", externalSHA(raw), entry)
				if !strings.HasSuffix(name, "_test.go") && name != tc.exclude {
					pin.GoFiles[name] = externalSHA(raw)
				}
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
			pin.Sum = "h1:" + base64.StdEncoding.EncodeToString(digest.Sum(nil))
			run := func() {
				got := externalZipFiles(b.Bytes(), pin)
				if !externalSourceExactInventory([]string{"first.go", "second.go"}, got) {
					t.Fatalf("unexpected ZIP production set: %v", got)
				}
			}
			if tc.want != "" {
				externalMustRefuse(t, tc.want, run)
			} else {
				run()
			}
		})
	}
}
