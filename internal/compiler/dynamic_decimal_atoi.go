package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

const dynamicDecimalAtoiFeature = "input-dependent decimal Atoi"

var atoiSourcePins = [...]struct{ path, sha string }{
	{"src/strconv/number.go", "dda43e8c91d95f9dea0c46b2fec6637e5520cae099e40c5965dca0e41bbaab9e"},
	{"src/internal/strconv/atoi.go", "eb5ad640903abe9e8c8b7fbce8dd3487176dbeb43e8b8b4efa6e73ecb5207ddc"},
}

// A ported Atoi may return the number and error presence, not an
// interoperable *strconv.NumError. Census all uses of the checked local,
// including uses outside the AST shapes walked below.
func (e Emitter) atoiLocalErrorPresence(body *ast.BlockStmt, id *ast.Ident) bool {
	if id.Name == "_" {
		return true
	}
	v, ok := e.p.Info.Defs[id].(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() || !goError(v.Type()) {
		return false
	}
	allowed := map[*ast.Ident]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		cmp, ok := n.(*ast.BinaryExpr)
		if !ok || cmp.Op != token.EQL && cmp.Op != token.NEQ {
			return true
		}
		mark := func(x, y ast.Expr) {
			if use, _ := ast.Unparen(x).(*ast.Ident); use != nil &&
				e.p.Info.Uses[use] == v && e.nilLiteral(y) {
				allowed[use] = true
			}
		}
		mark(cmp.X, cmp.Y)
		mark(cmp.Y, cmp.X)
		return true
	})
	found := false
	for i, obj := range e.p.Info.Uses {
		if obj != v {
			continue
		}
		if !allowed[i] {
			return false
		}
		found = true
	}
	return found
}

func (c *Compiler) planDynamicDecimalAtoi(p *Package) map[*ast.CallExpr]bool {
	plans := map[*ast.CallExpr]bool{}
	if p.ForTest != "" || c.testOnly[p.ImportPath] {
		return plans
	}
	e := Emitter{c: c, p: p}
	for _, file := range p.Files {
		physical := c.fs.File(file.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			continue
		}
		for _, raw := range file.Decls {
			f, ok := raw.(*ast.FuncDecl)
			if !ok || f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || f.Name.Name == "init" || p.externalInitDecls[f] {
				continue
			}
			ast.Inspect(f.Body, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					return false
				case *ast.AssignStmt:
					if n.Tok != token.DEFINE || len(n.Lhs) != 2 || len(n.Rhs) != 1 {
						return true
					}
					call, ok := ast.Unparen(n.Rhs[0]).(*ast.CallExpr)
					value, _ := n.Lhs[0].(*ast.Ident)
					failure, _ := n.Lhs[1].(*ast.Ident)
					if !ok || value == nil || failure == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
						return true
					}
					if value.Name != "_" {
						v, _ := p.Info.Defs[value].(*types.Var)
						if v == nil || v.Type() != types.Typ[types.Int] {
							return true
						}
					}
					src := p.Info.Types[call.Args[0]]
					if src.Value != nil || src.Type != types.Typ[types.String] {
						return true // the constant numeric route remains unchanged
					}
					target := c.standardImportedFunc(p, call)
					if exactLiteralNumericalSignature(target, "strconv", "Atoi",
						[]types.BasicKind{types.String}, types.Int, true) && e.atoiLocalErrorPresence(f.Body, failure) {
						plans[call] = true
					}
				}
				return true
			})
		}
	}
	return plans
}

func (c *Compiler) collectDynamicDecimalAtoi() {
	if !c.standardLiteralStrconv || c.pkgs["strconv"] != nil || c.rustLayout != nil ||
		c.closedPackageInit != nil || c.stdlibCallAudit != nil {
		return
	}
	plans := map[*ast.CallExpr]bool{}
	for _, key := range c.keys() {
		for call := range c.planDynamicDecimalAtoi(c.pkgs[key]) {
			plans[call] = true
		}
	}
	if len(plans) != 0 && c.literalNumericProfile() {
		c.dynamicDecimalAtoiCalls = plans
	}
}

