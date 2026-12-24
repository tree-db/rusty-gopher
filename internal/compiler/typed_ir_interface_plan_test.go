package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"testing"
)

func typedIRInterfaceCheck(t *testing.T,path,source string)(*types.Package,*types.Info){
	t.Helper()
	pkg,info,_:=typedIRInterfaceCheckFile(t,path,source)
	return pkg,info
}

// Keep the exact same parsed/checked file for unit cases that exercise
// source-backed method body admission. No separate parse or fake origin.
func typedIRInterfaceCheckFile(t *testing.T,path,source string)(*types.Package,*types.Info,*ast.File){
	t.Helper()
	fs:=token.NewFileSet()
	file,err:=parser.ParseFile(fs,"program.go",source,0)
	if err!=nil {t.Fatal(err)}
	info:=&types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	pkg,err:=(&types.Config{}).Check(path,fs,[]*ast.File{file},info)
	if err!=nil {t.Fatal(err)}
	return pkg,info,file
}

func TestTypedIRInterfaceNominalBoxAndAssertions(t *testing.T){
	p,info:=typedIRInterfaceCheck(t,"example/value",`package value
type I interface { Speak() string }
type J interface { I; Count(int) int }
type N int
func (n N) Speak() string { return "N" }
func (n N) Count(x int) int { return int(n)+x }
type M int
func (m M) Speak() string { return "M" }
type Bag []int
func (b Bag) Speak() string { return "Bag" }
func f(n N) {
 var i I = n
 _, _ = i.(N)
 _, _ = i.(M)
 _, _ = i.(J)
 _ = i.Speak
 _ = I.Speak
}
`)
	q:=newTypedIRInterfacePlanner(&IRProgram{Types:make([]IRType,1)})
	i,j,n,m:=p.Scope().Lookup("I").Type(),p.Scope().Lookup("J").Type(),p.Scope().Lookup("N").Type(),p.Scope().Lookup("M").Type()
	first,err:=q.Box(n,i)
	if err!=nil {t.Fatal(err)}
	if first.Nil||first.ReuseDynamic||first.Dynamic==nil||!first.Dynamic.Comparable||len(first.Dynamic.Methods)!=2||len(first.Required)!=1{
		t.Fatalf("wrong dynamic value box: %#v",first)
	}
	more,err:=q.Box(n,j)
	if err!=nil {t.Fatal(err)}
	if more.Dynamic!=first.Dynamic||len(more.Required)!=2||!slices.Contains(more.Required,first.Required[0]){
		t.Fatal("same concrete Go type must keep its dynamic method identities")
	}
	other,err:=q.Box(m,i)
	if err!=nil {t.Fatal(err)}
	if other.Dynamic==first.Dynamic||other.Dynamic.ID==first.Dynamic.ID||other.Required[0]!=first.Required[0]{
		t.Fatal("same Rust representation is not the same named Go type")
	}
	bag,err:=q.Box(p.Scope().Lookup("Bag").Type(),i)
	if err!=nil||bag.Dynamic.Comparable {t.Fatal("named slice has methods but is uncomparable",err)}
	nilBox,err:=q.Box(types.Typ[types.UntypedNil],i)
	if err!=nil||!nilBox.Nil||nilBox.Dynamic!=nil {t.Fatal("untyped nil assignment did not stay a nil interface",err)}
	ptrBox,err:=q.Box(types.NewPointer(n),i)
	if err!=nil||ptrBox.Nil||ptrBox.Dynamic==nil||ptrBox.Dynamic==first.Dynamic {
		t.Fatal("typed nil pointer shape must have its own dynamic type",err)
	}
	widen,err:=q.Box(i,types.Universe.Lookup("any").Type())
	if err!=nil||!widen.ReuseDynamic||widen.Dynamic!=nil||len(widen.Required)!=0{
		t.Fatal("interface assignment must reuse dynamic payload",err)
	}
	if _,err:=q.Box(i,j);err==nil{t.Fatal("an unchecked narrower-to-wider interface assignment was admitted")}
	a,err:=q.Assert(i,j)
	if err!=nil||!a.InterfaceTarget||!slices.Equal(a.Required,more.Required){
		t.Fatal("interface assertion must check the same semantic method set",err)
	}
	b,err:=q.Assert(i,n)
	if err!=nil||b.InterfaceTarget||b.Concrete!=first.Dynamic{
		t.Fatal("concrete assertion must use the exact original Go dynamic identity",err)
	}
	invokes:=0
	for _,selection:=range info.Selections{
		call,err:=q.Invoke(selection)
		if err!=nil{t.Fatal(err)}
		if call.Method!=first.Required[0]{
			t.Fatal("method expression and method value must share canonical method identity")
		}
		invokes++
	}
	if invokes!=2{t.Fatalf("lost physical checked method selections: %d",invokes)}
}

