package compiler

import (
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/constant"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "strings"
    "testing"
)

const actualStringOriginNeutral=`package main
func selectTail(flag bool, head string) string {
 tail := "t"
 if flag { tail = "s" }
 return head + tail
}
func consume(s string) { println(s) }
func build(flag bool, head string) {
 consume(selectTail(flag, head))
}
func main() {
 build(true,"a")
 build(false,"b")
}
`
func TestTypedIRFiniteStringOriginActualNeutral(t *testing.T){
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,actualStringOriginNeutral)
 var target *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="consume"{target=f}}
 if target==nil||len(target.Params)!=1{t.Fatal("missing actual neutral demand")}
 demand:=stringOriginNode{f:target,slot:target.Params[0]}
 g:=prepareTypedIRFiniteStringOrigins(p,b,nil);got,ok:=g.values(demand)
 // Conservative local-zero seed and context/branch-insensitive union.
 // Only as,bt are executed by the original neutral; this is a safe
 // finite overapproximation, not a runtime result oracle.
 if !ok||!reflect.DeepEqual(got,[]string{"a","as","at","b","bs","bt"}){t.Fatal("different actual checked finite string origin",got,ok)}
 // Rejoin the same checked physical graph repeatedly. Both complete
 // edge order and charged work must be stable, not just its value set.
 for j:=0;j<16;j++{
  again:=prepareTypedIRFiniteStringOrigins(p,b,nil)
  values,yes:=again.values(demand)
  if again==nil||!yes||!reflect.DeepEqual(values,got)||
   again.work!=g.work||!reflect.DeepEqual(again.edges,g.edges){
   t.Fatal("different repeated finite string origin proof",j,values,yes)
  }
 }
 verifyCopy:=func(name string,patch func()func()){
  t.Helper();t.Run(name,func(t *testing.T){
   restore:=patch();defer restore()
   if err:=verifyTypedIR(p);err!=nil{t.Fatal("copied ordinary IR does not verify",err)}
   if g:=prepareTypedIRFiniteStringOrigins(p,b,nil);g!=nil{if got,ok:=g.values(demand);ok{t.Fatal("copied contradiction retained finite proof",got)}}
   restore()
   if err:=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   got,ok:=prepareTypedIRFiniteStringOrigins(p,b,nil).values(demand);if !ok||!reflect.DeepEqual(got,[]string{"a","as","at","b","bs","bt"}){t.Fatal("restored actual proof differs",got)}
  })
 }
 var add,lit *IRInstr
 for _,f:=range p.Functions{if f.Decl!=nil&&f.Decl.Name.Name=="selectTail"{
  for j:=1;j<len(f.Blocks);j++{for k:=range f.Blocks[j].Instrs{
   i:=&f.Blocks[j].Instrs[k]
   if i.Op==IRBinary&&len(i.Inputs)==2{add=i}
   if i.Op==IRConst&&i.Constant!=nil&&i.Constant.Kind()==constant.String&&constant.StringVal(i.Constant)=="s"{lit=i}
  }}
 }}
 if add==nil||lit==nil{t.Fatal("missing actual ordinary concat and branch constant")}
 verifyCopy("same-typed concatenation operands reversed",func()func(){
  a,b:=add.Inputs[0],add.Inputs[1];add.Inputs[0],add.Inputs[1]=b,a
  return func(){add.Inputs[0],add.Inputs[1]=a,b}
 })
 verifyCopy("same span different raw string",func()func(){
  old:=lit.Constant;lit.Constant=constant.MakeString("z")
  return func(){lit.Constant=old}
 })
}
func TestTypedIRFiniteStringOriginAdjacentUnknown(t *testing.T){
 for _,source:=range []string{
 `package main
func sink(s string){println(s)}
func update(p *string){*p="changed"}
func main(){x:="first";update(&x);sink(x)}
`,
 `package main
func sink(s string){println(s)}
func helper(s string)string{return s+"!"}
func main(){f:=helper;sink(f("rule"))}
`,
 `package main
func sink(s string){println(s)}
func main(){b:=[]byte{97};sink(string(b))}
`,
 }{
  p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,source)
  if prepareTypedIRFiniteStringOrigins(p,b,nil)!=nil{t.Fatal("unproved string origin accepted")}
 }
}
func TestTypedIRFiniteStringOriginLatticeBounds(t *testing.T){
 a:=stringOriginNode{value:1};b:=stringOriginNode{value:2};c:=stringOriginNode{value:3}
 create:=func()*stringOriginGraph{return &stringOriginGraph{rows:map[stringOriginNode]*stringOriginRow{
  a:{strings:map[string]bool{}},b:{strings:map[string]bool{}},c:{strings:map[string]bool{}},
 }}}
 g:=create()
 for _,x:=range []string{"a","b","\x00\xff"}{g.insert(a,x)}
 for _,x:=range []string{"c","d"}{g.insert(b,x)}
 g.edges=[]stringOriginEdge{{dst:c,a:a,b:b}}
 if !g.solve(){t.Fatal("bounded exact lattice failed")}
 got,ok:=g.values(c)
 if !ok||!reflect.DeepEqual(got,[]string{"\x00\xffc","\x00\xffd","ac","ad","bc","bd"}){t.Fatal("raw byte product",got)}
 for _,name:=range []string{"unknown","growing","overlimit"}{
  g=create()
  switch name{
  case "unknown":g.edges=[]stringOriginEdge{{dst:c,a:a}}
  case "growing":
   g.insert(a,"");g.insert(b,"x");g.edges=[]stringOriginEdge{{dst:a,a:a,b:b},{dst:c,a:a}}
  case "overlimit":
   for j:=0;j<=stringOriginMax;j++{g.insert(a,string(rune(j)))};g.edges=[]stringOriginEdge{{dst:c,a:a}}
  }
  if !g.solve(){continue} // global budget refusal is also fail closed
  if got,ok:=g.values(c);ok{t.Fatal(name,got)}
 }
}


