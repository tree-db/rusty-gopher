package compiler

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// The only initial private entry to the capture renderer. Normal public
// Run, source proof mode and all ordinary emit callers remain unchanged.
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
        })
    }
}
