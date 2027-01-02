package compiler

import (
 "bytes"
 "encoding/json"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
)

// Ordinary source-only qualification of the measured whole DAG projection.
// The negative keeps the existing strict refusal and has no source emission.
// No native or Rust execution takes place in this test.
func TestTypedIRStockStringIndexWholeSelectedStartupSource(t *testing.T){
 typedIRMathPureTestProfile(t)
 for _,row:=range []struct{name,module string;siblings,accept,other bool}{
  {"chain","aaa.example/stockinit",false,true,false},
  {"late-siblings","zzz.example/stockinit",true,true,false},
  {"early-siblings","aaa.example/stockinit",true,false,false},
  {"other-operation-still-scoped","zzz.example/stockinit",true,false,true},
 }{
  t.Run(row.name,func(t *testing.T){
   for _,readable:=range []bool{false,true}{
    layout:="default";if readable{layout="readable"}
    t.Run(layout,func(t *testing.T){
     dir:=t.TempDir()
     a:=`package a
import "strings"
func init(){println("A")}
func Find() int{return strings.Index("ababa","ba")}
`
     if row.other{a=`package a
import "strings"
func init(){println("A")}
func Find() int{if strings.HasSuffix("ababa","ba"){return 1};return 0}
`}
     b:=`package b
func init(){println("B")}
func Ready() int{return 7}
`
     main:=fmt.Sprintf("package main\nimport %q\nfunc main(){println(a.Find())}\n",row.module+"/a")
     files:=map[string]string{"go.mod":"module "+row.module+"\n\ngo 1.26.3\n","a/a.go":a}
     if row.siblings{main=fmt.Sprintf("package main\nimport (%q;%q)\nfunc main(){println(a.Find());println(b.Ready())}\n",row.module+"/a",row.module+"/b");files["b/b.go"]=b}
     files["main.go"]=main
     for name,data:=range files{
      path:=filepath.Join(dir,name)
      if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
      if err:=os.WriteFile(path,[]byte(data),0600);err!=nil{t.Fatal(err)}
     }
     p,err:=loadTypedIR(dir,".","omit")
     if err!=nil||p==nil{t.Fatal("actual ordinary load",err)}
     p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
     q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
     if !row.accept{
      const detail="stock strings.Index source: multiple local source packages require stock initialization order proof"
      if err==nil||!strings.Contains(err.Error(),detail){t.Fatal("different actual strict ordinary source refusal",err)}
      if len(p.Compiler.files)!=0{t.Fatal("refused source published output")}
      t.Logf("EXACT_STOCK_WHOLE_SELECTED_STARTUP_REFUSAL case=%s readable=%t",row.name,readable)
      return
     }
     if err!=nil||q==nil||stock==nil||stock.stringIndex==nil||stock.stringIndex.source==nil{t.Fatal("actual ordinary Index source",err)}
     owner:=stock.stringIndex
     receipt,ok:=typedIRWholeSelectedLocalStartupProjection(p)
     if !ok||receipt==[32]byte{}||receipt!=owner.source.localStartupProjection||owner.revalidate()!=nil{t.Fatal("different actual source order receipt")}
     // A changed real local startup sequence cannot inherit the prepared
     // source proof. Restore before the ordinary final emitter.
     original:=append([]IRPackageID(nil),p.InitPackages...)
     p.InitPackages[0],p.InitPackages[1]=p.InitPackages[1],p.InitPackages[0]
     _,copiedOK:=typedIRWholeSelectedLocalStartupProjection(p)
     copiedErr:=owner.revalidate()
     copy(p.InitPackages,original)
     if copiedOK||copiedErr==nil||owner.revalidate()!=nil{t.Fatal("different copied/restored local startup order proof")}
     if err=verifyTypedIR(p);err!=nil{t.Fatal("actual ordinary final IR",err)}
     if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary source emission",err)}
     counter:=0
     for name,raw:=range p.Compiler.files{if strings.HasSuffix(name,".rs")&&bytes.Contains(raw,[]byte("__rg_needle.is_empty()")){counter++}}
     if counter!=1||len(p.Compiler.files["go2rust-manifest.json"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("missing actual canonical Index emitted counterpart",counter)}
     t.Logf("EXACT_STOCK_WHOLE_SELECTED_STARTUP_SOURCE case=%s readable=%t locals=%d copied=1 receipt=%x",row.name,readable,len(original),receipt)
    })
   }
  })
 }
}

// Ordinary source-only qualification of the measured whole DAG projection through the exact HasPrefix source owner.
// The negative keeps the existing strict refusal and has no source emission.
// No native or Rust execution takes place in this test.
func TestTypedIRStockStringHasPrefixWholeSelectedStartupSource(t *testing.T){
 typedIRMathPureTestProfile(t)
 for _,row:=range []struct{name,module string;siblings,accept,other bool}{
  {"chain","aaa.example/stockinit",false,true,false},
  {"late-siblings","zzz.example/stockinit",true,true,false},
  {"early-siblings","aaa.example/stockinit",true,false,false},
  {"other-operation-still-scoped","zzz.example/stockinit",true,false,true},
 }{
  t.Run(row.name,func(t *testing.T){
   for _,readable:=range []bool{false,true}{
    layout:="default";if readable{layout="readable"}
    t.Run(layout,func(t *testing.T){
     dir:=t.TempDir()
     a:=`package a
import "strings"
func init(){println("A")}
func Find() int{if strings.HasPrefix("ababa","ab"){return 1};return 0}
`
     if row.other{a=`package a
import "strings"
func init(){println("A")}
func Find() int{if strings.HasSuffix("ababa","ba"){return 1};return 0}
`}
     b:=`package b
func init(){println("B")}
func Ready() int{return 7}
`
     main:=fmt.Sprintf("package main\nimport %q\nfunc main(){println(a.Find())}\n",row.module+"/a")
     files:=map[string]string{"go.mod":"module "+row.module+"\n\ngo 1.26.3\n","a/a.go":a}
     if row.siblings{main=fmt.Sprintf("package main\nimport (%q;%q)\nfunc main(){println(a.Find());println(b.Ready())}\n",row.module+"/a",row.module+"/b");files["b/b.go"]=b}
     files["main.go"]=main
     for name,data:=range files{
      path:=filepath.Join(dir,name)
      if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
      if err:=os.WriteFile(path,[]byte(data),0600);err!=nil{t.Fatal(err)}
     }
     p,err:=loadTypedIR(dir,".","omit")
     if err!=nil||p==nil{t.Fatal("actual ordinary load",err)}
     p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
     q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
     if !row.accept{
      const detail="stock strings.Index source: multiple local source packages require stock initialization order proof"
      if err==nil||!strings.Contains(err.Error(),detail){t.Fatal("different actual strict ordinary source refusal",err)}
      if len(p.Compiler.files)!=0{t.Fatal("refused source published output")}
      t.Logf("EXACT_STOCK_HASPREFIX_WHOLE_SELECTED_STARTUP_REFUSAL case=%s readable=%t",row.name,readable)
      return
     }
     if err!=nil||q==nil||stock==nil||stock.stringIndex==nil||stock.stringIndex.source==nil{t.Fatal("actual ordinary HasPrefix source",err)}
     owner:=stock.stringIndex
     if owner.hasPrefix==nil||!owner.source.hasPrefix||owner.split!=nil||owner.hasSuffix!=nil||owner.indexActive{t.Fatal("different actual operation-specific HasPrefix ownership")}
     receipt,ok:=typedIRWholeSelectedLocalStartupProjection(p)
     if !ok||receipt==[32]byte{}||receipt!=owner.source.localStartupProjection||owner.revalidate()!=nil{t.Fatal("different actual source order receipt")}
     // A changed real local startup sequence cannot inherit the prepared
     // source proof. Restore before the ordinary final emitter.
     original:=append([]IRPackageID(nil),p.InitPackages...)
     p.InitPackages[0],p.InitPackages[1]=p.InitPackages[1],p.InitPackages[0]
     _,copiedOK:=typedIRWholeSelectedLocalStartupProjection(p)
     copiedErr:=owner.revalidate()
     copy(p.InitPackages,original)
     if copiedOK||copiedErr==nil||owner.revalidate()!=nil{t.Fatal("different copied/restored local startup order proof")}
     if err=verifyTypedIR(p);err!=nil{t.Fatal("actual ordinary final IR",err)}
     if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary source emission",err)}
     counter:=0
     for name,raw:=range p.Compiler.files{if strings.HasPrefix(name,"src/go/")&&strings.HasSuffix(name,".rs")&&bytes.Contains(raw,[]byte(".starts_with(&(")){counter++}}
     if counter!=1||len(p.Compiler.files["go2rust-manifest.json"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("missing actual canonical HasPrefix emitted counterpart",counter)}
     t.Logf("EXACT_STOCK_HASPREFIX_WHOLE_SELECTED_STARTUP_SOURCE case=%s readable=%t locals=%d copied=1 receipt=%x",row.name,readable,len(original),receipt)
    })
   }
  })
 }
}

// Exact tiny ordinary modules from the observed native task-order
// regression. These exercise taskless leaf removal, escaped final
// component ordering, and a true zero-action carrier readiness barrier.
func typedIRSelectedStartupTaskRegressionFiles(kind string)map[string]string{
 mod:="example.org/taskorder"
 imports:=[]string{mod+"/a",mod+"/b","strings"}
 a:="package a\nfunc init(){println(\"A\")}\n"
 b:="package b\nfunc init(){println(\"B\")}\n"
 files:=map[string]string{"go.mod":"module "+mod+"\n\ngo 1.26.3\n"}
 switch kind{
 case "taskless":
  a=fmt.Sprintf("package a\nimport _ %q\nfunc init(){println(\"A\")}\n",mod+"/z")
  files["z/z.go"]="package z\nconst Marker=1\n"
 case "dotted":
  imports=[]string{mod+"/a",mod+"/a.z","strings"}
  files["a.z/dot.go"]="package dot\nfunc init(){println(\"DOT\")}\n"
 case "carrier":
  imports=[]string{mod+"/a",mod+"/c","strings"}
  a=fmt.Sprintf("package a\nimport _ %q\nfunc init(){println(\"A\")}\n",mod+"/z")
  files["z/z.go"]=fmt.Sprintf("package z\nimport _ %q\n",mod+"/b")
  files["c/c.go"]="package c\nfunc init(){println(\"C\")}\n"
 default:panic("different selected startup regression fixture")
 }
 files["a/a.go"]=a
 if kind!="dotted"{files["b/b.go"]=b}
 var main strings.Builder
 main.WriteString("package main\nimport(\n")
 for _,p:=range imports{if p=="strings"{fmt.Fprintf(&main,"%q\n",p)}else{fmt.Fprintf(&main,"_ %q\n",p)}}
 main.WriteString(")\nfunc main(){println(\"main\",strings.Index(\"abc\",\"b\"))}\n")
 files["main.go"]=main.String()
 return files
}
func typedIRSelectedStartupTaskRegressionDir(t *testing.T,kind string)string{
 t.Helper();dir:=t.TempDir()
 for name,data:=range typedIRSelectedStartupTaskRegressionFiles(kind){
  path:=filepath.Join(dir,name)
  if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(path,[]byte(data),0600);err!=nil{t.Fatal(err)}
 }
 return dir
}
func TestTypedIRSelectedStartupTaskArchiveObservableSource(t *testing.T){
 typedIRMathPureTestProfile(t)
 for _,kind:=range []string{"taskless","dotted","carrier"}{
  t.Run(kind,func(t *testing.T){for _,readable:=range []bool{false,true}{
   name:="default";if readable{name="readable"}
   t.Run(name,func(t *testing.T){
    dir:=typedIRSelectedStartupTaskRegressionDir(t,kind)
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil||p==nil{t.Fatal("actual ordinary load",err)}
    p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
    q,stock,prep:=typedIRErrorsJoinPrepareOrdinary(p)
    receipt,accepted:=typedIRWholeSelectedLocalStartupProjection(p)
    census:=p.selectedStartupArchiveTasks
    if census==nil||census.program!=p||census.profile!=p.StockProfile||len(census.rows)==0{t.Fatal("missing actual selected archive task census")}
    mod:="example.org/taskorder"
    if kind=="taskless"&&census.rows[mod+"/z"].size!=0{t.Fatal("different actual taskless archive")}
    if kind=="dotted"&&census.rows[mod+"/a.z"].symbol!=mod+"/a%2ez..inittask"{t.Fatal("different actual escaped archive task")}
    if kind!="carrier"{
     const detail="stock strings.Index source: multiple local source packages require stock initialization order proof"
     if accepted||receipt!=[32]byte{}||prep==nil||!strings.Contains(prep.Error(),detail)||len(p.Compiler.files)!=0{t.Fatal("different strict observable startup order refusal",prep)}
     t.Logf("EXACT_SELECTED_ARCHIVE_TASK_REFUSAL kind=%s layout=%s",kind,name)
     return
    }
    if prep!=nil||q==nil||stock==nil||stock.stringIndex==nil||!accepted||receipt==[32]byte{}||
      receipt!=stock.stringIndex.source.localStartupProjection||census.rows[mod+"/z"].size!=8||stock.stringIndex.revalidate()!=nil{t.Fatal("different exact carrier task source",prep)}
    // A changed carrier receipt cannot remove its readiness edge.
    original:=census.rows[mod+"/z"];wrong:=original;wrong.size=0;census.rows[mod+"/z"]=wrong
    _,ok:=typedIRWholeSelectedLocalStartupProjection(p)
    census.rows[mod+"/z"]=original
    if ok||stock.stringIndex.revalidate()!=nil{t.Fatal("different copied/restored carrier census")}
    // Swapping a carrier and its dependent local slot violates the
    // full dependency order even though the observable roster is intact.
    ai,zi:=-1,-1
    for j,id:=range p.InitPackages{switch p.Packages[id].Path{case mod+"/a":ai=j;case mod+"/z":zi=j}}
    if ai<0||zi<0||zi>=ai{t.Fatal("different carrier dependency local sequence")}
    p.InitPackages[ai],p.InitPackages[zi]=p.InitPackages[zi],p.InitPackages[ai]
    _,ok=typedIRWholeSelectedLocalStartupProjection(p)
    p.InitPackages[ai],p.InitPackages[zi]=p.InitPackages[zi],p.InitPackages[ai]
    if ok||stock.stringIndex.revalidate()!=nil{t.Fatal("different copied/restored carrier dependency sequence")}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("actual carrier IR",err)}
    if err=emitTypedIR(p,q);err!=nil||len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("actual carrier ordinary source",err)}
    t.Logf("EXACT_SELECTED_ARCHIVE_TASK_CARRIER layout=%s copied=2",name)
   })
  }})
 }
}