func TestTypedIRFiniteStringOriginDeterministicBudget(t *testing.T){
 a:=stringOriginNode{value:1};b:=stringOriginNode{value:2};c:=stringOriginNode{value:3}
 type observation struct{
  solved,exhausted,top bool
  work int
  values []string
 }
 // Different map insertion order must not change when a capped row
 // becomes Top, how much work is charged, or whether the solver
 // refuses at the global budget. A self edge deliberately aliases
 // its output and an input across repeated finite snapshots.
 run:=func(self bool,remaining,order int)observation{
  g:=&stringOriginGraph{rows:map[stringOriginNode]*stringOriginRow{
   a:{strings:map[string]bool{}},b:{strings:map[string]bool{}},c:{strings:map[string]bool{}},
  }}
  left,right:=[]string{"a","b",strings.Repeat("z",stringOriginMaxBytes)},[]string{"x","y"}
  target:=c
  if self{left=[]string{""};target=a}
  seed:=func(n stringOriginNode,values []string){
   for j:=range values{g.insert(n,values[(j+order)%len(values)])}
  }
  seed(a,left);seed(b,right)
  g.edges=[]stringOriginEdge{{dst:target,a:a,b:b}}
  // The independent unseeded row must still receive its conservative
  // Top in the second pass. It does not enter the tested product.
  g.work=stringOriginWork-remaining
  solved:=g.solve()
  if g.work>stringOriginWork{t.Fatal("global work cap exceeded",g.work)}
  return observation{solved,g.exhausted,g.rows[target].top,g.work,stringOriginSorted(g.rows[target])}
 }
 for _,row:=range []struct{name string;self bool;remaining int;solved bool}{
  {"overlength product exact cap",false,13,true},
  {"overlength product one short",false,12,false},
  {"self edge bounded closure",true,500,true},
  {"self edge budget refusal",true,100,false},
 }{
  t.Run(row.name,func(t *testing.T){
   want:=run(row.self,row.remaining,0)
   if want.solved!=row.solved||want.exhausted==row.solved||
    (row.solved&&!want.top)||(!row.solved&&want.work!=stringOriginWork){
    t.Fatal("different independent deterministic budget boundary",want)
   }
   for j:=1;j<=12;j++{
    got:=run(row.self,row.remaining,j)
    if !reflect.DeepEqual(got,want){t.Fatal("different deterministic work/Top or value snapshot",j,got,want)}
   }
  })
 }
}


