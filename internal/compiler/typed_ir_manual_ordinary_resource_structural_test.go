package compiler

// Actual ordinary checked/lowered Go programs for the pure guarded
// normal CFG and visible borrowed-result consumer geometry. There is
// no simulated resource/hand shell/provider/ordinary input; these
// structural helpers deliberately confer no resource authority.

import (
	"go/ast"
	"go/types"
	"runtime"
	"strings"
	"testing"
)

func typedIRManualOrdinaryResourceNeutralIR(t *testing.T,source string)(*IRProgram,*typedIRInstanceBindings,*IRFunction){
	t.Helper()
	p:=diagnosticCheckedCommand(t,source)
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:runtime.Version(),
		GoOS:runtime.GOOS,GoArch:runtime.GOARCH,GoFlags:""}
	b,err:=prepareTypedIRReachableFunctions(p)
	if err!=nil{t.Fatal(err)}
	if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
	inventory,err:=collectTypedIRInterfaceInventory(p,b)
	if err!=nil{t.Fatal(err)}
	roots,err:=inventory.localRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected ordinary neutral dynamic roots: %v %v",roots,err)}
	q,err:=inventory.finish()
	if err!=nil{t.Fatal(err)}
	if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
	roots,err=q.dynamicMethodRoots()
	if err!=nil||len(roots)!=0{t.Fatalf("unexpected ordinary neutral method roots: %v %v",roots,err)}
	if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
	if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
	if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
	if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
	if p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||p.manualResourcePlan!=nil{
		t.Fatal("unexpected resource input on ordinary neutral structural test")
	}
	var f *IRFunction
	for _,x:=range p.Functions{
		if x!=nil&&x.Decl!=nil&&x.Decl.Name.Name=="probe"{
			if f!=nil{t.Fatal("duplicate actual probe")}
			f=x
		}
	}
	if f==nil{t.Fatal("missing actual original neutral probe")}
	return p,b,f
}

const typedIROrdinaryBorrowedNeutralSource=`package main
func fetch(id uint64)([]byte,error){ return []byte{byte(id),7},nil }
func probe()uint64{
	view,err:=fetch(3)
	if err!=nil{return 0}
	if view==nil{return 1}
	if len(view)==0{return 2}
	return uint64(view[0])
}
func main(){println(probe())}
`

func TestTypedIRManualOrdinaryBorrowedViewActualOrdinarySSA(t *testing.T){
	for _,row:=range []struct{name,old,new string;want bool}{
		{"visible", "", "", true},
		{"cap", "len(view)", "cap(view)", false},
		{"write", "return uint64(view[0])", "view[0]=9;return uint64(view[0])", false},
		{"alias", "return uint64(view[0])", "other:=view;return uint64(other[0])", false},
		{"reslice", "return uint64(view[0])", "view=view[1:];return uint64(view[0])", false},
	}{
		t.Run(row.name,func(t *testing.T){
			source:=typedIROrdinaryBorrowedNeutralSource
			if row.old!=""{
				if strings.Count(source,row.old)!=1{t.Fatal("different exact ordinary source test preimage")}
				source=strings.Replace(source,row.old,row.new,1)
			}
			p,b,f:=typedIRManualOrdinaryResourceNeutralIR(t,source)
			pkg:=p.SourcePackage(f.Package)
			origin,_:=pkg.Type.Scope().Lookup("fetch").(*types.Func)
			if origin==nil{t.Fatal("missing actual ordinary fetch declaration")}
			var block IRBlockID
			index:=-1
			var expression *ast.CallExpr
			for _,row:=range f.Blocks[1:]{for j,i:=range row.Instrs{
				if i.Op!=IRCall||i.Symbol==0||p.Symbols[i.Symbol].Object!=origin{continue}
				if block!=0{t.Fatal("multiple actual ordinary direct call sites")}
				block,index=row.ID,j
				ast.Inspect(f.Body,func(n ast.Node)bool{
					call,ok:=n.(*ast.CallExpr)
					if ok&&p.SpanNode(call)==i.Span{
						if expression!=nil{t.Fatal("duplicate actual original ordinary call span")}
						expression=call
					}
					return true
				})
			}}
			if block==0||index<0||expression==nil{t.Fatal("missing actual original direct tuple call")}
			out,err:=typedIRManualOrdinaryBorrowedViewAt(p,b,f,pkg,block,index,expression)
			if !row.want{
				if err==nil||out!=nil{t.Fatal("unsupported actual view observer accepted")}
				return
			}
			if err!=nil||out==nil||out.site!=nil||out.slot.function!=f||len(out.uses)!=3{
				t.Fatalf("different actual ordinary visible-only SSA shape: %v",err)
			}
			kinds:=map[string]bool{}
			for _,u:=range out.uses{
				kinds[u.kind]=true
				if u.value==0||u.headerPlace==0||u.location.function!=f||u.load.function!=f||
					(u.kind=="index")!=(u.elementPlace!=0){t.Fatal("different actual visible-only value/Place receipt")}
			}
			if !kinds["len"]||!kinds["nil"]||!kinds["index"]{t.Fatal("missing actual visible-only observer")}
		})
	}
}

