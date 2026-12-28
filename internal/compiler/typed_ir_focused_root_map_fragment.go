package compiler

// The selected-map fragment shares the ordinary typed map and memory
// renderer and the independently implemented root-cut callable trait.
// Only the two actual canonical-error boundary operations are replaced:
// the checked package error read and the fresh concrete error box.
import (
    "fmt"
    "go/types"
    "reflect"
)

const typedIRRootMapReadErrorName = "read_caller_error"
const typedIRRootMapBoxErrorName = "box_checked_error_record"

type typedIRFocusedRootMapErrorABI struct {
    Source typedIRArchiveRootMapIR `json:"selected_map_source"`
    CallerReadName string `json:"caller_read_trait_method"`
    BoxRecordName string `json:"box_record_trait_method"`
    CallerError typedIRFocusedMethodFragmentABI `json:"caller_error"`
    ConcreteRecord typedIRFocusedMethodFragmentABI `json:"concrete_error_record"`
    CallerOwned bool `json:"caller_owned"`
    PerSiteRead bool `json:"per_site_error_read"`
    NeedsIndependentBoxImplementation bool `json:"needs_independent_box_implementation"`
}

type typedIRFocusedRootMapRenderScope struct{
    p *IRProgram
    f *IRFunction
    plan *typedIRArchiveFocusRootCutPlan
    local *typedIRArchiveRootCutIRReport
    readSite,boxSite typedIRFocusedRootCutSite
    readOp,boxOp IRInstr
    recordPointer IRTypeID
    errorType IRTypeID
    mapType types.Type
}

func typedIRRootMapCopyBoundaryOp(op IRInstr)IRInstr{
    // These boundary operations have no composite/select metadata (the
    // full map physical proof rejects it). Preserve nil vs empty vectors.
    if op.Inputs!=nil{op.Inputs=append([]IRValueID{},op.Inputs...)}
    if op.Results!=nil{op.Results=append([]IRValueID{},op.Results...)}
    if op.Places!=nil{op.Places=append([]IRPlaceID{},op.Places...)}
    if op.FieldPath!=nil{op.FieldPath=append([]int{},op.FieldPath...)}
    return op
}

func typedIRNewFocusedRootMapRenderScope(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootMapRenderScope,error){
    fail:=func(reason string)(*typedIRFocusedRootMapRenderScope,error){return nil,fmt.Errorf("unproved selected map fragment boundary: %s",reason)}
    if p==nil||b==nil||f==nil||plan==nil||plan.mapPlan==nil||local==nil||local.MapLookup==nil||local.Fragment!=nil||budget==nil||
        len(f.Results)!=2||len(local.Calls)!=1||len(local.Returns)!=3||len(local.Calls[0].Results)!=2||
        len(p.Functions)!=1||p.Functions[0]!=f||p.Entry!=0||len(p.InitPackages)!=0{
        return fail("exact private verified selected map root")
    }
    verified,e:=typedIRArchiveRootMapIRProof(plan,p,b,f,budget)
    if e!=nil{return nil,e}
    if !reflect.DeepEqual(verified,local){return fail("different actual source/physical map proof at rendering entry")}
    m:=plan.mapPlan;proof:=local.MapLookup
    out:=&typedIRFocusedRootMapRenderScope{p:p,f:f,plan:plan,local:local,mapType:m.mapField.field.Type()}
    errType:=types.Universe.Lookup("error").Type()
    valType:=func(id IRValueID)(IRTypeID,types.Type){
        if id==0||int(id)>=len(f.Values){return 0,nil}
        t:=f.Values[id].Type;if t==0||int(t)>=len(p.Types){return 0,nil};return t,p.Types[t].Go
    }
    errorIDs:=map[IRValueID]bool{proof.GlobalErrorLoad:true,proof.ErrorBox:true,local.Calls[0].Results[1]:true}
    if len(errorIDs)!=3{return fail("three distinct actual canonical error producers")}
    var cutSeen bool
    for _,block:=range f.Blocks[1:]{
        for j,op:=range block.Instrs{
            site:=typedIRFocusedRootCutSite{block.ID,j}
            for _,id:=range op.Inputs{
                _,t:=valType(id);if t==nil||types.Identical(t,errType){return fail("unproved actual canonical error consumer")}
            }
            for _,id:=range op.Results{
                ty,t:=valType(id)
                if t==nil{return fail("actual typed physical result")}
                if !types.Identical(t,errType){continue}
                if !errorIDs[id]{return fail("additional actual canonical error producer")}
                switch id{
                case proof.GlobalErrorLoad:
                    if out.readSite.block!=0||op.Op!=IRLoad||len(op.Results)!=1||len(op.Inputs)!=0||len(op.Places)!=1||
                        op.Places[0]==0||int(op.Places[0])>=len(f.Places){return fail("one actual checked caller error read")}
                    pl:=f.Places[op.Places[0]]
                    if pl.Kind!=IRPlaceSymbol||pl.Symbol!=proof.GlobalError||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||
                        p.Symbols[pl.Symbol].Object!=m.global||!p.Symbols[pl.Symbol].Global||p.Symbols[pl.Symbol].External{
                        return fail("exact caller-owned canonical global source identity")
                    }
                    out.readSite,out.readOp=site,typedIRRootMapCopyBoundaryOp(op);out.errorType=ty
                case proof.ErrorBox:
                    if out.boxSite.block!=0||op.Op!=IRBox||len(op.Results)!=1||len(op.Inputs)!=1||op.Inputs[0]!=proof.ErrorRecord||len(op.Places)!=0{
                        return fail("one actual checked fresh concrete error box")
                    }
                    record,rt:=valType(proof.ErrorRecord)
                    if rt==nil{return fail("missing actual error record pointer")}
                    ptr,ok:=types.Unalias(rt).(*types.Pointer)
                    if !ok||!types.Identical(ptr.Elem(),m.errorRecord)||!types.Implements(rt,errType.Underlying().(*types.Interface)){
                        return fail("actual checked concrete record pointer implements canonical error")
                    }
                    out.boxSite,out.boxOp=site,typedIRRootMapCopyBoundaryOp(op);out.recordPointer=record
                default:
                    if cutSeen||op.Op!=IRCall||site.block!=local.Calls[0].Block||site.index!=local.Calls[0].Instruction||
                        id!=local.Calls[0].Results[1]{return fail("exact unexpanded typed call result")}
                    cutSeen=true
                }
            }
        }
        if block.Term.Kind==IRReturn{
            if len(block.Term.Inputs)!=2||!errorIDs[block.Term.Inputs[1]]{return fail("exact bool and canonical error return")}
            _,bt:=valType(block.Term.Inputs[0]);if bt==nil||!types.Identical(bt,types.Typ[types.Bool]){return fail("actual boolean return")}
        }else{
            for _,id:=range block.Term.Inputs{_,t:=valType(id);if t==nil||types.Identical(t,errType){return fail("unproved canonical error control consumer")}}
        }
    }
    if out.readSite.block==0||out.boxSite.block==0||out.readSite==out.boxSite||!cutSeen||out.recordPointer==0||out.errorType==0{
        return fail("complete distinct exact error boundary sites")
    }
    return out,nil
}

