package compiler

import (
    "go/types"
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func typedIRStringIndexTestProgram(t *testing.T,source string)*IRProgram{
    t.Helper()
    typedIRMathPureTestProfile(t)
    dir:=t.TempDir()
    for name,data:=range map[string]string{
        "go.mod":"module example.invalid/ordinary-raw-string-index\n\ngo 1.23\n",
        "main.go":source,
    }{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}}
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil||p==nil{t.Fatal("actual checked ordinary string source",err)}
    return p
}

func TestTypedIRStockStringIndexActualSource(t *testing.T){
    p:=typedIRStringIndexTestProgram(t,`package main
import "strings"
func observe(a,b string) int {
    strings.Index(a,b)
    return strings.Index(a,b)
}
func main(){
    println(observe("a\x00\xffaa","\xffa"))
    println(strings.Index("ababa","aba"))
}
`)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual ordinary checked strings.Index source provider",err)}
    s:=stock.stringIndex
    if s.source==nil||s.source.program!=p||s.source.profile!=p.StockProfile||s.source.stock!=s.origin.Pkg()||
        !typedIRStringIndexSignature(s.origin)||len(s.sites)!=3||len(s.owners)!=1{t.Fatal("different complete actual selected string Index receipt")}
    discarded:=0
    for _,site:=range s.sites{
        ins:=site.caller.Blocks[site.block].Instrs[site.index]
        if len(ins.Results)==0{discarded++}
        if !q.ownsStandardImport(site.source.Type,s.origin.Pkg())||!s.owns(site.source.Type,s.origin.Pkg()){
            t.Fatal("missing independent prepared exact strings owner")
        }
        if !types.Identical(site.signature.Params().At(0).Type(),types.Typ[types.String])||
            !types.Identical(site.signature.Params().At(1).Type(),types.Typ[types.String])||
            !types.Identical(site.signature.Results().At(0).Type(),types.Typ[types.Int]){t.Fatal("different actual strings.Index ABI")}
        emitter:=irRustEmitter{p:p,fn:site.caller}
        code,handled,err:=s.instruction(emitter,ins)
        if err!=nil||!handled||!strings.Contains(code,"__rg_needle.is_empty() { 0i64 }")||
            !strings.Contains(code,"__rg_hay.len() < __rg_needle.len() { -1i64 }")||
            !strings.Contains(code,"__rg_start as i64; break;")||strings.Contains(code,"from_utf8")||strings.Contains(code,".clone()"){
            t.Fatal("different generated bounded byte scan",code,err)
        }
        wrong:=ins
        wrong.Inputs=[]IRValueID{ins.Inputs[1],ins.Inputs[0]}
        if wrong.Inputs[0]==wrong.Inputs[1]{t.Fatal("actual distinct string operands missing")}
        if _,handled,err:=s.instruction(emitter,wrong);!handled||err==nil{t.Fatal("retained same-type altered sampled operands admitted")}
        // Even an altered physical row that keeps the same checked
        // Go signature cannot substitute the source argument order.
        site.caller.Blocks[site.block].Instrs[site.index]=wrong
        _,wrongErr:=s.checkedSite(site.caller,site.block,site.index)
        site.caller.Blocks[site.block].Instrs[site.index]=ins
        if wrongErr==nil{t.Fatal("same-signature physical argument order admitted")}
        wrong=ins;wrong.Op=IRFuncRef
        if _,handled,err:=s.instruction(emitter,wrong);!handled||err==nil{t.Fatal("retained strings.Index admitted")}
    }
    if discarded!=1{t.Fatal("different actual direct/discarded call roster",discarded)}
    root:=s.source.selections[0].root
    if err:=authenticateTypedIRBytesSearchSelection(p.StockProfile,&typedIRBytesSourceProfile{root:root,bytealgDir:filepath.Join(root,"src","internal","bytealg")});err==nil{
        t.Fatal("old byte-slice search admitted missing actual bytes owner directory")
    }
    receipt:=s.source;s.source=nil
    owner:=s.sites[0].source.Type
    ownsWithout:=q.ownsStandardImport(owner,s.origin.Pkg())
    s.source=receipt
    if ownsWithout{t.Fatal("ordinary strings import acquired without its selected Index source receipt")}
    // Independent selected metadata control; no SDK bytes modified.
    prior:=p.StockProfile
    altered:=*prior
    altered.packages=map[string]GoPackage{}
    for name,meta:=range prior.packages{altered.packages[name]=meta}
    meta:=altered.packages["strings"]
    meta.GoFiles=append(append([]string(nil),meta.GoFiles...),"extra_unselected.go")
    altered.packages["strings"]=meta
    p.StockProfile=&altered
    _,sourceErr:=authenticateTypedIRStringIndexSource(p,s.origin.Pkg())
    p.StockProfile=prior
    if sourceErr==nil{t.Fatal("unselected additional string source acquired authority")}
    if err:=s.revalidate();err!=nil{t.Fatal("restored actual source receipt",err)}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary typed Index source emission",err)}
    raw:=p.Compiler.files["src/go/main.rs"]
    if len(raw)==0||!strings.Contains(string(raw),"__rg_needle.is_empty()")||
        !strings.Contains(string(raw),"__rg_start+__rg_needle.len()")||len(p.Compiler.files["go2rust-manifest.json"])==0{
        t.Fatal("missing actual generated checked raw-string Index source counterpart")
    }
}

