package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

const stockDynamicRuneFormat = "fmt.Sprintf (typed bare dynamic rune width)"

func dynamicRuneWidthAt(format string, percent int) bool {
	return percent >= 0 && percent+2 < len(format) && format[percent:percent+3] == "%*c"
}

// Star width is an extra Go argument, not an option on the rune's
// value. Only the bare stock Sprintf spelling, builtin int width and
// builtin integer glyph are admitted. Indexed widths, other stars, and
// variadic forwarding stay with their existing fences.
func (e Emitter) dynamicRuneFormatTypes(call *ast.CallExpr, arg int) (types.Type, types.Type, bool) {
	if e.c == nil || e.p == nil || e.p.Info == nil || call == nil ||
		!e.production() || e.example || e.genericName != "" || call.Ellipsis.IsValid() ||
		arg < 1 || arg+1 >= len(call.Args) || !e.c.standardFmtErrors || e.c.pkgs["fmt"] != nil {
		return nil, nil, false
	}
	fn := e.c.standardImportedFunc(e.p, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "fmt" ||
		fn.Pkg().Scope().Lookup("Sprintf") != fn {
		return nil, nil, false
	}
	t, u := e.p.Info.TypeOf(call.Args[arg]), e.p.Info.TypeOf(call.Args[arg+1])
	if t == nil || u == nil {
		return nil, nil, false
	}
	width := types.Default(types.Unalias(t))
	glyph := types.Default(types.Unalias(u))
	b, _ := glyph.(*types.Basic)
	if !types.Identical(width, types.Typ[types.Int]) || b == nil ||
		b.Info()&types.IsInteger == 0 || b.Kind() == types.Uintptr {
		return nil, nil, false
	}
	for _, x := range call.Args[1:] {
		if !stableDynamicRuneOperand(e.p.Info, x) {
			return nil, nil, false
		}
	}
	return width, glyph, true
}

// In this first spelling all operands are passive. In particular the
// real column+1 and the two reads from the diagnostic record do not
// reorder with side effects, division, indexing or interface callbacks.
func stableDynamicRuneOperand(info *types.Info, x ast.Expr) bool {
	x = ast.Unparen(x)
	if info.Types[x].Value != nil {
		return true
	}
	switch n := x.(type) {
	case *ast.Ident:
		v, _ := info.Uses[n].(*types.Var)
		return v != nil && v.Type() != nil
	case *ast.CallExpr:
		id, _ := ast.Unparen(n.Fun).(*ast.Ident)
		if id == nil || info.Uses[id] != types.Universe.Lookup("len") ||
			len(n.Args) != 1 || n.Ellipsis.IsValid() {
			return false
		}
		// A genuine string len does not call or inspect an object.
		// Other call-shaped operands still require a different proof.
		t := info.TypeOf(n.Args[0])
		return t != nil && types.Identical(types.Default(types.Unalias(t)), types.Typ[types.String]) &&
			stableDynamicRuneOperand(info, n.Args[0])
	case *ast.SelectorExpr:
		sel := info.Selections[n]
		base, _ := ast.Unparen(n.X).(*ast.Ident)
		return sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 &&
			base != nil && stableDynamicRuneOperand(info, base)
	case *ast.BinaryExpr:
		t, _ := info.TypeOf(n).(*types.Basic)
		return t != nil && t.Info()&types.IsInteger != 0 && (n.Op == token.ADD || n.Op == token.SUB) &&
			stableDynamicRuneOperand(info, n.X) && stableDynamicRuneOperand(info, n.Y)
	case *ast.UnaryExpr:
		t, _ := info.TypeOf(n).(*types.Basic)
		return t != nil && t.Info()&types.IsInteger != 0 && (n.Op == token.ADD || n.Op == token.SUB) &&
			stableDynamicRuneOperand(info, n.X)
	}
	return false
}

func (e Emitter) appendDynamicRuneFormat(pre, out *strings.Builder, call *ast.CallExpr, arg int) {
	width, glyph, ok := e.dynamicRuneFormatTypes(call, arg)
	if !ok {
		e.reject(call, stockDynamicRuneFormat+" requires a passive builtin int width and builtin integer glyph")
	}
	e.c.checkDynamicRuneFormatSources()
	w, r := fmt.Sprintf("_g_rune_width_%d", arg), fmt.Sprintf("_g_format_arg_%d", arg+1)
	fmt.Fprintf(pre, "let %s: i64 = %s; let %s = %s; ", w, e.eval(call.Args[arg], width),
		r, e.eval(call.Args[arg+1], glyph))
	fmt.Fprintf(out, "{ let _g_width = if (-1_000_000i64..=1_000_000i64).contains(&%s) { %s } "+
		"else { _g_error_line.extend_from_slice(b\"%%!(BADWIDTH)\"); 0i64 }; "+
		"let _g_padding = _g_width.unsigned_abs().saturating_sub(1) as usize; "+
		"if _g_width > 0 { _g_error_line.resize(_g_error_line.len() + _g_padding, b' '); } "+
		"_g_error_line.extend_from_slice(u32::try_from(%s).ok().and_then(char::from_u32)"+
		".unwrap_or(char::REPLACEMENT_CHARACTER).encode_utf8(&mut [0u8;4]).as_bytes()); "+
		"if _g_width < 0 { _g_error_line.resize(_g_error_line.len() + _g_padding, b' '); } } ", w, w, r)
}

func (c *Compiler) checkDynamicRuneFormatSources() {
	const manifest = "go2rust-dynamic-rune-format-profile.json"
	if c.files[manifest] != nil {
		return
	}
	if !c.literalNumericProfile() {
		fail("stdlib-profile", stockDynamicRuneFormat+" requires stock Go 1.26.3 linux/amd64 v1")
	}
	pins := map[string]string{
		"fmt/print.go":  "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
		"fmt/format.go": "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
	}
	root := filepath.Dir(filepath.Dir(c.pinnedIOPath(stockDynamicRuneFormat)))
	for _, p := range []string{"fmt/print.go", "fmt/format.go"} {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(p)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != pins[p] {
			fail("stdlib-profile", stockDynamicRuneFormat+" source mismatch: "+p)
		}
	}
	b, err := json.Marshal(struct {
		Feature string            `json:"feature"`
		GoFiles map[string]string `json:"go_source_sha256"`
	}{stockDynamicRuneFormat, pins})
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files[manifest] = append(b, '\n')
}
