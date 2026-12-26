package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// Only the final exact selected root may consume the checked call map. The
// other loaded declarations and ordinary production are not a provider scope.
func (q *nativeStockSplitUnit) renderCall(e Emitter, n *ast.CallExpr) string {
	if q == nil || q.original == nil || q.original.pkg != e.p || q.provider == nil ||
		q.provider.compiler != e.c || !e.test || e.example || e.genericName != "" {
		return ""
	}
	site, ok := q.sites[n]
	if !ok {
		return ""
	}
	if len(n.Args) != site.arity {
		e.reject(n, "original split call lost its checked operand sequence")
	}
	e.c.usesSlice = true
	e.checkSiblingTrapOrder(n.Args, "original split operands mix calls with a possible trap")
	str := types.Typ[types.String]
	ss := types.NewSlice(str)
	switch site.target {
	case "join":
		e.c.usesStd, e.c.usesJoin = true, true
		return "{ let _g_nsp_a = " + e.eval(n.Args[0], ss) + "; let _g_nsp_sep = " + e.eval(n.Args[1], str) +
			"; crate::go_std::strings_join(_g_nsp_a, _g_nsp_sep) }"
	case "equal":
		return "{ let _g_nsp_a = " + e.eval(n.Args[0], ss) + "; let _g_nsp_b = " + e.eval(n.Args[1], ss) +
			"; _g_nsp_a.with_values(|a| _g_nsp_b.with_values(|b| a == b)) }"
	case "collect":
		if site.seq == nil || len(site.seq.Args) != 2 || ast.Unparen(n.Args[0]) != site.seq {
			e.reject(n, "original slices.Collect lost the immediate checked single-use sequence")
		}
		e.checkSiblingTrapOrder(site.seq.Args, "original split sequence operands mix calls with a possible trap")
		e.c.usesStringSplitSeq = true
		makeSeq := "new"
		if site.after {
			q.usesAfter = true
			makeSeq = "new_after"
		}
		return "{ let _g_nsp_s = " + e.eval(site.seq.Args[0], str) + "; let _g_nsp_sep = " + e.eval(site.seq.Args[1], str) +
			"; let mut _g_nsp_dst = crate::go_slice::Slice::<crate::go_string::Str>::default(); " +
			"for _g_nsp_part in crate::go_split_seq::SplitSeq::" + makeSeq + "(_g_nsp_s, _g_nsp_sep) { " +
			"_g_nsp_dst = _g_nsp_dst.append_values(vec![_g_nsp_part], 16, true); } _g_nsp_dst }"
	case "strings_split_n", "strings_split_after_n":
		name, arity := q.provider.operation(e.c, nativeSplitUnitCalled(e.p, n))
		if name != site.target || arity != site.arity {
			e.reject(n, "original split lost the canonical stock function")
		}
		e.c.usesStd = true
		q.usesSplit = true
		limit := "-1i64"
		if arity == 3 {
			limit = e.eval(n.Args[2], types.Typ[types.Int])
		}
		return "{ let _g_nsp_s = " + e.eval(n.Args[0], str) + "; let _g_nsp_sep = " + e.eval(n.Args[1], str) +
			"; let _g_nsp_n = " + limit + "; crate::go_std::" + name + "(_g_nsp_s, _g_nsp_sep, _g_nsp_n) }"
	}
	return ""
}

// Keep legacy SplitSeq generated source byte-identical unless the exact
// selected original SplitAfterSeq consumer was emitted. Extend the existing
// iterator in place; there is still one width decoder and one byte scan.
func (q *nativeStockSplitUnit) splitSequenceRuntime() string {
	out := stringSplitSeqRuntime
	if q == nil || !q.usesAfter {
		return out
	}
	const fields = "    separator: Str,\n    next: Option<usize>,"
	const afterFields = "    separator: Str,\n    keep_separator: bool,\n    next: Option<usize>,"
	const constructor = "    pub(crate) fn new(source: Str, separator: Str) -> Self {\n" +
		"        Self {source, separator, next: Some(0)}\n    }\n}"
	const afterConstructor = "    #[allow(dead_code)]\n    pub(crate) fn new(source: Str, separator: Str) -> Self {\n" +
		"        Self {source, separator, keep_separator: false, next: Some(0)}\n    }\n" +
		"    pub(crate) fn new_after(source: Str, separator: Str) -> Self {\n" +
		"        Self {source, separator, keep_separator: true, next: Some(0)}\n    }\n}"
	const view = "            Some(self.source.view(Some(start),Some(end)))"
	const afterView = "            let end = if self.keep_separator { end + sep.len() } else { end };\n" + view
	for _, r := range [][2]string{{fields, afterFields}, {constructor, afterConstructor}, {view, afterView}} {
		if strings.Count(out, r[0]) != 1 {
			fail("codegen", "checked SplitAfterSeq requires the exact native SplitSeq source")
		}
		out = strings.Replace(out, r[0], r[1], 1)
	}
	return out
}

func (q *nativeStockSplitUnit) emitSplitRuntime(c *Compiler, shared bool) {
	if q == nil || !q.usesSplit {
		return
	}
	if !shared || q.provider == nil || q.provider.compiler != c || !c.usesStd || !c.usesSlice {
		fail("codegen", "checked stock split unit lost its required shared slice profile")
	}
	c.appendByteWindowIndex()
	q.provider.appendRuntime(c, shared)
}
