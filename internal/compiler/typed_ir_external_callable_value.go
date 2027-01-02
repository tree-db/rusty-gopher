package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

// Generic formation of a checked canonical imported receiverless callable
// value. This is not operation, effect, startup or provider authority.
// The ordinary callable ABI transfers the formed value; no provider-specific
// argument/return/slot forwarding or generated local function is introduced.
// A provider must separately own the actual selected stock body/kernel and
// authenticate its complete uses, profile and startup.
type typedIRExternalCallableValueFormation struct {
    reference *typedIRCheckedExternalFunctionReferenceSite
    lexical *ast.Ident
    object types.Object
}
func typedIRExternalCallableLexicalBinding(source *Package,id *ast.Ident,obj types.Object)bool{
    if source==nil||source.Type==nil||source.Info==nil||id==nil||obj==nil{return false}
    v:=reflect.ValueOf(obj)
    if v.Kind()!=reflect.Ptr||v.IsNil()||id.Name!=obj.Name()||source.Info.Uses[id]!=obj{return false}
    scope:=source.Type.Scope().Innermost(id.Pos())
    if scope==nil{return false}
    _,live:=scope.LookupParent(id.Name,id.Pos())
    return live==obj
}
func typedIRCheckedExternalCallableValueFormation(b *typedIRInstanceBindings,f *IRFunction,block IRBlockID,index int,origin *types.Func)(*typedIRExternalCallableValueFormation,error){
    if origin==nil||origin.Pkg()==nil||origin.Origin()!=origin||origin.Pkg().Scope().Lookup(origin.Name())!=origin{
        return nil,fmt.Errorf("missing actual canonical imported callable value origin")
    }
    ref,err:=typedIRCheckedDirectDependencyFunctionReference(b,f,block,index,origin)
    if err!=nil{return nil,err}
    if ref==nil||ref.source==nil||ref.source.Info==nil||ref.origin!=origin||
        checkTypedIRStockExternalInstance(b.Program,b,ref.instruction)!=nil{
        return nil,fmt.Errorf("different actual canonical imported callable value")
    }
    var id *ast.Ident
    var obj types.Object
    switch x:=ast.Unparen(ref.expression).(type){
    case *ast.Ident:
        id,obj=x,origin
    case *ast.SelectorExpr:
        if x.Sel==nil||x.Sel!=ref.use||x.Sel.Name!=origin.Name()||ref.source.Info.Uses[x.Sel]!=origin{
            return nil,fmt.Errorf("different actual imported callable value selector")
        }
        id,_=ast.Unparen(x.X).(*ast.Ident)
        if id==nil{return nil,fmt.Errorf("missing actual imported callable qualifier")}
        pkgName,_:=ref.source.Info.Uses[id].(*types.PkgName)
        if pkgName==nil||pkgName.Pkg()!=ref.source.Type||pkgName.Imported()!=origin.Pkg(){
            return nil,fmt.Errorf("different actual imported callable qualifier")
        }
        obj=pkgName
    default:return nil,fmt.Errorf("different actual imported callable expression")
    }
    if !typedIRExternalCallableLexicalBinding(ref.source,id,obj){
        return nil,fmt.Errorf("different actual lexical imported callable binding")
    }
    return &typedIRExternalCallableValueFormation{ref,id,obj},nil
}
func(a *typedIRExternalCallableValueFormation)same(b *typedIRExternalCallableValueFormation)bool{
    return a!=nil&&b!=nil&&a.reference!=nil&&a.reference.same(b.reference)&&a.lexical==b.lexical&&a.object==b.object
}

// Explicit first effectful callable route limitation: an ordinary
// synchronous program, not a promise to reproduce concurrency/intermediate
// effects or unwind timing. This checks actual selected physical bodies,
// independently of operation spelling and of the caller's source shape.
func typedIRExternalCallableValueSynchronousProgram(p *IRProgram)bool{
    if p==nil{return false}
    for _,f:=range p.Functions{
        if f==nil{return false}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            switch i.Op{
            case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer:return false
            }
        }}
    }
    return true
}

// Render a direct ordinary function carrier after the provider has
// revalidated its exact formation, kernel and complete owner roster.
// The body receives the actual ordinary sampled ABI argument names.
// No source text, arbitrary executable path, special transfer or provider
// selection is inferred here.
func typedIRRenderExternalCallableValue(e irRustEmitter,i IRInstr,site *typedIRExternalCallableValueFormation,kernel func([]string)(string,error))(string,error){
    if site==nil||site.reference==nil||kernel==nil{return "",fmt.Errorf("missing prepared imported callable value")}
    ref:=site.reference
    if e.p!=ref.program||e.fn!=ref.caller||!reflect.DeepEqual(ref.instruction,i){
        return "",irUnsupported(i.Span,"different prepared imported callable occurrence")
    }
    typ,ok,err:=e.callableSignature(ref.typ)
    if err!=nil{return "",err}
    if !ok||typ.Variadic||!typedIRManualSameTypeIDs(typ.Params,ref.params)||!typedIRManualSameTypeIDs(typ.Results,ref.results){
        return "",irUnsupported(i.Span,"different prepared imported callable ABI")
    }
    args,pattern,err:=e.callableClosureArgs(typ)
    if err!=nil{return "",err}
    if len(args)!=len(ref.params){return "",irUnsupported(i.Span,"different imported callable argument roster")}
    body,err:=kernel(args)
    if err!=nil{return "",err}
    if body==""{return "",irUnsupported(i.Span,"missing imported callable kernel")}
    return e.callableAssign(i,"crate::go_callable::Func::direct(|"+pattern+"| "+body+")")
}
