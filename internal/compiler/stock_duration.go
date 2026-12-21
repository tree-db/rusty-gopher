package compiler

import (
	"go/ast"
	"go/types"
	"strconv"
)

const stockDurationFeature = "stock signed duration values and formatting"

func stockDurationType(t types.Type) *types.Named {
	v, _ := types.Unalias(t).(*types.Named)
	if v == nil || v.TypeParams().Len() != 0 {
		return nil
	}
	o := v.Obj()
	p := o.Pkg()
	if p == nil || p.Path() != "time" || p.Scope().Lookup("Duration") != o ||
		!types.Identical(v.Underlying(), types.Typ[types.Int64]) {
		return nil
	}
	return v
}

func (c *Compiler) stockDurationGraph() bool { return len(c.stockDurationImports) != 0 }

// This is not a replacement for time. Bind each physical import to its
// exact go/types package object. If any qualifier (even in a dead branch)
// does not select the stock type or a fixed unit, admit none of that import.
func (c *Compiler) collectStockDurations() {
	if !c.stockWorkerTime || c.pkgs["time"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		info := p.Info
		for _, file := range p.Files {
			for _, im := range file.Imports {
				path, err := strconv.Unquote(im.Path.Value)
				if err != nil || path != "time" || im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
					continue
				}
				pkg := info.PkgNameOf(im)
				if pkg == nil || pkg.Imported().Path() != path {
					continue
				}
				up := parentNodes(file)
				ok, used := true, false
				ast.Inspect(file, func(a ast.Node) bool {
					id, yes := a.(*ast.Ident)
					if !yes || info.Uses[id] != pkg {
						return ok
					}
					used = true
					x, yes := up[id].(*ast.SelectorExpr)
					if !yes || x.X != id || info.Selections[x] != nil {
						ok = false
						return false
					}
					obj := info.Uses[x.Sel]
					if obj == nil || obj.Pkg() != pkg.Imported() || pkg.Imported().Scope().Lookup(obj.Name()) != obj ||
						stockDurationType(obj.Type()) == nil {
						ok = false
						return false
					}
					switch o := obj.(type) {
					case *types.TypeName:
						ok = o == stockDurationType(obj.Type()).Obj()
					case *types.Const:
						switch o.Name() {
						case "Nanosecond", "Microsecond", "Millisecond", "Second", "Minute", "Hour":
						default:
							ok = false
						}
					default:
						ok = false
					}
					return ok
				})
				if used && ok {
					if c.stockDurationImports == nil {
						c.stockDurationImports = map[*ast.ImportSpec]bool{}
					}
					c.stockDurationImports[im] = true
				}
			}
		}
	}
}

func (e Emitter) stockDurationString(n *ast.CallExpr, m *types.Selection) bool {
	return e.stockDurationMethod(n, m, "String", types.Typ[types.String])
}

func (e Emitter) stockDurationMethod(n *ast.CallExpr, m *types.Selection, name string, result types.Type) bool {
	if !e.c.stockDurationGraph() || n.Ellipsis.IsValid() || len(n.Args) != 0 || m.Kind() != types.MethodVal ||
		m.Indirect() || len(m.Index()) != 1 {
		return false
	}
	t := stockDurationType(m.Recv())
	f, ok := m.Obj().(*types.Func)
	if t == nil || !ok || f.Name() != name || f.Pkg() != t.Obj().Pkg() {
		return false
	}
	selection := types.NewMethodSet(t).Lookup(f.Pkg(), name)
	if selection == nil || selection.Obj() != f {
		return false
	}
	s := f.Type().(*types.Signature)
	return s.Recv() != nil && types.Identical(s.Recv().Type(), t) && !s.Variadic() &&
		s.Params().Len() == 0 && s.Results().Len() == 1 && types.Identical(s.Results().At(0).Type(), result)
}

func (e Emitter) stockDurationUnitCall(n *ast.CallExpr, sel *ast.SelectorExpr, m *types.Selection) string {
	if !e.c.stockDurationGraph() || e.genericName != "" {
		return ""
	}
	f, ok := m.Obj().(*types.Func)
	if !ok {
		return ""
	}
	var unit int64
	switch f.Name() {
	case "Seconds":
		unit = 1_000_000_000
	case "Minutes":
		unit = 60_000_000_000
	case "Hours":
		unit = 3_600_000_000_000
	default:
		return ""
	}
	if !e.stockDurationMethod(n, m, f.Name(), types.Typ[types.Float64]) {
		return ""
	}
	e.markFloat()
	divisor := strconv.FormatInt(unit, 10)
	// Go splits the signed nanos first; casting the full i64 before
	// division can round to a different binary64 even on ordinary inputs.
	// Each quotient/remainder uses the same evaluated-once receiver.
	return "{ let _g_duration_ns: i64 = " + e.eval(sel.X, nil) + "; " +
		"((_g_duration_ns / " + divisor + "i64) as f64) + " +
		"((_g_duration_ns % " + divisor + "i64) as f64) / " + divisor + ".0f64 }"
}

// An exact standard testing.T formatter may observe the same Stringer
// text. Do not erase Duration to i64 for fmt dispatch or choose a text
// method for a user-defined integer with a similarly spelled type.
func (e Emitter) stockDurationTestFormat(n *ast.CallExpr, t types.Type) bool {
	if !e.test || e.example || !e.c.stockDurationGraph() || stockDurationType(t) == nil ||
		e.c.pkgs["testing"] != nil || !e.typedTestNumericDiagnostic(n) {
		return false
	}
	sel := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	m := e.p.Info.Selections[sel]
	return standardTestT(m.Recv()) && e.testHandle(sel.X)
}

func (e Emitter) durationText(value string) string {
	e.c.usesStockDurationText = true
	return "crate::go_string::duration_text(" + value + ")"
}

// Same signed nanosecond interval and text rules as the stock value method,
// including total handling of i64::MIN, U+00B5, and unpadded minutes/seconds selected by
// the larger-unit structure. No clock, timers, time zones, or std::Duration.
const stockDurationRuntime = `
pub(crate) fn duration_text(value: i64) -> Str {
    use std::fmt::Write;
    let n = value.unsigned_abs();
    let mut out = String::with_capacity(32);
    if value < 0 { out.push('-'); }
    let (whole, fraction, precision, unit) = match n {
        0 => (0, 0, 0, "s"),
        1..=999 => (n, 0, 0, "ns"),
        1000..=999999 => (n / 1000, n % 1000, 3, "µs"),
        1000000..=999999999 => (n / 1000000, n % 1000000, 6, "ms"),
        _ => {
            let sec = n / 1000000000;
            if sec >= 3600 { write!(out, "{}h{}m", sec / 3600, sec / 60 % 60).unwrap(); }
            else if sec >= 60 { write!(out, "{}m", sec / 60).unwrap(); }
            (sec % 60, n % 1000000000, 9, "s")
        }
    };
    write!(out, "{}", whole).unwrap();
    if fraction != 0 {
        let mut frac = fraction;
        let mut width = precision;
        while frac % 10 == 0 { frac /= 10; width -= 1; }
        write!(out, ".{:0width$}", frac).unwrap();
    }
    out.push_str(unit);
    Str::new(out.as_bytes())
}
`