func TestTypedIRInterfacePromotedPointerReceiver(t *testing.T){
	p,_:=typedIRInterfaceCheck(t,"example/embedding",`package embedding
type Mut interface { Add(int) int }
type Base struct { N int }
func (b *Base) Add(x int) int { b.N += x; return b.N }
type EmbeddedPointer struct { *Base }
type EmbeddedValue struct { Base }
`)
	q:=newTypedIRInterfacePlanner(&IRProgram{Types:make([]IRType,1)})
	mut:=p.Scope().Lookup("Mut").Type()
	base:=p.Scope().Lookup("Base").Type()
	ptr,val:=p.Scope().Lookup("EmbeddedPointer").Type(),p.Scope().Lookup("EmbeddedValue").Type()
	plan,err:=q.Box(ptr,mut)
	if err!=nil {t.Fatal(err)}
	if len(plan.Dynamic.Methods)!=1 {t.Fatal("missing promoted pointer-receiver method")}
	got:=plan.Dynamic.Methods[0]
	expect:=types.NewMethodSet(ptr).Lookup(nil,"Add")
	if got.Selection.Obj()!=expect.Obj()||!slices.Equal(got.Index,expect.Index())||
		len(got.Index)!=2||!types.Identical(got.Receiver,types.NewPointer(base))||
		got.Indirect!=expect.Indirect() {
		t.Fatal("embedded field route or actual pointer receiver lost")
	}
	if _,err:=q.Box(val,mut);err==nil{t.Fatal("value without required pointer method was admitted")}
	pointerPlan,err:=q.Box(types.NewPointer(val),mut)
	if err!=nil||pointerPlan.Dynamic==nil{t.Fatal("actual addressable pointer method set refused",err)}
}

