package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Prepared multi-field generic slice owner. This is nominal layout and
// complete typed source census only; no admission, Rust method body, or
// runtime installation follows from discovering it. A later renderer must
// lower the real source operations with mutable pointer/header semantics.
type preparedScalarSliceOwnerLayout struct {
	origin, named *types.Named
	slot *types.Var
	ints map[*types.Var]bool
	byOrigin map[*types.Var]*types.Var
	element types.Type
	rustElement string
}

func checkedPreparedScalarSliceOwner(t types.Type) *preparedScalarSliceOwnerLayout {
	n,_:=t.(*types.Named)
	if n==nil||n.Origin()==n||n.TypeArgs().Len()!=1||n.Obj().Pkg()==nil{return nil}
	element:=n.TypeArgs().At(0)
	rustElement:=""
	switch {
	case types.Identical(element,types.Typ[types.Int]):rustElement="i64"
	case types.Identical(element,types.Typ[types.String]):rustElement="crate::go_string::Str"
	case types.Identical(element,types.Typ[types.Int32]):rustElement="i32"
	default:return nil
	}
	o:=n.Origin()
	if o.Obj().Pkg()!=n.Obj().Pkg()||o.Obj().Parent()!=o.Obj().Pkg().Scope()||
		o.Obj().IsAlias()||!o.Obj().Exported()||o.TypeParams().Len()!=1||!unconstrainedParam(o.TypeParams().At(0))||
		o.NumMethods()==0||n.NumMethods()!=o.NumMethods(){return nil}
	formal:=o.TypeParams().At(0)
	template,_:=o.Underlying().(*types.Struct)
	actual,_:=n.Underlying().(*types.Struct)
	if template==nil||actual==nil||template.NumFields()!=actual.NumFields()||
		template.NumFields()<2||template.NumFields()>9{return nil}
	q:=&preparedScalarSliceOwnerLayout{origin:o,named:n,element:element,rustElement:rustElement,
		ints:map[*types.Var]bool{},byOrigin:map[*types.Var]*types.Var{}}
	for i:=0;i<template.NumFields();i++{
		before,after:=template.Field(i),actual.Field(i)
		if before.Embedded()||before.Exported()||before.Name()=="_"||template.Tag(i)!=""||
			after.Origin()!=before.Origin()||after.Pkg()!=o.Obj().Pkg()||actual.Tag(i)!=""{return nil}
		if s,ok:=before.Type().(*types.Slice);ok&&types.Identical(s.Elem(),formal){
			v,_:=after.Type().(*types.Slice)
			if q.slot!=nil||v==nil||!types.Identical(v.Elem(),element){return nil}
			q.slot=after
		}else if before.Type()==types.Typ[types.Int]&&after.Type()==types.Typ[types.Int]{
			q.ints[after]=true
		}else{return nil}
		q.byOrigin[before.Origin()]=after
	}
	if q.slot==nil||len(q.ints)==0{return nil}
	return q
}

func(q *preparedScalarSliceOwnerLayout) rustDecl(symbol string)string{
	if q==nil||symbol==""{return ""}
	var out strings.Builder
	fmt.Fprintf(&out,"#[derive(Clone, Debug, Default)]\npub struct %s {\n",symbol)
	st:=q.named.Underlying().(*types.Struct)
	for i:=0;i<st.NumFields();i++{
		f:=st.Field(i)
		typ:="i64"
		if f==q.slot{typ="crate::go_slice::Slice<"+q.rustElement+">"}
		if f!=q.slot&&!q.ints[f]{return ""}
		fmt.Fprintf(&out,"pub(crate) %s: %s,\n",name(f.Name()),typ)
	}
	out.WriteString("}\n")
	return out.String()
}