func TestTypedIRManualOrdinaryGuardedNormalActualCFG(t *testing.T){
	const prefix=`package main
func acquire()(int,error){return 13,nil}
func retire(v int)error{ return nil }
func probe(early bool)bool{
	v,err:=acquire()
	if err!=nil {return false}
`
	const suffix=`
	c:=retire(v)
	return c==nil
}
func main(){println(probe(false))}
`
	for _,row:=range []struct{name,body string;want bool}{
		{"normal", "if early {println(v)}",true},
		{"early_success_return", "if early {return false}",false},
	}{
		t.Run(row.name,func(t *testing.T){
			p,_,f:=typedIRManualOrdinaryResourceNeutralIR(t,prefix+row.body+suffix)
			var acquire,retire IRBlockID
			for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
				if i.Op!=IRCall||i.Symbol==0{continue}
				fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
				if fn==nil{continue}
				switch fn.Name(){
				case "acquire":if acquire!=0{t.Fatal("duplicate actual ordinary acquire")};acquire=block.ID
				case "retire":if retire!=0{t.Fatal("duplicate actual ordinary retire")};retire=block.ID
				}
			}}
			if acquire==0||retire==0{t.Fatal("missing actual ordinary constructor/retirement CFG")}
			term:=f.Blocks[acquire].Term
			if term.Kind!=IRBranch||len(term.Targets)!=2{t.Fatal("missing actual original immediate error guard")}
			region,err:=typedIRManualOrdinaryGuardedNormalRegion(f,acquire,retire,term.Targets[0],term.Targets[1])
			if !row.want{
				if err==nil||region!=nil{t.Fatal("actual normal successful return skipped retirement")}
				return
			}
			if err!=nil||region==nil||!region.before[acquire]||!region.failure[term.Targets[0]]||
				!region.success[retire]||region.failure[retire]||region.after[acquire]{
				t.Fatalf("different actual guarded normal control-flow proof: %v",err)
			}
		})
	}
}


// The measured ordinary constructor has a direct checked error !=
// nil if guard. Exercise the exact original bare comparison's
// untyped bool result and branch through the real ordinary checker
// and lowerer, without any fabricated local-resource shell.
func TestTypedIRManualOrdinaryGuardedActualCheckedErrorComparison(t *testing.T){
	for _,row:=range []struct{name,expr string;want bool}{
		{"actual_not_nil","err!=nil",true},
		{"nil_left","nil!=err",true},
		{"other_operator","err==nil",false},
	}{
		t.Run(row.name,func(t *testing.T){
			if strings.Count(typedIROrdinaryBorrowedNeutralSource,"err!=nil")!=1{t.Fatal("different actual neutral source preimage")}
			src:=strings.Replace(typedIROrdinaryBorrowedNeutralSource,"err!=nil",row.expr,1)
			// A second independently valid not-nil guard has the same
			// operator and checked boolean kind, but a different source
			// expression and actual CFG branch.
			src=strings.Replace(src,"if view==nil","if view!=nil",1)
			p,_,f:=typedIRManualOrdinaryResourceNeutralIR(t,src)
			pkg:=p.SourcePackage(f.Package)
			assign,ok:=f.Body.List[0].(*ast.AssignStmt)
			guard,guardOK:=f.Body.List[1].(*ast.IfStmt)
			if !ok||!guardOK||len(assign.Lhs)!=2{t.Fatal("missing actual original error assignment/guard")}
			cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
			errName,_:=ast.Unparen(assign.Lhs[1]).(*ast.Ident)
			if !ok||errName==nil{t.Fatal("missing actual original error comparison")}
			errVar,_:=pkg.Info.Defs[errName].(*types.Var)
			slot,ok:=typedIRManualResourceSlotFor(p,f,errVar,f.Locals)
			if !ok{t.Fatal("missing actual original materialized error slot")}
			checked,ok:=pkg.Info.TypeOf(cond).(*types.Basic)
			if !ok||checked.Kind()!=types.UntypedBool{t.Fatal("actual bare comparison is not the original untyped bool")}
			var block IRBlockID
			store:=-1
			for _,irBlock:=range f.Blocks[1:]{
				for j,i:=range irBlock.Instrs{
					if i.Op!=IRStore||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places){continue}
					if f.Places[i.Places[0]].Symbol!=slot.symbol{continue}
					if block!=0{t.Fatal("duplicate actual original error store")}
					block,store=irBlock.ID,j
				}
			}
			if block==0||store<0{t.Fatal("missing actual original error store")}
			got,test,ok:=typedIRManualOrdinaryGuardedErrorTestAt(p,f,block,store,guard,cond)
			if !row.want{
				if ok||got!=-1{t.Fatal("actual different original nil comparison operator accepted")}
				return
			}
			if !ok||got<=store||len(test.Results)!=1||
				!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,test.Results[0]),checked){
				t.Fatal("exact original checked untyped bool comparison/branch was refused")
			}
			other,ok:=f.Body.List[2].(*ast.IfStmt)
			if !ok{t.Fatal("missing actual independent ordinary view nil comparison")}
			otherCond,_:=ast.Unparen(other.Cond).(*ast.BinaryExpr)
			if _,_,ok:=typedIRManualOrdinaryGuardedErrorTestAt(p,f,block,store,other,otherCond);ok{
				t.Fatal("actual independent original source comparison accepted for this branch/store")
			}
		})
	}
}