func typedIRRegexpTestPrepare(t *testing.T,source string)(*IRProgram,*typedIRInstanceBindings,*typedIRRegexpProvider,error){
    t.Helper()
    dir:=t.TempDir()
    for name,data:=range map[string]string{
        "go.mod":"module example.invalid/ordinary-regexp-neutral\n\ngo 1.23\n",
        "main.go":source,
    }{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(data),0600);err!=nil{t.Fatal(err)}}
    p,err:=loadTypedIR(dir,".","omit");if err!=nil{return nil,nil,nil,err}
    b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{return p,nil,nil,err}
    for attempt:=0;attempt<16;attempt++{
        if err=lowerTypedIRInstances(p,b);err!=nil{return p,b,nil,err}
        inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{return p,b,nil,err}
        roots,err:=inventory.localRoots();if err!=nil{return p,b,nil,err}
        ni,nc:=len(b.Graph.Instances()),len(b.Graph.Closures())
        if err=b.Graph.AddRoots(roots);err!=nil{return p,b,nil,err}
        if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{
            if err=b.AddConcreteBodies();err!=nil{return p,b,nil,err}
            continue
        }
        q,err:=inventory.finish();if err!=nil{return p,b,nil,err}
        stock,err:=prepareTypedIRStock(q,b);if err!=nil{return p,b,nil,err}
        roots,err=q.dynamicMethodRoots();if err!=nil{return p,b,nil,err}
        ni,nc=len(b.Graph.Instances()),len(b.Graph.Closures())
        if err=b.Graph.AddRoots(roots);err!=nil{return p,b,nil,err}
        if err=b.AddConcreteBodies();err!=nil{return p,b,nil,err}
        if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{continue}
        if err=q.bindDynamicMethods(b);err!=nil{return p,b,nil,err}
        if err=verifyTypedIR(p);err!=nil{return p,b,nil,err}
        return p,b,stock.regexpProvider,nil
    }
    t.Fatal("actual ordinary regexp graph did not converge")
    return nil,nil,nil,nil
}
const typedIRRegexpPhysicalNeutral=`package main
import re "regexp"
func choose(flag bool,head string)string{
    tail:="b"
    if flag{tail="a"}
    return "^("+head+tail+")$"
}
func observe(pattern string,data []byte){
    first:=re.MustCompile(pattern)
    alias:=first
    alt:=re.MustCompile("[a&&b]")
    raw:=string(data)
    println(alt.MatchString(raw))
    println(alias.MatchString(raw))
    found:=first.FindStringSubmatchIndex(raw)
    println(found==nil,len(found),cap(found))
    if len(found)>0{println(found[0])}
    replacement:=string([]byte{36,49,33,255})
    value:=alias.ReplaceAllString(raw,replacement)
    println(value)
}
func main(){
    observe(choose(true,"c"),[]byte{99,97})
    observe(choose(false,"d"),[]byte{100,98})
}
`

