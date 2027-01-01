package compiler

import (
    "bytes"
    "crypto/sha256"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRRecursiveCallableModuleOnlyComposition(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    p:=readableStraightActualSource(t,typedIRConcreteGenericRecursiveObservable)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil{t.Fatal(err)}
    b:=q.familyBindings
    if p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||p.readableModulePlan!=nil{
        t.Fatal("different ordinary starting layout")
    }
    legacyPlan,err:=prepareTypedIRRecursiveCallables(p,b)
    if err!=nil||legacyPlan==nil||len(legacyPlan.members)!=2{t.Fatal("missing two actual legacy concrete callable carriers",err)}
    legacy,err:=(irRustEmitter{p:p,recursiveCallables:legacyPlan}).recursiveCallableModule()
    if err!=nil||strings.Count(legacy,"pub struct RecursiveCallable_")!=2{t.Fatal("legacy recursive callable renderer",err)}

    p.Compiler.typedIRReadableModules=true
    if plan,e:=prepareTypedIRRecursiveCallables(p,b);e==nil||plan!=nil{t.Fatal("module flag alone owns no naming transaction",e)}
    owner,err:=newTypedIRReadableModuleEmission(p,b);if err!=nil{t.Fatal(err)}
    p.readableModulePlan=owner.plan
    r,err:=prepareTypedIRRecursiveCallables(p,b)
    if err!=nil||r==nil||r.moduleLayout!=owner.plan||len(r.members)!=2{t.Fatal("different bound module-only callable proof",err)}
    e:=irRustEmitter{p:p,recursiveCallables:r}
    intact,err:=e.recursiveCallableModule()
    if err!=nil||intact!=legacy{t.Fatal("missing exact module-only carrier",err)}

    // Exact package/file/alias bytes still match, and the underlying
    // checked IR still verifies. A different naming transaction is not
    // entitled to reuse the old callable plan at final module building.
    old:=p.readableModulePlan
    replaced:=*old
    p.readableModulePlan=&replaced
    if verifyTypedIR(p)!=nil{t.Fatal("copied transaction unexpectedly changed ordinary IR")}
    if got,bad:=e.recursiveCallableModule();bad==nil||got!=""{t.Fatal("stale naming transaction reused",bad)}
    p.readableModulePlan=old
    again,err:=e.recursiveCallableModule()
    if err!=nil||again!=intact{t.Fatal("restored exact naming transaction lost",err)}

    p.Compiler.typedIRReadableLocals=true
    if plan,bad:=prepareTypedIRRecursiveCallables(p,b);bad==nil||plan!=nil{t.Fatal("module naming broadened into readable locals",bad)}
    p.Compiler.typedIRReadableLocals=false
    p.readableModulePlan=nil
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("full ordinary readable-module emission",err)}
    if p.readableModulePlan!=nil||!bytes.HasSuffix(p.Compiler.files["src/go_memory_types.rs"],[]byte(legacy)){
        t.Fatal("readable module-only path changed nominal storage ABI or leaked its plan")
    }
}

func typedIRRecursiveCallableOfficialIssue51832(t *testing.T) map[string]string {
    t.Helper()
    const module="module example.test/official-issue51832\n\ngo 1.23\n"
    const blob="c325ae6c2e855d9a954f6bb5a0656fc97023838e"
    const sha="e47253b7679afdf6caa0d7cacc46d88fe6f93f33b2cf54770c1e9b6098dd2aab"
    raw:=[]byte(typedIRConcreteGenericRecursiveOriginal)
    if runtime.Version()!="go1.26.3"||len(raw)!=359||fmt.Sprintf("%x",sha256.Sum256(raw))!=sha{t.Fatal("different exact official issue51832 input")}
    upstream,err:=typedIRReadableOfficialSourceRead(filepath.Join(runtime.GOROOT(),"test","typeparam","issue51832.go"),blob)
    if err==nil {
        if !bytes.Equal(upstream,raw){t.Fatal("different installed official issue51832 input")}
    } else if !os.IsNotExist(err) {t.Fatal("could not attest installed issue51832 input",err)}
    return map[string]string{"go.mod":module,"main.go":string(raw)}
}

func TestTypedIRRecursiveCallableModuleOnlyCurrentCLI(t *testing.T) {
    for _,row:=range []struct{name,alias,source,stderr string;original bool}{
        {"official-issue51832","official_issue51832","","",true},
        {"typed-recursive-observable","typed_recursive_observable",typedIRConcreteGenericRecursiveObservable,"1\n2\na\nb\ntrue true\n",false},
    }{t.Run(row.name,func(t *testing.T){
        module:="example.test/"+row.name
        fixture:=typedIRReadableNamingParityFixture{
            layout:"readable-modules",aliases:map[string]string{module:row.alias},
            packages:map[string]string{"main.go":module},expectedStderr:row.stderr,
            verifySources:func(t *testing.T,readFile func(string,string)[]byte,legacy,readable string){
                t.Helper()
                a,b:=readFile(legacy,"src/go_memory_types.rs"),readFile(readable,"src/go_memory_types.rs")
                if !bytes.Equal(a,b)||bytes.Count(a,[]byte("pub struct RecursiveCallable_"))!=2{
                    t.Fatal("different actual nominal callable carriers under module naming")
                }
                original,pretty:=readFile(legacy,"src/go/main.rs"),readFile(readable,"src/go/main.rs")
                old,now:=[]byte("crate::ir_pkg_1_g_main::"),[]byte("crate::"+row.alias+"::")
                if !bytes.Contains(original,old)||!bytes.Contains(pretty,now)||
                    !bytes.Equal(bytes.ReplaceAll(original,old,now),pretty){
                    t.Fatal("different actual callable counterpart beyond its package alias")
                }
            },
        }
        if row.original{fixture.sourceLoader=typedIRRecursiveCallableOfficialIssue51832}else{
            fixture.source=map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":row.source}
        }
        typedIRReadableNamingCurrentCLIParity(t,fixture)
    })}
}
