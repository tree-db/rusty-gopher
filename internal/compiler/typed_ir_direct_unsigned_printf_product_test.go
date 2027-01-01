package compiler

import (
    "bytes"
    "encoding/json"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "strings"
    "testing"
)

const typedIRDirectUnsignedPrintfProductSource = `package main
import "fmt"
var ticks uint64 = 5
func next() uint64 { ticks++; return ticks }
func report(left,right uint64){
    { x:=left; fmt.Printf("inside:%d\n",x) }
    x:=right
    fmt.Printf("outside:%d\n",x)
    fmt.Printf("formal:%d\n",left)
    fmt.Printf("raw:\xff\x00:%d\n",right)
}
func main(){
    report(0,^uint64(0))
    v:=uint64(42)
    fmt.Printf("entry:%d\n",v)
    fmt.Printf("width:%03d\n",v)
    fmt.Printf("hex:%x\n",v)
    fmt.Printf("global:%d\n",ticks)
    fmt.Printf("call:%d\n",next())
    fmt.Printf("literal:%d\n",uint64(9))
}
`
const typedIRDirectUnsignedPrintfProductStdout = "inside:0\noutside:18446744073709551615\nformal:0\nraw:\xff\x00:18446744073709551615\nentry:42\nwidth:042\nhex:2a\nglobal:5\ncall:6\nliteral:9\n"
const typedIRDirectUnsignedPrintfNoDemandSource = `package main
import "fmt"
func main(){ v:=uint64(7); fmt.Printf("width:%03d\n",v) }
`

// Inspect actual final body text and same selected runtime asset. No
// claim based on a native tape alone or a source proof in another crate.
func typedIRDirectUnsignedPrintfProductRows(t *testing.T, body, asset []byte, active bool) {
    t.Helper()
    direct := map[string]bool{"inside:":false,"outside:":false,"formal:":false,"raw:":false,"entry:":false}
    fallback := map[string]bool{"width:":false,"hex:":false,"global:":false,"call:":false,"literal:":false}
    const directCall = "crate::go_fmt_scalar::print_discard_unsigned_decimal("
    const oldCall = "crate::go_fmt_scalar::print_discard("
    nDirect,nOld:=0,0
    for _,row:=range strings.Split(string(body),"\n"){
        if strings.Contains(row,directCall){
            nDirect++
            count:=0
            for name,seen:=range direct{
                if strings.Contains(row,"b\""+name){
                    if seen{t.Fatal("duplicated actual direct format site",name)}
                    direct[name]=true;count++
                }
            }
            if count!=1||strings.Contains(row,oldCall)||strings.Contains(row,".to_vec(),&["){
                t.Fatal("different exact selected direct scalar row",row)
            }
        }
        if strings.Contains(row,oldCall){
            nOld++
            count:=0
            for name,seen:=range fallback{
                if strings.Contains(row,"b\""+name){
                    if seen{t.Fatal("duplicated actual unchanged fallback",name)}
                    fallback[name]=true;count++
                }
            }
            if count!=1||strings.Contains(row,directCall){t.Fatal("different legacy fallback row",row)}
        }
    }
    helpers:=bytes.Count(asset,[]byte("fn print_discard_unsigned_decimal("))
    if active{
        if nDirect!=len(direct)||nOld!=len(fallback)||helpers!=1{
            t.Fatal("different complete actual selected/fallback formatter census",nDirect,nOld,helpers)
        }
        for name,seen:=range direct{if !seen{t.Fatal("missing selected direct source",name)}}
        for name,seen:=range fallback{if !seen{t.Fatal("missing unchanged fallback source",name)}}
    }else if nDirect!=0||nOld!=1||helpers!=0||!fallback["width:"]{
        t.Fatal("no-demand ordinary formatting activated direct asset",nDirect,nOld,helpers)
    }
}

