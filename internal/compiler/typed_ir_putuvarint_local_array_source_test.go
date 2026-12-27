package compiler

import (
    "bytes"
    "encoding/json"
    "go/constant"
    "go/types"
    "os"
    "os/exec"
    "path/filepath"
    "regexp"
    "strings"
    "testing"
)

// Source-only fixed local array view proof and adjacent refusals.
// No original program/Go application or generated Rust executes here.
func TestTypedIROrdinaryPutUvarintFixedLocalArraySource(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical root",err)}
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    positive:=`package main
import "encoding/binary"
func count(v uint64)int{
    var scratch [binary.MaxVarintLen64]byte
    return binary.PutUvarint(scratch[:],v)
}
func whole(v uint64)int{
    var buf [binary.MaxVarintLen64]byte
    var other [10]byte
    other[0]=9
    n:=binary.PutUvarint(buf[:],v)
    return n+int(buf[0])+int(buf[9])+int(other[0])
}
func tail(v uint64)int{
    var prefix [1+binary.MaxVarintLen64]byte
    prefix[0]=77
    n:=binary.PutUvarint(prefix[1:],v)
    return n+int(prefix[0])+int(prefix[1])+int(prefix[10])
}
func small()int{
    var buf [3]byte
    buf[0]=33
    n:=binary.PutUvarint(buf[uint8(1):],16383)
    return n+int(buf[0])+int(buf[1])+int(buf[2])
}
func main(){println(count(127),whole(128),tail(^uint64(0)),small())}
`
    module:="module example.test/fixedlocalarrayputuvarint\n\ngo 1.23\n"
    write:=func(t *testing.T,label,body string)string{
        src:=filepath.Join(root,label)
        if e:=os.Mkdir(src,0700);e!=nil{t.Fatal(e)}
        for path,content:=range map[string]string{"go.mod":module,"main.go":body}{
            if e:=os.WriteFile(filepath.Join(src,path),[]byte(content),0600);e!=nil{t.Fatal(e)}
        }
        return src
    }
    source:=write(t,"positive",positive)
    raw,err:=typedIRGoOutput(source,"env","-json","GOVERSION","GOOS","GOARCH")
    var profile typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&profile)!=nil||profile.GOVERSION==""||profile.GOOS==""||profile.GOARCH==""{
        t.Fatal("actual ordinary Go profile",err)
    }
    if profile.GOVERSION!="go1.26.3"||profile.GOOS!="linux"||profile.GOARCH!="amd64"{
        t.Skip("ordinary exact binary source requires Go 1.26.3 linux/amd64")
    }
    run:=func(t *testing.T,src,body string)(string,int,[]byte,[]byte){
        out:=src+"-output"
        cmd:=exec.Command(executable,"-test.run=^TestTypedIROrdinaryPutUvarintProvedViewCLIChild$","--","translate",
            "--source",src,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
        cmd.Env=append(os.Environ(),"RG_ORDINARY_PUTUVARINT_PROVED_VIEW_CHILD=1")
        var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
        code:=0
        if err:=cmd.Run();err!=nil{e,ok:=err.(*exec.ExitError);if !ok{t.Fatal(err)};code=e.ExitCode()}
        for path,want:=range map[string]string{"go.mod":module,"main.go":body}{
            got,e:=os.ReadFile(filepath.Join(src,path));if e!=nil||string(got)!=want{t.Fatal("actual source changed",path,e)}
        }
        return out,code,stdout.Bytes(),stderr.Bytes()
    }
    out,code,stdout,stderr:=run(t,source,positive)
    if code!=0||len(stderr)!=0{t.Fatalf("actual fixed array source refused: %d %s %s",code,stdout,stderr)}
    if info,e:=os.Lstat(filepath.Join(out,"Cargo.toml"));e!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual ordinary crate",e)}
    actual,e:=os.ReadFile(filepath.Join(out,"src","go","main.rs"));if e!=nil{t.Fatal("missing actual emitted crate source",e)}
    text:=string(actual)
    bodyOf:=func(source string)(string,string){
        pattern:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_"+regexp.QuoteMeta(name(source))+ ")\\(")
        matches:=pattern.FindAllStringSubmatchIndex(text,-1)
        if len(matches)!=1{t.Fatal("actual unique emitted body",source)}
        m:=matches[0];end:=len(text)
        if n:=strings.Index(text[m[1]:],"\npub fn ");n>=0{end=m[1]+n}
        return text[m[2]:m[3]],text[m[0]:end]
    }
    _,entry:=bodyOf("main")
    // Bind the actual emitted array view to its sampled SSA and exact
    // original local slot. Resolve each literal bound/index from its
    // single preceding SSA assignment. A store cannot satisfy a load
    // assertion, and an unrelated same-type slot cannot satisfy either.
    constantBefore:=func(body,id,literal string,before int){
        pattern:=regexp.MustCompile(`(?m)^[ \t]*`+regexp.QuoteMeta(id)+` = `+regexp.QuoteMeta("("+literal+")")+ `;[ \t]*$`)
        matches:=pattern.FindAllStringIndex(body,-1)
        if len(matches)!=1||matches[0][1]>before{t.Fatal("actual unique emitted constant producer",id,literal)}
    }
    for _,test:=range []struct{label,slot,low string;reads []string}{
        {"count","scratch","",nil},
        {"whole","buf","",[]string{"0i64","9i64"}},
        {"tail","prefix","1i64",[]string{"0i64","1i64","10i64"}},
        {"small","buf","1u8",[]string{"0i64","1i64","2i64"}},
    }{
        symbol,body:=bodyOf(test.label)
        if strings.Count(body,"Slice::from_array(&(")!=1||strings.Count(body,"let mut __rg_put_x =")!=1||
            strings.Count(body,"__rg_put_buf.set(__rg_put_i,")!=2||!strings.Contains(entry,symbol+"("){
            t.Fatal("actual emitted fixed-array Put and entry call absent",test.label)
        }
        slotPattern:=`(v_[0-9]+_`+regexp.QuoteMeta(name(test.slot))+`)`
        bounds:=`None, None, None`
        if test.low!=""{bounds=`Some\(i64::try_from\((t_[0-9]+)\.clone\(\)\)\.unwrap_or\(-1\)\), None, None`}
        pattern:=regexp.MustCompile(`(?m)^[ \t]*(t_[0-9]+) = crate::go_memory::Slice::from_array\(&\(`+slotPattern+`\), `+bounds+`\);[ \t]*$`)
        views:=pattern.FindAllStringSubmatchIndex(body,-1)
        if len(views)!=1{t.Fatal("actual unique selected array view and exact bounds",test.label)}
        view:=views[0];sample:=body[view[2]:view[3]];slot:=body[view[4]:view[5]]
        if test.low!=""{constantBefore(body,body[view[6]:view[7]],test.low,view[0])}
        put:=`let __rg_put_buf = (`+sample+`).clone();`
        at:=strings.Index(body,put)
        if at<view[1]||strings.Count(body,put)!=1{t.Fatal("actual Put adapter uses different sampled view",test.label)}
        load:=regexp.MustCompile(`(?m)^[ \t]*(t_[0-9]+) = \(crate::go_memory::Array::index_place\(&\(`+
            regexp.QuoteMeta(slot)+`\), i64::try_from\((t_[0-9]+)\.clone\(\)\)\.unwrap_or\(-1\)\)\)\.load\(\);[ \t]*$`)
        reads:=load.FindAllStringSubmatchIndex(body,-1)
        if len(reads)!=len(test.reads){t.Fatal("actual selected array load count",test.label,len(reads))}
        for j,read:=range reads{
            if read[0]<=at{t.Fatal("actual selected array read does not follow Put",test.label,j)}
            constantBefore(body,body[read[4]:read[5]],test.reads[j],read[0])
        }
    }
    const need="canonical binary PutUvarint requires a proved sufficient byte slice view or exact whole-formal length guard"
    for _,test:=range []struct{label,global,body string}{
        {"short","","var buf [9]byte; return binary.PutUvarint(buf[:],v)"},
        {"short-constant","","var buf [1]byte; return binary.PutUvarint(buf[:],128)"},
        {"dynamic-low","","var buf [11]byte; return binary.PutUvarint(buf[int(v)%2:],v)"},
        {"short-tail","","var buf [11]byte; return binary.PutUvarint(buf[2:],v)"},
        {"explicit-high","","var buf [11]byte; return binary.PutUvarint(buf[1:11],v)"},
        {"global","var buf [10]byte\n","return binary.PutUvarint(buf[:],v)"},
        {"field","","var holder struct{ b [10]byte }; return binary.PutUvarint(holder.b[:],v)"},
        {"pointer","","var buf [10]byte; p:=&buf; return binary.PutUvarint(p[:],v)"},
        {"rebind","","var buf [10]byte; var other [10]byte; buf=other; return binary.PutUvarint(buf[:],v)"},
    }{
        t.Run(test.label,func(t *testing.T){
            body:="package main\nimport \"encoding/binary\"\n"+test.global+
                "func write(v uint64)int{"+test.body+"}\nfunc main(){println(write(1))}\n"
            src:=write(t,test.label,body)
            out,code,stdout,stderr:=run(t,src,body)
            var refusal Reject
            at:=strings.Index(body,"binary.PutUvarint(")
            if at<0||strings.Count(body,"binary.PutUvarint(")!=1{t.Fatal("actual sole adjacent Put source site")}
            line:=strings.Count(body[:at],"\n")+1
            column:=at-strings.LastIndex(body[:at],"\n")
            if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||refusal.Code!="typed-ir-unsupported"||
                refusal.Detail!=need||filepath.Base(refusal.Path)!="main.go"||refusal.Line!=line||refusal.Column!=column{
                t.Fatalf("actual adjacent proof refusal differs: %d %s %s",code,stdout,stderr)
            }
            if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected actual published crate",err)}
        })
    }

    // Independently inspect and mutate the actual lowered source.
    p,err:=loadTypedIR(source,".","omit")
    if err!=nil||p==nil{t.Fatal("actual checked source",err)}
    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||bindings==nil{t.Fatal("actual reachable graph",err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal("actual lowered graph",err)}
    inventory,err:=collectTypedIRInterfaceInventory(p,bindings);if err!=nil{t.Fatal(err)}
    roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local interface roots",err)}
    planner,err:=inventory.finish();if err!=nil{t.Fatal(err)}
    stock,err:=prepareTypedIRStock(planner,bindings)
    if err!=nil||stock==nil||stock.varints==nil||len(stock.varints.putIndexes)!=4{t.Fatal("actual four fixed array frames",err)}
    q:=stock.varints
    if err=q.recheckPutIndexes();err!=nil{t.Fatal("initial actual fixed array proof",err)}
    seen:=map[string]bool{}
    for f,frame:=range q.putIndexes{
        if f.Decl==nil||f.Decl.Name==nil||len(frame.localArraySites)!=1||frame.localArrays==nil{t.Fatal("actual one local-array receipt")}
        label:=f.Decl.Name.Name;seen[label]=true
        var site typedIRPutUvarintSite
        var receipt typedIRPutLocalArraySite
        for key,value:=range frame.localArraySites{site,receipt=key,value}
        selected:=frame.localArrays.slots[receipt.slot]
        if selected==nil||selected.refused||receipt.viewPlace==0{t.Fatal("actual selected original local array storage")}
        call:=f.Blocks[site.block].Instrs[site.index]
        freshReject:=func(){
            fresh:=*q;fresh.putIndexes=map[*IRFunction]*typedIRPutUvarintFrameIndex{};fresh.putGuardOwners=nil
            index,e:=fresh.newPutFrameIndex(f,frame.canonical);if e!=nil{t.Fatal("actual fresh frame index",e)}
            fresh.putIndexes[f]=index
            if _,e=fresh.checkCall(f,site.block,site.index,call);e==nil{t.Fatal("actual fresh malformed local-array proof accepted")}
        }
        switch label{
        case "count":
            if selected.extent!=10||receipt.low!=0||receipt.scalarValue!=nil{t.Fatal("actual direct returned-count full array receipt")}
        case "whole":
            var other *typedIRPutLocalArray
            for _,row:=range frame.localArrays.slots{
                if row!=selected&&types.Identical(row.object.Type(),selected.object.Type()){other=row}
            }
            if other==nil||other.refused||other.slot==selected.slot{t.Fatal("actual distinct same-type local storage")}
            saved:=f.Places[receipt.viewPlace]
            f.Places[receipt.viewPlace].Symbol=other.slot
            verifyErr:=verifyTypedIRFunction(p,f)
            if verifyErr!=nil{f.Places[receipt.viewPlace]=saved;t.Fatal("wrong same-type slot mutation must remain generic-IR valid",verifyErr)}
            freshReject()
            f.Places[receipt.viewPlace]=saved
            // Same source/physical shape but different checked direct
            // array object binding must also fail final publication.
            savedUse:=frame.owner.Info.Uses[receipt.base]
            frame.owner.Info.Uses[receipt.base]=other.object
            if e=q.recheckPutIndexes();e==nil{frame.owner.Info.Uses[receipt.base]=savedUse;t.Fatal("wrong checked same-type array binding passed final receipt")}
            frame.owner.Info.Uses[receipt.base]=savedUse
        case "tail":
            vp,ok:=frame.producer(call.Inputs[0])
            if !ok||len(vp.op.Inputs)!=1||receipt.low!=1{t.Fatal("actual constant-low view")}
            lp,ok:=frame.producer(vp.op.Inputs[0])
            if !ok||lp.op.Op!=IRConst||lp.op.Constant==nil{t.Fatal("actual low producer")}
            saved:=f.Blocks[lp.block].Instrs[lp.index]
            if n,ok:=constant.Int64Val(saved.Constant);!ok||n!=1{t.Fatal("actual original low")}
            // Still sufficient at zero. Exact source/IR low identity,
            // not a newly short view, is the rejecting condition.
            f.Blocks[lp.block].Instrs[lp.index].Constant=constant.MakeInt64(0)
            verifyErr:=verifyTypedIRFunction(p,f)
            if verifyErr!=nil{f.Blocks[lp.block].Instrs[lp.index]=saved;t.Fatal("different constant low must remain generic-IR valid",verifyErr)}
            freshReject()
            f.Blocks[lp.block].Instrs[lp.index]=saved
        case "small":
            if selected.extent!=3||receipt.low!=1||receipt.scalarValue==nil{t.Fatal("actual narrow exact constant encoding receipt")}
        default:t.Fatal("unexpected actual source frame",label)
        }
        if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("actual restored generic IR",e)}
        if _,e:=q.checkCall(f,site.block,site.index,call);e!=nil{t.Fatal("actual restored local-array call proof",e)}
    }
    if len(seen)!=4{t.Fatal("actual all four source receipts")}
    if e:=q.recheckPutIndexes();e!=nil{t.Fatal("actual restored final local-array proof",e)}
}
