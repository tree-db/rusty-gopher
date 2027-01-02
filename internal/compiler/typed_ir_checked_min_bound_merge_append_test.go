package compiler
import(
 "bytes"
 "go/constant"
 "strings"
 "testing"
)

const typedIRMinBoundMergeScalarSource=`package main
func merge(left,right []int)[]int{
 dst:=make([]int,0,min(len(left),len(right)))
 i,j:=0,0
 for i<len(left)&&j<len(right){
  if left[i]==right[j]{
   dst=append(dst,left[i])
   i++
   j++
  }else if left[i]<right[j]{
   i++
  }else{
   j++
  }
 }
 return dst
}
func main(){
 x:=merge([]int{1,2,4},[]int{2,3,4,7})
 println(len(x),cap(x),x[0],x[1])
}
`
const typedIRMinBoundMergeScannedSource=`package main
import "bytes"
func merge(left,right [][]byte)[][]byte{
 dst:=make([][]byte,0,min(len(left),len(right)))
 i,j:=0,0
 for i<len(left)&&j<len(right){
  order:=bytes.Compare(left[i],right[j])
  if order==0{
   dst=append(dst,left[i])
   i++
   j++
  }else if order<0{
   i++
  }else{
   j++
  }
 }
 return dst
}
func main(){
 x:=merge([][]byte{{1},{2},{4}},[][]byte{{2},{3},{4},{7}})
 println(len(x),cap(x),x[0][0],x[1][0])
}
`
func TestTypedIRCheckedMinBoundMergeActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 cases:=[]struct{name,source string;positive bool}{
  {"scalar",typedIRMinBoundMergeScalarSource,true},
  {"scanned",typedIRMinBoundMergeScannedSource,true},
  {"one-counter",strings.Replace(typedIRMinBoundMergeScalarSource,"   j++\n  }else if","  }else if",1),false},
  {"counter-reset",strings.Replace(typedIRMinBoundMergeScalarSource,"   j++\n  }else if","   j=0\n  }else if",1),false},
  {"input-mutation",strings.Replace(typedIRMinBoundMergeScalarSource,"   j++\n  }else if","   j++\n   left=left[:len(left)-1]\n  }else if",1),false},
  {"header-mutation",strings.Replace(typedIRMinBoundMergeScalarSource,"   j++\n  }else if","   j++\n   dst=dst[:0]\n  }else if",1),false},
 }
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  for _,row:=range cases{t.Run(layout+"-"+row.name,func(t *testing.T){
   actualSource:=row.source
   if !row.positive{actualSource=strings.Replace(actualSource,"println(len(x),cap(x),x[0],x[1])","println(len(x),cap(x))",1)}
   p:=readableStraightActualSource(t,actualSource)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary source graph",err)}
   sites,copies:=0,0
   for _,f:=range p.Functions{if f==nil{continue};for _,bb:=range f.Blocks[1:]{for k,op:=range bb.Instrs{
    if op.Op!=IRAppend{continue}
    sites++
    e:=irRustEmitter{p:p,fn:f,interfaces:q,block:bb.ID,instructionIndex:k}
    proof:=e.checkedOrdinaryMinBoundMergeAppend(op)
    if (proof!=nil)!=row.positive{typedIRMapRangeNoGrowthLog(t,p,f);t.Fatal("different actual min-bound merge proof",row.name,proof)}
    if !row.positive{if e.checkedOrdinaryNoGrowthAppend(op)!=nil{t.Fatal("unsupported merge acquired ordinary no-growth")};continue}
    if proof.Added!=1||proof.SliceSlot==0||proof.GuardBlock==0||e.checkedOrdinaryNoGrowthAppend(op)==nil{t.Fatal("missing canonical ordinary no-growth receipt",proof)}
    head:=&f.Blocks[proof.GuardBlock]
    app:=&f.Blocks[proof.AppendBlock]
    // Each copied row is a same-type operand or control alteration;
    // restore the original actual source and physical graph before
    // any emission. No copied proof may survive.
    check:=func(label string,restore func()){
     t.Helper()
     got:=e.checkedOrdinaryMinBoundMergeAppend(op)
     restore()
     if got!=nil||verifyTypedIRFunction(p,f)!=nil||e.checkedOrdinaryMinBoundMergeAppend(op)==nil{t.Fatal(label,got)}
     copies++
    }
    pid:=head.Instrs[1].Places[0]
    old:=f.Places[pid]
    if len(f.Params)!=2||old.Symbol!=f.Params[0]||p.Symbols[f.Params[0]].Type!=p.Symbols[f.Params[1]].Type{t.Fatal("different real guard source")}
    changed:=old;changed.Symbol=f.Params[1];f.Places[pid]=changed
    check("copied other slice guard",func(){f.Places[pid]=old})
    inc:=app.Instrs[11]
    changedInc:=inc;changedInc.Constant=constant.MakeInt64(0);app.Instrs[11]=changedInc
    check("copied zero progress on second counter",func(){app.Instrs[11]=inc})
    targets:=head.Term.Targets
    head.Term.Targets=[]IRBlockID{targets[1],targets[0]}
    check("copied inverted short circuit edge",func(){head.Term.Targets=targets})
    store:=app.Instrs[5]
    changedStore:=typedIRRecoverCopiedInstruction(store);changedStore.Inputs[0]=op.Inputs[0];app.Instrs[5]=changedStore
    check("copied append old header store",func(){app.Instrs[5]=store})
    if row.name=="scanned"{
     found:=0
     for _,predicate:=range f.Blocks[1:]{for idx,actual:=range predicate.Instrs{
      if actual.Op!=IRCall||actual.Instance==0||actual.Symbol==0||int(actual.Symbol)>=len(p.Symbols)||!p.Symbols[actual.Symbol].External{continue}
      found++;prior:=actual
      changed:=prior;changed.Instance=0;f.Blocks[predicate.ID].Instrs[idx]=changed
      check("copied missing checked direct predicate instance",func(){f.Blocks[predicate.ID].Instrs[idx]=prior})
      changed=prior;changed.Instance=f.Instance;f.Blocks[predicate.ID].Instrs[idx]=changed
      check("copied unrelated direct predicate instance",func(){f.Blocks[predicate.ID].Instrs[idx]=prior})
     }}
     if found!=1{t.Fatal("different actual external indexed predicate sites",found)}
    }
   }}}
   if sites!=1{t.Fatal("different actual append sites",sites)}
   err=emitTypedIR(p,q)
   if row.positive{
    wantCopies:=4;if row.name=="scanned"{wantCopies=6}
    if err!=nil||copies!=wantCopies{t.Fatal("actual min-bound merge ordinary source",err,copies)}
    raw:=p.Compiler.files["src/go/main.rs"]
    if bytes.Count(raw,[]byte("checked ordinary no-growth append proof reached growth"))!=1||bytes.Contains(raw,[]byte("qualified_heap_capacity("))||len(p.Compiler.files["go2rust-append-profile.json"])!=0{t.Fatal("different emitted no-growth authority")}
    t.Logf("EXACT_ORDINARY_MIN_BOUND_MERGE layout=%s kind=%s sites=%d copied=%d",layout,row.name,sites,copies)
   }else{
    if err==nil||!strings.Contains(err.Error(),"append needs the authenticated Go target heap-growth profile"){t.Fatal("different unsupported merge boundary",err)}
    t.Logf("EXACT_ORDINARY_MIN_BOUND_MERGE_REFUSAL layout=%s kind=%s",layout,row.name)
   }
  })}
 }
}


