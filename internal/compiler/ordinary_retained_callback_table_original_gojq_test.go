//go:build gojq_retained_original_qualification

package compiler

import (
	"crypto/sha1"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// This opt-in compiler test loads the authentic module. Only the
// separately scoped original workflow supplies its pinned checkout and
// offline cache. The authored callback witness does not run this probe.
func TestOrdinaryRetainedOriginalGoJQRole(t *testing.T) {
	root := os.Getenv("RUSTY_GOPHER_RETAINED_GOJQ_SOURCE")
	if root == "" || os.Getenv("GOMODCACHE") == "" {
		t.Fatal("requires the authenticated original GoJQ checkout and offline module cache")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	for key, value := range map[string]string{
		"GOENV": "off", "GOWORK": "off", "GOFLAGS": "", "GOTOOLCHAIN": "local",
		"GOPROXY": "off", "GOSUMDB": "off", "GOVCS": "*:off", "GOTELEMETRY": "off",
		"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "GOEXPERIMENT": "",
		"GIT_NO_REPLACE_OBJECTS": "1", "GIT_NO_LAZY_FETCH": "1", "GIT_OPTIONAL_LOCKS": "0",
	} {
		t.Setenv(key, value)
	}
	verify := func() {
		t.Helper()
		for rev, want := range map[string]string{
			"HEAD": "f4c2cfe4c7ef54436cc791250bc66cf33dc44c7b",
			"HEAD^{tree}": "3b476c5550aa956cbf63fcdca58a849c01fa45bb",
		} {
			raw, err := exec.Command("git", "--no-replace-objects", "-C", root, "rev-parse", rev).Output()
			if err != nil || strings.TrimSpace(string(raw)) != want {
				t.Fatalf("original GoJQ %s mismatch: %v", rev, err)
			}
		}
		raw, err := exec.Command("git", "--no-replace-objects", "-C", root, "status", "--porcelain=v1", "--untracked-files=normal").Output()
		if err != nil || len(raw) != 0 {
			t.Fatalf("original GoJQ checkout must remain unchanged: %v", err)
		}
	}
	verify()
	if v, err := exec.Command("go", "version").Output(); err != nil ||
		strings.TrimSpace(string(v)) != "go version go1.26.3 linux/amd64" {
		t.Fatal("requires Go1.26.3 Linux/amd64")
	}
	c := load(root, "", "./cmd/gojq", "", "omit", false, nil, false, false, nil, nil, nil, nil)
	auditOriginalGoJQRetainedDuplicateFunctions(t, c, root)
	verify()
}

// option_test.go stays in its real Go package and is authenticated here;
// only this role of the original option.go is type-checked and asserted.
// Running original Go or generated Rust tests is a separate scope.
func auditOriginalGoJQRetainedDuplicateFunctions(t *testing.T, c *Compiler, root string) {
	t.Helper()
	for name, want := range map[string]string{
		"option.go":      "f1a110fae3d549fd1973a62595fde1c04afc6dd6",
		"option_test.go": "75bbf4fcb91716b7f0bd7bab1e9a8b6df51743a9",
	} {
		raw, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || fmt.Sprintf("%x", sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00", len(raw))), raw...))) != want {
			t.Fatalf("unchanged retained callback source authentication failed for %s: %v", name, err)
		}
	}
	p := c.pkgs["github.com/itchyny/gojq"]
	if p == nil || p.Type == nil || p.Info == nil {
		t.Fatal("original GoJQ package was not loaded")
	}
	ctor, _ := p.Type.Scope().Lookup("withFunction").(*types.Func)
	rec, _ := p.Type.Scope().Lookup("function").(*types.TypeName)
	compiler, _ := p.Type.Scope().Lookup("compiler").(*types.TypeName)
	if ctor == nil || rec == nil || compiler == nil {
		t.Fatal("original GoJQ custom table owner missing")
	}
	var field, cb *types.Var
	for _, role := range []struct {
		d *types.TypeName
		f string
		v **types.Var
	}{{compiler, "customFuncs", &field}, {rec, "callback", &cb}} {
		s := role.d.Type().Underlying().(*types.Struct)
		for i := 0; i < s.NumFields(); i++ {
			if f := s.Field(i); f.Name() == role.f {
				*role.v = f
			}
		}
	}
	var decl *ast.FuncDecl
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok && p.Info.Defs[d.Name] == ctor {
				decl = d
			}
		}
	}
	if decl == nil || decl.Body == nil || len(decl.Body.List) != 3 {
		t.Fatal("original returned option source changed")
	}
	r, _ := decl.Body.List[2].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		t.Fatal("original returned option missing")
	}
	installer, _ := ast.Unparen(r.Results[0]).(*ast.FuncLit)
	if installer == nil || len(installer.Body.List) != 2 {
		t.Fatal("original installer and two distinct map branches missing")
	}
	branch, _ := installer.Body.List[1].(*ast.IfStmt)
	plan := planOrdinaryRetainedCallbackTable(p, decl, installer, branch, field, cb)
	if plan == nil {
		t.Fatal("cannot establish the original previous-state/arity callback binding")
	}
	for _, want := range []struct {
		node ast.Node
		line int
	}{{plan.oldRead, 68}, {plan.install, 82}, {plan.replace, 72}, {plan.merge.dispatch.lit, 74},
		{plan.merge.newCall, 76}, {plan.merge.oldCall, 78}} {
		pos := c.fs.PositionFor(want.node.Pos(), false)
		if filepath.Base(pos.Filename) != "option.go" || pos.Line != want.line {
			t.Fatalf("unexpected original standard callback path: %s, want option.go:%d", pos, want.line)
		}
	}
	t.Log("checked unchanged GoJQ option old-value and new nullable handle; original TestWithFunctionDuplicateName authenticated but not executed")
}
