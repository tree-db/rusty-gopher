//go:build gojq_original_registry_qualification

package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The dedicated hosted scope compiles this exact test separately. Ambient
// test suites neither skip an optional entry nor claim original app coverage.
func TestEagerLiteralOriginalGoJQRegistry(t *testing.T) {
	root := os.Getenv("RUSTY_GOPHER_EAGER_GOJQ_SOURCE")
	if root == "" {
		t.Fatal("requires the qualification lane's pinned unmodified GoJQ checkout")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "builtin.go")
	lexerPath := filepath.Join(root, "lexer.go")
	parserPath := filepath.Join(root, "parser.go")
	colorPath := filepath.Join(root, "cli", "color.go")
	encoderPath := filepath.Join(root, "cli", "encoder.go")
	verify := func() {
		t.Helper()
		for rev, want := range map[string]string{
			"HEAD": "f4c2cfe4c7ef54436cc791250bc66cf33dc44c7b",
			"HEAD^{tree}": "3b476c5550aa956cbf63fcdca58a849c01fa45bb",
		} {
			raw, err := exec.Command("git", "--no-replace-objects", "-C", root, "rev-parse", rev).Output()
			if err != nil || strings.TrimSpace(string(raw)) != want {
				t.Fatalf("native GoJQ original %s identity differs: %v", rev, err)
			}
		}
		status, err := exec.Command("git", "--no-replace-objects", "-C", root, "status", "--porcelain=v1", "--untracked-files=normal").Output()
		if err != nil || len(status) != 0 {
			t.Fatalf("native GoJQ source tree is not unchanged: %v\n%s", err, status)
		}
		body, err := os.ReadFile(path)
		if err != nil || len(body) != 32187 ||
			fmt.Sprintf("%x", sha256.Sum256(body)) != "fd9ee518fddd56187c0975356943b0b81f20b938cd6b2f9f7c42bc89994586e2" {
			t.Fatalf("original builtin.go identity differs: %v", err)
		}
		lex, err := os.ReadFile(lexerPath)
		if err != nil || len(lex) != 10977 ||
			fmt.Sprintf("%x", sha256.Sum256(lex)) != "1a3b2cdea6944e12eb91c154e47094d4f3c364783eda0928e03d385c7817850d" {
			t.Fatalf("original lexer.go identity differs: %v", err)
		}
		grammar, err := os.ReadFile(parserPath)
		if err != nil || len(grammar) != 38880 ||
			fmt.Sprintf("%x", sha256.Sum256(grammar)) != "49fca03c5e1969d3d1888c0d58e803252bf21016501a8885fedba83cd199b020" {
			t.Fatalf("original parser.go identity differs: %v", err)
		}
		for file, want := range map[string]struct { bytes int; sha string }{
			colorPath: {1292, "7078581518402a043e2cdbfa95035760e7385caa0ae7bdf6500222f90b43821d"},
			encoderPath: {5170, "71786372c27e6eaef395bf3ab9938e9e1a6e48c6ca1f112c399bb31407426eed"},
		} {
			data, err := os.ReadFile(file)
			if err != nil || len(data) != want.bytes || fmt.Sprintf("%x", sha256.Sum256(data)) != want.sha {
				t.Fatalf("original CLI palette source identity differs: %s %v", file, err)
			}
		}
	}
	verify()
	goVersion, err := exec.Command("go", "version").Output()
	if err != nil || strings.TrimSpace(string(goVersion)) != "go version go1.26.3 linux/amd64" {
		t.Fatal("original GoJQ startup qualification requires pinned native Go1.26.3 Linux/amd64")
	}
	binary := filepath.Join(t.TempDir(), "gojq-native")
	command := exec.Command("go", "build", "-p", "2", "-trimpath", "-buildvcs=false", "-o", binary, "./cmd/gojq")
	command.Dir = root
	if raw, err := command.CombinedOutput(); err != nil {
		t.Fatalf("native build of the actual unchanged GoJQ command: %v\n%s", err, raw)
	}
	if st, err := os.Lstat(binary); err != nil || !st.Mode().IsRegular() {
		t.Fatalf("native unchanged GoJQ build did not produce a command: %v", err)
	}
	verify()
	c := load(root, "", "./cmd/gojq", "", "omit", false, nil, false, false, nil, nil, nil, nil)
	p := c.pkgs["github.com/itchyny/gojq"]
	if p == nil {
		t.Fatal("actual GoJQ core dependency not typed")
	}
	var matched *eagerLiteralAssignment
	var originalInit *ast.FuncDecl
	for _, file := range p.Files {
		name := c.fs.File(file.Pos()).Name()
		if filepath.Clean(name) != filepath.Clean(path) {
			continue
		}
		for _, raw := range file.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok {
				matched = planEagerLiteralAssignment(p, d)
				originalInit = d
			}
		}
	}
	if matched == nil || matched.destination.Name() != "builtinFuncDefs" ||
		len(matched.root.entries) != 62 || len(matched.records) != 25 {
		t.Fatalf("actual untouched builtin registry literal is not fully classified: %#v", matched)
	}
	reads := checkedEagerRegistryReaders(p, originalInit, matched)
	if reads == nil || len(reads.lookup) != 1 || len(reads.ranges) != 1 {
		t.Fatalf("original registry header has a use outside the typed startup, lookup and range: %#v", reads)
	}
	var pointers, emptySlices int
	var visit func(*eagerLiteralValue)
	visit = func(v *eagerLiteralValue) {
		if v == nil {
			return
		}
		if v.kind == eagerLiteralPointer {
			pointers++
		}
		if v.kind == eagerLiteralSlice && len(v.elems) == 0 {
			emptySlices++
		}
		visit(v.pointee)
		for _, x := range v.fields {
			visit(x.value)
		}
		for _, x := range v.elems {
			visit(x)
		}
		for _, x := range v.entries {
			visit(x.key)
			visit(x.value)
		}
	}
	visit(matched.root)
	e := Emitter{c: c, p: p}
	rust := e.emitEagerLiteralValue(matched.root)
	if pointers == 0 || emptySlices == 0 || strings.Count(rust, ">::new(") != pointers ||
		strings.Count(rust, ">::literal(vec![])") != emptySlices {
		t.Fatalf("actual generated value omits an original fresh pointer/allocated empty slice: %d/%d", pointers, emptySlices)
	}
	// This private original map is declared rather than assigned by init.
	// Read the real checker order and lookup census; do not transplant it.
	var keywords *eagerLiteralAssignment
	for _, file := range p.Files {
		if filepath.Clean(c.fs.File(file.Pos()).Name()) != filepath.Clean(lexerPath) {
			continue
		}
		for _, raw := range file.Decls {
			if decl, ok := raw.(*ast.GenDecl); ok && decl.Tok == token.VAR {
				for _, raw := range decl.Specs {
					if owned := planEagerScalarMapDeclaration(p, raw.(*ast.ValueSpec)); owned != nil {
						if keywords != nil {
							t.Fatal("unexpected second original scalar map declaration")
						}
						keywords = owned
					}
				}
			}
		}
	}
	if keywords == nil || keywords.destination.Name() != "keywords" || len(keywords.root.entries) != 21 {
		t.Fatal("lost actual original lexical keyword table")
	}
	keyReads := checkedEagerRegistryUses(p, keywords, nil, false)
	rows, rowErr := checkedPackageInitialization(p.Type, p.Info)
	stores := 0
	for _, row := range rows {
		if len(row.destinations) == 1 && row.destinations[0] == keywords.destination &&
			row.expression == keywords.root.source {
			stores++
		}
	}
	if rowErr != nil || keyReads == nil || len(keyReads.lookup) != 1 || len(keyReads.ranges) != 0 || stores != 1 {
		t.Fatalf("lost original keyword header/census/init order: %v", rowErr)
	}
	// The generated parser's closed scalar tables are actual declarations,
	// not compiler-side snapshots or a reduced parser. The separate empty
	// anonymous-record table is checked by its own zero-length range proof.
	var arrays, scalarReads, lengthUses int
	var emptyRecord *eagerEmptyRecordArray
	for _, file := range p.Files {
		if filepath.Clean(c.fs.File(file.Pos()).Name()) != filepath.Clean(parserPath) { continue }
		for _, raw := range file.Decls {
			decl, _ := raw.(*ast.GenDecl)
			if decl == nil || decl.Tok != token.VAR { continue }
			for _, raw := range decl.Specs {
				if array := planEagerStartupArray(p, raw.(*ast.ValueSpec)); array != nil {
					arrays++
					scalarReads += len(array.reads)
					lengthUses += len(array.lengths)
					stores := 0
					for _, row := range rows {
						if len(row.destinations) == 1 && row.destinations[0] == array.slot &&
							ast.Unparen(row.expression) == array.source { stores++ }
					}
					if stores != 1 { t.Fatalf("missing original parser table InitOrder row: %s", array.slot.Name()) }
				} else if empty := planEagerEmptyRecordArray(p, raw.(*ast.ValueSpec)); empty != nil {
					if emptyRecord != nil { t.Fatal("unexpected second original empty-record startup table") }
					emptyRecord = empty
				}
			}
		}
	}
	if arrays != 13 || scalarReads != 38 || lengthUses != 6 {
		t.Fatalf("original scalar parser table/header census: %d tables %d reads %d lengths", arrays, scalarReads, lengthUses)
	}
	if emptyRecord == nil || emptyRecord.slot.Name() != "yyErrorMessages" || len(emptyRecord.ranges) != 1 {
		t.Fatal("lost exact original empty error-message array and range")
	}
	stores = 0
	for _, row := range rows {
		if len(row.destinations) == 1 && row.destinations[0] == emptyRecord.slot &&
			ast.Unparen(row.expression) == emptyRecord.source { stores++ }
	}
	if stores != 1 { t.Fatal("missing original empty error-message InitOrder row") }
	// Original mutable palette slice headers, not pre-rendered color text.
	cli := c.pkgs["github.com/itchyny/gojq/cli"]
	if cli == nil { t.Fatal("actual CLI package not typed") }
	setter, _ := cli.Type.Scope().Lookup("setColors").(*types.Func)
	var palette *eagerByteHeaderRoster
	for _, file := range cli.Files {
		if filepath.Clean(c.fs.File(file.Pos()).Name()) == filepath.Clean(colorPath) {
			palette = planEagerByteHeaderRoster(cli, file, setter)
		}
	}
	if palette == nil || len(palette.slots) != 9 || len(palette.order) != 8 ||
		len(palette.reads) != 18 || len(palette.writes) != 2 {
		t.Fatal("lost original palette initializer/slot/address/reader census")
	}
	nils := 0
	for _, q := range palette.slots {
		if q.ctor == nil { nils++ }
	}
	if nils != 2 { t.Fatal("nil palette headers were not retained as distinct original slots") }
	verify()
	t.Logf("native original GoJQ command built; original builtin.go: %d keys, %d recursively defined record types, %d fresh typed pointer allocations, %d allocated empty slices; no complete generated Rust app proof",
		len(matched.root.entries), len(matched.records), pointers, emptySlices)
}
