package compiler

// Narrow private named error result source/physical proof. Only an
// explicit original return of canonical nil or an exact checked
// imported error-read cut is represented; no Go error identity,
// general boxing, bare return or result mutation is authorized.
import (
    "fmt"
    "go/ast"
    "go/types"
    "strconv"
    "strings"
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
    Caller *typedIRFocusedRootCutCallerErrorBinding `json:"caller_cut_binding,omitempty"`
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
    local *typedIRArchiveRootCutIRReport,budget *typedIRArchiveFocusBudget,caller ...*typedIRFocusedRootCutCallerErrorBinding)(*typedIRFocusedRootCutNamedErrorResult,error){
    fail:=func(reason string)(*typedIRFocusedRootCutNamedErrorResult,error){return nil,fmt.Errorf("unproved private named error result: %s",reason)}
    var binding *typedIRFocusedRootCutCallerErrorBinding
    if len(caller)>1{return fail("one explicit caller identity mode")};if len(caller)==1{binding=caller[0]}
    if p==nil||f==nil||plan==nil||plan.root==nil||plan.root.origin==nil||local==nil||budget==nil||plan.root.owner==nil||plan.root.owner.Info==nil||
        len(f.Results)==0||len(f.Results)>16||(len(local.ErrorReads)==0&&binding==nil)||(len(local.ErrorReads)!=0&&binding!=nil)||f.Decl!=plan.root.decl||f.Body!=plan.root.decl.Body{return fail("exact original private receiver method")}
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
        if ident,ok:=n.(*ast.Ident);ok&&info.Uses[ident]==resultObject&&(binding==nil||!binding.allowed[ident]){problem="unproved direct named error slot source use";return false}
        stmt,ok:=n.(*ast.ReturnStmt);if !ok{return true}
        if len(stmt.Results)!=len(f.Results){problem="unproved bare or tuple-expanded original result";return false}
        expr:=ast.Unparen(stmt.Results[last]);sp:=p.SpanNode(stmt);esp:=p.SpanNode(expr)
        if sp.File!=f.File||esp.File!=f.File||sp.End<=sp.Start||esp.End<=esp.Start||returns[sp].stmt!=nil{problem="different actual checked return span";return false}
        row:=sourceReturn{stmt:stmt,expr:expr}
        if id,ok:=expr.(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("nil"){
            row.kind="canonical_nil";nilReturns++
        }else if binding!=nil&&expr==binding.returned{
            row.kind="caller_cut_error";errorReturns++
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
    proof:=&typedIRFocusedRootCutNamedErrorResult{ResultIndex:last,Symbol:resultSymbol,Type:resultType,Caller:binding}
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
            targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return fail(e.Error())}
            for _,target:=range targets{
                if target.Symbol!=resultSymbol||target.Place!=0{continue}
                if op.Op!=IRDeclare||op.Symbol!=resultSymbol||block.ID!=f.Entry||op.Span!=declSpan||op.Type!=resultType||declareAt>=0||len(op.Inputs)!=0||len(op.Places)!=0||len(op.Results)!=0{return fail("exact actual named error zero declaration")}
                declareAt=at;declarations++
            }
            for _,id:=range op.Places{
                if id==0||int(id)>=len(f.Places){return fail("different physical result place")}
                pl:=f.Places[id]
                if pl.Kind!=IRPlaceSymbol||pl.Symbol!=resultSymbol{continue}
                if binding!=nil&&op.Op==IRLoad&&len(op.Results)==1&&len(op.Places)==1&&((block.ID==binding.CutBlock&&at==binding.GuardLoadInstruction&&id==binding.GuardLoadPlace&&op.Results[0]==binding.GuardValue)||(block.ID==binding.ReturnBlock&&at==binding.ReturnLoadInstruction&&id==binding.ReturnLoadPlace&&op.Results[0]==binding.ReturnValue)){continue}
                if binding!=nil&&block.ID==binding.CutBlock&&at==binding.StoreInstruction&&id==binding.StorePlace&&op.Op==IRStore&&len(op.Inputs)==1&&op.Inputs[0]==binding.CutValue{continue}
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
                }else if source.kind=="caller_cut_error"{
                    if binding==nil||block.ID!=binding.ReturnBlock||point.index!=binding.ReturnLoadInstruction||value!=binding.ReturnValue||point.op.Op!=IRLoad{return fail("exact actual returned caller cut identity")}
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

 // Rejoin the physical named slot return proof to the actual rendered
 // frame, rather than taking the presence of cut calls as return proof.
 // Whitespace-only separators have no bearing on the ordered statements.
 func typedIRFocusedRootCutRenderedErrorReturns(raw,sha string,proof *typedIRFocusedRootCutNamedErrorResult,slots []string,initial IRValueID,blockCount int)error{
    fail:=func()error{return fmt.Errorf("different actual rendered named error return slot and sampled value")}
    if proof==nil||len(raw)==0||len(raw)>128<<10||externalSHA([]byte(raw))!=sha||len(slots)==0||proof.ResultIndex!=len(slots)-1||
        initial==0||blockCount<=0||len(proof.Returns)==0{return fail()}
    errSlot:=slots[proof.ResultIndex]
    for _,slot:=range slots{if slot==""||strings.ContainsAny(slot," \t\r\n().;"){return fail()}}
    loaded:=make([]string,len(slots))
    for j,slot:=range slots{loaded[j]=slot+".load()"}
    expectedReturn:="return "+irResultType(loaded)+";"
    storePrefix:="("+errSlot+").store("
    rebindPrefix:=errSlot+" = "
    expectedRebind:=rebindPrefix+"crate::go_memory::Place::new(<crate::go_root_cut_abi::RootCutError>::default());"
    expectedStore:=func(v IRValueID)string{return fmt.Sprintf("%s(t_%d).clone());",storePrefix,v)}
    expectedNil:=func(v IRValueID)string{return fmt.Sprintf("t_%d = crate::go_root_cut_abi::RootCutError::Nil;",v)}
    if proof.Caller!=nil{
        expectedRebind=rebindPrefix+"crate::go_memory::Place::new(<crate::go_interface::InterfaceValue>::default());"
        expectedNil=func(v IRValueID)string{return fmt.Sprintf("t_%d = crate::go_interface::InterfaceValue::nil();",v)}
    }
    expectedLoad:=func(v IRValueID)string{return fmt.Sprintf("t_%d = (%s).load();",v,errSlot)}
    // All semantically observed error operations must be direct
    // statements of their actual source dispatch arm.
    dispatch,outside,e:=typedIRFocusedRootCutDispatchLines(raw,blockCount,proof.InitialBlock);if e!=nil{return fail()}
    blocks:=map[IRBlockID][]string{}
    isEffect:=func(line string)bool{return strings.Contains(line,storePrefix)||strings.Contains(line,errSlot+".store(")||strings.HasPrefix(line,rebindPrefix)||strings.HasPrefix(line,"return ")}
    isSample:=func(line string)bool{
        for _,row:=range proof.Returns{if strings.HasPrefix(line,fmt.Sprintf("t_%d = ",row.Value)){return true}}
        if proof.Caller!=nil&&strings.HasPrefix(line,fmt.Sprintf("t_%d = ",proof.Caller.GuardValue)){return true}
        return strings.HasPrefix(line,fmt.Sprintf("t_%d = ",initial))
    }
    for _,row:=range outside{if isEffect(row.code)||isSample(row.code){return fail()}}
    for block,lines:=range dispatch{
        blocks[block]=[]string{}
        for _,row:=range lines{
            if isEffect(row.code)||isSample(row.code){
                if !row.direct{return fail()}
                blocks[block]=append(blocks[block],row.raw)
            }
        }
    }
    if len(blocks)!=blockCount{return fail()}
    rows:=map[IRBlockID]typedIRFocusedRootCutErrorReturn{}
    for _,row:=range proof.Returns{if row.Block==0||row.ResultSymbol!=proof.Symbol||row.Value==0||blocks[row.Block]==nil||rows[row.Block].Value!=0{return fail()};rows[row.Block]=row}
    if blocks[proof.InitialBlock]==nil{return fail()}
    for id,lines:=range blocks{
        row,ok:=rows[id]
        expected:=[]string{}
        if id==proof.InitialBlock{expected=append(expected,expectedRebind,expectedNil(initial),expectedStore(initial))}
        if proof.Caller!=nil&&id==proof.Caller.CutBlock{expected=append(expected,expectedStore(proof.Caller.CutValue),expectedLoad(proof.Caller.GuardValue))}
        if ok{
            produce:=""
            switch row.Kind{
            case "canonical_nil":if row.ErrorReadSymbol!=0{return fail()};produce=expectedNil(row.Value)
            case "caller_cut_error":if proof.Caller==nil||row.Value!=proof.Caller.ReturnValue{return fail()};produce=expectedLoad(row.Value)
            case "independent_error_read":if row.ErrorReadSymbol==0{return fail()};produce=fmt.Sprintf("t_%d = Cut::read_error_%d();",row.Value,row.ErrorReadSymbol)
            default:return fail()
            }
            expected=append(expected,produce,expectedStore(row.Value),expectedReturn)
        }
        actual:=lines
        if len(actual)!=len(expected){return fail()}
        for j:=range expected{if actual[j]!=expected[j]{return fail()}}
    }
    return nil
}

 // The ordinary simple-CFG emitter uses exactly one loop/match pc.
 // Preserve raw statement text, but compute lexical depth in code
 // only. This bounded witness does not parse arbitrary Rust.
 type typedIRFocusedRootCutDispatchLine struct{raw,code string;direct bool}
 func typedIRFocusedRootCutDispatchLines(raw string,blockCount int,entry IRBlockID)(map[IRBlockID][]typedIRFocusedRootCutDispatchLine,[]typedIRFocusedRootCutDispatchLine,error){
    fail:=func()(map[IRBlockID][]typedIRFocusedRootCutDispatchLine,[]typedIRFocusedRootCutDispatchLine,error){return nil,nil,fmt.Errorf("different lexical root-cut dispatch arms")}
    if len(raw)==0||len(raw)>128<<10||blockCount<=0||entry==0||int(entry)>blockCount{return fail()}
    code,e:=typedIRRustCodeOnly(raw);if e!=nil{return fail()}
    original,masked:=strings.Split(raw,"\n"),strings.Split(code,"\n")
    if len(original)!=len(masked){return fail()}
    blocks:=map[IRBlockID][]typedIRFocusedRootCutDispatchLine{}
    outside:=[]typedIRFocusedRootCutDispatchLine{}
    var block IRBlockID
    depth,dispatch,armDepth:=0,-1,-1
    dispatchSeen,entrySeen,wildcardSeen:=false,false,false
    entryLine:=fmt.Sprintf("let mut pc: u32 = %d;",entry)
    previousCode:=""
    for j,row:=range original{
        line,lex:=strings.TrimSpace(row),strings.TrimSpace(masked[j])
        before:=depth
        depth+=strings.Count(lex,"{")-strings.Count(lex,"}")
        if depth<0{return fail()}
        if strings.HasPrefix(lex,"let mut pc")||strings.HasPrefix(lex,"let pc"){
            if entrySeen||dispatchSeen||block!=0||before!=1||depth!=before||lex!=entryLine||line!=entryLine{return fail()}
            entrySeen=true
        }
        if entrySeen&&!dispatchSeen&&lex!=""&&lex!=entryLine&&lex!="loop {"&&lex!="match pc {"{return fail()}
        if entrySeen&&!dispatchSeen&&lex=="loop {"&&(previousCode!=entryLine||line!="loop {"){return fail()}
        if lex=="match pc {"{
            if line!="match pc {"||!entrySeen||dispatchSeen||block!=0||before!=2||depth!=before+1||previousCode!="loop {"{return fail()}
            dispatchSeen=true;dispatch=depth;previousCode=lex;continue
        }
        if block==0&&strings.HasPrefix(lex,"pc = "){return fail()}
        if lex!=""{previousCode=lex}
        if dispatch>=0&&before==dispatch&&block==0&&line==`_ => unreachable!("invalid Go IR program counter"),`{
            if wildcardSeen||len(blocks)!=blockCount||depth!=before||!strings.HasPrefix(lex,"_ => unreachable!("){return fail()}
            wildcardSeen=true
        }else if dispatch>=0&&before==dispatch&&strings.HasSuffix(lex," => {"){
            leading:=strings.TrimSuffix(lex," => {")
            n,err:=strconv.Atoi(leading)
            if err!=nil||line!=fmt.Sprintf("%d => {",n)||wildcardSeen||n!=len(blocks)+1||n>blockCount||block!=0||blocks[IRBlockID(n)]!=nil||depth!=before+1{return fail()}
            block=IRBlockID(n);armDepth=depth;blocks[block]=[]typedIRFocusedRootCutDispatchLine{};continue
        }else if dispatch>=0&&before==dispatch&&block==0&&lex!=""&&lex!="}"{return fail()}
        if block!=0&&depth<armDepth{
            if depth!=dispatch||lex!="}"||line!="}"{return fail()};block=0;armDepth=-1;continue
        }
        if line!=""{
            x:=typedIRFocusedRootCutDispatchLine{raw:line,code:lex,direct:before==armDepth&&depth==before}
            if block!=0{blocks[block]=append(blocks[block],x)}else{outside=append(outside,x)}
        }
        if dispatch>=0&&depth<dispatch{if block!=0||!wildcardSeen||depth!=dispatch-1||lex!="}"||line!="}"{return fail()};dispatch=-1}
    }
    if !entrySeen||!dispatchSeen||!wildcardSeen||dispatch!=-1||block!=0||depth!=0||len(blocks)!=blockCount||blocks[entry]==nil{return fail()}
    return blocks,outside,nil
 }
