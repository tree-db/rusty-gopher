package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// Keep the nil zero value of an unread private test package channel in its
// original mapped leaf, within the explicit closed calendar fallback.
// This is not a channel runtime: the selected example graph cannot read, assign, address, link to, or export the slot.
func (e Emitter) dormantExampleNilIntChannel(s *ast.ValueSpec) string {
	if e.c == nil || e.p == nil || e.p.Type == nil || e.p.Info == nil ||
		!e.test || !e.c.stdoutExampleSelection || !e.c.testOnly[e.p.ImportPath] ||
		e.c.closedUTCCalendar == nil || len(s.Names) != 1 || len(s.Values) != 0 || s.Type == nil {
		return ""
	}
	if _, ok := ast.Unparen(s.Type).(*ast.ChanType); !ok {
		return ""
	}
	v, ok := e.p.Info.Defs[s.Names[0]].(*types.Var)
	if !ok || v.Name() == "_" || v.Exported() || v.Pkg() != e.p.Type ||
		v.Parent() != e.p.Type.Scope() || e.p.Type.Scope().Lookup(v.Name()) != v {
		return ""
	}
	ch, ok := v.Type().(*types.Chan)
	if !ok || ch.Dir() != types.SendRecv || !types.Identical(ch.Elem(), types.Typ[types.Int]) {
		return ""
	}
	for _, p := range e.c.pkgs {
		if p.Info == nil || exampleNativeInputs(p.GoPackage) {
			return ""
		}
		for _, obj := range p.Info.Uses {
			if obj == v {
				return ""
			}
		}
		for _, f := range p.Files {
			for _, group := range f.Comments {
				for _, comment := range group.List {
					if words := strings.Fields(comment.Text); len(words) != 0 && words[0] == "//go:linkname" {
						return ""
					}
				}
			}
		}
	}
	return "// Private unread Go chan int keeps its nil zero value.\n" +
		"#[allow(dead_code, non_upper_case_globals)]\nstatic " +
		e.c.readableName(v, v.Name()) + ": Option<()> = None;\n"
}
