package compiler

import (
	_ "embed"
	"encoding/json"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

//go:embed runtime/go_number_float64.rs
var ordinaryJSONFloat64Rust string

var ordinaryJSONFloat64Toolchain = map[string]string{
	"encoding/json/decode.go":     "a91535f18f9a2c8380448b1c84c4c2017dbe3d530a10faf8babf03494042da48",
	"internal/strconv/atof.go":    "2c2205ccab8626b623a188144a7dcaf202ece77002a27a2cd6b0aaf5a61669a5",
	"internal/strconv/atofeisel.go":"af5b2e23d8ab9624febb8751364b3c48388e02712817db527dd4abfb89ed7bce",
	"internal/strconv/atoi.go":    "eb5ad640903abe9e8c8b7fbce8dd3487176dbeb43e8b8b4efa6e73ecb5207ddc",
	"internal/strconv/decimal.go": "23bd45989d0b5a7b441c45873bf43f210fdf8381132fc74424d381216ac3a8b4",
	"internal/strconv/deps.go":    "052459732bddd00d8584351fb6a906566fc664ea40cbb125a6084c266ec32238",
	"internal/strconv/math.go":    "88db7fb281cdfab21f657eab8b37af131f23d822977c7e71bc753ffc5aec0145",
	"internal/strconv/pow10tab.go":"1c4356efc589a293b12b6af86f0fca7a88d139d01876ba98306cc1aae2e19ab4",
	"strconv/number.go":           "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e",
}

func stockOrdinaryJSONFloat64Call(p *Package, call *ast.CallExpr) bool {
	s, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	selection := p.Info.Selections[s]
	if selection == nil || selection.Kind() != types.MethodVal || selection.Indirect() ||
		len(selection.Index()) != 1 || !exactOrdinaryJSONNumber(selection.Recv()) {
		return false
	}
	n, _ := types.Unalias(selection.Recv()).(*types.Named)
	fn, _ := selection.Obj().(*types.Func)
	if n == nil || fn == nil || fn.Name() != "Float64" || fn.Pkg() != n.Obj().Pkg() {
		return false
	}
	obj, path, _ := types.LookupFieldOrMethod(n, false, n.Obj().Pkg(), "Float64")
	sig := fn.Type().(*types.Signature)
	return obj == fn && len(path) == 1 && sig.Recv() != nil && types.Identical(sig.Recv().Type(), n) &&
		!sig.Variadic() && sig.Params().Len() == 0 && sig.Results().Len() == 2 &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Float64]) && goError(sig.Results().At(1).Type())
}

// Collect only exact ordinary sites with the same opaque-error observation
// discipline as Int64. This only prepares metadata. The coordinator must
// have separately authorized the same package's whole recursive data flow.
func (c *Compiler) prepareOrdinaryJSONFloat64Sites(payload *ordinaryAnyPayloadInstall) map[*ast.CallExpr]bool {
	if payload == nil || !c.eligibleOrdinaryAnyDataPackage(payload.pkg) || c.rustLayout != nil {
		return nil
	}
	p := payload.pkg
	sites := make(map[*ast.CallExpr]bool)
	for _, file := range p.Files {
		if strings.HasSuffix(c.fs.PositionFor(file.Pos(), false).Filename, "_test.go") {
			continue
		}
		for _, decl := range file.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || d.Body == nil || d.Type.TypeParams != nil {
				continue
			}
			ast.Inspect(d.Body, func(n ast.Node) bool {
				if _, lit := n.(*ast.FuncLit); lit {
					return false
				}
				a, ok := n.(*ast.AssignStmt)
				if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
					return true
				}
				call, callOK := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
				id, ident := a.Lhs[1].(*ast.Ident)
				if !callOK || !ident || !stockOrdinaryJSONFloat64Call(p, call) {
					return true
				}
				v, _ := p.Info.Defs[id].(*types.Var)
				if id.Name != "_" && (v == nil || !goError(v.Type()) || !jsonInt64NilErrorOnly(d.Body, p.Info, v)) {
					return true
				}
				sites[call] = true
				return true
			})
		}
	}
	return sites
}

// These packages already carry the ordinary recursive data ABI. Discover
// their closed numeric sites without granting that ABI to any new package.
// Closed-init commands have a separate, atomic prepare/commit boundary.
func (c *Compiler) collectOrdinaryJSONFloat64Calls() {
	if c.closedPackageInit != nil || c.stdlibCallAudit != nil || c.rustLayout != nil {
		return
	}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		if c.hasOrdinaryAnyDataRole(p) {
			c.commitOrdinaryJSONFloat64Sites(c.prepareOrdinaryJSONFloat64Sites(c.prepareOrdinaryAnyPayloads(p, nil, false)))
		}
	}
}

func (c *Compiler) commitOrdinaryJSONFloat64Sites(sites map[*ast.CallExpr]bool) {
	if len(sites) == 0 {
		return
	}
	if c.ordinaryJSONFloat64Calls == nil {
		c.ordinaryJSONFloat64Calls = make(map[*ast.CallExpr]bool)
	}
	for site := range sites {
		c.ordinaryJSONFloat64Calls[site] = true
	}
}

func (e Emitter) emitOrdinaryJSONFloat64(call *ast.CallExpr, sel *ast.SelectorExpr) string {
	if !e.ordinaryAnyCollections() || !e.c.ordinaryJSONFloat64Calls[call] || !stockOrdinaryJSONFloat64Call(e.p, call) {
		e.reject(call, "json.Number.Float64 requires an exact checked nil-only or discarded error")
	}
	e.markFloat()
	return "{ let (_g_num_value, _g_num_error) = (" + e.eval(sel.X, nil) +
		").float64_result(); (_g_num_value, match _g_num_error { Some(text) => " +
		e.newTextError("text") + ", None => <" + e.errorType() + ">::default() }) }"
}

func (c *Compiler) recordOrdinaryJSONFloat64Profile() {
	receipt, err := json.MarshalIndent(struct {
		Scope   string            `json:"scope"`
		Sources map[string]string `json:"compiler_source_sha256"`
	}{"checked encoding/json.Number.Float64, binary64 and nil-only or discarded error observation", ordinaryJSONFloat64Toolchain}, "", "  ")
	if err != nil {
		fail("go-json-number-float64-profile", err.Error())
	}
	c.files["go2rust-json-number-float64-profile.json"] = append(receipt, '\n')
}

const ordinaryJSONFloat64Runtime = `
impl JsonNumber {
    pub(crate) fn float64_result(self) -> (f64, Option<crate::go_string::Str>) {
        let (value, problem) = crate::go_string::parse_go_number_f64(self.0.bytes());
        let error = problem.map(|why| {
            let mut text = b"strconv.ParseFloat: parsing ".to_vec();
            text.extend(crate::go_string::go_quote(&self.0));
            text.extend_from_slice(b": ");
            text.extend_from_slice(why);
            crate::go_string::Str::new(&text)
        });
        (value, error)
    }
}
`
