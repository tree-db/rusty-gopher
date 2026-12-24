package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func typedIRInstanceTestPackage(t *testing.T,source string)*Package {
	t.Helper()
	return typedIRInstanceTestPackageVersion(t,source,"go1.22")
}
func typedIRInstanceTestPackageVersion(t *testing.T,source,goVersion string)*Package {
	t.Helper()
	fset:=token.NewFileSet()
	file,err:=parser.ParseFile(fset,"instance_unseen.go",source,parser.AllErrors)
	if err!=nil {t.Fatal(err)}
	info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
		Uses:map[*ast.Ident]types.Object{},Implicits:map[ast.Node]types.Object{},
		Selections:map[*ast.SelectorExpr]*types.Selection{},Scopes:map[ast.Node]*types.Scope{},
		Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
	p,err:=(&types.Config{GoVersion:goVersion}).Check("unseen.test/instances",fset,[]*ast.File{file},info)
	if err!=nil {t.Fatal(err)}
	return &Package{GoPackage:GoPackage{ImportPath:p.Path(),Name:p.Name()},Type:p,Info:info,Files:[]*ast.File{file}}
}
func typedIRNamedFunction(t *testing.T,p *Package,n string)*types.Func {
	t.Helper()
	f,_:=p.Type.Scope().Lookup(n).(*types.Func)
	if f==nil {t.Fatalf("missing %s",n)}
	return f
}
func typedIRInstanceByArgs(t *testing.T,q *typedIRInstanceGraph,f *types.Func,args ...types.Type)*typedIRInstance {
	t.Helper()
	for _,id:=range q.byOrigin[f.Origin()] {
		x:=q.Instance(id)
		if typedIRSameArgs(x.Args,args) {return x}
	}
	t.Fatalf("missing instance %s %v",f.FullName(),args)
	return nil
}

