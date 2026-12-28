package compiler

// Shared ordinary sealed dispatch source custody, independent of the
// selected root kind. The lexer/arm verifier below is the exact qualified
// #2047 implementation extracted from the named-result source helper.
// A caller must separately authenticate the actual ordinary source/IR
// frame and choose the number of exact renderer capability sites.
import("fmt";"strconv";"strings")

func typedIRFocusedRootCutRenderedOrdinaryDispatch(raw,sha string,e irRustEmitter,f *IRFunction,expectedRendered int)error{
    fail:=func()error{return fmt.Errorf("different exact rendered private ordinary dispatch")}
    if f==nil||e.fn!=f||e.focusedRootCutFragment==nil||!e.focusedRootCutFragment.matches(e)||f.Entry==0||len(raw)==0||len(raw)>128<<10||
        externalSHA([]byte(raw))!=sha||expectedRendered<0{return fail()}
    // Preserve the exact checked direct cut capabilities and independently
    // replay only the ordinary *renderer* over this same physical frame.
    // This is source custody, not execution or a semantic oracle. The
    // private caller must separately exclude any map-specific state.
    r:=*e.focusedRootCutFragment
    r.rendered=map[typedIRFocusedRootCutSite]bool{}
    e.focusedRootCutFragment=&r
    trim:=func(s string)[]string{var rows []string;for _,line:=range strings.Split(s,"\n"){if line=strings.TrimSpace(line);line!=""{rows=append(rows,line)}};return rows}
    params,seen,err:=e.callableCaptureParams(f)
    if err!=nil{return err}
    if seen==nil{seen=map[IRSymbolID]bool{}}
    rets:=[]string{}
    args:=append([]IRSymbolID{},f.Params...)
    if f.Receiver!=0{args=append([]IRSymbolID{f.Receiver},args...)}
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
    if len(r.rendered)!=expectedRendered{return fail()}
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
