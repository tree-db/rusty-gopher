package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/doc"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func looksLikeGoTest(name, prefix string) bool {
	if !strings.HasPrefix(name, prefix) {
		return false
	}
	if len(name) == len(prefix) {
		return true
	}
	r, _ := utf8.DecodeRuneInString(name[len(prefix):])
	return !unicode.IsLower(r)
}
func testingParam(p *Package, f *ast.FuncDecl, kind string) bool {
	fn, ok := p.Info.Defs[f.Name].(*types.Func)
	if !ok || f.Recv != nil {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Params().Len() != 1 || sig.Results().Len() != 0 || sig.Variadic() || sig.TypeParams().Len() != 0 {
		return false
	}
	ptr, ok := types.Unalias(sig.Params().At(0).Type()).(*types.Pointer)
	if !ok {
		return false
	}
	t, ok := types.Unalias(ptr.Elem()).(*types.Named)
	return ok && t.Obj().Pkg() != nil && t.Obj().Pkg().Path() == "testing" && t.Obj().Name() == kind
}

type testFileRoot struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	Line int    `json:"line"`
	decl *ast.FuncDecl
}
type testFileRecord struct {
	Go       string         `json:"go"`
	SHA256   string         `json:"sha256"`
	Selected bool           `json:"selected"`
	Reason   string         `json:"reason"`
	Roots    []testFileRoot `json:"roots"`
}

func (c *Compiler) testFileRoots(p *Package, file *ast.File) []testFileRoot {
	examples := map[string]bool{}
	for _, ex := range doc.Examples(file) {
		if ex.Output != "" || ex.EmptyOutput {
			examples["Example"+ex.Name] = true
		}
	}
	roots := []testFileRoot{}
	for _, d := range file.Decls {
		f, ok := d.(*ast.FuncDecl)
		if !ok || f.Recv != nil {
			continue
		}
		n := f.Name.Name
		kind := ""
		switch {
		case n == "TestMain" && testingParam(p, f, "M"):
			kind = "harness"
		case looksLikeGoTest(n, "Test") && testingParam(p, f, "T"):
			kind = "unit"
		case looksLikeGoTest(n, "Benchmark") && testingParam(p, f, "B"):
			kind = "benchmark"
		case looksLikeGoTest(n, "Fuzz") && testingParam(p, f, "F"):
			kind = "fuzz"
		case examples[n]:
			kind = "example"
		}
		if kind != "" {
			roots = append(roots, testFileRoot{n, kind, c.fs.PositionFor(f.Pos(), false).Line, f})
		}
	}
	return roots
}
func pureOmittedTestValue(info *types.Info, x ast.Expr) bool {
	x = ast.Unparen(x)
	if tv := info.Types[x]; tv.Value != nil || tv.IsNil() {
		return true
	}
	lit, ok := x.(*ast.CompositeLit)
	if !ok || info.TypeOf(lit) == nil {
		return false
	}
	_, record := info.TypeOf(lit).Underlying().(*types.Struct)
	for _, elt := range lit.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if !record && info.Types[kv.Key].Value == nil {
				return false
			}
			elt = kv.Value
		}
		if !pureOmittedTestValue(info, elt) {
			return false
		}
	}
	return true
}
func selectedTestImport(im *ast.ImportSpec) string { s, _ := strconv.Unquote(im.Path.Value); return s }
// A receipt generated for a closed captured graph must describe the parser's
// exact input. Non-captured ordinary file selection keeps its prior behavior.
func (c *Compiler) selectedOriginalTestBytes(path string) ([]byte, error) {
	if raw, ok := c.capturedOriginalSource(path); ok {
		return raw, nil
	}
	if c.requiresStrictOriginalInput(path) {
		return nil, fmt.Errorf("missing captured original test source: %s", path)
	}
	return os.ReadFile(path)
}

