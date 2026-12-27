package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "math"
    "reflect"
)

// The actual checked layout queries are target Go ABI intrinsics.
// Their operands are type-checked but not evaluated, even in an
// originally variable-size generic function. This does not authorize
// any unsafe pointer conversion, field load, memory or address operation.
type typedIRGoLayoutOp uint8
const (
    typedIRGoSizeof typedIRGoLayoutOp=iota+1
    typedIRGoAlignof
    typedIRGoOffsetof
)

// Share recognition across lowering, reachable-call/capture discovery
// and the actual selected source import census. An alias of the
// package or a checked dot import can designate the same builtin;
// another function or merely similar syntax cannot.
func typedIRGoLayoutCall(p *Package,n *ast.CallExpr)(typedIRGoLayoutOp,bool) {
    if p==nil||p.Info==nil||n==nil||len(n.Args)!=1||n.Ellipsis.IsValid(){
        return 0,false
    }
    var obj types.Object
    switch fun:=ast.Unparen(n.Fun).(type){
    case *ast.Ident:
        obj=p.Info.Uses[fun]
    case *ast.SelectorExpr:
        id,_:=ast.Unparen(fun.X).(*ast.Ident)
        if id==nil{return 0,false}
        qualifier,_:=p.Info.Uses[id].(*types.PkgName)
        if qualifier==nil||qualifier.Imported()!=types.Unsafe||p.Info.Selections[fun]!=nil{return 0,false}
        obj=p.Info.Uses[fun.Sel]
    default:return 0,false
    }
    builtin,ok:=obj.(*types.Builtin)
    if !ok||builtin.Pkg()!=types.Unsafe{return 0,false}
    result:=p.Info.TypeOf(n)
    if result==nil||!types.Identical(result,types.Typ[types.Uintptr]){return 0,false}
    switch obj{
    case types.Unsafe.Scope().Lookup("Sizeof"):return typedIRGoSizeof,true
    case types.Unsafe.Scope().Lookup("Alignof"):return typedIRGoAlignof,true
    case types.Unsafe.Scope().Lookup("Offsetof"):return typedIRGoOffsetof,true
    }
    return 0,false
}

// Go's layout is variable only through direct array/struct storage
// and actual type parameters. Fixed descriptors do not charge their
// referents; do not walk recursive pointee or container payloads. Reject
// a still unresolved direct type parameter or impossible value shape
// rather than asking gc Sizes to compute a nonconcrete layout.
type typedIRGoLayoutConcreteTraversal struct{
    active map[types.Type]bool
    complete map[types.Type]bool
    expanded int
}

func typedIRGoLayoutConcrete(t types.Type,active map[types.Type]bool)bool{
    if active==nil{active=map[types.Type]bool{}}
    return (&typedIRGoLayoutConcreteTraversal{active:active,complete:map[types.Type]bool{}}).visit(t)
}

func(v *typedIRGoLayoutConcreteTraversal) visit(t types.Type)(accepted bool){
    if v==nil||t==nil{return false}
    t=types.Unalias(t)
    if v.active[t]{return false}
    if v.complete[t]{return true}
    v.expanded++
    v.active[t]=true
    defer func(){delete(v.active,t);if accepted{v.complete[t]=true}}()
    switch x:=t.(type){
    case *types.Named:
        return v.visit(x.Underlying())
    case *types.Basic:
        return x.Kind()!=types.Invalid&&x.Info()&types.IsUntyped==0
    case *types.Array:
        return x.Len()>=0&&v.visit(x.Elem())
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{
            field:=x.Field(j)
            if field==nil||!v.visit(field.Type()){return false}
        }
        return true
    case *types.Pointer,*types.Slice,*types.Map,*types.Chan,*types.Signature:
        return true
    case *types.Interface:
        return x.IsMethodSet()
    }
    return false
}

// Reuse only exact authoritative target layout results in one checked
// source graph transaction. This does not substitute a new ABI, bound
// the first opaque stock Sizes call, or share results across targets.
// Concrete checked types and completed synthetic nominal rows are
// immutable when their actual layout is requested.
type typedIRGoLayoutMemo struct{
    authority types.Sizes
    widths map[types.Type]int64
    alignments map[types.Type]int64
    offsets map[*types.Struct][]int64
    sizeCalls,alignCalls,offsetCalls int
}