func TestTypedIRImportOnlyStringIndexMustBeInactive(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    stock:=&preparedTypedIRStock{program:p,owner:q}
    q.stock=stock
    owners,err:=typedIRImportOnlyKnownProviders(p,q)
    if err!=nil||len(owners)!=2||owners[0].role!="interface"||owners[0].owner!=q||owners[1].role!="stock"||owners[1].owner!=stock{
        t.Fatalf("different fixed capsule inactive string Index census: %v %v",owners,err)
    }
    stock.stringIndex=&typedIRStringIndexProvider{}
    if owners,err=typedIRImportOnlyKnownProviders(p,q);err==nil||owners!=nil||
        !strings.Contains(err.Error(),"strings.Index provider is outside dependency capsule scope"){
        t.Fatalf("active ordinary strings.Index provider was not refused: %v %v",owners,err)
    }
}

func TestTypedIRStockStringIndexExactUnrootedDirectUses(t *testing.T){
    const prefix=`package main
import "strings"
func main(){println(strings.Index("ababa","ba"))}
`
    p:=typedIRStringIndexTestProgram(t,prefix+`
func dormant(a,b string)int{return strings.Index(a,b)}
`)
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual checked unrooted direct Index source",err)}
    s:=stock.stringIndex
    if len(s.sites)!=1||len(s.unrooted)!=1{t.Fatal("different exact live/unrooted Index census",len(s.sites),len(s.unrooted))}
    for use,call:=range s.unrooted{
        if use==nil||call==nil{t.Fatal("missing actual unrooted source use")}
        var info *types.Info
        for _,pkg:=range p.Packages[1:]{if pkg.Source.Info.Uses[use]==s.origin{info=pkg.Source.Info}}
        if info==nil{t.Fatal("missing actual checked unrooted use")}
        old:=info.Uses[use]
        delete(info.Uses,use)
        altered:=s.revalidate()
        info.Uses[use]=old
        if altered==nil{t.Fatal("changed unrooted checked use retained authority")}
    }
    if err:=s.revalidate();err!=nil{t.Fatal("restored exact unrooted source",err)}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual live source emission with unrooted direct call",err)}
    raw:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(raw,"__rg_needle.is_empty()")!=1{t.Fatal("unrooted call acquired a physical emitter site")}
    for name,source:=range map[string]string{
        "retained":`func dormant() { f:=strings.Index; _=f }`,
        "other":`func dormant(a,b string)bool{return strings.Contains(a,b)}`,
        "deferred":`func dormant(a,b string){defer strings.Index(a,b)}`,
        "nested":`func dormant(a,b string)func()int{return func()int{return strings.Index(a,b)}}`,
        "referenced":`func dormant(a,b string)int{return strings.Index(a,b)}
func another(a,b string)int{return dormant(a,b)}`,
    }{
        t.Run(name,func(t *testing.T){
            p:=typedIRStringIndexTestProgram(t,prefix+source)
            _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil||!strings.Contains(err.Error(),"unproved checked source strings use"){t.Fatal("unproved dormant source acquired authority",err)}
        })
    }
}

