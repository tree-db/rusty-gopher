package compiler

// Narrow private named error result source/physical proof. Only an
// explicit original return of canonical nil or an exact checked
// imported error-read cut is represented; no Go error identity,
// general boxing, bare return or result mutation is authorized.
import (
    "fmt"
    "go/ast"
    "go/types"
)

type typedIRFocusedRootCutErrorReturn struct{
    Source typedIRArchiveLocalIRSpan `json:"source"`
    ErrorSource typedIRArchiveLocalIRSpan `json:"error_source"`
    Kind string `json:"kind"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    ResultSymbol IRSymbolID `json:"result_symbol"`
    Place IRPlaceID `json:"place"`
    Value IRValueID `json:"value"`
    ErrorReadSymbol IRSymbolID `json:"error_read_symbol,omitempty"`
}
type typedIRFocusedRootCutNamedErrorResult struct{
    ResultIndex int `json:"result_index"`
    Symbol IRSymbolID `json:"symbol"`
    Type IRTypeID `json:"type_id"`
    InitialBlock IRBlockID `json:"initial_block"`
    InitialStore int `json:"initial_store"`
    Returns []typedIRFocusedRootCutErrorReturn `json:"returns"`
}
type typedIRFocusedRootCutErrorReadABI struct{
    Declaration typedIRArchiveRootCutErrorDeclaration `json:"declaration"`
    Symbol IRSymbolID `json:"symbol"`
    RustName string `json:"rust_name"`
    Result typedIRFocusedMethodFragmentABI `json:"result"`
    Calls int `json:"calls"`
    NeedsIndependentImplementation bool `json:"needs_independent_implementation"`
}

func typedIRFocusedRootCutNamedErrorReturnProof(p *IRProgram,f *IRFunction,plan *typedIRArchiveFocusRootCutPlan,
    local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootCutNamedErrorResult,error){
    fail:=func(reason string)(*typedIRFocusedRootCutNamedErrorResult,error){return nil,fmt.Errorf("unproved private named error result: %s",reason)}
    if p==nil||f==nil||plan==nil||plan.root==nil||plan.root.origin==nil||local==nil||budget==nil||plan.root.owner==nil||plan.root.owner.Info==nil||
        len(f.Results)==0||len(f.Results)>16||len(local.ErrorReads)==0||f.Decl!=plan.root.decl||f.Body!=plan.root.decl.Body{return fail("exact original private receiver method")}
    sig,ok:=plan.root.origin.Type().(*types.Signature)
    errorName:=types.Universe.Lookup("error")
    if !ok||errorName==nil||sig.Results().Len()!=len(f.Results){return fail("exact checked named result signature")}
    last:=len(f.Results)-1
    var resultObject *types.Var
    var resultType IRTypeID
    resultSymbol:=f.Results[last]
    for j,id:=range f.Results{
        v:=sig.Results().At(j)
        if id==0||int(id)>=len(p.Symbols)||v.Name()==""||v.Name()=="_"||p.Symbols[id].Object!=v||
            p.Symbols[id].Global||p.Symbols[id].External||p.Symbols[id].Type==0||int(p.Symbols[id].Type)>=len(p.Types)||
            !types.Identical(p.Types[p.Symbols[id].Type].Go,v.Type())||
            types.Identical(v.Type(),errorName.Type())!=(j==last){return fail("exact unique final named canonical error result")}
        if j==last{resultObject=v;resultType=p.Symbols[id].Type}
    }
    info:=plan.root.owner.Info
    type sourceReturn struct{stmt *ast.ReturnStmt;expr ast.Expr;kind string;read typedIRArchiveRootCutErrorReadRow}
    returns:=map[IRSpan]sourceReturn{}
    reads:=map[IRSpan]typedIRArchiveRootCutErrorReadRow{}
    for _,row:=range local.ErrorReads{
        sp:=IRSpan{File:f.File,Start:row.Span.Start,End:row.Span.End}
        if !row.Span.Known||sp.End<=sp.Start||reads[sp].Symbol!=0||row.Value==0||row.Symbol==0{return fail("exact physical imported error read roster")}
        reads[sp]=row
    }
    problem:=""
    usedReads:=map[IRSpan]bool{}
    nilReturns,errorReturns:=0,0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if problem!=""{return false}
        if _,nested:=n.(*ast.FuncLit);nested{problem="unproved nested result context";return false}
        if ident,ok:=n.(*ast.Ident);ok&&info.Uses[ident]==resultObject{problem="unproved direct named error slot source use";return false}
        stmt,ok:=n.(*ast.ReturnStmt);if !ok{return true}
        if len(stmt.Results)!=len(f.Results){problem="unproved bare or tuple-expanded original result";return false}
        expr:=ast.Unparen(stmt.Results[last]);sp:=p.SpanNode(stmt);esp:=p.SpanNode(expr)
        if sp.File!=f.File||esp.File!=f.File||sp.End<=sp.Start||esp.End<=esp.Start||returns[sp].stmt!=nil{problem="different actual checked return span";return false}
        row:=sourceReturn{stmt:stmt,expr:expr}
        if id,ok:=expr.(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("nil"){
            row.kind="canonical_nil";nilReturns++
        }else if sel,ok:=expr.(*ast.SelectorExpr);ok{
            source,ok:=plan.errorReads[sel];read,found:=reads[esp]
            if !ok||!found||usedReads[esp]||read.Declaration!=source.declaration||!types.Identical(info.TypeOf(sel),resultObject.Type()){
                problem="unproved direct imported error return";return false
            }
            row.kind="independent_error_read";row.read=read;usedReads[esp]=true;errorReturns++
        }else{problem="unproved original error return expression";return false}
        returns[sp]=row
        return true
    })
    if problem!=""{return fail(problem)}
    if nilReturns==0||errorReturns==0||len(usedReads)!=len(reads)||len(returns)!=nilReturns+errorReturns{return fail("complete explicit nil and imported-read original return roster")}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{for _,id:=range op.Results{
        if _,exists:=points[id];exists{return fail("unique actual result producer")}
        points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:at}
    }}}
    proof:=&typedIRFocusedRootCutNamedErrorResult{ResultIndex:last,Symbol:resultSymbol,Type:resultType}
    seen:=map[IRSpan]bool{}
    declarations,initialStores:=0,0
    declSpan:=p.SpanNode(f.Decl)
    for _,block:=range f.Blocks[1:]{
        source,isReturn:=returns[block.Term.Span]
        if block.Term.Kind==IRReturn{
            if !isReturn||seen[block.Term.Span]||!block.Term.UseResultSlots||len(block.Term.Inputs)!=0{return fail("exact original return and named result slots")}
            seen[block.Term.Span]=true
        }else if isReturn{return fail("different actual source return terminator")}
        resultStores:=0
        declareAt:=-1
        for at,op:=range block.Instrs{
            if op.Op==IRDeclare&&op.Symbol==resultSymbol{
                if block.ID!=f.Entry||op.Span!=declSpan||op.Type!=resultType||declareAt>=0{return fail("exact actual named error zero declaration")}
                declareAt=at;declarations++
            }
            for _,id:=range op.Places{
                if id==0||int(id)>=len(f.Places){return fail("different physical result place")}
                pl:=f.Places[id]
                if pl.Kind!=IRPlaceSymbol||pl.Symbol!=resultSymbol{continue}
                if op.Op!=IRStore||pl.Type!=resultType||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
                    len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0{return fail("named error slot used outside exact direct result stores")}
                value:=op.Inputs[0]
                point,ok:=points[value]
                if !ok||point.block!=block.ID||point.index>=at||len(point.op.Results)!=1||point.op.Results[0]!=value||
                    value==0||int(value)>=len(f.Values)||f.Values[value].Type!=resultType{return fail("exact actual named error store producer")}
                if op.Span==declSpan{
                    if block.ID!=f.Entry||pl.Span!=declSpan||declareAt<0||declareAt>=point.index||point.op.Op!=IRZero||point.op.Span!=declSpan||
                        len(point.op.Inputs)!=0||len(point.op.Places)!=0||initialStores!=0{return fail("exact actual initial named error nil slot")}
                    proof.InitialBlock=block.ID;proof.InitialStore=at;initialStores++
                    continue
                }
                if !isReturn||op.Span!=block.Term.Span||pl.Span!=op.Span||resultStores!=0{return fail("exact actual original return named error slot store")}
                esp:=p.SpanNode(source.expr)
                if point.op.Span!=esp||f.Values[value].Span!=esp{return fail("same actual sampled source error return expression")}
                row:=typedIRFocusedRootCutErrorReturn{Source:typedIRArchiveLocalIRSpan{Known:true,Start:op.Span.Start,End:op.Span.End},
                    ErrorSource:typedIRArchiveLocalIRSpan{Known:true,Start:esp.Start,End:esp.End},Kind:source.kind,
                    Block:block.ID,Instruction:at,ResultSymbol:resultSymbol,Place:id,Value:value}
                if source.kind=="canonical_nil"{
                    if point.op.Op!=IRZero||len(point.op.Inputs)!=0||len(point.op.Places)!=0{return fail("exact actual canonical error nil return producer")}
                }else{
                    read:=source.read
                    if point.op.Op!=IRLoad||point.index!=read.Instruction||read.Block!=block.ID||read.Value!=value||
                        len(point.op.Places)!=1||point.op.Places[0]!=read.Place{return fail("exact actual typed imported error read return producer")}
                    row.ErrorReadSymbol=read.Symbol
                }
                if e:=budget.spendReceipt(4,row.Kind);e!=nil{return nil,e}
                proof.Returns=append(proof.Returns,row);resultStores++
            }
        }
        if isReturn&&resultStores!=1{return fail("missing actual named error return store")}
    }
    if declarations!=1||initialStores!=1||len(seen)!=len(returns)||len(proof.Returns)!=len(returns){return fail("complete actual initial/named error return store census")}
    return proof,nil
}