func TestTypedIRRegexpActualSourceAndCopiedPhysicalControls(t *testing.T){
    typedIRMathPureTestProfile(t)
    p,b,q,err:=typedIRRegexpTestPrepare(t,typedIRRegexpPhysicalNeutral)
    if err!=nil||p==nil||b==nil||q==nil{t.Fatal("actual ordinary regexp source admission",err)}
    if err=q.revalidate();err!=nil{t.Fatal("actual final regexp proof",err)}
    if q.source==nil||len(q.source.nodes)!=17||q.stock.iterStartup==nil||!q.stock.iterStartup.dueFor(1){
        t.Fatal("actual complete selected regexp dependency source/effect and independent transitive iter custody")
    }
    t.Run("copied actual startup graph boundaries",func(t *testing.T){
        profile:=p.StockProfile
        if profile==nil{t.Fatal("missing actual selected startup profile")}
        root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil{t.Fatal(err)}
        host,err:=filepath.EvalSymlinks(runtime.GOROOT());if err!=nil{t.Fatal(err)}
        if err=typedIRRegexpStartupMetadata(profile,root,host);err!=nil{t.Fatal("actual selected regexp startup metadata",err)}
        fallback,err:=typedIRRegexpHostSDKRoot(root,"")
        if err!=nil||fallback!=root{t.Fatal("empty trimpath host root did not use actual selected SDK",fallback,err)}
        if err=typedIRRegexpStartupMetadata(profile,root,fallback);err!=nil{t.Fatal("fallback must retain all actual source pins",err)}
        wrong:=t.TempDir()
        actualWrong,err:=typedIRRegexpHostSDKRoot(root,wrong)
        if err!=nil||actualWrong==root{t.Fatal("nonempty wrong host root silently replaced",actualWrong,err)}
        if err=typedIRRegexpStartupMetadata(profile,root,actualWrong);err==nil{t.Fatal("nonempty wrong host root acquired source custody")}
        if _,err=typedIRRegexpHostSDKRoot(root,filepath.Join(wrong,"absent"));err==nil{t.Fatal("missing nonempty host root acquired fallback")}
        copied:=func(path string,edit func(*GoPackage)){
            t.Helper()
            clone:=*profile
            clone.packages=map[string]GoPackage{}
            for key,row:=range profile.packages{clone.packages[key]=row}
            row,ok:=clone.packages[path];if !ok{t.Fatal("missing actual selected copied startup row")}
            edit(&row);clone.packages[path]=row
            if err:=typedIRRegexpStartupMetadata(&clone,root,host);err==nil{t.Fatal("copied selected regexp startup metadata admitted",path)}
        }
        copied("runtime",func(row *GoPackage){row.Imports=append(append([]string(nil),row.Imports...),"sync")})
        copied("bytes",func(row *GoPackage){row.Imports=append(append([]string(nil),row.Imports...),"sync")})
        copied("internal/reflectlite",func(row *GoPackage){row.SFiles=nil})
        copied("sync/atomic",func(row *GoPackage){row.IgnoredOtherFiles=nil})
        if err=q.revalidate();err!=nil{t.Fatal("restored actual regexp proof",err)}
    })
    constructors,methods:=0,0
    var dynamic,alternate *typedIRRegexpCallSite
    var replaceSite *typedIRRegexpCallSite
    var earlierReceiver IRValueID
    for f,rows:=range q.calls{for _,site:=range rows{
        switch site.operation{
        case "must_compile":
            constructors++
            if len(site.descriptors)==1&&site.descriptors[0].raw=="[a&&b]"{alternate=site}else{dynamic=site}
        case "match_string","find_string_submatch_index","replace_all_string":
            methods++
            if site.operation=="match_string"{
                // In this actual fixture the independently sampled alt
                // call is first; its SSA remains available at later use.
                if earlierReceiver==0||site.instruction.Span.Start< f.Values[earlierReceiver].Span.Start{earlierReceiver=site.instruction.Inputs[0]}
            }
            if site.operation=="replace_all_string"{replaceSite=site}
        default:t.Fatal("unproved extra actual admitted stock operation")
        }
    }}
    if constructors!=2||methods!=4||dynamic==nil||alternate==nil||replaceSite==nil||earlierReceiver==0{t.Fatal("different actual regexp constructor/method roster",constructors,methods)}
    got:=[]string{};for _,d:=range dynamic.descriptors{got=append(got,d.raw)}
    // Local zero is deliberately conservative; actual branch/head
    // combinations remain a finite safe set, not baked runtime answers.
    want:=[]string{"^(c)$","^(ca)$","^(cb)$","^(d)$","^(da)$","^(db)$"}
    if !reflect.DeepEqual(got,want){t.Fatal("different actual finite branch/helper regexp origin",got)}
    if strings.Contains(alternate.descriptors[0].pattern,"&&")||!strings.Contains(alternate.descriptors[0].pattern,`\x{26}`){
        t.Fatal("Go literal ampersand class was not normalized",alternate.descriptors[0].pattern)
    }
    op:=&replaceSite.f.Blocks[replaceSite.block].Instrs[replaceSite.index]
    old:=typedIRMethodSiteCloneInstruction(*op)
    check:=func(name string,mutate func()){
        t.Helper();t.Run(name,func(t *testing.T){
            mutate();defer func(){*op=typedIRMethodSiteCloneInstruction(old)}()
            if err:=verifyTypedIR(p);err!=nil{t.Fatal("copied ordinary IR must verify",err)}
            if err:=q.revalidate();err==nil{t.Fatal("stale regexp proof accepted copied actual operand")}
            *op=typedIRMethodSiteCloneInstruction(old)
            if err=q.revalidate();err!=nil{t.Fatal("restored actual regexp proof",err)}
        })
    }
    check("same-typed replacement arguments swapped",func(){op.Inputs[1],op.Inputs[2]=op.Inputs[2],op.Inputs[1]})
    check("independent same-type earlier receiver sample",func(){op.Inputs[0]=earlierReceiver})
    t.Run("same-span different checked string slot",func(t *testing.T){
        frame:=typedIRStockScalarProducerFrame(p,replaceSite.f,nil)
        at:=typedIRFormatFloatPoint{block:replaceSite.block,row:replaceSite.index}
        a,_,ok:=frame.producer(replaceSite.f,old.Inputs[1],at)
        z,_,yes:=frame.producer(replaceSite.f,old.Inputs[2],at)
        if !ok||!yes||a.Op!=IRLoad||z.Op!=IRLoad||len(a.Places)!=1||len(z.Places)!=1{t.Fatal("different actual sampled lexical data inputs")}
        pa,pz:=&replaceSite.f.Places[a.Places[0]],replaceSite.f.Places[z.Places[0]]
        if pa.Symbol==pz.Symbol||pa.Type!=pz.Type{t.Fatal("different actual distinct same-type source slot control")}
        original:=*pa;pa.Symbol=pz.Symbol;defer func(){*pa=original}()
        if err:=verifyTypedIR(p);err!=nil{t.Fatal("copied ordinary string Load must verify",err)}
        if _,err:=q.checkedSite(replaceSite.f,replaceSite.block,replaceSite.index,*op);err==nil||!strings.Contains(err.Error(),"different actual regexp ordered source argument"){
            t.Fatal("same-span wrong actual string local admitted by sampled argument proof",err)
        }
        if err=q.revalidate();err==nil{t.Fatal("stale regexp receipt accepted copied actual string local")}
        *pa=original
        if err=q.revalidate();err!=nil{t.Fatal("restored regexp source proof",err)}
    })
}

