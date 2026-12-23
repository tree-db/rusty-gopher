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

type cliProcessFixtureImporter struct {
	core *types.Package
	std types.Importer
}

func (x cliProcessFixtureImporter) Import(path string) (*types.Package, error) {
	if path == x.core.Path() {
		return x.core, nil
	}
	return x.std.Import(path)
}

func TestNativeCLIProcessKeepsOneRealRunAndOriginalErrorPrecedence(t *testing.T) {
	const core = `package core
type Iter interface { Next() (any, bool) }
type Code struct{}
func (*Code) Run(any, ...any) Iter { return nil }
type HaltError struct{}
func (*HaltError) Value() any { return nil }
func (*HaltError) Error() string { return "halt" }
func Marshal(any) ([]byte, error) { return nil, nil }
`
	const fixture = `package entry
import ("fmt"; "io"; gojq "checked/core")
const name = "gojq"
const otherName = "gojq"
type inputIter interface { Next() (any, bool) }
type cli struct { errStream io.Writer; argvalues []any }
type emptyError struct { err error }
func (*emptyError) Error() string { return "" }
func (*cli) printValues(gojq.Iter) error { return nil }
func (cli *cli) process(iter inputIter, code *gojq.Code) error {
	var err error
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if e, ok := v.(error); ok {
			fmt.Fprintf(cli.errStream, "%s: %s\n", name, e)
			err = e
			continue
		}
		if e := cli.printValues(code.Run(v, cli.argvalues...)); e != nil {
			if e, ok := e.(*gojq.HaltError); ok {
				if v := e.Value(); v != nil {
					if str, ok := v.(string); ok {
						cli.errStream.Write([]byte(str))
					} else {
						bs, _ := gojq.Marshal(v)
						cli.errStream.Write(bs)
						cli.errStream.Write([]byte{'\n'})
					}
				}
				err = e
				break
			}
			fmt.Fprintf(cli.errStream, "%s: %s\n", name, e)
			err = e
		}
	}
	if err != nil {
		return &emptyError{err}
	}
	return nil
}
`
	parse := func(src string) (*token.FileSet, *ast.File) {
		t.Helper()
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "checked.go", src, parser.SkipObjectResolution)
		if err != nil { t.Fatal(err) }
		return fs, file
	}
	fset, file := parse(core)
	dep, err := (&types.Config{}).Check("checked/core", fset, []*ast.File{file}, nil)
	if err != nil { t.Fatal(err) }
	std := importer.Default()
	plan := func(src string) *nativeCLIProcessSource {
		t.Helper()
		fs, f := parse(src)
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
			Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
		pkg, err := (&types.Config{Importer: cliProcessFixtureImporter{dep, std}}).
			Check("checked/entry", fs, []*ast.File{f}, info)
		if err != nil { t.Fatal(err) }
		p := &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
		named := func(owner *types.Package, key string) *types.Named {
			return owner.Scope().Lookup(key).Type().(*types.Named)
		}
		method := func(owner *types.Package, target types.Type, name string) *types.Func {
			return types.NewMethodSet(target).Lookup(owner, name).Obj().(*types.Func)
		}
		var fmtPkg *types.Package
		for _, imported := range pkg.Imports() {
			if imported.Path() == "fmt" { fmtPkg = imported }
		}
		r := named(pkg, "cli")
		rec := r.Underlying().(*types.Struct)
		o := nativeCLIProcessOperations{
			next: method(pkg, named(pkg, "inputIter"), "Next"),
			run: method(dep, types.NewPointer(named(dep, "Code")), "Run"),
			print: method(pkg, types.NewPointer(r), "printValues"),
			haltValue: method(dep, types.NewPointer(named(dep, "HaltError")), "Value"),
			marshal: dep.Scope().Lookup("Marshal").(*types.Func),
			write: method(nil, rec.Field(0).Type(), "Write"),
			format: fmtPkg.Scope().Lookup("Fprintf").(*types.Func),
			args: rec.Field(1), stderr: rec.Field(0), halt: named(dep, "HaltError"), printed: named(pkg, "emptyError"),
		}
		fn := method(pkg, types.NewPointer(r), "process")
		return prepareNativeCLIProcessSource(p, logicalDecl(p, fn), o)
	}
	q := plan(fixture)
	if q == nil || q.run == nil || !q.run.Ellipsis.IsValid() || q.writes[0] == q.writes[1] || q.ready(nil, nil, nil, nativeCLIProcessAuthorities{}) {
		t.Fatal("original controls lost their distinct sites or gained uninstalled authority")
	}
	for _, change := range []struct{ old, next string }{
		{"err = e\n\t\t\tcontinue", "err = e\n\t\t\tbreak"},
		{"code.Run(v, cli.argvalues...)", "code.Run(v, nil...)"},
		{"err = e\n\t\t\t\tbreak", "err = e\n\t\t\t\tcontinue"},
		{"[]byte{'\\n'}", "[]byte{' '}"},
		{"return &emptyError{err}", "return err"},
	} {
		bad := strings.Replace(fixture, change.old, change.next, 1)
		if bad == fixture || plan(bad) != nil { t.Fatal("unmatched/mutated original processing shape passed:", change.old) }
	}
	// The second error is separately printed with the same actual label.
	const line = "fmt.Fprintf(cli.errStream, \"%s: %s\\n\", name, e)"
	i := strings.LastIndex(fixture, line)
	if i < 0 || strings.Count(fixture, line) != 2 { t.Fatal("broken formatting fixture") }
	if plan(fixture[:i]+strings.Replace(fixture[i:], "name, e", "otherName, e", 1)) != nil {
		t.Fatal("a different label binding was accepted")
	}
}