func TestTypedIRInterfaceUnexportedAndInstantiatedMethods(t *testing.T){
	a,_:=typedIRInterfaceCheck(t,"example/a",`package a
type I interface{ hidden() int }
type T int
func(t T) hidden() int{return int(t)}
`)
	b,_:=typedIRInterfaceCheck(t,"example/b",`package b
type I interface{ hidden() int }
type T int
func(t T) hidden() int{return int(t)}
`)
	q:=newTypedIRInterfacePlanner(&IRProgram{Types:make([]IRType,1)})
	ai,bi:=a.Scope().Lookup("I").Type(),b.Scope().Lookup("I").Type()
	ap,err:=q.Box(a.Scope().Lookup("T").Type(),ai)
	if err!=nil {t.Fatal(err)}
	bp,err:=q.Box(b.Scope().Lookup("T").Type(),bi)
	if err!=nil {t.Fatal(err)}
	if ap.Required[0]==bp.Required[0] {t.Fatal("unexported method package identity lost")}
	if _,err:=q.Box(a.Scope().Lookup("T").Type(),bi);err==nil{
		t.Fatal("another package's unexported method cannot implement this interface")
	}

	p,_:=typedIRInterfaceCheck(t,"example/generic",`package generic
type Getter interface{ Get() int }
type Holder[T any] struct { X T }
func(h Holder[T]) Get() T { return h.X }
type E string
func(e E) Error() string {return string(e)}
`)
	origin:=p.Scope().Lookup("Holder").Type()
	integer,err:=types.Instantiate(nil,origin,[]types.Type{types.Typ[types.Int]},true)
	if err!=nil{t.Fatal(err)}
	str,err:=types.Instantiate(nil,origin,[]types.Type{types.Typ[types.String]},true)
	if err!=nil{t.Fatal(err)}
	target:=p.Scope().Lookup("Getter").Type()
	got,err:=q.Box(integer,target)
	if err!=nil||got.Dynamic==nil||len(got.Dynamic.Methods)!=1{t.Fatal("selected instantiated method failed",err)}
	if !types.Identical(got.Dynamic.Methods[0].Signature.Results().At(0).Type(),types.Typ[types.Int]){
		t.Fatal("selected method signature lost the actual type argument")
	}
	if _,err:=q.Box(str,target);err==nil{t.Fatal("different method result type satisfies interface")}
	builtInError:=types.Universe.Lookup("error").Type()
	e,err:=q.Box(p.Scope().Lookup("E").Type(),builtInError)
	if err!=nil||e.Dynamic==nil||len(e.Required)!=1{t.Fatal("builtin error is the ordinary interface",err)}
}

func TestTypedIRGenericInterfaceUsesActualSelectedSignature(t *testing.T){
    p,info:=typedIRInterfaceCheck(t,"example/generic_interface",`package generic_interface
type Reader[T any] interface { Read(T) T }
type Item[T any] struct { Value T }
func (i Item[T]) Read(x T) T { return x }
func inspect(r Reader[int]) { _ = r.Read; _ = Reader[int].Read }
`)
    q:=newTypedIRInterfacePlanner(&IRProgram{Types:make([]IRType,1)})
    ir,err:=types.Instantiate(nil,p.Scope().Lookup("Reader").Type(),[]types.Type{types.Typ[types.Int]},true)
    if err!=nil{t.Fatal(err)}
    item,err:=types.Instantiate(nil,p.Scope().Lookup("Item").Type(),[]types.Type{types.Typ[types.Int]},true)
    if err!=nil{t.Fatal(err)}
    box,err:=q.Box(item,ir)
    if err!=nil{t.Fatal(err)}
    if len(box.Required)!=1||len(box.Dynamic.Methods)!=1||box.Dynamic.Methods[0].ID!=box.Required[0]{
        t.Fatal("actual generic interface method identity and concrete method set differ")
    }
    for _,selection:=range info.Selections{
        fn,_:=selection.Obj().(*types.Func)
        if fn==nil{t.Fatal("missing checked method selection")}
        // The IR may retain only the original abstract method object.
        // The actual receiver determines the concrete method signature.
        actual,err:=q.MethodFor(selection.Recv(),fn.Origin())
        if err!=nil{t.Fatal(err)}
        if actual.Method!=box.Required[0]||
            !types.Identical(actual.Signature.Params().At(0).Type(),types.Typ[types.Int])||
            !types.Identical(actual.Signature.Results().At(0).Type(),types.Typ[types.Int]){
            t.Fatal("template method origin lost its actual instantiated receiver signature")
        }
    }
}