type scalarSliceOwnerBodyFacts struct{
	decl *ast.FuncDecl
	origin *types.Func
	callee map[*types.Func]bool
	param *types.Var
	loops, indexed, subslices, swaps, copies, allocations, nilComparisons, predicateCalls, panicCalls, diagnosticCalls int
}
type preparedScalarSliceOwnerModule struct{
	p *Package
	layout *preparedScalarSliceOwnerLayout
	decl *ast.TypeSpec
	methods map[*types.Func]*scalarSliceOwnerBodyFacts
	constants map[*types.Const]bool
}

func scalarSliceOwnerInt(t types.Type)bool{return types.Default(t)==types.Typ[types.Int]}
func scalarSliceOwnerBool(t types.Type)bool{return types.Default(t)==types.Typ[types.Bool]}
func scalarSliceOwnerIdent(p *Package,x ast.Expr)types.Object{
	id,_:=ast.Unparen(x).(*ast.Ident)
	if id==nil{return nil}
	return p.Info.ObjectOf(id)
}
func scalarSliceOwnerIsSlice(t types.Type,formal *types.TypeParam)bool{
	s,_:=t.(*types.Slice)
	return s!=nil&&types.Identical(s.Elem(),formal)
}
func(q *preparedScalarSliceOwnerModule) ownerSignature(f *types.Func)(*types.Signature,*types.TypeParam,*types.Var,bool){
	if f==nil||f.Pkg()!=q.p.Type{return nil,nil,nil,false}
	sig,_:=f.Type().(*types.Signature)
	if sig==nil||sig.Variadic()||sig.Recv()==nil||sig.RecvTypeParams().Len()!=1||
		sig.TypeParams().Len()!=0||sig.Recv().Name()=="_"||sig.Recv().Name()==""{return nil,nil,nil,false}
	tp:=sig.RecvTypeParams().At(0)
	ptr,_:=sig.Recv().Type().(*types.Pointer)
	if ptr==nil||!unconstrainedParam(tp)||!recursiveScalarTemplateNamed(ptr.Elem(),q.layout.origin,tp){
		return nil,nil,nil,false
	}
	var pred *types.Var
	for i:=0;i<sig.Params().Len();i++{
		v:=sig.Params().At(i)
		if v.Name()=="_"||v.Name()==""{return nil,nil,nil,false}
		if v.Type()==types.Typ[types.Int]||types.Identical(v.Type(),tp){continue}
		callback,_:=v.Type().(*types.Signature)
		if callback==nil||pred!=nil||callback.Variadic()||callback.Recv()!=nil||
			callback.TypeParams().Len()!=0||callback.Params().Len()!=1||callback.Results().Len()!=1||
			!types.Identical(callback.Params().At(0).Type(),tp)||callback.Results().At(0).Type()!=types.Typ[types.Bool]{
			return nil,nil,nil,false
		}
		pred=v
	}
	if sig.Params().Len()>3||sig.Results().Len()>1{return nil,nil,nil,false}
	for i:=0;i<sig.Results().Len();i++{
		r:=sig.Results().At(i)
		if r.Name()!=""||r.Type()!=types.Typ[types.Int]&&!types.Identical(r.Type(),tp){return nil,nil,nil,false}
	}
	return sig,tp,pred,true
}