func TestTypedIRDirectUnsignedPrintfDefaultOrdinaryNativeParity(t *testing.T){
    const module="example.test/unsigned-printf-product"
    stderr:=""
    typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,0,typedIRDirectUnsignedPrintfProductStdout,&stderr,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
        root,err:=filepath.EvalSymlinks(t.TempDir())
        if err!=nil||!filepath.IsAbs(root){t.Fatal("actual ordinary source root",root,err)}
        inputs:=map[string][]byte{
            filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.26.0\n"),
            filepath.Join(root,"main.go"):[]byte(typedIRDirectUnsignedPrintfProductSource),
        }
        for path,raw:=range inputs{if err=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}}
        return typedIRNumericParityArchiveFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",
            linkedRust:[]string{"src/go/main.rs","src/go_fmt_scalar.rs"},verifyEmission:func(t *testing.T,gen string){
                t.Helper()
                read:=func(rel string)[]byte{t.Helper();b,e:=os.ReadFile(filepath.Join(gen,rel));if e!=nil{t.Fatal(rel,e)};return b}
                body,asset:=read("src/go/main.rs"),read("src/go_fmt_scalar.rs")
                typedIRDirectUnsignedPrintfProductRows(t,body,asset,true)
                if len(asset)!=84148||typedIRManualDigest(asset)!=typedIRDirectUnsignedPrintfRuntimeAfter||
                    bytes.Count(asset,[]byte(typedIRDirectUnsignedPrintfRuntimeAddition))!=1{
                    t.Fatal("different exact linked direct formatter asset")
                }
                var manifest struct{Schema,Backend string;Files []Entry;NotSelected []string `json:"not_selected"`}
                if e:=json.Unmarshal(read("go2rust-manifest.json"),&manifest);e!=nil||manifest.Schema!="go2rust-manifest/v1"||
                    manifest.Backend!="typed-ir"||len(manifest.Files)!=1||len(manifest.NotSelected)!=0{
                    t.Fatal("different actual linked original source manifest",e)
                }
                row:=manifest.Files[0]
                if row.Go!="main.go"||row.Rust!="src/go/main.rs"||row.Role!="production"||row.Package!=module||
                    row.SHA256!=externalSHA([]byte(typedIRDirectUnsignedPrintfProductSource)){
                    t.Fatal("different original source counterpart",row)
                }
            }}
    })
    t.Run("inherited-stream-fallback",typedIRDirectUnsignedPrintfInheritedStreamLinked)
}


const typedIRDirectUnsignedPrintfInheritedStreamSource = `package main
import("fmt";"os")
func main(){u:=uint64(7);fmt.Fprintf(os.Stderr,"e=%d\n",u);fmt.Printf("o=%d\n",u)}
`

func typedIRDirectUnsignedPrintfInheritedStreamRows(t *testing.T, body, asset, stream []byte) {
    t.Helper()
    if bytes.Count(body,[]byte("crate::go_process_stream::write_discard("))!=1||
        bytes.Count(body,[]byte("crate::go_fmt_scalar::print_discard("))!=1||
        bytes.Contains(body,[]byte("print_discard_unsigned_decimal("))||
        len(stream)==0||len(asset)!=83176||typedIRManualDigest(asset)!=typedIRDirectUnsignedPrintfRuntimeBefore{
        t.Fatal("inherited process stream changed or acquired private scalar formatter authority")
    }
}

