package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const scannerDelimiterStopFeature = "bufio.Scanner.Split (proved delimiter and literal stop token)"

// Recognize the complete read-only split callback. A missing byte asks for
// more input or returns the final live slice. Only a delimiter-terminated
// token equal to the constant marker stops the scan without returning data.
func (e Emitter) scannerDelimiterStop(f *ast.FuncLit) (scannerDelimiterSpec, bool) {
	var no scannerDelimiterSpec
	info := e.p.Info
	data, eof := e.scannerDelimiterInputs(f)
	body := f.Body.List
	if data == nil || len(body) != 4 || e.c.pkgs["bytes"] != nil {
		return no, false
	}
	use := func(x ast.Expr) types.Object {
		id, _ := ast.Unparen(x).(*ast.Ident)
		return info.Uses[id]
	}
	integer := func(x ast.Expr, expected int64) bool {
		value := info.Types[x].Value
		if value == nil || value.Kind() != constant.Int {
			return false
		}
		n, exact := constant.Int64Val(value)
		return exact && n == expected
	}
	nilValue := func(x ast.Expr) bool { return use(x) == types.Universe.Lookup("nil") }

	define, ok := body[0].(*ast.AssignStmt)
	if !ok || define.Tok != token.DEFINE || len(define.Lhs) != 1 || len(define.Rhs) != 1 {
		return no, false
	}
	id, _ := ast.Unparen(define.Lhs[0]).(*ast.Ident)
	pos, _ := info.Defs[id].(*types.Var)
	search, _ := ast.Unparen(define.Rhs[0]).(*ast.CallExpr)
	if pos == nil || !types.Identical(pos.Type(), types.Typ[types.Int]) ||
		search == nil || search.Ellipsis.IsValid() || len(search.Args) != 2 || use(search.Args[0]) != data {
		return no, false
	}
	findByte := e.c.standardImportedFunc(e.p, search)
	sep := info.Types[search.Args[1]].Value
	if findByte == nil || findByte.Pkg().Path() != "bytes" || findByte.Pkg().Scope().Lookup("IndexByte") != findByte ||
		sep == nil || sep.Kind() != constant.Int {
		return no, false
	}
	delimiter, exact := constant.Uint64Val(sep)
	if !exact || delimiter > 255 {
		return no, false
	}
	miss := scannerSplitIf(body[1])
	if miss == nil || len(miss.Body.List) != 2 {
		return no, false
	}
	missing, _ := ast.Unparen(miss.Cond).(*ast.BinaryExpr)
	if missing == nil || missing.Op != token.EQL ||
		!(use(missing.X) == pos && integer(missing.Y, -1) || use(missing.Y) == pos && integer(missing.X, -1)) {
		return no, false
	}
	wait := scannerSplitIf(miss.Body.List[0])
	if wait == nil {
		return no, false
	}
	not, _ := ast.Unparen(wait.Cond).(*ast.UnaryExpr)
	w := scannerSplitReturn(wait.Body.List)
	if not == nil || not.Op != token.NOT || use(not.X) != eof ||
		w == nil || !integer(w[0], 0) || !nilValue(w[1]) || !nilValue(w[2]) {
		return no, false
	}
	last := scannerSplitReturn(miss.Body.List[1:])
	if last == nil || !integer(last[0], 0) || use(last[1]) != data || !e.scannerStockFinalToken(last[2]) {
		return no, false
	}

	prefix := func(x ast.Expr) bool {
		s, _ := ast.Unparen(x).(*ast.SliceExpr)
		return s != nil && !s.Slice3 && s.Low == nil && s.Max == nil && use(s.X) == data && use(s.High) == pos
	}
	advance := func(x ast.Expr) bool {
		b, _ := ast.Unparen(x).(*ast.BinaryExpr)
		return b != nil && b.Op == token.ADD && use(b.X) == pos && integer(b.Y, 1)
	}
	isMarker := func(x, y ast.Expr) (string, bool) {
		value := info.Types[y].Value
		c, _ := ast.Unparen(x).(*ast.CallExpr)
		if value == nil || value.Kind() != constant.String || c == nil || c.Ellipsis.IsValid() ||
			len(c.Args) != 1 || !info.Types[c.Fun].IsType() || !types.Identical(info.TypeOf(c), types.Typ[types.String]) ||
			!prefix(c.Args[0]) {
			return "", false
		}
		return constant.StringVal(value), true
	}
	stop := scannerSplitIf(body[2])
	if stop == nil {
		return no, false
	}
	equal, _ := ast.Unparen(stop.Cond).(*ast.BinaryExpr)
	r := scannerSplitReturn(stop.Body.List)
	if equal == nil || equal.Op != token.EQL ||
		r == nil || !advance(r[0]) || !nilValue(r[1]) || !e.scannerStockFinalToken(r[2]) {
		return no, false
	}
	text, ok := isMarker(equal.X, equal.Y)
	if !ok {
		text, ok = isMarker(equal.Y, equal.X)
	}
	next := scannerSplitReturn(body[3:])
	if !ok || next == nil || !advance(next[0]) || !prefix(next[1]) || !nilValue(next[2]) {
		return no, false
	}
	return scannerDelimiterSpec{delimiter: byte(delimiter), stop: text, stopAtMatch: true}, true
}

// Apply only when the corresponding proven split mode is emitted. Go ignores
// advance on ErrFinalToken: a delimiter-terminated match returns nil and
// stops, while an unterminated final token remains visible, even if it equals
// the marker. Neither case changes the Reader, buffer, or error-state checks.
func scannerWithDelimiterStop(runtime []byte) []byte {
	core := string(runtime)
	patch := func(from, to string) {
		if strings.Count(core, from) != 1 {
			fail("stdlib-profile", "could not install the proved Scanner delimiter-stop mode")
		}
		core = strings.Replace(core, from, to, 1)
	}
	patch("enum SplitMode { Lines, Bytes, Words, FinalDelimiter(u8) }",
		"enum SplitMode { Lines, Bytes, Words, FinalDelimiter(u8), DelimiterStop(u8, &'static [u8]) }")
	patch("        pub fn set_word_split(&self) { self.set_split(SplitMode::Words); }",
		"        pub(crate) fn set_delimiter_stop(&self, delimiter: u8, marker: &'static [u8]) { self.set_split(SplitMode::DelimiterStop(delimiter, marker)); }\n"+
			"        pub fn set_word_split(&self) { self.set_split(SplitMode::Words); }")
	patch("                            SplitMode::Words => data.with_values(|v| scan_words(v, final_input)),",
		`                            SplitMode::Words => data.with_values(|v| scan_words(v, final_input)),
                            SplitMode::DelimiterStop(d, marker) => {
                                let hit = data.with_values(|v| {
                                    v.iter().position(|&b| b == d).map(|i| (i, &v[..i] == marker))
                                });
                                match hit {
                                    Some((_, true)) => {
                                        q.token = Slice::default();
                                        q.done = true;
                                        return false;
                                    }
                                    Some((i, false)) => (i + 1, Some((0, i))),
                                    None => (0, None),
                                }
                            },`)
	patch("matches!(q.split, SplitMode::FinalDelimiter(_))",
		"matches!(q.split, SplitMode::FinalDelimiter(_) | SplitMode::DelimiterStop(_, _))")
	return []byte(core)
}
