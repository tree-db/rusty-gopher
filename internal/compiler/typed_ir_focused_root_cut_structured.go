package compiler

// Private executable structured counted tuple frame. It retains the
// exact ordinary source/physical statement proof and caller-owned
// direct/error boundaries, and reuses the same narrow canonical
// Equal operation renderer. No package or application execution grant.
import(
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)
type typedIRFocusedRootCutStructuredProof struct{
    receipt typedIRRootStructuredReceipt
    stock typedIRArchiveRootCutBytesEqualRow
    source *typedIRArchiveRootCutBytesEqualSource
    produces map[typedIRFocusedRootCutSite]IRValueID
    returns map[IRBlockID]IRValueID
}
func typedIRFocusedRootCutStructuredCandidate(plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport)bool{
    return plan!=nil&&plan.structured&&local!=nil&&local.Structured!=nil&&len(plan.bytesEqual)==1&&len(local.BytesEqualCalls)==1&&
        local.BytesEqualCalls[0].ResultUse=="compound_structured_guard"&&local.BytesEqualCalls[0].CompoundGuard!=nil&&local.BytesEqualCalls[0].CompoundGuard.Join!=0&&
        len(plan.loops)==1&&len(local.Loops)==1&&len(plan.callbacks)==0&&len(local.CallbackCalls)==0&&len(plan.sameOwnerErrorReads)>0&&len(local.SameOwnerErrorReads)>0
}
func typedIRFocusedRootCutStructuredRejoin(l *typedIRLoader,selectedRows []map[string]typedIRSelectedListPackage,
    entries map[string]*typedIRArchiveDiagnosticSourcePackage,physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    plan *typedIRArchiveFocusRootCutPlan,local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutStructuredProof,error){
    fail:=func(why string)(*typedIRFocusedRootCutStructuredProof,error){return nil,fmt.Errorf("unproved private structured counted tuple fragment: %s",why)}
    if l==nil||len(selectedRows)!=1||p==nil||b==nil||b.Program!=p||f==nil||budget==nil||!typedIRFocusedRootCutStructuredCandidate(plan,local)||
        plan.root==nil||plan.root.owner==nil||plan.root.owner.Info==nil||f.Decl!=plan.root.decl||f.Body!=plan.root.decl.Body||len(f.Results)!=3||local.Fragment!=nil||
        len(plan.errorReads)+len(plan.readIndexes)+len(plan.scalarReads)+len(plan.fields)!=0||plan.alias!=nil||plan.descriptor!=nil||plan.metadata!=nil||
        typedIRArchiveRootCutSliceArgumentCount(plan)!=0{return fail("exact isolated checked structured counted tuple authority")}
    sig,ok:=plan.root.origin.Type().(*types.Signature)
    if !ok||!typedIRFocusedRootCutCountedTupleSignature(sig){return fail("canonical unnamed tuple source signature")}
    if e:=typedIRRootStructuredSource(f.Decl,plan.root.owner.Info,sig);e!=nil{return nil,e}
    loops,e:=typedIRArchiveRootCutLoopSources(f.Decl,plan.root.owner.Info,true)
    if e!=nil||!reflect.DeepEqual(loops,plan.loops){return fail("exact reauthenticated checked structured loop source")}
    stock,e:=typedIRArchiveRootCutBytesEqualSourceFor(l,selectedRows[0],entries,plan.root,plan.focus,sig,budget)
    if e!=nil{return nil,e}
    if !reflect.DeepEqual(stock,plan.bytesEqual){return fail("exact reauthenticated canonical structured Equal source")}
    parents:=typedIRArchiveRootCutParents(f.Body);cached:=map[*types.Var]typedIRArchiveRootCutErrorDeclaration{}
    for expr,old:=range plan.sameOwnerErrorReads{
        now,e:=typedIRArchiveRootCutSameOwnerErrorSourceFor(l,entries,physical,plan.root,expr,parents,budget,cached)
        if e!=nil||now!=old{return fail("exact reauthenticated live same-owner error declaration")}
    }
    exact,e:=plan.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
    if exact==nil||!reflect.DeepEqual(exact,local){return fail("exact independently rejoined structured source and ordinary frame")}
    var src *typedIRArchiveRootCutBytesEqualSource;for _,row:=range stock{src=row}
    if src==nil||src.fn==nil{return fail("exact canonical structured stock source")}
    target,present:=plan.targets[src.fn];if !present||target!=nil{return fail("exact canonical opaque stock target")}
    r:=&typedIRFocusedRootCutStructuredProof{receipt:*local.Structured,stock:local.BytesEqualCalls[0],source:src,
        produces:map[typedIRFocusedRootCutSite]IRValueID{},returns:map[IRBlockID]IRValueID{}}
    errorType:=types.Universe.Lookup("error").Type()
    isError:=func(v IRValueID)bool{return v!=0&&int(v)<len(f.Values)&&f.Values[v].Type!=0&&int(f.Values[v].Type)<len(p.Types)&&types.Identical(p.Types[f.Values[v].Type].Go,errorType)}
    points:=map[IRValueID]typedIRFocusedRootCutSite{}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        for _,v:=range op.Inputs{if isError(v){return fail("no unproved structured error operation input")}}
        for _,v:=range op.Results{if isError(v){site:=typedIRFocusedRootCutSite{block.ID,j};if r.produces[site]!=0||points[v].block!=0{return fail("unique actual structured error producer")};r.produces[site]=v;points[v]=site}}
    }}
    for _,block:=range f.Blocks[1:]{if block.Term.Kind==IRReturn{
        term:=block.Term
        if term.UseResultSlots||len(term.Inputs)!=3||!isError(term.Inputs[2])||points[term.Inputs[2]].block!=block.ID||r.returns[block.ID]!=0{return fail("exact proved structured returned error ordinal")}
        r.returns[block.ID]=term.Inputs[2]
    }}
    if len(r.returns)!=len(r.produces)||len(r.returns)!=len(r.receipt.ReturnBlocks){return fail("complete structured live error result census")}
    return r,nil
}
