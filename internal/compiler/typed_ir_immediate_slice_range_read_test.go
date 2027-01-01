package compiler

import (
	"sort"
	"strings"
	"testing"
)

const typedIRSliceRangeLiveFixture=`package main
func mutate(keep []byte){keep[1]=9}
func main(){
 s:=[]byte{1,2,3};keep:=s
 for i,b:=range s{
  println(i,b)
  if i==0 {mutate(keep);s=append(s,4);s[2]=8;keep[2]=7}
 }
 println(len(s),s[2],keep[2])
 backing:=[4]byte{1,2,3,4};view:=backing[1:3]
 for i,b:=range view{
  println(i,b)
  if i==0{backing[2]=55}
 }
 var none []byte
 for _,b:=range none{println("unreachable",b)}
 println(none==nil,len(none))
}
`

func TestTypedIRImmediateSliceRangeReadSource(t *testing.T){
	for _,row:=range []struct{name,source string;reads,ranges int}{
		{"value-slice-range",`package main
func main(){s:=[]byte{1,2};for _,b:=range s{println(b)}}
`,0,1},
		{"range-and-immediate-read",`package main
func main(){s:=[]byte{1,2};for _,b:=range s{println(b)};println(s[0])}
`,1,1},
		{"direct-only-exact-prior-asset",`package main
func main(){s:=[]byte{1,2};println(s[0])}
`,1,0},
		{"value-array-range-unchanged",`package main
func main(){for _,b:=range [2]byte{1,2}{println(b)}}
`,0,0},
		{"index-only-slice-range-unchanged",`package main
func main(){for i:=range []byte{1,2}{println(i)}}
`,0,0},
		{"nominal-slice-range-unchanged",`package main
type Named []byte
func main(){s:=Named{1,2};for _,b:=range s{println(b)}}
`,0,0},
		{"concrete-generic-slice-range-unchanged",`package main
func each[T any](s []byte,unused T){for _,b:=range s{println(b)}}
func main(){each([]byte{1,2},1);each([]byte{3},true)}
`,0,0},
		{"string-range-unchanged",`package main
func main(){for _,b:=range "xy"{println(b)}}
`,0,0},
	}{
		t.Run(row.name,func(t *testing.T){
			p:=typedIRStringIndexTestProgram(t,row.source)
			q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
			if err!=nil||q==nil{t.Fatal("actual checked ordinary range source",err)}
			if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary range emission",err)}
			body:=string(p.Compiler.files["src/go/main.rs"])
			if body==""||len(typedIRImmediateSliceReadRow.FindAllStringIndex(body,-1))!=row.reads||
				len(typedIRImmediateSliceRangeReadRow.FindAllStringIndex(body,-1))!=row.ranges{
				t.Fatalf("wrong actual read/range site roster: want %d/%d",row.reads,row.ranges)
			}
			want:=genericMemoryRuntime
			if row.reads!=0||row.ranges!=0{
				var ok bool
				want,ok=typedIRImmediateSliceReadRuntime(want)
				if !ok{t.Fatal("missing exact direct read asset")}
			}
			if row.ranges!=0{
				var ok bool
				want,ok=typedIRImmediateSliceRangeReadRuntime(want)
				if !ok||!strings.Contains(body,".range()")||!strings.Contains(body,".read_next()"){
					t.Fatal("missing actual sampled-header range variant")
				}
			}
			if string(p.Compiler.files["src/go_memory.rs"])!=want{t.Fatal("different actual selected read/range runtime")}
		})
	}
	direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
	if !ok{t.Fatal("missing exact previous read runtime")}
	if _,ok=typedIRImmediateSliceRangeReadRuntime(direct+"\n");ok{t.Fatal("changed prior read variant accepted")}
}