func typedIRDirectUnsignedPrintfInheritedStreamMapInverse(t *testing.T){
    t.Helper()
    emit:=func(mapped bool)map[string][]byte{
        p:=readableStraightActualSource(t,typedIRDirectUnsignedPrintfInheritedStreamSource)
        q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
        if err!=nil||q==nil||stock==nil||q.processStreams==nil||stock.processExit==nil||
            stock.processExit.streams!=q.processStreams||len(q.processStreams.sites)!=1||!stock.matches(p,q){
            t.Fatal("actual inherited stream owner before formatter fallback",err)
        }
        f:=readableStraightActualFunction(t,p,"main")
        for _,block:=range f.Blocks[1:]{
            for _,i:=range block.Instrs{
                if typedIRDirectUnsignedPrintfSource(q,f,i)!=nil{t.Fatal("inherited stream acquired private scalar source authority")}
            }
        }
        if mapped{
            capture,e:=newTypedIRRustSourceMapCapture(p,q.familyBindings)
            if e!=nil{t.Fatal(e)}
            err=emitTypedIR(p,q,capture)
        }else{err=emitTypedIR(p,q)}
        if err!=nil{t.Fatal(err)}
        out:=p.Compiler.files
        typedIRDirectUnsignedPrintfInheritedStreamRows(t,out["src/go/main.rs"],out["src/go_fmt_scalar.rs"],out["src/go_process_stream.rs"])
        if !bytes.Contains(out["src/main.rs"],[]byte("mod go_process_stream;"))||len(out["go2rust-stock-process-exit.json"])==0{
            t.Fatal("missing actual inherited stream owner receipt")
        }
        return out
    }
    mapped,plain:=emit(true),emit(false)
    if len(mapped)!=len(plain)+1||len(mapped[typedIRRustSourceMapPath])==0{t.Fatal("different inherited stream map roster")}
    for path,want:=range plain{if !bytes.Equal(mapped[path],want){t.Fatal("different inherited stream mapped source or asset",path)}}
}

func typedIRDirectUnsignedPrintfInheritedStreamLinked(t *testing.T){
    t.Helper()
    const module="example.test/unsigned-printf-inherited-stream"
    stderr:="e=7\n"
    typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,1,"o=7\n",&stderr,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
        root,err:=filepath.EvalSymlinks(t.TempDir())
        if err!=nil||!filepath.IsAbs(root){t.Fatal("actual inherited stream source root",root,err)}
        inputs:=map[string][]byte{
            filepath.Join(root,"go.mod"):[]byte("module "+module+"\n\ngo 1.26.0\n"),
            filepath.Join(root,"main.go"):[]byte(typedIRDirectUnsignedPrintfInheritedStreamSource),
        }
        for path,raw:=range inputs{if err=os.WriteFile(path,raw,0600);err!=nil{t.Fatal(err)}}
        return typedIRNumericParityArchiveFixture{root:root,inputs:inputs,mainRust:"src/go/main.rs",
            linkedRust:[]string{"src/go/main.rs","src/go_fmt_scalar.rs","src/go_process_stream.rs"},verifyEmission:func(t *testing.T,gen string){
                t.Helper()
                read:=func(rel string)[]byte{t.Helper();b,e:=os.ReadFile(filepath.Join(gen,rel));if e!=nil{t.Fatal(rel,e)};return b}
                typedIRDirectUnsignedPrintfInheritedStreamRows(t,read("src/go/main.rs"),read("src/go_fmt_scalar.rs"),read("src/go_process_stream.rs"))
                if len(read("go2rust-stock-process-exit.json"))==0{t.Fatal("missing linked inherited stream receipt")}
            }}
    })
}