// Independently authored, structurally different source. No name or
// file-specific matcher exists in the graph; all references follow the
// Go checker's actual inferred/explicit instances and method selections.
func TestTypedIRInstanceGraphRecursionPromotedMethodsAndConstraint(t *testing.T) {
	p:=typedIRInstanceTestPackage(t,`package main
type Number interface { ~int | ~int64 }
func Sum[T Number](n T) T { if n == 0 { return 0 }; return n + Sum(n-1) }
func Lift[A Number,B Number](a A,b B)(A,B){ return Sum(a),Sum(b) }
type Box[T Number] struct { V T }
func (b Box[T]) Get() T { return b.V }
func (b *Box[T]) Put(v T) { b.V=v }
type Embedded struct { Box[int64] }
func Through[T interface { Get() int64 }](x T) int64 { return x.Get() }
type Node[T any] struct { V T; Next *Node[T] }
func (n *Node[T]) Value() T { return n.V }
func main() {
 a,b:=Lift(4,int64(3)); println(a,b)
 box:=Box[int64]{V:9}
 get,put:=box.Get,box.Put
 expr:=Box[int64].Get
 e:=Embedded{Box:box}
 promoted:=Embedded.Get
 put(10)
 println(get(),expr(box),promoted(e),Through(e))
 f:=Sum[int]; println(f(2))
 n:=&Node[int]{V:12}; println(n.Value())
}
`)
	main:=typedIRNamedFunction(t,p,"main")
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:main}})
	if err!=nil {t.Fatal(err)}
	sum:=typedIRNamedFunction(t,p,"Sum")
	if len(q.byOrigin[sum])!=2 {t.Fatalf("recursive/inferred Sum instances = %d",len(q.byOrigin[sum]))}
	for _,kind:=range []types.BasicKind{types.Int,types.Int64} {
		typ:=types.Typ[kind]
		x:=typedIRInstanceByArgs(t,q,sum,typ)
		if !types.Identical(x.Signature.Params().At(0).Type(),typ) ||
			!types.Identical(x.Signature.Results().At(0).Type(),typ) {t.Fatalf("incorrect actual signature %s",typ)}
		self:=false
		for _,ref:=range q.refs[x.ID] {if ref.Instance==x.ID {self=true}}
		if !self {t.Fatalf("recursive edge did not reuse instance %d",x.ID)}
	}
	lift:=typedIRInstanceByArgs(t,q,typedIRNamedFunction(t,p,"Lift"),types.Typ[types.Int],types.Typ[types.Int64])
	if !types.Identical(lift.Signature.Results().At(0).Type(),types.Typ[types.Int]) ||
		!types.Identical(lift.Signature.Results().At(1).Type(),types.Typ[types.Int64]) {t.Fatal("tuple result types were merged")}
	m:=typedIRInstanceByArgs(t,q,main)
	var getBound,putBound,methodExpr,promotedExpr,explicitRef,indirect bool
	var getInstance IRInstanceID
	for n:=range ast.Preorder(m.Decl.Body) {
		switch x:=n.(type) {
		case *ast.SelectorExpr:
			ref,ok:=q.Resolve(m.ID,x)
			if !ok || ref.Origin==nil {continue}
			switch ref.Origin.Name() {
			case "Get":
				if ref.Instance==0 {t.Fatal("concrete Get became dynamic")}
				if getInstance==0 {getInstance=ref.Instance} else if getInstance!=ref.Instance {t.Fatal("same generic method was duplicated")}
				switch ref.Kind {
				case typedIRBoundMethod:getBound=ref.ReceiverMode==typedIRCopyReceiver
				case typedIRMethodExpression:
					if ref.ReceiverBase!=nil || ref.Signature.Params().Len()!=1 {t.Fatal("method expression captured receiver")}
					if len(ref.ReceiverPath)==1 {promotedExpr=true} else {methodExpr=true}
				}
			case "Put":
				putBound=ref.ReceiverMode==typedIRPointerReceiver && ref.ReceiverBase!=nil
			case "Value":
				recv:=typedIRNamedReceiver(ref.DeclaredReceiver)
				if recv==nil || recv.Obj().Name()!="Node" ||
					!types.Identical(recv.TypeArgs().At(0),types.Typ[types.Int]) {t.Fatal("recursive named generic receiver lost")}
			}
		case *ast.IndexExpr:
			if ref,ok:=q.Resolve(m.ID,x);ok && ref.Origin==sum {explicitRef=ref.Instance!=0}
		case *ast.CallExpr:
			if id,ok:=x.Fun.(*ast.Ident);ok && id.Name=="f" {
				ref,ok:=q.Resolve(m.ID,id)
				indirect=ok && ref.Kind==typedIRIndirectFunction && ref.Instance==0
			}
		}
	}
	if !getBound||!putBound||!methodExpr||!promotedExpr||!explicitRef||!indirect {t.Fatalf("callable coverage: %v %v %v %v %v %v",getBound,putBound,methodExpr,promotedExpr,explicitRef,indirect)}
	embed:=p.Type.Scope().Lookup("Embedded").Type()
	through:=typedIRInstanceByArgs(t,q,typedIRNamedFunction(t,p,"Through"),embed)
	actual:=false
	for _,r:=range q.refs[through.ID] {
		if r.Origin!=nil && r.Origin.Name()=="Get" {
			actual=r.Instance==getInstance && !r.DynamicInterface && len(r.ReceiverPath)==1
		}
	}
	if !actual {t.Fatal("constraint method was not selected on actual embedded type")}
}

