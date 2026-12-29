package compiler

import (
	"bytes"
	"context"
	"encoding/json"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// Use the real stock package signatures even though normal compiler tests
// themselves do not import the experimental package. go list compiles only
// standard-library exports in its cache; none of the snippets is executed.
func jsonV2DecodeAdmissionImporter(t *testing.T) types.Importer {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "list", "-p=2", "-deps", "-export", "-json", "encoding/json/v2", "strings")
	cmd.Env = append(os.Environ(),
		"GOENV=off", "GOWORK=off", "GOFLAGS=", "GOEXPERIMENT=jsonv2", "GOTOOLCHAIN=local",
		"GOPROXY=off", "GOSUMDB=off", "GOTELEMETRY=off", "CGO_ENABLED=0", "GOCACHEPROG=",
		"GOOS=linux", "GOARCH=amd64", "GOAMD64=v1",
	)
	raw, err := cmd.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok {
			t.Fatalf("locate stock JSON v2 type exports: %v: %s", err, e.Stderr)
		}
		t.Fatalf("locate stock JSON v2 type exports: %v", err)
	}
	packages := make(map[string]string)
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var row struct {
			ImportPath, Export string
			Standard, Goroot   bool
		}
		if err := dec.Decode(&row); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("read stock export metadata: %v", err)
		}
		if !row.Standard || !row.Goroot {
			t.Fatalf("non-stock type dependency: %s", row.ImportPath)
		}
		if row.Export != "" {
			if !filepath.IsAbs(row.Export) {
				t.Fatalf("non-absolute stock type export for %s", row.ImportPath)
			}
			packages[row.ImportPath] = row.Export
		}
	}
	return importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) {
		if name := packages[path]; name != "" {
			return os.Open(name)
		}
		return nil, os.ErrNotExist
	})
}

func TestJSONV2RecordDecodeInputAdmission(t *testing.T) {
	imports := jsonV2DecodeAdmissionImporter(t)
	stock, err := imports.Import(jsonV2BufferPath)
	if err != nil {
		t.Fatal(err)
	}
	const initial = `{"page":1,"fruits":["apple","peach"]}`
	const second = `{"page":2,"fruits":["pear"]}`
	const quote = "\x60"
	for _, api := range []struct {
		name, input, extraImport string
	}{
		{"Unmarshal", "[]byte(text)", ""},
		{"UnmarshalRead", "strings.NewReader(text)", "import \"strings\"\n"},
	} {
		t.Run(api.name, func(t *testing.T) {
			fn, ok := stock.Scope().Lookup(api.name).(*types.Func)
			if !ok {
				t.Fatal("missing expected stock API")
			}
			for _, tc := range []struct {
				name, use string
				want      bool
			}{
				{"immutable-local", "_ = text", true},
				{"reassigned-local", "text = NEXT", false},
				{"address-taken", "alias := &text; _ = alias", false},
				{"mutated-through-address", "alias := &text; *alias = NEXT", false},
				{"range-assignment", "for _, text = range []string{NEXT} {}", false},
			} {
				t.Run(tc.name, func(t *testing.T) {
					use := strings.ReplaceAll(tc.use, "NEXT", quote+second+quote)
					if tc.want {
						use += "; _ = cap([]byte(text))" // a different, capacity-visible conversion
					}
					src := "package decodecheck\nimport j \"encoding/json/v2\"\n" + api.extraImport +
						"type row struct { Page int \x60json:\"page\"\x60; Fruits []string \x60json:\"fruits\"\x60 }\n" +
						"func test() {\ntext := " + quote + initial + quote + "\n" + use +
						"\nout := row{}\n_ = j." + api.name + "(" + api.input + ", &out)\n_ = out.Page\n}\n"
					fset := token.NewFileSet()
					file, err := parser.ParseFile(fset, "admission.go", src, 0)
					if err != nil {
						t.Fatal(err)
					}
					info := &types.Info{
						Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
						Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
					}
					pkg, err := (&types.Config{Importer: imports, Sizes: types.SizesFor("gc", "amd64")}).
						Check("example.invalid/json-v2-decode-admission", fset, []*ast.File{file}, info)
					if err != nil {
						t.Fatal(err)
					}
					p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path()}, Type: pkg, Info: info, Files: []*ast.File{file}}
					c := &Compiler{fs: fset, pkgs: map[string]*Package{pkg.Path(): p}}
					parent := parentNodes(file)
					var call *ast.CallExpr
					ast.Inspect(file, func(n ast.Node) bool {
						if expr, ok := n.(*ast.CallExpr); ok && c.standardImportedFunc(p, expr) == fn {
							if call != nil {
								t.Fatal("more than one matching stock call")
							}
							call = expr
						}
						return true
					})
					if call == nil {
						t.Fatal("no actual stock call matched after Go type checking")
					}
					stmt := parent[call].(*ast.AssignStmt)
					body := parent[stmt].(*ast.BlockStmt)
					input := ast.Unparen(call.Args[0]).(*ast.CallExpr).Args[0]
					if raw, immutable := jsonV2DecodeInput(p, body, stmt, input, parent); immutable != tc.want ||
						(immutable && raw != initial) {
						t.Fatalf("immutable input = %v (%q), want %v", immutable, raw, tc.want)
					}
					got, site, admitted := c.jsonV2RecordDecodeSite(p, call, parent)
					if admitted != tc.want {
						t.Fatalf("stock %s site admitted = %v, want %v", api.name, admitted, tc.want)
					}
					if !admitted {
						return
					}
					if got != stmt || site.decode == nil || site.decode.input != input || site.decode.dest != call.Args[1] {
						t.Fatal("admission did not bind the actual input expression and destination")
					}
					var wantCast *ast.CallExpr
					if api.name == "Unmarshal" {
						wantCast = ast.Unparen(call.Args[0]).(*ast.CallExpr)
					}
					if site.decode.byteConversion != wantCast {
						t.Fatal("admission did not bind exactly the temporary Unmarshal conversion")
					}
					checkJSONV2RecordDecodeByteCapacity(t, c, p, file, parent, body, stmt, site, wantCast)
				})
			}
		})
	}
}

