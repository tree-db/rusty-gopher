package compiler

import (
    "encoding/json"
    "go/types"
    "go/token"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// This is an independently checked no-stock method and an imported
// record type, not the original method or any generated application.
func TestTypedIRFocusedLocalNoStockMethodFragmentReportOnly(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned archive source/profile")}
    archiveTestProfile(t)
    method:=`package base
import "example.test/base/record"
type FragmentEntry struct{ Tag uint8; Data []record.Item }
type FragmentTable struct{ Flag bool; Entries []FragmentEntry; Other []record.Twin }
func (h *FragmentTable) Lookup(tag uint8) []record.Item {
    if h==nil || len(h.Entries)==0 { return nil }
    lo,hi:=0,len(h.Entries)
    for lo<hi {
        mid:=int(uint(lo+hi)>>1)
        if h.Entries[mid].Tag<tag { lo=mid+1 } else { hi=mid }
    }
    if lo<len(h.Entries) && h.Entries[lo].Tag==tag { return h.Entries[lo].Data }
    return nil
}
func (h *FragmentTable) NoAlias(tag uint8) bool { return h!=nil }
`
    value:=`package record
type Item struct{ Key uint32; Weight uint16 }
type Twin struct{ Key uint32; Weight uint16 }
`
    workspace,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    const prefix="go.method/v1:example.test/base#FragmentTable."
    for _,tc:=range []struct{name,root string;accept bool}{
        {"method-fragment","Lookup",true},
        {"method-no-alias","NoAlias",false},
    }{t.Run(tc.name,func(t *testing.T){
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
            baseMembers:[]archiveTestMember{{"fragment_method.go",method},{"record/value.go",value}}})
        out,diag:=filepath.Join(workspace,tc.name),filepath.Join(workspace,tc.name+".json")
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24",
            "--archive-admission-census-only","--archive-admission-focus",prefix+tc.root,"--archive-admission-local-body","--archive-admission-local-fragment"}
        log,e:=os.Create(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;code:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();code=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if code!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual method report-only result: %d %s",code,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("method fragment report emitted ordinary output")}
        raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        a:=report.ArchiveAdmission
        if a==nil||!a.Complete||a.TypecheckStarted||a.NormalFailure!=reject.Detail||!a.DiagnosticLocalFragment||
            a.DiagnosticCheckedSource==nil||!a.DiagnosticCheckedSource.Complete{
            t.Fatalf("different actual method preflight/report-only distinction: %+v",a)
        }
        focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
        if focus==nil||!focus.Complete||!focus.LocalFragmentRequested||focus.LocalBody==nil||
            focus.LocalBody.Status!="local_ir_checked"||focus.LocalBody.StartupExpanded||focus.LocalBody.EmissionAuthority||
            focus.LocalBody.Receiver==nil||len(focus.LocalBody.Calls)!=0{
            t.Fatalf("different actual verified no-stock method body: %+v",focus)
        }
        local:=focus.LocalBody
        observation:=local.Fragment
        if observation==nil||observation.Receipt!=nil{t.Fatal("method fragment was treated as receiverless stock fragment")}
        if !tc.accept{
            if observation.Status!="refused"||observation.MethodReceipt!=nil||
                !strings.Contains(observation.Failure,"verified returned descriptor"){
                t.Fatalf("non-alias method acquired fragment authority: %+v",observation)
            }
            return
        }
        r:=observation.MethodReceipt
        if observation.Status!="fragment_rendered"||observation.Failure!=""||r==nil||r.Declaration.ID!=prefix+tc.root||
            local.Declaration==nil||r.Declaration!=*local.Declaration||r.StartupAuthority||r.ApplicationAuthority||
            r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||
            len(local.ReturnedReceiverDescriptors)!=1||r.ReturnedReceiverDescriptor!=local.ReturnedReceiverDescriptors[0]||
            r.Receiver.GoType!="*example.test/base.FragmentTable"||len(r.Params)!=1||r.Params[0].GoType!="uint8"||
            len(r.Results)!=1||r.Results[0].GoType!="[]example.test/base/record.Item"||
            !strings.HasPrefix(r.Rust,"pub fn "+r.RustSymbol+"(")||!strings.Contains(r.Rust,r.Receiver.RustType)||!strings.Contains(r.Rust,r.Results[0].RustType){
            t.Fatalf("different actual no-stock method fragment receipt: %+v",observation)
        }
        for _,row:=range []struct{goType,owner string;names,types []string}{
            {"example.test/base.FragmentTable","example.test/base",[]string{"Flag","Entries","Other"},[]string{"bool","[]example.test/base.FragmentEntry","[]example.test/base/record.Twin"}},
            {"example.test/base.FragmentEntry","example.test/base",[]string{"Tag","Data"},[]string{"uint8","[]example.test/base/record.Item"}},
            {"example.test/base/record.Item","example.test/base/record",[]string{"Key","Weight"},[]string{"uint32","uint16"}},
            {"example.test/base/record.Twin","example.test/base/record",[]string{"Key","Weight"},[]string{"uint32","uint16"}},
        }{
            var rec *typedIRFocusedMethodFragmentRecord
            for i:=range r.Records{if r.Records[i].GoType==row.goType{
                if rec!=nil{t.Fatal("duplicate exact generated nominal record")}
                rec=&r.Records[i]
            }}
            if rec==nil||rec.GoOwner!=row.owner||len(rec.Fields)!=len(row.names)||!strings.Contains(r.TypesRust,"pub struct "+rec.RustName+" {"){
                t.Fatalf("missing complete generated nominal record %s: %+v",row.goType,rec)
            }
            for i,field:=range rec.Fields{if field.Ordinal!=i||field.GoName!=row.names[i]||field.GoType!=row.types[i]||
                !strings.Contains(r.TypesRust,"pub "+field.RustName+": "+field.RustType+","){
                t.Fatalf("different complete generated nominal field %s: %+v",row.goType,field)
            }}
        }
        var item,twin *typedIRFocusedMethodFragmentRecord
        for i:=range r.Records{
            switch r.Records[i].GoType{
            case "example.test/base/record.Item":item=&r.Records[i]
            case "example.test/base/record.Twin":twin=&r.Records[i]
            }
        }
        if item==nil||twin==nil||item.Type==twin.Type||item.RustName==twin.RustName{
            t.Fatal("distinct named records collapsed onto the same generated nominal identity")
        }
        if len(r.MetadataOnlyTypes)!=1||r.MetadataOnlyTypes[0].Type==0||
            len(r.MetadataOnlyTypes[0].CanonicalLenSymbols)!=1||r.MetadataOnlyTypes[0].CanonicalLenUses!=3{
            t.Fatalf("different actual canonical len-only metadata census: %+v",r.MetadataOnlyTypes)
        }
        if len(r.RuntimeAssets)<1||r.RuntimeAssets[0].Path!="go_memory.rs"||r.RuntimeAssets[0].SHA256!=externalSHA([]byte(genericMemoryRuntime)){
            t.Fatal("different actual method runtime asset receipt")
        }
    })}
}