// The independent valid native witness includes scanned-element alias
// effects, fresh output storage, exact capacity and nil/empty cases.
// The standard ordinary CLI parity harness compares both naming layouts
// with the complete native stream. No heap-growth profile is supplied.
func TestTypedIRCheckedMinBoundMergeOrdinaryParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  source:map[string]string{"go.mod":"module example.org/ordinary-min-bound-merge\n\ngo 1.26.3\n","main.go":`package main
import "bytes"
func mergeInts(left,right []int)[]int{
 dst:=make([]int,0,min(len(left),len(right)))
 i,j:=0,0
 for i<len(left)&&j<len(right){
  if left[i]==right[j]{
   dst=append(dst,left[i])
   i++
   j++
  }else if left[i]<right[j]{
   i++
  }else{
   j++
  }
 }
 return dst
}
func mergeBytes(left,right [][]byte)[][]byte{
 dst:=make([][]byte,0,min(len(left),len(right)))
 i,j:=0,0
 for i<len(left)&&j<len(right){
  order:=bytes.Compare(left[i],right[j])
  if order==0{
   dst=append(dst,left[i])
   i++
   j++
  }else if order<0{
   i++
  }else{
   j++
  }
 }
 return dst
}
func showInts(tag string,v []int){
 println(tag,len(v),cap(v),v==nil)
 for i,x:=range v{println("int",i,x)}
}
func showBytes(tag string,v [][]byte){
 println(tag,len(v),cap(v),v==nil)
 for i,x:=range v{
  println("elem",i,len(x),x==nil)
  for j,b:=range x{println("byte",j,b)}
 }
}
func main(){
 var ni []int
 showInts("int-nil",mergeInts(ni,[]int{1,2}))
 showInts("int-empty",mergeInts([]int{},[]int{}))
 showInts("int-match",mergeInts([]int{1,2,4},[]int{0,2,3,4,5}))
 showInts("int-repeat",mergeInts([]int{1,1,1,2,4},[]int{1,1,2,3}))
 showInts("int-disjoint-a",mergeInts([]int{-4,-3},[]int{1,2,3}))
 showInts("int-disjoint-b",mergeInts([]int{9,10,11},[]int{1}))
 showInts("int-all",mergeInts([]int{1,2,3},[]int{1,2,3}))
 var nb [][]byte
 showBytes("bytes-nil",mergeBytes(nb,[][]byte{{1}}))
 showBytes("bytes-empty",mergeBytes([][]byte{},[][]byte{}))
 showBytes("bytes-repeat",mergeBytes([][]byte{{},{0},{0},{1},{255}},[][]byte{nil,{0},{1},{254},{255}}))
 showBytes("bytes-disjoint",mergeBytes([][]byte{{8},{9}},[][]byte{{1},{2},{3}}))
 left:=[][]byte{{1},{2},{4}}
 right:=[][]byte{{0},{2},{3},{4},{5}}
 out:=mergeBytes(left,right)
 showBytes("bytes-match",out)
 left[1][0]=9
 showBytes("bytes-element-mutate",out)
 left[1]=[]byte{77}
 showBytes("bytes-row-reassign",out)
 out[1]=[]byte{8}
 showBytes("bytes-fresh-output",out)
 showBytes("bytes-left",left)
}
`},
  aliases:map[string]string{"example.org/ordinary-min-bound-merge":"ordinary_min_bound_merge"},
  packages:map[string]string{"main.go":"example.org/ordinary-min-bound-merge"},
  expectedStderr:`int-nil 0 0 false
int-empty 0 0 false
int-match 2 3 false
int 0 2
int 1 4
int-repeat 3 4 false
int 0 1
int 1 1
int 2 2
int-disjoint-a 0 2 false
int-disjoint-b 0 1 false
int-all 3 3 false
int 0 1
int 1 2
int 2 3
bytes-nil 0 0 false
bytes-empty 0 0 false
bytes-repeat 4 5 false
elem 0 0 false
elem 1 1 false
byte 0 0
elem 2 1 false
byte 0 1
elem 3 1 false
byte 0 255
bytes-disjoint 0 2 false
bytes-match 2 3 false
elem 0 1 false
byte 0 2
elem 1 1 false
byte 0 4
bytes-element-mutate 2 3 false
elem 0 1 false
byte 0 9
elem 1 1 false
byte 0 4
bytes-row-reassign 2 3 false
elem 0 1 false
byte 0 9
elem 1 1 false
byte 0 4
bytes-fresh-output 2 3 false
elem 0 1 false
byte 0 9
elem 1 1 false
byte 0 8
bytes-left 3 3 false
elem 0 1 false
byte 0 1
elem 1 1 false
byte 0 77
elem 2 1 false
byte 0 4
`,expectedExit:0,canonicalStockIterStartup:true,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    if bytes.Count(raw,[]byte("checked ordinary no-growth append proof reached growth"))!=2||
     bytes.Contains(raw,[]byte("qualified_heap_capacity(")){t.Fatal("different actual ordinary bounded merge source",dir)}
   }
  },
 })
}
