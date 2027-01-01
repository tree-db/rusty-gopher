package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const typedIRExampleProofLibrary = `package library
var state = 1
func init(){ state++ }
func Value[T ~int](v T) T { return v + T(state) }
func unused(){ panic("not an original root") }
`
const typedIRExampleProofExternal = `package library_test
import ("fmt"; "example.invalid/example-proof/library")
func Example(){ fmt.Println("value", library.Value(6))
    // Output:
    // value 8
}
func Example_documentationOnly(){ fmt.Println("not a runnable example") }
`

func typedIRExampleProofFixture(t *testing.T, external string) string {
    t.Helper()
    root := t.TempDir()
    path := filepath.Join(root,"library")
    if err := os.Mkdir(path,0700); err != nil { t.Fatal(err) }
    for name, body := range map[string]string{
        "go.mod":"module example.invalid/example-proof\n\ngo 1.18\n",
        "library/library.go":typedIRExampleProofLibrary,
        "library/library_test.go":external,
    } {
        if err := os.WriteFile(filepath.Join(root,name),[]byte(body),0600); err != nil { t.Fatal(err) }
    }
    return root
}

func typedIRExampleProofProfile(t *testing.T) {
    t.Helper()
    typedIRMathPureTestProfile(t)
    for key,value := range map[string]string{
        "CGO_ENABLED":"0", "GOPROXY":"off", "GOSUMDB":"off", "GONOPROXY":"none",
        "GOVCS":"*:off", "GOFIPS140":"off", "GODEBUG":"", "GOCACHEPROG":"",
    } { t.Setenv(key,value) }
}

func TestTypedIRExampleExplicitDisabledGOENV(t *testing.T) {
    cases := []struct{env []string; effective string; want bool}{
        {[]string{"GOPROXY=off","GOENV=off","GOFLAGS="},"",true},
        {[]string{"GOENV=off"},"off",false},
        {[]string{"GOENV=off"},"/tmp/actual-config",false},
        {[]string{"GOFLAGS="},"",false},
        {[]string{"GOENV="},"",false},
        {[]string{"GOENV=/tmp/config"},"",false},
        {[]string{"GOENV=off","GOENV=off"},"",false},
        {[]string{"GOENV=/tmp/config","GOENV=off"},"",false},
    }
    for i, tc := range cases {
        if got := typedIRExampleGOENVDisabled(tc.env, tc.effective); got != tc.want {
            t.Fatalf("different explicit/effective GOENV receipt %d: %t",i,got)
        }
    }
}

