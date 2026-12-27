package compiler

import (
    "go/ast"
    "go/types"
    "testing"
)

// Observe two fresh ordinary checked programs at the current
// compositional boundary. Existing canonical stock and global
// descriptor custody are established independently in the SAME
// verified program, before checking the old stricter recovery gates.
// No renderer, provider widening, startup execution or old official
// original is invoked by this source-only measurement.
func TestTypedIRRecoverStockAndDescriptorInitializerCompositionFrontier(t *testing.T){
    const prefix=`package main
import "strings"
var storage=make([]byte,3,5)
func observed(s string){
 first:=recover()
 println(strings.Index(s,"x"),first!=nil,recover()==nil)
}
`
    for _,test:=range []struct{name,source string}{
        {"direct_index",prefix+`func guarded(i int){defer observed("xx");println(storage[i])}
func main(){guarded(1);guarded(10);println(strings.Index("y","x"))}
`},
        {"direct_view_observation",prefix+`func guarded(lo,hi int){defer observed("xx");println(len(storage[lo:hi]))}
func main(){guarded(0,4);guarded(-1,3);println(strings.Index("y","x"))}
`},
    }{
        t.Run(test.name,func(t *testing.T){
            p:=typedIRStringIndexTestProgram(t,test.source)
            q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err!=nil||p==nil||q==nil||stock==nil||q.stock!=stock||!stock.matches(p,q)||verifyTypedIR(p)!=nil{
                t.Fatalf("different actual ordinarily checked and verified graph: %v",err)
            }
            if len(p.Packages)!=2||len(p.InitPackages)!=1||p.InitPackages[0]!=1||p.Entry==0||p.Function(p.Entry)==nil{
                t.Fatal("different actual single local source and package initializer graph")
            }
            pkg:=p.Packages[1];src:=p.SourcePackage(1)
            if src==nil||src.Type==nil||src.Info==nil||!src.Type.Complete()||len(src.Type.Imports())!=1||
                len(pkg.InitFuncs)!=0||len(pkg.InitOrder)!=1||len(src.Info.InitOrder)!=1||
                pkg.InitOrder[0]==nil||pkg.InitOrder[0]!=src.Info.InitOrder[0]{
                t.Fatal("different actual checked initializer and exact source identity")
            }
            // Canonical checked import/provider identity and every
            // actual sealed stock source/physical invocation.
            dep:=src.Type.Imports()[0]
            provider:=stock.stringIndex
            if dep.Path()!="strings"||provider==nil||!provider.sealed||provider.program!=p||provider.bindings!=q.familyBindings||
                provider.origin==nil||provider.origin.Pkg()!=dep||!provider.owns(src.Type,dep)||!q.ownsStandardImport(src.Type,dep)||len(provider.sites)!=2{
                t.Fatal("different actual canonical sealed stock source custody")
            }
            for _,site:=range provider.sites{
                if site==nil||site.caller==nil||site.caller.InitOwner||site.source!=src||!provider.owns(site.source.Type,dep){
                    t.Fatal("different actual non-initializer stock site owner")
                }
                actual,e:=provider.checkedSite(site.caller,site.block,site.index)
                if e!=nil||!site.same(actual){t.Fatal("different actual canonical stock physical receipt",e)}
            }
            init:=pkg.InitOrder[0]
            if len(init.Lhs)!=1||init.Lhs[0]==nil||init.Lhs[0].Pkg()!=src.Type||src.Type.Scope().Lookup(init.Lhs[0].Name())!=init.Lhs[0]{
                t.Fatal("different actual package global initializer object")
            }
            object:=init.Lhs[0]
            call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
            if !ok||len(call.Args)!=3||call.Ellipsis.IsValid()||!types.Identical(src.Info.TypeOf(call),types.NewSlice(types.Typ[types.Uint8])){
                t.Fatal("different actual checked slice initializer call")
            }
            callee,ok:=ast.Unparen(call.Fun).(*ast.Ident)
            if !ok||src.Info.Uses[callee]!=types.Universe.Lookup("make"){
                t.Fatal("different actual canonical make source")
            }
            for j,want:=range []string{"3","5"}{
                value:=src.Info.Types[call.Args[j+1]].Value
                if value==nil||value.ExactString()!=want{t.Fatal("different actual fixed source initializer bound")}
            }
            global:=p.symbolIDs[object]
            if global==0||int(global)>=len(p.Symbols){t.Fatal("missing physical global symbol")}
            row:=p.Symbols[global]
            if row.Object!=object||!row.Global||row.External||row.Package!=1||len(pkg.Globals)!=1||pkg.Globals[0]!=global{
                t.Fatal("different exact physical ordinary global symbol roster")
            }
            frame:=p.Function(pkg.InitFunction)
            if frame==nil||!frame.InitOwner||frame.Package!=1||frame.Entry==0||p.Function(frame.Symbol)!=frame{
                t.Fatal("different actual ordinary package initializer frame")
            }
            // Already qualified generic descriptor proof checks the
            // complete actual checked use roster, exact make/store
            // source and physical dominance. It must compose with the
            // actual independently sealed stock proof, not fake a package.
            capacity:=newTypedIRSliceDiagnosticCapacityProof(irRustEmitter{p:p,fn:frame})
            if !capacity.globalDescriptor(row,row.Type){t.Fatal("existing exact generic global descriptor proof refused")}
            opCounts:=map[IROp]int{}
            var made IRValueID;var makeAt,storeAt int=-1,-1;var makeBlock,storeBlock IRBlockID
            for _,block:=range frame.Blocks[1:]{for j,op:=range block.Instrs{
                opCounts[op.Op]++
                switch op.Op{
                case IRConst:
                case IRMake:
                    if made!=0||op.Symbol==0||p.Symbols[op.Symbol].Object!=types.Universe.Lookup("make")||
                        op.Span!=p.SpanNode(call)||op.Type!=row.Type||len(op.Results)!=1||len(op.Inputs)!=2{t.Fatal("different physical initializer make")}
                    made=op.Results[0];makeAt=j;makeBlock=block.ID
                case IRStore:
                    if storeAt!=-1||len(op.Places)!=1||len(op.Inputs)!=1||op.Inputs[0]!=made||
                        !typedIRDiagnosticGlobalHeaderPlace(frame.Places[op.Places[0]],global,row.Type){t.Fatal("different physical initializer store")}
                    storeAt=j;storeBlock=block.ID
                default:t.Fatalf("unexpected ordinary initializer operation %d",op.Op)
                }
            }}
            if made==0||makeBlock!=storeBlock||makeAt>=storeAt||opCounts[IRConst]!=2||opCounts[IRMake]!=1||opCounts[IRStore]!=1||
                !typedIRDiagnosticInitializerGuaranteedPair(frame,makeBlock,makeAt,storeAt){
                t.Fatal("different exact closed ordinary initializer operation/dominance")
            }
            // Independently count the actual source/physical descriptor
            // observation form. Never grant mixed index/view or slice print.
            var indexPlaces,views,observations int
            for _,f:=range p.Functions{for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceIndex{indexPlaces++}}
                for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
                    if op.Op==IRSliceView{views++}
                    if op.Op==IRLen||op.Op==IRCap{observations++}
                }}
            }
            if test.name=="direct_index"{
                if indexPlaces!=1||views!=0||observations!=0{t.Fatal("different direct checked descriptor index shape")}
            }else if indexPlaces!=0||views!=1||observations!=1{t.Fatal("different direct checked descriptor view/observation shape")}
            indexSites,indexOK:=typedIRRecoverIndexSites(p,q)
            slicePlan,sliceOK:=typedIRRecoverSliceIndexes(p)
            if indexOK||indexSites!=nil||sliceOK||slicePlan!=nil{
                t.Fatal("old independent stock/slice fences no longer refuse")
            }
            // This historical measured frontier uses a three-argument
            // initializer in both cases. The new combined profile
            // admits the already checked view, while retaining the
            // existing direct-index three-argument restriction.
            plan:=prepareTypedIRRecover(p,q)
            if test.name=="direct_index"{
                if plan!=nil{t.Fatal("three-argument direct-index recovery unexpectedly admitted")}
            }else if plan==nil||plan.combinedInit==nil||!plan.combinedInit.matches(p,q)||plan.sliceIndexes==nil||
               plan.sliceIndexes.combinedInit!=plan.combinedInit||len(plan.sliceIndexes.views)!=1||len(plan.sliceIndexes.sites)!=0{
                t.Fatal("new exact combined view-only recovery receipt refused")
            }
            t.Logf("verified fresh combined %s: stock sites=%d, source init=%d, init packages=%d, global descriptor proof=true, physical init const/make/store=%d/%d/%d, direct index/view/observation=%d/%d/%d; old stock/slice gates=false/false; composed recovery view-only as expected",
                test.name,len(provider.sites),len(pkg.InitOrder),len(p.InitPackages),opCounts[IRConst],opCounts[IRMake],opCounts[IRStore],indexPlaces,views,observations)
        })
    }
}
