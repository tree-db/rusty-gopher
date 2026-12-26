package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The actual Add/Getpath callbacks are the remaining two core comma-ok
// error-result observers outside the three already prepared VM arms.
// Keep each original producer call, same Any variable, and original
// success continuation. An Error result is not its formatted string.
type nativeCoreLocalErrorTransfer struct {
	decl *ast.FuncDecl
	call *ast.CallExpr
	producer *types.Func
	value, caught *types.Var
	store *ast.AssignStmt
	guard *ast.IfStmt
	assert *ast.TypeAssertExpr
	failure *ast.ReturnStmt
	wrap *ordinaryLocalErrorSite
}

func nativeCoreErrorTransferParents(root ast.Node) map[ast.Node]ast.Node {
	parents:=map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(root,func(node ast.Node)bool {
		if node==nil {
			stack=stack[:len(stack)-1]
			return true
		}
		if len(stack)>0 {
			parents[node]=stack[len(stack)-1]
		}
		stack=append(stack,node)
		return true
	})
	return parents
}

func nativeCoreErrorTransferParent(parents map[ast.Node]ast.Node, node ast.Node) ast.Node {
	for n:=parents[node]; n!=nil; n=parents[n] {
		if _,parens:=n.(*ast.ParenExpr); !parens {
			return n
		}
	}
	return nil
}

func prepareNativeCoreLocalErrorTransfer(domain *nativeCoreErrorDomainSource,
	decl *ast.FuncDecl, producer *types.Func, assertion *ast.TypeAssertExpr,
	wrapped bool) *nativeCoreLocalErrorTransfer {
	if domain == nil || domain.records == nil || domain.p == nil || domain.p.Info == nil || decl == nil ||
		decl.Body == nil || producer == nil || assertion == nil || assertion.Type == nil {
		return nil
	}
	p, info := domain.p, domain.p.Info
	a := types.Universe.Lookup("any").Type()
	if nativeVMTryFunc(p,producer,[]types.Type{a,a,a},[]types.Type{a}) == nil ||
		!goError(info.TypeOf(assertion.Type)) {
		return nil
	}
	parents:=nativeCoreErrorTransferParents(decl.Body)
	match,_:=nativeCoreErrorTransferParent(parents,assertion).(*ast.AssignStmt)
	if match==nil || match.Tok!=token.DEFINE || len(match.Lhs)!=2 ||
		len(match.Rhs)!=1 || ast.Unparen(match.Rhs[0])!=assertion {
		return nil
	}
	guard,_:=nativeCoreErrorTransferParent(parents,match).(*ast.IfStmt)
	if guard==nil || guard.Init!=match || guard.Else!=nil ||
		guard.Body==nil || len(guard.Body.List)!=1 {
		return nil
	}
	got,okvar:=ordinaryKeysDefined(info,match.Lhs[0]),ordinaryKeysDefined(info,match.Lhs[1])
	value:=ordinaryIteratorVariable(info,assertion.X)
	tup,_:=info.TypeOf(assertion).(*types.Tuple)
	if got==nil || okvar==nil || value==nil || !goError(got.Type()) ||
		!exactRecursiveEmptyInterface(value.Type()) || !types.Identical(okvar.Type(),types.Typ[types.Bool]) ||
		ordinaryIteratorVariable(info,guard.Cond)!=okvar ||
		tup==nil || tup.Len()!=2 || !goError(tup.At(0).Type()) ||
		!types.Identical(tup.At(1).Type(),types.Typ[types.Bool]) {
		return nil
	}
	var statements []ast.Stmt
	switch parent:=nativeCoreErrorTransferParent(parents,guard).(type) {
	case *ast.BlockStmt:
		if wrapped {
			return nil // getpath's real case arm is not a distinct block
		}
		statements=parent.List
	case *ast.CaseClause:
		if !wrapped {
			return nil
		}
		statements=parent.Body
	default:
		return nil
	}
	var store *ast.AssignStmt
	for j,s:=range statements {
		if s==guard && j>0 {
			store,_=statements[j-1].(*ast.AssignStmt)
		}
	}
	if store==nil || store.Tok!=token.ASSIGN || len(store.Lhs)!=1 || len(store.Rhs)!=1 ||
		ordinaryIteratorVariable(info,store.Lhs[0])!=value {
		return nil
	}
	call,_:=ast.Unparen(store.Rhs[0]).(*ast.CallExpr)
	if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=3 ||
		!info.Types[ast.Unparen(call.Args[0])].IsNil() ||
		ordinaryIteratorVariable(info,call.Args[1])!=value {
		return nil
	}
	fn,_:=ast.Unparen(call.Fun).(*ast.Ident)
	if fn==nil || info.Uses[fn]!=producer || !types.Identical(info.TypeOf(call),a) {
		return nil
	}
	failure,_:=guard.Body.List[0].(*ast.ReturnStmt)
	if failure==nil || len(failure.Results)!=1 {
		return nil
	}
	q:=&nativeCoreLocalErrorTransfer{decl:decl,call:call,producer:producer,value:value,
		caught:got,store:store,guard:guard,assert:assertion,failure:failure}
	if !wrapped {
		if ordinaryIteratorVariable(info,failure.Results[0])!=got {
			return nil
		}
		return q
	}
	// The original getpath failure wraps the exact raw asserted error as
	// the fourth field of its actual func1WrapError, not a new string or
	// the pre-guard Any. Keep the existing nominal pointer birth owner.
	addr,_:=ast.Unparen(failure.Results[0]).(*ast.UnaryExpr)
	site:=domain.records.sites[addr]
	want:=nativeCoreErrorScopeNamed(p,"func1WrapError")
	if site==nil || site.owner==nil || site.owner.named!=want ||
		site.ret!=failure || !domain.records.ownsReturn(p,failure,addr,site.owner.method,want) ||
		site.value==nil || len(site.value.Elts)!=4 ||
		site.owner.layout==nil || site.owner.layout.NumFields()!=4 || !goError(site.owner.layout.Field(3).Type()) ||
		ordinaryIteratorVariable(info,site.value.Elts[3])!=got {
		return nil
	}
	spelling,yes:=nativeVMTryConstString(p,site.value.Elts[0])
	if !yes || spelling!="getpath" {
		return nil
	}
	q.wrap=site
	return q
}

