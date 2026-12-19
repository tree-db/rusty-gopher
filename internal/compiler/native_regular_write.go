package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const regularWriteFeature = "closed native fresh regular file writes"

type regularWriteLowerer struct {
	regularReadLowerer
	paths   map[*types.Var]string
	data    map[*types.Var]string
	created map[string]bool
	writer  *types.Var
	flushed bool
	pending int
}

func (l *regularWriteLowerer) byteLiteral(x ast.Expr) (string, bool) {
	if !types.Identical(l.p.Info.TypeOf(x), types.NewSlice(types.Typ[types.Byte])) {
		return "", false
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() || len(n.Args) != 1 || !l.p.Info.Types[n.Fun].IsType() {
			return "", false
		}
		return regularReadLiteral(l.p, n.Args[0])
	case *ast.CompositeLit:
		if len(n.Elts) > 4096 {
			return "", false
		}
		b := make([]byte, 0, len(n.Elts))
		for _, e := range n.Elts {
			n, ok := regularReadInteger(l.p, e)
			if !ok || n < 0 || n > 255 {
				return "", false
			}
			b = append(b, byte(n))
		}
		return string(b), true
	}
	return "", false
}

func (l *regularWriteLowerer) bytes(x ast.Expr) (string, bool) {
	if o := l.object(x, false); o != nil {
		v, ok := l.data[o]
		return v, ok
	}
	return l.byteLiteral(x)
}

func (l *regularWriteLowerer) freshLeaf(x ast.Expr) (string, bool) {
	leaf, ok := l.paths[l.object(x, false)]
	if !ok || l.created[leaf] {
		return "", false
	}
	l.created[leaf] = true
	return rustByteLiteral(leaf), true
}

func (l *regularWriteLowerer) pairError(a *ast.AssignStmt, stmt ast.Stmt, at int) bool {
	err := l.object(a.Lhs[at], a.Tok == token.DEFINE)
	if err == nil {
		err = l.object(a.Lhs[at], false)
	}
	return l.confirms(stmt, err)
}

func (l *regularWriteLowerer) writeCount(c *ast.CallExpr) (string, bool) {
	if l.owner == nil || c == nil || len(c.Args) != 1 {
		return "", false
	}
	var data string
	var ok bool
	switch {
	case l.writer == nil && l.method(c, "os", "File", "Write", l.owner):
		data, ok = l.bytes(c.Args[0])
	case l.writer == nil && l.method(c, "os", "File", "WriteString", l.owner):
		data, ok = regularReadLiteral(l.p, c.Args[0])
	case l.writer != nil && !l.flushed && l.method(c, "bufio", "Writer", "WriteString", l.writer):
		data, ok = regularReadLiteral(l.p, c.Args[0])
		if !ok || l.pending+len(data) >= 4096 {
			return "", false
		}
		l.pending += len(data)
		return "crate::go_regular_read::buffer_bytes(&mut _g_write_buffer, " + rustByteLiteral(data) + ")", true
	default:
		return "", false
	}
	if !ok {
		return "", false
	}
	return "_g_write_owner.write_checked(" + rustByteLiteral(data) + ")", true
}

