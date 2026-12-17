package main

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// at is the first byte after an unescaped %. Both lowering and enclosing
// order detection use the same fixed-decimal grammar.
func fixedBinary64Verb(f string, at int) (end, precision int, issue string) {
	switch f[at] {
	case 'f':
		return at, 6, ""
	case '.':
		start, value := at+1, 0
		for at = start; at < len(f) && f[at] >= '0' && f[at] <= '9'; at++ {
			value = value*10 + int(f[at]-'0')
			if value > 32 {
				return at, -1, "fixed binary64 precision exceeds 32"
			}
		}
		if at == start || at == len(f) || f[at] != 'f' {
			return at, -1, "fixed binary64 format requires %f or a literal precision %.Nf"
		}
		return at, value, ""
	default:
		return at, -1, ""
	}
}

// Restrict the new outer guard to typed calls emitted by formatBytes with
// actual binary64 directives. This avoids expanding the prior nonfloat fmt
// guard or confusing a user-defined formatter or escaped %%f with the adapter.
func (e Emitter) fixedFormatOrderCall(call *ast.CallExpr) bool {
	if len(call.Args) < 2 || call.Ellipsis.IsValid() {
		return false
	}
	tv := e.p.Info.Types[call.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return false
	}
	fn, ok := e.p.Info.ObjectOf(sel.Sel).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return false
	}
	diagnostics := false
	switch fn.Pkg().Path() {
	case "fmt":
		id, ok := ast.Unparen(sel.X).(*ast.Ident)
		if !ok {
			return false
		}
		pkg, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
		if !ok || pkg.Imported() != fn.Pkg() || e.c.pkgs["fmt"] != nil ||
			fn.Name() != "Sprintf" && fn.Name() != "Errorf" {
			return false
		}
	case "testing":
		m := e.p.Info.Selections[sel]
		if m == nil || m.Kind() != types.MethodVal || m.Obj() != fn || !e.testHandle(sel.X) ||
			fn.Name() != "Errorf" && fn.Name() != "Fatalf" {
			return false
		}
		diagnostics = true
	default:
		return false
	}
	f := constant.StringVal(tv.Value)
	found, pos := false, 1
	for i := 0; i < len(f); i++ {
		if f[i] != '%' {
			continue
		}
		i++
		if i == len(f) {
			return false
		}
		if f[i] == '%' {
			continue
		}
		end, precision, issue := fixedBinary64Verb(f, i)
		if issue != "" || pos == len(call.Args) {
			return false
		}
		i = end
		if diagnostics && f[i] == '+' && i+1 < len(f) && f[i+1] == 'v' {
			i++
		}
		if precision >= 0 {
			typ, ok := types.Unalias(e.p.Info.TypeOf(call.Args[pos])).(*types.Basic)
			if !ok || !goFloat64(typ) {
				return false
			}
			found = true
		} else if !strings.ContainsRune("cdsqvt", rune(f[i])) {
			return false
		}
		pos++
	}
	return found && pos == len(call.Args)
}