func TestTypedIRRegexpOrdinarySourceBoundaries(t *testing.T){
    typedIRMathPureTestProfile(t)
    rows:=[]struct{name,source string}{
        {"additional transitive stock observer",`package main
import ("regexp"; "sync")
func main(){r:=regexp.MustCompile("x");var m sync.Mutex;m.Lock();println(r.MatchString("x"));m.Unlock()}
`},
        {"unknown pattern",`package main
import "regexp"
func compile(b []byte){r:=regexp.MustCompile(string(b));println(r.MatchString("x"))}
func main(){compile([]byte{120})}
`},
        {"invalid known branch alternative",`package main
import "regexp"
func f(flag bool){s:="x";if flag{s="["};r:=regexp.MustCompile(s);println(r.MatchString("x"))}
func main(){f(false)}
`},
        {"uninitialized local pointer",`package main
import "regexp"
func main(){var r *regexp.Regexp;println(r.MatchString("x"))}
`},
        {"opaque by-value copy",`package main
import "regexp"
func main(){r:=regexp.MustCompile("x");v:=*r;println(v.MatchString("x"))}
`},
        {"pointer reassignment",`package main
import "regexp"
func main(){r:=regexp.MustCompile("x");r=regexp.MustCompile("y");println(r.MatchString("x"))}
`},
        {"retained method",`package main
import "regexp"
func main(){r:=regexp.MustCompile("x");f:=r.MatchString;println(f("x"))}
`},
        {"unsupported canonical method",`package main
import "regexp"
func main(){r:=regexp.MustCompile("x");println(r.String())}
`},
        {"startup pattern",`package main
import "regexp"
var r=regexp.MustCompile("x")
func main(){println(r.MatchString("x"))}
`},
        {"growing pattern",`package main
import "regexp"
func main(){s:="x";for i:=0;i<3;i++{s=s+"x"};r:=regexp.MustCompile(s);println(r.MatchString("x"))}
`},
    }
    for _,row:=range rows{t.Run(row.name,func(t *testing.T){
        p,_,q,err:=typedIRRegexpTestPrepare(t,row.source)
        if p==nil{t.Fatal("actual original adjacent source must check",err)}
        if err==nil||q!=nil{t.Fatal("unproved actual regexp source acquired provider",row.name)}
    })}
}

