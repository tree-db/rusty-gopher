package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

const regexpQuoteMetaFeature = "regexp.QuoteMeta (literal metacharacter escaping)"
const regexpQuoteMetaSourceSHA = "addd07fbda0b622c063e0f5516b55c684d48ab9cc5d3a4a9f90d82b19c527772"

type regexpQuoteMetaPlan struct {
	imports map[*ast.ImportSpec]bool
	calls   map[*ast.CallExpr]bool
	used    bool
}

// A QuoteMeta-only import does not authorize compiling a regular expression,
// consuming a Regexp value, or even using QuoteMeta as a function value.
func (c *Compiler) collectRegexpQuoteMeta() {
	if !c.stockLiteralRegexp || c.pkgs["regexp"] != nil {
		return
	}
	plan := &regexpQuoteMetaPlan{
		imports: make(map[*ast.ImportSpec]bool),
		calls:   make(map[*ast.CallExpr]bool),
	}
	var first token.Pos
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			for _, im := range file.Imports {
				binding := testImportObject(p, im)
				if binding == nil || binding.Imported().Path() != "regexp" ||
					im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
					continue
				}
				parents := parentNodes(file)
				var sites []*ast.CallExpr
				closed := true
				ast.Inspect(file, func(n ast.Node) bool {
					if !closed {
						return false
					}
					id, ok := n.(*ast.Ident)
					if !ok || p.Info.Uses[id] != binding {
						return true
					}
					host := fixtureOuter(id, parents)
					sel, _ := parents[host].(*ast.SelectorExpr)
					if sel == nil || sel.X != host {
						closed = false
						return false
					}
					host = fixtureOuter(sel, parents)
					call, _ := parents[host].(*ast.CallExpr)
					closed = call != nil && call.Fun == host && c.exactRegexpQuoteMeta(p, call)
					if closed {
						sites = append(sites, call)
					}
					return closed
				})
				if !closed || len(sites) == 0 {
					continue
				}
				plan.imports[im] = true
				for _, call := range sites {
					plan.calls[call] = true
					if !first.IsValid() || call.Pos() < first {
						first = call.Pos()
					}
				}
			}
		}
	}
	if !first.IsValid() {
		return
	}
	if !c.literalNumericProfile() {
		c.bad(first, "stdlib-profile", regexpQuoteMetaFeature+" requires stock Go 1.26.3 Linux/amd64 v1")
	}
	raw, err := c.literalNumericDriver("env", "GOROOT").Output()
	root := filepath.Clean(strings.TrimSpace(string(raw)))
	if err != nil || !filepath.IsAbs(root) {
		c.bad(first, "stdlib-profile", regexpQuoteMetaFeature+" requires the canonical GOROOT")
	}
	raw, err = os.ReadFile(filepath.Join(root, "src", "regexp", "regexp.go"))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != regexpQuoteMetaSourceSHA {
		c.bad(first, "stdlib-profile", regexpQuoteMetaFeature+" requires the pinned stock regexp.go")
	}
	c.regexpQuoteMeta = plan
}

func (c *Compiler) exactRegexpQuoteMeta(p *Package, n *ast.CallExpr) bool {
	f := c.standardImportedFunc(p, n)
	if f == nil || f.Pkg().Path() != "regexp" || f.Pkg().Scope().Lookup("QuoteMeta") != f ||
		n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return false
	}
	sig := f.Type().(*types.Signature)
	s := types.Typ[types.String]
	return sig.Recv() == nil && !sig.Variadic() && sig.TypeParams().Len() == 0 &&
		sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), s) && types.Identical(sig.Results().At(0).Type(), s)
}

func (e Emitter) regexpQuoteMetaCall(n *ast.CallExpr) string {
	p := e.c.regexpQuoteMeta
	if p == nil || !p.calls[n] {
		return ""
	}
	if (!e.production() && !e.example) || e.genericName != "" {
		e.reject(n, regexpQuoteMetaFeature+" requires ordinary production or a selected stdout Example")
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, regexpQuoteMetaFeature+" operand mixes calls with potentially trapping operands")
	}
	p.used = true
	return "crate::go_string::regexp_quote_meta(" + e.eval(n.Args[0], types.Typ[types.String]) + ")"
}

func (c *Compiler) usedRegexpQuoteMeta() bool {
	return c.regexpQuoteMeta != nil && c.regexpQuoteMeta.used
}

func (c *Compiler) emitRegexpQuoteMeta() {
	if !c.usedRegexpQuoteMeta() {
		return
	}
	c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], regexpQuoteMetaRuntime...)
	c.files["go2rust-regexp-quote-meta-profile.json"] = []byte(
		"{\"adapter\":\"regexp.QuoteMeta\",\"go_version\":\"go1.26.3\",\"source\":\"regexp/regexp.go\",\"source_sha256\":\"" +
			regexpQuoteMetaSourceSHA + "\"}\n")
}

const regexpQuoteMetaRuntime = `
fn regexp_meta_special(byte: u8) -> bool {
    matches!(byte, b'\\' | b'.' | b'+' | b'*' | b'?' | b'(' | b')' | b'|' | b'[' | b']' |
                   b'{' | b'}' | b'^' | b'$')
}
pub(crate) fn regexp_quote_meta(value: Str) -> Str {
    let input = value.bytes();
    let Some(first) = input.iter().position(|&byte| regexp_meta_special(byte)) else {
        return value;
    };
    let mut out = Vec::with_capacity(input.len());
    out.extend_from_slice(&input[..first]);
    for &byte in &input[first..] {
        if regexp_meta_special(byte) {
            out.push(b'\\');
        }
        out.push(byte);
    }
    Str::from_vec(out)
}
`