func newTypedIRGoLayoutMemo(sizes types.Sizes)*typedIRGoLayoutMemo{
    if sizes==nil{return nil}
    return &typedIRGoLayoutMemo{authority:sizes,widths:map[types.Type]int64{},
        alignments:map[types.Type]int64{},offsets:map[*types.Struct][]int64{}}
}

func(m *typedIRGoLayoutMemo) matches(sizes types.Sizes)bool{
    if m==nil||m.authority==nil||sizes==nil{return false}
    actual:=reflect.TypeOf(sizes)
    return actual==reflect.TypeOf(m.authority)&&actual.Comparable()&&sizes==m.authority
}

func typedIRGoLayoutMemoFor(sizes types.Sizes,memo *typedIRGoLayoutMemo)*typedIRGoLayoutMemo{
    if memo.matches(sizes){return memo}
    return newTypedIRGoLayoutMemo(sizes)
}

func(m *typedIRGoLayoutMemo) sizeof(t types.Type)int64{
    key:=types.Unalias(t)
    if width,ok:=m.widths[key];ok{return width}
    m.sizeCalls++
    width:=m.authority.Sizeof(t)
    m.widths[key]=width
    return width
}
func(m *typedIRGoLayoutMemo) alignof(t types.Type)int64{
    key:=types.Unalias(t)
    if align,ok:=m.alignments[key];ok{return align}
    m.alignCalls++
    align:=m.authority.Alignof(t)
    m.alignments[key]=align
    return align
}
func typedIRCopyLayoutOffsets(values []int64)[]int64{
    if values==nil{return nil}
    out:=make([]int64,len(values));copy(out,values);return out
}
func(m *typedIRGoLayoutMemo) offsetsof(record *types.Struct,fields []*types.Var)[]int64{
    exact:=record!=nil&&record.NumFields()==len(fields)
    if exact{for j,f:=range fields{if f!=record.Field(j){exact=false;break}}}
    if exact{if offsets,ok:=m.offsets[record];ok{return typedIRCopyLayoutOffsets(offsets)}}
    m.offsetCalls++
    offsets:=m.authority.Offsetsof(fields)
    if exact{m.offsets[record]=typedIRCopyLayoutOffsets(offsets)}
    return offsets
}

func typedIRGoLayoutOffset(p *Package,n *ast.CallExpr,sizes types.Sizes,
    actual func(types.Type)(types.Type,error))(int64,error){
    return typedIRGoLayoutOffsetMemo(p,n,typedIRGoLayoutMemoFor(sizes,nil),actual)
}

func typedIRGoLayoutOffsetMemo(p *Package,n *ast.CallExpr,memo *typedIRGoLayoutMemo,
    actual func(types.Type)(types.Type,error))(int64,error){
    bad:=func()(int64,error){return 0,fmt.Errorf("unproved actual Go Offsetof field path")}
    if memo==nil{return bad()}
    arg,_:=ast.Unparen(n.Args[0]).(*ast.SelectorExpr)
    if arg==nil{return bad()}
    selection:=p.Info.Selections[arg]
    if selection==nil||selection.Kind()!=types.FieldVal||selection.Indirect()||
        selection.Recv()==nil||len(selection.Index())==0{return bad()}
    selected,_:=selection.Obj().(*types.Var)
    if selected==nil||!selected.IsField(){return bad()}
    sourceBase:=p.Info.TypeOf(arg.X)
    if sourceBase==nil{return bad()}
    root,err:=actual(selection.Recv())
    if err!=nil{return 0,err}
    base,err:=actual(sourceBase)
    if err!=nil{return 0,err}
    if root==nil||base==nil{return bad()}
    // For this special builtin the actual Go checker records selection
    // Recv as derefStructPtr(original selector base). Only this root
    // pointer step is allowed, and it is a type projection, no load.
    if ptr,ok:=types.Unalias(base).Underlying().(*types.Pointer);ok{
        if _,record:=types.Unalias(ptr.Elem()).Underlying().(*types.Struct);record{
            base=ptr.Elem()
        }
    }
    if !types.Identical(base,root)||!typedIRGoLayoutConcrete(root,map[types.Type]bool{}){
        return bad()
    }
    current:=root
    var offset int64
    path:=selection.Index()
    for depth,index:=range path{
        record,_:=types.Unalias(current).Underlying().(*types.Struct)
        if record==nil||index<0||index>=record.NumFields(){return bad()}
        fields:=make([]*types.Var,record.NumFields())
        for j:=range fields{fields[j]=record.Field(j)}
        offsets:=memo.offsetsof(record,fields)
        if len(offsets)!=len(fields)||offsets[index]<0||offsets[index]>math.MaxInt64-offset{
            return 0,fmt.Errorf("Go Offsetof target layout overflows")
        }
        offset+=offsets[index]
        field:=fields[index]
        if depth+1<len(path){
            // The Go checker rejects promoted field traversal through
            // embedded pointer fields. Preserve its actual value-only
            // path and never follow an address here.
            if !field.Embedded(){return bad()}
            if _,ok:=types.Unalias(field.Type()).Underlying().(*types.Struct);!ok{return bad()}
            current=field.Type()
            continue
        }
        selectedType,err:=actual(selected.Type())
        if err!=nil{return 0,err}
        sourceType:=p.Info.TypeOf(arg)
        if sourceType==nil{return bad()}
        expressionType,err:=actual(sourceType)
        if err!=nil{return 0,err}
        if selectedType==nil||expressionType==nil||field.Id()!=selected.Id()||
            field.Embedded()!=selected.Embedded()||
            !types.Identical(field.Type(),selectedType)||!types.Identical(field.Type(),expressionType){
            return bad()
        }
    }
    return offset,nil
}

