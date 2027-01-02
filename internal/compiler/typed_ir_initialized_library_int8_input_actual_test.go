package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "slices"
    "strings"
    "testing"
)

// Source-only actual checked initialized-library signed input fixture. The
// external native/Rust hosts are exact authored controls for a separate gate.
func typedIRInt8InputActualFixture(t *testing.T) string {
    t.Helper()
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized-library signed int8 input copy requires pinned source profile")
    }
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_int8_input")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","9b3d7deb474ddfb505e15ec01eac515192d2c165e2de0ad4de3e36fd3c0b11c8",51},
        {"lib/lib.go.txt","51798a936b1f900583b0ebd8c09953ba47ff272b1a278b659337672bff2eba68",1782},
        {"cmd/consumer/main.go.txt","f5a669426c7bca7830f15c1722de50b28d712d5be11bca1fe264ec554d2d740a",1536},
        {"consumer.rs","d403b03dc9b542ace7b6bca65ef874bd7ff8a286fa012782ebcf9b9006109430",1536},
        {"expected.stdout","95d9e5da4108c998ff59fb2697b9f19022c0a624f3d492208c927e79323314a3",121},
    }{
        b,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(b)!=row.size||typedIRManualDigest(b)!=row.sha{t.Fatal("different actual signed copy fixture",row.path,e)}
        if !strings.HasSuffix(row.path,".txt"){continue}
        target:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,b,0600);e!=nil{t.Fatal(e)}
    }
    return root
}
func TestTypedIRInitializedLibraryInt8InputSelectionActualSource(t *testing.T){
    root:=typedIRInt8InputActualFixture(t)
    selected:=[]string{"Inspect","Hold","Read"}
    for _,flag:=range []string{"","-tags=purego"}{
        flag:=flag
        t.Run("flags="+flag,func(t *testing.T){
            t.Setenv("GOFLAGS",flag)
            p,e:=loadTypedIR(root,"./lib","omit")
            if e!=nil||p==nil||p.Entry!=0||p.StockProfile==nil||p.StockProfile.GoFlags!=flag{t.Fatal("actual selected signed-copy library source profile",e)}
            for _,name:=range []string{"NoSigned","InspectByte","BadMixed","BadNamedElement","BadNamedSlice","BadInt16","BadFloat","BadString","BadPointer",
                "BadUnnamed","BadBlank","BadFloatResult","BadNamedResult","BadNoResult","BadMultiResult","BadSliceResult","BadErrorResult","BadVariadic","BadGeneric","Method","absent"}{
                if _,_,e=typedIRInitializedLibraryNamesWithInt8(p,nil,[]string{name});e==nil{t.Fatal("unsupported signed copy export admitted",name)}
            }
            for _,names:=range [][]string{{"Inspect","Inspect"},{""}}{
                if _,_,e=typedIRInitializedLibraryNamesWithInt8(p,nil,names);e==nil{t.Fatal("duplicate or empty signed selector admitted",names)}
            }
            if _,_,e=typedIRInitializedLibraryNames(p,[]string{"Inspect"});e==nil{t.Fatal("old scalar selector widened to signed slices")}
            if _,_,e=typedIRInitializedLibraryNames(p,nil,nil,[]string{"Inspect"});e==nil{t.Fatal("old byte selector widened to signed slices")}
            if _,_,e=typedIRInitializedLibraryNamesWithInt8(p,[]string{"NoSigned"},selected);e==nil{t.Fatal("mixed scalar/signed mode admitted")}
            if _,_,e=typedIRInitializedLibraryNamesWithInt8(p,nil,selected,nil,[]string{"InspectByte"});e==nil{t.Fatal("mixed byte/signed mode admitted")}
            if _,_,e=typedIRInitializedLibraryNamesWithInt8(p,nil,selected,nil,nil,[]string{"BadErrorResult"});e==nil{t.Fatal("mixed error/signed mode admitted")}
            profile:=*p.StockProfile
            profile.GoFlags="-tags=other"
            oldProfile:=p.StockProfile;p.StockProfile=&profile
            _,_,e=typedIRInitializedLibraryNamesWithInt8(p,nil,selected);p.StockProfile=oldProfile
            if e==nil{t.Fatal("forged other signed copy profile admitted")}
            plan,e:=prepareTypedIRInitializedLibraryWithInt8(p,nil,selected)
            if e!=nil||plan==nil||!slices.Equal(plan.int8InputNames,selected)||len(plan.roots)!=3{t.Fatal("actual signed copy selected roots",e)}
            positions:=[][]int{{0,2},{0},{0}}
            for i,row:=range plan.roots{
                if row.Name!=selected[i]||!row.Int8InputCopy||row.ByteInputCopy||row.ByteSnapshot||row.ByteErrorTuple||
                    len(row.byteInputParameters)!=0||!slices.Equal(row.int8InputParameters,positions[i]){
                    t.Fatal("actual ordered typed signed copy root",row.Name)
                }
            }
            if e=plan.recheck(p,plan.planner);e!=nil{t.Fatal("actual signed copy recheck",e)}
            forged:=*plan
            forged.roots=append([]typedIRInitializedLibraryRoot(nil),plan.roots...)
            forged.roots[0].int8InputParameters=[]int{2,0}
            if e=forged.recheck(p,plan.planner);e==nil{t.Fatal("forged same-typed signed input order admitted")}
            forged.roots[0]=plan.roots[0]
            forged.roots[0].Int8InputCopy=false
            if e=forged.recheck(p,plan.planner);e==nil{t.Fatal("forged signed input owner admitted")}
            forged.roots[0]=plan.roots[0]
            forged.int8InputNames=[]string{"Hold","Inspect","Read"}
            if e=forged.recheck(p,plan.planner);e==nil{t.Fatal("forged signed root ordering admitted")}
            // Swap actual distinct same-typed physical formal IDs, not just
            // the copied public-position receipt. Fresh source recheck must
            // reject types-alone equivalence before any file is published.
            frame:=plan.roots[0].frame
            originalFormals:=frame.Params
            frame.Params=append([]IRSymbolID(nil),originalFormals...)
            frame.Params[0],frame.Params[2]=frame.Params[2],frame.Params[0]
            reject:=plan.recheck(p,plan.planner)
            denied:=emitTypedIRInitializedLibrary(p,plan.planner,plan)
            frame.Params=originalFormals
            if reject==nil||!strings.Contains(reject.Error(),"actual signed int8 input copy formal object and ordinal")||
                denied==nil||len(p.Compiler.files)!=0{t.Fatal("swapped physical signed formal IDs admitted",reject,denied)}
            if e=plan.recheck(p,plan.planner);e!=nil{t.Fatal("restored signed formal IDs",e)}
            if len(p.Compiler.files)!=0{t.Fatal("prepublication signed source checks wrote files")}
            if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual selected signed copy source emission",e)}
            library:=string(p.Compiler.files["src/lib.rs"])
            for _,literal:=range []string{
                "pub fn copy_in_int8_Inspect(&mut self, arg_0: Option<&[i8]>, arg_1: i8, arg_2: Option<&[i8]>) -> i64",
                "pub fn copy_in_int8_Hold(&mut self, arg_0: Option<&[i8]>) -> i64",
                "pub fn copy_in_int8_Read(&mut self, arg_0: Option<&[i8]>) -> i64",
                "None => crate::go_memory::Slice::<i8>::default(), Some(values) => crate::go_memory::Slice::<i8>::literal(values.to_vec())",
            }{
                if !strings.Contains(library,literal){t.Fatal("missing actual signed public typed-copy API",literal)}
            }
            if strings.Count(library,"Some(values) => crate::go_memory::Slice::<i8>::literal(values.to_vec())")!=4||
                strings.Contains(library,"Option<&[u8]>")||strings.Contains(library,"pub mod ")||
                strings.Contains(library,"pub fn call_Inspect(")||strings.Contains(library,"pub fn copy_in_Inspect("){
                t.Fatal("different actual isolated signed copy boundary")
            }
            var receipt struct{
                Schema,Status,Element string
                Exports []struct{Name string;Parameters []int}
                RustInputCopied,PreservesNilEmpty,GoCallerMutationAliasPreserved,RustCapacityExposed,DistinctGoInputCopies bool
            }
            e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-int8-input-copies.json"],&receipt)
            if e!=nil||receipt.Schema!="go2rust-initialized-library-int8-input-copies/v1"||
                receipt.Status!="actual_checked_fresh_signed_int8_input_copy_emission_not_executed"||receipt.Element!="int8"||
                len(receipt.Exports)!=3||!receipt.RustInputCopied||!receipt.PreservesNilEmpty||
                receipt.GoCallerMutationAliasPreserved||receipt.RustCapacityExposed||!receipt.DistinctGoInputCopies{
                t.Fatal("different actual signed copy receipt",e)
            }
            for i,row:=range receipt.Exports{
                if row.Name!=selected[i]||!slices.Equal(row.Parameters,positions[i]){t.Fatal("different actual signed input receipt ordinal",row)}
            }
            if _,ok:=p.Compiler.files["go2rust-initialized-library-byte-input-copies.json"];ok{t.Fatal("signed selector produced old byte receipt")}
            if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
        })
    }
}
func TestTypedIRInitializedLibraryInt8InputPreservesByteSelection(t *testing.T){
    root:=typedIRInt8InputActualFixture(t)
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil{t.Fatal("actual old byte library source",e)}
    if _,_,e=typedIRInitializedLibraryNamesWithInt8(p,nil,[]string{"InspectByte"});e==nil{t.Fatal("signed mode admitted byte input")}
    plan,e:=prepareTypedIRInitializedLibrary(p,nil,nil,[]string{"InspectByte"})
    if e!=nil||plan==nil||len(plan.roots)!=1||plan.roots[0].Int8InputCopy||
        len(plan.roots[0].int8InputParameters)!=0||!plan.roots[0].ByteInputCopy||
        !slices.Equal(plan.roots[0].byteInputParameters,[]int{0,1}){
        t.Fatal("actual unchanged byte copy owner",e)
    }
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("actual old byte copy emission",e)}
    library:=string(p.Compiler.files["src/lib.rs"])
    if !strings.Contains(library,"pub fn copy_in_InspectByte(&mut self, arg_0: Option<&[u8]>, arg_1: Option<&[u8]>) -> i64")||
        strings.Contains(library,"copy_in_int8_")||strings.Contains(library,"Option<&[i8]>"){t.Fatal("different old byte method")}
    var receipt struct{
        Schema string
        Exports []struct{Name string;Parameters []int;ByteSnapshotResult bool}
        RustInputCopied,PreservesNilEmpty,GoCallerMutationAliasPreserved,RustCapacityExposed,DistinctGoInputCopies bool
    }
    e=json.Unmarshal(p.Compiler.files["go2rust-initialized-library-byte-input-copies.json"],&receipt)
    if e!=nil||receipt.Schema!="go2rust-initialized-library-byte-input-copies/v2"||len(receipt.Exports)!=1||
        receipt.Exports[0].Name!="InspectByte"||!slices.Equal(receipt.Exports[0].Parameters,[]int{0,1})||
        receipt.Exports[0].ByteSnapshotResult||!receipt.RustInputCopied||!receipt.PreservesNilEmpty||
        receipt.GoCallerMutationAliasPreserved||receipt.RustCapacityExposed||!receipt.DistinctGoInputCopies{
        t.Fatal("different old byte receipt",e)
    }
    if _,ok:=p.Compiler.files["go2rust-initialized-library-int8-input-copies.json"];ok{t.Fatal("old byte selector populated signed receipt")}
    if e=p.checkSourceSnapshot();e!=nil{t.Fatal(e)}
}