// The original ordinary valid Go examples are independent of whether
// the translator can preserve their observable linked task order.
func TestTypedIRSelectedStartupTaskArchiveNativeReference(t *testing.T){
 typedIRMathPureTestProfile(t)
 for _,row:=range []struct{kind,want string}{
  {"taskless","A\nB\nmain 1\n"},
  {"dotted","DOT\nA\nmain 1\n"},
  {"carrier","B\nC\nA\nmain 1\n"},
 }{
  t.Run(row.kind,func(t *testing.T){
   dir:=typedIRSelectedStartupTaskRegressionDir(t,row.kind)
   binary:=filepath.Join(dir,"native")
   build:=exec.Command("go","build","-buildvcs=false","-o",binary,".");build.Dir=dir
   if out,err:=build.CombinedOutput();err!=nil||len(out)!=0{t.Fatal("valid native task fixture build",err,string(out))}
   run:=exec.Command(binary);run.Dir=dir
   var out,errout bytes.Buffer;run.Stdout=&out;run.Stderr=&errout
   if err:=run.Run();err!=nil||out.Len()!=0||errout.String()!=row.want{t.Fatal("different exact valid native startup trace",err,out.String(),errout.String())}
  })
 }
}

// The accepted zero-action carrier is a readiness vertex, not an
// observable init action. Keep the full native/linked program trace
// in the ordinary default/readable production parity harness.
func TestTypedIRSelectedStartupTaskCarrierOrdinaryProductionParity(t *testing.T){
 const want="B\nC\nA\nmain 1\n"
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  t.Run(layout,func(t *testing.T){
   factory:=func(t *testing.T)typedIRNumericParityArchiveFixture{
    t.Helper()
    files:=typedIRSelectedStartupTaskRegressionFiles("carrier")
    root:=typedIRSelectedStartupTaskRegressionDir(t,"carrier")
    inputs:=map[string][]byte{}
    expected:=map[string]string{}
    linked:=[]string{"src/main.rs","src/go_iter_startup.rs","src/go/a/a.rs","src/go/b/b.rs","src/go/c/c.rs","src/go/main.rs","src/go/z/z.rs"}
    for name,source:=range files{
     path:=filepath.Join(root,name)
     data,err:=os.ReadFile(path);if err!=nil||!bytes.Equal(data,[]byte(source)){t.Fatal("different ordinary carrier source",name,err)}
     inputs[path]=data
     if strings.HasSuffix(name,".go"){expected[name]="src/go/"+strings.TrimSuffix(name,".go")+".rs"}
    }
    if len(inputs)!=6||len(expected)!=5{t.Fatal("different ordinary carrier fixture roster",len(inputs),len(expected))}
    return typedIRNumericParityLinkedFixture{root:root,inputs:inputs,mainRust:expected["main.go"],linkedRust:linked,
     verifyEmission:func(t *testing.T,out string){
      raw,err:=os.ReadFile(filepath.Join(out,"go2rust-manifest.json"))
      var m struct{Schema,Backend string;NotSelected json.RawMessage `json:"not_selected"`;Files []Entry}
      if err!=nil||json.Unmarshal(raw,&m)!=nil||m.Schema!="go2rust-manifest/v1"||m.Backend!="typed-ir"||!bytes.Equal(bytes.TrimSpace(m.NotSelected),[]byte("[]"))||len(m.Files)!=len(expected){t.Fatal("different carrier source manifest",err)}
      seen:=map[string]bool{}
      for _,row:=range m.Files{
       path,ok:=expected[row.Go]
       pkg:="example.org/taskorder"
       if dir:=filepath.ToSlash(filepath.Dir(row.Go));dir!="."{pkg+="/"+dir}
       if !ok||seen[row.Go]||row.Rust!=path||row.Package!=pkg||row.Role!="production"||row.SHA256!=typedIRManualDigest([]byte(files[row.Go])){t.Fatal("different carrier source counterpart",row)}
       seen[row.Go]=true
       if st,err:=os.Lstat(filepath.Join(out,path));err!=nil||!st.Mode().IsRegular(){t.Fatal("missing actual carrier counterpart",path,err)}
      }
      main,err:=os.ReadFile(filepath.Join(out,expected["main.go"]))
      if err!=nil||bytes.Count(main,[]byte("__rg_needle.is_empty()"))!=1{t.Fatal("missing actual canonical Index",err)}
      if st,err:=os.Lstat(filepath.Join(out,"go2rust-stock-iter-init.json"));err!=nil||!st.Mode().IsRegular(){t.Fatal("missing actual selected startup receipt",err)}
     }}
   }
   stderr:=want
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"","",nil,4,"",&stderr,true,factory,"",readable)
  })
 }
}
