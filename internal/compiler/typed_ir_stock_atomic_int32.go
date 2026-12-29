package compiler

// Direct canonical int32 atomics use a checked shared zero global
// carrier or a private scalar value field. No general pointer or
// synchronization authority is inferred from a stock function name.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

type typedIRAtomicInt32Site struct {
    call *ast.CallExpr
    op, address IRInstr
    root, field IRPlace
    global bool
    addressSite typedIRRecoverSite
}

type typedIRAtomicInt32Plan struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    stock *types.Package
    globals map[IRSymbolID]bool
    calls map[typedIRRecoverSite]typedIRAtomicInt32Site
    addresses map[typedIRRecoverSite]typedIRAtomicInt32Site
    roots map[*IRFunction]map[IRSymbolID]bool
    values map[*IRFunction]map[IRValueID]bool
}
func(q *typedIRAtomicInt32Plan) root(id IRSymbolID)bool{return q!=nil&&q.globals[id]}
func(q *typedIRAtomicInt32Plan) workerRoot(f *IRFunction,id IRSymbolID)bool{return q!=nil&&q.root(id)&&q.roots[f][id]}
func(q *typedIRAtomicInt32Plan) globalValue(f *IRFunction,id IRValueID)bool{return q!=nil&&q.values[f][id]}
func(q *typedIRAtomicInt32Plan) ownsFrame(f *IRFunction)bool{return q!=nil&&len(q.values[f])!=0}
func(q *typedIRAtomicInt32Plan) ownsInstruction(f *IRFunction,b IRBlockID,j int,i IRInstr)bool{
    if q==nil{return false};k:=typedIRRecoverSite{owner:f,block:b,index:j}
    if s,ok:=q.calls[k];ok{return reflect.DeepEqual(s.op,i)&&typedIRRecoverExactInstruction(q.program,k,i)}
    if s,ok:=q.addresses[k];ok{return reflect.DeepEqual(s.address,i)&&typedIRRecoverExactInstruction(q.program,k,i)}
    return false
}
func(q *typedIRAtomicInt32Plan) name(obj types.Object)string{
    if q==nil||obj==nil||obj.Pkg()!=q.stock||q.stock.Scope().Lookup(obj.Name())!=obj{return ""}
    if obj.Name()=="LoadInt32"||obj.Name()=="StoreInt32"{return obj.Name()};return ""
}
func typedIRAtomicInt32ScalarRecord(t types.Type)bool{
    if t==nil{return false}
    s,ok:=t.Underlying().(*types.Struct);if !ok||s.NumFields()==0{return false}
    for j:=0;j<s.NumFields();j++{if s.Field(j).Embedded()||!types.Identical(s.Field(j).Type(),types.Typ[types.Int32]){return false}}
    return true
}
func typedIRAtomicInt32Value(p *IRProgram,f *IRFunction,id IRValueID,t types.Type)bool{
    return id!=0&&int(id)<len(f.Values)&&f.Values[id].Type!=0&&int(f.Values[id].Type)<len(p.Types)&&types.Identical(p.Types[f.Values[id].Type].Go,t)
}
func typedIRAtomicInt32Prepare(q *typedIRAtomicUint64Provider)(*typedIRAtomicInt32Plan,error){
    if q==nil||q.stock==nil{return nil,nil}
    p,b:=q.program,q.bindings
    a:=&typedIRAtomicInt32Plan{program:p,bindings:b,stock:q.stock,globals:map[IRSymbolID]bool{},calls:map[typedIRRecoverSite]typedIRAtomicInt32Site{},addresses:map[typedIRRecoverSite]typedIRAtomicInt32Site{},roots:map[*IRFunction]map[IRSymbolID]bool{},values:map[*IRFunction]map[IRValueID]bool{}}
    active:=false
    for _,f:=range p.Functions{if f==nil{continue};for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{if a.name(q.symbol(i.Symbol))!=""{active=true}}}}
    if !active{return nil,nil}
    bad:=func()(*typedIRAtomicInt32Plan,error){return nil,fmt.Errorf("direct int32 atomic requires exact checked private scalar field or zero shared global storage")}
    if !typedIRChannelOrdinaryOwnership(p)||p.archiveSource!=nil||len(p.Packages)!=2||p.Entry==0||p.IntBits!=64||b==nil||b.Program!=p||b.Graph==nil||
        len(p.TestRoots)!=0||p.TestingPackage!=nil||len(p.Packages[1].InitFuncs)!=0{return bad()}
    pkg:=p.Packages[1].Source
    if pkg==nil||pkg.Info==nil||pkg.Type==nil{return bad()}
    for _,dep:=range pkg.Type.Imports(){if dep!=q.stock&&dep.Path()!="sync"{return bad()}}
    actual:=map[IRSpan]*ast.CallExpr{}
    allowedFun:=map[*ast.Ident]bool{}
    sourceOwners:=map[*ast.CallExpr]*IRFunction{}
    for _,f:=range p.Functions{
        if f==nil{return bad()}
        if f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0{return bad()}
        if f.Body==nil||f.Decl==nil{continue}
        clean:=true
        ast.Inspect(f.Body,func(n ast.Node)bool{
            switch x:=n.(type){
            case *ast.FuncLit,*ast.DeferStmt:clean=false;return false
            case *ast.CallExpr:
                sel,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);if !ok{return true}
                obj:=pkg.Info.Uses[sel.Sel];if a.name(obj)==""{return true}
                id,ok:=sel.X.(*ast.Ident);pn,_:=pkg.Info.Uses[id].(*types.PkgName)
                span:=p.SpanNode(x)
                if !ok||pn==nil||pn.Imported()!=a.stock||actual[span]!=nil{clean=false;return false}
                actual[span]=x;sourceOwners[x]=f;allowedFun[sel.Sel]=true
            }
            return true
        })
        if !clean{return bad()}
    }
    for id,obj:=range pkg.Info.Uses{if obj!=nil&&obj.Pkg()==a.stock&&!allowedFun[id]{return bad()}}
    allowedGlobal:=map[*ast.Ident]bool{}
    allowedPlaces:=map[*IRFunction]map[IRPlaceID]bool{}
    localRoots:=map[*IRFunction]map[IRSymbolID]bool{}
    int32Type:=types.Typ[types.Int32];ptr:=types.NewPointer(int32Type)
    for _,f:=range p.Functions{
        frame:=typedIRSharedDynamicFrameFor(f)
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            name:=a.name(q.symbol(i.Symbol));if name==""{continue}
            call:=actual[i.Span];if call==nil||sourceOwners[call]!=f||frame==nil{return bad()};delete(actual,i.Span)
            obj,_:=q.symbol(i.Symbol).(*types.Func);if obj==nil{return bad()};sig,_:=obj.Type().(*types.Signature)
            params,results:=[]types.Type{ptr},[]types.Type{int32Type}
            if name=="StoreInt32"{params=append(params,int32Type);results=nil}
            ref,ok:=b.Graph.Resolve(f.Instance,call.Fun);instance:=b.Graph.Instance(i.Instance)
            if obj==nil||sig==nil||obj.Origin()!=obj||!ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=obj||ref.Instance!=i.Instance||instance==nil||!instance.External||
                instance.Origin!=obj||b.functions[i.Instance]!=i.Symbol||!irStdSignature(sig,false,params,results)||
                i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||i.Closure!=0||len(i.Places)!=0||len(i.FieldPath)!=0||
                i.Ellipsis||i.Spread||call.Ellipsis.IsValid()||len(call.Args)!=len(params)||len(i.Inputs)!=len(params)||
                len(i.Results)!=0&&len(i.Results)!=len(results)||i.Type==0||int(i.Type)>=len(p.Types)||!typedIRStockBoundSignatureMatches(p.Types[i.Type].Go,sig){return bad()}
            for z,v:=range i.Inputs{if !typedIRAtomicInt32Value(p,f,v,params[z]){return bad()}}
            for z,v:=range i.Results{if !typedIRAtomicInt32Value(p,f,v,results[z]){return bad()}}
            addr,ok:=ast.Unparen(call.Args[0]).(*ast.UnaryExpr);if !ok||addr.Op!=token.AND{return bad()}
            point,ok:=frame.defs[i.Inputs[0]]
            if !ok||point.block!=block.ID||point.at>=j||point.op.Op!=IRAddress||point.op.Span!=p.SpanNode(addr)||
                len(point.op.Results)!=1||point.op.Results[0]!=i.Inputs[0]||len(point.op.Places)!=1||len(point.op.Inputs)!=0||
                frame.uses[i.Inputs[0]]!=1||f.Values[i.Inputs[0]].Span!=point.op.Span||point.op.Type!=f.Values[i.Inputs[0]].Type{return bad()}
            pid:=point.op.Places[0];if pid==0||int(pid)>=len(f.Places){return bad()}
            pl:=f.Places[pid];if pl.ID!=pid||pl.Span!=p.SpanNode(ast.Unparen(addr.X))||pl.Type==0||int(pl.Type)>=len(p.Types)||
                !types.Identical(p.Types[pl.Type].Go,int32Type){return bad()}
            pl.Field=append([]int(nil),pl.Field...)
            site:=typedIRAtomicInt32Site{call:call,op:typedIRRecoverCopiedInstruction(i),address:typedIRRecoverCopiedInstruction(point.op),field:pl,addressSite:typedIRRecoverSite{owner:f,block:point.block,index:point.at}}
            switch expr:=ast.Unparen(addr.X).(type){
            case *ast.Ident:
                v,_:=pkg.Info.Uses[expr].(*types.Var);if v==nil||v.Exported(){return bad()}
                slot:=p.symbolIDs[v];if slot==0||int(slot)>=len(p.Symbols){return bad()}
                row:=p.Symbols[slot]
                if row.ID!=slot||row.Kind!=IRSymbolVar||row.Object!=v||!row.Global||row.External||row.Package!=f.Package||!types.Identical(v.Type(),int32Type)||
                    !typedIRSharedDynamicWhole(p,f,pid,slot)||!typedIRFrozenArrayZeroDeclaration(p,row,v,&typedIRFrozenArrayAudit{}){return bad()}
                site.global=true;site.root=pl;a.globals[slot]=true;allowedGlobal[expr]=true
                if a.roots[f]==nil{a.roots[f]=map[IRSymbolID]bool{}}
                a.roots[f][slot]=true
                if a.values[f]==nil{a.values[f]=map[IRValueID]bool{}}
                a.values[f][i.Inputs[0]]=true
            case *ast.SelectorExpr:
                id,ok:=ast.Unparen(expr.X).(*ast.Ident);if !ok{return bad()}
                v,_:=pkg.Info.Uses[id].(*types.Var);slot,ok:=typedIRSharedDynamicLocal(p,b,f,v)
                selection:=pkg.Info.Selections[expr]
                if !ok||!typedIRAtomicInt32ScalarRecord(v.Type())||selection==nil||selection.Kind()!=types.FieldVal||
                    selection.Indirect()||len(selection.Index())!=1||!types.Identical(selection.Recv(),v.Type())||
                    pkg.Info.Uses[expr.Sel]!=selection.Obj()||pl.Kind!=IRPlaceField||pl.Symbol!=0||pl.Base!=0||pl.Index!=0||
                    len(pl.Field)!=1||pl.Field[0]!=selection.Index()[0]||!typedIRSharedDynamicWhole(p,f,pl.Parent,slot){return bad()}
                site.root=f.Places[pl.Parent];site.root.Field=append([]int(nil),site.root.Field...);if site.root.Span!=p.SpanNode(id){return bad()}
                if localRoots[f]==nil{localRoots[f]=map[IRSymbolID]bool{}}
                localRoots[f][slot]=true
            default:return bad()
            }
            if name=="StoreInt32"{
                arg:=ast.Unparen(call.Args[1]);v:=i.Inputs[1];sample,ok:=frame.defs[v]
                if !ok||sample.block!=block.ID||sample.at<=point.at||sample.at>=j||sample.op.Span!=p.SpanNode(arg)||f.Values[v].Span!=sample.op.Span{return bad()}
                tv:=pkg.Info.Types[arg]
                if tv.Value!=nil{
                    if sample.op.Op!=IRConst||sample.op.Constant==nil||tv.Value.Kind()!=constant.Int||sample.op.Constant.Kind()!=constant.Int||
                        !constant.Compare(tv.Value,token.EQL,sample.op.Constant){return bad()}
                }else{
                    id,ok:=arg.(*ast.Ident);if !ok{return bad()}
                    obj,_:=pkg.Info.Uses[id].(*types.Var);slot,ok:=typedIRSharedDynamicLocal(p,b,f,obj)
                    if !ok{return bad()}
                    if _,ok:=frame.load(p,v,slot,p.SpanNode(id),p.SpanNode(id));!ok{return bad()}
                }
            }
            if allowedPlaces[f]==nil{allowedPlaces[f]=map[IRPlaceID]bool{}}
            if allowedPlaces[f][pid]{return bad()};allowedPlaces[f][pid]=true
            key:=typedIRRecoverSite{owner:f,block:block.ID,index:j}
            if _,exists:=a.addresses[site.addressSite];exists{return bad()}
            a.calls[key]=site;a.addresses[site.addressSite]=site
        }}
    }
    if len(actual)!=0||len(a.calls)==0||len(a.globals)>16{return bad()}
    for id,obj:=range pkg.Info.Uses{
        if obj==nil{continue}
        if slot:=p.symbolIDs[obj];a.root(slot)&&!allowedGlobal[id]{return bad()}
    }
    for _,f:=range p.Functions{
        for _,pl:=range f.Places[1:]{if a.root(pl.Symbol)&&(!allowedPlaces[f][pl.ID]||pl.Kind!=IRPlaceSymbol){return bad()}}
        placeUse:=map[IRPlaceID]int{}
        for _,pl:=range f.Places[1:]{if pl.Parent!=0{placeUse[pl.Parent]++}}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if a.root(i.Symbol){return bad()}
            for _,pid:=range i.Places{placeUse[pid]++}
            if i.Op!=IRAddress{continue}
            if a.ownsInstruction(f,block.ID,j,i){continue}
            for _,pid:=range i.Places{
                for steps:=0;pid!=0&&steps<len(f.Places);steps++{
                    if int(pid)>=len(f.Places){return bad()}
                    pl:=f.Places[pid];if a.root(pl.Symbol)||localRoots[f][pl.Symbol]{return bad()}
                    pid=pl.Parent
                }
            }
        }}
        for pid:=range allowedPlaces[f]{if placeUse[pid]!=1{return bad()}}
    }
    return a,nil
}
func(q *typedIRAtomicInt32Plan) currentPlaces(e irRustEmitter,site typedIRAtomicInt32Site)bool{
    return q!=nil&&e.p==q.program&&e.fn!=nil&&site.root.ID!=0&&int(site.root.ID)<len(e.fn.Places)&&
        site.field.ID!=0&&int(site.field.ID)<len(e.fn.Places)&&reflect.DeepEqual(e.fn.Places[site.root.ID],site.root)&&
        reflect.DeepEqual(e.fn.Places[site.field.ID],site.field)
}
func(q *typedIRAtomicInt32Plan) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil{return "",false,nil}
    k:=typedIRRecoverSite{owner:e.fn,block:e.block,index:e.instructionIndex}
    if site,ok:=q.addresses[k];ok{
        if !q.currentPlaces(e,site)||!q.ownsInstruction(e.fn,e.block,e.instructionIndex,i){return "",true,fmt.Errorf("different checked int32 atomic address")}
        if !site.global{return "",false,nil}
        return e.value(i.Results[0])+" = Some(&"+e.symbol(site.root.Symbol)+");\n",true,nil
    }
    site,ok:=q.calls[k];if !ok{return "",false,nil}
    if !q.currentPlaces(e,site)||!q.ownsInstruction(e.fn,e.block,e.instructionIndex,i){return "",true,fmt.Errorf("different checked int32 atomic call")}
    ptr:="("+e.value(i.Inputs[0])+")"
    if site.global{ptr+=".expect(\"checked atomic global\")"}else{ptr+=".deref_place()"}
    var expr string
    if len(i.Inputs)==1{
        expr=ptr+".load()"
        if site.global{expr=ptr+".load(std::sync::atomic::Ordering::SeqCst)"}
    }else{
        expr=ptr+".store("+e.value(i.Inputs[1])
        if site.global{expr+=", std::sync::atomic::Ordering::SeqCst"}
        expr+=")"
    }
    if len(i.Results)==0{return "let _ = "+expr+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
func(e irRustEmitter) atomicInt32Owner()*typedIRAtomicInt32Plan{
    if e.interfaces==nil||e.interfaces.stock==nil||!e.interfaces.stock.matches(e.p,e.interfaces)||e.interfaces.stock.atomics==nil{return nil}
    return e.interfaces.stock.atomics.int32Plan
}
