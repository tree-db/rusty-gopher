package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "regexp"
    "sort"
    "strconv"
    "strings"
)

// The ordinary stack optimization may choose a different actual Go
// capacity after inlining and escape analysis. For a proved capacity-
// blind consumer, use the existing heap growth implementation as one
// deterministic valid capacity policy, not as a native-default-capacity
// claim. This receipt never sets Compiler.heapClasses or changes flags.
func typedIRCollectLocalHeapPolicy(profile *typedIRStockProfile)(string,string,error){
    fail:=func()(string,string,error){return "","",fmt.Errorf("missing authenticated Collect capacity policy table")}
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        !filepath.IsAbs(profile.GoRoot){return fail()}
    const pkgPath="internal/runtime/gc"
    const name="sizeclasses.go"
    const rel=pkgPath+"/"+name
    expected:=heapSources[rel]
    if len(expected)!=64{return fail()}
    meta,ok:=profile.packages[pkgPath]
    if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!=pkgPath||meta.Name!="gc"||
        meta.ForTest!=""||meta.Export==""||!filepath.IsAbs(meta.Dir){return fail()}
    root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil{return "","",err}
    dir:=filepath.Join(root,"src",filepath.FromSlash(pkgPath))
    selected,err:=filepath.EvalSymlinks(meta.Dir);if err!=nil||selected!=dir{return fail()}
    canonical,err:=filepath.EvalSymlinks(dir);if err!=nil||canonical!=dir{return fail()}
    path:=filepath.Join(dir,name)
    // Only this actual selected data file is used. No package startup
    // authority or claim about default Go compiler optimization follows.
    goCount,compiledCount:=0,0
    for _,file:=range meta.GoFiles{if file==name{goCount++}}
    for _,file:=range profile.compiledGoFiles[pkgPath]{
        if file==name||file==path{compiledCount++}
    }
    if goCount!=1||compiledCount!=1{return fail()}
    actual,err:=filepath.EvalSymlinks(path);if err!=nil||actual!=path{return fail()}
    info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){return fail()}
    raw,err:=os.ReadFile(path)
    if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=expected{return fail()}
    match:=regexp.MustCompile(`var SizeClassToSize = [^{]+\{([0-9, ]+)\}`).FindSubmatch(raw)
    if len(match)!=2{return fail()}
    classes:=string(match[1])
    items:=strings.Split(classes,",")
    last:=-1
    for _,item:=range items{
        n,err:=strconv.Atoi(strings.TrimSpace(item))
        if err!=nil||n<=last{return fail()}
        last=n
    }
    if len(items)<2||strings.TrimSpace(items[0])!="0"||last!=32768{return fail()}
    return root,classes,nil
}

type typedIRCollectFmtUse struct {
    block IRBlockID
    index int
    ordinal int
}

type typedIRCollectFmtObservation struct {
    input,box,pack IRValueID
    boxSite,packSite,callSite typedIRCollectFmtUse
    symbol IRSymbolID
    instance IRInstanceID
    kind uint8
    format IRValueID
    directives string
}

type typedIRCollectCapacityPlan struct {
    blind *typedIRCapacityBlindSliceReceipt
    tableRoot string
    observations []typedIRCollectFmtObservation
}

func(a *typedIRCollectCapacityPlan) same(b *typedIRCollectCapacityPlan)bool{
    if a==nil||b==nil{return a==b}
    if a.blind==nil||b.blind==nil||!a.blind.same(b.blind)||a.tableRoot!=b.tableRoot||
        len(a.observations)!=len(b.observations){return false}
    for j,row:=range a.observations{if b.observations[j]!=row{return false}}
    return true
}

