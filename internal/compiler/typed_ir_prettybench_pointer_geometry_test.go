//go:build rg_prettybench_pointer_geometry

package compiler

import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "testing"
)

// Dedicated read-only source witness. The workflow independently checks
// the unchanged original tree and its original versioned module cache.
// This measures the actual lowered local geometry before the failing
// native formatter planner. No emitter, provider or runtime authority.
func TestTypedIRPrettybenchActualPointerLocalGeometry(t *testing.T){
    source:=os.Getenv("RG_PRETTYBENCH_POINTER_SOURCE")
    if source==""{t.Fatal("missing exact original source witness root")}
    typedIRErrorsJoinRequireOrdinaryProfile(t,true)
    p,err:=loadTypedIRWithOrdinaryArchiveIntent(source,".","omit","","","",false,nil,"","",true)
    if err!=nil||p==nil||p.archiveSource==nil{t.Fatal("actual checked original archived source unavailable",err)}
    b,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||b==nil||b.Program!=p||b.Graph==nil{t.Fatal("actual original graph unavailable",err)}
    var inventory *typedIRInterfaceInventory
    // Match the existing ordinary local-demand phase only. Stop before
    // inventory.finish(), which is the measured formatter refusal.
    for pass:=0;pass<16;pass++{
        if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual checked original lowering",err)}
        inventory,err=collectTypedIRInterfaceInventory(p,b)
        if err!=nil||inventory==nil||inventory.q==nil{t.Fatal("actual original interface census",err)}
        roots,e:=inventory.localRoots();if e!=nil{t.Fatal(e)}
        before,closures:=len(b.Graph.instances),len(b.Graph.closures)
        if b.Graph.expanded!=before{t.Fatal("incomplete actual local graph")}
        if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
        after,newClosures:=len(b.Graph.instances),len(b.Graph.closures)
        if after<before||newClosures<closures||b.Graph.expanded!=after{t.Fatal("different actual local demand graph")}
        if after==before&&newClosures==closures{break}
        if pass==15{t.Fatal("bounded actual graph did not settle")}
        if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
    }
    f:=p.Function(p.Entry)
    if f==nil||f.Decl==nil||f.Body==nil||f.Decl.Name.Name!="main"||f.Package==0||
        f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Path!="prettybench.go"||
        externalSHA(p.Files[f.File].Source)!="2756de12085126f992368fcf38d3696882327c753e5b2885e33140d29f39bc6b"{
        t.Fatal("different original checked main declaration")
    }
    if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("actual ordinary original local IR",e)}
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Info==nil||owner.Type==nil||owner.Type.Path()!="github.com/cespare/prettybench"||
        inventory.q.familyBindings!=b{t.Fatal("different actual checked source/instance custody")}
    info:=owner.Info
    var call *ast.CallExpr
    var target *types.Func
    ast.Inspect(f.Body,func(n ast.Node)bool{
        x,ok:=n.(*ast.CallExpr);if !ok{return true}
        sel,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);if !ok{return true}
        fn,ok:=info.Uses[sel.Sel].(*types.Func)
        if ok&&fn.Pkg()!=nil&&fn.Pkg().Path()=="fmt"&&fn.Name()=="Print"{
            if call!=nil{t.Fatal("different exact original direct fmt site")};call=x;target=fn
        }
        return true
    })
    if call==nil||target==nil||len(call.Args)!=1||p.SpanNode(call).Start!=4269||p.SpanNode(call).End!=4296{
        t.Fatal("different exact original formatter argument source")
    }
    id,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
    if !ok{t.Fatal("different actual original pointer argument identifier")}
    object,ok:=info.Uses[id].(*types.Var)
    if !ok||object==nil||!types.Identical(info.TypeOf(id),object.Type()){t.Fatal("different checked original pointer argument")}
    slot:=b.locals[f.Instance][object]
    if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=object{t.Fatal("different exact original pointer slot")}
    d,err:=inventory.q.nativeFmtDomainCensus(f);if err!=nil{t.Fatal("actual original physical formatter census",err)}
    var actual IRInstr
    var block IRBlockID
    index:=-1
    for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
        if op.Op!=IRCall||op.Span!=p.SpanNode(call)||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=target{continue}
        if block!=0{t.Fatal("different unique original physical formatter site")}
        block,index,actual=bb.ID,j,op
    }}
    if block!=12||index!=3||len(actual.Inputs)!=1{t.Fatal("different observed original formatter coordinate",block,index)}
    pack:=d.defs[actual.Inputs[0]]
    if pack.Op!=IRComposite||len(pack.Inputs)!=1||len(pack.Results)!=1||pack.Results[0]!=actual.Inputs[0]{
        t.Fatal("different actual original variadic pack")
    }
    box:=d.defs[pack.Inputs[0]]
    if box.Op!=IRBox||len(box.Inputs)!=1||len(box.Results)!=1||box.Results[0]!=pack.Inputs[0]{t.Fatal("different actual original interface box")}
    value:=box.Inputs[0]
    load:=d.defs[value]
    if load.Op!=IRLoad||len(load.Places)!=1||load.Places[0]==0||int(load.Places[0])>=len(f.Places)||
        f.Places[load.Places[0]].Symbol!=slot{t.Fatal("different actual selected pointer slot load")}
    spanText:=func(s IRSpan)string{
        if s.File!=f.File||s.Start<0||s.End<s.Start||s.End>len(p.Files[f.File].Source)||s.End-s.Start>256{return ""}
        return string(p.Files[f.File].Source[s.Start:s.End])
    }
    type sourceRow struct{
        Span IRSpan `json:"span"`
        Text string `json:"text"`
        Definition bool `json:"definition"`
    }
    sourceIDs:=[]sourceRow{}
    ast.Inspect(f.Body,func(n ast.Node)bool{
        v,ok:=n.(*ast.Ident);if ok&&info.ObjectOf(v)==object{
            s:=p.SpanNode(v);sourceIDs=append(sourceIDs,sourceRow{s,spanText(s),info.Defs[v]==object})
        }
        return true
    })
    type row struct{
        Block IRBlockID `json:"block"`
        Index int `json:"index"`
        Op string `json:"op"`
        Span IRSpan `json:"span"`
        Text string `json:"text"`
        Type IRTypeID `json:"type"`
        Place IRPlaceID `json:"place"`
        PlaceType IRTypeID `json:"place_type"`
        PlaceSpan IRSpan `json:"place_span"`
        PlaceText string `json:"place_text"`
        Inputs []IRValueID `json:"inputs"`
        Results []IRValueID `json:"results"`
        StrictLoadSpan bool `json:"strict_load_span"`
        MethodJoin bool `json:"exact_unchanged_bound_receiver_join"`
        MethodIndex int `json:"method_index"`
        MethodSpan IRSpan `json:"method_span"`
        MethodText string `json:"method_text"`
        MethodCandidates []map[string]any `json:"actual_method_candidates,omitempty"`
        StoredProducer map[string]any `json:"stored_producer,omitempty"`
    }
    opName:=func(op IROp)string{
        switch op{case IRDeclare:return "declare";case IRLoad:return "load";case IRStore:return "store";case IRComposite:return "composite";case IRNew:return "new";case IRAddress:return "address"}
        return fmt.Sprint(op)
    }
    geometry:=[]row{}
    methodSpanMismatches:=0
    allLoadSpanMismatches:=0
    receiptCheckFailures:=0
    for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
        var place IRPlaceID
        for _,pid:=range op.Places{
            if pid!=0&&int(pid)<len(f.Places)&&f.Places[pid].Symbol==slot{
                if place!=0{t.Fatal("different original multiple pointer slot operands")};place=pid
            }
        }
        if place==0&&op.Symbol!=slot{continue}
        r:=row{Block:bb.ID,Index:j,Op:opName(op.Op),Span:op.Span,Text:spanText(op.Span),Type:op.Type,Place:place,
            Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...),MethodIndex:-1}
        if place!=0{
            pl:=f.Places[place];r.PlaceType=pl.Type;r.PlaceSpan=pl.Span;r.PlaceText=spanText(pl.Span)
            if op.Op==IRStore&&len(op.Inputs)==1{
                src,ok:=d.defs[op.Inputs[0]];if !ok{t.Fatal("missing actual pointer store producer")}
                r.StoredProducer=map[string]any{"op":opName(src.Op),"span":src.Span,"text":spanText(src.Span),"type":src.Type,"symbol":src.Symbol,
                    "inputs":src.Inputs,"results":src.Results,"places":src.Places,"composite_keys":src.CompositeKeys}
            }
            r.StrictLoadSpan=op.Span==pl.Span
            if op.Op==IRLoad&&!r.StrictLoadSpan{
                allLoadSpanMismatches++
                if len(op.Results)!=1{t.Fatal("different actual pointer receiver sample result")}
                for mj,method:=range bb.Instrs{
                    if method.Op!=IRMethodRef{continue}
                    usesValue:=false
                    for _,input:=range method.Inputs{if input==op.Results[0]{usesValue=true}}
                    if !usesValue{continue}
                    // Retain the actual raw candidate and individual
                    // existing join predicates even when any gate fails.
                    // This is measurement only, not a relaxed join.
                    exactInput:=len(method.Inputs)==1&&method.Inputs[0]==op.Results[0]
                    spanMatches:=method.Span==op.Span
                    pointerMode:=method.Receiver==IRReceiverPointer
                    noFieldPath:=len(method.FieldPath)==0
                    oneResult:=len(method.Results)==1
                    afterLoad:=mj>j
                    candidate:=map[string]any{
                        "block":bb.ID,"index":mj,"raw":method,"span_text":spanText(method.Span),
                        "expected_pointer_mode":IRReceiverPointer,"ordinary_copy_mode":IRReceiverCopy,
                        "exact_input":exactInput,"span_matches":spanMatches,"pointer_mode_matches":pointerMode,
                        "no_field_path":noFieldPath,"one_result":oneResult,"after_load":afterLoad,
                    }
                    receipt,e:=b.checkedBoundMethodSite(f,method)
                    candidate["receipt_present"]=receipt!=nil
                    candidate["receipt_error"]=""
                    if e!=nil{candidate["receipt_error"]=e.Error()}
                    rawShape:=exactInput&&spanMatches&&noFieldPath&&oneResult&&afterLoad
                    receiptCheckFailed:=rawShape&&(e!=nil||receipt==nil)
                    candidate["receipt_check_failed"]=receiptCheckFailed
                    if receiptCheckFailed{receiptCheckFailures++}
                    validReceipt:=false;receiverJoin:=false
                    if receipt!=nil{
                        sameBlock:=receipt.block==bb.ID
                        sameIndex:=receipt.instructionIndex==mj
                        hasSelector:=receipt.selector!=nil
                        hasBase:=receipt.ref.ReceiverBase!=nil
                        unchangedType:=receipt.ref.ReceiverType!=nil&&receipt.ref.DeclaredReceiver!=nil&&
                            types.Identical(receipt.ref.ReceiverType,receipt.ref.DeclaredReceiver)
                        noReceiverPath:=len(receipt.ref.ReceiverPath)==0
                        candidate["receipt_block"]=receipt.block;candidate["receipt_index"]=receipt.instructionIndex
                        candidate["receipt_block_matches"]=sameBlock;candidate["receipt_index_matches"]=sameIndex
                        candidate["receipt_selector_present"]=hasSelector;candidate["receipt_base_present"]=hasBase
                        candidate["receipt_mode"]=receipt.ref.ReceiverMode
                        candidate["unchanged_receiver_type"]=unchangedType;candidate["no_receiver_path"]=noReceiverPath
                        if receipt.ref.ReceiverType!=nil{candidate["receiver_type"]=types.TypeString(receipt.ref.ReceiverType,nil)}
                        if receipt.ref.DeclaredReceiver!=nil{candidate["declaring_type"]=types.TypeString(receipt.ref.DeclaredReceiver,nil)}
                        if receipt.ref.Origin!=nil{candidate["method_origin"]=receipt.ref.Origin.FullName()}
                        if hasSelector{candidate["selector_span"]=p.SpanNode(receipt.selector)}
                        if hasBase{
                            candidate["base_span"]=p.SpanNode(receipt.ref.ReceiverBase)
                            receiver,ok:=ast.Unparen(receipt.ref.ReceiverBase).(*ast.Ident)
                            candidate["receiver_ident"]=ok
                            objectMatches:=ok&&info.Uses[receiver]==object
                            placeMatches:=ok&&p.SpanNode(receiver)==pl.Span
                            selectorMatches:=hasSelector&&p.SpanNode(receipt.selector)==op.Span
                            candidate["receiver_object_matches"]=objectMatches
                            candidate["receiver_place_span_matches"]=placeMatches
                            candidate["selector_load_span_matches"]=selectorMatches
                            receiverJoin=objectMatches&&placeMatches&&selectorMatches
                        }
                        validReceipt=e==nil&&sameBlock&&sameIndex&&hasSelector&&hasBase&&unchangedType&&noReceiverPath
                    }
                    r.MethodCandidates=append(r.MethodCandidates,candidate)
                    if !exactInput||!spanMatches||!pointerMode||!noFieldPath||!oneResult||!afterLoad||!validReceipt||!receiverJoin{continue}
                    if r.MethodJoin{t.Fatal("different unique actual bound method receiver receipt")}
                    r.MethodJoin=true;r.MethodIndex=mj;r.MethodSpan=method.Span;r.MethodText=spanText(method.Span)
                }
                if r.MethodJoin{methodSpanMismatches++}
            }
        }
        geometry=append(geometry,r)
    }}
    result:=map[string]any{
        "status":"actual_local_pointer_geometry_observed","original_source_sha256":externalSHA(p.Files[f.File].Source),
        "entry_instance":f.Instance,"entry_symbol":f.Symbol,"original_fmt_block":block,"original_fmt_instruction":index,
        "original_fmt_span":p.SpanNode(call),"pointer_slot":slot,"pointer_type":types.TypeString(object.Type(),nil),
        "pointer_value":value,"pointer_load_place":load.Places[0],"pointer_private_local":d.locals[slot],
        "pointer_slot_escaped":d.escaped[slot],"same_block_assignment":d.definite[value],
        "pointer_slot_type":p.Symbols[slot].Type,"pointer_slot_package":p.Symbols[slot].Package,"frame_package":f.Package,
        "pointer_slot_global":p.Symbols[slot].Global,"pointer_slot_external":p.Symbols[slot].External,
        "frame_body_exact":f.Body==f.Decl.Body,"frame_captures":len(f.Captures),"frame_cells":len(f.CapturedCells),
        "all_store_values":d.writes[slot],"source_identifiers":sourceIDs,"physical_slot_rows":geometry,
        "strict_span_mismatches":allLoadSpanMismatches,"exact_bound_receiver_span_mismatches":methodSpanMismatches,
        "bound_receiver_receipt_check_failures":receiptCheckFailures,
        "pointer_non_nil":d.pointerNonNil(value,map[IRValueID]bool{}),
        "checked_local_assignment":d.checkedPointerLocalAssignment(value,slot),
        "ordinary_function_verified":true,"source_only":true,"emitted":false,"native":false,"rust":false,
    }
    if len(sourceIDs)==0||len(geometry)==0||len(sourceIDs)>32||len(geometry)>64{t.Fatal("different bounded actual pointer geometry")}
    raw,e:=json.Marshal(result);if e!=nil{t.Fatal(e)}
    fmt.Printf("PRETTYBENCH_POINTER_GEOMETRY %s\n",raw)
    if receiptCheckFailures!=0{
        t.Fatalf("actual bound-receiver receipt check failed at %d measured candidate(s); see exact raw geometry above",receiptCheckFailures)
    }
}
