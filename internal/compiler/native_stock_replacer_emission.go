package compiler

import (
	_ "embed"
	"go/ast"
	"go/types"
	"strings"
)

// Emission leaves for a fully authorized later original unit. The
// coordinator must first retain authentic test startup, attach the same
// owner to the Rust pointer type, and prove every live test effect.
func (q *nativeReplacerCaseValues) ordinaryTestEmitter(e Emitter) bool {
	return q != nil && q.binding != nil && q.table != nil && q.pkg == e.p && e.p.ForTest == "strings" && e.test &&
		e.c.heapProfileName == heapMode && e.c.heapClasses != "" && e.genericName == ""
}

func (q *nativeReplacerCaseValues) ownsReplacerType(e Emitter, t types.Type) bool {
	if !q.ordinaryTestEmitter(e) || t == nil {
		return false
	}
	name, _ := q.binding.Imported().Scope().Lookup("Replacer").(*types.TypeName)
	return name != nil && !name.IsAlias() && types.Identical(t, types.NewPointer(name.Type()))
}

func (q *nativeReplacerCaseValues) renderConstructor(e Emitter, n *ast.CallExpr) string {
	if !q.ordinaryTestEmitter(e) {
		return ""
	}
	v := q.constructs[n]
	if v == nil || v.call != n {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, "stock Replacer arguments mix calls with trapping operands")
	if v.spread != nil {
		if v.spread.call != n || len(n.Args) != 1 || !n.Ellipsis.IsValid() {
			e.reject(n, "stock Replacer lost its copied finite spread owner")
		}
		strs := types.NewSlice(types.Typ[types.String])
		return "{ let _g_replacer_pairs = " + e.eval(n.Args[0], strs) + "; " +
			"_g_replacer_pairs.with_values(crate::go_native_replacer_general::ReplacerHandle::new)" +
			".expect(\"proved finite stock Replacer rule copy\") }"
	}
	var out strings.Builder
	out.WriteString("crate::go_native_replacer_general::ReplacerHandle::new(&[")
	for _, a := range n.Args {
		out.WriteString(e.eval(a, types.Typ[types.String]))
		out.WriteString(", ")
	}
	out.WriteString("]).expect(\"proved finite stock Replacer rules\")")
	return out.String()
}

func (q *nativeReplacerCaseValues) renderMethod(e Emitter, n *ast.CallExpr) string {
	if !q.ordinaryTestEmitter(e) {
		return ""
	}
	str := types.Typ[types.String]
	if n == q.table.replace {
		f := ast.Unparen(n.Fun).(*ast.SelectorExpr)
		return "{ let _g_replacer_owner = " + e.eval(f.X, nil) + "; let _g_replacer_input = " + e.eval(n.Args[0], str) +
			"; _g_replacer_owner.replace(_g_replacer_input).expect(\"proved finite original Replacer output\") }"
	}
	w := q.table.writer
	if w == nil || w.call != n {
		return ""
	}
	if len(n.Args) != 2 || n.Ellipsis.IsValid() || ast.Unparen(n.Args[0]) != w.address ||
		e.localByteBuffer(w.address.X) != w.buffer {
		e.reject(n, "stock Replacer WriteString lost its real loop-local byte buffer")
	}
	// Evaluate the real receiver, writer address and source in Go order.
	// Both exact string and byte writes reach the same Buffer storage;
	// the selected root does not observe allocation or a user Writer.
	e.c.usesSlice = true
	return "{ let _g_replacer_owner = " + e.eval(w.receiver, nil) + "; let _g_replacer_dst = " +
		e.object(w.buffer, w.buffer.Name()) + ".clone(); let _g_replacer_input = " + e.eval(w.input, str) +
		"; _g_replacer_owner.write_string(&_g_replacer_input, |_, _g_replacer_chunk| " +
		"_g_replacer_dst.write(crate::go_slice::Slice::literal(_g_replacer_chunk.to_vec()))) }"
}

//go:embed runtime/go_native_replacer_general.rs
var nativeGeneralReplacerRuntime []byte

func (q *nativeReplacerCaseValues) emitRuntime(c *Compiler, out *strings.Builder) {
	if q == nil || len(q.constructs) == 0 {
		return
	}
	out.WriteString("#[cfg(test)]\nmod go_native_replacer_general;\n")
	c.files["src/go_native_replacer_general.rs"] = nativeGeneralReplacerRuntime
	c.emitGo1263Licenses()
}
