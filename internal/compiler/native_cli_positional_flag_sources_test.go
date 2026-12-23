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

func TestNativeCLIPositionalFlagHeadersStayDistinct(t *testing.T) {
	const literal = "package p\n" + "import \"reflect\"\n" +
		"type flags struct { arg []any " + "\x60long:\"args\" positional:\"\"\x60" +
		"; jarg []any " + "\x60long:\"jsonargs\" positional:\"\"\x60" + " }\n" +
		`type app struct{}
type bad struct { err error }
func (e *bad) Error() string { return e.err.Error() }
func flagsHelp(any) string { return "help" }
func read(args []string, obj any) ([]string, error) {
	var active reflect.Value
	slot := reflect.ValueOf(obj).Elem().Field(0)
	if active.IsValid() {
		for _, raw := range args {
			active.Set(reflect.Append(active, reflect.ValueOf(raw)))
		}
	}
	if active.IsValid() && len(args) > 0 {
		active.Set(reflect.Append(active, reflect.ValueOf(args[0])))
	}
	if slot.IsValid() {
		for active.IsValid() && active.Len() > slot.Len() {
			slot.Set(reflect.Append(slot, reflect.Zero(slot.Type().Elem())))
		}
		active = slot
	} else {
		slot.Set(reflect.Append(slot, reflect.ValueOf(args[0])))
	}
	return args, nil
}
func (r *app) run(args []string) (err error) {
	var opts flags
	args, err = read(args, &opts)
	if err != nil { return &bad{err} }
	if len(args) == 0 { _ = flagsHelp(&opts); return nil }
	position := opts.arg
	for _, v := range opts.jarg { _ = v }
	_ = position
	return nil
}
`
	plan := func(src string) *nativeCLIPositionalFlagSources {
		t.Helper()
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "flags.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
			Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		pkg, err := (&types.Config{Importer: importer.Default()}).Check("example.invalid/headers", fs, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		decls := map[string]*ast.FuncDecl{}
		for _, d := range file.Decls {
			if f, ok := d.(*ast.FuncDecl); ok {
				decls[f.Name.Name] = f
			}
		}
		p := &Package{Type: pkg, Info: info, Files: []*ast.File{file}}
		return prepareNativeCLIPositionalFlagSources(p, decls["run"], decls["read"], decls["flagsHelp"])
	}
	q := plan(literal)
	if q == nil || q.argsRead == q.jsonRead || q.stores.pad == nil || q.stores.switchSlot == nil ||
		q.ownsSource(&Compiler{}, q.pkg, q.argsRead, nil) {
		t.Fatal("expected a pure typed split only, not a live provider")
	}
	tests := []struct{ old, new string }{
		{"position := opts.arg", "position := opts.jarg"},
		{"_ = position", "_ = position; _ = &opts"},
		{"_ = flagsHelp(&opts); return nil", "_ = flagsHelp(&opts)"},
		{"reflect.Zero(slot.Type().Elem())", `reflect.ValueOf("not nil")`},
		{"if active.IsValid() && len(args) > 0", "if len(args) > 0"},
	}
	for _, tt := range tests {
		s := strings.Replace(literal, tt.old, tt.new, 1)
		if s == literal || plan(s) != nil {
			t.Fatalf("unsafe header source remained admitted: %+v", tt)
		}
	}
}