// Same exact ordinary types and dominance still do not authorize a
// range on the previously sampled descriptor or a different source
// operand. Both copied controls must remain generically verifier-valid.
func TestTypedIRImmediateSliceRangeReadRetargetRefuses(t *testing.T){
	const source=`package main
func sum(a,b []byte)int{
 n:=0
 for _,x:=range a{n+=int(x)}
 for _,x:=range b{n+=int(x)}
 return n
}
func main(){println(sum([]byte{1},[]byte{2}))}
`
	p:=typedIRStringIndexTestProgram(t,source)
	q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
	if err!=nil||q==nil{t.Fatal("actual ordinary two-loop source",err)}
	var f *IRFunction
	for _,row:=range p.Functions{if row!=nil&&row.Decl!=nil&&row.Decl.Name!=nil&&row.Decl.Name.Name=="sum"{if f!=nil{t.Fatal("duplicate actual function")};f=row}}
	if f==nil{t.Fatal("missing actual two-loop frame")}
	type site struct{block IRBlockID; at int}
	var next []site
	inits:=map[IRValueID]site{}
	instr:=func(s site)*IRInstr{return &f.Blocks[s.block].Instrs[s.at]}
	for _,block:=range f.Blocks[1:]{for at,i:=range block.Instrs{
		if i.Op==IRRangeInit&&len(i.Results)==1{inits[i.Results[0]]=site{block.ID,at}}
		if i.Op==IRRangeNext&&len(i.Inputs)==1{next=append(next,site{block.ID,at})}
	}}
	if len(next)!=2||len(inits)!=2{t.Fatal("different actual iterator roster")}
	sort.Slice(next,func(i,j int)bool{return instr(next[i]).Span.Start<instr(next[j]).Span.Start})
	first,second:=instr(next[0]),instr(next[1])
	left,right:=first.Inputs[0],second.Inputs[0]
	if left==right||f.Values[left].Type!=f.Values[right].Type{t.Fatal("actual same-type distinct iterator state missing")}
	leftInit,rightInit:=instr(inits[left]),instr(inits[right])
	if leftInit.Inputs[0]==rightInit.Inputs[0]||f.Values[leftInit.Inputs[0]].Type!=f.Values[rightInit.Inputs[0]].Type{
		t.Fatal("missing distinct actual same-type source samples")
	}
	allowed:=func(s site)bool{
		e:=irRustEmitter{p:p,fn:f,interfaces:q,block:s.block,instructionIndex:s.at}
		row:=*instr(s)
		legacy,handled,err:=e.memoryRangeNext(row)
		if err!=nil||!handled{t.Fatal("old actual range row",err)}
		e.immediateSliceReads=newTypedIRImmediateSliceReadPlan(e)
		if e.immediateSliceReads==nil{t.Fatal("missing actual ordinary command plan")}
		_,ok:=e.memoryImmediateSliceRangeRead(row,legacy);return ok
	}
	if !allowed(next[0])||!allowed(next[1]){t.Fatal("missing both original actual range proofs")}
	saved:=second.Inputs;second.Inputs=[]IRValueID{left}
	if err=verifyTypedIR(p);err!=nil{second.Inputs=saved;t.Fatal("copied iterator retarget must remain generically verifier-valid",err)}
	bad:=allowed(next[0])||allowed(next[1])
	second.Inputs=saved
	if bad{t.Fatal("copied double-consumed/different source iterator authorized")}
	saved=rightInit.Inputs;rightInit.Inputs=[]IRValueID{leftInit.Inputs[0]}
	if err=verifyTypedIR(p);err!=nil{rightInit.Inputs=saved;t.Fatal("copied source retarget must remain generically verifier-valid",err)}
	bad=allowed(next[1])
	rightInit.Inputs=saved
	if bad{t.Fatal("copied different exact sampled source authorized")}
	if err=verifyTypedIR(p);err!=nil||!allowed(next[0])||!allowed(next[1]){t.Fatal("restored genuine independent ranges",err)}
}

func TestTypedIRImmediateSliceRangeReadNativeParity(t *testing.T){
	typedIRNumericProductionParityExactHeapSourceFirst(t,"example.invalid/live-slice-range-value",
		func(*testing.T)string{return typedIRSliceRangeLiveFixture},"","0 1\n1 9\n2 7\n4 8 7\n0 2\n1 55\ntrue 0\n")
}
