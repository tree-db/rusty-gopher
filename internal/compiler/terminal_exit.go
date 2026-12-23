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
	main    *ast.FuncDecl
	body    string
	imports map[*ast.ImportSpec]bool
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
	if c.borrowedProcessIO != nil && c.terminalExit != nil {
		return // already installed with the closed native process plan
	}
	if !c.stockProcessOS || c.pkgs["os"] != nil || c.pkgs["fmt"] != nil {
		return
	}
	if len(c.pkgs) != 1 {
		if plan := c.planCrossPackageTerminalExit(); plan != nil {
			if c.heapProfileName != "" || !c.literalNumericProfile() {
				c.bad(plan.main.Pos(), "unsupported", terminalExitFeature+" requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
			}
			c.terminalExit = plan
		}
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

// planCrossPackageTerminalExit recognizes a pure command entry shim, not an
// ordinary os.Exit call elsewhere. Its only argument is an already translated
// package's ordinary function, run exactly once before process termination.
// Any control flow, defers, external calls or initialization in that package
// still go through the ordinary compiler; none are consumed by this adapter.
func (c *Compiler) planCrossPackageTerminalExit() *terminalExitPlan {
	if !c.stockProcessOS || c.pkgs["os"] != nil || c.entryFile != nil ||
		c.rustLayout != nil || c.closedPackageInit != nil || len(c.pkgs) < 2 {
		return nil
	}
	var command *Package
	for key, p := range c.pkgs {
		if p == nil || p.ForTest != "" || c.testOnly[key] || len(p.TestGoFiles)+len(p.XTestGoFiles) != 0 {
			return nil
		}
		if p.Name == "main" {
			if command != nil {
				return nil
			}
			command = p
		}
	}
	if command == nil || len(command.Files) != 1 {
		return nil
	}
	file := command.Files[0]
	if file == nil {
		return nil
	}
	if phys := c.fs.File(file.Pos()); phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
		return nil
	}
	for _, group := range file.Comments {
		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, "//go:") {
				return nil
			}
		}
	}
	var entry *ast.FuncDecl
	for _, d := range file.Decls {
		switch n := d.(type) {
		case *ast.GenDecl:
			if n.Tok != token.IMPORT {
				return nil
			}
		case *ast.FuncDecl:
			if n.Name.Name != "main" || n.Recv != nil || n.Body == nil || entry != nil {
				return nil
			}
			entry = n
		default:
			return nil
		}
	}
	if entry == nil || len(entry.Body.List) != 1 || len(file.Imports) != 2 {
		return nil
	}
	statement, _ := entry.Body.List[0].(*ast.ExprStmt)
	if statement == nil {
		return nil
	}
	exit, _ := statement.X.(*ast.CallExpr)
	if exit == nil || !terminalStockFunction(command, exit, "os", "Exit") || len(exit.Args) != 1 {
		return nil
	}
	exitSel, _ := exit.Fun.(*ast.SelectorExpr)
	result, _ := exit.Args[0].(*ast.CallExpr)
	if exitSel == nil || result == nil || len(result.Args) != 0 || result.Ellipsis.IsValid() {
		return nil
	}
	exitID, _ := exitSel.X.(*ast.Ident)
	producer, _ := result.Fun.(*ast.SelectorExpr)
	if exitID == nil || producer == nil {
		return nil
	}
	depID, _ := producer.X.(*ast.Ident)
	exitImport, _ := command.Info.Uses[exitID].(*types.PkgName)
	depImport, _ := command.Info.Uses[depID].(*types.PkgName)
	if exitImport == nil || depImport == nil || command.Info.Uses[exitSel.Sel] != exitImport.Imported().Scope().Lookup("Exit") {
		return nil
	}
	dep := c.pkgs[depImport.Imported().Path()]
	fn, _ := command.Info.Uses[producer.Sel].(*types.Func)
	if dep == nil || dep == command || dep.Type != depImport.Imported() || fn == nil || !fn.Exported() ||
		fn.Pkg() != dep.Type || dep.Type.Scope().Lookup(fn.Name()) != fn ||
		!types.Identical(command.Info.TypeOf(result), types.Typ[types.Int]) {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	var osSpec *ast.ImportSpec
	for _, spec := range file.Imports {
		binding := testImportObject(command, spec)
		switch binding {
		case exitImport:
			osSpec = spec
		case depImport:
		default:
			return nil
		}
	}
	if osSpec == nil {
		return nil
	}
	body := "pub fn g_main() {\n#[cfg(not(all(target_os=\"linux\",target_arch=\"x86_64\")))]\n" +
		"compile_error!(\"closed terminal os.Exit requires Linux x86_64\");\n" +
		"let _go_exit_status: i64 = crate::" + c.layoutPackageMember(dep.ImportPath, fn, fn.Name()) + "();\n" +
		"let _ = ::std::io::Write::flush(&mut ::std::io::stdout());\n" +
		"::std::process::exit(_go_exit_status as i32);\n}\n"
	return &terminalExitPlan{main: entry, body: body, imports: map[*ast.ImportSpec]bool{osSpec: true}}
}