// A native observation is authorized only for a carrier which has one
// actual use, no borrowed Place or callable use, and no terminator use.
// Include all physical IR, not merely syntactically neighboring calls.
func typedIRCollectOnlyFmtUse(f *IRFunction,v IRValueID,defBlock IRBlockID,defIndex int)(typedIRCollectFmtUse,bool){
    var found typedIRCollectFmtUse
    if f==nil||len(f.Places)==0||len(f.Blocks)==0||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return found,false}
    defs,uses:=0,0
    for _,p:=range f.Places[1:]{if p.Base==v||p.Index==v{return found,false}}
    for _,b:=range f.Blocks[1:]{
        for j,i:=range b.Instrs{
            if i.Callee==v{return found,false}
            for _,r:=range i.Results{if r==v{
                if b.ID!=defBlock||j!=defIndex{return found,false}
                defs++
            }}
            for k,x:=range i.Inputs{if x==v{
                found=typedIRCollectFmtUse{block:b.ID,index:j,ordinal:k}
                uses++
            }}
        }
        for _,x:=range b.Term.Inputs{if x==v{return found,false}}
    }
    return found,defs==1&&uses==1&&found.block==defBlock&&found.index>defIndex
}

// Exact existing native aggregate formatter terminal, not a generic
// interface box or a source-spelling exception. The actual formatter
// prepass has already proved its whole typed operand family before the
// stock transaction. No callback, address, spare tail or capacity
// observer may be introduced by this particular boxed slice.
func(s *preparedTypedIRStock) collectFmtObservation(f *IRFunction,block IRBlockID,index int,input IRValueID)(typedIRCollectFmtObservation,bool,error){
    var out typedIRCollectFmtObservation
    p,q:=s.program,s.owner
    if p==nil||q==nil||q.program!=p||f==nil||p.Function(f.Symbol)!=f||
        block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||
        index<0||index>=len(f.Blocks[block].Instrs){return out,false,nil}
    instrs:=f.Blocks[block].Instrs
    box:=instrs[index]
    if box.Op!=IRBox||len(box.Inputs)!=1||box.Inputs[0]!=input||len(box.Results)!=1||len(box.Places)!=0||
        box.Symbol!=0||box.Callee!=0||box.Closure!=0||box.Instance!=0{return out,false,nil}
    src,err:=irInterfaceValueType(p,f,input);if err!=nil{return out,false,err}
    if _,ok:=src.Underlying().(*types.Slice);!ok||typedIRFmtChildMethods(src)||!typedIRFmtOrdinaryAggregateSupported(src){return out,false,nil}
    anyType:=types.Universe.Lookup("any").Type()
    boxed:=box.Results[0]
    bt,err:=irInterfaceValueType(p,f,boxed);if err!=nil{return out,false,err}
    if !types.Identical(bt,anyType){return out,false,nil}
    packUse,ok:=typedIRCollectOnlyFmtUse(f,boxed,block,index);if !ok{return out,false,nil}
    pack:=instrs[packUse.index]
    if pack.Op!=IRComposite||len(pack.Results)!=1||len(pack.Places)!=0||pack.Callee!=0||
        pack.Symbol!=0||pack.Closure!=0||pack.Instance!=0||pack.Index!=len(pack.Inputs)||
        len(pack.CompositeKeys)!=len(pack.Inputs){return out,false,nil}
    for j,key:=range pack.CompositeKeys{if len(key)!=1||key[0]!=j{return out,false,nil}}
    packed:=pack.Results[0]
    pt,err:=irInterfaceValueType(p,f,packed);if err!=nil{return out,false,err}
    if !types.Identical(pt,types.NewSlice(anyType)){return out,false,nil}
    callUse,ok:=typedIRCollectOnlyFmtUse(f,packed,block,packUse.index);if !ok{return out,false,nil}
    call:=instrs[callUse.index]
    if call.Op!=IRCall||call.Callee!=0||call.Closure!=0||call.Instance==0||call.Receiver!=IRReceiverNone||
        call.DeclaringReceiver!=0||len(call.FieldPath)!=0||len(call.Places)!=0||call.Ellipsis||call.Spread{return out,false,nil}
    if call.Symbol==0||int(call.Symbol)>=len(p.Symbols){return out,false,nil}
    fn,_:=p.Symbols[call.Symbol].Object.(*types.Func)
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="fmt"||fn.Origin()!=fn||
        fn.Pkg().Scope().Lookup(fn.Name())!=fn{return out,false,nil}
    actual,err:=q.actualStockPackage("fmt");if err!=nil{return out,false,err}
    if actual!=fn.Pkg(){return out,false,nil}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Type==nil||!q.standardUses[source.Type][actual]{return out,false,nil}
    plan,err:=q.standardInterfaceCall(call.Symbol);if err!=nil{return out,false,err}
    if plan==nil{return out,false,nil}
    var format IRValueID
    switch plan.kind{
    case typedIRStdPrint,typedIRStdPrintln:
        if callUse.ordinal!=0||len(call.Inputs)!=1||len(call.Results)!=0{return out,false,nil}
    case typedIRStdPrintf,typedIRStdSprintf:
        if callUse.ordinal!=1||len(call.Inputs)!=2{return out,false,nil}
        format=call.Inputs[0]
        if plan.kind==typedIRStdPrintf&&len(call.Results)!=0||plan.kind==typedIRStdSprintf&&len(call.Results)>1{return out,false,nil}
    default:return out,false,nil
    }
    if err:=s.checkExternalInstance(call);err!=nil{return out,false,err}
    key:=typedIRFmtSite{fn:f,format:format,pack:packed,symbol:call.Symbol}
    pieces,ok:=q.fmtPieces[key];if !ok{return out,false,nil}
    // An ordinary aggregate default renderer visits len and get; %T
    // only observes the canonical dynamic type descriptor. All other
    // uses remain outside this deliberately narrow receipt.
    var specs strings.Builder
    if format!=0{
        matched:=false
        for _,piece:=range pieces{
            if piece.index!=packUse.ordinal{continue}
            spec:=piece.spec
            if !typedIRFmtOrdinaryAggregateSpec(&spec)&&!(spec.verb=='T'&&spec.flags==0&&spec.width==-1&&spec.precision==-1){return out,false,nil}
            matched=true
            fmt.Fprintf(&specs,"%d/%d/%d/%d;",spec.verb,spec.flags,spec.width,spec.precision)
        }
        if !matched{return out,false,nil}
    }else if len(pieces)!=0{return out,false,nil}
    out=typedIRCollectFmtObservation{input:input,box:boxed,pack:packed,
        boxSite:typedIRCollectFmtUse{block:block,index:index,ordinal:0},packSite:packUse,callSite:callUse,
        symbol:call.Symbol,instance:call.Instance,kind:uint8(plan.kind),format:format,directives:specs.String()}
    return out,true,nil
}

