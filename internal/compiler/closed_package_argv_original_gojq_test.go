//go:build gojq_original_argv_qualification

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

// This checks the unchanged production argv and borrowed stream roles of
// one physical Go import. It does not select a Rust runtime, permit any
// import, check initialization or qualify the GoJQ command.
func TestClosedArgvOriginalGoJQRole(t *testing.T) {
	root := os.Getenv("RUSTY_GOPHER_EAGER_GOJQ_SOURCE")
	if root == "" {
		t.Fatal("requires the qualification lane's pinned original GoJQ checkout")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOENV", "off")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GOOS", "linux")
	t.Setenv("GOARCH", "amd64")
	t.Setenv("GOAMD64", "v1")
	t.Setenv("CGO_ENABLED", "0")
	t.Setenv("GOEXPERIMENT", "")
	verify := func() {
		t.Helper()
		for rev, want := range map[string]string{
			"HEAD":        "f4c2cfe4c7ef54436cc791250bc66cf33dc44c7b",
			"HEAD^{tree}": "3b476c5550aa956cbf63fcdca58a849c01fa45bb",
		} {
			raw, err := exec.Command("git", "--no-replace-objects", "-C", root, "rev-parse", rev).Output()
			if err != nil || strings.TrimSpace(string(raw)) != want {
				t.Fatalf("original GoJQ %s mismatch: %v", rev, err)
			}
		}
		raw, err := exec.Command("git", "--no-replace-objects", "-C", root, "status", "--porcelain=v1", "--untracked-files=normal").Output()
		if err != nil || len(raw) != 0 {
			t.Fatalf("GoJQ working source is not unchanged: %v", err)
		}
		for n, want := range map[string]string{
			"cli/cli.go":       "25d67b5651adf2ce83e062f2f75ba6c3751791f6",
			"cli/flags.go":     "1383c8b86cba833dde470a96c7fbe2cd8189f0f8",
			"cli/run.go":       "242a4dea4047655877aebb06ff56f04ba03eef0d",
			"cmd/gojq/main.go": "0fded1d12da68b5bc87644013cd81ef731003a4e",
		} {
			src, err := os.ReadFile(filepath.Join(root, n))
			if err != nil {
				t.Fatal(err)
			}
			blob := append([]byte(fmt.Sprintf("blob %d\x00", len(src))), src...)
			if fmt.Sprintf("%x", sha1.Sum(blob)) != want {
				t.Fatalf("GoJQ role source %s is not the pinned Git blob", n)
			}
		}
	}
	verify()
	version, err := exec.Command("go", "version").Output()
	if err != nil || strings.TrimSpace(string(version)) != "go version go1.26.3 linux/amd64" {
		t.Fatal("requires Go1.26.3 Linux/amd64")
	}
	c := load(root, "", "./cmd/gojq", "", "omit", false, nil, false, false, nil, nil, nil, nil)
	p := c.pkgs["github.com/itchyny/gojq/cli"]
	if p == nil || !c.stockProcessOS || c.pkgs["os"] != nil {
		t.Fatal("original command did not load with the exact selected cli dependency and stock os")
	}
	owner, ok := closedArgvMetadata(p)
	if !ok {
		t.Fatal("original cli does not fit the checked source ownership boundary")
	}
	proof := &closedArgvProof{
		functions: map[*types.Func]closedArgvFunction{},
		active:    map[closedArgvParameter]bool{},
		approved:  map[closedArgvParameter]bool{},
	}
	var origins []*ast.SelectorExpr
	var bindingFile *ast.File
	var bindingSpec *ast.ImportSpec
	for _, file := range p.Files {
		if !proof.registerArgvFunctions(owner, file) {
			t.Fatal("original cli has an unowned declaration")
		}
		physical := c.fs.File(file.Pos())
		if physical == nil || filepath.Clean(physical.Name()) != filepath.Join(root, "cli", "run.go") {
			continue
		}
		bindingFile = file
		for _, spec := range file.Imports {
			if binding := testImportObject(p, spec); binding != nil && binding.Imported().Path() == "os" {
				if bindingSpec != nil {
					t.Fatal("multiple physical os bindings in pinned cli.run.go")
				}
				bindingSpec = spec
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || p.Info.Selections[sel] != nil {
				return true
			}
			id, _ := sel.X.(*ast.Ident)
			binding, _ := p.Info.Uses[id].(*types.PkgName)
			if binding != nil && binding.Imported().Path() == "os" &&
				p.Info.Uses[sel.Sel] == binding.Imported().Scope().Lookup("Args") {
				origins = append(origins, sel)
			}
			return true
		})
	}
	if len(origins) != 1 || !proof.argvUse(owner, origins[0], true) {
		t.Fatal("unchanged cli.Run did not prove its stock argv suffix backward through all original uses")
	}
	want := map[string]bool{"run": true, "runInternal": true, "parseFlags": true}
	for key := range proof.approved {
		if key.index != 0 || key.fn.Pkg() != p.Type || !want[key.fn.Name()] {
			t.Fatalf("unexpected alias of the original argv backing: %s formal %d", key.fn.Name(), key.index)
		}
		delete(want, key.fn.Name())
	}
	if len(want) != 0 {
		t.Fatalf("missing proved original argv formals: %v", want)
	}
	if bindingSpec == nil {
		t.Fatal("the authenticated CLI launcher has no physical os import")
	}
	if c.planBorrowedProcessBinding(p, bindingFile, bindingSpec, nil) != nil {
		t.Fatal("borrowed stream roles alone sealed an unproven argv binding")
	}
	mixed := c.planBorrowedProcessBinding(p, bindingFile, bindingSpec,
		[]processOSClaim{{selector: origins[0], role: processOSArgs}})
	if mixed == nil || len(mixed.binding.sites) != 4 || len(mixed.fields) != 3 ||
		mixed.binding.sites[origins[0]] != processOSArgs {
		t.Fatal("the actual GoJQ run.go binding did not seal argv and all borrowed fields")
	}
	wantFields := map[borrowedProcessFileRole]string{
		borrowedProcessStdin: "inStream", borrowedProcessStdout: "outStream", borrowedProcessStderr: "errStream",
	}
	for _, field := range mixed.fields {
		if wantFields[field.role] != field.field.Name() {
			t.Fatalf("wrong original borrowed field: %s", field.field.Name())
		}
		delete(wantFields, field.role)
	}
	if len(wantFields) != 0 {
		t.Fatalf("unqualified original borrowed fields: %v", wantFields)
	}
	verify()
	t.Log("unchanged cli.Run: four exact os sites in one physical binding. The argv suffix only uses len, ranges, indexed string values and spread into independently fresh rest through run, runInternal and parseFlags; the three process files initialize the original typed stream fields. This is not a generated Rust application or runtime proof.")
}