func TestTypedIRExampleActualExternalSourceRoot(t *testing.T) {
    typedIRExampleProofProfile(t)
    dir := typedIRExampleProofFixture(t,typedIRExampleProofExternal)
    p, err := loadTypedIR(dir,"./library",typedIRExampleSourceProofMode)
    if err != nil { t.Fatal(err) }
    r := p.exampleSourceRoot
    if r == nil || !p.exampleSourceProofMode || r.name != "Example" || r.expected != "value 8\n" ||
        len(p.Packages) != 3 || len(p.Files) != 3 || r.owner.Type.Name() != "library_test" ||
        r.owner.ForTest != "example.invalid/example-proof/library" ||
        r.owner.Type.Path() != "example.invalid/example-proof/library_test" ||
        r.metadataID != "example.invalid/example-proof/library_test [example.invalid/example-proof/library.test]" ||
        p.Files[r.file].Path != "library/library_test.go" || p.TestingPackage != nil ||
        p.TestingType != nil || len(p.TestRoots) != 0 || p.Entry != 0 {
        t.Fatalf("different actual external Example source root: %#v",r)
    }
    // This must take the real root-directed graph path, never the
    // old no-entry library fallback or an invented Test(*testing.T).
    b, err := prepareTypedIRReachableFunctions(p)
    if err != nil { t.Fatal(err) }
    if err := lowerTypedIRInstances(p,b); err != nil { t.Fatal(err) }
    if err := verifyTypedIR(p); err != nil { t.Fatal(err) }

    var library *Package
    var retainedInit *IRPackage
    for i := 1; i < len(p.Packages); i++ {
        k := &p.Packages[i]
        if k.Path == "example.invalid/example-proof/library" {
            library, retainedInit = k.Source, k
        }
    }
    if library == nil || retainedInit == nil || len(retainedInit.InitOrder) != 1 ||
        retainedInit.InitFunction == 0 || len(retainedInit.InitFuncs) != 1 ||
        p.Function(retainedInit.InitFunction) == nil || p.Function(retainedInit.InitFuncs[0]) == nil {
        t.Fatal("actual source package startup roots were detached")
    }
    origin := library.Type.Scope().Lookup("Value").(*types.Func)
    id, ok := b.Graph.concreteOrigin(origin,[]types.Type{types.Typ[types.Int]})
    if !ok || b.Graph.Instance(id).Origin != origin { t.Fatal("missing actual concrete generic instance from Example") }
    if _, ok := b.Graph.concreteOrigin(library.Type.Scope().Lookup("unused").(*types.Func),nil); ok {
        t.Fatal("private Example reached unentered library fallback")
    }
    if _, ok := b.Graph.concreteOrigin(r.owner.Type.Scope().Lookup("Example_documentationOnly").(*types.Func),nil); ok {
        t.Fatal("private Example counted documentation without Output")
    }

    inv, err := collectTypedIRInterfaceInventory(p,b)
    if err != nil { t.Fatal(err) }
    locals, err := inv.localRoots()
    if err != nil || len(locals) != 0 { t.Fatalf("unexpected local method demand: %v %v",locals,err) }
    q, err := inv.finish()
    if err != nil { t.Fatal(err) }
    dynamic, err := q.dynamicMethodRoots()
    if err != nil || len(dynamic) != 0 { t.Fatalf("unexpected dynamic method demand: %v %v",dynamic,err) }
    if err := q.bindDynamicMethods(b); err != nil { t.Fatal(err) }
    if err := verifyTypedIR(p); err != nil { t.Fatal(err) }

    // Inspect actual canonical direct Println and its unchanged packed
    // formatter domain. No stock phase or rendering is invoked.
    f := p.Function(r.symbol)
    prints := 0
    for _, block := range f.Blocks[1:] {
        for _, op := range block.Instrs {
            if op.Op != IRCall { continue }
            plan, err := q.standardInterfaceCall(op.Symbol)
            if err != nil { t.Fatal(err) }
            if plan == nil { continue }
            if plan.kind != typedIRStdPrintln || len(op.Inputs) != 1 || len(op.Results) != 0 || op.Callee != 0 {
                t.Fatal("different actual ordinary Example formatter call")
            }
            actual := p.Symbols[op.Symbol].Object.(*types.Func)
            if actual.Pkg().Path() != "fmt" || actual.Pkg().Scope().Lookup("Println") != actual ||
                !p.StockPaths["fmt"] {
                t.Fatal("missing canonical selected formatter declaration")
            }
            if _, ok := q.fmtPieces[typedIRFmtSite{fn:f,format:0,pack:op.Inputs[0],symbol:op.Symbol}]; !ok {
                t.Fatal("missing actual unchanged formatter pack proof")
            }
            prints++
        }
    }
    if prints != 1 || q.stock != nil || len(p.Compiler.files) != 0 {
        t.Fatal("private Example lost exact print call or acquired stock/emission authority")
    }
    if err := emitTypedIR(p,q); err == nil || !strings.Contains(err.Error(),"private Example source proof cannot emit") || len(p.Compiler.files) != 0 {
        t.Fatal("private Example accidentally entered ordinary emitter",err)
    }

    // Detached witnesses from *same actual program* must not bind a
    // different current source, symbol, or profile.
    oldExpected, oldFile, oldSymbol := r.expected, r.file, r.symbol
    r.expected = "different\n"
    if err := verifyTypedIR(p); err == nil || !strings.Contains(err.Error(),"different current original Example source/expectation") {
        t.Fatal("changed expected comment was accepted",err)
    }
    r.expected = oldExpected
    r.file = retainedInit.Files[0]
    if err := verifyTypedIR(p); err == nil { t.Fatal("changed physical root file accepted") }
    r.file = oldFile
    r.symbol = retainedInit.InitFuncs[0]
    if err := verifyTypedIR(p); err == nil { t.Fatal("same-signature different original function accepted") }
    r.symbol = oldSymbol
    p.TestingPackage = types.NewPackage("testing","testing")
    if err := verifyTypedIR(p); err == nil { t.Fatal("copied testing profile accepted") }
    p.TestingPackage = nil
    p.exampleSourceRoot = nil
    if err := verifyTypedIR(p); err == nil { t.Fatal("missing root receipt accepted") }
    if err := emitTypedIR(p,q); err == nil || !strings.Contains(err.Error(),"private Example source proof cannot emit") {
        t.Fatal("source-mode-only receipt escaped rendering refusal",err)
    }
    p.exampleSourceRoot = r
    if err := verifyTypedIR(p); err != nil { t.Fatal("restored exact Example",err) }
    if len(p.Compiler.files) != 0 { t.Fatal("proof created Rust output") }
}

func TestTypedIRExampleSourceRootRefusals(t *testing.T) {
    typedIRExampleProofProfile(t)
    t.Run("enabled-private-empty-config",func(t *testing.T){
        config := filepath.Join(t.TempDir(),"go-env")
        if err := os.WriteFile(config, nil, 0600); err != nil { t.Fatal(err) }
        t.Setenv("GOENV",config)
        root := typedIRExampleProofFixture(t,typedIRExampleProofExternal)
        p, err := loadTypedIR(root,"./library",typedIRExampleSourceProofMode)
        if err == nil || p != nil || !strings.Contains(err.Error(),"requires pinned ordinary local Go profile") {
            t.Fatalf("different actual enabled GOENV source-profile refusal: p=%v err=%v",p!=nil,err)
        }
    })
    for _, tc := range []struct{name,body,reason string}{
        {"unordered",strings.Replace(typedIRExampleProofExternal,"// Output:","// Unordered output:",1),"exactly one ordered runnable"},
        {"duplicate",typedIRExampleProofExternal+"\nfunc Example_again(){ fmt.Println(1)\n// Output: 1\n}\n","exactly one ordered runnable"},
        {"ordinary-call",typedIRExampleProofExternal+"\nfunc unused(){ Example() }\n","referenced as an ordinary function"},
    } {
        t.Run(tc.name,func(t *testing.T){
            root := typedIRExampleProofFixture(t,tc.body)
            p, err := loadTypedIR(root,"./library",typedIRExampleSourceProofMode)
            if err == nil || p != nil || !strings.Contains(err.Error(),tc.reason) {
                t.Fatalf("different source-first refusal: p=%v err=%v",p!=nil,err)
            }
        })
    }
    root := typedIRExampleProofFixture(t,typedIRExampleProofExternal)
    // Same-package original files are an actual distinct selection, not
    // a test mode that can be silently mixed with this first external cut.
    if err := os.WriteFile(filepath.Join(root,"library","internal_test.go"),[]byte("package library\nfunc unusedTestHelper(){}\n"),0600); err != nil { t.Fatal(err) }
    p, err := loadTypedIR(root,"./library",typedIRExampleSourceProofMode)
    if err == nil || p != nil || !strings.Contains(err.Error(),"one actual external original test file") {
        t.Fatalf("different same-package selection refusal: p=%v err=%v",p!=nil,err)
    }
}
