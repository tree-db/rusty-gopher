package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// The borrowed stdout path may share the unbuffered descriptor only
// with exact ordinary direct calls whose (n,error) is discarded. Keep
// stock default scalar formatting; no interface dispatch or sink escape.
func borrowedPrintfScalarVerb(t types.Type) byte {
	if t == nil {
		return 0
	}
	b, _ := types.Unalias(types.Default(t)).(*types.Basic)
	if b == nil {
		return 0
	}
	switch b.Kind() {
	case types.String:
		return 's'
	case types.Int, types.Int8, types.Int16, types.Int32, types.Int64,
		types.Uint, types.Uint8, types.Uint16, types.Uint32, types.Uint64:
		return 'd'
	default:
		return 0
	}
}

func (e Emitter) borrowedProcessFormatShape(n *ast.CallExpr, stdout bool) bool {
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) < 1 {
		return false
	}
	if stdout && !e.nativePrintfBinding(n) {
		return false
	}
	if !stdout {
		f := e.c.standardImportedFunc(e.p, n)
		if f == nil || f.Pkg() == nil || f.Pkg().Path() != "fmt" || f.Pkg().Scope().Lookup("Sprintf") != f ||
			e.c.pkgs["fmt"] != nil {
			return false
		}
		s, _ := f.Type().(*types.Signature)
		if s == nil || s.Recv() != nil || !s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
			!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) ||
			!types.Identical(s.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
			!types.Identical(s.Results().At(0).Type(), types.Typ[types.String]) {
			return false
		}
	}
	value := e.p.Info.Types[n.Args[0]].Value
	if value == nil || value.Kind() != constant.String {
		return false
	}
	raw := constant.StringVal(value)
	arg := 1
	for i := 0; i < len(raw); i++ {
		if raw[i] != '%' {
			continue
		}
		if i+1 == len(raw) {
			return false
		}
		i++
		if raw[i] == '%' {
			continue
		}
		if arg == len(n.Args) {
			return false
		}
		t := borrowedPrintfScalarVerb(e.p.Info.TypeOf(n.Args[arg]))
		if t == 0 || raw[i] != t && raw[i] != 'v' {
			return false
		}
		arg++
	}
	return arg == len(n.Args)
}

type borrowedProcessConsolePlan struct {
	printfs  map[*ast.CallExpr]*Package
	sprintfs map[*ast.CallExpr]*Package
}

func (c *Compiler) planBorrowedProcessConsole(known map[*ast.Ident]bool, hasStdout bool) *borrowedProcessConsolePlan {
	plan := &borrowedProcessConsolePlan{printfs: map[*ast.CallExpr]*Package{}, sprintfs: map[*ast.CallExpr]*Package{}}
	for _, pkg := range c.pkgs {
		if pkg == nil || pkg.Info == nil || pkg.Type == nil {
			return nil
		}
		approved := map[*ast.Ident]bool{}
		if hasStdout && pkg.ForTest == "" && !c.testOnly[pkg.ImportPath] {
			e := Emitter{c: c, p: pkg}
			for _, file := range pkg.Files {
				for _, raw := range file.Decls {
					d, _ := raw.(*ast.FuncDecl)
					if d == nil || d.Body == nil || d.Name.Name == "init" {
						continue
					}
					f, _ := pkg.Info.Defs[d.Name].(*types.Func)
					if f == nil || f.Pkg() != pkg.Type {
						continue
					}
					s, _ := f.Type().(*types.Signature)
					if s == nil || s.TypeParams().Len() != 0 || s.RecvTypeParams().Len() != 0 {
						continue
					}
					ast.Inspect(d.Body, func(node ast.Node) bool {
						if _, closure := node.(*ast.FuncLit); closure {
							return false
						}
						switch s := node.(type) {
						case *ast.ExprStmt:
							call, _ := ast.Unparen(s.X).(*ast.CallExpr)
							if e.borrowedProcessFormatShape(call, true) {
								selector, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
								if selector != nil {
									approved[selector.Sel], plan.printfs[call] = true, pkg
								}
							}
						case *ast.CallExpr:
							if e.borrowedProcessFormatShape(s, false) {
								plan.sprintfs[s] = pkg
							}
						}
						return true
					})
				}
			}
		}

		for id, obj := range pkg.Info.Uses {
			if obj == nil {
				continue
			}
			if builtin, ok := obj.(*types.Builtin); ok && (builtin.Name() == "print" || builtin.Name() == "println") {
				return nil
			}
			origin := obj.Pkg()
			if origin == nil {
				continue
			}
			switch origin.Path() {
			case "fmt":
				if origin.Scope().Lookup(obj.Name()) == obj {
					switch obj.Name() {
					case "Print", "Println":
						return nil
					case "Printf":
						if !approved[id] {
							return nil
						}
					}
				}
			case "log", "log/slog":
				return nil
			case "os":
				if (processOSRoleMatches(origin, obj, processOSStdout) ||
					processOSRoleMatches(origin, obj, processOSStderr)) && !known[id] {
					return nil
				}
			}
		}
	}
	return plan
}

func (e Emitter) borrowedProcessFmt(n *ast.CallExpr, stdout bool) bool {
	if n == nil || e.c == nil || e.p == nil || !e.production() || e.example || e.genericName != "" ||
		e.c.borrowedProcessIO == nil || e.c.borrowedProcessIO.console == nil {
		return false
	}
	q := e.c.borrowedProcessIO.console
	if stdout {
		return q.printfs[n] == e.p
	}
	return q.sprintfs[n] == e.p
}

func (e Emitter) emitBorrowedProcessSprintf(n *ast.CallExpr) string {
	if !e.borrowedProcessFmt(n, false) {
		return ""
	}
	return "crate::go_string::Str::new(&" + e.formatBytes(n, false) + ")"
}

func (e Emitter) emitBorrowedProcessPrintf(s *ast.ExprStmt) string {
	n, _ := ast.Unparen(s.X).(*ast.CallExpr)
	if !e.borrowedProcessFmt(n, true) {
		return ""
	}
	// The formatter stages each original operand exactly once and checks
	// sibling order. Use the same native OutputFile as any explicit Writer
	// alias, never Rust's separate stdout line buffer.
	e.c.usesSlice = true
	return "{ let _g_printf_bytes = " + e.formatBytes(n, false) +
		"; let _ = crate::go_borrowed_process_output::stdout().write_go(crate::go_slice::Slice::literal(_g_printf_bytes)); }\n"
}