func TestTypedIRInitializedLibraryInt8InputRefusesForgedResourceOwner(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary resource copied-plan refusal requires pinned source profile")
    }
    // Reuse the actual existing valid resource factory/method source,
    // not a fabricated resource pointer or a fake signed carrier.
    fixture:=filepath.Join("..","..","testdata","typed_ir","ordinary_initialized_library_resource_handle")
    for _,row:=range []struct{path,sha string;size int}{
        {"go.mod.txt","8023fd67981bad456a2b3c48cddcacf15ab131e135b3356c0965a3d9d0b680af",43},
        {"lib/lib.go.txt","9d29121b0cf8c30cd74210dea3692cb1163dbc2d05919bdd9ecbae3667123470",905},
    }{
        b,e:=os.ReadFile(filepath.Join(fixture,filepath.FromSlash(row.path)))
        if e!=nil||len(b)!=row.size||typedIRManualDigest(b)!=row.sha{t.Fatal("different actual resource source for signed-copy refusal",row.path,e)}
        target:=filepath.Join(root,filepath.FromSlash(strings.TrimSuffix(row.path,".txt")))
        if e=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e=os.WriteFile(target,b,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,"./lib","omit")
    if e!=nil||p==nil{t.Fatal("actual resource library source",e)}
    plan,e:=prepareTypedIRInitializedLibraryResource(p,"Open",[]string{"Set","Read","Close","Epoch"})
    if e!=nil||plan==nil||plan.resource==nil||len(plan.int8InputNames)!=0||len(plan.roots)!=0{
        t.Fatal("actual unmixed resource plan",e)
    }
    for _,forged:=range []typedIRInitializedLibraryPlan{
        {program:plan.program,bindings:plan.bindings,planner:plan.planner,owner:plan.owner,resource:plan.resource,int8InputNames:[]string{"Forged"}},
        {program:plan.program,bindings:plan.bindings,planner:plan.planner,owner:plan.owner,resource:plan.resource,
            roots:[]typedIRInitializedLibraryRoot{{Name:"Forged",Int8InputCopy:true,int8InputParameters:[]int{0}}}},
    }{
        if e=forged.recheck(p,plan.planner);e==nil||!strings.Contains(e.Error(),"resource selection is separate from signed int8 input copy roots"){t.Fatal("forged resource signed selection admitted",e)}
        if e=emitTypedIRInitializedLibrary(p,plan.planner,&forged);e==nil||len(p.Compiler.files)!=0{t.Fatal("forged mixed resource produced output",e)}
    }
    if e=plan.recheck(p,plan.planner);e!=nil{t.Fatal("genuine resource selection changed",e)}
    if e=emitTypedIRInitializedLibrary(p,plan.planner,plan);e!=nil{t.Fatal("genuine resource emission changed",e)}
    if !strings.Contains(string(p.Compiler.files["src/lib.rs"]),"pub fn open_Open("){t.Fatal("actual old resource root absent")}
    if _,ok:=p.Compiler.files["go2rust-initialized-library-int8-input-copies.json"];ok{t.Fatal("resource selection emitted signed copy receipt")}
}
