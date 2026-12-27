package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// An entered-context format leaf is a checked physical call receipt,
// not authority for every function in a package. It is created once
// inside the immutable panic/defer context transaction and consumed by
// that same graph walk and the panic scope's actual imported-owner gate.
type typedIRPanicFmtSiteKey struct{f *IRFunction;block IRBlockID;index int}
type typedIRPanicFmtReceipt struct{
    program *IRProgram
    planner *typedIRInterfacePlanner
    bindings *typedIRInstanceBindings
    owners map[*types.Package]*types.Package
    calls map[typedIRPanicFmtSiteKey]IRInstr
}

func(r *typedIRPanicFmtReceipt) matches(p *IRProgram,q *typedIRInterfacePlanner,b *typedIRInstanceBindings)bool{
    return r!=nil&&p!=nil&&q!=nil&&b!=nil&&r.program==p&&r.planner==q&&r.bindings==b&&
        q.program==p&&q.familyBindings==b&&b.Program==p&&q.stock!=nil&&q.stock.matches(p,q)
}
func(r *typedIRPanicFmtReceipt) ownsImport(p *IRProgram,q *typedIRInterfacePlanner,b *typedIRInstanceBindings,source,imported *types.Package)bool{
    return r.matches(p,q,b)&&source!=nil&&imported!=nil&&r.owners[source]==imported
}
func(r *typedIRPanicFmtReceipt) allows(p *IRProgram,q *typedIRInterfacePlanner,b *typedIRInstanceBindings,f *IRFunction,block IRBlockID,j int,i IRInstr)bool{
    if !r.matches(p,q,b)||f==nil||p.Function(f.Symbol)!=f||block==0||int(block)>=len(f.Blocks)||
        f.Blocks[block].ID!=block||j<0||j>=len(f.Blocks[block].Instrs){return false}
    saved,ok:=r.calls[typedIRPanicFmtSiteKey{f,block,j}]
    return ok&&reflect.DeepEqual(saved,i)&&reflect.DeepEqual(i,f.Blocks[block].Instrs[j])
}
func typedIRPlainPanicContextFmtImport(p *IRProgram,q *typedIRInterfacePlanner,tx *typedIRPanicDeferContextTransaction,source,imported *types.Package)bool{
    // Existing standalone import proof remains separate. Only the exact
    // prepared emission transaction can contribute the broader entered
    // graph leaf receipts; other consumers do not inherit them.
    if p==nil||q==nil||q.familyBindings==nil||tx==nil||tx.planner!=q{return false}
    proof:=tx.get(p,q.familyBindings)
    return proof!=nil&&proof.fmtReceipt.ownsImport(p,q,q.familyBindings,source,imported)
}