// Exact canonical fmt.Sprintf string-producing call with a checked
// constant integer format, not arbitrary formatting or a side-effect
// waiver for its surrounding panic or receiver operand.
func scalarSliceOwnerDiagnostic(p *Package,call *ast.CallExpr)bool{
	sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel==nil||p.Info.Selections[sel]!=nil||len(call.Args)<2||len(call.Args)>5||call.Ellipsis.IsValid(){return false}
	id,_:=ast.Unparen(sel.X).(*ast.Ident)
	pkg,_:=p.Info.Uses[id].(*types.PkgName)
	f,_:=p.Info.Uses[sel.Sel].(*types.Func)
	if pkg==nil||pkg.Imported()==nil||pkg.Imported().Path()!="fmt"||f==nil||f.Pkg()!=pkg.Imported()||
		f.Name()!="Sprintf"||f.Pkg().Scope().Lookup("Sprintf")!=f{return false}
	sig,_:=f.Type().(*types.Signature)
	if sig==nil||sig.Recv()!=nil||!sig.Variadic()||sig.Params().Len()!=2||
		sig.Params().At(0).Type()!=types.Typ[types.String]||sig.Results().Len()!=1||
		sig.Results().At(0).Type()!=types.Typ[types.String]{return false}
	rest,_:=sig.Params().At(1).Type().(*types.Slice)
	if rest==nil||!types.Identical(rest.Elem(),types.Universe.Lookup("any").Type()){return false}
	tv:=p.Info.Types[ast.Unparen(call.Args[0])]
	if tv.Value==nil||tv.Value.Kind()!=constant.String{return false}
	format:=constant.StringVal(tv.Value)
	count:=0
	for i:=0;i<len(format);i++{
		if format[i]!='%'{continue}
		i++
		if i>=len(format){return false}
		if format[i]=='%'{continue}
		if format[i]!='d'{return false}
		count++
	}
	if count!=len(call.Args)-1{return false}
	for _,a:=range call.Args[1:]{if !scalarSliceOwnerInt(p.Info.TypeOf(a)){return false}}
	return true
}