func TestTypedIRInstanceGraphTransitiveCaptureAndFreshIteration(t *testing.T) {
	p:=typedIRInstanceTestPackage(t,`package main
var global int
func Make[T ~int](n T)(func(T)T,func()T) {
 local:=n
 outer:=func()func(T)T{return func(d T)T{local+=d; return local}}
 return outer(),func()T{return local}
}
var inc,read=Make(4)
var begin=func()func(int)int{local:=1; return func(x int)int{local+=x;return local}}()
func Recursive(n int)func(int)int{
 var f func(int)int
 f=func(k int)int{if k<=1{return n};return f(k-1)+1}
 return f
}
func Loops()[]func()int{
 var fs []func()int
 for i:=0;i<2;i++{fs=append(fs,func()int{return i+global})}
 for _,x:=range []int{3,4}{fs=append(fs,func()int{return x})}
 return fs
}
func Named()(x int){defer func(){x++}(); return 1}
func Choose(v any)func()any{switch x:=v.(type){case int:return func()any{return x};case string:return func()any{return x}};return nil}
func main(){println(inc(3),read(),begin(2),Recursive(2)(3),Loops()[0](),Named(),Choose(1)())}
`)
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:typedIRNamedFunction(t,p,"main")}})
	if err!=nil {t.Fatal(err)}
	if q.Initializer(p.Type)==0 {t.Fatal("actual package initializer owner missing")}
	makeInst:=typedIRInstanceByArgs(t,q,typedIRNamedFunction(t,p,"Make"),types.Typ[types.Int])
	var shared *types.Var
	n:=0
	rangeFresh,forFresh,namedResult,self:=false,false,false,false
	var switchVars []*types.Var
	for _,cl:=range q.Closures() {
		for _,v:=range cl.Captures {
			if !v.SharedCell || v.Var.Name()=="global" || !q.CapturedCell(cl.Instance,v.Var) {t.Fatal("capture not same lexical shared slot")}
			if cl.Instance==makeInst.ID && v.Var.Name()=="local" {
				if shared==nil {shared=v.Var}
				if shared!=v.Var || !types.Identical(v.Type,types.Typ[types.Int]) {t.Fatal("transitive generic capture lost identity")}
				n++
			}
			switch {
			case v.Var.Name()=="i" && v.Iteration==typedIRCaptureForIteration:forFresh=true
			case v.Var.Name()=="x" && v.Iteration==typedIRCaptureRangeIteration:rangeFresh=true
			case q.Instance(cl.Instance).Origin==typedIRNamedFunction(t,p,"Named") && v.Var.Name()=="x":namedResult=true
			case q.Instance(cl.Instance).Origin==typedIRNamedFunction(t,p,"Recursive") && v.Var.Name()=="f":self=true
			case q.Instance(cl.Instance).Origin==typedIRNamedFunction(t,p,"Choose") && v.Var.Name()=="x":switchVars=append(switchVars,v.Var)
			}
		}
	}
	if n!=3 || !rangeFresh || !forFresh || !namedResult || !self {t.Fatalf("capture cases %d %v %v %v %v",n,rangeFresh,forFresh,namedResult,self)}
	if len(switchVars)!=2 || switchVars[0]==switchVars[1] ||
		types.Identical(switchVars[0].Type(),switchVars[1].Type()) {t.Fatal("implicit type-switch case slots were merged")}
}

// A local nominal definition in a generic body has an actual
// per-function-instance type even without its own type parameters.
// The recursive link must point to that same instantiated identity.
func TestTypedIRGenericLocalRecursiveNominalType(t *testing.T) {
	p:=typedIRInstanceTestPackage(t,`package main
func Make[T any](value T) func() any {
	type Local struct { Value T; Next *Local }
	x:=Local{Value:value}
	return func() any { return x }
}
func main() { println(Make(1)(), Make("two")()) }
`)
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:typedIRNamedFunction(t,p,"main")}})
	if err!=nil {t.Fatal(err)}
	makeFn:=typedIRNamedFunction(t,p,"Make")
	origin:=q.decls[makeFn].decl
	var local *types.Named
	for n:=range ast.Preorder(origin.Body) {
		if spec,ok:=n.(*ast.TypeSpec);ok {
			if name,ok:=p.Info.Defs[spec.Name].(*types.TypeName);ok {
				local,_=types.Unalias(name.Type()).(*types.Named)
			}
		}
	}
	if local==nil {t.Fatal("actual checker local nominal declaration missing")}
	var concrete []types.Type
	for _,kind:=range []types.BasicKind{types.Int,types.String} {
		typ:=types.Typ[kind]
		inst:=typedIRInstanceByArgs(t,q,makeFn,typ)
		actual,err:=q.ActualType(inst.ID,local)
		if err!=nil {t.Fatal(err)}
		record:=actual.Underlying().(*types.Struct)
		link:=record.Field(1).Type().(*types.Pointer).Elem()
		if !types.Identical(record.Field(0).Type(),typ)||!types.Identical(link,actual) {
			t.Fatalf("local recursive actual type was not substituted: %s",actual)
		}
		again,err:=q.ActualType(inst.ID,local)
		if err!=nil||actual!=again {t.Fatal("actual local nominal identity changed")}
		concrete=append(concrete,actual)
	}
	if types.Identical(concrete[0],concrete[1]) {t.Fatal("different generic function instance local nominals merged")}
}

