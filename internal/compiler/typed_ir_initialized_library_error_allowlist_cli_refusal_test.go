package compiler

import (
    "encoding/json"
    "os"
    "os/exec"
    "path/filepath"
    "strings"
    "testing"
)

// Isolate the real production CLI parser/dispatcher in a test process;
// the executable entry point in cli.go calls this exact Run function.
// No Rust output is built or run for these source-only adverse cases.
func TestTypedIRInitializedLibraryErrorCLIRefusalChild(t *testing.T){
    if os.Getenv("RG_INITIALIZED_LIBRARY_ERROR_REFUSAL_CHILD")!="1"{return}
    for j,arg:=range os.Args{
        if arg=="--"{
            os.Args=append([]string{"go2rust"},os.Args[j+1:]...)
            if status:=Run();status!=0{os.Exit(status)}
            return
        }
    }
    t.Fatal("missing exact isolated production CLI arguments")
}
func TestTypedIRInitializedLibraryErrorOperationAllowlistCLI(t *testing.T){
    root:=t.TempDir()
    raw,e:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if e!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||
        env.GOARCH!="amd64"||env.GOFLAGS!=""||env.GOEXPERIMENT!=""{
        t.Skip("ordinary initialized-library error CLI source proof requires pinned source profile")
    }
    source:=filepath.Join(root,"source")
    if e=os.Mkdir(source,0700);e!=nil{t.Fatal(e)}
    if e=os.WriteFile(filepath.Join(source,"go.mod"),[]byte("module example.test/libraryerrorrefusal\n\ngo 1.23\n"),0600);e!=nil{t.Fatal(e)}
    // Both negative functions are valid ordinary Go. The Good root
    // retains the independently supported local initializer and Is
    // operation; only the newly selected unsupported operation differs.
    const body=`package lib
import "errors"
var sentinel=errors.New("initialized")
func Good() bool { return errors.Is(sentinel,sentinel) }
func BadNew() bool {
    fresh:=errors.New("outside initializer")
    return errors.Is(fresh,sentinel)
}
func BadUnwrap() bool { return errors.Unwrap(sentinel)==nil }
`
    if e=os.WriteFile(filepath.Join(source,"lib.go"),[]byte(body),0600);e!=nil{t.Fatal(e)}
    binary,e:=os.Executable();if e!=nil{t.Fatal(e)}
    // Positive control on the same untouched source: select only the
    // valid root, retain the initialized error identity/Is provider,
    // and verify actual emitted source without building or running it.
    valid:=filepath.Join(root,"valid")
    positive:=exec.Command(binary,"-test.run=^TestTypedIRInitializedLibraryErrorCLIRefusalChild$","--","translate",
        "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none",
        "--initialized-library-export","Good","--out",valid)
    positive.Env=append(os.Environ(),"RG_INITIALIZED_LIBRARY_ERROR_REFUSAL_CHILD=1")
    if raw,e:=positive.CombinedOutput();e!=nil{t.Fatalf("actual valid initialized error CLI source control: %s %v",raw,e)}
    proof,e:=os.ReadFile(filepath.Join(valid,"go2rust-initialized-library-errors.json"))
    var receipt struct{
        CanonicalPackage string
        LocalInitializers []struct{Variable string}
        CanonicalIsCalls int
    }
    if e!=nil||json.Unmarshal(proof,&receipt)!=nil||receipt.CanonicalPackage!="errors"||
        len(receipt.LocalInitializers)!=1||receipt.LocalInitializers[0].Variable!="sentinel"||receipt.CanonicalIsCalls!=1{
        t.Fatal("actual valid initialized error source receipt",e)
    }
    for _,name:=range []string{"BadNew","BadUnwrap"}{
        t.Run(name,func(t *testing.T){
            out:=filepath.Join(root,"refused-"+name)
            cmd:=exec.Command(binary,"-test.run=^TestTypedIRInitializedLibraryErrorCLIRefusalChild$","--","translate",
                "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none",
                "--initialized-library-export","Good","--initialized-library-export",name,"--out",out)
            cmd.Env=append(os.Environ(),"RG_INITIALIZED_LIBRARY_ERROR_REFUSAL_CHILD=1")
            raw,e:=cmd.CombinedOutput()
            status,ok:=e.(*exec.ExitError)
            var refusal Reject
            if !ok||status.ExitCode()!=2||json.Unmarshal(raw,&refusal)!=nil||
                refusal.Code!="typed-ir-unsupported"||
                !strings.Contains(refusal.Detail,"only exact initialized text-error roots and actual canonical errors.Is"){
                t.Fatalf("actual unsupported selected canonical error operation did not fail closed: %s %v",raw,e)
            }
            if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("unsupported initialized library output was published")}
        })
    }
}