func TestNativeFmtDomainUsesActualPackedTypedValues(t *testing.T){
    build:=func(typ types.Type,escaped bool,shared bool)(*typedIRInterfacePlanner,*IRFunction,IRInstr){
        p:=&IRProgram{Types:make([]IRType,1),Symbols:[]IRSymbol{{},{ID:1,Kind:IRSymbolVar}},symbolIDs:map[types.Object]IRSymbolID{}}
        q:=newTypedIRInterfacePlanner(p)
        anyType:=types.Universe.Lookup("any").Type()
        a:=p.TypeID(anyType);slice:=p.TypeID(types.NewSlice(anyType));ct:=p.TypeID(typ)
        p.Symbols[1].Type=a
        f:=&IRFunction{Values:make([]IRValue,1),Places:[]IRPlace{{},{ID:1,Kind:IRPlaceSymbol,Symbol:1,Type:a}},Blocks:make([]IRBlock,2),Locals:[]IRSymbolID{1}}
        raw:=f.NewValue(ct,IRSpan{})
        boxed:=f.NewValue(a,IRSpan{})
        loaded:=f.NewValue(a,IRSpan{})
        packed:=f.NewValue(slice,IRSpan{})
        ops:=[]IRInstr{
            {Op:IRZero,Results:[]IRValueID{raw},Type:ct},
            {Op:IRBox,Inputs:[]IRValueID{raw},Results:[]IRValueID{boxed},Type:a},
            {Op:IRStore,Places:[]IRPlaceID{1},Inputs:[]IRValueID{boxed}},
            {Op:IRLoad,Places:[]IRPlaceID{1},Results:[]IRValueID{loaded},Type:a},
            {Op:IRComposite,Inputs:[]IRValueID{loaded},Results:[]IRValueID{packed},Type:slice,CompositeKeys:[][]int{{0}},Index:1},
        }
        if escaped{f.CapturedCells=[]IRSymbolID{1}}
        call:=IRInstr{Op:IRCall,Inputs:[]IRValueID{packed}}
        ops=append(ops,call)
        if shared{ops=append(ops,call)}
        f.Blocks[1]=IRBlock{ID:1,Instrs:ops}
        return q,f,call
    }
    plan:=&typedIRStdCallPlan{kind:typedIRStdPrintln}
    q,f,call:=build(types.Typ[types.Int],false,false)
    if err:=q.proveNativeFmtDomain(f,call,plan);err!=nil{t.Fatal("ordinary scalar packed from nonescaping typed local",err)}
    q,f,call=build(types.Typ[types.Float64],false,false)
    if err:=q.proveNativeFmtDomain(f,call,plan);err!=nil{t.Fatal("typed float now has exact reusable scalar formatter",err)}
    q,f,call=build(types.NewStruct(nil,nil),false,false)
    if err:=q.proveNativeFmtDomain(f,call,plan);err!=nil{t.Fatal("ordinary static empty record formatter refused",err)}
    q,f,call=build(types.NewPointer(types.Typ[types.Int]),false,false)
    if err:=q.proveNativeFmtDomain(f,call,plan);err==nil{t.Fatal("unimplemented dynamic pointer formatter was emitted")}
    q,f,call=build(types.NewSlice(types.Universe.Lookup("any").Type()),false,false)
    if err:=q.proveNativeFmtDomain(f,call,plan);err==nil{t.Fatal("unimplemented dynamic interface child formatter was emitted")}
    q,f,call=build(types.Typ[types.Int],true,false)
    if err:=q.proveNativeFmtDomain(f,call,plan);err==nil{t.Fatal("captured mutable dynamic local admitted without actual flow proof")}
    q,f,call=build(types.Typ[types.Int],false,true)
    if err:=q.proveNativeFmtDomain(f,call,plan);err==nil{t.Fatal("shared variadic slice admitted as a fresh private pack")}
}