type nativeCoreErrorTransferSources struct {
	domain *nativeCoreErrorDomainSource
	cells *nativeVMCellEmitBundle
	live *nativeVMLiveIter
	local map[*ast.TypeAssertExpr]*nativeCoreLocalErrorTransfer
	core map[*ast.TypeAssertExpr]bool
	cli map[*ast.TypeAssertExpr]*ast.FuncDecl
}

// Count the actual built-in error assertions in the same core and CLI
// AST. This census does not grant other type assertions, including Halt
// or Break, other interface method sets, typed nils or unknown producers.
func prepareNativeCoreErrorTransferSources(domain *nativeCoreErrorDomainSource,
	cells *nativeVMCellEmitBundle, live *nativeVMLiveIter) *nativeCoreErrorTransferSources {
	if domain==nil || domain.mixed==nil || domain.index==nil || domain.index.index==nil ||
		cells==nil || cells.stack==nil || cells.calls==nil || cells.index==nil ||
		cells.index.index!=domain.index.index || cells.index.index.calls!=cells.calls ||
		cells.br==nil || cells.br.source!=domain.mixed.breakRole ||
		cells.stack.forks==nil || cells.stack.forks.values==nil ||
		live==nil || live.address==nil || live.address.words==nil || live.address.storage!=cells.stack.forks.values.storage ||
		live.err!=cells.calls.err {
		return nil
	}
	p,cli:=domain.p,domain.mixed.cli
	if p==nil || cli==nil || p==cli || p.Info==nil || cli.Info==nil || live.address.words.pkg!=p {
		return nil
	}
	q:=&nativeCoreErrorTransferSources{domain:domain,cells:cells,live:live,
		local:map[*ast.TypeAssertExpr]*nativeCoreLocalErrorTransfer{},
		core:map[*ast.TypeAssertExpr]bool{},cli:map[*ast.TypeAssertExpr]*ast.FuncDecl{}}
	vm:=map[*ast.TypeAssertExpr]bool{}
	for _,assert:=range []*ast.TypeAssertExpr{cells.calls.cast,cells.index.index.errorCast,live.assert} {
		if assert==nil || assert.Type==nil || !goError(p.Info.TypeOf(assert.Type)) || vm[assert] {
			return nil
		}
		vm[assert]=true
	}
	a:=types.Universe.Lookup("any").Type()
	add:=nativeVMTryFunc(p,nativeCoreErrorScopeFunc(p,"funcAdd"),[]types.Type{a},[]types.Type{a})
	get:=nativeVMTryFunc(p,nativeCoreErrorScopeFunc(p,"funcGetpath"),[]types.Type{a,a},[]types.Type{a})
	addProducer:=nativeCoreErrorScopeFunc(p,"funcOpAdd")
	indexProducer:=nativeCoreErrorScopeFunc(p,"funcIndex2")
	indexSite:=cells.index.index.index
	if add==nil || get==nil || addProducer==nil || indexProducer==nil || indexSite==nil {
		return nil
	}
	id,_:=ast.Unparen(indexSite.Fun).(*ast.Ident)
	if id==nil || p.Info.Uses[id]!=indexProducer {
		return nil
	}
	seen:=map[*ast.FuncDecl]bool{}
	for _,pkg:=range []*Package{p,cli} {
		for _,file:=range pkg.Files {
			parents:=nativeCoreErrorTransferParents(file)
			for node:=range ast.Preorder(file) {
				assert,_:=node.(*ast.TypeAssertExpr)
				if assert==nil || assert.Type==nil || !goError(pkg.Info.TypeOf(assert.Type)) {
					continue
				}
				// The actual helper allows no unowned closure observer.
				d:=ordinaryIteratorEnclosingDecl(parents,assert)
				if d==nil {
					return nil
				}
				if pkg==cli {
					if q.cli[assert]!=nil {
						return nil
					}
					q.cli[assert]=d
					continue
				}
				if q.core[assert] {
					return nil
				}
				q.core[assert]=true
				if vm[assert] {
					if d!=domain.mixed.execute {
						return nil
					}
					delete(vm,assert)
					continue
				}
				if d!=add && d!=get || seen[d] {
					return nil
				}
				producer:=addProducer
				if d==get {
					producer=indexProducer
				}
				row:=prepareNativeCoreLocalErrorTransfer(domain,d,producer,assert,d==get)
				if row==nil {
					return nil
				}
				q.local[assert],seen[d]=row,true
			}
		}
	}
	if len(vm)!=0 || !seen[add] || !seen[get] || len(q.cli)==0 {
		return nil
	}
	return q
}

