package compiler

import (
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIRDefaultMakeLocalScannedSpreadSource(t *testing.T){
 typedIRMathPureTestProfile(t)
 for _,row:=range []struct{name,body,call string;accept bool}{
  {"fresh","func gather(parts []bucket,reserve int)[][]byte{dst:=make([][]byte,0,reserve);for _,part:=range parts{dst=append(dst,part.IDs...)};return dst}","x:=gather(parts,1);println(len(x),cap(x),x[0][0])",true},
  {"fresh-backing-alias","func gather(parts []bucket,reserve int)([][]byte,[][]byte){dst:=make([][]byte,1,reserve);dst[0]=[]byte{7};alias:=dst[:cap(dst)];for _,part:=range parts{dst=append(dst,part.IDs...)};return dst,alias}","x,a:=gather(parts,6);println(len(x),cap(x),a[0][0])",true},
  {"formal","func gather(dst [][]byte,parts []bucket)[][]byte{for _,part:=range parts{dst=append(dst,part.IDs...)};return dst}","dst:=make([][]byte,0,1);x:=gather(dst,parts);println(len(x),cap(x))",false},
  {"other-header","func gather(parts []bucket,reserve int)[][]byte{dst:=make([][]byte,0,reserve);other:=make([][]byte,0,reserve);for _,part:=range parts{dst=append(other,part.IDs...)};return dst}","x:=gather(parts,1);println(len(x),cap(x))",false},
  {"non-range-owner","func gather(part bucket,reserve int)[][]byte{dst:=make([][]byte,0,reserve);dst=append(dst,part.IDs...);return dst}","x:=gather(parts[0],1);println(len(x),cap(x))",false},
  {"two-header-writes","func gather(parts []bucket,reserve int)[][]byte{dst:=make([][]byte,0,reserve);dst=dst[:0];for _,part:=range parts{dst=append(dst,part.IDs...)};return dst}","x:=gather(parts,1);println(len(x),cap(x))",false},
 }{
  t.Run(row.name,func(t *testing.T){for _,readable:=range []bool{false,true}{
   layout:="default";if readable{layout="readable"}
   t.Run(layout,func(t *testing.T){
    fixture:=fmt.Sprintf(`package main
type bucket struct{IDs [][]byte; spare [][]byte}
%s
func main(){parts:=[]bucket{{IDs:[][]byte{{1},{2}},spare:[][]byte{{7}}},{IDs:[][]byte{{3}}}};%s}
`,row.body,row.call)
    dir:=t.TempDir()
    for name,body:=range map[string]string{"go.mod":"module example.org/ordinary-make-local-spread\n\ngo 1.26.3\n","main.go":fixture}{
     if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil||p==nil{t.Fatal("actual ordinary load",err)}
    if p.Compiler.heapClasses!=""{t.Fatal("unexpected explicit heap profile")}
    p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||q.familyBindings==nil{t.Fatal("actual ordinary preparation",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("ordinary IR",err)}
    count,copied:=0,0
    for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
     if op.Op!=IRAppend{continue};count++
     e:=irRustEmitter{p:p,fn:f,block:block.ID,instructionIndex:at,interfaces:q,defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
     if got:=e.defaultMakeLocalScannedSpreadSite(op);got!=row.accept{t.Fatal("different actual checked make spread proof",got,row.accept)}
     if got:=e.defaultMakeLocalScannedSpreadClasses(op);(got!="")!=row.accept{t.Fatal("different actual pinned class receipt")}
     if !row.accept{continue}
     reject:=func(restore func()){
      got:=e.defaultMakeLocalScannedSpreadSite(op);restore()
      if got||!e.defaultMakeLocalScannedSpreadSite(op){t.Fatal("different copied/restored make spread proof")}
      copied++
     }
     tail:=f.Blocks[block.ID].Instrs[at-1];pid:=tail.Places[0]
     old:=f.Places[pid];wrong:=old;wrong.Field=[]int{1};f.Places[pid]=wrong;reject(func(){f.Places[pid]=old})
     wrong=old;wrong.Parent=f.Blocks[block.ID].Instrs[at-2].Places[0];f.Places[pid]=wrong;reject(func(){f.Places[pid]=old})
     actualStore:=f.Blocks[block.ID].Instrs[at+1];wrongStore:=actualStore
     wrongStore.Inputs=[]IRValueID{op.Inputs[0]};f.Blocks[block.ID].Instrs[at+1]=wrongStore
     reject(func(){f.Blocks[block.ID].Instrs[at+1]=actualStore})
     // A copied range backedge cannot reach a different block.
     oldTerm:=f.Blocks[block.ID].Term;badTerm:=oldTerm;badTerm.Targets=[]IRBlockID{block.ID}
     f.Blocks[block.ID].Term=badTerm;reject(func(){f.Blocks[block.ID].Term=oldTerm})
     for _,bb:=range f.Blocks[1:]{for j,m:=range bb.Instrs{if m.Op==IRMake{
      bad:=m;bad.Symbol=0;f.Blocks[bb.ID].Instrs[j]=bad;reject(func(){f.Blocks[bb.ID].Instrs[j]=m})
     }}}
    }}}
    if count!=1{t.Fatal("different actual append census",count)}
    err=emitTypedIR(p,q)
    if !row.accept{
     if err==nil||!strings.Contains(err.Error(),"append needs the authenticated Go target heap-growth profile")||len(p.Compiler.files)!=0{t.Fatal("different strict ordinary refusal",err)}
     t.Logf("EXACT_MAKE_LOCAL_SCANNED_SPREAD_REFUSAL case=%s layout=%s",row.name,layout)
     return
    }
    if err!=nil||p.Compiler.heapClasses!=""||len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("actual ordinary source emission",err)}
    emitted:=0
    for name,raw:=range p.Compiler.files{if strings.HasPrefix(name,"src/go/")&&strings.HasSuffix(name,".rs"){emitted+=bytes.Count(raw,[]byte("qualified_heap_capacity(old, new_len, 24, true,"))}}
    if emitted!=1||copied!=5{t.Fatal("different actual scanned width emission/restored controls",emitted,copied)}
    t.Logf("EXACT_MAKE_LOCAL_SCANNED_SPREAD_SOURCE case=%s layout=%s width=24 scan=true emitted=%d copied=%d",row.name,layout,emitted,copied)
   })
  }})
 }
}