// Pure demand-census adversaries, never malformed inputs to the
// verifier or renderer. The source test above provides the actual
// checked Go builtin/IRLen/operand/result credential.
func TestTypedIRFocusedMethodInvalidMetadataDemand(t *testing.T){
    p:=&IRProgram{Types:[]IRType{{},{ID:1,Go:types.Typ[types.Invalid],Kind:IRTypeBasic,Basic:types.Invalid},
        {ID:2,Go:types.Typ[types.Int],Kind:IRTypeBasic,Basic:types.Int}},
        Symbols:[]IRSymbol{{},{ID:1,Name:"len",Object:types.Universe.Lookup("len"),Type:1,Kind:IRSymbolBuiltin}}}
    f:=&IRFunction{Values:make([]IRValue,1),Places:make([]IRPlace,1),Blocks:[]IRBlock{{},
        {ID:1,Instrs:[]IRInstr{{Op:IRLen,Symbol:1,Type:2}}}}}
    if symbols,e:=typedIRFocusedMethodInvalidMetadataDemand(p,f,1);e!=nil||len(symbols)!=1||symbols[0]!=1{
        t.Fatal("canonical nondemanded builtin metadata census differs",symbols,e)
    }
    refuse:=func(name string,mutate func(),restore func()){
        t.Helper();mutate()
        if _,e:=typedIRFocusedMethodInvalidMetadataDemand(p,f,1);e==nil{t.Fatal("accepted demanded invalid metadata",name)}
        restore()
    }
    refuse("value",func(){f.Values=append(f.Values,IRValue{ID:1,Type:1})},func(){f.Values=f.Values[:1]})
    refuse("place",func(){f.Places=append(f.Places,IRPlace{ID:1,Type:1})},func(){f.Places=f.Places[:1]})
    refuse("local",func(){f.Locals=[]IRSymbolID{1}},func(){f.Locals=nil})
    refuse("signature",func(){f.Signature=1},func(){f.Signature=0})
    refuse("type edge",func(){p.Types[2].Elem=1},func(){p.Types[2].Elem=0})
    refuse("instruction type",func(){f.Blocks[1].Instrs[0].Type=1},func(){f.Blocks[1].Instrs[0].Type=2})
    refuse("non-len",func(){f.Blocks[1].Instrs[0].Op=IRLoad},func(){f.Blocks[1].Instrs[0].Op=IRLen})
}

// Count expanded repeated by-value layout paths without invoking
// Sizeof/Alignof or the renderer on the adverse synthetic graph.
func TestTypedIRFocusedMethodExpandedLayoutWork(t *testing.T){
    leaf:=types.NewStruct([]*types.Var{types.NewVar(token.NoPos,nil,"Value",types.Typ[types.Uint32])},nil)
    shared:=func(depth int)types.Type{
        var typ types.Type=leaf
        for i:=0;i<depth;i++{
            typ=types.NewStruct([]*types.Var{types.NewVar(token.NoPos,nil,"Left",typ),types.NewVar(token.NoPos,nil,"Right",typ)},nil)
        }
        return typ
    }
    if e:=typedIRFocusedMethodExpandedLayoutWork([]types.Type{shared(4),shared(5)});e!=nil{t.Fatal("bounded by-value layout refused",e)}
    if e:=typedIRFocusedMethodExpandedLayoutWork([]types.Type{shared(20)});e==nil{
        t.Fatal("repeated by-value expanded layout escaped bound")
    }
    medium:=shared(8)
    repeated:=make([]types.Type,16)
    for i:=range repeated{repeated[i]=medium}
    if e:=typedIRFocusedMethodExpandedLayoutWork(repeated);e==nil{
        t.Fatal("aggregate repeated record layout escaped bound")
    }
}
