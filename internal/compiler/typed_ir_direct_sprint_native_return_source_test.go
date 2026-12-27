package compiler

import (
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// Independent composed ordinary source proof. No application or Rust
// compilation here. The private direct Sprint scalar pack cannot alias
// the existing native returned NumError through an opaque operation.
func TestTypedIRDirectSprintNativeReturnedClosedEffects(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    prefix:=`package main
import ("fmt";"strconv")
func parse(){
    _,err:=strconv.ParseUint("not-a-number",10,64)
    fmt.Println(err)
}
`
    positive:=prefix+`func scalar(){fmt.Print(9);println(fmt.Sprint(4,"",5))}
func main(){parse();scalar()}
`
    load:=func(source string)*IRProgram{
        t.Helper()
        dir:=t.TempDir()
        for name,data:=range map[string]string{"go.mod":"module example.test/ordinary-sprint-native-return\n\ngo 1.23\n","main.go":source}{
            if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
        }
        p,err:=loadTypedIR(dir,".","omit")
        if err!=nil||p==nil{t.Fatal("actual checked composed source",err)}
        return p
    }
    p:=load(positive)
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||q.stock==nil||!q.stock.matches(p,q)||q.nativeReturned==nil||q.nativeNumError==nil{
        t.Fatal("actual composed ordinary native returned family and direct Sprint",err)
    }
    pkg:=p.SourcePackage(p.Function(p.Entry).Package)
    if pkg==nil||pkg.Type==nil{t.Fatal("missing actual composed source owner")}
    var fmtPkg,strconvPkg *types.Package
    for _,dep:=range pkg.Type.Imports(){switch dep.Path(){case "fmt":fmtPkg=dep;case "strconv":strconvPkg=dep}}
    if fmtPkg==nil||strconvPkg==nil||!q.ownsStandardImport(pkg.Type,fmtPkg){t.Fatal("actual canonical source import owners")}
    parse,ok:=strconvPkg.Scope().Lookup("ParseUint").(*types.Func)
    sprint,yes:=fmtPkg.Scope().Lookup("Sprint").(*types.Func)
    if !ok||!yes||q.nativeNumError.parse!=parse||len(q.nativeReturned.receipts)!=1{
        t.Fatal("actual canonical native returned family receipt")
    }
    receipt:=q.nativeReturned.receipts[0]
    if receipt==nil||receipt.ordinal!=1||receipt.actual.Op!=IRCall||receipt.actual.Symbol==0||
        int(receipt.actual.Symbol)>=len(p.Symbols)||p.Symbols[receipt.actual.Symbol].Object!=parse||
        receipt.source!=pkg.Type||q.nativeReturned.sites[receipt.site]!=receipt{
        t.Fatal("actual original ParseUint error result custody")
    }
    print,println,sprints:=0,0,0
    phase:=newTypedIRDirectSprintPhase(q)
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,i:=range block.Instrs{
        if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
        obj:=p.Symbols[i.Symbol].Object
        if obj==fmtPkg.Scope().Lookup("Print"){print++}
        if obj==fmtPkg.Scope().Lookup("Println"){println++}
        if obj!=sprint{continue}
        sprints++
        plan,e:=q.standardInterfaceCall(i.Symbol)
        if e!=nil||plan==nil||plan.kind!=typedIRStdSprint||!q.directSprintSiteWithPhase(f,i,phase){t.Fatal("actual separate direct scalar Sprint site",e)}
        proof,e:=phase.domain(q,f,plan)
        if e!=nil||proof.directSprintPack(i)!=nil{t.Fatal("actual private scalar-only pack",e)}
    }}}
    if print!=1||println!=1||sprints!=1{t.Fatal("different actual composed site roster",print,println,sprints)}
    if err:=typedIRNativeReturnedClosedEffects(q);err!=nil{t.Fatal("actual final closed effects",err)}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual composed ordinary source emission",err)}
    actual:=string(p.Compiler.files["src/go/main.rs"])
    if !strings.Contains(actual,"crate::go_parse_uint_core::parse_uint(")||
        strings.Count(actual,"crate::go_interface_std::print_discard(")!=2||
        strings.Count(actual,"crate::go_interface_std::print_bytes(")!=1{
        t.Fatal("actual native ParseUint, old Print/Println and new no-I/O Sprint emission")
    }
    for _,row:=range []struct{name,source string}{
        {"explicit-spread",prefix+`func scalar(){v:=[]any{1};println(fmt.Sprint(v...))}
func main(){parse();scalar()}
`},
        {"returned-error-operand",`package main
import ("fmt";"strconv")
func main(){_,err:=strconv.ParseUint("bad",10,64);fmt.Println(err);println(fmt.Sprint(err))}
`},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=load(row.source)
            b,err:=prepareTypedIRReachableFunctions(p)
            if err!=nil||b==nil{t.Fatal("actual adjacent checked graph",err)}
            if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal("actual adjacent lowered graph",err)}
            q:=newTypedIRInterfacePlanner(p);q.familyBindings=b
            if err:=typedIRNativeReturnedClosedEffects(q);err==nil||!strings.Contains(err.Error(),"unproved opaque interface operation"){
                t.Fatal("actual adjacent unproved closed effects admitted",err)
            }
            // Normal preparation still refuses the distinct legal
            // source; no successful partial provider/crate publication.
            p=load(row.source)
            q,_,err=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil{err=emitTypedIR(p,q)}
            if err==nil||len(p.Compiler.files)!=0{t.Fatal("actual adjacent unproved source emitted",err)}
        })
    }
}