func typedIRDirectUnsignedPrintfOrdinaryMapFixture(t *testing.T,source string,mapped,active bool)(*IRProgram,map[string][]byte){
    t.Helper()
    p:=readableStraightActualSource(t,source)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual final ordinary formatter",err)}
    oldAsset,err:=typedIRFmtRuntimeAssets(p.Compiler)
    if err!=nil{t.Fatal("exact existing formatter runtime",err)}
    frames:=map[*IRFunction]IRFunction{}
    for _,f:=range p.Functions{frames[f]=typedIRInterfaceInventoryCloneBody(f)}
    pieces,boxes,dynamic:=len(q.fmtPieces),len(q.boxed),len(q.dynamic)
    if mapped{
        capture,e:=newTypedIRRustSourceMapCapture(p,q.familyBindings)
        if e!=nil{t.Fatal(e)}
        err=emitTypedIR(p,q,capture)
    }else{err=emitTypedIR(p,q)}
    if err!=nil{t.Fatal("actual ordinary formatter emission",err)}
    if len(frames)!=len(p.Functions)||len(q.fmtPieces)!=pieces||len(q.boxed)!=boxes||len(q.dynamic)!=dynamic||verifyTypedIR(p)!=nil{
        t.Fatal("direct emitter changed actual ordinary frame/stock plan")
    }
    for _,f:=range p.Functions{
        before,ok:=frames[f]
        if !ok||!reflect.DeepEqual(before,typedIRInterfaceInventoryCloneBody(f)){t.Fatal("actual physical IR was rewritten by formatter emission")}
    }
    out:=p.Compiler.files
    asset:=out["src/go_fmt_scalar.rs"]
    typedIRDirectUnsignedPrintfProductRows(t,out["src/go/main.rs"],asset,active)
    if active{
        expected,ok:=typedIRDirectUnsignedPrintfRuntime(oldAsset)
        addition:=[]byte(typedIRDirectUnsignedPrintfRuntimeAddition)
        if !ok||!bytes.Equal(asset,expected)||bytes.Count(asset,addition)!=1||
            !bytes.Equal(bytes.Replace(asset,addition,nil,1),oldAsset){
            t.Fatal("different exact demand-selected formatter asset inverse")
        }
    }else if !bytes.Equal(oldAsset,asset){
        t.Fatal("no-demand selected formatter asset changed")
    }
    return p,out
}

func TestTypedIRDirectUnsignedPrintfDefaultMapAndNoDemand(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    t.Run("inherited-stream-fallback",typedIRDirectUnsignedPrintfInheritedStreamMapInverse)
    for _,row:=range []struct{name,source string;active bool}{{"active",typedIRDirectUnsignedPrintfProductSource,true},{"no-demand",typedIRDirectUnsignedPrintfNoDemandSource,false}}{
        t.Run(row.name,func(t *testing.T){
            p,mapped:=typedIRDirectUnsignedPrintfOrdinaryMapFixture(t,row.source,true,row.active)
            _,plain:=typedIRDirectUnsignedPrintfOrdinaryMapFixture(t,row.source,false,row.active)
            raw,ok:=mapped[typedIRRustSourceMapPath]
            if !ok||len(mapped)!=len(plain)+1{t.Fatal("different optional formatter source-map output")}
            if _,exists:=plain[typedIRRustSourceMapPath];exists{t.Fatal("unexpected default map")}
            for path,want:=range plain{
                if !bytes.Equal(mapped[path],want){t.Fatal("mapped mode changed actual emitted formatter bytes",path)}
            }
            m,e:=typedIRRustSourceMapDecode(raw)
            if e!=nil||m.Scope!="emitted"||len(m.Ownership.Files)!=len(plain){t.Fatal("actual final formatter ownership",e)}
            foundAsset:=false
            for _,owner:=range m.Ownership.Files{
                live,ok:=plain[owner.Path]
                if !ok||owner.Bytes!=int64(len(live))||owner.SHA256!=externalSHA(live){t.Fatal("different exact owned emitted formatter asset",owner.Path)}
                if owner.Path=="src/go_fmt_scalar.rs"{foundAsset=true}
            }
            if !foundAsset{t.Fatal("missing actual final formatter runtime ownership")}
            sourceFrames:=0
            for _,file:=range m.Files{
                if file.Path!="src/go/main.rs"{continue}
                if file.SHA256!=externalSHA(mapped[file.Path]){t.Fatal("different actual source-mapped Rust body")}
                for _,r:=range file.Ranges{
                    if r.GoFile!="main.go"||r.GoSHA256!=externalSHA(p.Files[1].Source)||r.Ownership!=typedIRRustDiagnosticGeneratedBody||
                        r.Start<0||r.End<=r.Start||r.End>len(mapped[file.Path])||r.GoStart<0||r.GoEnd<=r.GoStart||r.GoEnd>len(p.Files[1].Source){
                        t.Fatal("missing original formatter source frame custody",r)
                    }
                    sourceFrames++
                }
            }
            if row.active&&sourceFrames!=3||!row.active&&sourceFrames!=1{t.Fatal("different actual original source frame count",sourceFrames)}
        })
    }
}

