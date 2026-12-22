package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

const readableStdinWitness = `package main
import (
	scan "bufio"
	"fmt"
	"os"
	"strings"
)
func main() {
	stdinScan := scan.NewScanner(os.Stdin)
	for stdinScan.Scan() {
		readLine := stdinScan.Text()
		read_line := strings.ToUpper(readLine)
		match := read_line
		fmt.Println(match)
	}
	if scanErr := stdinScan.Err(); scanErr != nil {
		fmt.Fprintln(os.Stderr, "error:", scanErr)
		os.Exit(1)
	}
}
`

func typedReadableStdinWitness(t *testing.T, source string) *Compiler {
	t.Helper()
	fs := token.NewFileSet()
	root := t.TempDir()
	file, err := parser.ParseFile(fs, filepath.Join(root, "stdin-witness.go"), source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
		Implicits:  map[ast.Node]types.Object{},
	}
	const path = "example.invalid/readable-stdin"
	files := []*ast.File{file}
	pkg, err := (&types.Config{Importer: importer.ForCompiler(fs, "source", nil)}).Check(path, fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{Name: pkg.Name(), ImportPath: path}, Type: pkg, Info: info, Files: files}
	return &Compiler{
		fs: fs, root: root, pkgs: map[string]*Package{path: p},
		stockScannerBufio: true, stockProcessOS: true, stockStringByte: true,
		standardFmtErrors: true,
	}
}

func TestReadableStdinLinesReusesCompleteProof(t *testing.T) {
	// Only parser/types/planner, no Go subprocess or generated program.
	c := typedReadableStdinWitness(t, readableStdinWitness)
	before := c.planNativeStdinLines()
	if before == nil || !before.upper || len(before.imports) != 4 || c.nativeStdinLines != nil || c.usesStd || c.usesSlice {
		t.Fatal("expected a complete stdin plan without changing compiler state")
	}
	for _, part := range []string{
		"pub fn g_main()", "let mut _g_scanner =", "while _g_scanner.scan()",
		"let _g_line_0 = _g_scanner.text()", "_g_line_0.clone()",
		"if let Some(_g_scan_err) = _g_scanner.error()", "_g_scan_err.clone()",
	} {
		if !strings.Contains(before.body, part) {
			t.Errorf("legacy body lost %q: %s", part, before.body)
		}
	}
	c.checkReadableSurface()
	c.planReadableLayout()
	after := c.planNativeStdinLines()
	if after == nil || !after.upper || before.main != after.main || before.start != after.start || len(after.imports) != 4 {
		t.Fatal("readable layout changed the admitted operations")
	}
	bindings := map[string]string{}
	for _, symbol := range c.rustLayout.Symbols {
		bindings[symbol.GoName] = symbol.RustName
	}
	collision := bindings["read_line"]
	if bindings["main"] != "main" || bindings["stdinScan"] != "stdin_scan" ||
		bindings["readLine"] != "read_line" || !strings.HasPrefix(collision, "read_line_") ||
		bindings["match"] != "match_" || bindings["scanErr"] != "scan_err" {
		t.Fatalf("unexpected typed readable names: %#v", bindings)
	}
	for _, part := range []string{
		"pub fn main()", "let mut stdin_scan =", "while stdin_scan.scan()",
		"let read_line = stdin_scan.text()", "let " + collision + " = crate::go_std::strings_to_upper(read_line.clone())",
		"let match_ = " + collision + ".clone()", "line(&[match_.clone()])",
		"if let Some(scan_err) = stdin_scan.error()", "scan_err.clone()",
	} {
		if !strings.Contains(after.body, part) {
			t.Errorf("readable body does not use planned binding %q: %s", part, after.body)
		}
	}
	if strings.Contains(after.body, "_g_") {
		t.Fatal("readable body retained a generated scanner binding")
	}
}

func TestReadableStdinLinesDoesNotGrantPartialCoverage(t *testing.T) {
	// Both inputs are ordinary valid source. Only inspect a typed plan:
	// a complete scanner graph cannot grant a pass to more declarations.
	c := typedReadableStdinWitness(t, readableStdinWitness+"\nfunc extra() string { return \"ordinary\" }\n")
	if c.planNativeStdinLines() != nil {
		t.Fatal("the proof incorrectly covered an unrelated declaration")
	}
	c = typedReadableStdinWitness(t, readableStdinWitness)
	c.stockScannerBufio = false
	if c.planNativeStdinLines() != nil {
		t.Fatal("stock scanner identity is required")
	}
}