func (c *Compiler) selectUnitFiles(selector string, names []string, approved ...map[*ast.ImportSpec]bool) {
	var alreadyInitialized map[*ast.ImportSpec]bool
	if len(approved) == 1 {
		alreadyInitialized = approved[0]
	} else if len(approved) != 0 {
		fail("test-file", "expected at most one closed import proof")
	}
	dir, err := filepath.EvalSymlinks(filepath.Join(c.root, selector))
	if err != nil {
		fail("test-file", err.Error())
	}
	var p *Package
	for _, k := range c.keys() {
		q := c.pkgs[k]
		if q.Dir == dir {
			p = q
			break
		}
	}
	if p == nil {
		fail("test-file", "selected package not loaded")
	}
	active := map[string]bool{}
	for _, n := range p.TestGoFiles {
		active[n] = true
	}
	want := map[string]bool{}
	for _, n := range names {
		if filepath.Base(n) != n || strings.ContainsAny(n, "/\\") || !strings.HasSuffix(n, "_test.go") || !active[n] {
			fail("test-file", "not an active same-package test basename: "+n)
		}
		if want[n] {
			fail("test-file", "duplicate test file: "+n)
		}
		want[n] = true
	}
	var kept, omitted []*ast.File
	var rows []testFileRecord
	excluded := map[string]bool{}
	imports := map[string]bool{}
	units := 0
	for _, f := range p.Files {
		path := c.fs.File(f.Pos()).Name()
		name := filepath.Base(path)
		selected := !active[name] || want[name]
		if selected {
			kept = append(kept, f)
			for _, im := range f.Imports {
				imports[selectedTestImport(im)] = true
			}
		} else {
			omitted = append(omitted, f)
			excluded[path] = true
			p.IgnoredGoFiles = append(p.IgnoredGoFiles, name)
		}
		if !active[name] {
			continue
		}
		roots := c.testFileRoots(p, f)
		for _, r := range roots {
			if r.Kind == "harness" {
				c.bad(f.Pos(), "test-harness", "TestMain(*testing.M) is not modeled; file selection cannot omit its effects")
			}
			if selected && r.Kind != "unit" {
				c.bad(f.Pos(), "test-file", "selected file mixes unit tests with "+r.Kind+" "+r.Name)
			}
			if selected && r.Kind == "unit" {
				units++
			}
		}
		raw, err := c.selectedOriginalTestBytes(path)
		if err != nil {
			fail("test-file", err.Error())
		}
		sha := sha256.Sum256(raw)
		rel, _ := filepath.Rel(c.root, path)
		reason := "explicitly selected"
		if !selected {
			reason = "not selected by --test-file"
		}
		rows = append(rows, testFileRecord{filepath.ToSlash(rel), hex.EncodeToString(sha[:]), selected, reason, roots})
	}
	if units == 0 {
		fail("test-file", "no registered Go unit tests in selected files")
	}
	for _, f := range omitted {
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				if x.Recv == nil && x.Name.Name == "init" {
					c.bad(x.Pos(), "test-init", "omitted test file defines package init")
				}
			case *ast.GenDecl:
				if x.Tok == token.VAR {
					for _, raw := range x.Specs {
						for _, v := range raw.(*ast.ValueSpec).Values {
							if !pureOmittedTestValue(p.Info, v) {
								c.bad(v.Pos(), "test-init", "omitted test initializer is not provably static")
							}
						}
					}
				}
			}
		}
		for _, im := range f.Imports {
			if im.Name != nil && (im.Name.Name == "_" || im.Name.Name == ".") {
				c.bad(im.Pos(), "test-init", "omitted test file uses a blank or dot import")
			}
			if !imports[selectedTestImport(im)] && !alreadyInitialized[im] {
				c.bad(im.Pos(), "test-init", "omitted-only test import may initialize a package")
			}
		}
		for _, group := range f.Comments {
			for _, m := range group.List {
				if strings.HasPrefix(m.Text, "//go:") && !strings.HasPrefix(m.Text, "//go:build ") {
					c.bad(m.Pos(), "test-init", "omitted test file has an unmodeled Go directive")
				}
			}
		}
	}
	dep := func(pos token.Pos, o types.Object) {
		if o != nil && o.Pos().IsValid() {
			if owner := c.fs.File(o.Pos()); owner != nil && excluded[owner.Name()] {
				c.bad(pos, "test-dependency", "selected code references "+o.Name()+" in omitted "+filepath.Base(owner.Name()))
			}
		}
	}
	for _, f := range kept {
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				dep(x.Pos(), p.Info.Uses[x])
			case *ast.SelectorExpr:
				if s := p.Info.Selections[x]; s != nil {
					dep(x.Pos(), s.Obj())
				}
			}
			return true
		})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Go < rows[j].Go })
	data, err := json.MarshalIndent(struct {
		Schema  string           `json:"schema"`
		Package string           `json:"package"`
		Files   []testFileRecord `json:"files"`
	}{"go2rust-test-files/v1", p.ImportPath, rows}, "", "  ")
	if err != nil {
		fail("test-file", err.Error())
	}
	c.files["go2rust-test-files.json"] = append(data, '\n')
	p.Files = kept
}
