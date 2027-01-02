package compiler

import (
 "bytes"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestTypedIRDefaultFreshInterfaceSpreadSource(t *testing.T){
 typedIRMathPureTestProfile(t)
 const common=`package main
type I interface{ M() int }
type N int
func(n N) M() int{return int(n)}
`
 for _,row:=range []struct{name,mod string;files map[string]string;accept bool}{
 {"original-module","module m\n\ngo 1.20\n",map[string]string{
  "main.go":"package main\n\nimport \"m/sub\"\n\nfunc main() { sub.F() }\n",
  "sub/sub.go":`package sub

type iface interface{ m() }

func F() {
	f := func(rt []iface) []iface {
		return append([]iface{}, rt...)
	}
	f(nil)
}
`},true},
 {"fresh-function","module example.org/interface-spread\n\ngo 1.26.3\n",map[string]string{"main.go":common+`
func copyI(src []I) []I {return append([]I{},src...)}
func main(){
 a:=[]I{N(7),N(8),N(9)}
 b:=copyI(a);b[0]=N(11)
 n:=copyI(nil);z:=copyI([]I{})
 c:=copyI([]I{N(1)});d:=copyI([]I{N(1),N(2),N(3),N(4),N(5),N(6),N(7),N(8),N(9)})
 println(a[0].M(),b[0].M(),len(b),cap(b),n==nil,z==nil,len(n),cap(n),len(z),cap(z),len(c),cap(c),len(d),cap(d))
}
`},true},
 {"fresh-closure","module example.org/interface-spread\n\ngo 1.26.3\n",map[string]string{"main.go":common+`
func main(){ f:=func(src []I) []I{return append([]I{},src...)};a:=[]I{N(3)};b:=f(a);b[0]=N(4);println(a[0].M(),b[0].M(),len(b),cap(b),f(nil)==nil) }
`},true},
 {"existing-dst","module example.org/interface-spread\n\ngo 1.26.3\n",map[string]string{"main.go":common+`
func copyI(dst,src []I) []I {return append(dst,src...)}
func main(){a:=make([]I,0,4);b:=[]I{N(7)};c:=copyI(a,b);println(c[0].M(),len(c),cap(c))}
`},false},
 {"nonempty-literal","module example.org/interface-spread\n\ngo 1.26.3\n",map[string]string{"main.go":common+`
func copyI(src []I) []I {return append([]I{N(1)},src...)}
func main(){a:=[]I{N(7)};b:=copyI(a);println(b[0].M(),b[1].M(),len(b),cap(b))}
`},false},
 }{
  for _,readable:=range []bool{false,true}{
   layout:="default";if readable{layout="readable"}
   t.Run(row.name+"/"+layout,func(t *testing.T){
    dir:=t.TempDir()
    for n,s:=range row.files{
     p:=filepath.Join(dir,n);if e:=os.MkdirAll(filepath.Dir(p),0700);e!=nil{t.Fatal(e)}
     if e:=os.WriteFile(p,[]byte(s),0600);e!=nil{t.Fatal(e)}
    }
    if e:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte(row.mod),0600);e!=nil{t.Fatal(e)}
    p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatal("ordinary load",err)}
    if p.Compiler.heapClasses!=""{t.Fatal("unexpected explicit heap profile")}
    p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
    q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||q.familyBindings==nil{t.Fatal("ordinary preparation",err)}
    if err=verifyTypedIR(p);err!=nil{t.Fatal("actual ordinary IR",err)}
    count,copied:=0,0
    for _,f:=range p.Functions{
     if f==nil{continue}
     for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
      if op.Op!=IRAppend{continue};count++
      e:=irRustEmitter{p:p,fn:f,block:block.ID,instructionIndex:at,interfaces:q,defaultGlobalAppend:&typedIRDefaultGlobalAppendTransaction{program:p}}
      got:=e.defaultFreshInterfaceSpreadClasses(op)!=""
      if got!=row.accept{t.Fatal("different actual fresh scanned spread proof",got,row.accept)}
      if !got{continue}
      wrong:=op;wrong.Inputs=append([]IRValueID(nil),op.Inputs...);wrong.Inputs[0],wrong.Inputs[1]=wrong.Inputs[1],wrong.Inputs[0]
      if e.defaultFreshInterfaceSpreadClasses(wrong)!=""||e.defaultFreshInterfaceSpreadClasses(op)==""{t.Fatal("copied swapped operands accepted")};copied++
      original:=f.Blocks[block.ID].Instrs[0]
      malformed:=original;malformed.Span=f.Blocks[block.ID].Instrs[1].Span
      f.Blocks[block.ID].Instrs[0]=malformed
      wrongAccepted:=e.defaultFreshInterfaceSpreadClasses(op)!=""
      f.Blocks[block.ID].Instrs[0]=original
      if wrongAccepted||e.defaultFreshInterfaceSpreadClasses(op)==""{t.Fatal("copied literal source span accepted")};copied++
     }}
    }
    if count!=1{t.Fatal("different append census",count)}
    err=emitTypedIR(p,q)
    if !row.accept{
     if err==nil||!strings.Contains(err.Error(),"append needs the authenticated Go target heap-growth profile")||len(p.Compiler.files)!=0{t.Fatal("different ordinary refusal",err)}
     t.Logf("EXACT_FRESH_INTERFACE_SPREAD_REFUSAL case=%s layout=%s",row.name,layout);return
    }
    if err!=nil||p.Compiler.heapClasses!=""||len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("actual ordinary source emission",err)}
    emitted:=0
    for n,raw:=range p.Compiler.files{if strings.HasPrefix(n,"src/go/")&&strings.HasSuffix(n,".rs"){emitted+=bytes.Count(raw,[]byte("qualified_heap_capacity(old, new_len, 16, true,"))}}
    if emitted!=1||copied!=2{t.Fatal("different actual scan-aware emission or copied checks",emitted,copied)}
    t.Logf("EXACT_FRESH_INTERFACE_SPREAD_SOURCE case=%s layout=%s scanned=16 emitted=%d copied=%d",row.name,layout,emitted,copied)
   })
  }
 }
}
