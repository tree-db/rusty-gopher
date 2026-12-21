package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func (e Emitter) stringBuilderValue(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "strings" &&
		n.Obj().Name() == "Builder" && e.c.pkgs["strings"] == nil
}

// Admit only a non-generic alias chain ending at the exact standard Builder.
func (e Emitter) stringBuilderAlias(t types.Type) bool {
	if _, ok := t.(*types.Alias); !ok {
		return false
	}
	for a, ok := t.(*types.Alias); ok; a, ok = t.(*types.Alias) {
		if a.TypeParams().Len() != 0 || a.TypeArgs().Len() != 0 {
			return false
		}
		t = a.Rhs()
	}
	return e.stringBuilderValue(t)
}

func (e Emitter) stringBuilderAliasDecl(a *ast.TypeSpec) string {
	e.markStreamIO(stringBuilder)
	vis := "pub"
	if !a.Name.IsExported() {
		vis = "pub(super)"
	}
	return "#[allow(non_camel_case_types)]\n" + vis + " type " + name(a.Name.Name) + " = crate::go_io::StringBuilder;\n"
}

func (e Emitter) localStringBuilder(x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := e.p.Info.ObjectOf(id).(*types.Var)
	if e.c.localStringBuilders[v] {
		return v
	}
	return nil
}

func (e Emitter) declareLocalStringBuilders(s *ast.ValueSpec) (string, bool) {
	if s.Type == nil || !e.stringBuilderValue(e.p.Info.TypeOf(s.Type)) {
		return "", false
	}
	if len(s.Values) != 0 {
		e.reject(s, "strings.Builder value locals require zero initialization, not value copies")
	}
	if e.c.localStringBuilders == nil {
		e.c.localStringBuilders = make(map[*types.Var]bool)
	}
	e.markStreamIO(stringBuilder)
	var code strings.Builder
	for _, id := range s.Names {
		if id.Name == "_" {
			continue
		}
		v, ok := e.p.Info.Defs[id].(*types.Var)
		if !ok || !e.stringBuilderValue(v.Type()) {
			e.reject(id, "addressable strings.Builder local requires an exact variable")
		}
		e.c.localStringBuilders[v] = true
		fmt.Fprintf(&code, "let %s = crate::go_io::StringBuilder::new();\n", e.object(v, id.Name))
	}
	return code.String(), true
}

// A literal zero Builder starts an addressable local without copying
// any Builder state. Do not generalize to assignment/copy of a live value.
func (e Emitter) zeroStringBuilderDefine(n *ast.AssignStmt) *types.Var {
	if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return nil
	}
	id, ok := n.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	v, _ := e.p.Info.Defs[id].(*types.Var)
	lit, ok := ast.Unparen(n.Rhs[0]).(*ast.CompositeLit)
	if v != nil && ok && len(lit.Elts) == 0 && e.stringBuilderValue(v.Type()) && e.stringBuilderValue(e.p.Info.TypeOf(lit)) {
		return v
	}
	return nil
}

func (e Emitter) defineLocalStringBuilder(n *ast.AssignStmt) (string, bool) {
	v := e.zeroStringBuilderDefine(n)
	if v == nil {
		return "", false
	}
	if e.c.localStringBuilders == nil {
		e.c.localStringBuilders = make(map[*types.Var]bool)
	}
	e.c.localStringBuilders[v] = true
	e.markStreamIO(stringBuilder)
	return "let " + e.object(v, v.Name()) + " = crate::go_io::StringBuilder::new();\n", true
}

// A call can reach Grow or a newly admitted local through a helper. Detect
// this graph before emission, not by the order we happen to visit functions.
func (c *Compiler) collectStringBuilderOrder() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				if c.stringBuilderOrder {
					return false
				}
				switch n := node.(type) {
				case *ast.AssignStmt:
					c.stringBuilderOrder = e.zeroStringBuilderDefine(n) != nil
				case *ast.DeclStmt:
					d, ok := n.Decl.(*ast.GenDecl)
					if ok && d.Tok == token.VAR {
						for _, spec := range d.Specs {
							v := spec.(*ast.ValueSpec)
							if v.Type != nil && len(v.Values) == 0 && e.stringBuilderValue(p.Info.TypeOf(v.Type)) {
								c.stringBuilderOrder = true
								break
							}
						}
					}
				case *ast.CallExpr:
					if s, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
						m := p.Info.Selections[s]
						if m != nil && m.Kind() == types.MethodVal && len(m.Index()) == 1 && isBuilderOrderMethod(m.Obj().Name()) {
							f := m.Obj().(*types.Func)
							c.stringBuilderOrder = e.readerKind(f.Type().(*types.Signature).Recv().Type()) == stringBuilder
						}
					}
				}
				return !c.stringBuilderOrder
			})
			if c.stringBuilderOrder {
				return
			}
		}
	}
}

func isBuilderOrderMethod(name string) bool {
	switch name {
	case "Grow", "WriteByte", "WriteString", "WriteRune", "Len":
		return true
	}
	return false
}

// Go counts bytes, not runes. Str holds the original bytes and append_raw
// preserves earlier String snapshots, including when one is the operand.
const stringBuilderTextRuntime = `
impl StringBuilder {
    pub fn write_string(&self, src: Str) -> WriteResult {
        self.0.with_mut(|s| s.append_raw(src.bytes()));
        (src.len() as i64, None)
    }

    pub fn write_rune(&self, rune: i32) -> WriteResult {
        let scalar = char::from_u32(rune as u32).unwrap_or(char::REPLACEMENT_CHARACTER);
        let mut scratch = [0u8; 4];
        let bytes = scalar.encode_utf8(&mut scratch).as_bytes();
        self.0.with_mut(|s| s.append_raw(bytes));
        (bytes.len() as i64, None)
    }

    pub fn len(&self) -> i64 {
        self.0.with(|s| s.len() as i64)
    }
}
`

const stringBuilderGrowRuntime = `
impl StringBuilder {
    pub fn grow(&self, extra: i64) {
        self.0.with_mut(|s| {
            if extra < 0 { panic!("strings.Builder.Grow: negative count"); }
            let n = usize::try_from(extra).expect("strings.Builder.Grow: capacity out of range");
            s.reserve_builder(n);
        });
    }
}
`

// A Builder always owns a full Str view. Cap remains intentionally
// unsupported; this is a real reservation, not Go allocation parity.
const stringBuilderReserveRuntime = `
impl Str {
    pub(crate) fn reserve_builder(&mut self, n: usize) {
        if self.0.capacity() - self.0.len() < n {
            Rc::make_mut(&mut self.0).try_reserve_exact(n).expect("strings.Builder.Grow: capacity out of range");
        }
    }
}
`

const stringBuilderByteRuntime = `
impl StringBuilder {
    pub fn write_byte(&self, byte: u8) -> GError {
        self.0.with_mut(|s| s.append_raw(&[byte]));
        None
    }
}
`