func TestTypedIRDefaultMakeLocalScannedSpreadOrdinaryParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  source:map[string]string{"go.mod":"module example.org/local-scanned-spread\n\ngo 1.26.3\n","main.go":`package main
type bucket struct { IDs [][]byte; spare [][]byte }
func gather(parts []bucket, reserve int) [][]byte {
 dst:=make([][]byte,0,reserve)
 for _,part:=range parts { dst=append(dst,part.IDs...) }
 return dst
}
func window(parts []bucket,reserve int)([][]byte,[][]byte){
 dst:=make([][]byte,1,reserve)
 dst[0]=[]byte{7}
 alias:=dst[:cap(dst)]
 for _,part:=range parts {dst=append(dst,part.IDs...)}
 return dst,alias
}
func main(){
 parts:=[]bucket{{IDs:[][]byte{{1},{2}},spare:[][]byte{{99}}},{IDs:[][]byte{{3}},spare:[][]byte{{98}}},{IDs:nil}}
 under:=gather(parts,0)
 spare:=gather(parts,6)
 println(len(under),cap(under),under[0][0],under[2][0])
 println(len(spare),cap(spare),spare[0][0],spare[2][0])
 parts[0].IDs[0][0]=9
 println(under[0][0],spare[0][0])
 parts[0].IDs[0]=[]byte{8}
 println(under[0][0],spare[0][0],parts[0].IDs[0][0])
 grown,old:=window(parts,1)
 reused,alias:=window(parts,6)
 println(len(grown),cap(grown),len(old),old[0][0])
 println(len(reused),cap(reused),len(alias),alias[1][0],alias[3][0])
 reused[1]=[]byte{42}
 println(alias[1][0],parts[0].IDs[0][0])
}
`},
  aliases:map[string]string{"example.org/local-scanned-spread":"local_scanned_spread"},
  packages:map[string]string{"main.go":"example.org/local-scanned-spread"},
  expectedStderr:`3 4 1 3
3 6 1 3
9 9
9 9 8
4 6 1 7
4 6 6 8 3
42 8
`,expectedExit:0,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    if bytes.Count(raw,[]byte("qualified_heap_capacity(old, new_len, 24, true,"))!=2||
     bytes.Contains(raw,[]byte("checked ordinary no-growth append proof reached growth")){t.Fatal("different actual ordinary scanned spread source",dir)}
   }
  },
 })
}
