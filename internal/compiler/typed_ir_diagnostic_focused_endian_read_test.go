package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "reflect"
    "regexp"
    "strconv"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveDiagnosticFocusedEndianReadDescriptorReturns(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    companion:=`package base
import "errors"
const marker uint8=1<<2
const trailerWidth=4
const largeMarker uint16=1<<5
const smallWidth=2
var broken=errors.New("bad summary")
var secondBroken=errors.New("other summary")
var dynamicWidth=4
var uninitialized error
`
    source:=`package base
import ("encoding/binary"; "errors"; "unsafe")
// Unentered marker forces ordinary refusal, never part of the
// actual checked private descriptor-return root.
func EndianReadUnenteredUnsafe(p *byte) unsafe.Pointer{return unsafe.Pointer(p)}
func SplitLittle(data []byte, flags uint8)(payload, envelope []byte, err error){
    if flags&marker==0{return data,nil,nil}
    if len(data)<trailerWidth{return nil,nil,broken}
    n:=binary.LittleEndian.Uint32(data[len(data)-trailerWidth:])
    if n==0{return nil,nil,broken}
    if uint64(n)+trailerWidth>uint64(len(data)){return nil,nil,broken}
    end:=len(data)-trailerWidth-int(n)
    return data[:end],data[end:len(data)-trailerWidth],nil
}
func SplitBig(src []byte, mode uint16)([]byte,[]byte,error){
    if mode&largeMarker!=largeMarker{return src,(nil),(nil)}
    if len(src)<smallWidth{return nil,nil,broken}
    size:=binary.BigEndian.Uint16(src[len(src)-smallWidth:])
    if uint64(size)+smallWidth>uint64(len(src)){return nil,nil,broken}
    boundary:=len(src)-smallWidth-int(size)
    return src[:boundary],src[boundary:len(src)-smallWidth],nil
}
func DynamicWidth(data []byte, flags uint8)([]byte,[]byte,error){
    if len(data)<dynamicWidth{return nil,nil,broken}
    n:=binary.LittleEndian.Uint32(data[len(data)-4:])
    return data[:int(n)],data[int(n):],nil
}
func DynamicError(data []byte, flags uint8)([]byte,[]byte,error){
    if len(data)<4{return nil,nil,errors.New("dynamic")}
    n:=binary.LittleEndian.Uint32(data[len(data)-4:])
    return data[:int(n)],data[int(n):],nil
}
func MissingInitializer(data []byte, flags uint8)([]byte,[]byte,error){
    if len(data)<4{return nil,nil,uninitialized}
    n:=binary.LittleEndian.Uint32(data[len(data)-4:])
    return data[:int(n)],data[int(n):],nil
}
func TwoErrorCuts(data []byte, flags uint8)([]byte,[]byte,error){
    if len(data)<4{return nil,nil,broken}
    n:=binary.LittleEndian.Uint32(data[len(data)-4:])
    if n==0{return nil,nil,secondBroken}
    return data[:int(n)],data[int(n):],nil
}
func ChangedScalar(data []byte, flags uint8)([]byte,[]byte,error){
    if len(data)<4{return nil,nil,broken}
    n:=binary.LittleEndian.Uint32(data[len(data)-4:])
    n=0
    return data[:int(n)],data[int(n):],nil
}
func BackingStore(data []byte, flags uint8)([]byte,[]byte,error){
    if len(data)<4{return nil,nil,broken}
    n:=binary.LittleEndian.Uint32(data[len(data)-4:])
    data[0]=0
    return data[:int(n)],data[int(n):],nil
}
func NestedRead(data []byte, flags uint8)([]byte,[]byte,error){
    if len(data)<4{return nil,nil,broken}
    n:=binary.LittleEndian.Uint32(data[int(binary.LittleEndian.Uint32(data[:4])):])
    return data[:int(n)],data[int(n):],nil
}
func NativeOwner(data []byte, flags uint8)([]byte,[]byte,error){
    if len(data)<4{return nil,nil,broken}
    n:=binary.NativeEndian.Uint32(data[len(data)-4:])
    return data[:int(n)],data[int(n):],nil
}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
        baseMembers:[]archiveTestMember{{"endian_read_globals.go",companion},{"endian_read_descriptor.go",source}}})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    run:=func(name string,fragment bool,heap ...bool)*typedIRArchiveDiagnosticLocalBodyReport{
        t.Helper()
        leaf:=name;if fragment{leaf+="-fragment"};if len(heap)==1&&heap[0]{leaf+="-heap"}
        root:="go.func/v1:example.test/base#"+name
        out,diagnostics:=filepath.Join(work,leaf),filepath.Join(work,leaf+".json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-local-body"}
        if fragment{args=append(args,"--archive-admission-local-fragment")}
        if len(heap)==1&&heap[0]{args=append(args,"--archive-admission-local-fragment-append-profile",heapMode)}
        os.Args=args
        log,e:=os.Create(filepath.Join(work,leaf+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,leaf+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||!strings.Contains(reject.Detail,"endian_read_descriptor.go"){
            t.Fatalf("different actual ordinary source refusal %d %s",got,raw)
        }
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("unexpected ordinary project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||
            admission.DiagnosticFocus!=root||!admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment!=fragment||
            report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||len(report.Functions)!=0||
            len(report.OverrideCandidates)!=0||admission.DiagnosticCheckedSource==nil{t.Fatal("unexpected ordinary source/graph authority")}
        checked:=admission.DiagnosticCheckedSource
        if !checked.Complete||!checked.CensusOnly||checked.FocusedSourceCalls==nil{t.Fatal("missing actual selected checked source")}
        focus:=checked.FocusedSourceCalls
        if !focus.Complete||focus.Status!="complete_static_census"||focus.Root!=root||len(focus.Bodies)!=1||
            focus.LocalBody==nil||focus.LocalBody.Declaration==nil||*focus.LocalBody.Declaration!=focus.Bodies[0]{
            t.Fatalf("different exact checked original body scope: %+v",focus)
        }
        return focus.LocalBody
    }
    verify:=func(local *typedIRArchiveDiagnosticLocalBodyReport,width,guards,cuts int,named bool,owner string){
        t.Helper()
        if local.Status!="local_ir_checked"||local.EndianRead==nil||local.EndianAppend!=nil||local.StartupExpanded||local.EmissionAuthority||
            local.Receiver!=nil||len(local.FormalRows)!=2||len(local.Calls)!=1||len(local.Returns)!=guards+1||
            len(local.Branches)!=guards||len(local.Jumps)!=guards{t.Fatalf("different actual private endian read: %+v",local)}
        r:=local.EndianRead
        if r.Schema!="go2rust-archive-diagnostic-focused-endian-read/v1"||r.StartupAuthority||r.EmissionAuthority||
            r.DataFormal!=local.FormalRows[0].Symbol||r.ScalarFormal!=local.FormalRows[1].Symbol||
            r.CallerErrorSymbol==0||r.CallerError.Name!="broken"||r.CallerError.Type!="error"||r.CallerError.DeclSHA==""||
            !strings.HasSuffix(r.CallerError.File,"endian_read_globals.go")||len(r.Constants)!=2||r.StockOwner!=owner||r.StockWidth!=width||
            r.StockReceiver.Value==0||r.StockReceiver.Place==0||r.StockCallable.Value==0||r.StockCall.Value==0||r.StockInstance==0||
            r.StockDescriptor==0||len(r.CallerErrorLoads)!=cuts||len(r.Guards)!=guards||len(r.Returns)!=guards+1{
            t.Fatalf("different exact canonical read/constant/caller error custody: %+v",r)
        }
        for _,c:=range r.Constants{if !strings.HasSuffix(c.File,"endian_read_globals.go")||c.FileSHA!=r.CallerError.FileSHA||c.DeclSHA==""||c.Value==""{
            t.Fatal("different actual checked companion constant declaration")
        }}
        values:=map[IRValueID]typedIRArchiveLocalIRInstruction{}
        places:=map[IRPlaceID]typedIRArchiveLocalIRPlace{}
        for _,row:=range local.InstructionRows{for _,v:=range row.Results{values[v]=row}}
        for _,row:=range local.PlaceRows{places[row.ID]=row}
        recv,ref,call:=values[r.StockReceiver.Value],values[r.StockCallable.Value],values[r.StockCall.Value]
        if recv.Op!="load"||len(recv.Places)!=1||recv.Places[0]!=r.StockReceiver.Place||
            ref.Op!="method_ref"||len(ref.Inputs)!=1||ref.Inputs[0]!=r.StockReceiver.Value||ref.Instance!=r.StockInstance||
            call.Op!="call"||call.Callee!=r.StockCallable.Value||len(call.Inputs)!=1||call.Inputs[0]!=r.StockDescriptor||
            values[r.StockDescriptor].Op!="slice_view"||local.Calls[0].Instance!=r.StockInstance{
            t.Fatal("different actual sampled canonical endian read")
        }
        for _,site:=range r.CallerErrorLoads{
            row:=values[site.Value]
            if row.Op!="load"||len(row.Places)!=1||row.Places[0]!=site.Place||places[site.Place].Symbol!=r.CallerErrorSymbol{
                t.Fatal("different actual caller-owned error load")
            }
        }
        returned:=map[IRBlockID]bool{}
        for _,row:=range local.Returns{
            if row.UseResultSlots!=named{returned=nil;break};returned[row.Block]=true
        }
        if len(returned)!=guards+1{t.Fatal("different actual named/unnamed return strategy")}
        for i,row:=range r.Returns{
            if !returned[row.Block]||len(row.Values)!=3||len(row.InputAlias)!=2||(len(row.ResultSlots)==3)!=named||
                row.ErrorCut!=(i>0&&i<guards)||row.InputAlias[0]!=(i==0||i==guards)||row.InputAlias[1]!=(i==guards){
                t.Fatalf("different exact source-ordered descriptor/cut return %d: %+v",i,row)
            }
        }
        for i,guard:=range r.Guards{
            if guard.TrueReturn!=r.Returns[i].Block||guard.Predicate==0||guard.FalseTarget==0||guard.Block==0{
                t.Fatal("different exact source guard ordering")
            }
        }
    }
    verify(run("SplitLittle",false),4,4,3,true,"LittleEndian")
    verify(run("SplitBig",false),2,3,2,false,"BigEndian")
    verifyFragment:=func(local *typedIRArchiveDiagnosticLocalBodyReport,width,cuts int,order,flagType string){
        t.Helper()
        obs:=local.Fragment
        if obs==nil||obs.Status!="fragment_rendered"||obs.Failure!=""||obs.Receipt!=nil||obs.MethodReceipt!=nil||
            obs.SearchMethodReceipt!=nil||obs.EndianAppendReceipt!=nil||obs.EndianReadReceipt==nil{
            t.Fatalf("different actual private endian read fragment outcome: %+v",obs)
        }
        r:=obs.EndianReadReceipt
        sliceType:="crate::go_memory::Slice<u8>"
        errorType:="crate::go_interface::InterfaceValue"
        resultType:="("+sliceType+", "+sliceType+", "+errorType+")"
        first,rest,ok:=strings.Cut(r.Rust,"\n")
        signature:="^pub fn "+regexp.QuoteMeta(r.RustSymbol)+`\(mut [A-Za-z_][A-Za-z0-9_]*: `+regexp.QuoteMeta(sliceType)+
            ", mut [A-Za-z_][A-Za-z0-9_]*: "+flagType+", "+typedIRFocusedEndianReadCallerError+": "+regexp.QuoteMeta(errorType)+
            `\) -> `+regexp.QuoteMeta(resultType)+` \{$`
        if !ok||rest==""||!regexp.MustCompile(signature).MatchString(first)||len(r.Params)!=2||len(r.Results)!=3||
            r.Params[0].RustType!=sliceType||r.Params[1].RustType!=flagType||r.Results[0].RustType!=sliceType||r.Results[1].RustType!=sliceType||
            r.Results[2]!=r.CallerError||r.CallerError.GoType!="error"||r.CallerError.RustType!=errorType||
            r.CallerErrorParameter!=typedIRFocusedEndianReadCallerError||r.Declaration!=*local.Declaration||
            r.StartupAuthority||r.ApplicationAuthority||!reflect.DeepEqual(r.ReadProof,*local.EndianRead)||
            r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||
            strings.Count(r.Rust,typedIRFocusedEndianReadCallerError+".clone()")!=cuts||strings.Count(r.Rust,".view(")!=3||
            strings.Count(r.Rust,"u"+strconv.Itoa(width)+"::from_"+order+"_bytes(")!=1||
            len(r.MetadataOnlyTypes)!=1||r.MetadataOnlyTypes[0].CanonicalLenUses!=5||len(r.StockSourceSHA256)!=4||
            len(r.StockSelectedGoFiles)!=3||len(r.StockCompiledGoFiles)!=3||r.StockReceiverRustRecord==""{
            t.Fatalf("different exact rendered read/caller ABI/descriptor/SDK source receipt: %+v",r)
        }
        if len(r.RuntimeAssets)!=len(r.RuntimeSources)||len(r.RuntimeAssets)<5||len(r.RuntimeAssets)>6{t.Fatal("different complete actual runtime asset roster")}
        required:=map[string]bool{"go_memory.rs":false,"go_callable.rs":false,"go_interface.rs":false,"go_interface_std.rs":false,"go_fmt_scalar.rs":false}
        for i,row:=range r.RuntimeAssets{
            src:=r.RuntimeSources[i]
            if row.Path!=src.Path||row.SHA256!=src.SHA256||src.SHA256!=externalSHA([]byte(src.Source))||src.Source==""{
                t.Fatal("different exact actual source runtime asset digest")
            }
            if _,ok:=required[row.Path];ok{required[row.Path]=true}else if row.Path!="typed_ir_runtime.rs"{t.Fatal("unproved runtime asset")}
        }
        for path,seen:=range required{if !seen{t.Fatal("missing complete runtime asset",path)}}
    }
    fragment:=run("SplitLittle",true)
    verify(fragment,4,4,3,true,"LittleEndian")
    verifyFragment(fragment,32,3,"le","u8")
    bigFragment:=run("SplitBig",true)
    verify(bigFragment,2,3,2,false,"BigEndian")
    verifyFragment(bigFragment,16,2,"be","u16")
    if q:=typedIRPrepareNeutralEndianReadRuntime(t,work,companion,source);q!=nil{
        q.runEndianRead(t,"read_little32",fragment.Fragment.EndianReadReceipt,false)
        q.runEndianRead(t,"read_big16",bigFragment.Fragment.EndianReadReceipt,true)
    }
    wrongProfile:=run("SplitLittle",true,true)
    verify(wrongProfile,4,4,3,true,"LittleEndian")
    if wrongProfile.Fragment==nil||wrongProfile.Fragment.Status!="refused"||wrongProfile.Fragment.EndianReadReceipt!=nil||
        !strings.Contains(wrongProfile.Fragment.Failure,"explicit fragment append profile"){
        t.Fatal("private read acquired unrelated explicit heap append authority")
    }
    for _,name:=range []string{"DynamicWidth","DynamicError","MissingInitializer","TwoErrorCuts","ChangedScalar","BackingStore","NestedRead","NativeOwner"}{
        local:=run(name,false)
        if local.Status!="refused"||local.Failure==""||local.EndianRead!=nil||local.StartupExpanded||local.EmissionAuthority||
            local.Blocks!=0||len(local.InstructionRows)!=0||len(local.PlaceRows)!=0||local.Fragment!=nil{
            t.Fatalf("unproved descriptor/error/read source acquired authority %s: %+v",name,local)
        }
    }
}
