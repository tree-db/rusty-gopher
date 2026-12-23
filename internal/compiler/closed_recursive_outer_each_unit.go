package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The ordinary callback root is prepared independently of its eventual
// inclusion in a multi-root suite. The caller must still prove the complete
// factory-use census across all retained roots before installing it.
type preparedRecursiveOuterEachUnit struct {
	p *Package
	file *ast.File
	root *ast.FuncDecl
	seed *preparedRecursiveOuterPairSeed
	seedUse *ast.Ident
	owner, counter, item, handle *types.Var
	initial ast.Expr
	each *types.Func
	callback *ast.FuncLit
	producer *recursiveOuterProducer
}

func recursiveOuterEachDiagnosticFormat(info *types.Info, x ast.Expr) bool {
	value := info.Types[ast.Unparen(x)].Value
	if value == nil || value.Kind() != constant.String {
		return false
	}
	text := constant.StringVal(value)
	verbs := 0
	for i:=0;i<len(text);i++ {
		if text[i]!='%' {
			continue
		}
		i++
		if i>=len(text) {
			return false
		}
		switch text[i] {
		case '%':
		case 'v','d':
			verbs++
		default:
			return false
		}
	}
	return verbs==2
}

func prepareRecursiveOuterEachUnit(p *Package, file *ast.File, root *ast.FuncDecl,
	prod *recursiveOuterProducer, roles recursiveOuterProducerRoles, seed *preparedRecursiveOuterPairSeed) *preparedRecursiveOuterEachUnit {
	if p==nil||p.Type==nil||p.Info==nil||file==nil||root==nil||root.Body==nil||
		len(root.Body.List)!=3||!looksLikeGoTest(root.Name.Name,"Test")||!testingParam(p,root,"T")||
		prod==nil||prod.layout==nil||roles.each==nil||prod.bodies[roles.each]==""||
		seed==nil||seed.function==nil||seed.function.Pkg()!=p.Type||seed.code=="" {
		return nil
	}
	foundRoot,foundSeed:=false,false
	for _,d:=range file.Decls {
		if f,ok:=d.(*ast.FuncDecl);ok {
			foundRoot=foundRoot||f==root
			foundSeed=foundSeed||p.Info.Defs[f.Name]==seed.function
		}
	}
	if !foundRoot||!foundSeed {
		return nil
	}
	rootFn,_:=p.Info.Defs[root.Name].(*types.Func)
	each,_:=p.Info.Defs[roles.each.Name].(*types.Func)
	if rootFn==nil||rootFn.Pkg()!=p.Type||rootFn.Parent()!=p.Type.Scope()||
		each==nil||each.Pkg()!=p.Type {
		return nil
	}
	if effect,known:=prod.budget[each.Origin()];!known||effect!=recursiveOuterForwardedCallback {
		return nil
	}
	handle:=rootFn.Type().(*types.Signature).Params().At(0)
	owner,initializer:=recursiveOuterDefined(p,root.Body.List[0])
	call,_:=ast.Unparen(initializer).(*ast.CallExpr)
	if owner==nil||call==nil||len(call.Args)!=0||call.Ellipsis.IsValid()||
		!types.Identical(owner.Type(),types.NewPointer(prod.layout.named))||
		!types.Identical(p.Info.TypeOf(call),owner.Type()) {
		return nil
	}
	seedID,_:=ast.Unparen(call.Fun).(*ast.Ident)
	if seedID==nil||p.Info.Uses[seedID]!=seed.function {
		return nil
	}
	counter,initial:=recursiveOuterDefined(p,root.Body.List[1])
	tv:=p.Info.Types[ast.Unparen(initial)]
	if counter==nil||counter==owner||!types.Identical(counter.Type(),types.Typ[types.Int])||
		tv.Value==nil||tv.Value.Kind()!=constant.Int||!types.Identical(types.Default(tv.Type),types.Typ[types.Int]) {
		return nil
	}
	if _,ok:=constant.Int64Val(tv.Value);!ok {
		return nil
	}
	walk:=recursiveOuterExprCall(root.Body.List[2])
	if !recursiveOuterOwnCall(p,walk,each,owner,1) {
		return nil
	}
	callback,_:=ast.Unparen(walk.Args[0]).(*ast.FuncLit)
	if callback==nil||callback.Body==nil||len(callback.Body.List)!=2 {
		return nil
	}
	sig,_:=p.Info.TypeOf(callback).(*types.Signature)
	if sig==nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=0 {
		return nil
	}
	item:=sig.Params().At(0)
	if item.Name()==""||item.Name()=="_"||!types.Identical(item.Type(),types.Typ[types.Int]) {
		return nil
	}
	condition,_:=callback.Body.List[0].(*ast.IfStmt)
	increment,_:=callback.Body.List[1].(*ast.IncDecStmt)
	if condition==nil||condition.Init!=nil||condition.Else!=nil||condition.Body==nil||len(condition.Body.List)!=1||
		increment==nil||increment.Tok!=token.INC||listIdent(p.Info,increment.X)!=counter {
		return nil
	}
	compare,_:=ast.Unparen(condition.Cond).(*ast.BinaryExpr)
	if compare==nil||compare.Op!=token.NEQ||
		listIdent(p.Info,compare.X)!=item||listIdent(p.Info,compare.Y)!=counter {
		return nil
	}
	diagnostic:=recursiveOuterExprCall(condition.Body.List[0])
	if diagnostic==nil||diagnostic.Ellipsis.IsValid()||len(diagnostic.Args)!=3||
		!recursiveOuterEachDiagnosticFormat(p.Info,diagnostic.Args[0])||
		listIdent(p.Info,diagnostic.Args[1])!=item||listIdent(p.Info,diagnostic.Args[2])!=counter {
		return nil
	}
	sel,_:=ast.Unparen(diagnostic.Fun).(*ast.SelectorExpr)
	if sel==nil||listIdent(p.Info,sel.X)!=handle||!recursiveOuterReadPairTestDiagnostic(p.Info.Selections[sel])||
		p.Info.Selections[sel].Obj().Name()!="Errorf" {
		return nil
	}
	// The callback contains exactly the proved ordinary scalar comparison,
	// current testing handle diagnostic and one live scalar increment.
	// Nothing borrows producer storage or opens another callback/arena.
	return &preparedRecursiveOuterEachUnit{p:p,file:file,root:root,seed:seed,seedUse:seedID,
		owner:owner,counter:counter,item:item,handle:handle,initial:initial,each:each,callback:callback,producer:prod}
}