func(s *preparedTypedIRStock) collectCapacityPlan(f *IRFunction,block IRBlockID,index int,i IRInstr)(*typedIRCollectCapacityPlan,string,error){
    // Called only after the actual canonical operation and concrete
    // result shape were independently authenticated by pushIterSite.
    var result IRValueID
    if len(i.Results)==1{result=i.Results[0]}
    observations:=map[typedIRCollectFmtUse]typedIRCollectFmtObservation{}
    consume:=func(fn *IRFunction,b IRBlockID,j int,v IRValueID)(bool,error){
        if fn!=f{return false,nil}
        row,ok,err:=s.collectFmtObservation(fn,b,j,v)
        if err!=nil||!ok{return ok,err}
        if old,seen:=observations[row.boxSite];seen&&old!=row{return false,fmt.Errorf("different typed Collect formatting observer")}
        observations[row.boxSite]=row
        return true,nil
    }
    receipt,err:=typedIRProveSliceCapacityBlind(s.program,f,block,index,result,consume)
    if err!=nil{return nil,"",err}
    if receipt==nil{return nil,"",fmt.Errorf("missing actual capacity-blind Collect receipt")}
    root,classes,err:=typedIRCollectLocalHeapPolicy(s.profile)
    if err!=nil{return nil,"",err}
    out:=&typedIRCollectCapacityPlan{blind:receipt,tableRoot:root}
    for _,row:=range observations{out.observations=append(out.observations,row)}
    sort.Slice(out.observations,func(i,j int)bool{
        a,b:=out.observations[i].boxSite,out.observations[j].boxSite
        if a.block!=b.block{return a.block<b.block}
        if a.index!=b.index{return a.index<b.index}
        return a.ordinal<b.ordinal
    })
    return out,classes,nil
}
