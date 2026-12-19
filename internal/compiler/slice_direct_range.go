package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type sliceRangeProducer struct {
	name       string
	symbol     auditedStdlibCall
	reverse    bool
	valuesOnly bool
}

var directSliceRangeProducers = [...]sliceRangeProducer{
	{name: "Backward", symbol: stdlibSlicesBackward, reverse: true},
	{name: "All", symbol: stdlibSlicesAll},
	{name: "Values", symbol: stdlibSlicesValues, valuesOnly: true},
}

type sliceDirectRange struct {
	producer sliceRangeProducer
	call     *ast.CallExpr
	ident    *ast.Ident
	slice    *types.Slice
}

// Reuse the existing flat local test record representation. The surrounding
// unnamed row may contain scalar fields and at most one layer of those local
// records. In particular no slice header, pointer, interface, tag, embedded
// field, or arbitrary struct method enters this test-only range adapter.
func flatDirectSliceTestRow(p *Package, t types.Type) bool {
	row, ok := types.Unalias(t).(*types.Struct)
	if !ok {
		return false
	}
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Embedded() || f.Name() == "_" || row.Tag(i) != "" {
			return false
		}
		if testPrintScalar(f.Type()) != nil {
			continue
		}
		local, ok := f.Type().(*types.Named)
		if !ok || local.TypeParams().Len() != 0 || local.Obj().Pkg() != p.Type ||
			local.Obj().Parent() == p.Type.Scope() || testPrintRecord(local) == nil {
			return false
		}
	}
	return true
}

// Only a direct standard producer in the RHS of range is represented. This
// is not permission to export, store or call the returned iterator value.
func (c *Compiler) directSliceRangeAt(p *Package, r *ast.RangeStmt, testRow bool) *sliceDirectRange {
	if !c.standardOrderedSlices || (r.Key != nil && r.Tok != token.DEFINE) {
		return nil
	}
	for _, producer := range directSliceRangeProducers {
		id := c.exactImportedGeneric(p, r.X, "slices", producer.name)
		if id == nil {
			continue
		}
		call := ast.Unparen(r.X).(*ast.CallExpr)
		st, ok := types.Unalias(p.Info.TypeOf(call.Args[0])).(*types.Slice)
		if !ok {
			return nil
		}
		elem := st.Elem()
		if !types.Identical(elem, types.Typ[types.Int]) && !types.Identical(elem, types.Typ[types.String]) &&
			!(producer.valuesOnly && testRow && flatDirectSliceTestRow(p, elem)) {
			return nil
		}
		instance := p.Info.Instances[id]
		if instance.TypeArgs.Len() != 2 || !types.Identical(instance.TypeArgs.At(0), st) || !types.Identical(instance.TypeArgs.At(1), elem) {
			return nil
		}
		sig, ok := instance.Type.(*types.Signature)
		if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
			!types.Identical(sig.Params().At(0).Type(), st) {
			return nil
		}
		res, ok := types.Unalias(sig.Results().At(0).Type()).(*types.Named)
		if !ok || !types.Identical(p.Info.TypeOf(call), res) || res.Obj().Pkg() == nil || res.Obj().Pkg().Path() != "iter" {
			return nil
		}
		if producer.valuesOnly {
			if r.Value != nil || res.Obj().Name() != "Seq" || res.TypeArgs().Len() != 1 ||
				!types.Identical(res.TypeArgs().At(0), elem) {
				return nil
			}
		} else if res.Obj().Name() != "Seq2" || res.TypeArgs().Len() != 2 ||
			!types.Identical(res.TypeArgs().At(0), types.Typ[types.Int]) ||
			!types.Identical(res.TypeArgs().At(1), elem) {
			return nil
		}
		return &sliceDirectRange{producer: producer, call: call, ident: id, slice: st}
	}
	return nil
}

func (c *Compiler) collectSliceDirectRanges() {
	c.sliceDirectRanges = map[*ast.RangeStmt]*sliceDirectRange{}
	c.sliceBackwardRange, c.sliceForwardRange = false, false
	for _, key := range c.keys() {
		p := c.pkgs[key]
		var walk func(ast.Node, bool)
		walk = func(root ast.Node, testRow bool) {
			ast.Inspect(root, func(n ast.Node) bool {
				if lit, nested := n.(*ast.FuncLit); nested && testRow {
					// A nested callback is not the selected unit body, but
					// ordinary int/string sites still use the old outer proof.
					walk(lit, false)
					return false
				}
				if r, ok := n.(*ast.RangeStmt); ok {
					if plan := c.directSliceRangeAt(p, r, testRow); plan != nil {
						c.sliceDirectRanges[r] = plan
						if plan.producer.reverse {
							c.sliceBackwardRange = true
						} else {
							c.sliceForwardRange = true
						}
					}
				}
				return true
			})
		}
		for _, f := range p.Files {
			testFile := strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go")
			for _, decl := range f.Decls {
				testRow := false
				if fn, ok := decl.(*ast.FuncDecl); testFile && ok && fn.Body != nil &&
					goTestSyntax(fn, "T") && testingParam(p, fn, "T") {
					root, _ := p.Info.Defs[fn.Name].(*types.Func)
					testRow = c.testRoots[root]
				}
				walk(decl, testRow)
			}
		}
	}
	if c.sliceBackwardRange || c.sliceForwardRange {
		c.verifySliceDirectRangeProfiles()
	}
}

func (c *Compiler) sliceDirectRangeFeature() string {
	if c.sliceBackwardRange {
		return "slices.Backward direct range"
	}
	return "slices.All/Values direct range"
}

func (c *Compiler) sliceDirectProfileCode() string {
	if c.sliceBackwardRange {
		return "slices-backward-profile"
	}
	return "slices-forward-profile"
}

var sliceDirectRangeSources = [][2]string{
	{"src/slices/iter.go", "986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc"},
	{"src/iter/iter.go", "ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019"},
}

func (c *Compiler) verifySliceDirectRangeProfiles() {
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOROOT")
	cmd.Dir = c.root
	receipt, err := cmd.Output()
	env := map[string]string{}
	if err != nil || json.Unmarshal(receipt, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOROOT"] == "" {
		fail(c.sliceDirectProfileCode(), c.sliceDirectRangeFeature()+" requires Go 1.26.3 linux/amd64")
	}
	sources := map[string]string{}
	for _, pair := range sliceDirectRangeSources {
		data, err := os.ReadFile(filepath.Join(env["GOROOT"], pair[0]))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != pair[1] {
			fail(c.sliceDirectProfileCode(), "toolchain source differs: "+pair[0])
		}
		sources[pair[0]] = pair[1]
	}
	b, err := json.MarshalIndent(struct {
		Version string            `json:"go_version"`
		Sources map[string]string `json:"go_source_sha256"`
	}{"go1.26.3", sources}, "", "  ")
	if err != nil {
		fail(c.sliceDirectProfileCode(), err.Error())
	}
	b = append(b, '\n')
	if c.sliceBackwardRange {
		c.files["go2rust-slices-backward-profile.json"] = b
	}
	if c.sliceForwardRange {
		c.files["go2rust-slices-forward-profile.json"] = b
	}
}
