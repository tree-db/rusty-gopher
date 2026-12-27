package compiler

import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "regexp"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

// Source-only ordinary semantic encoded-width suffix proof. No fixture
// application/native or emitted Rust is built or executed here.
func TestTypedIROrdinaryPutUvarintExactWidthGuardSource(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical root",err)}
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    run:=func(t *testing.T,name,body string)(string,int,[]byte,[]byte){
        work:=filepath.Join(root,name)
        source,out:=filepath.Join(work,"source"),filepath.Join(work,"output")
        if e:=os.MkdirAll(source,0700);e!=nil{t.Fatal(e)}
        files:=map[string]string{
            "go.mod":"module example.test/exactwidthguardedputuvarint\n\ngo 1.23\n",
            "main.go":body,
        }
        for path,content:=range files{
            if e:=os.WriteFile(filepath.Join(source,path),[]byte(content),0600);e!=nil{t.Fatal(e)}
        }
        raw,err:=typedIRGoOutput(source,"env","-json","GOVERSION","GOOS","GOARCH")
        var profile typedIRGoEnvironment
        if err!=nil||json.Unmarshal(raw,&profile)!=nil||profile.GOVERSION==""||profile.GOOS==""||profile.GOARCH==""{
            t.Fatal("could not establish actual ordinary Go profile",err)
        }
        if profile.GOVERSION!="go1.26.3"||profile.GOOS!="linux"||profile.GOARCH!="amd64"{
            t.Skip("ordinary exact binary source requires Go 1.26.3 linux/amd64")
        }
        // Reuse only the test's compiler CLI child, not any previous
        // fixture, output or native/Go-free Rust execution.
        cmd:=exec.Command(executable,"-test.run=^TestTypedIROrdinaryPutUvarintProvedViewCLIChild$","--","translate",
            "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
        cmd.Env=append(os.Environ(),"RG_ORDINARY_PUTUVARINT_PROVED_VIEW_CHILD=1")
        var stdout,stderr bytes.Buffer
        cmd.Stdout=&stdout;cmd.Stderr=&stderr
        err=cmd.Run()
        code:=0
        if err!=nil{
            status,ok:=err.(*exec.ExitError);if !ok{t.Fatal(err)}
            code=status.ExitCode()
        }
        for path,content:=range files{
            got,e:=os.ReadFile(filepath.Join(source,path))
            if e!=nil||string(got)!=content{t.Fatal("ordinary compiler changed original source",path,e)}
        }
        return out,code,stdout.Bytes(),stderr.Bytes()
    }

    positive:=typedIRPutWidthTestProgram("measurewidth",typedIRPutWidthTestHelper,typedIRPutWidthTestCaller)
    checkEmitted:=func(t *testing.T,out,helper string){
        if info,e:=os.Lstat(filepath.Join(out,"Cargo.toml"));e!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual ordinary crate",e)}
        path:=filepath.Join(out,"src","go","main.rs")
        info,e:=os.Lstat(path)
        if e!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual ordinary emitted source",e)}
        raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
        text:=string(raw)
        body:=func(source string)(string,string){
            pattern:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_"+regexp.QuoteMeta(name(source))+")\\(")
            matches:=pattern.FindAllStringSubmatchIndex(text,-1)
            if len(matches)!=1{t.Fatalf("nonunique actual emitted function %s",source)}
            r:=matches[0]
            name:=text[r[2]:r[3]]
            end:=len(text)
            if n:=strings.Index(text[r[1]:],"\npub fn ");n>=0{end=r[1]+n}
            return name,text[r[0]:end]
        }
        widthSymbol,width:=body(helper)
        writeSymbol,writer:=body("write")
        _,entry:=body("main")
        for j:=1;j<=9;j++{
            if !strings.Contains(width,fmt.Sprintf("(%du64)",uint64(1)<<uint(7*j))){
                t.Fatal("actual emitted unsigned width threshold missing",j)
            }
        }
        for j:=1;j<=10;j++{if !strings.Contains(width,fmt.Sprintf("(%di64)",j)){t.Fatal("actual emitted width return missing",j)}}
        if strings.Count(width," < ")!=9||strings.Count(width,"return ")<10||
            strings.Count(writer,widthSymbol+"(")!=1||strings.Count(writer,"let mut __rg_put_x =")!=1||
            strings.Count(writer,"__rg_put_buf.set(__rg_put_i,")!=2||!strings.Contains(writer,"(-1i64)")||
            strings.Count(entry,writeSymbol+"(")<3{
            t.Fatal("actual emitted width body, guarded caller and entry invocation not present")
        }
    }
    for _,name:=range []string{"measurewidth","countbytes"}{
        body:=typedIRPutWidthTestProgram(name,typedIRPutWidthTestHelper,typedIRPutWidthTestCaller)
        out,code,stdout,stderr:=run(t,"positive-"+name,body)
        if code!=0||len(stderr)!=0{t.Fatalf("actual semantic width proof refused: %d %s %s",code,stdout,stderr)}
        checkEmitted(t,out,name)
    }

    // Explicit checked constant conversions occupy the same precise
    // semantic partition and lower to the same authenticated IRConst
    // values. This is not a grant to ordinary calls or dynamic values.
    var converted strings.Builder
    converted.WriteString("func WIDTH(v uint64)int{\n    switch {\n")
    for j:=1;j<=9;j++{
        fmt.Fprintf(&converted,"    case v < uint64(1<<%d): return int(%d)\n",7*j,j)
    }
    converted.WriteString("    default: return int(10)\n    }\n}\n")
    convertedSource:=typedIRPutWidthTestProgram("convertedwidth",converted.String(),typedIRPutWidthTestCaller)
    out,code,stdout,stderr:=run(t,"positive-convertedwidth",convertedSource)
    if code!=0||len(stderr)!=0{t.Fatalf("actual checked constant conversion width refused: %d %s %s",code,stdout,stderr)}
    checkEmitted(t,out,"convertedwidth")

    const need="canonical binary PutUvarint requires a proved sufficient byte slice view or exact whole-formal length guard"
    cases:=[]struct{name,body string}{
        {"wrong-threshold",strings.Replace(positive,"v < 1<<7:","v < 1<<8:",1)},
        {"wrong-return",strings.Replace(positive,"return 1\n","return 2\n",1)},
        {"wrong-default",strings.Replace(positive,"default: return 10","default: return 9",1)},
        {"reordered-thresholds",strings.Replace(positive,"case v < 1<<7: return 1\n    case v < 1<<14: return 2","case v < 1<<14: return 2\n    case v < 1<<7: return 1",1)},
        {"impure-helper",strings.Replace(positive,"switch {","println(v); switch {",1)},
        {"different-width-value",strings.Replace(positive,"measurewidth(v)","measurewidth(v+1)",1)},
        {"different-put-value",strings.Replace(positive,"binary.PutUvarint(dst[pos:],v)","binary.PutUvarint(dst[pos:],v+1)",1)},
        {"wrong-false",strings.Replace(positive,"return -1","return 0",1)},
        {"scalar-rebound",strings.Replace(positive,"if pos>=0 {","if pos>=0 { v=v+1;",1)},
        {"converted-dynamic-threshold",strings.Replace(convertedSource,"uint64(1<<7)","uint64(v)",1)},
        {"converted-ordinary-threshold-call",strings.Replace(convertedSource,"uint64(1<<7)","threshold()",1)+"\nfunc threshold()uint64{return 128}\n"},
        {"converted-ordinary-return-call",strings.Replace(convertedSource,"int(1)","widthone()",1)+"\nfunc widthone()int{return 1}\n"},
        {"nested-conversion-outside-first-scope",strings.Replace(convertedSource,"uint64(1<<7)","uint64(uint64(1<<7))",1)},
        {"different-formal",strings.Replace(strings.Replace(positive,"pos int,v uint64)int","pos int,v,other uint64)int",1),
            "measurewidth(v)","measurewidth(other)",1)},
    }
    // All four writer call sites need a second checked uint64 formal
    // for the adjacent different-value source, without changing the
    // actual Put argument.
    cases[len(cases)-1].body=strings.NewReplacer("write(dst,5,127)","write(dst,5,127,1)","write(dst,4,128)","write(dst,4,128,1)",
        "write(dst,3,16384)","write(dst,3,16384,1)","write(dst,-1,1)","write(dst,-1,1,2)").Replace(cases[len(cases)-1].body)
    for _,c:=range cases{
        if c.body==positive||c.body==convertedSource{t.Fatal("adjacent source mutation did not apply",c.name)}
        t.Run(c.name,func(t *testing.T){
            out,code,stdout,stderr:=run(t,c.name,c.body)
            var refusal Reject
            if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||
                refusal.Code!="typed-ir-unsupported"||refusal.Detail!=need||
                refusal.Line<=0||refusal.Column<=0||filepath.Base(refusal.Path)!="main.go"{
                t.Fatalf("different actual adjacent width source refusal: %d %s %s",code,stdout,stderr)
            }
            if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected partial ordinary output",err)}
        })
    }
}

const typedIRPutWidthTestHelper = `func WIDTH(v uint64)int{
    switch {
    case v < 1<<7: return 1
    case v < 1<<14: return 2
    case v < 1<<21: return 3
    case v < 1<<28: return 4
    case v < 1<<35: return 5
    case v < 1<<42: return 6
    case v < 1<<49: return 7
    case v < 1<<56: return 8
    case v < 1<<63: return 9
    default: return 10
    }
}
`
const typedIRPutWidthTestCaller = `func write(dst []byte,pos int,v uint64)int{
    if pos>=0 {
        if len(dst)-pos>=WIDTH(v){return binary.PutUvarint(dst[pos:],v)}
    }
    return -1
}
`
func typedIRPutWidthTestProgram(name,helper,caller string)string{
    return "package main\nimport \"encoding/binary\"\n"+
        strings.ReplaceAll(helper+caller,"WIDTH",name)+`
func main(){
    dst:=make([]byte,6)
    println(write(dst,5,127),write(dst,4,128),write(dst,3,16384),write(dst,-1,1))
}
`
}

func TestTypedIROrdinaryPutUvarintExactWidthGuardIndexReused(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical source root",err)}
    const name="measurewidth"
    source:="package main\nimport \"encoding/binary\"\n"+
        "var widthWitness int\nfunc observeWidth(n int){widthWitness=n}\n"+
        strings.ReplaceAll(typedIRPutWidthTestHelper+typedIRPutWidthTestCaller+
            strings.Replace(typedIRPutWidthTestCaller,"func write(","func writeagain(",1),"WIDTH",name)+`
func main(){
    dst:=make([]byte,6)
    println(write(dst,5,127),writeagain(dst,4,128))
    observeWidth(7)
}
`
    if err=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/widthguardindex\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
    if err=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);err!=nil{t.Fatal(err)}
    raw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH")
    var profile typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&profile)!=nil||profile.GOVERSION==""||profile.GOOS==""||profile.GOARCH==""{
        t.Fatal("could not establish actual ordinary Go profile",err)
    }
    if profile.GOVERSION!="go1.26.3"||profile.GOOS!="linux"||profile.GOARCH!="amd64"{
        t.Skip("ordinary exact binary source requires Go 1.26.3 linux/amd64")
    }
    p,err:=loadTypedIR(root,".","omit")
    if err!=nil||p==nil{t.Fatal("actual ordinary source",err)}
    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||bindings==nil{t.Fatal("actual ordinary graph",err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal("actual ordinary lowered graph",err)}
    inventory,err:=collectTypedIRInterfaceInventory(p,bindings)
    if err!=nil{t.Fatal(err)}
    roots,err:=inventory.localRoots()
    if err!=nil||len(roots)!=0{t.Fatal("unexpected actual local interface roots",err)}
    planner,err:=inventory.finish()
    if err!=nil{t.Fatal(err)}
    stock,err:=prepareTypedIRStock(planner,bindings)
    if err!=nil||stock==nil||stock.varints==nil||len(stock.varints.putIndexes)!=2||
        len(stock.varints.putWidthHelpers)!=1{t.Fatal("actual two caller frames and one semantic width helper",err)}
    q:=stock.varints
    var helper *typedIRPutUvarintWidthHelper
    for _,h:=range q.putWidthHelpers{helper=h}
    if helper==nil||helper.frame==nil{t.Fatal("actual checked helper receipt")}
    if err=q.recheckPutIndexes();err!=nil{t.Fatal("initial actual width indices",err)}
    // An actual unrelated checked package global and actual ordinary
    // source store supply the type/physical-shaped mutation witness.
    local:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if local==nil||local.Type==nil{t.Fatal("actual local source package")}
    witness:=local.Type.Scope().Lookup("widthWitness")
    observer:=local.Type.Scope().Lookup("observeWidth")
    var global IRSymbolID
    var storeSpan IRSpan
    foundStore:=false
    for _,f:=range p.Functions{
        if f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=observer{continue}
        for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
            if i.Op!=IRStore||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places){continue}
            place:=f.Places[i.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){continue}
            row:=p.Symbols[place.Symbol]
            if row.Object!=witness||!row.Global{continue}
            if foundStore{t.Fatal("duplicate actual unrelated checked global store")}
            foundStore=true;global=place.Symbol;storeSpan=i.Span
        }}
    }
    if witness==nil||observer==nil||!foundStore||global==0{t.Fatal("missing actual unrelated global store")}
    for f,frame:=range q.putIndexes{
        if frame==nil||frame.suffix==nil||frame.suffix.helper!=helper||len(frame.sites)!=1||
            len(frame.suffix.falseBlocks)<2||frame.suffix.scalar.id==0{t.Fatal("actual exact caller receipt")}
        var site typedIRPutUvarintSite
        for actual:=range frame.sites{site=actual}
        call:=f.Blocks[site.block].Instrs[site.index]
        original:=frame.suffix
        for j:=0;j<2;j++{
            if _,err=q.checkCall(f,site.block,site.index,call);err!=nil||frame.suffix!=original||frame.suffix.helper!=helper{
                t.Fatal("actual shared semantic width proof not reused",err)
            }
        }
        // Insert a verifier-valid unrelated store before constructing
        // a new actual index. A post-index mutation alone would only
        // exercise the already established snapshot comparison.
        entryTerm:=f.Blocks[original.entry].Term
        if entryTerm.Kind!=IRBranch||len(entryTerm.Inputs)!=1{t.Fatal("actual first guard")}
        cmp,ok:=frame.producer(entryTerm.Inputs[0])
        if !ok||len(cmp.op.Inputs)!=2{t.Fatal("actual first guard zero")}
        zero:=cmp.op.Inputs[1]
        zp,ok:=frame.producer(zero)
        if !ok||zp.op.Op!=IRConst||zp.op.Constant==nil||!q.valueMatches(f,zero,types.Typ[types.Int]){
            t.Fatal("actual dominating typed zero for mutation")
        }
        z,ok:=constant.Int64Val(zp.op.Constant)
        if !ok||z!=0{t.Fatal("actual dominating zero value")}
        // Independently reconstruct the previous critical-use census
        // before injecting a completely unrelated fresh SSA value.
        // Using the existing zero as the store input would fail the
        // old single-consumer proof and would not isolate row custody.
        critical:=map[IRValueID]bool{}
        for _,point:=range original.points{
            for _,value:=range point.op.Results{critical[value]=true}
        }
        for _,value:=range call.Results{critical[value]=true}
        priorUses:=map[IRValueID]typedIRPutUvarintSuffixUse{}
        remember:=func(value IRValueID,use typedIRPutUvarintSuffixUse){
            if !critical[value]{return}
            if _,exists:=priorUses[value];exists{t.Fatal("unexpected duplicate prior critical use")}
            priorUses[value]=use
        }
        for _,block:=range f.Blocks[1:]{
            for j,i:=range block.Instrs{for k,value:=range i.Inputs{
                remember(value,typedIRPutUvarintSuffixUse{block:block.ID,index:j,input:k})
            }}
            for k,value:=range block.Term.Inputs{
                remember(value,typedIRPutUvarintSuffixUse{block:block.ID,input:k,term:true})
            }
        }
        if len(priorUses)!=len(critical)||!typedIRPutUvarintSuffixUses(f,priorUses){t.Fatal("actual prior tracked use census")}
        for _,id:=range []IRBlockID{original.entry,original.inner,site.block}{
            priorPlaces:=f.Places
            priorValues:=f.Values
            priorRows:=f.Blocks[id].Instrs
            newPlace:=IRPlaceID(len(priorPlaces))
            newValue:=IRValueID(len(priorValues))
            extraPlace:=IRPlace{ID:newPlace,Kind:IRPlaceSymbol,Symbol:global,Type:p.Symbols[global].Type,Span:storeSpan}
            f.Places=append(append([]IRPlace(nil),priorPlaces...),extraPlace)
            f.Values=append(append([]IRValue(nil),priorValues...),IRValue{ID:newValue,Type:f.Values[zero].Type,Span:storeSpan})
            extraConst:=IRInstr{Op:IRConst,Results:[]IRValueID{newValue},Type:f.Values[zero].Type,Constant:constant.MakeInt64(7),Span:storeSpan}
            extraStore:=IRInstr{Op:IRStore,Inputs:[]IRValueID{newValue},Places:[]IRPlaceID{newPlace},Span:storeSpan}
            insert:=len(priorRows)
            if id==site.block{insert=site.index}
            f.Blocks[id].Instrs=append(append(append([]IRInstr(nil),priorRows[:insert]...),extraConst,extraStore),priorRows[insert:]...)
            shifted:=map[IRValueID]typedIRPutUvarintSuffixUse{}
            for value,use:=range priorUses{
                if use.block==id&&!use.term&&use.index>=insert{use.index+=2}
                shifted[value]=use
            }
            oldUsePass:=typedIRPutUvarintSuffixUses(f,shifted)
            freshUsePass:=typedIRPutUvarintSuffixUses(f,map[IRValueID]typedIRPutUvarintSuffixUse{
                newValue:{block:id,index:insert+1,input:0},
            })
            verifyErr:=verifyTypedIRFunction(p,f)
            fresh:=*q
            fresh.putIndexes=map[*IRFunction]*typedIRPutUvarintFrameIndex{}
            fresh.putGuardOwners=nil
            fresh.putWidthHelpers=nil
            index,indexErr:=fresh.newPutFrameIndex(f,frame.canonical)
            var proofErr error
            allMatched,sequenceReject:=false,false
            if indexErr==nil&&index!=nil&&len(index.sites)==1{
                fresh.putIndexes[f]=index
                // All original matched points still exist at their
                // actual shifted indices, but the complete sequence
                // must specifically reject the two extra rows.
                allMatched=true
                var points []typedIRPutUvarintPoint
                for j,i:=range priorRows{
                    actual:=j
                    if j>=insert{actual+=2}
                    point:=typedIRPutUvarintPoint{block:id,index:actual,op:i}
                    if !index.physical(point){allMatched=false}
                    points=append(points,point)
                }
                sequenceReject=!typedIRPutUvarintExactWidthSequence(index,id,points...)
                for actual:=range index.sites{
                    _,proofErr=fresh.checkCall(f,actual.block,actual.index,f.Blocks[actual.block].Instrs[actual.index])
                }
            }
            f.Blocks[id].Instrs=priorRows
            f.Places=priorPlaces
            f.Values=priorValues
            if !oldUsePass||!freshUsePass||!allMatched||!sequenceReject||verifyErr!=nil||indexErr!=nil||index==nil||len(index.sites)!=1||proofErr==nil||
                !strings.Contains(proofErr.Error(),"requires a proved sufficient byte slice view or exact whole-formal length guard"){
                t.Fatal("initial verifier-valid unrelated SSA/store not isolated by exact width sequence",id,oldUsePass,freshUsePass,allMatched,sequenceReject,verifyErr,indexErr,proofErr)
            }
            if err=verifyTypedIRFunction(p,f);err!=nil{t.Fatal("restored actual caller IR",err)}
            if !typedIRPutUvarintSuffixUses(f,priorUses){t.Fatal("restored actual prior use census")}
            if _,err=q.checkCall(f,site.block,site.index,call);err!=nil{t.Fatal("restored actual caller proof",err)}
            if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual index",err)}
        }

        for _,id:=range []IRBlockID{original.entry,original.inner}{
            term:=&f.Blocks[id].Term
            if term.Kind!=IRBranch||len(term.Targets)!=2||term.Targets[1]==site.block{t.Fatal("actual distinct false edge")}
            prior:=term.Targets[1];term.Targets[1]=site.block
            _,callErr:=q.checkCall(f,site.block,site.index,call)
            finalErr:=q.recheckPutIndexes()
            term.Targets[1]=prior
            if callErr==nil||finalErr==nil{t.Fatal("changed false edge bypass accepted",id)}
            if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual false edge",err)}
        }
        changed:=false
        for _,id:=range original.falseBlocks{
            block:=&f.Blocks[id]
            if block.Term.Kind!=IRReturn{continue}
            if len(block.Instrs)!=1||block.Instrs[0].Op!=IRConst{t.Fatal("actual false return constant")}
            prior:=block.Instrs[0].Constant
            block.Instrs[0].Constant=constant.MakeInt64(0)
            _,callErr:=q.checkCall(f,site.block,site.index,call)
            finalErr:=q.recheckPutIndexes()
            block.Instrs[0].Constant=prior
            if callErr==nil||finalErr==nil{t.Fatal("changed actual -1 false return accepted")}
            changed=true
        }
        if !changed{t.Fatal("missing actual false return")}
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual false return",err)}

        // The checked source binding is part of the helper/Put relation,
        // independently of unchanged source AST and physical IR bytes.
        shape,ok:=typedIRPutUvarintSuffixShape(frame.owner,f,original.source)
        if !ok||shape.widthArg==nil||shape.scalar==nil||shape.pos==nil{t.Fatal("actual checked caller scalar use")}
        uses:=frame.owner.Info.Uses
        priorBinding:=uses[shape.widthArg]
        if priorBinding!=shape.scalar{t.Fatal("different original caller scalar use")}
        uses[shape.widthArg]=shape.pos
        finalErr:=q.recheckPutIndexes()
        uses[shape.widthArg]=priorBinding
        if finalErr==nil||!strings.Contains(finalErr.Error(),"width caller source"){
            t.Fatal("changed checked width caller binding accepted",finalErr)
        }
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual checked caller binding",err)}

        selector,ok:=ast.Unparen(original.source.Fun).(*ast.SelectorExpr)
        if !ok||frame.owner.Info.Selections[selector]!=nil||uses[selector.Sel]!=frame.canonical{
            t.Fatal("actual original canonical stock selector")
        }
        priorSelector:=uses[selector.Sel]
        // Change only the checked binding, with the same AST and IR.
        // An actual different checked local function is not the stock Put.
        uses[selector.Sel]=helper.original
        finalErr=q.recheckPutIndexes()
        uses[selector.Sel]=priorSelector
        if finalErr==nil||!strings.Contains(finalErr.Error(),"width caller source"){
            t.Fatal("different actual stock Put selector binding accepted",finalErr)
        }
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual stock Put selector",err)}
        delete(uses,selector.Sel)
        finalErr=q.recheckPutIndexes()
        uses[selector.Sel]=priorSelector
        if finalErr==nil||!strings.Contains(finalErr.Error(),"width caller source"){
            t.Fatal("missing actual stock Put selector binding accepted",finalErr)
        }
        if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual stock Put selector binding",err)}
    }

    hf:=helper.frame.function
    changed:=false
    for _,b:=range hf.Blocks[1:]{
        if changed{break}
        for j,i:=range b.Instrs{
            if i.Op!=IRConst||i.Constant==nil||i.Constant.Kind()!=constant.Int{continue}
            n,ok:=constant.Uint64Val(i.Constant)
            if !ok||n!=128{continue}
            live:=&hf.Blocks[b.ID].Instrs[j]
            prior:=live.Constant;live.Constant=constant.MakeUint64(129)
            finalErr:=q.recheckPutIndexes()

            // Keep the post-seal rejection above, but independently
            // exercise the first proof with this verifier-valid IR
            // mismatch already present and no cached helper receipt.
            verifyErr:=verifyTypedIRFunction(p,hf)
            _,sourceStillExact:=typedIRPutUvarintWidthSourceShape(helper.frame.owner,hf,helper.original)
            initial:=*q
            initial.putIndexes=map[*IRFunction]*typedIRPutUvarintFrameIndex{}
            initial.putGuardOwners=nil
            initial.putWidthHelpers=nil
            initialHelper,initialAccepted:=initial.provePutWidthHelper(hf,helper.frame.owner,helper.original)
            callersRejected:=0
            var firstProofErr error
            for caller,priorFrame:=range q.putIndexes{
                fresh:=*q
                fresh.putIndexes=map[*IRFunction]*typedIRPutUvarintFrameIndex{}
                fresh.putGuardOwners=nil
                fresh.putWidthHelpers=nil
                index,indexErr:=fresh.newPutFrameIndex(caller,priorFrame.canonical)
                if indexErr!=nil||index==nil||len(index.sites)!=1{
                    firstProofErr=fmt.Errorf("new actual caller frame index: %v",indexErr);break
                }
                fresh.putIndexes[caller]=index
                for site:=range index.sites{
                    _,callErr:=fresh.checkCall(caller,site.block,site.index,caller.Blocks[site.block].Instrs[site.index])
                    saved,attempted:=fresh.putWidthHelpers[hf]
                    if callErr==nil||!attempted||saved!=nil||
                        !strings.Contains(callErr.Error(),"requires a proved sufficient byte slice view or exact whole-formal length guard"){
                        firstProofErr=fmt.Errorf("fresh actual caller proof/cache: %v attempted=%t",callErr,attempted);break
                    }
                    callersRejected++
                }
                if firstProofErr!=nil{break}
            }
            live.Constant=prior
            if finalErr==nil||!strings.Contains(finalErr.Error(),"width helper index"){t.Fatal("changed sealed actual helper threshold accepted",finalErr)}
            if verifyErr!=nil||!sourceStillExact||initialAccepted||initialHelper!=nil||firstProofErr!=nil||
                callersRejected!=len(q.putIndexes){
                t.Fatal("changed source-consistent verifier-valid threshold accepted by initial width proof",
                    verifyErr,sourceStillExact,initialAccepted,firstProofErr,callersRejected)
            }
            changed=true;break
        }
    }
    if !changed{t.Fatal("missing actual helper IR threshold")}
    if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual helper threshold",err)}
    var literal *ast.BasicLit
    ast.Inspect(hf.Body,func(n ast.Node)bool{
        cmp,ok:=n.(*ast.BinaryExpr)
        if ok&&cmp.Op==token.LSS&&literal==nil{
            shift,_:=ast.Unparen(cmp.Y).(*ast.BinaryExpr)
            if shift!=nil&&shift.Op==token.SHL{literal,_=shift.Y.(*ast.BasicLit)}
        }
        return true
    })
    if literal==nil||literal.Value!="7"{t.Fatal("actual original helper source threshold")}
    prior:=literal.Value;literal.Value="8"
    finalErr:=q.recheckPutIndexes()
    literal.Value=prior
    if finalErr==nil||!strings.Contains(finalErr.Error(),"width helper index"){t.Fatal("same-span source threshold mutation accepted",finalErr)}
    if err=q.recheckPutIndexes();err!=nil{t.Fatal("restored actual semantic helper source",err)}
}
