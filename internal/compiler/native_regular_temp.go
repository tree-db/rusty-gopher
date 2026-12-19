package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const regularTempFeature = "closed native private temporary files and directories"
const regularTempTarget = `all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")`

func regularTempLeaf(s string) bool {
	return len(s) > 0 && len(s) <= 128 && s != "." && s != ".." && !strings.ContainsAny(s, "/\x00")
}

func (l *regularReadLowerer) tempBody(stmts []ast.Stmt) (string, bool) {
	var b strings.Builder
	b.WriteString("use crate::go_regular_read::{TempScope, TempFailure};\nlet mut _g_temp=TempScope::fresh();\nlet _g_result=(|| -> Result<(),TempFailure> {\n")
	var file, dir, child *types.Var
	var fileDeferred, dirDeferred, childWritten bool
	var childLeaf string
	w := regularWriteLowerer{regularReadLowerer: *l}
	name := func(x ast.Expr) bool {
		c := regularReadCall(x)
		return c != nil && len(c.Args) == 0 && l.method(c, "os", "File", "Name", file)
	}
	check := func(i int, a *ast.AssignStmt, at int) bool { return i+1 < len(stmts) && w.pairError(a, stmts[i+1], at) }
	for i := 0; i < len(stmts); i++ {
		switch n := stmts[i].(type) {
		case *ast.EmptyStmt:
		case *ast.AssignStmt:
			if len(n.Rhs) != 1 || (n.Tok != token.DEFINE && n.Tok != token.ASSIGN) {
				return "", false
			}
			c := regularReadCall(n.Rhs[0])
			if c == nil {
				return "", false
			}
			if len(n.Lhs) == 2 {
				isFile := l.stock(c, "os", "CreateTemp")
				isDir := l.stock(c, "os", "MkdirTemp")
				if isFile || isDir {
					if n.Tok != token.DEFINE || len(c.Args) != 2 || !check(i, n, 1) {
						return "", false
					}
					parent, pok := regularReadLiteral(l.p, c.Args[0])
					pat, qok := regularReadLiteral(l.p, c.Args[1])
					o := l.object(n.Lhs[0], true)
					if !pok || parent != "" || !qok || len(pat) > 128 || strings.ContainsAny(pat, "/\x00") || o == nil || o.Name() == "_" {
						return "", false
					}
					if isFile {
						t, _ := l.pkgs["os"].Scope().Lookup("File").(*types.TypeName)
						if file != nil || t == nil || t.IsAlias() || !types.Identical(o.Type(), types.NewPointer(t.Type())) {
							return "", false
						}
						file = o
						fmt.Fprintf(&b, "_g_temp.create_file(%s)?;\n", rustByteLiteral(pat))
					} else {
						if !fileDeferred || dir != nil || !types.Identical(o.Type(), types.Typ[types.String]) {
							return "", false
						}
						dir = o
						fmt.Fprintf(&b, "_g_temp.create_dir(%s)?;\n", rustByteLiteral(pat))
					}
					i++
					continue
				}
				blank, _ := ast.Unparen(n.Lhs[0]).(*ast.Ident)
				if !fileDeferred || blank == nil || blank.Name != "_" || len(c.Args) != 1 ||
					!l.method(c, "os", "File", "Write", file) || !check(i, n, 1) {
					return "", false
				}
				data, ok := w.byteLiteral(c.Args[0])
				if !ok {
					return "", false
				}
				fmt.Fprintf(&b, "_g_temp.write_file(%s)?;\n", rustByteLiteral(data))
				i++
				continue
			}
			if len(n.Lhs) != 1 {
				return "", false
			}
			if l.stock(c, "path/filepath", "Join") {
				o := l.object(n.Lhs[0], true)
				if n.Tok != token.DEFINE || o == nil || o.Name() == "_" || child != nil || len(c.Args) != 2 ||
					!dirDeferred || l.object(c.Args[0], false) != dir || !types.Identical(o.Type(), types.Typ[types.String]) {
					return "", false
				}
				leaf, ok := regularReadLiteral(l.p, c.Args[1])
				if !ok || !regularTempLeaf(leaf) {
					return "", false
				}
				child, childLeaf = o, leaf
				continue
			}
			if !dirDeferred || !l.stock(c, "os", "WriteFile") || len(c.Args) != 3 || !check(i, n, 0) ||
				child == nil || l.object(c.Args[0], false) != child || childWritten {
				return "", false
			}
			data, dok := w.byteLiteral(c.Args[1])
			mode, mok := regularReadInteger(l.p, c.Args[2])
			if !dok || !mok || mode < 0 || mode > 0o777 {
				return "", false
			}
			childWritten = true
			fmt.Fprintf(&b, "_g_temp.write_child(%s, %s, %du32)?;\n", rustByteLiteral(childLeaf), rustByteLiteral(data), mode)
			i++
		case *ast.DeferStmt:
			c := n.Call
			if len(c.Args) != 1 {
				return "", false
			}
			if l.stock(c, "os", "Remove") && !fileDeferred && name(c.Args[0]) {
				fileDeferred = true
				b.WriteString("_g_temp.defer_file();\n")
			} else if l.stock(c, "os", "RemoveAll") && !dirDeferred && dir != nil && l.object(c.Args[0], false) == dir {
				dirDeferred = true
				b.WriteString("_g_temp.defer_dir();\n")
			} else {
				return "", false
			}
		case *ast.ExprStmt:
			c := regularReadCall(n.X)
			if !l.stock(c, "fmt", "Println") || len(c.Args) != 2 {
				return "", false
			}
			prefix, ok := regularReadLiteral(l.p, c.Args[0])
			if !ok {
				return "", false
			}
			if name(c.Args[1]) {
				fmt.Fprintf(&b, "_g_temp.print_file(%s);\n", rustByteLiteral(prefix))
			} else if dir != nil && l.object(c.Args[1], false) == dir {
				fmt.Fprintf(&b, "_g_temp.print_dir(%s);\n", rustByteLiteral(prefix))
			} else {
				return "", false
			}
		default:
			return "", false
		}
	}
	if !fileDeferred || !dirDeferred || !childWritten {
		return "", false
	}
	b.WriteString("Ok(())\n})();\n_g_temp.finish(_g_result);\n")
	return b.String(), true
}
