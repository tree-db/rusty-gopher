package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Bind the native Writer leaf, not the encoder or its dynamic forwarding
// graph. The inherited File copies the given live view before staying
// entirely in synchronous native File I/O. No Go callback or mutable
// reference to a private Buffer is kept.
type preparedNativeProcessOutputFields struct {
	compiler *Compiler
	init     *closedPackageInitPlan
	process  *preparedBorrowedProcessCommit
	pkg      *Package
	owner    *types.Named
	fields   map[*types.Var]borrowedProcessFileRole
}

func borrowedNativeWriterOutputFields(c *Compiler, init *closedPackageInitPlan,
	process *preparedBorrowedProcessCommit,
) *preparedNativeProcessOutputFields {
	if c == nil || init == nil || init.stockTestOnly || process == nil || process.argv == nil ||
		process.argv.compiler != c || process.argv.entry == nil || process.argv.binding == nil ||
		process.io == nil || !process.io.hasOutput ||
		c.closedPackageInit != nil || !process.argv.entry.exclusiveInvocation(c) {
		return nil
	}
	p := process.argv.entry.launcher
	if p == nil || p.Info == nil || p.ForTest != "" || c.testOnly[p.ImportPath] ||
		process.argv.entry.producer == nil {
		return nil
	}
	output := make(map[*types.Var]borrowedProcessFileRole, 2)
	var owner *types.Named
	var ctor *ast.CompositeLit
	for sel, s := range process.io.fields {
		if s.role != borrowedProcessStdout && s.role != borrowedProcessStderr {
			continue
		}
		if s.owner == nil || s.field == nil || s.owner.Obj().Pkg() != p.Type ||
			process.argv.binding.fields[sel] != s || (owner != nil && owner != s.owner) || output[s.field] != 0 {
			return nil
		}
		file := process.argv.entry.startFile
		parents := parentNodes(file)
		at := fixtureOuter(sel, parents)
		kv, _ := parents[at].(*ast.KeyValueExpr)
		lit, _ := parents[kv].(*ast.CompositeLit)
		if lit == nil || s != borrowedProcessFieldSite(p, parents, sel) ||
			(ctor != nil && lit != ctor) {
			return nil
		}
		owner, ctor, output[s.field] = s.owner, lit, s.role
	}
	if len(output) != 2 || !nativeBorrowedWriterFieldShape(p, owner, ctor, output) {
		return nil
	}
	var stdout, stderr bool
	for _, role := range output {
		stdout = stdout || role == borrowedProcessStdout
		stderr = stderr || role == borrowedProcessStderr
	}
	if !stdout || !stderr {
		return nil
	}
	return &preparedNativeProcessOutputFields{c, init, process, p, owner, output}
}

func nativeBorrowedWriterFieldShape(p *Package, owner *types.Named, ctor *ast.CompositeLit,
	fields map[*types.Var]borrowedProcessFileRole,
) bool {
	if p == nil || p.Info == nil || p.Type == nil || owner == nil || owner.Obj().Pkg() != p.Type || ctor == nil ||
		!types.Identical(p.Info.TypeOf(ctor), owner) {
		return false
	}
	pointer := types.NewPointer(owner)
	made := 0
	for _, file := range p.Files {
		parents := parentNodes(file)
		for n := range ast.Preorder(file) {
			switch v := n.(type) {
			case *ast.CompositeLit:
				if types.Identical(p.Info.TypeOf(v), owner) {
					if v != ctor {
						return false
					}
					made++
				}
			case *ast.Ident:
				if p.Info.Uses[v] != owner.Obj() {
					continue
				}
				outer := fixtureOuter(v, parents)
				if outer == ctor.Type && parents[outer] == ctor {
					continue
				}
				star, _ := parents[outer].(*ast.StarExpr)
				recv, _ := parents[star].(*ast.Field)
				list, _ := parents[recv].(*ast.FieldList)
				decl, _ := parents[list].(*ast.FuncDecl)
				if star == nil || star.X != outer || recv == nil || recv.Type != star || list == nil ||
					decl == nil || decl.Recv != list || !types.Identical(p.Info.TypeOf(star), pointer) {
					return false
				}
			case *ast.AssignStmt:
				for _, lhs := range v.Lhs {
					if types.Identical(p.Info.TypeOf(lhs), owner) {
						return false // do not replace the live record
					}
				}
			case *ast.SelectorExpr:
				sel := p.Info.Selections[v]
				if sel == nil {
					continue
				}
				field, _ := sel.Obj().(*types.Var)
				if fields[field] == 0 {
					continue
				}
				if sel.Kind() != types.FieldVal || len(sel.Index()) != 1 || sel.Recv() == nil ||
					!types.Identical(sel.Recv(), pointer) {
					return false
				}
				x := fixtureOuter(v, parents)
				switch use := parents[x].(type) {
				case *ast.UnaryExpr:
					if use.Op == token.AND {
						return false
					}
				case *ast.AssignStmt:
					for _, lhs := range use.Lhs {
						if lhs == x {
							return false
						}
					}
				}
			}
		}
	}
	return made == 1
}