func (base *regularReadLowerer) writeBody(statements []ast.Stmt) (string, bool) {
	// An unsuccessful write proof must not change any state used by
	// the adjacent read-only feature or the ordinary emitter.
	l := &regularWriteLowerer{
		regularReadLowerer: *base,
		paths:              map[*types.Var]string{}, data: map[*types.Var]string{}, created: map[string]bool{},
	}
	l.locals = map[*types.Var]regularReadValue{}
	var body strings.Builder
	body.WriteString("let _g_write_root = crate::go_regular_read::PrivateOutput::fresh();\n")
	for i := 0; i < len(statements); i++ {
		switch n := statements[i].(type) {
		case *ast.EmptyStmt:
		case *ast.AssignStmt:
			if len(n.Rhs) != 1 || (n.Tok != token.DEFINE && n.Tok != token.ASSIGN) {
				return "", false
			}
			x := n.Rhs[0]
			c := regularReadCall(x)
			switch len(n.Lhs) {
			case 1:
				o := l.object(n.Lhs[0], true)
				if n.Tok == token.DEFINE && o != nil && o.Name() != "_" {
					if leaf, ok := l.tempLeaf(c); ok && types.Identical(o.Type(), types.Typ[types.String]) {
						l.paths[o] = leaf
						continue
					}
					if b, ok := l.byteLiteral(x); ok {
						l.data[o] = b
						continue
					}
					if l.owner != nil && l.writer == nil && l.stock(c, "bufio", "NewWriter") && len(c.Args) == 1 &&
						l.object(c.Args[0], false) == l.owner {
						w, _ := l.pkgs["bufio"].Scope().Lookup("Writer").(*types.TypeName)
						if w == nil || w.IsAlias() || !types.Identical(o.Type(), types.NewPointer(w.Type())) {
							return "", false
						}
						l.writer = o
						body.WriteString("let mut _g_write_buffer = _g_write_owner.buffer();\n")
						continue
					}
				}
				if l.owner != nil || !l.stock(c, "os", "WriteFile") || len(c.Args) != 3 ||
					i+1 >= len(statements) || !l.pairError(n, statements[i+1], 0) {
					return "", false
				}
				leaf, a := l.freshLeaf(c.Args[0])
				data, b := l.bytes(c.Args[1])
				mode, q := regularReadInteger(l.p, c.Args[2])
				if !a || !b || !q || mode < 0 || mode > 0o777 {
					return "", false
				}
				fmt.Fprintf(&body, "_g_write_root.write_file(%s, %s, %du32);\n", leaf, rustByteLiteral(data), mode)
				i++
			case 2:
				if i+1 >= len(statements) || !l.pairError(n, statements[i+1], 1) {
					return "", false
				}
				id, _ := n.Lhs[0].(*ast.Ident)
				if id == nil {
					return "", false
				}
				if l.owner == nil && l.stock(c, "os", "Create") && len(c.Args) == 1 && n.Tok == token.DEFINE {
					o := l.object(id, true)
					t, _ := l.pkgs["os"].Scope().Lookup("File").(*types.TypeName)
					if o == nil || o.Name() == "_" || t == nil || t.IsAlias() || !types.Identical(o.Type(), types.NewPointer(t.Type())) ||
						i+2 >= len(statements) {
						return "", false
					}
					deferStmt, _ := statements[i+2].(*ast.DeferStmt)
					if deferStmt == nil || !l.method(deferStmt.Call, "os", "File", "Close", o) || len(deferStmt.Call.Args) != 0 {
						return "", false
					}
					leaf, ok := l.freshLeaf(c.Args[0])
					if !ok {
						return "", false
					}
					l.owner = o
					fmt.Fprintf(&body, "let mut _g_write_owner = _g_write_root.create_deferred(%s);\n", leaf)
					i += 2
					continue
				}
				code, ok := l.writeCount(c)
				if !ok {
					return "", false
				}
				if id.Name == "_" {
					fmt.Fprintf(&body, "let _ = %s;\n", code)
				} else if n.Tok != token.DEFINE || !l.bind(&body, l.object(id, true), regularReadValue{kind: regularReadCount, code: code}) {
					return "", false
				}
				i++
			default:
				return "", false
			}
		case *ast.ExprStmt:
			c := regularReadCall(n.X)
			switch {
			case (l.writer == nil || l.flushed) && l.method(c, "os", "File", "Sync", l.owner) && len(c.Args) == 0:
				body.WriteString("_g_write_owner.sync_ignored();\n")
			case !l.flushed && l.method(c, "bufio", "Writer", "Flush", l.writer) && len(c.Args) == 0:
				l.flushed = true
				body.WriteString("crate::go_regular_read::flush_once(_g_write_buffer);\n")
			default:
				if !l.output(&body, c) {
					return "", false
				}
			}
		default:
			return "", false
		}
	}
	if l.owner == nil || l.writer != nil && !l.flushed {
		return "", false
	}
	body.WriteString("_g_write_owner.close_deferred();\n")
	return body.String(), true
}