func TestTypedIRStockStringIndexDynamicMethodDiscovery(t *testing.T){
    const prefix=`package main
import ("errors"; "strings")
type wrapped struct { inner error }
func (w wrapped) Error() string{return "wrapped"}
`
    const callback=`
func (w wrapped) Unwrap() error {
    if strings.Index("raw\xffa","\xff")==3 {return w.inner}
    return nil
}
`
    const main=`
func main(){
    target:=errors.New("target")
    var source error=wrapped{inner:target}
    println(strings.Index("ababa","ba"))
    println(errors.Unwrap(source)==target)
}
`
    p:=typedIRStringIndexTestProgram(t,prefix+callback+main)
    sawPending,sawPhysical:=false,false
    q,stock,err:=typedIRErrorsJoinPrepareOrdinaryObserved(p,func(q *typedIRInterfacePlanner,stock *preparedTypedIRStock)error{
        s:=stock.stringIndex
        if s==nil||s.sealed{return fmt.Errorf("missing actual provisional Index receipt")}
        for owner:=range s.owners{
            if q.ownsStandardImport(owner,s.origin.Pkg())||s.owns(owner,s.origin.Pkg()){return fmt.Errorf("pending Index receipt acquired import authority")}
        }
        first:=s.sites[0]
        if _,handled,e:=s.instruction(irRustEmitter{p:p,fn:first.caller},first.instruction);!handled||e==nil{
            return fmt.Errorf("pending Index receipt acquired emission authority")
        }
        if len(s.sites)==1&&len(s.deferredMethodUses())==1{
            if s.sealSourceUses()==nil{return fmt.Errorf("unmaterialized method acquired final Index census")}
            sawPending=true
        }else if len(s.sites)==2&&len(s.deferredMethodUses())==0{
            for _,site:=range s.sites{
                if site.caller.Decl!=nil&&site.caller.Decl.Name.Name=="Unwrap"&&site.caller.Receiver!=0{sawPhysical=true}
            }
        }else{return fmt.Errorf("different actual Index dynamic expansion census")}
        return nil
    })
    if err!=nil||q==nil||stock==nil||stock.stringIndex==nil{t.Fatal("actual checked errors.Unwrap dynamic Index source",err)}
    s:=stock.stringIndex
    if !sawPending||!sawPhysical||!s.sealed||len(s.sites)!=2||len(s.unrooted)!=0{
        t.Fatal("missing actual provisional-to-physical dynamic method proof",sawPending,sawPhysical)
    }
    if len(q.methodSymbols)==0{t.Fatal("missing actual final bound dynamic method table")}
    if err:=s.revalidate();err!=nil{t.Fatal(err)}
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual sealed dynamic Index source emission",err)}
    raw:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(raw,"__rg_needle.is_empty()")!=2{t.Fatal("different actual generated Index dynamic source sites")}
    for name,extra:=range map[string]string{
        "unrooted-method":`func (w wrapped) Unused() int{return strings.Index("a","a")}`,
        "unrooted-retained":`func (w wrapped) Unused() {f:=strings.Index;_=f}`,
    }{
        t.Run(name,func(t *testing.T){
            other:=typedIRStringIndexTestProgram(t,prefix+callback+main+extra)
            _,_,e:=typedIRErrorsJoinPrepareOrdinary(other)
            if e==nil||!strings.Contains(e.Error(),"unproved checked source strings use"){t.Fatal("unmaterialized method acquired final Index authority",e)}
        })
    }
}