func(q *preparedScalarSliceOwnerModule) censusMethod(facts *scalarSliceOwnerBodyFacts)bool{
	p:=q.p
	sig,tp,pred,ok:=q.ownerSignature(facts.origin)
	if !ok{return false}
	recv:=sig.Recv()
	facts.param=pred
	direct:=map[*ast.Ident]bool{}
	approvedSelections:=map[*ast.SelectorExpr]bool{}
	valid:=true
	ownerField:=func(sel *ast.SelectorExpr)bool{
		pick:=p.Info.Selections[sel]
		if pick==nil||len(pick.Index())!=1||!types.Identical(pick.Recv(),recv.Type())||
			scalarSliceOwnerIdent(p,sel.X)!=recv{return false}
		if field,ok:=pick.Obj().(*types.Var);ok&&pick.Kind()==types.FieldVal{
			return q.layout.byOrigin[field.Origin()]!=nil
		}
		return false
	}
	ast.Inspect(facts.decl.Body,func(node ast.Node)bool{
		if node==nil||!valid{return false}
		switch n:=node.(type){
		case *ast.BlockStmt,*ast.ReturnStmt,*ast.IfStmt,*ast.ExprStmt,*ast.DeclStmt,*ast.ValueSpec,
			*ast.BasicLit,*ast.ParenExpr,*ast.ArrayType:
		case *ast.GenDecl:valid=n.Tok==token.VAR
		case *ast.ForStmt:facts.loops++
		case *ast.BranchStmt:valid=n.Tok==token.BREAK&&n.Label==nil
		case *ast.IncDecStmt:
			valid=(n.Tok==token.INC||n.Tok==token.DEC)&&scalarSliceOwnerInt(p.Info.TypeOf(n.X))
		case *ast.AssignStmt:
			switch n.Tok{
			case token.DEFINE,token.ASSIGN:
				if len(n.Lhs)>1||len(n.Rhs)>1{
					if n.Tok!=token.ASSIGN||len(n.Lhs)!=2||len(n.Rhs)!=2{valid=false;break}
					for _,x:=range append(append([]ast.Expr{},n.Lhs...),n.Rhs...){
						if at,yes:=ast.Unparen(x).(*ast.IndexExpr);!yes||!types.Identical(p.Info.TypeOf(at),tp){valid=false}
					}
					facts.swaps++
				}
			case token.REM_ASSIGN,token.SHL_ASSIGN:
				valid=len(n.Lhs)==1&&len(n.Rhs)==1&&scalarSliceOwnerInt(p.Info.TypeOf(n.Lhs[0]))&&scalarSliceOwnerInt(p.Info.TypeOf(n.Rhs[0]))
			default:valid=false
			}
		case *ast.BinaryExpr:
			x,y:=p.Info.TypeOf(n.X),p.Info.TypeOf(n.Y)
			if n.Op==token.EQL||n.Op==token.NEQ{
				nilObj:=types.Universe.Lookup("nil")
				if scalarSliceOwnerIdent(p,n.X)==recv&&scalarSliceOwnerIdent(p,n.Y)==nilObj||
					scalarSliceOwnerIdent(p,n.Y)==recv&&scalarSliceOwnerIdent(p,n.X)==nilObj{
					facts.nilComparisons++;break
				}
			}
			switch n.Op{
			case token.ADD,token.SUB,token.MUL,token.QUO,token.REM,token.AND,token.SHL,
				token.EQL,token.NEQ,token.GTR,token.LSS,token.GEQ,token.LEQ:
				valid=scalarSliceOwnerInt(x)&&scalarSliceOwnerInt(y)
			case token.LAND,token.LOR:valid=scalarSliceOwnerBool(x)&&scalarSliceOwnerBool(y)
			default:valid=false
			}
		case *ast.UnaryExpr:
			valid=n.Op==token.SUB&&scalarSliceOwnerInt(p.Info.TypeOf(n.X))||
				n.Op==token.NOT&&scalarSliceOwnerBool(p.Info.TypeOf(n.X))
		case *ast.IndexExpr:
			valid=scalarSliceOwnerIsSlice(p.Info.TypeOf(n.X),tp)&&scalarSliceOwnerInt(p.Info.TypeOf(n.Index))
			facts.indexed++
		case *ast.SliceExpr:
			valid=!n.Slice3&&n.Max==nil&&scalarSliceOwnerIsSlice(p.Info.TypeOf(n.X),tp)&&
				(n.Low==nil||scalarSliceOwnerInt(p.Info.TypeOf(n.Low)))&&
				(n.High==nil||scalarSliceOwnerInt(p.Info.TypeOf(n.High)))
			facts.subslices++
		case *ast.SelectorExpr:
			valid=approvedSelections[n]||ownerField(n)
		case *ast.CallExpr:
			if n.Ellipsis.IsValid(){valid=false;break}
			switch target:=ast.Unparen(n.Fun).(type){
			case *ast.Ident:
				switch obj:=p.Info.Uses[target];obj{
				case types.Universe.Lookup("len"):
					valid=len(n.Args)==1&&scalarSliceOwnerIsSlice(p.Info.TypeOf(n.Args[0]),tp)
				case types.Universe.Lookup("make"):
					valid=len(n.Args)==2&&scalarSliceOwnerIsSlice(p.Info.TypeOf(n.Args[0]),tp)&&scalarSliceOwnerInt(p.Info.TypeOf(n.Args[1]))
					facts.allocations++
				case types.Universe.Lookup("copy"):
					valid=len(n.Args)==2&&scalarSliceOwnerIsSlice(p.Info.TypeOf(n.Args[0]),tp)&&scalarSliceOwnerIsSlice(p.Info.TypeOf(n.Args[1]),tp)
					facts.copies++
				case types.Universe.Lookup("panic"):
					valid=len(n.Args)==1&&types.Default(p.Info.TypeOf(n.Args[0]))==types.Typ[types.String]
					facts.panicCalls++
				default:
					valid=pred!=nil&&obj==pred&&len(n.Args)==1&&types.Identical(p.Info.TypeOf(n.Args[0]),tp)
					if valid{direct[target]=true;facts.predicateCalls++}
				}
			case *ast.SelectorExpr:
				if scalarSliceOwnerDiagnostic(p,n){
					approvedSelections[target]=true;direct[target.Sel]=true;facts.diagnosticCalls++
					break
				}
				pick:=p.Info.Selections[target]
				valid=pick!=nil&&pick.Kind()==types.MethodVal&&len(pick.Index())==1&&
					types.Identical(pick.Recv(),recv.Type())&&scalarSliceOwnerIdent(p,target.X)==recv
				if valid{
					o,_:=pick.Obj().(*types.Func)
					valid=o!=nil&&q.methods[o.Origin()]!=nil
					if valid{approvedSelections[target]=true;direct[target.Sel]=true;facts.callee[o.Origin()]=true}
				}
			default:valid=false
			}
		case *ast.Ident:
			switch o:=p.Info.ObjectOf(n).(type){
			case *types.Var:
				if o==pred&&pred!=nil{valid=direct[n];break}
				if _,callback:=o.Type().(*types.Signature);callback{valid=false;break}
				if !o.IsField()&&o.Pkg()!=nil&&o.Parent()==o.Pkg().Scope(){valid=false}
			case *types.Func:valid=direct[n]
			case *types.Const:
				if o.Pkg()!=nil&&o.Parent()==o.Pkg().Scope(){valid=q.constants[o]}
			}
		default:valid=false
		}
		return valid
	})
	return valid
}

