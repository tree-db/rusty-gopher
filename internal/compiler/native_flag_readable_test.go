package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func typedReadableFlagSource(t *testing.T, source string) (*Package, *ast.FuncDecl, *Compiler) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "settings.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Implicits:  map[ast.Node]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	config := types.Config{Importer: importer.Default()}
	pkg, err := config.Check("example.invalid/flag-layout", fset, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{Name: "main", ImportPath: pkg.Path()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{root: ".", fs: fset, pkgs: map[string]*Package{pkg.Path(): p}}
	c.planReadableLayout()
	for _, raw := range file.Decls {
		if root, ok := raw.(*ast.FuncDecl); ok {
			return p, root, c
		}
	}
	t.Fatal("missing typed source main")
	return nil, nil, nil
}

func TestReadableNativeFlagBindsRealOrderedSlots(t *testing.T) {
	const source = `package main

import (
    option "flag"
    "fmt"
)

func main() {
    retryCount := option.Int("n", 2, "count")
    traceLogs := option.Bool("trace", false, "trace")
    option.Parse()
    fmt.Println("n:", *retryCount)
    fmt.Println("trace:", *traceLogs)
}
`
	p, root, layout := typedReadableFlagSource(t, source)
	old := lowerNativeFlagCommand(p, root, nil)
	wantLegacy := "pub fn g_main() {\nuse crate::go_native_flag as flags;\nlet argv = flags::argv();\n" +
		"let mut f0 = flags::Set::global(&argv);\n" +
		"f0.add(&[110,], &[99,111,117,110,116,], flags::Value::Int(2i64));\n" +
		"f0.add(&[116,114,97,99,101,], &[116,114,97,99,101,], flags::Value::Bool(false));\n" +
		"f0.parse(&argv[1..]);\nflags::line(&[(&[110,58,]).to_vec(),f0.value(0)]);\n" +
		"flags::line(&[(&[116,114,97,99,101,58,]).to_vec(),f0.value(1)]);\n}\n"
	if old != wantLegacy {
		t.Fatalf("legacy emitter changed:\n%s", old)
	}
	want := []string{
		"pub fn main()",
		"let retry_count = _rg_global_flags.bind(b\"n\", b\"count\", _rg_flags::Value::Int(2i64));",
		"let trace_logs = _rg_global_flags.bind(b\"trace\", b\"trace\", _rg_flags::Value::Bool(false));",
		"_rg_global_flags.parse(&_rg_args[1..]);",
		"_rg_global_flags.value(retry_count)",
		"_rg_global_flags.value(trace_logs)",
	}
	now := lowerNativeFlagCommand(p, root, layout)
	offset := 0
	for _, part := range want {
		at := strings.Index(now[offset:], part)
		if at < 0 {
			t.Fatalf("missing ordered readable typed binding %q:\n%s", part, now)
		}
		offset += at + len(part)
	}
	if strings.Contains(now, "g_main") || strings.Contains(now, "f0.add") || strings.Contains(now, "&[110,]") {
		t.Fatalf("readable emitter leaked legacy symbol or byte array:\n%s", now)
	}
}

func TestReadableNativeFlagNamesSeparateSubcommands(t *testing.T) {
	const source = `package main

import (
    "flag"
    "fmt"
    "os"
)

func main() {
    packCmd := flag.NewFlagSet("pack", flag.ExitOnError)
    outputPath := packCmd.String("out", "a", "dest")
    listCmd := flag.NewFlagSet("list", flag.ExitOnError)
    showNames := listCmd.Bool("names", false, "show names")
    if len(os.Args) < 2 {
        os.Exit(1)
    }
    switch os.Args[1] {
    case "pack":
        packCmd.Parse(os.Args[2:])
        fmt.Println(*outputPath)
    case "list":
        listCmd.Parse(os.Args[2:])
        fmt.Println(*showNames)
    default:
        os.Exit(1)
    }
}
`
	p, root, layout := typedReadableFlagSource(t, source)
	out := lowerNativeFlagCommand(p, root, layout)
	for _, part := range []string{
		"let mut pack_cmd = _rg_flags::Set::local(b\"pack\");",
		"let mut list_cmd = _rg_flags::Set::local(b\"list\");",
		"let output_path = pack_cmd.bind(",
		"let show_names = list_cmd.bind(",
		"if _rg_args.len() < 2 {",
		"match _rg_args[1].as_slice() {",
		"pack_cmd.parse(&_rg_args[2..]);",
		"list_cmd.parse(&_rg_args[2..]);",
		"pack_cmd.value(output_path)",
		"list_cmd.value(show_names)",
	} {
		if !strings.Contains(out, part) {
			t.Fatalf("typed scope/name missing %q:\n%s", part, out)
		}
	}
}