func prepareTypedIRPanicFmtReceipt(p *IRProgram,q *typedIRInterfacePlanner,b *typedIRInstanceBindings)(*typedIRPanicFmtReceipt,bool){
    if p==nil||q==nil||b==nil||q.program!=p||q.familyBindings!=b||b.Program!=p||b.Graph==nil||
        q.inventoryPending||q.stock==nil||!q.stock.matches(p,q){return nil,false}
    imported,err:=q.actualStockPackage("fmt")
    if err!=nil||imported==nil||!imported.Complete(){return nil,false}
    r:=&typedIRPanicFmtReceipt{program:p,planner:q,bindings:b,owners:map[*types.Package]*types.Package{},calls:map[typedIRPanicFmtSiteKey]IRInstr{}}
    active:=map[*types.Package]bool{}
    for _,owner:=range p.Packages[1:]{
        if owner.Source==nil||owner.Source.Type==nil{return nil,false}
        source:=owner.Source.Type
        for _,dep:=range source.Imports(){
            if dep==nil{return nil,false}
            if dep.Path()!="fmt"{continue}
            if dep!=imported||r.owners[source]!=nil||!q.ownsStandardImport(source,dep){return nil,false}
            r.owners[source]=dep
        }
    }
    if len(r.owners)==0{return nil,false}
    phase:=newTypedIRDirectSprintPhase(q)
    if phase==nil{return nil,false}
    formatCensus:=map[*IRFunction]*typedIRFmtDomain{}
    for _,f:=range p.Functions{
        if f==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2{return nil,false}
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            row:=p.Symbols[i.Symbol]
            if row.Object==nil||row.Object.Pkg()!=imported{continue}
            src:=p.SourcePackage(f.Package)
            canonical,ok:=row.Object.(*types.Func)
            if src==nil||src.Type==nil||src.Info==nil||r.owners[src.Type]!=imported||!row.External||
                !ok||canonical==nil||canonical.Origin()!=canonical||canonical.Parent()!=imported.Scope()||
                imported.Scope().Lookup(canonical.Name())!=canonical||
                i.Op!=IRCall||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
                len(i.FieldPath)!=0||len(i.Places)!=0||i.Spread||i.Token!=0||i.Constant!=nil||
                i.Index!=0||i.BoundMask!=0||len(i.CompositeKeys)!=0||len(i.SelectCases)!=0||i.SelectDefault||
                q.stock.checkExternalInstance(i)!=nil{return nil,false}
            sig,ok:=canonical.Type().(*types.Signature)
            if !ok||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),sig){return nil,false}
            expr,source,_,ok:=phase.sourceLookup(q,f,i.Span,func(x ast.Expr)bool{
                call,yes:=ast.Unparen(x).(*ast.CallExpr)
                if !yes||call.Ellipsis.IsValid()!=i.Ellipsis{return false}
                ref,yes:=b.Graph.Resolve(f.Instance,call.Fun)
                return yes&&ref.Kind==typedIRDirectFunction&&ref.Origin==canonical&&ref.Instance==i.Instance&&
                    ref.Signature!=nil&&types.Identical(ref.Signature,sig)
            })
            if !ok||source!=src||expr==nil{return nil,false}
            call,ok:=ast.Unparen(expr).(*ast.CallExpr)
            if !ok{return nil,false}
            plan,err:=q.standardInterfaceCall(i.Symbol)
            if err!=nil||plan==nil{return nil,false}
            switch canonical.Name(){
            case "Sprint":
                if plan.kind!=typedIRStdSprint||len(i.Inputs)!=1||len(i.Results)>1{return nil,false}
                if _,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:0,pack:i.Inputs[0],symbol:i.Symbol}];!ok{return nil,false}
                if i.Ellipsis{
                    if err:=phase.proveForwardedSprint(q,f,i,plan);err!=nil{return nil,false}
                }else{
                    if !q.directSprintSiteWithPhase(f,i,phase){return nil,false}
                    proof,err:=phase.domain(q,f,plan)
                    if err!=nil||proof.directSprintPack(i)!=nil{return nil,false}
                }
            case "Sprintf","Printf":
                if i.Ellipsis||len(i.Inputs)!=2{return nil,false}
                proof:=formatCensus[f]
                if proof==nil{
                    proof,err=q.nativeFmtDomainCensus(f)
                    if err!=nil{return nil,false}
                    formatCensus[f]=proof
                }
                pieces,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}]
                if !ok{return nil,false}
                values,err:=proof.packedValues(i.Inputs[1])
                if err!=nil{return nil,false}
                if canonical.Name()=="Sprintf"{
                    if plan.kind!=typedIRStdSprintf||len(i.Results)>1||
                        !typedIRPanicFmtIntegerPieces(p,q,f,proof,pieces,values){return nil,false}
                }else{
                    if plan.kind!=typedIRStdPrintf||len(i.Results)!=0||
                        !typedIRPanicFmtQuotedString(p,q,src,f,call,i,proof,pieces,values){return nil,false}
                }
            default:return nil,false
            }
            key:=typedIRPanicFmtSiteKey{f,block.ID,j}
            if _,exists:=r.calls[key];exists{return nil,false}
            snapshot:=typedIRRegionCloneInstruction(i)
            // Exact raw site identity distinguishes absent composite metadata
            // from a nonnil empty key roster, even for a direct call.
            if i.CompositeKeys==nil{snapshot.CompositeKeys=nil}
            r.calls[key]=snapshot
            active[src.Type]=true
        }}
    }
    for source:=range r.owners{if !active[source]{return nil,false}}
    return r,true
}