// Actual local type identity is scoped to the generic function
// instance even if its underlying type does not mention a parameter.
func TestTypedIRGenericLocalNominalSameUnderlyingDifferentInstance(t *testing.T) {
	p:=typedIRInstanceTestPackage(t,`package main
func Make[T any]() any { type Local int; return Local(1) }
func main(){println(Make[int](),Make[string](),Make[int]())}
`)
	makeFn:=typedIRNamedFunction(t,p,"Make")
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:typedIRNamedFunction(t,p,"main")}})
	if err!=nil{t.Fatal(err)}
	var local *types.Named
	for n:=range ast.Preorder(q.decls[makeFn].decl.Body){
		if spec,ok:=n.(*ast.TypeSpec);ok{
			if name,ok:=p.Info.Defs[spec.Name].(*types.TypeName);ok{
				local,_=types.Unalias(name.Type()).(*types.Named)
			}
		}
	}
	if local==nil{t.Fatal("actual generic local nominal missing")}
	a:=typedIRInstanceByArgs(t,q,makeFn,types.Typ[types.Int])
	b:=typedIRInstanceByArgs(t,q,makeFn,types.Typ[types.String])
	x,err:=q.ActualType(a.ID,local);if err!=nil{t.Fatal(err)}
	y,err:=q.ActualType(b.ID,local);if err!=nil{t.Fatal(err)}
	x2,err:=q.ActualType(a.ID,local);if err!=nil{t.Fatal(err)}
	if !types.Identical(x,x2)||types.Identical(x,y)||!types.Identical(x.Underlying(),y.Underlying()){
		t.Fatal("same underlying type collapsed distinct concrete local declaration identities")
	}
}

// A function-constrained type parameter is callable. Resolve the
// actual named function type rather than inspecting the template's
// underlying constraint interface.
func TestTypedIRCallableTypeParameterActualSignature(t *testing.T) {
	p:=typedIRInstanceTestPackage(t,`package main
type Callback func(int)int
func Apply[F ~func(int)int](f F,n int)int{return f(n)}
func main(){println(Apply(Callback(func(x int)int{return x+1}),8))}
`)
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:typedIRNamedFunction(t,p,"main")}})
	if err!=nil{t.Fatal(err)}
	actual:=p.Type.Scope().Lookup("Callback").Type()
	f:=typedIRInstanceByArgs(t,q,typedIRNamedFunction(t,p,"Apply"),actual)
	var found bool
	for n:=range ast.Preorder(f.Decl.Body){
		call,ok:=n.(*ast.CallExpr);if !ok{continue}
		ref,ok:=q.Resolve(f.ID,call.Fun)
		if ok&&ref.Kind==typedIRIndirectFunction&&ref.Instance==0&&
			ref.Signature.Params().Len()==1&&ref.Signature.Results().Len()==1&&
			types.Identical(ref.Signature.Params().At(0).Type(),types.Typ[types.Int])&&
			types.Identical(ref.Signature.Results().At(0).Type(),types.Typ[types.Int]){
			found=true
		}
	}
	if !found{t.Fatal("actual function-constrained parameter not lowered as typed indirect callable")}
}

