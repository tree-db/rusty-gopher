package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

const mapConsumersFeature = "native scalar map consumers"

func mapConsumerScalar(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Kind() != types.Uintptr && b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) != 0
}

func printStringIntMap(t types.Type) *types.Map {
	if t == nil {
		return nil
	}
	m, _ := types.Unalias(t).(*types.Map)
	if m == nil || !types.Identical(m.Key(), types.Typ[types.String]) || !types.Identical(m.Elem(), types.Typ[types.Int]) {
		return nil
	}
	return m
}

func mapPrintlnArgs(p *Package, n *ast.CallExpr) bool {
	hasMap := false
	for _, a := range n.Args {
		t := p.Info.TypeOf(a)
		if printStringIntMap(t) != nil {
			hasMap = true
		} else if !mapConsumerScalar(t) {
			return false
		}
	}
	return hasMap
}

func (c *Compiler) collectMapValueConsumers() {
	c.mapsEqualCalls = map[*ast.CallExpr]*plainSlicePrintScope{}
	c.mapPrints = map[*ast.CallExpr]*plainSlicePrintScope{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				scope := &plainSlicePrintScope{fn: fn}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					switch v := node.(type) {
					case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
						return false
					case *ast.ExprStmt:
						if n, ok := ast.Unparen(v.X).(*ast.CallExpr); ok && p.Name == "main" &&
							c.standardFmtErrors && c.pkgs["fmt"] == nil && !n.Ellipsis.IsValid() &&
							plainPrintlnIdentity(c.standardImportedFunc(p, n)) && mapPrintlnArgs(p, n) {
							c.mapPrints[n] = scope
						}
					case *ast.CallExpr:
						if c.exactImportedGenericArity(p, v, "maps", "Equal", 2) != nil {
							c.mapsEqualCalls[v] = scope
						}
					}
					return true
				})
			}
		}
	}
}

func (c *Compiler) mapConsumerGraph() bool {
	return len(c.mapPrints) != 0 || len(c.mapsEqualCalls) != 0 || len(c.mapsDeleteFuncCalls) != 0 || len(c.mapsInsertAllCalls) != 0
}

func (e Emitter) checkMapConsumerOperands(args []ast.Expr, scope *plainSlicePrintScope) {
	e.checkSiblingTrapOrder(args, mapConsumersFeature+" mixes calls with potentially trapping operands")
	if len(args) < 2 {
		return
	}
	for _, a := range args {
		if arrayPrintEvaluatesCall(e.p, a) {
			scope.prepare(e)
			for _, s := range args {
				if !scope.stable(e, s) && !scope.directCall(e, s) {
					e.reject(s, mapConsumersFeature+" with sibling calls requires stable locals or direct calls over them")
				}
			}
			return
		}
	}
}

func (e Emitter) mapsEqualCall(n *ast.CallExpr) string {
	scope := e.c.mapsEqualCalls[n]
	if e.example && e.c.stdoutExampleSelection {
		scope = e.c.exampleMapsEqualCalls[n]
	} else if !e.production() || e.example {
		return ""
	}
	if scope == nil || e.genericName != "" {
		return ""
	}
	id := e.c.exactImportedGenericArity(e.p, n, "maps", "Equal", 2)
	inst, found := e.p.Info.Instances[id]
	if id == nil || !found || inst.TypeArgs.Len() != 4 {
		e.reject(n, "maps.Equal requires an exact standard specialization")
	}
	left, ok := types.Unalias(inst.TypeArgs.At(0)).(*types.Map)
	right, rok := types.Unalias(inst.TypeArgs.At(1)).(*types.Map)
	k, v := inst.TypeArgs.At(2), inst.TypeArgs.At(3)
	if !ok || !rok || !types.Identical(left, right) ||
		!types.Identical(left.Key(), k) || !types.Identical(left.Elem(), v) ||
		!types.Identical(types.Unalias(e.p.Info.TypeOf(n.Args[0])), left) ||
		!types.Identical(types.Unalias(e.p.Info.TypeOf(n.Args[1])), right) ||
		!mapConsumerScalar(k) || !mapConsumerScalar(v) {
		e.reject(n, "maps.Equal requires matching exact unnamed maps of builtin integer, bool or string types")
	}
	e.checkMapConsumerOperands(n.Args, scope)
	e.mapType(left, n)
	e.c.usesMapEqual = true
	return "{ let _g_map_left = " + e.eval(n.Args[0], left) +
		"; let _g_map_right = " + e.eval(n.Args[1], right) +
		"; _g_map_left.equal_contents(&_g_map_right) }"
}

func (e Emitter) emitMapPrintln(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.production() || e.example || e.genericName != "" {
		return ""
	}
	scope := e.c.mapPrints[n]
	if scope == nil {
		return ""
	}
	e.checkMapConsumerOperands(n.Args, scope)
	e.c.usesMapDisplay = true

	// Evaluate map headers and scalars before looking at any map entries.
	// Do not snapshot values before a later argument mutates the map.
	var out strings.Builder
	out.WriteString("{ ")
	for i, a := range n.Args {
		t := types.Default(e.p.Info.TypeOf(a))
		fmt.Fprintf(&out, "let _g_map_arg%d = %s; ", i, e.eval(a, t))
	}
	out.WriteString("let mut _g_map_stdout = Vec::<u8>::new(); ")
	for i, a := range n.Args {
		if i != 0 {
			out.WriteString("_g_map_stdout.push(b' '); ")
		}
		t := e.p.Info.TypeOf(a)
		switch {
		case printStringIntMap(t) != nil:
			fmt.Fprintf(&out, "_g_map_arg%d.append_print_map(&mut _g_map_stdout); ", i)
		case goStr(t):
			fmt.Fprintf(&out, "_g_map_stdout.extend_from_slice(_g_map_arg%d.bytes()); ", i)
		default:
			fmt.Fprintf(&out, "_g_map_stdout.extend_from_slice(_g_map_arg%d.to_string().as_bytes()); ", i)
		}
	}
	out.WriteString("_g_map_stdout.push(b'\\n'); use std::io::Write as _; let _ = std::io::stdout().lock().write_all(&_g_map_stdout); }\n")
	return out.String()
}

const mapEqualRuntime = `
impl<K: Ord, V: PartialEq> Map<K, V> {
    pub(crate) fn equal_contents(&self, other: &Self) -> bool {
        match (&self.0, &other.0) {
            (Some(left), Some(right)) => &*left.borrow() == &*right.borrow(),
            (Some(map), None) | (None, Some(map)) => map.borrow().is_empty(),
            (None, None) => true,
        }
    }
}
`

const mapPrintRuntime = `
impl Map<crate::go_string::Str, i64> {
    pub(crate) fn append_print_map(&self, out: &mut Vec<u8>) {
        out.extend_from_slice(b"map[");
        if let Some(inner) = &self.0 {
            // Str's Ord compares visible raw bytes, and BTreeMap iterates
            // in that order. No transient sorted copy or UTF-8 conversion.
            for (i, (key, value)) in inner.borrow().iter().enumerate() {
                if i != 0 { out.push(b' '); }
                out.extend_from_slice(key.bytes());
                out.push(b':');
                out.extend_from_slice(value.to_string().as_bytes());
            }
        }
        out.push(b']');
    }
}
`
