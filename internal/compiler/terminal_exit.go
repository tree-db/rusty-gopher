package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const terminalExitFeature = "closed terminal os.Exit"

type terminalExitPlan struct {
	main        *ast.FuncDecl
	body        string
	imports     map[*ast.ImportSpec]bool
	directCalls map[*ast.CallExpr]int
}

func terminalStockFunction(p *Package, call *ast.CallExpr, pkg, name string) bool {
	if call.Ellipsis.IsValid() {
		return false
	}
	obj, actual := exactFlagQualified(p, call.Fun, pkg)
	_, ok := obj.(*types.Func)
	return ok && actual == name
}

func terminalPrintln(p *Package, call *ast.CallExpr, deferred bool) (string, bool) {
	if !terminalStockFunction(p, call, "fmt", "Println") {
		return "", false
	}
	var args []string
	for _, arg := range call.Args {
		v := p.Info.Types[ast.Unparen(arg)].Value
		if v == nil {
			// Deferred invocation is skipped, but argument expressions
			// run at defer registration. Admit only Go constants.
			return "", false
		}
		if deferred {
			continue
		}
		if v.Kind() != constant.String {
			return "", false
		}
		args = append(args, "crate::go_string::Str::new("+rustByteLiteral(constant.StringVal(v))+")")
	}
	return "crate::go_string::line(&[" + strings.Join(args, ",") + "]);\n", true
}

func (c *Compiler) collectTerminalExit() {
	if !c.stockProcessOS || c.pkgs["os"] != nil || c.pkgs["fmt"] != nil || len(c.pkgs) != 1 {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			return
		}
		plan := &terminalExitPlan{imports: map[*ast.ImportSpec]bool{}}
		for _, file := range p.Files {
			if phys := c.fs.File(file.Pos()); phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
				return
			}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") {
						return
					}
				}
			}
			for _, im := range file.Imports {
				binding := testImportObject(p, im)
				if binding == nil || binding.Name() == "_" || binding.Name() == "." {
					return
				}
				switch binding.Imported().Path() {
				case "os":
				case "fmt":
					if !c.standardFmtErrors {
						return
					}
				default:
					return
				}
				plan.imports[im] = true
			}
			for _, d := range file.Decls {
				switch n := d.(type) {
				case *ast.GenDecl:
					if n.Tok != token.IMPORT {
						return
					}
				case *ast.FuncDecl:
					if n.Name.Name != "main" || n.Recv != nil || n.Body == nil || plan.main != nil {
						return
					}
					plan.main = n
				default:
					return
				}
			}
		}

		if plan.main == nil {
			return
		}
		statements := plan.main.Body.List
		if len(statements) == 0 || len(statements) > 64 {
			return
		}
		last, _ := statements[len(statements)-1].(*ast.ExprStmt)
		if last == nil {
			return
		}
		terminal, _ := ast.Unparen(last.X).(*ast.CallExpr)
		if terminal == nil || !terminalStockFunction(p, terminal, "os", "Exit") || len(terminal.Args) != 1 {
			return
		}
		v := p.Info.Types[ast.Unparen(terminal.Args[0])].Value
		if v == nil || v.Kind() != constant.Int {
			return
		}
		status, exact := constant.Int64Val(v)
		if !exact || status < 0 || status > 255 {
			return
		}
		var body strings.Builder
		body.WriteString("pub fn g_main() {\n#[cfg(not(all(target_os=\"linux\",target_arch=\"x86_64\")))]\ncompile_error!(\"closed terminal os.Exit requires Linux x86_64\");\n")
		for _, stmt := range statements[:len(statements)-1] {
			switch n := stmt.(type) {
			case *ast.EmptyStmt:
			case *ast.DeferStmt:
				if _, ok := terminalPrintln(p, n.Call, true); !ok {
					return
				}
			case *ast.ExprStmt:
				call, _ := ast.Unparen(n.X).(*ast.CallExpr)
				if call == nil {
					return
				}
				text, ok := terminalPrintln(p, call, false)
				if !ok {
					return
				}
				body.WriteString(text)
			default:
				return
			}
		}
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			c.bad(terminal.Pos(), "unsupported", terminalExitFeature+" requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
		}
		fmt.Fprintf(&body, "let _ = std::io::Write::flush(&mut std::io::stdout());\nstd::process::exit(%d);\n}\n", status)
		plan.body = body.String()
		c.terminalExit = plan
	}
}
