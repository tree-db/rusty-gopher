package compiler

import (
 "bytes"
 "fmt"
 "os"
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