func (e Emitter) emitDynamicDecimalAtoiCall(call *ast.CallExpr) string {
	if !e.c.dynamicDecimalAtoiCalls[call] || !e.production() || e.genericName != "" {
		return ""
	}
	e.c.usesDynamicDecimalAtoi = true
	return "{ let (_rg_atoi_value, _rg_atoi_error) = crate::go_atoi::parse(" +
		e.eval(call.Args[0], types.Typ[types.String]) + "); (_rg_atoi_value, match _rg_atoi_error { " +
		"Some(_rg_atoi_text) => " + e.newTextError("_rg_atoi_text") +
		", None => <" + e.errorType() + ">::default() }) }"
}

func (c *Compiler) emitDynamicDecimalAtoi(top *strings.Builder) {
	if !c.usesDynamicDecimalAtoi {
		return
	}
	buf, err := c.literalNumericDriver("env", "GOROOT").Output()
	root := strings.TrimSuffix(string(buf), "\n")
	if err != nil || !filepath.IsAbs(root) || strings.ContainsAny(root, "\r\n\x00") {
		fail(dynamicDecimalAtoiFeature, "cannot attest the selected GOROOT")
	}
	for _, p := range atoiSourcePins {
		data, err := os.ReadFile(filepath.Join(root, p.path))
		sum := sha256.Sum256(data)
		if err != nil || hex.EncodeToString(sum[:]) != p.sha {
			fail(dynamicDecimalAtoiFeature, "pinned Go source differs: "+p.path)
		}
	}
	c.emitGo1263Licenses()
	top.WriteString("mod go_atoi;\n")
	source := dynamicDecimalAtoiRust
	if c.usesNativeObservedAtoi {
		source += nativeAtoiObservedRust
	}
	c.files["src/go_atoi.rs"] = []byte(source)
}

// Source: authenticated Go1.26.3 internal/strconv/atoi.go and
// strconv/number.go. Reduce both Go branches to their exact decimal byte
// semantics. Check syntax before updating the unsigned magnitude, and
// do not clamp to the signed limit until unsigned scanning finishes.
const dynamicDecimalAtoiRust = `use crate::go_string::{go_quote, Str};

#[cfg(not(all(target_os = "linux", target_arch = "x86_64")))]
compile_error!("Go Atoi requires the pinned Linux amd64 target");

fn text(src: &Str, why: &[u8]) -> Option<Str> {
    let mut error = b"strconv.Atoi: parsing ".to_vec();
    error.extend(go_quote(src));
    error.extend_from_slice(b": ");
    error.extend_from_slice(why);
    Some(Str::new(&error))
}

pub(crate) fn parse(src: Str) -> (i64, Option<Str>) {
    let raw = src.bytes();
    let (negative, digits) = match raw {
        [b'-', tail @ ..] => (true, tail),
        [b'+', tail @ ..] => (false, tail),
        _ => (false, raw),
    };
    if digits.is_empty() {
        return (0, text(&src, b"invalid syntax"));
    }
    let saturated = if negative { i64::MIN } else { i64::MAX };
    let mut magnitude = 0u64;
    for &x in digits {
        if !x.is_ascii_digit() {
            return (0, text(&src, b"invalid syntax"));
        }
        let d = u64::from(x - b'0');
        match magnitude.checked_mul(10).and_then(|m| m.checked_add(d)) {
            Some(next) => magnitude = next,
            None => return (saturated, text(&src, b"value out of range")),
        }
    }
    let limit = (i64::MAX as u64) + if negative { 1 } else { 0 };
    if magnitude > limit {
        return (saturated, text(&src, b"value out of range"));
    }
    let signed = magnitude as i64;
    (if negative { signed.wrapping_neg() } else { signed }, None)
}
`