func TestTypedIRRegexpNormalizationAndCaptureBudgets(t *testing.T){
    for _,raw:=range []string{"[a&&b]",`\b(cat)\b`,`(?i)^([a-z]+)$`,`(?P<x>a)|(?P<x>b)`,"((a)?)(b)","a*",""}{
        d,err:=typedIRRegexpNormalize(raw)
        if err!=nil||d.raw!=raw||d.pattern==""||len(d.names)==0||d.names[0]!=""{t.Fatal("different checked regexp descriptor",raw,err)}
    }
    for _,raw:=range []string{"[",strings.Repeat("()",16),"(a){0}","((a)?)*","(a(b)?)+","(a(b)|c)+","a{101}",strings.Repeat("a",4097)}{
        if _,err:=typedIRRegexpNormalize(raw);err==nil{t.Fatal("unproved bounded regexp descriptor",raw)}
    }
}
func TestTypedIRImportOnlyRegexpProviderMustBeAbsent(t *testing.T){
    p:=&IRProgram{}
    q:=&typedIRInterfacePlanner{program:p}
    q.stock=&preparedTypedIRStock{program:p,owner:q}
    original,err:=typedIRImportOnlyKnownProviders(p,q)
    if err!=nil||len(original)!=2{t.Fatal("different actual inert stock/interface roster",err)}
    q.stock.regexpProvider=&typedIRRegexpProvider{}
    if _,err=typedIRImportOnlyKnownProviders(p,q);err==nil||!strings.Contains(err.Error(),"actual regexp provider is outside dependency capsule scope"){
        t.Fatal("active/stale regexp provider acquired fixed capsule authority",err)
    }
    q.stock.regexpProvider=nil
    restored,err:=typedIRImportOnlyKnownProviders(p,q)
    if err!=nil||!reflect.DeepEqual(restored,original){t.Fatal("different restored inert capsule provider roster",err)}
}

