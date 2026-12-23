package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// In the selected command this is a whole private holder proof, not a
// deduction from the static io.Reader type. The only seed constructor
// must contain the very selector sealed by the borrowed-stdio planner.
func proveNativeCommandStdinReads(p *Package, plan *borrowedProcessBindingPlan) map[*ast.SelectorExpr]provedInputSeed {
	if p == nil || p.Info == nil || p.Type == nil || plan == nil || plan.binding == nil {
		return nil
	}
	var source *ast.SelectorExpr
	var use borrowedProcessFieldUse
	for s, field := range plan.fields {
		if field.role != borrowedProcessStdin {
			continue
		}
		if source != nil || field.owner == nil || field.owner.Obj().Pkg() != p.Type ||
			field.field == nil || field.value == nil || field.qualifier != plan.binding.binding ||
			plan.binding.sites[s] != processOSStdin {
			return nil
		}
		source, use = s, field
	}
	if source == nil || nativeInputCanonical(use.field.Type(), "io", "Reader") == nil {
		return nil
	}
	receivers := map[*types.Var]bool{}
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			if fn == nil || fn.Recv == nil {
				continue
			}
			obj, _ := p.Info.Defs[fn.Name].(*types.Func)
			if obj == nil {
				return nil
			}
			sig, _ := obj.Type().(*types.Signature)
			if sig != nil && sig.Recv() != nil && encoderOwnedPtr(sig.Recv().Type(), use.owner) {
				receivers[sig.Recv()] = true
			}
		}
	}
	count := 0
	seeds := map[*ast.SelectorExpr]provedInputSeed{}
	for _, file := range p.Files {
		parents := parentNodes(file)
		for node := range ast.Preorder(file) {
			switch n := node.(type) {
			case *ast.CompositeLit:
				t := p.Info.TypeOf(n)
				if t == nil || !types.Identical(t, use.owner) {
					continue
				}
				host := fixtureOuter(n, parents)
				addr, _ := parents[host].(*ast.UnaryExpr)
				if addr == nil || addr.Op != token.AND || addr.X != host {
					return nil
				}
				found := false
				for _, element := range n.Elts {
					kv, _ := element.(*ast.KeyValueExpr)
					if kv == nil {
						return nil
					}
					if p.Info.Uses[nativeInputIdent(kv.Key)] == use.field {
						if found || ast.Unparen(kv.Value) != source {
							return nil
						}
						found = true
					}
				}
				if !found {
					return nil
				}
				count++
			case *ast.Ident:
				obj := p.Info.Uses[n]
				if obj == use.owner.Obj() && !encoderOwnerTypeUse(n, parents, use.owner, p.Info) {
					return nil
				}
				if v, _ := obj.(*types.Var); v != nil && encoderOwnedPtr(v.Type(), use.owner) {
					host := fixtureOuter(n, parents)
					sel, _ := parents[host].(*ast.SelectorExpr)
					if !receivers[v] || sel == nil || sel.X != host {
						return nil
					}
				}
				if obj != use.field {
					continue
				}
				sel, _ := parents[n].(*ast.SelectorExpr)
				if sel == nil {
					kv, _ := parents[n].(*ast.KeyValueExpr)
					if kv == nil || kv.Key != n || ast.Unparen(kv.Value) != source {
						return nil
					}
					continue
				}
				if sel.Sel != n || !receivers[nativeInputUse(p, sel.X)] ||
					nativeInputReaderField(p, sel, nativeInputUse(p, sel.X)) != use.field {
					return nil
				}
				host := fixtureOuter(sel, parents)
				call, _ := parents[host].(*ast.CallExpr)
				if call == nil || call.Ellipsis.IsValid() {
					return nil
				}
				target := p.Info.TypeOf(call.Fun)
				if target == nil {
					return nil
				}
				sig, _ := target.Underlying().(*types.Signature)
				if sig == nil || sig.Variadic() || len(call.Args) != sig.Params().Len() {
					return nil
				}
				matched := false
				for i, arg := range call.Args {
					if arg == host && types.Identical(sig.Params().At(i).Type(), use.field.Type()) {
						matched = true
					}
				}
				if !matched {
					return nil
				}
				seeds[sel] = inputInheritedLease
			}
		}
	}
	if count != 1 || len(seeds) == 0 {
		return nil
	}
	return seeds
}

