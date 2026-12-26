package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Pure source-driven renderer for the separately checked multi-field
// nullable pointer/slice owner. A rendered ticket is not a caller-graph
// admission: no global installation or runtime flags are set here.
type preparedScalarSliceOwnerRender struct{
	q *preparedScalarSliceOwnerModule
	facts *scalarSliceOwnerBodyFacts
	sig *types.Signature
	formal *types.TypeParam
	symbol string
	id int
}
func(e *preparedScalarSliceOwnerRender) fresh(prefix string)string{
	e.id++
	return fmt.Sprintf("_g_%s%d",prefix,e.id)
}
func(e *preparedScalarSliceOwnerRender) typ(t types.Type)string{
	if t==nil{return ""}
	if types.Identical(t,e.formal){return e.q.layout.rustElement}
	if scalarSliceOwnerIsSlice(t,e.formal){return "crate::go_slice::Slice<"+e.q.layout.rustElement+">"}
	if scalarSliceOwnerInt(t){return "i64"}
	if scalarSliceOwnerBool(t){return "bool"}
	if types.Default(t)==types.Typ[types.String]{return "crate::go_string::Str"}
	return ""
}
func(e *preparedScalarSliceOwnerRender) receiver()string{return "crate::go_ptr::Ptr<"+e.symbol+">"}
func(e *preparedScalarSliceOwnerRender) field(n *ast.SelectorExpr)*types.Var{
	p:=e.q.p
	pick:=p.Info.Selections[n]
	if pick==nil||pick.Kind()!=types.FieldVal||len(pick.Index())!=1||
		!types.Identical(pick.Recv(),e.sig.Recv().Type())||scalarSliceOwnerIdent(p,n.X)!=e.sig.Recv(){return nil}
	f,_:=pick.Obj().(*types.Var)
	if f==nil{return nil}
	return e.q.layout.byOrigin[f.Origin()]
}
func(e *preparedScalarSliceOwnerRender) readOnlyMethod(f *types.Func)bool{
	facts:=e.q.methods[f.Origin()]
	if facts==nil||facts.allocations!=0||facts.copies!=0||facts.panicCalls!=0||facts.diagnosticCalls!=0||
		facts.predicateCalls!=0||facts.loops!=0||facts.indexed!=0||facts.subslices!=0||len(facts.callee)!=0{return false}
	stable:=true
	ast.Inspect(facts.decl.Body,func(node ast.Node)bool{
		switch n:=node.(type){
		case *ast.AssignStmt:
			for _,x:=range n.Lhs{
				if _,ok:=ast.Unparen(x).(*ast.Ident);!ok{stable=false}
			}
		case *ast.IncDecStmt:
			if _,ok:=ast.Unparen(n.X).(*ast.Ident);!ok{stable=false}
		}
		return stable
	})
	return stable
}