// go/types retains original receiver binders on checked method value
// and method expression signatures. A concrete local callable has no
// free type parameter simply because that provenance is still present.
func TestTypedIRConcreteSelectedMethodLocalSignature(t *testing.T) {
	p:=typedIRInstanceTestPackage(t,`package main
type Vessel[T any] struct { Value T }
func (v Vessel[T]) Read() T {return v.Value}
func (v *Vessel[T]) Write(x T){v.Value=x}
func main(){
 v:=Vessel[int]{Value:1}
 read,write:=v.Read,v.Write
 expr:=Vessel[int].Read
 write(2)
 println(read(),expr(v))
}
`)
	main:=typedIRNamedFunction(t,p,"main")
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:main}})
	if err!=nil{t.Fatal(err)}
	instance:=typedIRInstanceByArgs(t,q,main)
	names:=map[string]bool{}
	provenance:=false
	for n:=range ast.Preorder(instance.Decl.Body){
		id,ok:=n.(*ast.Ident);if !ok{continue}
		v,_:=p.Info.Defs[id].(*types.Var)
		if v==nil{continue}
		sig,ok:=v.Type().Underlying().(*types.Signature);if !ok{continue}
		if typedIRParamLen(sig.RecvTypeParams())!=0{provenance=true}
		actual,err:=q.ActualType(instance.ID,v.Type());if err!=nil{t.Fatal(err)}
		concrete,ok:=actual.Underlying().(*types.Signature)
		if !ok||typedIRParamLen(concrete.TypeParams())!=0||typedIRParamLen(concrete.RecvTypeParams())!=0{
			t.Fatal("actual selected callable retained a free signature binder")
		}
		if !types.Identical(concrete,sig){
			t.Fatalf("actual selected callable signature changed: %s vs %s",concrete,sig)
		}
		names[v.Name()]=true
	}
	if !provenance||len(names)!=3||!names["read"]||!names["write"]||!names["expr"]{
		t.Fatalf("actual selected callable provenance witness incomplete: %v, %v",provenance,names)
	}
}

// The same checked source through two actual Go language versions
// must choose different storage identity for := iteration variables.
func TestTypedIRLoopCaptureStorageVersion(t *testing.T) {
	const source=`package main
func main(){
 var fs []func()int
 for i:=0;i<3;i++{fs=append(fs,func()int{return i})}
 for _,x:=range []int{4,5}{fs=append(fs,func()int{return x})}
 println(fs[0]())
}
`
	for _,version:=range []string{"go1.21","go1.22"}{
		p:=typedIRInstanceTestPackageVersion(t,source,version)
		q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:typedIRNamedFunction(t,p,"main")}})
		if err!=nil{t.Fatal(err)}
		count:=0
		for _,closure:=range q.Closures(){
			for _,c:=range closure.Captures{
				want:=typedIRCaptureOrdinary
				if version=="go1.22"{
					if c.Var.Name()=="i"{want=typedIRCaptureForIteration}
					if c.Var.Name()=="x"{want=typedIRCaptureRangeIteration}
				}
				if c.Iteration!=want||!c.SharedCell{
					t.Fatalf("%s variable %s storage mode = %v, want %v",version,c.Var.Name(),c.Iteration,want)
				}
				count++
			}
		}
		if count!=2{t.Fatalf("%s expected two actual captures, got %d",version,count)}
	}
}