// This returns a target uintptr value for the existing IRConst route;
// it does not make the original generic Go expression a language
// constant or infer types from a Rust representation. Sizes is the exact
// types.Config.Sizes authority supplied by the actual loader checker.
func typedIRGoLayoutValue(p *Package,n *ast.CallExpr,op typedIRGoLayoutOp,sizes types.Sizes,
    uintptrBits int,actual func(types.Type)(types.Type,error))(constant.Value,error){
    return typedIRGoLayoutValueMemo(p,n,op,sizes,uintptrBits,actual,nil)
}

func typedIRGoLayoutValueMemo(p *Package,n *ast.CallExpr,op typedIRGoLayoutOp,sizes types.Sizes,
    uintptrBits int,actual func(types.Type)(types.Type,error),memo *typedIRGoLayoutMemo)(constant.Value,error){
    bad:=func()(constant.Value,error){return nil,fmt.Errorf("unproved actual checked Go layout intrinsic")}
    checked,ok:=typedIRGoLayoutCall(p,n)
    if !ok||checked!=op||sizes==nil||actual==nil||(uintptrBits!=32&&uintptrBits!=64)||
        sizes.Sizeof(types.Typ[types.Uintptr])*8!=int64(uintptrBits)||
        sizes.Sizeof(types.Typ[types.Int])*8!=int64(uintptrBits){return bad()}
    fits:=func(value uint64)bool{return uintptrBits==64||value<=math.MaxUint32}
    // C preserves the actual checker constant before dispatch; retain
    // the same exact value if a shared caller queries it directly.
    if value:=p.Info.Types[n].Value;value!=nil{
        if value.Kind()!=constant.Int{return bad()}
        u,ok:=constant.Uint64Val(value)
        if !ok||!fits(u){return bad()}
        return value,nil
    }
    memo=typedIRGoLayoutMemoFor(sizes,memo)
    var value int64
    var err error
    if op==typedIRGoOffsetof{
        value,err=typedIRGoLayoutOffsetMemo(p,n,memo,actual)
        if err!=nil{return nil,err}
    }else{
        checkedType:=p.Info.TypeOf(ast.Unparen(n.Args[0]))
        if checkedType==nil{return bad()}
        t,err:=actual(checkedType)
        if err!=nil{return nil,err}
        if t==nil{return bad()}
        t=types.Default(t)
        if !typedIRGoLayoutConcrete(t,map[types.Type]bool{}){return bad()}
        switch op{
        case typedIRGoSizeof:value=memo.sizeof(t)
        case typedIRGoAlignof:
            value=memo.alignof(t)
            if value<1{return bad()}
        default:return bad()
        }
    }
    if value<0||!fits(uint64(value)){return nil,fmt.Errorf("checked Go layout does not fit target uintptr")}
    return constant.MakeUint64(uint64(value)),nil
}
