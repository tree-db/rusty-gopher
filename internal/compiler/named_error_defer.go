package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// One ordinary deferred closure can wrap the final live named error.
// Reuse the existing tagged error and formatting ABI, not a text-only
// error or an inferred general defer/recover representation.
type namedErrorDeferPlan struct {
	before, body []ast.Stmt
	cleanup      *ast.BlockStmt
	results      []*types.Var
}

func (e Emitter) planNamedErrorDefer(f *ast.FuncDecl, sig *types.Signature) *namedErrorDeferPlan {
	if !e.production() || e.genericName!="" || e.c.stdlibCallAudit!=nil || !e.c.wrappedErrorOrder ||
		f.Body==nil || sig.Recv()!=nil || sig.Variadic() || sig.TypeParams().Len()!=0 ||
		sig.Results().Len()<1 || sig.Results().Len()>2 {
		return nil
	}
	info:=e.p.Info
	results:=make([]*types.Var,sig.Results().Len())
	for i:=range results {
		v:=sig.Results().At(i)
		if v.Name()=="" || v.Name()=="_" || e.slots[v] {return nil}
		if i==len(results)-1 {
			if !goError(v.Type()) {return nil}
		} else if !namedResultDeferScalar(v.Type()) && !types.Identical(v.Type(),types.Typ[types.String]) {
			n,_:=types.Unalias(v.Type()).(*types.Named)
			if n==nil || !e.c.stockWorkerTime || e.c.pkgs["time"]!=nil || n.Obj().Pkg()==nil ||
				n.Obj().Pkg().Path()!="time" || n.Obj().Pkg().Scope().Lookup("Time")!=n.Obj() {
				return nil
			}
		}
		results[i]=v
	}
	errResult:=results[len(results)-1]
	const nilName="nil"
	isNil:=func(x ast.Expr)bool {
		id,_:=ast.Unparen(x).(*ast.Ident)
		return id!=nil && info.ObjectOf(id)==types.Universe.Lookup(nilName)
	}
	i:=-1
	var cleanup *ast.BlockStmt
	for j,stmt:=range f.Body.List {
		if d,ok:=stmt.(*ast.DeferStmt);ok {
			if cleanup!=nil {return nil}
			lit:=directVoidFunctionLiteral(d.Call)
			if lit==nil || lit.Body==nil {return nil}
			cleanup,i=lit.Body,j
		}
	}
	if cleanup==nil || i<0 || i+1==len(f.Body.List) || len(cleanup.List)!=1 {return nil}
	guard,ok:=cleanup.List[0].(*ast.IfStmt)
	if !ok || guard.Init!=nil || guard.Else!=nil || len(guard.Body.List)!=1 {return nil}
	check,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if !ok || check.Op!=token.NEQ {return nil}
	slot:=func(x ast.Expr)bool {return namedResultDeferVar(e.p,x)==errResult}
	if !(slot(check.X) && isNil(check.Y) || slot(check.Y) && isNil(check.X)) {return nil}
	assign,ok:=guard.Body.List[0].(*ast.AssignStmt)
	if !ok || assign.Tok!=token.ASSIGN || len(assign.Lhs)!=1 || !slot(assign.Lhs[0]) || len(assign.Rhs)!=1 {return nil}
	call,ok:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if !ok || e.exactWrappedErrorOp(call)!=wrapFormat || len(call.Args)<2 || !slot(call.Args[len(call.Args)-1]) {
		return nil
	}
	format:=info.Types[call.Args[0]].Value
	if format==nil || format.Kind()!=constant.String {return nil}
	mask:=constant.StringVal(format)
	k, found:=1,false
	for j:=0;j<len(mask);j++ {
		if mask[j]!='%' {continue}
		j++
		if j==len(mask) {return nil}
		if mask[j]=='%' {continue}
		if k>=len(call.Args) {return nil}
		switch mask[j] {
		case 'q','s':
			// A named string may have a Formatter or String method.
			// The existing text path here covers only stock strings.
			t:=info.TypeOf(call.Args[k])
			if !types.Identical(t,types.Typ[types.String]) && !types.Identical(t,types.Typ[types.UntypedString]) {return nil}
			if info.Types[call.Args[k]].Value==nil {
				v:=namedResultDeferVar(e.p,call.Args[k])
				known:=false
				for at:=0;at<sig.Params().Len();at++ {
					known=known || v==sig.Params().At(at)
				}
				if !known {return nil}
			}
		case 'w':
			if k!=len(call.Args)-1 || found {return nil}
			found=true
		default:
			return nil
		}
		k++
	}
	if !found || k!=len(call.Args) {return nil}
	// In the ordinary function prefix the defer has not registered yet.
	// No alternate control entry or return may skip this exact edge.
	before:=f.Body.List[:i]
	for _,stmt:=range before {
		switch stmt.(type) {
		case *ast.AssignStmt, *ast.DeclStmt:
		default:
			return nil
		}
	}
	body:=f.Body.List[i+1:]
	valid:=true
	for j,stmt:=range f.Body.List {
		if j==i {continue}
		ast.Inspect(stmt,func(node ast.Node)bool {
			switch n:=node.(type) {
			case *ast.FuncLit,*ast.DeferStmt,*ast.GoStmt,*ast.SelectStmt:
				valid=false
			case *ast.UnaryExpr:
				if n.Op==token.AND {
					v:=namedResultDeferVar(e.p,n.X)
					for _,result:=range results {
						if v==result {valid=false}
					}
				}
			}
			return valid
		})
		if !valid {return nil}
	}
	return &namedErrorDeferPlan{before:before,body:body,cleanup:cleanup,results:results}
}

func (e Emitter) emitNamedErrorDeferReturn(n *ast.ReturnStmt) string {
	p:=e.namedErrorDefer
	if len(n.Results)==0 {
		return "return;\n"
	}
	var out strings.Builder
	out.WriteString("{\n")
	if len(p.results)==1 {
		if len(n.Results)!=1 {e.reject(n,"named error cleanup requires the ordinary return arity")}
		fmt.Fprintf(&out,"let _rg_defer_result_0 = %s;\n",e.eval(n.Results[0],p.results[0].Type()))
	} else {
		out.WriteString("let (_rg_defer_result_0, _rg_defer_result_1) = "+
			e.tupleValues(n.Results,[]types.Type{p.results[0].Type(),p.results[1].Type()},n)+";\n")
	}
	for i,result:=range p.results {
		fmt.Fprintf(&out,"%s = _rg_defer_result_%d;\n",e.object(result,result.Name()),i)
	}
	out.WriteString("return;\n}\n")
	return out.String()
}

func (e Emitter) emitNamedErrorDefer(f *ast.FuncDecl, p *namedErrorDeferPlan, ret types.Type) string {
	var out strings.Builder
	prefix:=e
	prefix.namedErrorDefer=nil
	out.WriteString(prefix.seq(p.before,ret))
	body,decl:=*f.Body,*f
	body.List,decl.Body=p.body,&body
	child:=e
	child.localSwitchRestart=planLocalSwitchRestart(e.p.Info,&decl)
	child.forwardLocalLabels=planForwardLocalLabels(e.p.Info,&decl)
	out.WriteString("let _rg_deferred_outcome = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {\n")
	out.WriteString(child.seq(p.body,ret))
	out.WriteString("}));\n{\n")
	out.WriteString(prefix.seq(p.cleanup.List,nil))
	out.WriteString("}\nif let Err(_rg_deferred_payload) = _rg_deferred_outcome {\n")
	out.WriteString("std::panic::resume_unwind(_rg_deferred_payload);\n}\nreturn "+e.naked+";\n")
	return out.String()
}