// A sibling group with a real nested call is admitted by this dormant
// renderer only if all such calls are proved read-only on the exact
// same owner. Actual ordinary method callbacks and mutations are still
// evaluated once at their full-expression call site, never held in a
// field/borrow while another expression executes.
func(e *preparedScalarSliceOwnerRender) stableSiblings(xs ...ast.Expr)bool{
	if len(xs)<2{return true}
	p:=e.q.p
	valid:=true
	for _,x:=range xs{
		ast.Inspect(x,func(node ast.Node)bool{
			call,_:=node.(*ast.CallExpr)
			if call==nil{return valid}
			if id,ok:=ast.Unparen(call.Fun).(*ast.Ident);ok&&p.Info.Uses[id]==types.Universe.Lookup("len"){return true}
			sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if sel==nil{valid=false;return false}
			pick:=p.Info.Selections[sel]
			if pick==nil||scalarSliceOwnerIdent(p,sel.X)!=e.sig.Recv(){valid=false;return false}
			f,_:=pick.Obj().(*types.Func)
			valid=f!=nil&&e.readOnlyMethod(f)
			return valid
		})
		if !valid{return false}
	}
	return true
}
func(e *preparedScalarSliceOwnerRender) integerIndex(x ast.Expr)string{
	if x==nil{return "None"}
	code:=e.expr(x)
	if code==""{return ""}
	return "Some(usize::try_from("+code+").expect(\"slice index out of range\"))"
}
func(e *preparedScalarSliceOwnerRender) binary(n *ast.BinaryExpr)string{
	p:=e.q.p
	nilObj:=types.Universe.Lookup("nil")
	if n.Op==token.EQL||n.Op==token.NEQ{
		if scalarSliceOwnerIdent(p,n.X)==e.sig.Recv()&&scalarSliceOwnerIdent(p,n.Y)==nilObj||
			scalarSliceOwnerIdent(p,n.Y)==e.sig.Recv()&&scalarSliceOwnerIdent(p,n.X)==nilObj{
			if n.Op==token.NEQ{return "!_g_owner.is_nil()"}
			return "_g_owner.is_nil()"
		}
	}
	if n.Op!=token.LAND&&n.Op!=token.LOR&&!e.stableSiblings(n.X,n.Y){return ""}
	l,r:=e.expr(n.X),e.expr(n.Y)
	if l==""||r==""{return ""}
	method:=""
	switch n.Op{
	case token.ADD:method="wrapping_add"
	case token.SUB:method="wrapping_sub"
	case token.MUL:method="wrapping_mul"
	case token.QUO:method="wrapping_div"
	case token.REM:method="wrapping_rem"
	case token.SHL:
		c:=p.Info.Types[ast.Unparen(n.Y)].Value
		if c==nil||c.Kind()!=constant.Int{return ""}
		shift,ok:=constant.Int64Val(c)
		if !ok||shift<0||shift>=64{return ""}
		return fmt.Sprintf("(%s).wrapping_shl(%du32)",l,shift)
	case token.AND,token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.LAND,token.LOR:
		return "("+l+" "+n.Op.String()+" "+r+")"
	default:return ""
	}
	return "("+l+")."+method+"("+r+")"
}
func(e *preparedScalarSliceOwnerRender) expr(raw ast.Expr)string{
	if raw==nil{return ""}
	p:=e.q.p
	raw=ast.Unparen(raw)
	if tv:=p.Info.Types[raw];tv.Value!=nil{
		switch tv.Value.Kind(){
		case constant.Int:
			if !scalarSliceOwnerInt(tv.Type){return ""}
			n,ok:=constant.Int64Val(tv.Value)
			if ok{return fmt.Sprintf("%di64",n)}
		case constant.String:
			return "crate::go_string::Str::new("+rustByteLiteral(constant.StringVal(tv.Value))+")"
		case constant.Bool:return fmt.Sprint(constant.BoolVal(tv.Value))
		}
		return ""
	}
	switch x:=raw.(type){
	case *ast.Ident:
		v,_:=p.Info.Uses[x].(*types.Var)
		if v==nil||v==e.sig.Recv()||v==e.facts.param{return ""}
		if e.typ(v.Type())==""{return ""}
		if scalarSliceOwnerInt(v.Type())||scalarSliceOwnerBool(v.Type()){return name(v.Name())}
		return name(v.Name())+".clone()"
	case *ast.SelectorExpr:
		field:=e.field(x)
		if field==nil{return ""}
		t:=name(field.Name())
		if field==e.q.layout.slot{t+=".clone()"}
		return "_g_owner.with(|v| v."+t+")"
	case *ast.BinaryExpr:return e.binary(x)
	case *ast.UnaryExpr:
		v:=e.expr(x.X)
		if v==""{return ""}
		if x.Op==token.SUB{return "("+v+").wrapping_neg()"}
		if x.Op==token.NOT{return "!("+v+")"}
	case *ast.IndexExpr:
		if !e.stableSiblings(x.X,x.Index){return ""}
		base,at:=e.expr(x.X),e.expr(x.Index)
		if base==""||at==""{return ""}
		s,i:=e.fresh("buf"),e.fresh("at")
		return fmt.Sprintf("{ let %s = %s; let %s = usize::try_from(%s).expect(\"slice index out of range\"); %s.get(%s) }",s,base,i,at,s,i)
	case *ast.SliceExpr:
		var operands []ast.Expr
		for _,a:=range []ast.Expr{x.X,x.Low,x.High}{if a!=nil{operands=append(operands,a)}}
		if !e.stableSiblings(operands...){return ""}
		base,lo,hi:=e.expr(x.X),e.integerIndex(x.Low),e.integerIndex(x.High)
		if base==""||lo==""||hi==""{return ""}
		s,l,h:=e.fresh("buf"),e.fresh("low"),e.fresh("high")
		return fmt.Sprintf("{ let %s = %s; let %s = %s; let %s = %s; %s.view(%s,%s,None) }",s,base,l,lo,h,hi,s,l,h)
	case *ast.CallExpr:return e.call(x)
	}
	return ""
}