// Existing stock does not yet admit retained Printf results. This
// deliberately valid Go source must remain an ordinary refusal, not
// become a new provider through either private pack or direct stage.
func TestTypedIRDirectUnsignedPrintfRetainedResultsRefused(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,`package main
import "fmt"
func main(){ x:=uint64(7); n,err:=fmt.Printf("retained:%d\n",x); println(n,err==nil) }
`)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if q!=nil&&err==nil{err=emitTypedIR(p,q)}
    if err==nil||len(p.Compiler.files)!=0{
        t.Fatal("retained Printf result acquired unavailable operation authority",err)
    }
    // The existing native returned-family pass can reject this valid
    // source before the old argument/result-shape renderer. Neither
    // diagnostic is a newly admitted direct or pack-only operation.
    if !strings.Contains(err.Error(),"unsupported actual argument/result shape")&&
        !strings.Contains(err.Error(),"unresolved dynamic family")&&
        !strings.Contains(err.Error(),"fmt.Printf count/error transport"){
        t.Fatal("unexpected independent retained-result boundary",err)
    }
}

const typedIRDirectUnsignedPrintfStageSource = `package main
import "fmt"
func emit(x uint64){fmt.Printf("stage:%d\n",x);fmt.Printf("old:%03d\n",x)}
func main(){emit(7)}
`