func TestTypedIRScalarFmtDirectivePlan(t *testing.T){
    pieces,err:=parseTypedIRFmt("%-5.2s %08x %.2f %[1]q %%",3)
    if err!=nil{t.Fatal(err)}
    values:=[]typedIRFmtPiece{}
    for _,piece:=range pieces{if piece.index>=0{values=append(values,piece)}}
    if len(values)!=4||values[0].index!=0||values[0].spec!=(typedIRFmtSpec{verb:'s',flags:irFmtMinus,width:5,precision:2})||
        values[1].index!=1||values[1].spec!=(typedIRFmtSpec{verb:'x',flags:irFmtZero,width:8,precision:-1})||
        values[2].index!=2||values[2].spec.precision!=2||values[3].index!=0||values[3].spec.verb!='q'{
        t.Fatalf("typed scalar fmt directive plan lost actual argument positions/specification: %#v",values)
    }
    if end:=pieces[len(pieces)-1];end.index!=-1||end.text!=" %"{t.Fatal("literal percent was not retained")}
    if _,err:=parseTypedIRFmt("%*d",2);err==nil{t.Fatal("unimplemented dynamic width admitted")}
    syntax,err:=parseTypedIRFmt("%#v",1)
    if err!=nil||len(syntax)!=1||syntax[0].index!=0||
        syntax[0].spec!=(typedIRFmtSpec{verb:'v',flags:irFmtSharp,width:-1,precision:-1}){
        t.Fatalf("plain Go-syntax directive lost its exact specification: %#v, %v",syntax,err)
    }
    if _,err:=parseTypedIRFmt("%d",2);err==nil{t.Fatal("unimplemented extra-argument diagnostic admitted")}
}

// Parsing a plain sharp-v directive is not permission to invoke
// a custom GoStringer. Check the actual typed value domain separately.
func TestTypedIRFmtSyntaxActualTypeAdmission(t *testing.T){
    pkg,_:=typedIRInterfaceCheck(t,"example/syntax_format",`package syntax_format
type Plain struct{ N int }
type Custom struct{ N int }
func (Custom) GoString() string { return "custom" }
type Nested struct{ C Custom }
`)
    q:=newTypedIRInterfacePlanner(&IRProgram{Types:make([]IRType,1)})
    spec:=typedIRFmtSpec{verb:'v',flags:irFmtSharp,width:-1,precision:-1}
    domain:=&typedIRFmtDomain{q:q,plan:&typedIRStdCallPlan{kind:typedIRStdPrintf},spec:&spec}
    if err:=domain.concreteFormatted(pkg.Scope().Lookup("Plain").Type(),0);err!=nil{
        t.Fatal("ordinary checked static Go-syntax record refused",err)
    }
    for _,name:=range []string{"Custom","Nested"}{
        if err:=domain.concreteFormatted(pkg.Scope().Lookup(name).Type(),0);err==nil{
            t.Fatalf("unimplemented GoStringer syntax admitted for actual %s",name)
        }
    }
}