func(e *preparedScalarSliceOwnerRender) diagnostic(call *ast.CallExpr)string{
	p:=e.q.p
	if !scalarSliceOwnerDiagnostic(p,call)||!e.stableSiblings(call.Args...){return ""}
	format:=constant.StringVal(p.Info.Types[ast.Unparen(call.Args[0])].Value)
	var out strings.Builder
	out.WriteString("{ ")
	var args []string
	for _,x:=range call.Args[1:]{
		code:=e.expr(x)
		if code==""{return ""}
		local:=e.fresh("fmt")
		fmt.Fprintf(&out,"let %s = %s; ",local,code)
		args=append(args,local)
	}
	data:=e.fresh("bytes")
	fmt.Fprintf(&out,"let mut %s = Vec::<u8>::new(); ",data)
	at,arg:=0,0
	for i:=0;i<len(format);i++{
		if format[i]!='%'{continue}
		if i>at{fmt.Fprintf(&out,"%s.extend_from_slice(%s); ",data,rustByteLiteral(format[at:i]))}
		i++
		if format[i]=='%'{fmt.Fprintf(&out,"%s.push(37); ",data)}else{
			fmt.Fprintf(&out,"%s.extend_from_slice(%s.to_string().as_bytes()); ",data,args[arg])
			arg++
		}
		at=i+1
	}
	if at<len(format){fmt.Fprintf(&out,"%s.extend_from_slice(%s); ",data,rustByteLiteral(format[at:]))}
	fmt.Fprintf(&out,"crate::go_string::Str::new(&%s) }",data)
	return out.String()
}
func(e *preparedScalarSliceOwnerRender) call(n *ast.CallExpr)string{
	p:=e.q.p
	if !e.stableSiblings(n.Args...){return ""}
	switch callee:=ast.Unparen(n.Fun).(type){
	case *ast.Ident:
		obj:=p.Info.Uses[callee]
		switch obj{
		case types.Universe.Lookup("len"):
			x:=e.expr(n.Args[0]);if x!=""{return "("+x+").len()"}
		case types.Universe.Lookup("make"):
			x:=e.expr(n.Args[1]);if x!=""{return "crate::go_slice::Slice::<"+e.q.layout.rustElement+">::make(usize::try_from("+x+").expect(\"slice length out of range\"),None)"}
		case types.Universe.Lookup("copy"):
			a,b:=e.expr(n.Args[0]),e.expr(n.Args[1])
			if a!=""&&b!=""{s,t:=e.fresh("dest"),e.fresh("source");return fmt.Sprintf("{ let %s = %s; let %s = %s; %s.copy_from(%s) }",s,a,t,b,s,t)}
		case types.Universe.Lookup("panic"):
			x:=e.expr(n.Args[0]);if x!=""{return "crate::go_typed_panic::panic_builtin_str("+x+")"}
		default:
			if obj==e.facts.param&&e.facts.param!=nil{
				x:=e.expr(n.Args[0])
				if x!=""{
					value:=e.fresh("predicate_value")
					return "{ let "+value+" = "+x+"; (_g_pred.as_deref_mut().expect(\"call of nil function\"))("+value+") }"
				}
			}
		}
	case *ast.SelectorExpr:
		if scalarSliceOwnerDiagnostic(p,n){return e.diagnostic(n)}
		pick:=p.Info.Selections[callee]
		if pick==nil||scalarSliceOwnerIdent(p,callee.X)!=e.sig.Recv(){return ""}
		fn,_:=pick.Obj().(*types.Func)
		if fn==nil||e.q.methods[fn.Origin()]==nil{return ""}
		// Existing checked real method bodies are called on the same
		// cloned Go owner pointer. Never lend a RefCell borrow across
		// a method or callback invocation.
		var args []string
		for _,x:=range n.Args{v:=e.expr(x);if v==""{return ""};args=append(args,v)}
		if len(args)==0{return e.symbol+"::"+name(fn.Name())+"(_g_owner.clone())"}
		return e.symbol+"::"+name(fn.Name())+"(_g_owner.clone(), "+strings.Join(args,", ")+")"
	}
	return ""
}