// Keep the existing callback-free integer Sprintf proof. Each actual
// packed operand, including extras, has the same predeclared integer
// dynamic box receipt as the old independent package leaf.
func typedIRPanicFmtIntegerPieces(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,proof *typedIRFmtDomain,pieces []typedIRFmtPiece,values []IRValueID)bool{
    for _,piece:=range pieces{
        if piece.index<0{continue}
        if piece.index>=len(values)||piece.spec.verb!='d'||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return false}
    }
    for _,value:=range values{
        box,ok:=proof.defs[value]
        if !ok||box.Op!=IRBox||len(box.Inputs)!=1||len(box.Results)!=1||box.Results[0]!=value{return false}
        t,err:=irInterfaceValueType(p,f,box.Inputs[0])
        if err!=nil||t==nil{return false}
        basic,ok:=types.Unalias(t).(*types.Basic)
        if !ok||basic.Info()&types.IsInteger==0||basic.Info()&types.IsUntyped!=0{return false}
        target,err:=irInterfaceValueType(p,f,value)
        if err!=nil{return false}
        checked,err:=q.Box(t,target)
        if err!=nil||checked.Nil||checked.Dynamic==nil||!types.Identical(checked.Dynamic.Go,t){return false}
    }
    return true
}

// The one new formatted effect is an actual discarded direct Printf
// using exactly one source string literal format and one predeclared
// string box. Reparse the actual literal and match the prepared pieces;
// no arbitrary formatting, named callbacks, extra args or spread.
func typedIRPanicFmtQuotedString(p *IRProgram,q *typedIRInterfacePlanner,source *Package,f *IRFunction,call *ast.CallExpr,i IRInstr,proof *typedIRFmtDomain,pieces []typedIRFmtPiece,values []IRValueID)bool{
    if len(call.Args)!=2||len(values)!=1{return false}
    lit,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit)
    if !ok||lit.Kind!=token.STRING{return false}
    tv:=source.Info.Types[call.Args[0]]
    if tv.Value==nil||tv.Value.Kind()!=constant.String{return false}
    format,err:=proof.formatLiteral(i.Inputs[0],map[IRValueID]bool{})
    if err!=nil||format!=constant.StringVal(tv.Value){return false}
    actual,err:=parseTypedIRFmtMode(format,1,false)
    if err!=nil||!reflect.DeepEqual(actual,pieces){return false}
    directives:=0
    for _,piece:=range pieces{
        if piece.index<0{continue}
        if piece.index!=0||piece.spec.verb!='q'||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return false}
        directives++
    }
    if directives!=1{return false}
    plain:=func(op IRInstr)bool{
        return op.Symbol==0&&op.Instance==0&&op.Callee==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&
            op.DeclaringReceiver==0&&len(op.FieldPath)==0&&len(op.Places)==0&&!op.Spread&&!op.Ellipsis&&
            op.Token==0&&op.Constant==nil&&op.BoundMask==0&&len(op.SelectCases)==0&&!op.SelectDefault&&op.Span==i.Span
    }
    pack:=proof.defs[i.Inputs[1]];value:=values[0];box:=proof.defs[value]
    anyType:=types.Universe.Lookup("any").Type()
    if !plain(pack)||pack.Op!=IRComposite||len(pack.Results)!=1||pack.Results[0]!=i.Inputs[1]||proof.uses[i.Inputs[1]]!=1||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,pack.Type),types.NewSlice(anyType))||
        !plain(box)||box.Op!=IRBox||box.Index!=0||len(box.CompositeKeys)!=0||len(box.Inputs)!=1||
        len(box.Results)!=1||box.Results[0]!=value||proof.uses[value]!=1||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,box.Type),anyType){return false}
    t,err:=irInterfaceValueType(p,f,box.Inputs[0])
    if err!=nil||t==nil||!types.Identical(t,types.Typ[types.String]){return false}
    target,err:=irInterfaceValueType(p,f,value)
    if err!=nil||target==nil||!types.Identical(target,anyType){return false}
    checked,err:=q.Box(t,target)
    return err==nil&&!checked.Nil&&checked.Dynamic!=nil&&types.Identical(checked.Dynamic.Go,t)
}
