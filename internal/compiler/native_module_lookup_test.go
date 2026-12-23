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

func TestNativeModuleLookupKeepsPhysicalPathAndErrorOrder(t *testing.T) {
	const original = `package loader
import ("fmt"; "os"; "path/filepath")
type moduleLoader struct { paths []string }
type query struct{}
type queryError struct { path, data string; err error }
func (*queryError) Error() string { return "" }
func resolvePath(path, dir string) string { return path }
func parseModule(string, string) (*query, error) { return nil, nil }

func (l *moduleLoader) LoadModuleWithMeta(name string, meta map[string]any) (*query, error) {
	path, err := l.lookupModule(name, ".jq", meta)
	if err != nil {
		return nil, err
	}
	cnt, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	q, err := parseModule(string(cnt), filepath.Dir(path))
	if err != nil {
		return nil, &queryError{path, string(cnt), err}
	}
	return q, nil
}

func (l *moduleLoader) LoadJSONWithMeta(name string, meta map[string]any) (any, error) {
	path, err := l.lookupModule(name, ".json", meta)
	if err != nil {
		return nil, err
	}
	return path, nil
}

func (l *moduleLoader) lookupModule(name, extension string, meta map[string]any) (string, error) {
	paths := l.paths
	if path, ok := meta["search"].(string); ok {
		if path = resolvePath(path, ""); path != "" {
			paths = append([]string{path}, paths...)
		}
	}
	for _, base := range paths {
		path := filepath.Join(base, name+extension)
		if _, err := os.Stat(path); err == nil {
			return path, err
		}
		path = filepath.Join(base, name, filepath.Base(name)+extension)
		if _, err := os.Stat(path); err == nil {
			return path, err
		}
	}
	return "", fmt.Errorf("module not found: %q", name)
}
`
	std := importer.Default()
	check := func(src string) (*nativeModuleLookupSource, *nativeModuleCodeSource) {
		t.Helper()
		fs := token.NewFileSet()
		file, err := parser.ParseFile(fs, "loader.go", src, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
			Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
		loaded, err := (&types.Config{Importer: std}).Check("example/loader", fs, []*ast.File{file}, info)
		if err != nil {
			t.Fatal(err)
		}
		p := &Package{Type: loaded, Info: info, Files: []*ast.File{file}}
		find := func(name string) *ast.FuncDecl {
			for _, d := range file.Decls {
				if x, ok := d.(*ast.FuncDecl); ok && x.Name.Name == name {
					return x
				}
			}
			return nil
		}
		owner := loaded.Scope().Lookup("moduleLoader").Type().(*types.Named)
		namedError := loaded.Scope().Lookup("queryError").Type().(*types.Named)
		parse := loaded.Scope().Lookup("parseModule").(*types.Func)
		code := find("LoadModuleWithMeta")
		source := &nativeModulePathSource{pkg: p, loader: owner, resolver: find("resolvePath")}
		q := prepareNativeModuleLookup(source, find("lookupModule"), code, find("LoadJSONWithMeta"))
		if q == nil {
			return nil, nil
		}
		return q, prepareNativeModuleCodeSource(q, code, parse, namedError)
	}

	q, code := check(original)
	if q == nil || code == nil || len(q.stock) != 6 || q.probe[0].call == q.probe[1].call || q.code == q.json ||
		!code.ownsFileParse(q.path.pkg, code.method, code.parse, code.path, code.bytes, code.status, code.wrapped) ||
		code.ownsFileParse(q.path.pkg, code.method, code.parse, code.path, code.bytes, code.path, code.wrapped) ||
		q.afterStartup(nil, nil, nil, nil, nativeModuleLookupAuthorities{}) != nil {
		t.Fatal("same-load paths, actual parse values, or fail-closed boundaries were lost")
	}
	for _, changed := range []struct{ from, to string }{
		{`meta["search"]`, `meta["other"]`},
		{`append([]string{path}, paths...)`, `append(paths, path)`},
		{`filepath.Join(base, name+extension)`, `filepath.Join(name+extension, base)`},
		{`filepath.Join(base, name, filepath.Base(name)+extension)`, `filepath.Join(base, name, name+extension)`},
		{`if _, err := os.Stat(path); err == nil`, `if _, err := os.Stat(path); err != nil`},
		{`fmt.Errorf("module not found: %q", name)`, `fmt.Errorf("module not found: %q", extension)`},
		{`l.lookupModule(name, ".json", meta)`, `l.lookupModule(name, ".jq", meta)`},
		{`return path, nil
}`, `_ = l.lookupModule
	return path, nil
}`},
	} {
		bad := strings.Replace(original, changed.from, changed.to, 1)
		altered, _ := check(bad)
		if bad == original || altered != nil {
			t.Fatal("admitted altered path through", changed.from)
		}
	}
	for _, changed := range []struct{ from, to string }{
		{`os.ReadFile(path)`, `os.ReadFile(name)`},
		{`parseModule(string(cnt), filepath.Dir(path))`, `parseModule(string(cnt), filepath.Dir(name))`},
		{`&queryError{path, string(cnt), err}`, `&queryError{path, "copied", err}`},
	} {
		bad := strings.Replace(original, changed.from, changed.to, 1)
		lookup, altered := check(bad)
		if bad == original || lookup == nil || altered != nil {
			t.Fatal("admitted altered code-module bytes or error:", changed.from)
		}
	}
}