// A future suite emitter may use this only after installing the same source
// ticket and the exact shared factory census. The ordinary test body emitter
// retains the real diagnostic and counter increment, rather than evaluating
// the callback or visit sequence during translation.
func (q *preparedRecursiveOuterEachUnit) render(e Emitter) string {
	if q==nil||e.c==nil||!e.test||e.p!=q.p||!e.testHandles[q.handle]||q.file==nil||
		q.root==nil||q.producer==nil||q.seed==nil||q.callback==nil {
		return ""
	}
	installed := e.c.recursiveIntExample
	if installed == nil || installed.p != q.p || installed.eachUnit != q ||
		installed.unit == nil || installed.unit.file != q.file ||
		installed.unit.seed != q.seed || installed.outer == nil || installed.outer.producer != q.producer {
		return ""
	}
	owner:=e.object(q.owner,q.owner.Name())
	counter:=e.object(q.counter,q.counter.Name())
	item:=e.object(q.item,q.item.Name())
	ns:="crate::"+packageName(q.p.ImportPath)+"::"
	return fmt.Sprintf("let %s = %s();\nlet mut %s = %s;\n{ let mut _g_each_cb = |%s: i64| {\n%s};\n%s::%s(%s.clone(), Some(&mut _g_each_cb)); }\n",
		owner,name(q.seed.function.Name()),counter,e.eval(q.initial,types.Typ[types.Int]),item,
		e.seq(q.callback.Body.List,nil),ns+q.producer.layout.symbol,name(q.each.Name()),owner)
}
