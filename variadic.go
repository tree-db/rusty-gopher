package main

import (
	"go/ast"
	"go/types"
	"strings"
)

func (e Emitter) variadicSlice(s *types.Signature, n ast.Node) *types.Slice {
	t := s.Params().At(s.Params().Len() - 1).Type()
	a, ok := t.(*types.Slice)
	if !ok {
		e.reject(n, "variadic argument must be a scalar slice")
	}
	e.basic(a.Elem(), n)
	return a
}
func (e Emitter) variadicArgs(n *ast.CallExpr, s *types.Signature) []string {
	a := e.variadicSlice(s, n)
	fixed := s.Params().Len() - 1
	if len(n.Args) < fixed {
		e.reject(n, "tuple-fed variadic calls not lowered")
	}
	if len(n.Args) == 1 {
		if _, tuple := e.p.Info.TypeOf(n.Args[0]).(*types.Tuple); tuple {
			e.reject(n, "tuple-fed variadic calls not lowered")
		}
	}
	var args []string
	for i := 0; i < fixed; i++ {
		args = append(args, e.eval(n.Args[i], s.Params().At(i).Type()))
	}
	if n.Ellipsis.IsValid() {
		if len(n.Args) != fixed+1 {
			e.reject(n, "invalid variadic spread")
		}
		return append(args, e.eval(n.Args[fixed], a))
	}
	if len(n.Args) == fixed {
		return append(args, "<"+e.valueType(a, n)+">::default()")
	}
	var tail []string
	for _, x := range n.Args[fixed:] {
		tail = append(tail, e.eval(x, a.Elem()))
	}
	return append(args, "<"+e.valueType(a, n)+">::literal(vec!["+strings.Join(tail, ", ")+"])")
}