func checkJSONV2RecordDecodeByteCapacity(t *testing.T, c *Compiler, p *Package, file *ast.File, parent map[ast.Node]ast.Node, body *ast.BlockStmt, stmt *ast.AssignStmt, site jsonV2BufferSite, cast *ast.CallExpr) {
	t.Helper()
	var observed *ast.CallExpr
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		id, _ := ast.Unparen(call.Fun).(*ast.Ident)
		if id != nil && p.Info.Uses[id] == types.Universe.Lookup("cap") {
			observed, _ = ast.Unparen(call.Args[0]).(*ast.CallExpr)
		}
		return true
	})
	hidden := func(x *ast.CallExpr) bool {
		var path []ast.Node
		for n := parent[x]; n != nil; n = parent[n] {
			path = append(path, n)
		}
		slices.Reverse(path)
		var decoderViews byteDecoderViewPass
		return c.byteCapacityHidden(p, x, path, &decoderViews)
	}
	if observed == nil || observed == cast || !c.unmodeledStringByteCapacity(p, observed) || hidden(observed) {
		t.Fatal("independent cap conversion must start out observable")
	}
	if cast != nil && (!c.unmodeledStringByteCapacity(p, cast) || hidden(cast)) {
		t.Fatal("temporary conversion must be unmodeled until its admitted statement emits")
	}
	fn := parent[body].(*ast.FuncDecl)
	c.jsonV2Buffer = &jsonV2BufferPlan{sites: map[*ast.AssignStmt]jsonV2BufferSite{stmt: site}}
	e := Emitter{c: c, p: p}
	e.slots = e.findSlots(fn, p.Info.Defs[fn.Name].Type().(*types.Signature))
	if code := e.emitJSONV2BufferAssignment(stmt); !strings.Contains(code, "decode_record(_g_json_input.bytes(),") {
		t.Fatal("ordinary site did not emit byte-only runtime decoding")
	}
	if cast != nil {
		if len(c.byteContentsArguments) != 1 || !c.byteContentsArguments[cast] || !hidden(cast) {
			t.Fatal("emission must mark only its exact consumed temporary conversion")
		}
	} else if len(c.byteContentsArguments) != 0 {
		t.Fatal("reader emission unexpectedly marked a byte conversion")
	}
	if !c.unmodeledStringByteCapacity(p, observed) || hidden(observed) {
		t.Fatal("emission must not hide the independent cap conversion")
	}
}