func (r *typedIRFocusedRootMapRenderScope) matches(e irRustEmitter)bool{
    return r!=nil&&r.p==e.p&&r.f==e.fn&&r.local!=nil&&r.local.MapLookup!=nil&&r.plan!=nil&&r.plan.mapPlan!=nil
}
func (r *typedIRFocusedRootMapRenderScope) isSite(site typedIRFocusedRootCutSite)bool{
    return r!=nil&&(site==r.readSite||site==r.boxSite)
}
func (r *typedIRFocusedRootMapRenderScope) instruction(e irRustEmitter,site typedIRFocusedRootCutSite,i IRInstr)(string,error){
    if !r.matches(e){return "",fmt.Errorf("different actual selected map error frame")}
    if site==r.readSite{
        if i.Op!=IRLoad||len(i.Results)!=1||i.Results[0]!=r.local.MapLookup.GlobalErrorLoad||!reflect.DeepEqual(i,r.readOp){return "",fmt.Errorf("different sealed actual caller error read")}
        return e.callableAssign(i,"Cut::"+typedIRRootMapReadErrorName+"()")
    }
    if site==r.boxSite{
        if i.Op!=IRBox||len(i.Inputs)!=1||i.Inputs[0]!=r.local.MapLookup.ErrorRecord||len(i.Results)!=1||
            i.Results[0]!=r.local.MapLookup.ErrorBox||!reflect.DeepEqual(i,r.boxOp){return "",fmt.Errorf("different sealed actual fresh error record box")}
        return e.callableAssign(i,"Cut::"+typedIRRootMapBoxErrorName+"("+e.value(i.Inputs[0])+".clone())")
    }
    return "",fmt.Errorf("unproved selected map error boundary site")
}

func (r *typedIRFocusedRootMapRenderScope) mapDemand(q *typedIRFocusedRootCutTypeProjection,id IRTypeID,shape IRType)error{
    if r==nil||q==nil||!r.matches(q.e)||id==0||int(id)>=len(q.p.Types)||shape.Kind!=IRTypeMap||
        !types.Identical(q.p.Types[id].Go,r.mapType)||shape.Key==0||shape.Elem==0||
        int(shape.Key)>=len(q.p.Types)||int(shape.Elem)>=len(q.p.Types){return fmt.Errorf("unproved selected map representation")}
    m:=r.plan.mapPlan
    if !types.Identical(q.p.Types[shape.Key].Go,m.mapType.Key())||!types.Identical(q.p.Types[shape.Elem].Go,m.mapType.Elem()){
        return fmt.Errorf("different checked selected map key/element")
    }
    key,ok:=types.Unalias(m.mapType.Key()).Underlying().(*types.Basic)
    if !ok||key.Info()&(types.IsInteger|types.IsString)==0{return fmt.Errorf("unproved selected map key representation")}
    if e:=q.demand(shape.Key,true);e!=nil{return e}
    return q.demand(shape.Elem,false)
}

func (r *typedIRFocusedRootMapRenderScope) receipt(abi func(IRTypeID)(typedIRFocusedMethodFragmentABI,error))(*typedIRFocusedRootMapErrorABI,error){
    a,e:=abi(r.errorType);if e!=nil{return nil,e}
    record,e:=abi(r.recordPointer);if e!=nil{return nil,e}
    if a.GoType!="error"||a.RustType!="crate::go_interface::InterfaceValue"||record.GoType==""||record.RustType==""{
        return nil,fmt.Errorf("different selected map canonical error and actual concrete record ABI")
    }
    source:=*r.local.MapLookup
    source.NilTargets=append([]IRBlockID{},source.NilTargets...);source.AbsentTargets=append([]IRBlockID{},source.AbsentTargets...)
    source.ErrorInputs=append([]IRValueID{},source.ErrorInputs...);source.ErrorKeys=typedIRArchiveRootMapCopyKeys(source.ErrorKeys)
    return &typedIRFocusedRootMapErrorABI{Source:source,CallerReadName:typedIRRootMapReadErrorName,
        BoxRecordName:typedIRRootMapBoxErrorName,CallerError:a,ConcreteRecord:record,CallerOwned:true,
        PerSiteRead:true,NeedsIndependentBoxImplementation:true},nil
}