// A dormant ticket for one observed runtime boundary. Physical import,
// result boxing and earlier typed Reader/iterator lowering are independent
// requirements for the eventual atomic installation.
type preparedNativeCommandFiles struct {
	pkg          *Package
	argv         *preparedBorrowedProcessArgv
	binding      *nativeInputFileBinding
	origins      *nativeInputOriginLedger
	opened       *ast.AssignStmt
	failedReturn *ast.ReturnStmt
}

func prepareNativeCommandFiles(p *Package, argv *preparedBorrowedProcessArgv) *preparedNativeCommandFiles {
	if p == nil || argv == nil || argv.entry == nil || argv.entry.launcher != p ||
		argv.binding == nil || argv.binding.binding == nil || argv.binding.binding.binding == nil ||
		!argv.entry.exclusiveInvocation(argv.compiler) {
		return nil
	}
	seeds := proveNativeCommandStdinReads(p, argv.binding)
	if len(seeds) == 0 {
		return nil
	}
	var ready *preparedNativeCommandFiles
	stock := argv.binding.binding.binding.Imported()
	for _, file := range p.Files {
		for _, spec := range file.Imports {
			im := testImportObject(p, spec)
			if spec == argv.binding.binding.spec || im == nil || im.Imported() != stock {
				continue
			}
			b := proposeNativeInputFileBinding(p, file, spec)
			if b == nil {
				continue
			}
			meta := proveNativeInputFileOrigins(p, b, seeds)
			if meta == nil || ready != nil {
				return nil
			}
			parents := parentNodes(file)
			host := fixtureOuter(b.open.call, parents)
			stmt, _ := parents[host].(*ast.AssignStmt)
			ret, _ := b.open.guard.Body.List[0].(*ast.ReturnStmt)
			if stmt == nil || ret == nil || len(stmt.Lhs) != 2 ||
				nativeInputDef(p, stmt.Lhs[0]) != b.open.file || nativeInputDef(p, stmt.Lhs[1]) != b.open.err {
				return nil
			}
			ready = &preparedNativeCommandFiles{pkg: p, argv: argv, binding: b, origins: meta,
				opened: stmt, failedReturn: ret}
		}
	}
	return ready
}

// Render only the planned short binding. Go's original error guard and
// original field store still determine what happens next. The only use
// of the local File is its proved Reader conversion after that guard,
// so the generated binding uses Reader storage without exposing a
// synthetic nominal File or a fake success value on a failed Open.
func (e Emitter) preparedNativeOpenDecl(p *preparedNativeCommandFiles, stmt *ast.AssignStmt) string {
	if p == nil || e.p != p.pkg || e.c == nil || e.c.borrowedProcessIO == nil ||
		e.c.processInput != p.argv.input || !e.production() || e.genericName != "" || stmt != p.opened {
		return ""
	}
	s := p.binding.open
	f, err := e.object(s.file, s.file.Name()), e.object(s.err, s.err.Name())
	return "let (" + f + ", " + err + ") = match crate::go_live_input_file::LiveInputFile::open_prepared_read_only(" +
		e.eval(s.path, types.Typ[types.String]) + ") {\n" +
		"Ok(file) => (crate::go_io::Reader::from_live_input(file), None),\n" +
		"Err(err) => (crate::go_io::Reader::default(), crate::go_error::new_os_path(err)),\n};\n"
}

func (e Emitter) preparedNativeOpenedReader(p *preparedNativeCommandFiles, x ast.Expr, want types.Type) string {
	if p == nil || e.p != p.pkg || e.c == nil || e.c.borrowedProcessIO == nil ||
		e.c.processInput != p.argv.input || !e.production() || e.genericName != "" ||
		x != p.binding.open.store.Rhs[0] || want == nil || !types.Identical(want, p.origins.file.Type()) {
		return ""
	}
	v := p.binding.open.file
	return e.object(v, v.Name()) + ".clone()"
}
