package compiler

// Exact source/physical and emitted custody for a single unnamed
// canonical error result in the private root-cut profile. The returned
// carrier preserves only nilness; every original package error read is
// an explicit independent call, not a package startup/identity grant.
import(
    "fmt"
    "go/ast"
    "go/types"
    "strings"
)
type typedIRFocusedRootCutUnnamedErrorReturn struct{
    Source typedIRArchiveLocalIRSpan `json:"source"`
    ErrorSource typedIRArchiveLocalIRSpan `json:"error_source"`
    Kind string `json:"kind"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Value IRValueID `json:"value"`
    ErrorReadSymbol IRSymbolID `json:"error_read_symbol,omitempty"`
}
type typedIRFocusedRootCutUnnamedErrorResult struct{
    Entry IRBlockID `json:"entry"`
    Type IRTypeID `json:"type_id"`
    Returns []typedIRFocusedRootCutUnnamedErrorReturn `json:"returns"`
}
func typedIRFocusedRootCutUnnamedErrorReturnProof(p *IRProgram,f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,
    local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutUnnamedErrorResult,error){
    fail:=func(reason string)(*typedIRFocusedRootCutUnnamedErrorResult,error){return nil,fmt.Errorf("unproved private unnamed error result: %s",reason)}
    if p==nil||f==nil||plan==nil||plan.root==nil||plan.root.origin==nil||plan.root.owner==nil||plan.root.owner.Info==nil||
        local==nil||budget==nil||len(f.Results)!=1||len(plan.sameOwnerErrors)==0||len(plan.errorReads)!=0||len(plan.readIndexes)!=0||
        f.Decl!=plan.root.decl||f.Body!=plan.root.decl.Body||f.Entry==0||len(local.ErrorReads)!=len(plan.sameOwnerErrors){return fail("exact private unnamed source result")}
    sig,ok:=plan.root.origin.Type().(*types.Signature);errorName:=types.Universe.Lookup("error")
    if !ok||errorName==nil||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||!types.Identical(sig.Results().At(0).Type(),errorName.Type()){
        return fail("exact canonical unnamed error signature")
    }
    symbol:=f.Results[0]
    if symbol==0||int(symbol)>=len(p.Symbols){return fail("exact actual unnamed result symbol")}
    row:=p.Symbols[symbol]
    if row.Object!=sig.Results().At(0)||row.Global||row.External||row.Type==0||int(row.Type)>=len(p.Types)||
        !types.Identical(p.Types[row.Type].Go,errorName.Type()){return fail("exact actual unnamed result type")}
    sourceInfo:=plan.root.owner.Info
    type sourceReturn struct{stmt *ast.ReturnStmt;expr ast.Expr;kind string;read typedIRArchiveRootCutErrorReadRow}
    reads:=map[IRSpan]typedIRArchiveRootCutErrorReadRow{}
    for _,read:=range local.ErrorReads{
        sp:=IRSpan{File:f.File,Start:read.Span.Start,End:read.Span.End}
        if !read.Span.Known||sp.End<=sp.Start||reads[sp].Symbol!=0||read.Value==0||read.Symbol==0{return fail("exact physical same-owner error read roster")}
        reads[sp]=read
    }
    returns:=map[IRSpan]sourceReturn{}
    used:=map[IRSpan]bool{}
    problem:=""
    nilCount:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if problem!=""{return false}
        if _,nested:=n.(*ast.FuncLit);nested{problem="unproved nested return";return false}
        stmt,ok:=n.(*ast.ReturnStmt);if !ok{return true}
        if len(stmt.Results)!=1{problem="unproved source tuple or bare return";return false}
        expr:=ast.Unparen(stmt.Results[0]);sp,esp:=p.SpanNode(stmt),p.SpanNode(expr)
        id,ok:=expr.(*ast.Ident);if !ok||sp.File!=f.File||esp.File!=f.File||esp.End<=esp.Start||returns[sp].stmt!=nil{problem="exact direct source return";return false}
        sr:=sourceReturn{stmt:stmt,expr:expr}
        if sourceInfo.Uses[id]==types.Universe.Lookup("nil"){sr.kind="canonical_nil";sr.expr=stmt.Results[0];nilCount++
        }else{
            s,ok:=plan.sameOwnerErrors[id];r,found:=reads[esp]
            if !ok||!found||used[esp]||r.Declaration!=s.declaration||!types.Identical(sourceInfo.TypeOf(id),errorName.Type()){
                problem="unproved direct same-owner error return";return false
            }
            sr.kind="independent_error_read";sr.read=r;used[esp]=true
        }
        returns[sp]=sr;return true
    })
    if problem!=""{return fail(problem)}
    if nilCount==0||len(used)==0||len(used)!=len(reads)||len(returns)!=nilCount+len(reads){return fail("complete exact original nil/read return roster")}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,b:=range f.Blocks[1:]{for at,op:=range b.Instrs{
        targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return fail(e.Error())}
        for _,target:=range targets{if target.Symbol==symbol{return fail("unproved unnamed result storage")}}
        for _,id:=range op.Results{if _,seen:=points[id];seen{return fail("unique actual return producer")};points[id]=typedIRArchiveRootCutProducer{op:op,block:b.ID,index:at}}
    }}
    uses:=typedIRArchiveRootCutValueUses(f)
    proof:=&typedIRFocusedRootCutUnnamedErrorResult{Entry:f.Entry,Type:row.Type}
    seen:=map[IRSpan]bool{}
    values:=map[IRValueID]bool{}
    for _,b:=range f.Blocks[1:]{
        sr,isReturn:=returns[b.Term.Span]
        if b.Term.Kind!=IRReturn{if isReturn{return fail("different actual source return terminator")};continue}
        if !isReturn||seen[b.Term.Span]||b.Term.UseResultSlots||len(b.Term.Inputs)!=1{return fail("exact actual original direct return")}
        value:=b.Term.Inputs[0]
        point,ok:=points[value];esp:=p.SpanNode(sr.expr)
        if !ok||value==0||int(value)>=len(f.Values)||uses[value]!=1||values[value]||point.block!=b.ID||point.index>=len(b.Instrs)||
            point.op.Span!=esp||f.Values[value].Span!=esp||f.Values[value].Type!=row.Type||len(point.op.Results)!=1||point.op.Results[0]!=value{
            return fail("exact sole sampled original unnamed error return")
        }
        rr:=typedIRFocusedRootCutUnnamedErrorReturn{Source:typedIRArchiveLocalIRSpan{Known:true,Start:b.Term.Span.Start,End:b.Term.Span.End},
            ErrorSource:typedIRArchiveLocalIRSpan{Known:true,Start:esp.Start,End:esp.End},Kind:sr.kind,Block:b.ID,Instruction:point.index,Value:value}
        if sr.kind=="canonical_nil"{
            if point.op.Op!=IRZero||point.op.Symbol!=0||point.op.Callee!=0||len(point.op.Inputs)!=0||len(point.op.Places)!=0{return fail("canonical value-only nil producer")}
        }else{
            read:=sr.read
            if point.op.Op!=IRLoad||point.index!=read.Instruction||read.Block!=b.ID||read.Value!=value||
                len(point.op.Places)!=1||point.op.Places[0]!=read.Place{return fail("exact actual independent same-owner error load producer")}
            rr.ErrorReadSymbol=read.Symbol
        }
        if e:=budget.spendReceipt(4,rr.Kind);e!=nil{return nil,e}
        proof.Returns=append(proof.Returns,rr);seen[b.Term.Span]=true;values[value]=true
    }
    if len(seen)!=len(returns){return fail("complete actual direct return census")}
    for _,v:=range f.Values[1:]{if v.Type!=0&&int(v.Type)<len(p.Types)&&types.Identical(p.Types[v.Type].Go,errorName.Type())&&!values[v.ID]{
        return fail("unproved other canonical error value")
    }}
    return proof,nil
}
func typedIRFocusedRootCutRenderedUnnamedErrorReturns(raw,sha string,proof *typedIRFocusedRootCutUnnamedErrorResult,blockCount int)error{
    fail:=func()error{return fmt.Errorf("different exact rendered unnamed error source return")}
    if proof==nil||proof.Entry==0||proof.Type==0||len(proof.Returns)==0||len(raw)==0||len(raw)>128<<10||
        externalSHA([]byte(raw))!=sha||blockCount<=0{return fail()}
    dispatch,outside,e:=typedIRFocusedRootCutDispatchLines(raw,blockCount,proof.Entry);if e!=nil{return fail()}
    rows:=map[IRBlockID]typedIRFocusedRootCutUnnamedErrorReturn{}
    samples:=map[IRValueID]bool{}
    for _,row:=range proof.Returns{if row.Block==0||row.Value==0||samples[row.Value]||rows[row.Block].Value!=0{return fail()};rows[row.Block]=row;samples[row.Value]=true}
    effect:=func(code string)bool{
        if strings.HasPrefix(code,"return ")||strings.Contains(code,"Cut::read_error_"){return true}
        for id:=range samples{if strings.HasPrefix(code,fmt.Sprintf("t_%d = ",id)){return true}}
        return false
    }
    for _,row:=range outside{if effect(row.code){return fail()}}
    if len(dispatch)!=blockCount{return fail()}
    for block,lines:=range dispatch{
        row,ok:=rows[block];expected:=[]string{}
        if ok{
            produce:=""
            switch row.Kind{
            case "canonical_nil":if row.ErrorReadSymbol!=0{return fail()};produce=fmt.Sprintf("t_%d = crate::go_root_cut_abi::RootCutError::Nil;",row.Value)
            case "independent_error_read":if row.ErrorReadSymbol==0{return fail()};produce=fmt.Sprintf("t_%d = Cut::read_error_%d();",row.Value,row.ErrorReadSymbol)
            default:return fail()
            }
            expected=append(expected,produce,fmt.Sprintf("return t_%d.clone();",row.Value))
        }
        actual:=[]string{}
        for _,line:=range lines{if effect(line.code){if !line.direct{return fail()};actual=append(actual,line.raw)}}
        if len(actual)!=len(expected){return fail()}
        for i:=range actual{if actual[i]!=expected[i]{return fail()}}
    }
    for block:=range rows{if _,ok:=dispatch[block];!ok{return fail()}}
    return nil
}