func TestTypedIRNativeFmtPossibleNilPointerMethodRefuses(t *testing.T){
    pkg,info,file:=typedIRInterfaceCheckFile(t,"example/nil_format",`package nil_format
type Number int
func (n Number) String() string { return "number" }
`)
    n:=pkg.Scope().Lookup("Number").Type()
    pointer:=types.NewPointer(n)
    build:=func(nonNil bool)(*typedIRInterfacePlanner,*IRFunction,IRInstr,*typedIRStdCallPlan){
        p:=&IRProgram{Types:make([]IRType,1),Symbols:[]IRSymbol{{},{ID:1,Kind:IRSymbolVar}},
            Packages:[]IRPackage{{},{ID:1,Source:&Package{Type:pkg,Info:info,Files:[]*ast.File{file}}}},
            packageIDs:map[*types.Package]IRPackageID{pkg:1}}
        q:=newTypedIRInterfacePlanner(p)
        method:=types.NewMethodSet(pointer).Lookup(nil,"String")
        id,err:=q.methodID(method.Obj().(*types.Func),typedIRSignatureWithoutReceiver(method.Type()))
        if err!=nil{t.Fatal(err)}
        ptrID:=p.TypeID(pointer);nID:=p.TypeID(n)
        any:=types.Universe.Lookup("any").Type()
        anyID:=p.TypeID(any);sliceID:=p.TypeID(types.NewSlice(any))
        p.Symbols[1].Type=nID
        f:=&IRFunction{Values:make([]IRValue,1),Places:[]IRPlace{{},{ID:1,Kind:IRPlaceSymbol,Symbol:1,Type:nID}},Blocks:make([]IRBlock,2),Locals:[]IRSymbolID{1}}
        raw:=f.NewValue(ptrID,IRSpan{});box:=f.NewValue(anyID,IRSpan{});pack:=f.NewValue(sliceID,IRSpan{})
        source:=IRInstr{Op:IRZero,Results:[]IRValueID{raw},Type:ptrID}
        if nonNil{source=IRInstr{Op:IRAddress,Places:[]IRPlaceID{1},Results:[]IRValueID{raw},Type:ptrID}}
        call:=IRInstr{Op:IRCall,Inputs:[]IRValueID{pack}}
        f.Blocks[1]=IRBlock{ID:1,Instrs:[]IRInstr{source,
            {Op:IRBox,Inputs:[]IRValueID{raw},Results:[]IRValueID{box},Type:anyID},
            {Op:IRComposite,Inputs:[]IRValueID{box},Results:[]IRValueID{pack},Type:sliceID,CompositeKeys:[][]int{{0}},Index:1},call}}
        return q,f,call,&typedIRStdCallPlan{kind:typedIRStdPrintln,stringer:id}
    }
    q,f,call,plan:=build(false)
    if err:=q.proveNativeFmtDomain(f,call,plan);err==nil{t.Fatal("possible nil pointer value-receiver wrapper admitted without Go fmt panic boundary")}
    q,f,call,plan=build(true)
    if err:=q.proveNativeFmtDomain(f,call,plan);err!=nil{t.Fatal("ordinary known nonnil pointer Stringer must remain supported",err)}
}

func TestTypedIRPromotedInterfaceMethodExpressionDemand(t *testing.T){
    _,info:=typedIRInterfaceCheck(t,"example/promoted_interface_expression",`package promoted_interface_expression
type I interface { Add(int) int }
type Wrap struct { I }
func f(){ _=Wrap.Add; _=(*Wrap).Add }
`)
    p:=&IRProgram{Types:make([]IRType,1),Symbols:make([]IRSymbol,1)}
    f:=&IRFunction{Values:make([]IRValue,1),Blocks:[]IRBlock{{},{ID:1}}}
    for _,sel:=range info.Selections{
        if sel.Kind()!=types.MethodExpr{continue}
        path:=sel.Index()
        if len(path)!=2{t.Fatal("expected actual embedded interface path")}
        method,_:=sel.Obj().(*types.Func);if method==nil{t.Fatal("missing checked method expression Func")}
        id:=IRSymbolID(len(p.Symbols));p.Symbols=append(p.Symbols,IRSymbol{ID:id,Object:method,Kind:IRSymbolFunc})
        result:=f.NewValue(p.TypeID(sel.Type()),IRSpan{})
        f.Blocks[1].Instrs=append(f.Blocks[1].Instrs,IRInstr{Op:IRMethodRef,Symbol:id,Results:[]IRValueID{result},FieldPath:append([]int(nil),path[:len(path)-1]...)})
    }
    if len(f.Blocks[1].Instrs)!=2{t.Fatal("missing actual value/pointer outer method expressions")}
    p.Functions=[]*IRFunction{f}
    q,err:=prepareTypedIRInterfaces(p);if err!=nil{t.Fatal(err)}
    if len(q.demanded)!=1{t.Fatalf("outer record method expressions must demand the same reached embedded interface method: %v",q.demanded)}
}