// The final data owner must independently prove the actual operator and
// index result family, including raw error tags, and the separate CLI
// iterator family. The Slurp guarded EOF-store path is intentionally
// passed to its existing private body owner; it is NOT silently treated
// as the simpler direct iterator assertion shape. No generic Error
// variant or source-only method set authorizes emission here.
func (q *nativeCoreErrorTransferSources) allReceipts(
	local func(*Package,*ast.CallExpr,*types.Func,*ast.TypeAssertExpr,*ordinaryLocalErrorSite)bool,
	cli func(*Package,*ast.FuncDecl,*ast.TypeAssertExpr)bool) bool {
	if q==nil || q.domain==nil || q.domain.mixed==nil || q.domain.p==nil ||
		q.domain.mixed.cli==nil || len(q.local)!=2 || len(q.core)!=5 || len(q.cli)==0 ||
		local==nil || cli==nil {
		return false
	}
	coreCount,cliCount:=0,0
	for _,file:=range q.domain.p.Files {
		for node:=range ast.Preorder(file) {
			assert,_:=node.(*ast.TypeAssertExpr)
			if row:=q.local[assert]; row!=nil {
				if !local(q.domain.p,row.call,row.producer,assert,row.wrap) {
					return false
				}
				coreCount++
			}
		}
	}
	// Stable source order, including the same two special Slurp sites,
	// independent of map iteration order and native role registration.
	for _,file:=range q.domain.mixed.cli.Files {
		for node:=range ast.Preorder(file) {
			a,_:=node.(*ast.TypeAssertExpr)
			if d:=q.cli[a]; d!=nil {
				if !cli(q.domain.mixed.cli,d,a) {
					return false
				}
				cliCount++
			}
		}
	}
	return coreCount==len(q.local) && cliCount==len(q.cli)
}
