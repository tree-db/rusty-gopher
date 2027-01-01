package compiler

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// The only initial private entry to the capture renderer. Normal public
// Run, source proof mode and all ordinary emit callers remain unchanged.
// The observed fmt-transitive startup is a real current registered
// action even when no source imports iter directly. Exercise the same
// candidate on copied/missing action receipts, never start a render.
func typedIRPrivateExampleCheckStartupControls(p *IRProgram,q *typedIRInterfacePlanner,capture *typedIRExampleCapturePlan)error{
    actual:=q.stock.iterStartup
    if actual==nil||capture.iter!=actual||len(actual.due)==0||len(p.InitPackages)<2{
        return fmt.Errorf("actual private Example lacks the expected transitive iter action")
    }
    if _,_,err:=typedIRExampleIterAction(p,q,[]typedIRStockStartupAction{nil});err==nil||
        !strings.Contains(err.Error(),"different private Example iter startup action owner"){
        return fmt.Errorf("unowned copied startup action was not rejected: %v",err)
    }
    q.stock.iterStartup=nil
    missing:=capture.recheck(p,q)
    q.stock.iterStartup=actual
    if missing==nil||!strings.Contains(missing.Error(),"missing exact private Example iter startup action"){
        return fmt.Errorf("missing startup action was not rejected: %v",missing)
    }
    if err:=capture.recheck(p,q);err!=nil{return err}
    originalDue:=actual.due
    actual.due=append([]IRPackageID(nil),originalDue...)
    replacement:=IRPackageID(0)
    for _,id:=range p.InitPackages{if id!=originalDue[0]{replacement=id;break}}
    if replacement==0{actual.due=originalDue;return fmt.Errorf("missing distinct actual initialization owner")}
    actual.due[0]=replacement
    wrongDue:=capture.recheck(p,q)
    actual.due=originalDue
    if wrongDue==nil||!strings.Contains(wrongDue.Error(),"different private Example iter startup due order"){
        return fmt.Errorf("stale startup due boundary was not rejected: %v",wrongDue)
    }
    if err:=capture.recheck(p,q);err!=nil{return err}
    order:=p.InitPackages
    p.InitPackages=append([]IRPackageID(nil),order...)
    p.InitPackages[0],p.InitPackages[1]=p.InitPackages[1],p.InitPackages[0]
    wrongOrder:=capture.recheck(p,q)
    p.InitPackages=order
    if wrongOrder==nil||!strings.Contains(wrongOrder.Error(),"different finalized private Example initialization order")||
        capture.started||capture.startupWritten||len(p.Compiler.files)!=0{
        return fmt.Errorf("stale initialization order acquired emission: %v",wrongOrder)
    }
    return capture.recheck(p,q)
}

func typedIRExampleRequireIterStartup(t *testing.T,out,pkg string){
    t.Helper()
    body,err:=os.ReadFile(filepath.Join(out,"src","go_example_main.rs"))
    if err!=nil{t.Fatal(err)}
    const startup="    crate::go_iter_startup::initialize();\n"
    const run="    crate::go_typed_example::run(|| "
    if strings.Count(string(body),startup)!=1||strings.Count(string(body),run)!=1||
        strings.Index(string(body),startup)>=strings.Index(string(body),run){
        t.Fatal("actual private Example must execute the ordinary iter action exactly once before capture")
    }
    asset,err:=os.ReadFile(filepath.Join(out,"src","go_iter_startup.rs"))
    if err!=nil||!strings.Contains(string(asset),"GOEXIT_PANIC_VALUE")||
        !strings.Contains(string(asset),"crate::go_memory::Ptr::new(0i64)"){t.Fatal("missing actual iter initializer asset",err)}
    raw,err:=os.ReadFile(filepath.Join(out,"go2rust-stock-iter-init.json"))
    if err!=nil{t.Fatal(err)}
    var receipt struct{
        Package,PrivateVar,Initializer string
        DuePackages,SelectedProviderDependencies []string
        PayloadType,InterfaceType IRTypeID
        SourcePins map[string]string
    }
    if err:=json.Unmarshal(raw,&receipt);err!=nil{t.Fatal(err)}
    if receipt.Package!="iter"||receipt.PrivateVar!="goexitPanicValue"||receipt.Initializer!="new(int) boxed into any"||
        receipt.PayloadType==0||receipt.InterfaceType==0||len(receipt.DuePackages)!=1||receipt.DuePackages[0]!=pkg||
        len(receipt.SelectedProviderDependencies)!=0||
        receipt.SourcePins["iter.go"]!="ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019"{
        t.Fatal("different exact actual private Example iter action receipt",receipt)
    }
}

