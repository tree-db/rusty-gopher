package compiler

import (
	"go/ast"
	"go/types"
)

// Additional process roles in one physical CLI os binding. This includes
// no contract for any other os import or ambient mutation. The startup
// transaction must pair the environment offer with its complete retained
// consumer and require the authentic Go/File error providers before commit.
type preparedNativeCLIProcessAux struct {
	pkg      *Package
	binding  *sealedProcessOSBinding
	env      *preparedProcessEnvironValue
	observer *preparedProcessEnvironObserver
	getenv   map[*ast.CallExpr]bool
	read     map[*ast.AssignStmt]*preparedTextFileRead
	cast     map[*ast.CallExpr]*preparedTextFileRead
}

func (c *Compiler) prepareNativeCLIProcessAux(args *preparedBorrowedProcessArgv,
	option *ordinaryRetainedEnvOption) *preparedNativeCLIProcessAux {
	if c == nil || args == nil || args.owner == nil || args.compiler != c || !args.pinned ||
		args.entry == nil || args.entry.launcher != args.owner.p || !args.entry.exclusiveInvocation(c) ||
		c.processInput != nil || c.closedPackageInit != nil || c.borrowedProcessIO != nil ||
		!pinnedProcessReadFileSources(c.heapGoRoot) {
		return nil
	}
	observation := prepareProcessEnvironObserver(option)
	if observation == nil || c.pkgs[option.pkg.ImportPath] != option.pkg ||
		c.pkgs["strings"] != nil {
		return nil
	}
	p := args.owner.p
	var found *preparedNativeCLIProcessAux
	for _, file := range p.Files {
		for _, spec := range file.Imports {
			environment := c.prepareProcessEnvironValue(p, file, spec, option.constructor)
			if environment == nil {
				continue
			}
			if found != nil {
				return nil
			}
			read := collectPreparedTextFileReads(p, file, spec)
			if len(read) == 0 {
				return nil
			}
			q := &preparedNativeCLIProcessAux{pkg: p, env: environment, observer: observation, getenv: map[*ast.CallExpr]bool{},
				read: map[*ast.AssignStmt]*preparedTextFileRead{}, cast: map[*ast.CallExpr]*preparedTextFileRead{}}
			claims := []processOSClaim{{selector: environment.selector, role: processOSEnviron}}
			for sel, site := range read {
				if site == nil || q.read[site.binding] != nil {
					return nil
				}
				q.read[site.binding] = site
				claims = append(claims, processOSClaim{selector: sel, role: processOSReadFile})
				for cast := range site.text {
					if q.cast[cast] != nil {
						return nil
					}
					q.cast[cast] = site
				}
			}
			for node := range ast.Preorder(file) {
				call, _ := node.(*ast.CallExpr)
				if call == nil {
					continue
				}
				sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if sel == nil || p.Info.Uses[nativeInputIdent(sel.X)] != environment.binding ||
					!args.owner.argvEnvCall(call, sel, environment.binding) {
					continue
				}
				q.getenv[call] = true
				claims = append(claims, processOSClaim{selector: sel, role: processOSGetenv})
			}
			q.binding = c.sealProcessOSBinding(p, file, spec, claims)
			if q.binding == nil {
				return nil
			}
			found = q
		}
	}
	return found
}

// The prospective init plan may accept only the claim's exact selected
// physical import and typed environment observer. The effect of every other
// os binding is handled by a different sealed owner.
func (q *preparedNativeCLIProcessAux) ownsImport(p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	return q != nil && q.pkg == p && q.env != nil && q.env.file == file && q.env.spec == spec &&
		q.binding != nil && q.binding.spec == spec && q.observer != nil &&
		q.observer.option != nil && q.observer.option.constructor == q.env.target
}

// Called once, with this exact binding and the corresponding retained
// consumer already approved by the atomic closed command transaction.
func (p *processInputPlan) commitNativeCLIProcessAux(q *preparedNativeCLIProcessAux) {
	if p.getenv == nil {
		p.getenv = map[*ast.CallExpr]bool{}
	}
	for call := range q.getenv {
		p.getenv[call] = true
	}
	p.environ = map[*ast.SelectorExpr]*preparedProcessEnvironValue{q.env.selector: q.env}
	p.readFileText, p.readFileCasts = q.read, q.cast
	p.imports[q.binding.spec] = true
}

func (e Emitter) emitNativeCLIFileBinding(n *ast.AssignStmt) string {
	if e.c == nil || e.c.processInput == nil || !e.production() || e.genericName != "" {
		return ""
	}
	p := e.c.processInput
	if q := p.readFileText[n]; q != nil && q.contents.Pkg() == e.p.Type {
		return e.renderPreparedTextRead(q)
	}
	return e.preparedNativeOpenDecl(p.nativeFiles, n)
}

func (e Emitter) emitNativeCLIFileClose(n *ast.IfStmt) string {
	if e.c == nil || e.c.processInput == nil {
		return ""
	}
	return e.preparedNativeCommandDiscardClose(e.c.processInput.discardCloses, n)
}