type scalarSliceOwnerPlace struct{
	pre,read string
	write func(string)string
}
func(e *preparedScalarSliceOwnerRender) place(raw ast.Expr)*scalarSliceOwnerPlace{
	p:=e.q.p
	switch x:=ast.Unparen(raw).(type){
	case *ast.Ident:
		v,_:=p.Info.Uses[x].(*types.Var)
		if v==nil||v==e.sig.Recv()||v==e.facts.param||e.typ(v.Type())==""{return nil}
		local:=name(v.Name())
		return &scalarSliceOwnerPlace{read:local,write:func(value string)string{return local+" = "+value+";\n"}}
	case *ast.SelectorExpr:
		field:=e.field(x)
		if field==nil{return nil}
		f:=name(field.Name())
		read:=e.expr(x)
		return &scalarSliceOwnerPlace{read:read,write:func(value string)string{
			return "_g_owner.with_mut(|v| v."+f+" = "+value+");\n"
		}}
	case *ast.IndexExpr:
		if !e.stableSiblings(x.X,x.Index){return nil}
		base,idx:=e.expr(x.X),e.expr(x.Index)
		if base==""||idx==""{return nil}
		s,i:=e.fresh("target_buf"),e.fresh("target_index")
		return &scalarSliceOwnerPlace{pre:fmt.Sprintf("let %s = %s;\nlet %s = usize::try_from(%s).expect(\"slice index out of range\");\n",s,base,i,idx),
			read:s+".get("+i+")",write:func(value string)string{return s+".set("+i+","+value+");\n"}}
	}
	return nil
}

// This same staged lowering handles the actual two-index tuple swaps:
// both old destination headers/indexes and both RHS values are evaluated
// before either store. No borrow remains live across RHS evaluation.
func(e *preparedScalarSliceOwnerRender) assign(n *ast.AssignStmt)string{
	p:=e.q.p
	if n.Tok==token.DEFINE{
		if len(n.Lhs)!=1||len(n.Rhs)!=1{return ""}
		id,_:=n.Lhs[0].(*ast.Ident)
		v,_:=p.Info.Defs[id].(*types.Var)
		code:=e.expr(n.Rhs[0])
		if v==nil||e.typ(v.Type())==""||code==""{return ""}
		return "let mut "+name(v.Name())+": "+e.typ(v.Type())+" = "+code+";\n"
	}
	if n.Tok==token.REM_ASSIGN||n.Tok==token.SHL_ASSIGN{
		if len(n.Lhs)!=1||len(n.Rhs)!=1{return ""}
		dst:=e.place(n.Lhs[0])
		if dst==nil{return ""}
		rhs:=e.expr(n.Rhs[0])
		if rhs==""{return ""}
		tmp:=e.fresh("old")
		code:=dst.pre+"let "+tmp+" = "+dst.read+";\n"
		value:=""
		if n.Tok==token.REM_ASSIGN{value=tmp+".wrapping_rem("+rhs+")"}else{
			c:=p.Info.Types[ast.Unparen(n.Rhs[0])].Value
			if c==nil||c.Kind()!=constant.Int{return ""}
			amount,ok:=constant.Int64Val(c)
			if !ok||amount<0||amount>=64{return ""}
			value=fmt.Sprintf("%s.wrapping_shl(%du32)",tmp,amount)
		}
		return "{\n"+code+dst.write(value)+"}\n"
	}
	if n.Tok!=token.ASSIGN||len(n.Lhs)!=len(n.Rhs)||len(n.Lhs)==0||len(n.Lhs)>2{return ""}
	// For a sibling tuple, no effectful unevaluated call may move
	// across the ordered extraction/store boundary.
	if len(n.Lhs)>1&&!e.stableSiblings(append(append([]ast.Expr{},n.Lhs...),n.Rhs...)...){return ""}
	for _,target:=range n.Lhs{
		// A trapping indexed destination may not move across a
		// mutating or otherwise unproved RHS method call.
		if _,indexed:=ast.Unparen(target).(*ast.IndexExpr);indexed&&
			!e.stableSiblings(append([]ast.Expr{target},n.Rhs...)...){return ""}
	}
	var dsts []*scalarSliceOwnerPlace
	var out strings.Builder
	out.WriteString("{\n")
	for _,x:=range n.Lhs{
		d:=e.place(x)
		if d==nil{return ""}
		dsts=append(dsts,d)
		out.WriteString(d.pre)
	}
	var values []string
	for _,x:=range n.Rhs{
		code:=e.expr(x)
		if code==""{return ""}
		v:=e.fresh("rhs")
		fmt.Fprintf(&out,"let %s = %s;\n",v,code)
		values=append(values,v)
	}
	for i,d:=range dsts{out.WriteString(d.write(values[i]))}
	out.WriteString("}\n")
	return out.String()
}
func(e *preparedScalarSliceOwnerRender) sequence(stmts []ast.Stmt)(string,bool){
	var out strings.Builder
	for _,s:=range stmts{
		code,ok:=e.stmt(s)
		if !ok{return "",false}
		out.WriteString(code)
	}
	return out.String(),true
}
func(e *preparedScalarSliceOwnerRender) stmt(raw ast.Stmt)(string,bool){
	p:=e.q.p
	switch n:=raw.(type){
	case *ast.DeclStmt:
		d,_:=n.Decl.(*ast.GenDecl)
		if d==nil||d.Tok!=token.VAR||len(d.Specs)!=1{return "",false}
		v,_:=d.Specs[0].(*ast.ValueSpec)
		if v==nil||len(v.Names)!=1||len(v.Values)!=0{return "",false}
		obj,_:=p.Info.Defs[v.Names[0]].(*types.Var)
		if obj==nil||e.typ(obj.Type())==""{return "",false}
		return "let mut "+name(obj.Name())+": "+e.typ(obj.Type())+" = Default::default();\n",true
	case *ast.AssignStmt:
		s:=e.assign(n);return s,s!=""
	case *ast.IncDecStmt:
		place:=e.place(n.X)
		if place==nil{return "",false}
		method:="wrapping_add"
		if n.Tok==token.DEC{method="wrapping_sub"}
		tmp:=e.fresh("old")
		return "{\n"+place.pre+"let "+tmp+" = "+place.read+";\n"+place.write(tmp+"."+method+"(1i64)")+"}\n",true
	case *ast.IfStmt:
		if n.Init!=nil{return "",false}
		cond:=e.expr(n.Cond)
		body,ok:=e.sequence(n.Body.List)
		if cond==""||!ok{return "",false}
		code:="if "+cond+" {\n"+body+"}"
		if n.Else!=nil{
			other,ok:=e.stmt(n.Else)
			if !ok{return "",false}
			code+=" else "+other
		}
		return code+"\n",true
	case *ast.BlockStmt:
		body,ok:=e.sequence(n.List)
		return "{\n"+body+"}\n",ok
	case *ast.ForStmt:
		var out strings.Builder
		out.WriteString("{\n")
		if n.Init!=nil{init,ok:=e.stmt(n.Init);if !ok{return "",false};out.WriteString(init)}
		out.WriteString("loop {\n")
		if n.Cond!=nil{
			cond:=e.expr(n.Cond)
			if cond==""{return "",false}
			out.WriteString("if !("+cond+") { break; }\n")
		}
		body,ok:=e.sequence(n.Body.List)
		if !ok{return "",false}
		// The source loop body's lexical scope ends before its post.
		out.WriteString("{\n"+body+"}\n")
		if n.Post!=nil{post,ok:=e.stmt(n.Post);if !ok{return "",false};out.WriteString(post)}
		out.WriteString("}\n}\n")
		return out.String(),true
	case *ast.BranchStmt:
		if n.Tok==token.BREAK&&n.Label==nil{return "break;\n",true}
	case *ast.ReturnStmt:
		if len(n.Results)==0{return "return;\n",true}
		if len(n.Results)==1{x:=e.expr(n.Results[0]);return "return "+x+";\n",x!=""}
	case *ast.ExprStmt:
		code:=e.expr(n.X);return code+";\n",code!=""
	}
	return "",false
}