func typedIRPrivateExampleEmitForTest(p *IRProgram,out string)(error){
    if p==nil||p.exampleCapture!=nil||p.exampleSourceRoot==nil{return fmt.Errorf("missing private verified Example source root")}
    dst,err:=typedIRSelectedSourceOutput(p.Compiler.root,out)
    if err!=nil||dst!=out{return fmt.Errorf("different fresh private Example output: %v",err)}
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil{return err}
    if q==nil||stock==nil||q.stock!=stock{return fmt.Errorf("missing actual ordinary stock transaction")}
    capture,err:=buildTypedIRExampleCapture(p,q)
    if err!=nil{return err}
    p.exampleCapture=capture
    defer func(){p.exampleCapture=nil}()
    if err:=typedIRPrivateExampleCheckStartupControls(p,q,capture);err!=nil{return err}
    // Lose an actual already checked formatter site while retaining the
    // same body, root and stock transaction: no render or file may escape.
    for site:=range capture.sites{
        row,ok:=q.fmtPieces[site]
        if !ok{return fmt.Errorf("missing initial private Example formatter site")}
        delete(q.fmtPieces,site)
        rejected:=emitTypedIR(p,q)
        q.fmtPieces[site]=row
        if rejected==nil||capture.started||len(p.Compiler.files)!=0{
            return fmt.Errorf("stale private Example formatter site acquired emission")
        }
        break
    }
    if err:=emitTypedIR(p,q);err!=nil{return err}
    if err:=capture.recheck(p,q);err!=nil{return err}
    if !capture.started||!capture.finished||len(capture.emitted)!=len(capture.sites){
        return fmt.Errorf("incomplete actual private Example capture emission")
    }
    if err:=p.exampleSourceRoot.rejoinConcrete(p);err!=nil{return err}
    if err:=p.checkSourceSnapshot();err!=nil{return err}
    return p.Compiler.publishFilesChecked(out,"none",func()error{
        if p.exampleCapture!=capture||!capture.finished||q.stock!=stock||!stock.matches(p,q){
            return fmt.Errorf("private Example publication lost sealed render")
        }
        if err:=capture.recheck(p,q);err!=nil{return err}
        if err:=p.exampleSourceRoot.rejoinConcrete(p);err!=nil{return err}
        if err:=p.checkSourceSnapshot();err!=nil{return err}
        checked,err:=typedIRSelectedSourceOutput(p.Compiler.root,out)
        if err!=nil||checked!=out{return fmt.Errorf("different fresh private Example output during staging")}
        return nil
    })
}

func TestTypedIRExamplePrivateCaptureNeutral(t *testing.T){
    typedIRExampleProofProfile(t)
    noInit:=`package library
func Value[T ~int](v T) T {return v+T(2)}
func unused(){panic("not an original root")}
`
    for _,tc:=range []struct{name,library,external,reason string;want bool}{
        {"positive",noInit,typedIRExampleProofExternal,"",true},
        // The actual original source proof retained the eager startup,
        // but the first capture renderer does not yet own this distinction.
        {"eager-startup",typedIRExampleProofLibrary,typedIRExampleProofExternal,"private Example capture does not represent a source initializer",false},
        {"unsupported-output",noInit,strings.Replace(typedIRExampleProofExternal,"fmt.Println(\"value\", library.Value(6))","fmt.Printf(\"%s %d\\n\", \"value\", library.Value(6))",1),"private Example capture has non-Println stock source use",false},
    }{
        t.Run(tc.name,func(t *testing.T){
            root:=typedIRExampleProofFixture(t,tc.external)
            if tc.library!=typedIRExampleProofLibrary{
                if err:=os.WriteFile(filepath.Join(root,"library","library.go"),[]byte(tc.library),0600);err!=nil{t.Fatal(err)}
            }
            p,err:=loadTypedIR(root,"./library",typedIRExampleSourceProofMode)
            if err!=nil{t.Fatal(err)}
            out:=filepath.Join(t.TempDir(),"crate")
            err=typedIRPrivateExampleEmitForTest(p,out)
            if !tc.want{
                if err==nil||!strings.Contains(err.Error(),tc.reason){t.Fatalf("unexpected capture refusal: %v",err)}
                if _,e:=os.Lstat(out);!os.IsNotExist(e){t.Fatal("refused capture output exists",e)}
                t.Logf("actual private capture refusal: %v",err)
                return
            }
            if err!=nil{t.Fatal(err)}
            cargo,err:=os.ReadFile(filepath.Join(out,"Cargo.toml"))
            if err!=nil||!strings.Contains(string(cargo),"name = \"original_go_example\"")||
                !strings.Contains(string(cargo),"harness = false"){t.Fatal("missing private original Example cargo target",err)}
            raw,err:=os.ReadFile(filepath.Join(out,"src","go_example_main.rs"))
            if err!=nil||!strings.Contains(string(raw),"go_typed_example::run(||")||
                len(p.TestRoots)!=0||p.TestingType!=nil||p.TestingPackage!=nil{t.Fatal("different actual typed Example root",err)}
            if _,err:=os.Lstat(filepath.Join(out,"go2rust-original-test-roots.json"));!os.IsNotExist(err){t.Fatal("incorrect original Test root claim",err)}
            typedIRExampleRequireIterStartup(t,out,p.Packages[p.exampleSourceRoot.pkg].Path)
        })
    }
}