// The stage selection exists only inside this actual source renderer
// test. No CLI knob, no rewritten IR, no hand-edited linked executable.
// Both selected stages use the same checked ordinary formatter, frame
// and original runtime; only direct installs its requested helper.
func TestTypedIRDirectUnsignedPrintfIndependentStackAndDirectRows(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRDirectUnsignedPrintfStageSource)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary stage source",err)}
    f:=readableStraightActualFunction(t,p,"emit")
    var proof *typedIRDirectUnsignedPrintfProof
    for _,block:=range f.Blocks[1:]{
        for _,i:=range block.Instrs{
            if r:=typedIRDirectUnsignedPrintfSource(q,f,i);r!=nil{
                if proof!=nil{t.Fatal("duplicate actual stage source")}
                proof=r
            }
        }
    }
    if proof==nil||!proof.revalidate(){t.Fatal("missing actual selected stage source")}
    asset,err:=typedIRFmtRuntimeAssets(p.Compiler)
    if err!=nil{t.Fatal("actual original formatter asset",err)}
    expectedAsset,ok:=typedIRDirectUnsignedPrintfRuntime(asset)
    if !ok||len(asset)!=83176||len(expectedAsset)!=84148||bytes.Count(expectedAsset,[]byte(typedIRDirectUnsignedPrintfRuntimeAddition))!=1{
        t.Fatal("different actual exact formatter asset pair")
    }
    frames:=map[*IRFunction]IRFunction{}
    for _,frame:=range p.Functions{frames[frame]=typedIRInterfaceInventoryCloneBody(frame)}
    pieces:=map[typedIRFmtSite][]typedIRFmtPiece{}
    for k,v:=range q.fmtPieces{pieces[k]=append([]typedIRFmtPiece(nil),v...)}
    boxed:=map[IRTypeID]bool{};for k,v:=range q.boxed{boxed[k]=v}
    demands:=map[typedIRMethodID]bool{};for k,v:=range q.demanded{demands[k]=v}
    imports:=map[*types.Package]map[*types.Package]bool{}
    for k,m:=range q.standardUses{copy:=map[*types.Package]bool{};for a,b:=range m{copy[a]=b};imports[k]=copy}
    dynamic,methods,typesCount,symbols:=len(q.dynamic),len(q.methods),len(p.Types),len(p.Symbols)
    unchanged:=func(){
        t.Helper()
        if len(p.Compiler.files)!=0||len(frames)!=len(p.Functions)||len(q.dynamic)!=dynamic||len(q.methods)!=methods||
            len(p.Types)!=typesCount||len(p.Symbols)!=symbols||!reflect.DeepEqual(pieces,q.fmtPieces)||
            !reflect.DeepEqual(boxed,q.boxed)||!reflect.DeepEqual(demands,q.demanded)||!reflect.DeepEqual(imports,q.standardUses)||
            verifyTypedIR(p)!=nil||!proof.revalidate(){
            t.Fatal("selected physical renderer mutated the actual ordinary graph/stock/source")
        }
        for _,frame:=range p.Functions{
            prior,ok:=frames[frame]
            if !ok||!reflect.DeepEqual(prior,typedIRInterfaceInventoryCloneBody(frame)){t.Fatal("selected physical renderer mutated actual frame")}
        }
    }
    const path="src/go/main.rs"
    const oldHead="// Typed Go source counterpart: main.go\n"
    render:=func(stage typedIRDirectUnsignedPrintfStage,corrupt int)(string,[]byte){
        t.Helper()
        e:=irRustEmitter{p:p,interfaces:q,sprintPhase:newTypedIRDirectSprintPhase(q)}
        e.plainScalarEnabled=typedIRPlainScalarCommand(e)
        if stage!=0{
            plan:=prepareTypedIRDirectUnsignedPrintfEmission(e,stage,asset)
            if plan==nil{t.Fatal("missing actual private formatter stage",stage)}
            e.directUnsignedPrintf=plan
        }
        out:=map[string][]byte{typedIRDirectUnsignedPrintfRuntimeKey:append([]byte(nil),asset...)}
        var body strings.Builder
        body.WriteString(oldHead)
        count:=0
        badLF:=func(raw string)string{
            const needle="// Checked private variadic pack: no escaped storage.\n\n"
            if strings.Count(raw,needle)!=1{t.Fatal("different actual selected LF corruption contact")}
            return strings.Replace(raw,needle,strings.TrimSuffix(needle,"\n"),1)
        }
        for _,frame:=range p.Functions{
            if frame.File==0||int(frame.File)>=len(p.Files)||p.Files[frame.File].Path!="main.go"{t.Fatal("different stage fixture source roster")}
            code,e2:=e.function(frame)
            if e2!=nil{t.Fatal("actual ordinary frame renderer",e2)}
            count++
            if corrupt==1&&frame==f{
                if e.directUnsignedPrintf.recordBody(frame,path,body.Len(),badLF(code))==nil{
                    t.Fatal("copied actual row LF accepted by final body recorder")
                }
                unchanged()
                return "",nil
            }
            if e2=e.directUnsignedPrintf.recordBody(frame,path,body.Len(),code);e2!=nil{t.Fatal(e2)}
            body.WriteString(code)
        }
        if count!=2{t.Fatal("different original stage function count",count)}
        raw:=body.String()
        if corrupt==2{raw=badLF(raw)}
        out[path]=[]byte(raw)
        if stage!=0{
            plan:=e.directUnsignedPrintf
            if len(plan.used)!=1||plan.used[f]==nil||len(plan.used[f].sites)!=1||
                plan.used[f].sites[0].proof.sourceCall!=proof.sourceCall{
                t.Fatal("different actual private stage receipt",stage)
            }
        }
        e2:=e.directUnsignedPrintf.finish(e,out)
        if corrupt==2{
            if e2==nil||!bytes.Equal(out[typedIRDirectUnsignedPrintfRuntimeKey],asset){t.Fatal("corrupted final physical body acquired direct asset",e2)}
            unchanged()
            return "",nil
        }
        if e2!=nil{t.Fatal("actual formatter asset transaction",e2)}
        unchanged()
        return raw,out[typedIRDirectUnsignedPrintfRuntimeKey]
    }
    legacy,legacyAsset:=render(0,0)
    packed,packAsset:=render(typedIRDirectUnsignedPrintfPack,0)
    direct,directAsset:=render(typedIRDirectUnsignedPrintfDirect,0)
    if !bytes.Equal(legacyAsset,asset)||!bytes.Equal(packAsset,asset)||!bytes.Equal(directAsset,expectedAsset){
        t.Fatal("pack and direct do not retain independent exact runtime authority")
    }
    // Independently identify the old exact prelude, box, composite and
    // formatted call by actual selected value IDs. Reconstruct both
    // whole physical counterparts without trusting emitted receipt text.
    e:=irRustEmitter{p:p,interfaces:q}
    pack,box,sample:=e.value(proof.pack.op.Results[0]),e.value(proof.box.op.Results[0]),e.value(proof.sample.op.Results[0])
    const rt="crate::go_memory::Slice<crate::go_interface::InterfaceValue>"
    oldPrelude:="let mut "+pack+": "+rt+" = <"+rt+">::default();\n"
    newPrelude:="let mut "+pack+": [crate::go_interface::InterfaceValue;1] = [crate::go_interface::InterfaceValue::nil()];\n"
    oldPack:=pack+" = { let __rg_composite: "+rt+" = crate::go_memory::Slice::make(1, 1); __rg_composite.set(0, ("+box+").clone()); __rg_composite };\n\n"
    newPack:=pack+" = [("+box+").clone()];\n\n"
    line:=func(prefix string)string{
        t.Helper()
        if strings.Count(legacy,prefix)!=1{t.Fatal("different exact old physical row",prefix)}
        at:=strings.Index(legacy,prefix);end:=strings.IndexByte(legacy[at:],'\n')
        if end<0{t.Fatal("missing actual old line end")}
        return legacy[at:at+end+1]
    }
    oldBox:=line(box+" = crate::go_interface::BoxBuilder::<u64>::new(")
    oldPrefix:="crate::go_fmt_scalar::print_discard(&(("+pack+").clone()).to_vec(),"
    oldCall:=line(oldPrefix)
    piecesText:=typedIRFmtRustPieces(proof.pieces)
    const suffix=").expect(\"checked Go scalar fmt domain\");\n"
    if !strings.HasPrefix(oldCall,oldPrefix+piecesText+",crate::go_interface_std::FormatKeys {")||
        !strings.HasSuffix(oldCall,suffix){t.Fatal("different exact existing formatter call",oldCall)}
    packCall:="crate::go_fmt_scalar::print_discard(&"+pack+".clone(),"+strings.TrimPrefix(oldCall,oldPrefix)
    directCall:="crate::go_fmt_scalar::print_discard_unsigned_decimal("+sample+","+piecesText+suffix
    replace:=func(raw,old,new string)string{
        t.Helper();if strings.Count(raw,old)!=1{t.Fatal("different unique physical stage replacement",old)}
        return strings.Replace(raw,old,new,1)
    }
    expectedPack:=replace(replace(replace(legacy,oldPrelude,newPrelude),oldPack,newPack),oldCall,packCall)
    expectedDirect:=replace(replace(replace(replace(legacy,oldPrelude,newPrelude),oldBox,"// Checked private scalar formatter: no boxed observation.\n"),oldPack,"// Checked private variadic pack: no escaped storage.\n\n"),oldCall,directCall)
    if packed!=expectedPack||direct!=expectedDirect||strings.Count(packed,oldBox)!=1||strings.Contains(direct,oldBox)||
        strings.Count(legacy,"crate::go_fmt_scalar::print_discard(")!=2||strings.Count(packed,"crate::go_fmt_scalar::print_discard(")!=2||
        strings.Count(direct,"crate::go_fmt_scalar::print_discard(")!=1||strings.Count(direct,"crate::go_fmt_scalar::print_discard_unsigned_decimal(")!=1{
        t.Fatal("different independent exact ordinary stack/direct physical inverse")
    }
    for _,kind:=range []int{1,2}{render(typedIRDirectUnsignedPrintfDirect,kind)}
    unchanged()
}