func TestTypedIRRegexpPublishedReceiptIntegrity(t *testing.T){
    sum:=func(raw []byte)string{return fmt.Sprintf("%x",sha256.Sum256(raw))}
    rawRuntime:=[]byte("pub(crate) fn value()->bool{true}\n")
    finalRuntime:=[]byte("pub(crate) fn value() -> bool {\n    true\n}\n")
    original:=typedIRRegexpAssetReceipt{
        Schema:"go2rust-stock-regexp/v1",GoVersion:"go1.26.3",UnicodeVersion:"15.0.0",
        RuntimeSHA256:sum(rawRuntime),CargoManifestSHA256:sum([]byte(typedIRRegexpCargoManifest)),
        CargoLockSHA256:sum([]byte(typedIRRegexpCargoLock)),ReplacementRanges:706,
        Sites:[]typedIRRegexpAssetSite{{File:1,Start:15,End:30,Symbol:2,Operation:"must_compile",
            Descriptors:[]typedIRRegexpAssetDescriptor{{sum([]byte("x")),sum([]byte("x")),0}}}},
    }
    encode:=func(r typedIRRegexpAssetReceipt)[]byte{
        t.Helper();raw,err:=json.MarshalIndent(r,"","  ");if err!=nil{t.Fatal(err)};return append(raw,'\n')
    }
    rawReceipt:=encode(original)
    files:=map[string][]byte{
        "src/go_regexp.rs":rawRuntime,"go2rust-stock-regexp.json":rawReceipt,
        "Cargo.toml":[]byte(typedIRRegexpCargoManifest),"Cargo.lock":[]byte(typedIRRegexpCargoLock),
    }
    if got,err:=typedIRRegexpPublishedReceipt(nil,nil);err!=nil||got!=nil{t.Fatal("inert absent regexp assets",err)}
    if got,err:=typedIRRegexpPublishedReceipt(files,rawRuntime);err!=nil||string(got)!=string(rawReceipt){t.Fatal("unchanged raw runtime receipt",err)}
    want:=original;want.RuntimeSHA256=sum(finalRuntime)
    if got,err:=typedIRRegexpPublishedReceipt(files,finalRuntime);err!=nil||string(got)!=string(encode(want)){
        t.Fatal("final digest-only regexp publication receipt",err)
    }
    if string(files["go2rust-stock-regexp.json"])!=string(rawReceipt)||string(files["src/go_regexp.rs"])!=string(rawRuntime){
        t.Fatal("staged refresh changed raw emitted asset custody")
    }
    rows:=[]struct{name string;copy func(map[string][]byte);final []byte}{
        {"missing paired receipt",func(m map[string][]byte){delete(m,"go2rust-stock-regexp.json")},finalRuntime},
        {"missing paired runtime",func(m map[string][]byte){delete(m,"src/go_regexp.rs")},finalRuntime},
        {"copied raw runtime",func(m map[string][]byte){m["src/go_regexp.rs"]=finalRuntime},finalRuntime},
        {"copied raw digest",func(m map[string][]byte){r:=original;r.RuntimeSHA256=sum(finalRuntime);m["go2rust-stock-regexp.json"]=encode(r)},finalRuntime},
        {"copied schema",func(m map[string][]byte){r:=original;r.Schema="different";m["go2rust-stock-regexp.json"]=encode(r)},finalRuntime},
        {"copied replacement census",func(m map[string][]byte){r:=original;r.ReplacementRanges++;m["go2rust-stock-regexp.json"]=encode(r)},finalRuntime},
        {"copied Cargo receipt digest",func(m map[string][]byte){r:=original;r.CargoLockSHA256=sum(finalRuntime);m["go2rust-stock-regexp.json"]=encode(r)},finalRuntime},
        {"copied Cargo input",func(m map[string][]byte){m["Cargo.lock"]=finalRuntime},finalRuntime},
        {"unknown raw receipt field",func(m map[string][]byte){
            r:=strings.TrimSuffix(string(rawReceipt),"\n}\n")
            m["go2rust-stock-regexp.json"]=[]byte(r+",\n  \"Unexpected\": true\n}\n")
        },finalRuntime},
        {"empty final stage runtime",func(m map[string][]byte){},nil},
    }
    for _,row:=range rows{t.Run(row.name,func(t *testing.T){
        copied:=map[string][]byte{};for k,v:=range files{copied[k]=v};row.copy(copied)
        if got,err:=typedIRRegexpPublishedReceipt(copied,row.final);err==nil||got!=nil{t.Fatal("copied regexp receipt/asset contradiction admitted",err)}
    })}
    if got,err:=typedIRRegexpPublishedReceipt(files,finalRuntime);err!=nil||string(got)!=string(encode(want)){t.Fatal("restored exact publication receipt",err)}
}