func TestTypedIRFmtCanonicalReflectionTypeSpelling(t *testing.T){
    // Real checked source aliases can occur inside unnamed composites,
    // not just as a top-level alias. The native reflection oracle uses
    // ordinary values and the exact same Go type structure.
    pkg,_:=typedIRInterfaceCheck(t,"example/reflection_spelling",`package compiler
type Octet = byte
type Codepoint = rune
type reflectionSpellingNamed int
type NamedAlias = reflectionSpellingNamed
var PlainByte Octet
var PlainRune Codepoint
var ByteSlice []Octet
var RuneArray [2]Codepoint
var BytePointer *Octet
var Nested map[Octet]*[2]Codepoint
var Canonical map[uint8]*[2]int32
var Named NamedAlias
var NamedSlice []NamedAlias
`)
    type reflectionSpellingNamed int
    rows:=[]struct{varName string;native reflect.Type}{
        {"PlainByte",reflect.TypeOf(byte(0))},
        {"PlainRune",reflect.TypeOf(rune(0))},
        {"ByteSlice",reflect.TypeOf([]byte{})},
        {"RuneArray",reflect.TypeOf([2]rune{})},
        {"BytePointer",reflect.TypeOf(new(byte))},
        {"Nested",reflect.TypeOf(map[byte]*[2]rune{})},
        {"Canonical",reflect.TypeOf(map[uint8]*[2]int32{})},
        {"Named",reflect.TypeOf(reflectionSpellingNamed(0))},
        {"NamedSlice",reflect.TypeOf([]reflectionSpellingNamed{})},
    }
    q:=newTypedIRInterfacePlanner(&IRProgram{Types:make([]IRType,1)})
    var nested *typedIRDynamicType
    for _,row:=range rows{
        typ:=pkg.Scope().Lookup(row.varName).Type()
        want:=row.native.String()
        spelled,ok:=typedIRFmtTypeSpelling(typ)
        if !ok||spelled!=want{t.Fatalf("%s: canonical type spelling %q, want %q",row.varName,spelled,want)}
        desc,err:=q.concrete(typ)
        if err!=nil{t.Fatal(err)}
        if desc.Name!=want{t.Fatalf("%s: descriptor type spelling %q, want %q",row.varName,desc.Name,want)}
        if row.varName=="Nested"{nested=desc}
        if row.varName=="Canonical"&&desc!=nested{t.Fatal("nested aliases must reuse the same canonical dynamic type descriptor")}
    }
}

func TestTypedIRStockBoundSignatureCanonicalInterning(t *testing.T){
    _,info:=typedIRInterfaceCheck(t,"example/bound_signature",`package bound_signature
type Number int
func (Number) Decode([]byte) uint32 { return 0 }
type Cursor struct{}
func (*Cursor) Read([]byte) (int,error) { return 0,nil }
func f(n Number,c *Cursor){ _=n.Decode; _=c.Read }
`)
    p:=&IRProgram{Types:make([]IRType,1)}
    count:=0
    for _,selection:=range info.Selections{
        if selection.Kind()!=types.MethodVal{continue}
        method,_:=selection.Obj().(*types.Func)
        if method==nil{t.Fatal("missing actual checked method")}
        declared,_:=method.Type().(*types.Signature)
        if declared==nil||declared.Recv()==nil{t.Fatal("missing actual declared receiver")}
        bound:=typedIRSignatureWithoutReceiver(selection.Type())
        if bound==nil{t.Fatal("missing actual receiver-free bound signature")}
        // Register the method declaration before the bound callable.
        // The canonical IR type must reuse its Go signature identity,
        // even when the retained metadata still has a receiver.
        id:=p.TypeID(declared)
        if p.TypeID(bound)!=id{t.Fatal("bound method changed canonical signature identity")}
        retained,_:=p.Types[id].Go.(*types.Signature)
        if retained==nil||retained.Recv()==nil{t.Fatal("missing retained method metadata")}
        if !typedIRStockBoundSignatureMatches(retained,declared){t.Fatal("canonical callable rejected because the shared signature retains a receiver")}
        wrong:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),bound.Results(),bound.Variadic())
        if typedIRStockBoundSignatureMatches(wrong,declared){t.Fatal("different callable arguments admitted")}
        count++
    }
    if count!=2{t.Fatalf("expected actual value and pointer method selections: %d",count)}
}
