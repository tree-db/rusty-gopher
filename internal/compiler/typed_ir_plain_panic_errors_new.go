package compiler

import(
    "go/ast"
    "go/constant"
    "go/types"
    "reflect"
)

// A canonical direct literal errors.New call has no generated
// callback. This receipt authorizes only the opaque constructor import
// in the existing whole ordinary no-unwind graph, not arbitrary errors
// operations, dynamic error methods, initialization or recovery.
func typedIRPlainPanicErrorsNewLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||
        imported.Path()!="errors"||!imported.Complete()||!q.ownsStandardImport(source,imported)||
        q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil{return false}
    actual,err:=q.actualStockPackage("errors")
    if err!=nil||actual!=imported{return false}
    origin,ok:=imported.Scope().Lookup("New").(*types.Func)
    if !ok||origin==nil||origin.Origin()!=origin||origin.Pkg()!=imported{return false}
    sig,_:=origin.Type().(*types.Signature)
    if !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Universe.Lookup("error").Type()}){return false}
    b:=q.familyBindings
    active:=false
    for _,f:=range p.Functions{
        src,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
        if src==nil||src.Type==nil||src.Info==nil||inst==nil{return false}
        // The lexical inverse is per actual entered instance/frame.
        // A missing direct constructor, alternate source use or nested
        // callable cannot borrow another entered function's receipt.
        calls:=map[*ast.CallExpr]*ast.Ident{}
        uses:=map[*ast.Ident]bool{}
        for _,root:=range roots{
            if root==nil{continue}
            ast.Inspect(root,func(n ast.Node)bool{
                switch x:=n.(type){
                case *ast.CallExpr:
                    var id *ast.Ident
                    switch callee:=ast.Unparen(x.Fun).(type){
                    case *ast.Ident:id=callee
                    case *ast.SelectorExpr:id=callee.Sel
                    }
                    if id==nil||src.Info.Uses[id]!=origin{return true}
                    owner,_:=typedIRMethodSiteSourceOwner(b,f,x)
                    if owner==src{calls[x]=id}
                case *ast.Ident:
                    obj:=src.Info.Uses[x]
                    if obj==nil||obj.Pkg()!=imported{return true}
                    owner,_:=typedIRMethodSiteSourceOwner(b,f,x)
                    if owner==src{uses[x]=true}
                }
                return true
            })
        }
        if len(calls)!=len(uses){return false}
        for x,id:=range calls{
            if !uses[id]||x.Ellipsis.IsValid()||len(x.Args)!=1{return false}
            lit,ok:=ast.Unparen(x.Args[0]).(*ast.BasicLit)
            if !ok{return false}
            tv:=src.Info.Types[lit]
            if tv.Type==nil||tv.Value==nil||tv.Value.Kind()!=constant.String||
                !types.AssignableTo(tv.Type,types.Typ[types.String]){return false}
        }
        for _,place:=range f.Places[1:]{
            if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols){
                obj:=p.Symbols[place.Symbol].Object
                if obj!=nil&&obj.Pkg()==imported{return false}
            }
        }
        seen:=map[*ast.CallExpr]bool{}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if obj==nil||obj.Pkg()!=imported{continue}
            if obj!=origin||i.Op!=IRCall||len(i.Inputs)!=1||len(i.Results)!=1||
                q.stock.checkExternalInstance(i)!=nil{return false}
            site,err:=typedIRCheckedDirectDependencyFunctionCall(b,f,block.ID,j,origin)
            if err!=nil||site==nil||site.source!=src||site.expression==nil||
                calls[site.expression]==nil||seen[site.expression]||j<1||
                !q.ownsStandardImport(src.Type,imported){return false}
            plan,err:=q.standardInterfaceCall(i.Symbol)
            if err!=nil||plan==nil||plan.kind!=typedIRStdErrorNew{return false}
            key:=typedIRRecoverSite{owner:f,block:block.ID,index:j}
            if !typedIRRecoverSampledScalarValues(p,f,key,i.Inputs,site.expression.Args,[]types.Type{types.Typ[types.String]}){return false}
            lit:=ast.Unparen(site.expression.Args[0]).(*ast.BasicLit)
            value:=i.Inputs[0]
            // The existing scalar receipt checked the constant value.
            // Independently require its complete physical envelope.
            producer:=block.Instrs[j-1]
            producer.Constant=nil
            if !reflect.DeepEqual(producer,IRInstr{Op:IRConst,Type:f.Values[value].Type,Span:p.SpanNode(lit),
                Results:[]IRValueID{value}}){return false}
            seen[site.expression]=true
            if src.Type==source{active=true}
        }}
        if len(seen)!=len(calls){return false}
    }
    return active
}