func prepareScalarSliceOwnerModule(p *Package,layout *preparedScalarSliceOwnerLayout) *preparedScalarSliceOwnerModule{
	if p==nil||p.Info==nil||p.Type==nil||layout==nil||layout.origin.Obj().Pkg()!=p.Type{return nil}
	q:=&preparedScalarSliceOwnerModule{p:p,layout:layout,methods:map[*types.Func]*scalarSliceOwnerBodyFacts{},constants:map[*types.Const]bool{}}
	for _,file:=range p.Files{
		if !directRecursivePlanSource(file){return nil}
		for _,raw:=range file.Decls{
			switch d:=raw.(type){
			case *ast.GenDecl:
				switch d.Tok{
				case token.IMPORT:
					for _,r:=range d.Specs {
						im,_:=r.(*ast.ImportSpec)
						if im==nil{return nil}
						var obj types.Object
						if im.Name==nil{obj=p.Info.Implicits[im]}else if im.Name.Name!="_"&&im.Name.Name!="."{obj=p.Info.Defs[im.Name]}
						pkg,_:=obj.(*types.PkgName)
						if pkg==nil||pkg.Imported()==nil||pkg.Imported().Path()!="fmt"{return nil}
					}
				case token.TYPE:
					for _,r:=range d.Specs{
						s,_:=r.(*ast.TypeSpec)
						if s==nil||q.decl!=nil||p.Info.Defs[s.Name]!=layout.origin.Obj(){return nil}
						q.decl=s
					}
				case token.CONST:
					for _,r:=range d.Specs{
						s,_:=r.(*ast.ValueSpec)
						if s==nil||len(s.Names)==0{return nil}
						for _,n:=range s.Names{
							o,_:=p.Info.Defs[n].(*types.Const)
							if o==nil||o.Pkg()!=p.Type||o.Val().Kind()!=constant.Int||!scalarSliceOwnerInt(o.Type()){return nil}
							q.constants[o]=true
						}
					}
				default:return nil
				}
			case *ast.FuncDecl:
				f,_:=p.Info.Defs[d.Name].(*types.Func)
				if d.Body==nil{return nil}
				if _,_,_,ok:=q.ownerSignature(f);!ok||q.methods[f.Origin()]!=nil{return nil}
				q.methods[f.Origin()]=&scalarSliceOwnerBodyFacts{decl:d,origin:f.Origin(),callee:map[*types.Func]bool{}}
			default:return nil
			}
		}
	}
	if q.decl==nil||len(q.methods)!=q.layout.origin.NumMethods(){return nil}
	for i:=0;i<q.layout.origin.NumMethods();i++{
		f:=q.layout.origin.Method(i).Origin()
		if q.methods[f]==nil||!q.censusMethod(q.methods[f]){return nil}
	}
	state:=map[*types.Func]byte{}
	var visit func(*types.Func)bool
	visit=func(f *types.Func)bool{
		switch state[f]{case 1:return false;case 2:return true}
		state[f]=1
		for next:=range q.methods[f].callee{if !visit(next){return false}}
		state[f]=2
		return true
	}
	for f:=range q.methods{if !visit(f){return nil}}
	return q
}
