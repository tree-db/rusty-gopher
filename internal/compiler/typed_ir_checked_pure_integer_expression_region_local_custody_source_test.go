package compiler

import (
    "go/ast"
    "os"
    "path/filepath"
    "testing"
)

// Preserve ordinary frame-owned local custody when an original named
// result or a synchronously captured local is also recorded in Locals.
// The generic region observes the same checked slot at its actual load.
// Stock closure/owner escape restrictions are not changed.
func TestTypedIRCheckedPureIntegerExpressionFrameOwnedLocalCustodySource(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    for _,row:=range []struct{name,source,frame string;stockOwner bool}{
        {"stock_named_result",
            "package main\nimport \"sync/atomic\"\ntype Entry struct{n int}\nfunc run()(i int){slots:=make([]atomic.Pointer[Entry],3);i=1;println(slots[i].Load()==nil);return}\nfunc main(){println(run())}\n",
            "run",true},
        {"ordinary_synchronous_capture",
            "package main\nfunc main(){values:=make([]int,3);i:=0;update:=func(){i=1};update();println(values[i])}\n",
            "main",false},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/pureintegerlocalcustody\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(row.source),0600);e!=nil{t.Fatal(e)}
            p,b,q,stock,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            if e!=nil||p==nil||b==nil||q==nil{t.Fatal("actual frame-owned source/IR",e)}
            var f *IRFunction
            for _,candidate:=range p.Functions{
                if candidate!=nil&&candidate.Decl!=nil&&candidate.Decl.Name!=nil&&candidate.Decl.Name.Name==row.frame&&candidate.Closure==0{
                    if f!=nil{t.Fatal("different actual selected source caller census")}
                    f=candidate
                }
            }
            if f==nil{t.Fatal("missing actual ordinary selected caller")}
            caller:=b.Graph.Instance(f.Instance)
            if caller==nil||caller.Decl!=f.Decl||caller.Package==nil||caller.Package.Info==nil{t.Fatal("missing actual checked caller source metadata")}
            var index *ast.IndexExpr
            var update ast.Node
            ast.Inspect(f.Body,func(n ast.Node)bool{
                if call,ok:=n.(*ast.CallExpr);ok{
                    if id,ok:=call.Fun.(*ast.Ident);ok&&id.Name=="update"{update=call}
                }
                if x,ok:=n.(*ast.IndexExpr);ok{
                    tv,known:=caller.Package.Info.Types[x]
                    if !known{t.Fatal("missing actual checked index/type-instantiation metadata")}
                    // A single generic type argument is also encoded
                    // as ast.IndexExpr. Only the actual checked
                    // runtime indexing expression is the proof target.
                    if tv.IsType(){return true}
                    if !tv.IsValue(){t.Fatal("different actual checked runtime index")}
                    if index!=nil{t.Fatal("different actual source index census")}
                    index=x
                }
                return true
            })
            if index==nil{t.Fatal("missing actual source local index")}
            span:=p.SpanNode(index.Index)
            if span.File==0||span.Start<0||span.End<=span.Start||span.End>len(row.source)||row.source[span.Start:span.End]!="i"{
                t.Fatal("different actual source local identifier")
            }
            var selected IRPlace
            for _,pl:=range f.Places[1:]{
                if pl.Kind==IRPlaceIndex&&pl.Span==p.SpanNode(index){
                    if selected.ID!=0{t.Fatal("different actual indexed place census")}
                    selected=pl
                }
            }
            if selected.ID==0||selected.Index==0||selected.Base==0{t.Fatal("missing actual loaded-header/index place")}
            type site struct{block IRBlockID;at int;instr IRInstr}
            producer:=func(v IRValueID)site{
                var s site;count:=0
                for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
                    for _,result:=range i.Results{if result==v{s=site{block.ID,j,i};count++}}
                }}
                if count!=1{t.Fatal("different actual unique producer",v)}
                return s
            }
            header,ending:=producer(selected.Base),producer(selected.Index)
            if header.block==0||header.block!=ending.block||header.at>=ending.at||ending.instr.Op!=IRLoad||
                ending.instr.Span!=span||len(ending.instr.Places)!=1{t.Fatal("different actual sampled local index load")}
            localID:=ending.instr.Places[0]
            if localID==0||int(localID)>=len(f.Places){t.Fatal("actual local index place ID")}
            localPlace:=f.Places[localID]
            if localPlace.Kind!=IRPlaceSymbol||localPlace.Symbol==0{t.Fatal("actual local symbol place")}
            slot:=localPlace.Symbol
            count:=0;for _,id:=range f.Locals{if id==slot{count++}}
            if count!=1{t.Fatal("actual unique frame-owned local index slot")}
            group:=f.CapturedCells
            if row.stockOwner{group=f.Results}
            count=0;for _,id:=range group{if id==slot{count++}}
            if count!=1{t.Fatal("actual expected named result or captured local cell")}
            for _,id:=range f.Captures{if id==slot{t.Fatal("outer capture is not frame-owned local custody")}}
            if row.stockOwner{
                if stock==nil||stock.atomics==nil{t.Fatal("missing actual stock owner binding")}
                slice,e:=stock.atomics.pointerSliceFrame(f)
                if e!=nil||slice==nil||slice.indices[selected.ID]!=index{t.Fatal("actual prior direct stock slice index support",e)}
            }else{
                if update==nil{t.Fatal("missing actual checked synchronous update call")}
                count=0
                for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
                    if i.Op==IRCall&&i.Span==p.SpanNode(update){
                        if block.ID!=header.block||j>=header.at{t.Fatal("local captured cell must be sampled after synchronous update")}
                        count++
                    }
                }}
                if count!=1{t.Fatal("actual one synchronous update call before index")}
            }
            proof:=typedIRCheckedPureIntegerExpressionFor(p,b,f,index.Index)
            if proof==nil||!proof.matchesActualRegion(header.block,header.at+1,ending.at,selected.Index,selected.ID){t.Fatal("actual checked frame-owned local integer proof")}
            if e=emitTypedIR(p,q);e!=nil||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual restored ordinary emitted source",e)}
        })
    }
}
