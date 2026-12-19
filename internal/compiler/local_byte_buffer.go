package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

func (e Emitter) byteBufferValue(t types.Type) bool {
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Name() != "Buffer" {
		return false
	}
	p := n.Obj().Pkg()
	return p != nil && p.Path() == "bytes" && e.c.pkgs["bytes"] == nil
}

// A zero local can be represented by a single addressable handle, but
// only when its value cannot be copied. Ask go/types for declaration and
// use objects; neither package spelling nor a local identifier is proof
// that a receiver is one of these handles.
func (e Emitter) localByteBuffer(x ast.Expr) *types.Var {
	if len(e.c.localByteBuffers) == 0 {
		return nil
	}
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := e.p.Info.ObjectOf(id).(*types.Var)
	if e.c.localByteBuffers[v] {
		return v
	}
	return nil
}

func (e Emitter) declareLocalByteBuffers(s *ast.ValueSpec) (string, bool) {
	if s.Type == nil || !e.byteBufferValue(e.p.Info.TypeOf(s.Type)) {
		return "", false
	}
	if len(s.Values) != 0 {
		e.reject(s, "bytes.Buffer locals require zero initialization, not value copies")
	}
	if e.c.localByteBuffers == nil {
		e.c.localByteBuffers = map[*types.Var]bool{}
	}
	e.markStreamIO(byteBuffer)
	var code strings.Builder
	for _, id := range s.Names {
		if id.Name == "_" {
			continue
		}
		v, ok := e.p.Info.Defs[id].(*types.Var)
		if !ok || !e.byteBufferValue(v.Type()) {
			e.reject(id, "addressable bytes.Buffer local requires an exact variable")
		}
		e.c.localByteBuffers[v] = true
		fmt.Fprintf(&code, "let %s = crate::go_io::BytesBuffer::new();\n", e.object(v, id.Name))
	}
	return code.String(), true
}
