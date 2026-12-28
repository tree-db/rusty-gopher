package compiler

import("fmt";"strings")
// Render the actual sealed and source-rejoined frame's ordinary opcodes
 // into an independent dispatch transcript. This checks emitted custody,
 // not the semantic correctness of the ordinary opcode renderer; runtime
 // qualification is separate. No previous application is rebuilt here.
 func typedIRFocusedRootCutRenderedWholeDispatch(raw,sha string,e irRustEmitter,f *IRFunction)error{
    fail:=func()error{return fmt.Errorf("different exact rendered private tuple loop dispatch")}
    if f==nil||e.fn!=f||e.focusedRootCutFragment==nil||f.Entry==0||len(raw)==0||len(raw)>128<<10||
        externalSHA([]byte(raw))!=sha||len(f.Results)==0{return fail()}
    r:=*e.focusedRootCutFragment
    r.rendered=map[typedIRFocusedRootCutSite]bool{}
    e.focusedRootCutFragment=&r
    trim:=func(s string)[]string{var rows []string;for _,line:=range strings.Split(s,"\n"){if line=strings.TrimSpace(line);line!=""{rows=append(rows,line)}};return rows}
    // Independently reconstruct the actual frame signature and slot/value
    // initialization, rather than accepting arbitrary code before dispatch.
    params:=[]string{};rets:=[]string{}
    args:=append([]IRSymbolID{f.Receiver},f.Params...)
    seen:=map[IRSymbolID]bool{}
    var pre strings.Builder
    for _,id:=range args{
        if seen[id]{return fail()};seen[id]=true
        s,err:=e.symbolRow(id);if err!=nil{return err};rt,err:=e.rustType(s.Type);if err!=nil{return err}
        params=append(params,"mut "+e.local(id)+": "+rt)
    }
    for _,id:=range f.Results{s,err:=e.symbolRow(id);if err!=nil{return err};rt,err:=e.rustType(s.Type);if err!=nil{return err};rets=append(rets,rt)}
    fmt.Fprintf(&pre,"pub fn %s<Cut: crate::go_root_cut_abi::RootCuts>(%s) -> %s {\n",e.unqualified(f.Symbol),strings.Join(params,", "),irResultType(rets))
    for _,id:=range args{
        init,handled,err:=e.memorySlotInit(id,e.local(id));if err!=nil{return err}
        if handled{fmt.Fprintf(&pre,"let mut %s = %s;\n",e.local(id),init)}
    }
    for _,id:=range append(append([]IRSymbolID(nil),f.Results...),f.Locals...){
        if seen[id]{continue};seen[id]=true
        s,err:=e.symbolRow(id);if err!=nil{return err};if s.Global{return fail()}
        rt,err:=e.rustType(s.Type);if err!=nil{return err};z,err:=e.zero(s.Type);if err!=nil{return err}
        init,handled,err:=e.memorySlotInit(id,z);if err!=nil{return err}
        if handled{fmt.Fprintf(&pre,"let mut %s: %s<%s> = %s;\n",e.local(id),e.slotCarrier(id),rt,init)}else{fmt.Fprintf(&pre,"let mut %s: %s = %s;\n",e.local(id),rt,z)}
    }
    for _,v:=range f.Values[1:]{
        rt,err:=e.rustType(v.Type);if err!=nil{return err};z,err:=e.zero(v.Type);if err!=nil{return err}
        fmt.Fprintf(&pre,"let mut %s: %s = %s;\n",e.value(v.ID),rt,z)
    }
    fmt.Fprintf(&pre,"let mut pc: u32 = %d;\nloop {\n",f.Entry)
    pre.WriteString("_ => unreachable!(\"invalid Go IR program counter\"),\n}\n}\n}\n")
    expectedOutside:=trim(pre.String())
    expectedBlocks:=map[IRBlockID][]string{}
    for _,block:=range f.Blocks[1:]{
        var expected strings.Builder
        e.block=block.ID
        for at,op:=range block.Instrs{
            e.instructionIndex=at
            code,err:=e.instruction(op);if err!=nil{return err};expected.WriteString(code)
        }
        code,err:=e.terminator(block.Term);if err!=nil{return err};expected.WriteString(code)
        expectedBlocks[block.ID]=trim(expected.String())
    }
    if len(r.rendered)!=len(r.cutCalls)+len(r.methodRefs)+len(r.panicSites)+len(r.errorNilSites)+len(r.errorReadSites)+len(r.scalarReadSites){return fail()}
    return typedIRFocusedRootCutVerifyWholeDispatch(raw,sha,f.Entry,expectedBlocks,expectedOutside)
 }

 func typedIRFocusedRootCutVerifyWholeDispatch(raw,sha string,entry IRBlockID,expectedBlocks map[IRBlockID][]string,expectedOutside []string)error{
    fail:=func()error{return fmt.Errorf("different exact rendered private root dispatch")}
    if externalSHA([]byte(raw))!=sha||len(expectedBlocks)==0||len(expectedOutside)==0{return fail()}
    blocks,outside,err:=typedIRFocusedRootCutDispatchLines(raw,len(expectedBlocks),entry);if err!=nil{return err}
    same:=func(actual []typedIRFocusedRootCutDispatchLine,expected []string)bool{
        if len(actual)!=len(expected){return false};for j,row:=range actual{if row.raw!=expected[j]{return false}};return true
    }
    if !same(outside,expectedOutside)||len(blocks)!=len(expectedBlocks){return fail()}
    for block,expected:=range expectedBlocks{if len(expected)==0||!same(blocks[block],expected){return fail()}}
    return nil
 }