// The actual concrete caller nominal survives another generic instance.
// A local declaration physically in a generic body still belongs to that
// body's concrete instance, even without a dependent underlying type.
func TestTypedIRGenericCallerLocalNominalOwnership(t *testing.T) {
	p:=typedIRInstanceTestPackage(t,`package main
func Pass[T any](x T) T { return x }
func Relay[T any](x T) T { return Pass(x) }
func Make[T any]() any {
	type Local struct { Next *Local }
	type Alias = Local
	return Relay(Alias{})
}
func main() {
	type Caller int
	_ = Relay(Caller(1))
	_ = Relay([]Caller{2})
	_ = Make[int]()
	_ = Make[string]()
}
`)
	mainFn:=typedIRNamedFunction(t,p,"main")
	makeFn:=typedIRNamedFunction(t,p,"Make")
	relayFn:=typedIRNamedFunction(t,p,"Relay")
	passFn:=typedIRNamedFunction(t,p,"Pass")
	q,err:=buildTypedIRInstanceGraph([]*Package{p},[]typedIRRoot{{Func:mainFn}})
	if err!=nil {t.Fatal(err)}
	local:=func(fn *types.Func)*types.Named {
		t.Helper()
		for n:=range ast.Preorder(q.decls[fn.Origin()].decl.Body) {
			spec,ok:=n.(*ast.TypeSpec)
			if !ok {continue}
			obj,_:=p.Info.Defs[spec.Name].(*types.TypeName)
			if obj==nil||obj.IsAlias(){continue}
			named,_:=obj.Type().(*types.Named)
			if named!=nil {return named}
		}
		t.Fatal("missing actual local named declaration")
		return nil
	}
	caller:=local(mainFn)
	mainInstance:=typedIRInstanceByArgs(t,q,mainFn)
	original,err:=q.ActualType(mainInstance.ID,caller)
	if err!=nil||!types.Identical(original,caller){t.Fatal("ordinary caller local lost original identity")}
	template:=local(makeFn)
	var alias types.Type
	for n:=range ast.Preorder(q.decls[makeFn].decl.Body){
		if spec,ok:=n.(*ast.TypeSpec);ok{
			if obj,ok:=p.Info.Defs[spec.Name].(*types.TypeName);ok&&obj.IsAlias(){alias=obj.Type()}
		}
	}
	if alias==nil {t.Fatal("missing actual local alias")}
	args:=[]types.Type{caller,types.NewSlice(caller)}
	var locals []types.Type
	for _,kind:=range []types.BasicKind{types.Int,types.String} {
		instance:=typedIRInstanceByArgs(t,q,makeFn,types.Typ[kind])
		a,err:=q.ActualType(instance.ID,template)
		if err!=nil{t.Fatal(err)}
		again,err:=q.ActualType(instance.ID,template)
		if err!=nil||a!=again {t.Fatal("same instance local nominal changed")}
		aliased,err:=q.ActualType(instance.ID,alias)
		if err!=nil||aliased!=a{t.Fatal("local alias did not reuse actual nominal")}
		if leaked,err:=q.substitution(nil,nil).Type(template);err==nil||leaked!=nil{
			t.Fatal("raw template-local nominal escaped as concrete actual type")
		}
		record,ok:=a.Underlying().(*types.Struct)
		if !ok||record.NumFields()!=1{t.Fatal("unexpected concrete local type")}
		ptr,ok:=record.Field(0).Type().(*types.Pointer)
		if !ok||!types.Identical(ptr.Elem(),a){t.Fatal("recursive local link lost actual identity")}
		locals=append(locals,a)
		args=append(args,a)
	}
	if types.Identical(locals[0],locals[1]){t.Fatal("distinct generic local declarations were merged")}
	for _,arg:=range args {
		relay:=typedIRInstanceByArgs(t,q,relayFn,arg)
		pass:=typedIRInstanceByArgs(t,q,passFn,arg)
		for _,body:=range []*typedIRInstance{relay,pass} {
			if !types.Identical(body.Signature.Params().At(0).Type(),arg)||
				!types.Identical(body.Signature.Results().At(0).Type(),arg){
				t.Fatal("concrete instance signature lost original actual nominal")
			}
		}
		found:=false
		for _,ref:=range q.refs[relay.ID] {
			if ref.Kind!=typedIRDirectFunction||ref.Origin!=passFn||ref.Instance!=pass.ID {continue}
			found=true
			if ref.Signature==nil||
				!types.Identical(ref.Signature.Params().At(0).Type(),arg)||
				!types.Identical(ref.Signature.Results().At(0).Type(),arg){
				t.Fatal("nested generic call fabricated a new nominal identity")
			}
		}
		if !found{t.Fatal("missing actual nested generic callable")}
	}
}
