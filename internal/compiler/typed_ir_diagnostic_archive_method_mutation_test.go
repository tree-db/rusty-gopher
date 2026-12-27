package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "reflect"
    "regexp"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveDiagnosticFocusedReceiverResetMutation(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    archiveTestProfile(t)
    source:=`package base
import "unsafe"
// Unentered source forces ordinary refusal; neither mutation root
// nor its actual checked private graph contains this body.
func ResetUnenteredUnsafe(p *byte) unsafe.Pointer{return unsafe.Pointer(p)}
type ResetValue struct{Offset uint64; Parts [2]uint8}
type ResetEntry struct{Tag uint8; Values []ResetValue}
type ResetOwner struct{Keep uint64; Code uint8; IDs []uint32; Entries []ResetEntry; Arena []ResetValue; OtherIDs []uint32}
func(h *ResetOwner) Reset(){
    if h==nil{return}
    h.Code=0
    h.IDs=h.IDs[:0]
    h.Entries=h.Entries[:0]
    h.Arena=h.Arena[:0]
}
type NamedCount uint16
type NamedSlice []uint32
type NamedResetOwner struct{Code NamedCount; Values NamedSlice; Keep bool}
func(x *NamedResetOwner) Reset(){
    if nil==x{return}
    x.Code=0
    x.Values=x.Values[:0]
}
func(h *ResetOwner) NoGuard(){h.Code=0}
func(h *ResetOwner) WrongGuard(){if h!=nil{return};h.Code=0}
func(h *ResetOwner) WrongHigh(){if h==nil{return};h.IDs=h.IDs[:1]}
func(h *ResetOwner) WrongFull(){if h==nil{return};h.IDs=h.IDs[:0:0]}
func(h *ResetOwner) CrossField(){if h==nil{return};h.IDs=h.OtherIDs[:0]}
func(h *ResetOwner) Address(){if h==nil{return};*(&h.Code)=0}
func(h *ResetOwner) Backing(){if h==nil{return};h.IDs[0]=9}
func(h *ResetOwner) Duplicate(){if h==nil{return};h.Code=0;h.Code=0}
func(h *ResetOwner) WrongZero(){if h==nil{return};h.Code=1}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
        baseMembers:[]archiveTestMember{{"receiver_reset_mutation.go",source}}})
    work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    const owner="go.method/v1:example.test/base#ResetOwner."
    const named="go.method/v1:example.test/base#NamedResetOwner."
    run:=func(name,root string,fragment bool)*typedIRArchiveDiagnosticLocalBodyReport{
        t.Helper()
        out,diagnostics:=filepath.Join(work,name),filepath.Join(work,name+".json")
        args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
            "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
            "--archive-admission-focus",root,"--archive-admission-local-body"}
        if fragment{args=append(args,"--archive-admission-local-fragment")}
        os.Args=args
        log,e:=os.Create(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        oldStderr:=os.Stderr;got:=0
        func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
        if e=log.Close();e!=nil{t.Fatal(e)}
        raw,e:=os.ReadFile(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
        var reject Reject
        if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||
            !strings.Contains(reject.Detail,"receiver_reset_mutation.go"){t.Fatalf("different actual source refusal: %d %s",got,raw)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("focused receiver mutation proof emitted a project")}
        raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
        var report typedIRDiagnosticReport
        if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
        admission:=report.ArchiveAdmission
        if admission==nil||!admission.Complete||admission.TypecheckStarted||!admission.DiagnosticCensusOnly||
            admission.DiagnosticFocus!=root||!admission.DiagnosticLocalBody||admission.DiagnosticLocalFragment!=fragment||
            report.NormalFailure!=reject||report.Stage!="source"||report.GraphState!="not_built"||
            len(report.Functions)!=0||len(report.OverrideCandidates)!=0||admission.DiagnosticCheckedSource==nil{
            t.Fatal("focused receiver mutation acquired ordinary source/graph authority")
        }
        checked:=admission.DiagnosticCheckedSource
        if !checked.Complete||!checked.CensusOnly||checked.FocusedSourceCalls==nil{
            t.Fatal("missing actual focused checked receiver source")
        }
        focus:=checked.FocusedSourceCalls
        if !focus.Complete||focus.Status!="complete_static_census"||focus.Root!=root||len(focus.Bodies)!=1||
            len(focus.Sites)!=0||focus.LocalBody==nil||focus.LocalBody.Declaration==nil||
            *focus.LocalBody.Declaration!=focus.Bodies[0]{t.Fatalf("different exact complete checked receiver root: %+v",focus)}
        return focus.LocalBody
    }
    verify:=func(local *typedIRArchiveDiagnosticLocalBodyReport,fields,types []string,ordinals []int){
        t.Helper()
        if local.Status!="local_ir_checked"||local.MethodMutation==nil||local.StartupExpanded||local.EmissionAuthority||
            len(local.Calls)!=0||len(local.FormalRows)!=0||local.Receiver==nil||len(local.ReturnedReceiverDescriptors)!=0{
            t.Fatalf("different actual checked private receiver mutation: %+v",local)
        }
        m:=local.MethodMutation
        if m.Schema!="go2rust-archive-diagnostic-focused-receiver-mutation/v1"||m.StartupAuthority||m.EmissionAuthority||
            !m.NilGuard.Known||m.NilPredicate==0||m.GuardBlock==0||m.NilReturnBlock==0||m.NonNilTarget==0||
            m.FinalReturnBlock==0||m.NilReturnBlock==m.FinalReturnBlock||len(m.Writes)!=len(fields)||len(local.Returns)!=2||
            len(local.Branches)!=1||local.Branches[0].Block!=m.GuardBlock||len(local.Branches[0].Inputs)!=1||
            local.Branches[0].Inputs[0]!=m.NilPredicate||len(local.Branches[0].Targets)!=2||
            local.Branches[0].Targets[0]!=m.NilReturnBlock||local.Branches[0].Targets[1]!=m.NonNilTarget{
            t.Fatalf("different exact nil/ordered receiver mutation receipt: %+v",m)
        }
        returns:=map[IRBlockID]bool{}
        for _,row:=range local.Returns{
            if row.UseResultSlots||len(row.Inputs)!=0{t.Fatal("different actual void mutation return")}
            returns[row.Block]=true
        }
        if !returns[m.NilReturnBlock]||!returns[m.FinalReturnBlock]{t.Fatal("missing actual nil/final return")}
        places:=map[IRPlaceID]typedIRArchiveLocalIRPlace{}
        for _,row:=range local.PlaceRows{places[row.ID]=row}
        producers:=map[IRValueID]typedIRArchiveLocalIRInstruction{}
        stores:=map[typedIRArchiveMutationSite]typedIRArchiveLocalIRInstruction{}
        for _,row:=range local.InstructionRows{
            for _,v:=range row.Results{producers[v]=row}
            if row.Op=="store"{stores[typedIRArchiveMutationSite{row.Block,row.Index}]=row}
        }
        predicate:=producers[m.NilPredicate]
        if predicate.Op!="is_nil"||predicate.Token!="=="||predicate.Block!=m.GuardBlock||len(stores)!=len(fields){
            t.Fatal("different actual nil test/store inventory")
        }
        previous:=-1
        seen:=map[IRPlaceID]bool{}
        for i,row:=range m.Writes{
            store:=stores[typedIRArchiveMutationSite{row.StoreBlock,row.StoreIndex}]
            dest:=places[row.DestinationPlace]
            zero:=producers[row.ZeroValue]
            if row.Field!=fields[i]||row.GoType!=types[i]||row.FieldOrdinal!=ordinals[i]||!row.Source.Known||!row.Destination.Known||
                row.StoreBlock!=m.FinalReturnBlock||row.StoreIndex<=previous||row.ReceiverValue==0||row.StoredValue==0||
                seen[row.DestinationPlace]||dest.Kind!="field"||len(dest.Field)!=1||dest.Field[0]!=row.FieldOrdinal||
                store.Op!="store"||len(store.Places)!=1||store.Places[0]!=row.DestinationPlace||
                len(store.Inputs)!=1||store.Inputs[0]!=row.StoredValue||zero.Op!="const"||zero.ScalarConstant!="0"{
                t.Fatalf("different actual exact ordered mutation row %d: %+v",i,row)
            }
            seen[row.DestinationPlace]=true;previous=row.StoreIndex
            if i==0{
                if row.Kind!="scalar_zero"||row.SameSliceHeaderBase||row.PreviousPlace!=0||row.PreviousDescriptor!=0{
                    t.Fatal("different scalar zero assignment receipt")
                }
                if row.StoredValue!=row.ZeroValue{
                    converted:=producers[row.StoredValue]
                    if converted.Op!="convert"||len(converted.Inputs)!=1||converted.Inputs[0]!=row.ZeroValue{t.Fatal("different actual typed zero conversion")}
                }
            }else{
                view:=producers[row.StoredValue];old:=places[row.PreviousPlace];load:=producers[row.PreviousDescriptor]
                if row.Kind!="same_slice_zero_length"||!row.SameSliceHeaderBase||row.PreviousPlace==row.DestinationPlace||
                    !row.PreviousSource.Known||old.Kind!="field"||len(old.Field)!=1||old.Field[0]!=row.FieldOrdinal||
                    load.Op!="load"||len(load.Places)!=1||load.Places[0]!=row.PreviousPlace||
                    view.Op!="slice_view"||view.BoundMask!=2||len(view.Places)!=0||len(view.Inputs)!=2||
                    view.Inputs[0]!=row.PreviousDescriptor||view.Inputs[1]!=row.ZeroValue{
                    t.Fatalf("different same-field high-zero descriptor mutation: %+v",row)
                }
            }
        }
    }
    fields:=[]string{"Code","IDs","Entries","Arena"}
    types:=[]string{"uint8","[]uint32","[]example.test/base.ResetEntry","[]example.test/base.ResetValue"}
    ordinals:=[]int{1,2,3,4}
    verify(run("reset",owner+"Reset",false),fields,types,ordinals)
    verify(run("named-reset",named+"Reset",false),[]string{"Code","Values"},[]string{"example.test/base.NamedCount","example.test/base.NamedSlice"},[]int{0,1})
    // Preserve the independent source fragment checks before the
    // subsequent maintained native/Rust regression for both fixtures.
    verifyFragment:=func(local *typedIRArchiveDiagnosticLocalBodyReport,writes int,views int){
        t.Helper()
        fragment:=local.Fragment
        if fragment==nil||fragment.Status!="fragment_rendered"||fragment.Failure!=""||fragment.Receipt!=nil||
            fragment.MethodReceipt!=nil||fragment.SearchMethodReceipt!=nil||fragment.MutationMethodReceipt==nil{
            t.Fatalf("different actual private mutation fragment outcome: %+v",fragment)
        }
        r:=fragment.MutationMethodReceipt
        first,rest,ok:=strings.Cut(r.Rust,"\n")
        signature:="^pub fn "+regexp.QuoteMeta(r.RustSymbol)+`\(mut [A-Za-z_][A-Za-z0-9_]*: `+regexp.QuoteMeta(r.Receiver.RustType)+`\) -> \(\) \{$`
        if !ok||rest==""||!regexp.MustCompile(signature).MatchString(first)||!strings.HasPrefix(r.Receiver.RustType,"crate::go_memory::Ptr<")||
            len(r.Params)!=0||len(r.Results)!=0||r.Declaration!=*local.Declaration||r.StartupAuthority||r.ApplicationAuthority||
            !reflect.DeepEqual(r.Mutation,*local.MethodMutation)||len(r.Mutation.Writes)!=writes||
            r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||
            len(r.Records)==0||len(r.RuntimeAssets)==0||len(r.MetadataOnlyTypes)!=0||
            strings.Count(r.Rust,".view(")!=views||strings.Count(r.Rust,".store(")<writes{
            t.Fatalf("different exact checked private mutation source/ABI/assets: %+v",r)
        }
    }
    fragment:=run("reset-fragment",owner+"Reset",true)
    verify(fragment,fields,types,ordinals)
    verifyFragment(fragment,4,3)
    namedFragment:=run("named-reset-fragment",named+"Reset",true)
    verify(namedFragment,[]string{"Code","Values"},[]string{"example.test/base.NamedCount","example.test/base.NamedSlice"},[]int{0,1})
    verifyFragment(namedFragment,2,1)
    typedIRRunNeutralResetRuntime(t,work,source,fragment.Fragment.MutationMethodReceipt,namedFragment.Fragment.MutationMethodReceipt)
    for _,method:=range []string{"NoGuard","WrongGuard","WrongHigh","WrongFull","CrossField","Address","Backing","Duplicate","WrongZero"}{
        adjacent:=run(method,owner+method,false)
        if adjacent.Status!="refused"||adjacent.Failure==""||adjacent.MethodMutation!=nil||adjacent.StartupExpanded||adjacent.EmissionAuthority||
            adjacent.Blocks!=0||len(adjacent.InstructionRows)!=0||len(adjacent.PlaceRows)!=0||adjacent.Fragment!=nil{
            t.Fatalf("unproved adjacent receiver mutation acquired authority %s: %+v",method,adjacent)
        }
    }
}
