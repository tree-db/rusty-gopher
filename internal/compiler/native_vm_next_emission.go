package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
)

// Source preparation has no installed compiler mutation. Each original
// call (including the actual context and callback effects) must have its
// genuine provider. The unwind receipt covers implicit Go panics, the
// original deferred field store's no-reentry/no-borrow condition, and
// the selected panic transport; a terminal exit that skips the defer is
// not sufficient.
type nativeVMNextEmitSource struct {
	source *nativeVMNextSource
	mixed *nativeVMTryErrorEmitSource
	c *Compiler
	init *closedPackageInitPlan
}

func prepareNativeVMNextEmitSource(c *Compiler,init *closedPackageInitPlan,
	source *nativeVMNextSource,mixed *nativeVMTryErrorEmitSource,
	ownsEffect func(*Package,*ast.FuncDecl,nativeVMNextEffectSite)bool,
	ownsContext func(*Package,*ast.CallExpr,*ast.CallExpr,*types.Func)bool,
	ownsUnwind func(*Package,*ast.FuncDecl,*ast.DeferStmt,*types.Var,*types.Var,[]nativeVMNextEffectSite)bool,
) *nativeVMNextEmitSource {
	if c==nil || init==nil || source==nil || source.p==nil || source.decl==nil ||
		mixed==nil || mixed.family==nil || mixed.family.source!=source.mixed ||
		mixed.cells!=source.cells || mixed.c!=c || mixed.init!=init ||
		ownsEffect==nil || ownsContext==nil || ownsUnwind==nil {
		return nil
	}
	for _,site:=range source.effects {
		if site.call==nil || !ownsEffect(source.p,source.decl,site) {
			return nil
		}
	}
	if !ownsContext(source.p,source.contextDone,source.contextErr,source.contextErrMethod) ||
		!ownsUnwind(source.p,source.decl,source.cleanup,source.recv,source.pc,
			append([]nativeVMNextEffectSite(nil),source.effects...)) {
		return nil
	}
	return &nativeVMNextEmitSource{source,mixed,c,init}
}

type nativeVMNextEmission struct {
	source *nativeVMNextSource
	mixed *nativeVMTryErrorEmission
	c *Compiler
	init *closedPackageInitPlan
}

func (q *nativeVMNextEmitSource) afterStartup(mixed *nativeVMTryErrorEmission) *nativeVMNextEmission {
	if q==nil || q.source==nil || q.mixed==nil || q.c==nil || q.init==nil ||
		mixed==nil || mixed.source!=q.source.mixed || mixed.family!=q.mixed.family ||
		mixed.cells!=q.source.cells || mixed.c!=q.c || mixed.init!=q.init ||
		q.c.closedPackageInit!=q.init || !mixed.active(Emitter{c:q.c,p:q.source.p}) {
		return nil
	}
	return &nativeVMNextEmission{q.source,mixed,q.c,q.init}
}

func (q *nativeVMNextEmission) active(e Emitter) bool {
	return q!=nil && q.source!=nil && q.mixed!=nil && q.c==e.c && e.c!=nil &&
		e.c.closedPackageInit==q.init && e.p==q.source.p && q.mixed.active(e)
}

func (q *nativeVMNextEmission) ownsFunction(e Emitter,f *types.Func,d *ast.FuncDecl) bool {
	return q.active(e) && d!=nil && f==q.source.method && d==q.source.decl &&
		e.p.Info.Defs[d.Name]==f
}

func (q *nativeVMNextEmission) labels() (string,string) {
	n:=q.source.loop.Pos()
	return fmt.Sprintf("'_rg_vm_restart_%d",n),fmt.Sprintf("'_rg_vm_for_%d",n)
}

// The two original error packet returns must preserve interface
// nilness and the same nominal error object. The actual context
// provider owns the original Err call; no new context or cancellation
// behavior is fabricated here.
func (q *nativeVMNextEmission) errorPacket(e Emitter,r *ast.ReturnStmt) string {
	if !q.active(e) || r==nil || r!=q.source.tailReturn && r!=q.source.contextReturn {
		return ""
	}
	e.c.usesOrdinaryIteratorErrors=true
	code:=e.eval(r.Results[0],types.Universe.Lookup("error").Type())
	return "return (match "+code+" { Some(_g_next_error) => "+ordinaryAnyRustType+
		"::Error(_g_next_error), None => "+ordinaryAnyRustType+"::Nil }, true);\n"
}

func (q *nativeVMNextEmission) ownsStatement(e Emitter,site ast.Stmt) bool {
	if !q.active(e) || site==nil {
		return false
	}
	if site==q.source.tailReturn || site==q.source.contextReturn {
		return true
	}
	b,_:=site.(*ast.BranchStmt)
	return b!=nil && q.source.branches[b]!=0
}

func (q *nativeVMNextEmission) stmt(e Emitter,site ast.Stmt,ret types.Type) string {
	if !q.ownsStatement(e,site) {
		return ""
	}
	if r,yes:=site.(*ast.ReturnStmt);yes {
		return q.errorPacket(e,r)
	}
	branch,_:=site.(*ast.BranchStmt)
	restart,loop:=q.labels()
	switch q.source.branches[branch] {
	case vmNextRestart:
		return "continue "+restart+";\n"
	case vmNextBreak:
		return "break "+loop+";\n"
	case vmNextContinue:
		// In Go a continue targeting this for first executes its exact
		// post. Goto does not. This post is not replicated for ordinary
		// fallthrough or nested loops.
		post:=e.stmt(q.source.loop.Post,ret)
		if post=="" {
			return ""
		}
		return post+"continue "+loop+";\n"
	}
	return ""
}

// Real function body replacement keeps the prefix before registration.
// The catch boundary retains the live ordinary pc local (no Rc slot or
// stale snapshot). Normal results and an actual unwind both run the
// same cleanup once after nested cleanup, and unwind resumes the
// identical panic payload; no unconditional panic-to-success shortcut.
func (q *nativeVMNextEmission) body(e Emitter,f *types.Func,d *ast.FuncDecl) string {
	if !q.ownsFunction(e,f,d) {
		return ""
	}
	s:=q.source
	if e.slots[s.pc] || e.slots[s.recv] || e.slots[s.backtrack] || e.ptrElem(s.recv.Type())==nil {
		return ""
	}
	e.c.usesPtr=true
	ret:=f.Type().(*types.Signature).Results()
	prefix:=e.seq(s.prefix,ret)
	restart,loop:=q.labels()
	cond:=e.evalReadableCondition(s.loop.Cond)
	body:=e.seq(s.loop.Body.List,ret)
	post:=e.stmt(s.loop.Post,ret)
	tail:=e.seq(s.tail,ret)
	if prefix=="" || cond=="" || body=="" || post=="" || tail=="" {
		return ""
	}
	pc,recv:=e.object(s.pc,s.pc.Name()),e.object(s.recv,s.recv.Name())
	return prefix+"let _g_vm_next_result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| -> ("+
		ordinaryAnyRustType+", bool) {\n"+
		restart+": loop {\n"+loop+": while "+cond+" {\n"+body+post+"}\n"+tail+"}\n}));\n"+
		// Both RHS values are real original scalars; no live borrow
		// across the execution or any arbitrary error formatter.
		recv+".with_mut(|r| { r."+name(s.pcField.Name())+" = "+pc+
		"; r."+name(s.backtrackField.Name())+" = true; });\n"+
		"match _g_vm_next_result { Ok(v) => v, Err(p) => std::panic::resume_unwind(p) }"
}