// Read only the precise selected stream field. A peer proof must still
// bind the real receiving encoder/marshaler's actual formal and all calls;
// typed io.Writer assignability or a lone reader is not that proof.
func (q *preparedNativeProcessOutputFields) ownsOutputRead(p *Package, x ast.Expr,
	receiver *types.Var, role borrowedProcessFileRole,
) bool {
	if q == nil || p == nil || q.pkg != p || p.Info == nil || receiver == nil ||
		(role != borrowedProcessStdout && role != borrowedProcessStderr) {
		return false
	}
	v, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if v == nil || !retainedSignBinding(p.Info, v.X, receiver) {
		return false
	}
	s := p.Info.Selections[v]
	if s == nil || s.Kind() != types.FieldVal || len(s.Index()) != 1 ||
		!types.Identical(s.Recv(), types.NewPointer(q.owner)) {
		return false
	}
	f, _ := s.Obj().(*types.Var)
	return f != nil && q.fields[f] == role && p.Info.Uses[v.Sel] == f
}

func (q *preparedNativeProcessOutputFields) sameInstalled(c *Compiler, init *closedPackageInitPlan) bool {
	return q != nil && c != nil && init != nil && q.compiler == c && q.init == init &&
		c.closedPackageInit == init && !init.stockTestOnly && c.borrowedProcessIO == q.process.io &&
		c.processInput == q.process.argv.input && c.pkgs[q.pkg.ImportPath] == q.pkg
}

// Pure counterpart for the single no-fail command transaction. The
// private output field plan and the actual IO commit must carry the same
// process pointer, prepared decoder/file owner, and checked init. This
// never enables an installed Writer or a different physical stream.
func (q *preparedNativeProcessOutputFields) samePrepared(c *Compiler, init *closedPackageInitPlan,
	io *preparedNativeCommandIOCommit,
) bool {
	return q != nil && c != nil && init != nil && !init.stockTestOnly &&
		q.compiler == c && q.init == init && q.pkg != nil && c.pkgs[q.pkg.ImportPath] == q.pkg &&
		q.process != nil && q.process.argv != nil && q.process.argv.entry != nil &&
		q.process.argv.compiler == c && q.process.argv.entry.launcher == q.pkg &&
		q.process.argv.entry.exclusiveInvocation(c) && q.process.io != nil && q.process.io.hasOutput &&
		io != nil && io.init == init && io.process == q.process && io.prepare != nil &&
		io.prepare.compiler == c && io.prepare.argv == q.process.argv && io.prepare.files != nil &&
		io.decoder.matchesStartup(c, init, io.prepare.files) &&
		c.closedPackageInit == nil && c.borrowedProcessIO == nil && c.processInput == nil && c.liveLogicalInput == nil
}