func(q *preparedScalarSliceOwnerModule) renderMethods(symbol string)map[*ast.FuncDecl]string{
	if q==nil||symbol==""{return nil}
	out:=map[*ast.FuncDecl]string{}
	for _,facts:=range q.methods{
		sig,tp,pred,ok:=q.ownerSignature(facts.origin)
		if !ok||pred!=facts.param{return nil}
		e:=&preparedScalarSliceOwnerRender{q:q,facts:facts,sig:sig,formal:tp,symbol:symbol}
		args:=[]string{"_g_owner: "+e.receiver()}
		for i:=0;i<sig.Params().Len();i++{
			v:=sig.Params().At(i)
			if v==pred{args=append(args,"mut _g_pred: Option<&mut dyn FnMut("+q.layout.rustElement+") -> bool>");continue}
			typ:=e.typ(v.Type())
			if typ==""{return nil}
			args=append(args,"mut "+name(v.Name())+": "+typ)
		}
		result:=""
		if sig.Results().Len()==1{
			t:=e.typ(sig.Results().At(0).Type());if t==""{return nil};result=" -> "+t
		}
		body,ok:=e.sequence(facts.decl.Body.List)
		if !ok||body==""{return nil}
		vis:="pub "
		if !facts.origin.Exported(){vis="pub(crate) "}
		out[facts.decl]="impl "+symbol+" { "+vis+"fn "+name(facts.origin.Name())+"("+strings.Join(args,", ")+")"+result+" {\n"+body+"}\n}\n"
	}
	if len(out)!=len(q.methods){return nil}
	return out
}
