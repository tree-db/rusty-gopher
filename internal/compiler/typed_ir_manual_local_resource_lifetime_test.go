package compiler

// Exercise only the reusable instruction-position normal-lifetime
// theorem on real ordinary checked/lowered Go control flow. These are
// scalar functions, not simulated resources or granted provider calls.

import (
	"go/types"
	"runtime"
	"testing"
)

func typedIRManualLocalResourceNeutralLifetimeIR(t *testing.T,body string)(*IRFunction,typedIRManualLocalResourcePosition,typedIRManualLocalResourcePosition,typedIRManualLocalResourcePosition){
	t.Helper()
	const prefix=`package main
func acquire() int { return 13 }
func retire(x int) int { return x + 2 }
func probe(skip,branch bool) int {
`
	p:=diagnosticCheckedCommand(t,prefix+body+"}\nfunc main(){println(probe(false,false))}\n")
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:runtime.Version(),
		GoOS:runtime.GOOS,GoArch:runtime.GOARCH,GoFlags:""}
	b,err:=prepareTypedIRReachableFunctions(p)
	if err!=nil{t.Fatal(err)}
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	inventory,err:=collectTypedIRInterfaceInventory(p,b)
	if err!=nil{t.Fatal(err)}
	roots,err:=inventory.localRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected ordinary neutral roots: %v %v",roots,err)}
	q,err:=inventory.finish()
	if err!=nil{t.Fatal(err)}
	if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
	roots,err=q.dynamicMethodRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected ordinary neutral dynamic roots: %v %v",roots,err)}
	if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
	if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
	if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}

	var f *IRFunction
	for _,x:=range p.Functions{
		if x!=nil&&x.Decl!=nil&&x.Decl.Name.Name=="probe"{
			if f!=nil{t.Fatal("multiple actual neutral source functions")}
			f=x
		}
	}
	if f==nil{t.Fatal("missing actual neutral source function")}
	var construct,store,retire typedIRManualLocalResourcePosition
	var value IRValueID
	for _,block:=range f.Blocks[1:]{
		for j,i:=range block.Instrs{
			if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
			fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
			if fn==nil{continue}
			switch fn.Name(){
			case "acquire":
				if construct.block!=0||len(i.Results)!=1{t.Fatal("different actual neutral acquisition position")}
				construct=typedIRManualLocalResourcePosition{block.ID,j}
				value=i.Results[0]
			case "retire":
				if retire.block!=0{t.Fatal("different actual neutral retirement position")}
				retire=typedIRManualLocalResourcePosition{block.ID,j}
			}
		}
	}
	for _,block:=range f.Blocks[1:]{
		for j,i:=range block.Instrs{
			if i.Op==IRStore&&len(i.Inputs)==1&&value!=0&&i.Inputs[0]==value{
				if store.block!=0{t.Fatal("multiple actual neutral acquisition stores")}
				store=typedIRManualLocalResourcePosition{block.ID,j}
			}
		}
	}
	if construct.block==0||store.block==0||retire.block==0{t.Fatal("missing actual ordinary checked lifetime positions")}
	return f,construct,store,retire
}

func TestTypedIRManualLocalResourceNormalLifetimeOrdinaryIR(t *testing.T){
	cases:=[]struct{name,body string;want,sameBlock bool}{
		{"same_block",`
	x:=acquire()
	y:=retire(x)
	return y
`,true,true},
		{"ordinary_return_before_acquire_and_branch_while_live",`
	if skip { return 0 }
	x:=acquire()
	if branch { println(x) }
	y:=retire(x)
	return y
`,true,false},
		{"normal_return_after_acquire_before_retirement",`
	x:=acquire()
	if branch { return x }
	y:=retire(x)
	return y
`,false,false},
	}
	for _,tc:=range cases{
		t.Run(tc.name,func(t *testing.T){
			f,ctor,store,retire:=typedIRManualLocalResourceNeutralLifetimeIR(t,tc.body)
			if tc.sameBlock&&ctor.block!=retire.block{t.Fatal("neutral same-block source did not lower to the intended actual shape")}
			r,err:=typedIRManualLocalResourceNormalLifetime(f,ctor,store,retire)
			if !tc.want{
				if err==nil||r!=nil{t.Fatal("actual normal return bypasses retirement")}
				return
			}
			if err!=nil||r==nil||!r.before[ctor]||!r.live(retire.block,retire.index)||
				r.live(ctor.block,ctor.index)||r.live(retire.block,retire.index+1){
				t.Fatalf("different actual normal instruction-position lifetime: %v",err)
			}
		})
	}
}