type typedIRArchiveRootCutDispatchTermRow struct{
    Block IRBlockID `json:"block"`
    Kind string `json:"kind"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Inputs []IRValueID `json:"inputs"`
    Targets []IRBlockID `json:"targets"`
    UseResultSlots bool `json:"use_result_slots"`
}
type typedIRArchiveRootCutDispatchControl struct{
    Entry IRBlockID `json:"entry"`
    Terms []typedIRArchiveRootCutDispatchTermRow `json:"terms"`
}
func typedIRArchiveRootCutDispatchTerm(f *IRFunction,b IRBlock,span func(IRSpan)(typedIRArchiveLocalIRSpan,error),budget *typedIRArchiveFocusBudget)(typedIRArchiveRootCutDispatchTermRow,error){
    fail:=func()(typedIRArchiveRootCutDispatchTermRow,error){return typedIRArchiveRootCutDispatchTermRow{},fmt.Errorf("unproved checked root-cut dispatch terminator")}
    if f==nil||b.ID==0||int(b.ID)>=len(f.Blocks)||span==nil||budget==nil{return fail()}
    t:=b.Term
    row:=typedIRArchiveRootCutDispatchTermRow{Block:b.ID,Inputs:append([]IRValueID{},t.Inputs...),Targets:append([]IRBlockID{},t.Targets...),UseResultSlots:t.UseResultSlots}
    switch t.Kind{
    case IRJump:row.Kind="jump";if len(t.Targets)!=1||len(t.Inputs)!=0||t.UseResultSlots{return fail()}
    case IRBranch:row.Kind="branch";if len(t.Targets)!=2||len(t.Inputs)!=1||t.UseResultSlots{return fail()}
    case IRReturn:row.Kind="return";if len(t.Targets)!=0||(t.UseResultSlots&&len(t.Inputs)!=0){return fail()}
    case IRUnreachable:row.Kind="unreachable";if len(t.Targets)!=0||len(t.Inputs)!=0||t.UseResultSlots{return fail()}
    default:return fail()
    }
    for _,target:=range t.Targets{if target==0||int(target)>=len(f.Blocks){return fail()}}
    for _,value:=range t.Inputs{if value==0||int(value)>=len(f.Values){return fail()}}
    sp,e:=span(t.Span);if e!=nil{return row,e};row.Span=sp
    if e=budget.spendReceipt(len(row.Inputs)+len(row.Targets)+2,row.Kind);e!=nil{return row,e}
    return row,nil
}
