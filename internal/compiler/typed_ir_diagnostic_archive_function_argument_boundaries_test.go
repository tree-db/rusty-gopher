package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Exact checked source/ordinary physical IR stays independently verified.
// Admit only the measured direct contextual nil and nested byte builtin
// subset; the neighboring nil comparison and short-circuit remain refused.
// No private emitter or ordinary startup authority is granted.
func TestTypedIRFiniteArgumentAdjacentSourceBoundaries(t *testing.T){
 const prefix=`package main
func sink(dst []byte,n uint32,ready bool) []byte { return dst }
func caller(dst,tail []byte,n uint32,ready,other bool) []byte {
 return sink(`
 const suffix=`)
}
func main(){ _=caller([]byte{1,2,3},[]byte{4,5},1,true,false) }
`
 for _,tc:=range []struct{
  name,args,reason string
  slot int
  op IROp
  check func(*testing.T,*IRProgram,*IRFunction,*Package,*ast.CallExpr,typedIRArchiveClosureOp,map[IRValueID]typedIRArchiveClosureOp)
 }{
  {"baseline","dst, n, ready","",0,IRLoad,nil},
  {"contextual_nil","nil, n, ready","",0,IRZero,
   func(t *testing.T,p *IRProgram,f *IRFunction,o *Package,c *ast.CallExpr,point typedIRArchiveClosureOp,defs map[IRValueID]typedIRArchiveClosureOp){
    id,ok:=c.Args[0].(*ast.Ident);row:=defs[point.row.Inputs[0]].row
    if !ok||o.Info.Uses[id]!=types.Universe.Lookup("nil")||len(row.Inputs)!=0||len(row.Places)!=0||
       !typedIRArchiveFocusCrossByteSlice(p.Types[f.Values[point.row.Inputs[0]].Type].Go){t.Fatal("different actual contextual canonical nil slice zero")}
   }},
  {"nested_make","make([]byte,len(dst)), n, ready","",0,IRMake,
   func(t *testing.T,p *IRProgram,f *IRFunction,o *Package,c *ast.CallExpr,point typedIRArchiveClosureOp,defs map[IRValueID]typedIRArchiveClosureOp){
    x,ok:=c.Args[0].(*ast.CallExpr);if !ok{t.Fatal("different checked make source")}
    id,ok:=x.Fun.(*ast.Ident);row:=defs[point.row.Inputs[0]].row
    if !ok||o.Info.Uses[id]!=types.Universe.Lookup("make")||len(x.Args)!=2||len(row.Inputs)!=1||defs[row.Inputs[0]].row.Op!=IRLen||
       !o.Info.Types[x.Args[0]].IsType()||len(row.Places)!=0{t.Fatal("different checked nested allocation physical operands")}
   }},
  {"nested_make_two_bounds","make([]byte,len(dst),cap(dst)), n, ready","",0,IRMake,
   func(t *testing.T,p *IRProgram,f *IRFunction,o *Package,c *ast.CallExpr,point typedIRArchiveClosureOp,defs map[IRValueID]typedIRArchiveClosureOp){
    x,ok:=c.Args[0].(*ast.CallExpr);if !ok||len(x.Args)!=3{t.Fatal("different checked two-bound allocation source")}
    id,ok:=x.Fun.(*ast.Ident);row:=defs[point.row.Inputs[0]].row
    if !ok||o.Info.Uses[id]!=types.Universe.Lookup("make")||!o.Info.Types[x.Args[0]].IsType()||
       len(row.Inputs)!=2||defs[row.Inputs[0]].row.Op!=IRLen||defs[row.Inputs[1]].row.Op!=IRCap{t.Fatal("different checked allocation bounds")}
   }},
  {"nested_spread","append(dst,tail...), n, ready","",0,IRAppend,
   func(t *testing.T,p *IRProgram,f *IRFunction,o *Package,c *ast.CallExpr,point typedIRArchiveClosureOp,defs map[IRValueID]typedIRArchiveClosureOp){
    x,ok:=c.Args[0].(*ast.CallExpr);if !ok{t.Fatal("different checked append source")}
    id,ok:=x.Fun.(*ast.Ident);row:=defs[point.row.Inputs[0]].row
    if !ok||o.Info.Uses[id]!=types.Universe.Lookup("append")||!x.Ellipsis.IsValid()||!row.Spread||len(row.Inputs)!=2||
       row.Inputs[0]==row.Inputs[1]||defs[row.Inputs[0]].row.Op!=IRLoad||defs[row.Inputs[1]].row.Op!=IRLoad{t.Fatal("different checked nested spread descriptor operands")}
   }},
  {"nested_copy","dst, uint32(copy(dst,tail)), ready","",1,IRConvert,
   func(t *testing.T,p *IRProgram,f *IRFunction,o *Package,c *ast.CallExpr,point typedIRArchiveClosureOp,defs map[IRValueID]typedIRArchiveClosureOp){
    x,ok:=c.Args[1].(*ast.CallExpr);if !ok||len(x.Args)!=1||!o.Info.Types[x.Fun].IsType(){t.Fatal("different actual contextual converted copy source")}
    call,ok:=x.Args[0].(*ast.CallExpr);if !ok{t.Fatal("different nested copy source")};id,ok:=call.Fun.(*ast.Ident)
    row:=defs[point.row.Inputs[1]].row
    if !ok||o.Info.Uses[id]!=types.Universe.Lookup("copy")||len(row.Inputs)!=1{t.Fatal("different checked nested copy conversion")}
    copyRow:=defs[row.Inputs[0]].row
    if copyRow.Op!=IRCopy||len(copyRow.Inputs)!=2||copyRow.Inputs[0]==copyRow.Inputs[1]{t.Fatal("different checked nested copy physical operands")}
   }},
  {"slice_nil_argument","dst, n, dst==nil","different supported checked binary argument operator",2,IRIsNil,
   func(t *testing.T,p *IRProgram,f *IRFunction,o *Package,c *ast.CallExpr,point typedIRArchiveClosureOp,defs map[IRValueID]typedIRArchiveClosureOp){
    x,ok:=c.Args[2].(*ast.BinaryExpr);if !ok||x.Op!=token.EQL{t.Fatal("different actual checked nil comparison")}
    id,ok:=x.Y.(*ast.Ident);row:=defs[point.row.Inputs[2]].row
    if !ok||o.Info.Uses[id]!=types.Universe.Lookup("nil")||row.Token!=token.EQL||len(row.Inputs)!=1||defs[row.Inputs[0]].row.Op!=IRLoad{t.Fatal("different actual nil comparison producer")}
   }},
  {"short_circuit_argument","dst, n, ready&&other","different original argument physical producer/source order",2,IRLoad,
   func(t *testing.T,p *IRProgram,f *IRFunction,o *Package,c *ast.CallExpr,point typedIRArchiveClosureOp,defs map[IRValueID]typedIRArchiveClosureOp){
    x,ok:=c.Args[2].(*ast.BinaryExpr);if !ok||x.Op!=token.LAND{t.Fatal("different checked short-circuit source")}
    // Before the outer j>0 order check, visit of the first lexical
    // argument must refuse that pre-join source producer against the
    // post-join call consumer. Both prior operands are pre-join.
    row:=defs[point.row.Inputs[2]]
    if row.block!=point.block||len(row.row.Places)!=1||defs[point.row.Inputs[0]].block==point.block||defs[point.row.Inputs[1]].block==point.block||len(f.Blocks)<=3{t.Fatal("different actual join-load/cross-block argument boundary")}
   }},
 }{
  t.Run(tc.name,func(t *testing.T){
   p:=diagnosticCheckedCommand(t,prefix+tc.args+suffix)
   b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
   var f *IRFunction
   for _,frame:=range p.Functions{if frame.Decl!=nil&&frame.Decl.Name.Name=="caller"{if f!=nil{t.Fatal("duplicate actual checked caller")};f=frame}}
   if f==nil||!typedIRDiagnosticPristine(f){t.Fatal("missing actual checked private source shell")}
   if e=lowerIRFunction(p,b,f);e!=nil{t.Fatal(e)}
   if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("ordinary physical source failed verification",e)}
   owner:=p.SourcePackage(f.Package)
   var call *ast.CallExpr
   ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.CallExpr);ok{
    if id,ok:=x.Fun.(*ast.Ident);ok&&id.Name=="sink"{
     fn,ok:=owner.Info.Uses[id].(*types.Func)
     if !ok||fn==nil||fn.Pkg()!=owner.Info.Defs[f.Decl.Name].Pkg()||call!=nil{t.Fatal("different actual direct checked source target")}
     call=x
    }
   };return true})
   if call==nil||len(call.Args)!=3{t.Fatal("missing actual checked direct source arguments")}
   var point typedIRArchiveClosureOp
   defs:=map[IRValueID]typedIRArchiveClosureOp{}
   for i:=1;i<len(f.Blocks);i++{block:=&f.Blocks[i];for j:=range block.Instrs{
    op:=&block.Instrs[j];row:=typedIRArchiveClosureOp{block:block.ID,index:j,row:op}
    if op.Op==IRCall&&op.Span==p.SpanNode(call){if point.row!=nil{t.Fatal("duplicate actual checked direct call")};point=row}
    for _,id:=range op.Results{if defs[id].row!=nil{t.Fatal("duplicate actual SSA producer")};defs[id]=row}
   }}
   if point.row==nil||len(point.row.Inputs)!=3||defs[point.row.Inputs[tc.slot]].row==nil||
      defs[point.row.Inputs[tc.slot]].row.Op!=tc.op{t.Fatal("different actual checked argument producer")}
   if tc.check!=nil{tc.check(t,p,f,owner,call,point,defs)}
   result,e:=typedIRArchiveCrossVerifyArguments(p,b,f,owner,call,point,defs)
   if tc.reason==""{
    if e!=nil||len(result)!=3{t.Fatal("different actual checked argument receipt",e)}
    // Copies retain ordinarily valid physical IR; only the checked
    // source-operand join must refuse reordered same-type operands.
    if tc.name=="nested_make_two_bounds"||tc.name=="nested_spread"||tc.name=="nested_copy"{
     target:=defs[point.row.Inputs[tc.slot]]
     if tc.name=="nested_copy"{target=defs[target.row.Inputs[0]]}
     cloned:=*f;cloned.Blocks=append([]IRBlock(nil),f.Blocks...)
     block:=&cloned.Blocks[target.block];block.Instrs=append([]IRInstr(nil),block.Instrs...)
     op:=&block.Instrs[target.index];op.Inputs=append([]IRValueID(nil),op.Inputs...)
     if len(op.Inputs)!=2||f.Values[op.Inputs[0]].Type!=f.Values[op.Inputs[1]].Type{t.Fatal("wrong actual same-type nested operand control")}
     op.Inputs[0],op.Inputs[1]=op.Inputs[1],op.Inputs[0]
     requireCopiedFiniteArgumentRefusal(t,p,b,&cloned,owner,call,"different original argument physical producer/source order")
    }
    if tc.name=="nested_copy"{
     // The two load producers are physically in the same block and
     // both precede the copy. Swapping only their instruction order
     // retains dominance/types and the final direct-call producer
     // order, but hoists an inner source load before the prior sibling.
     outer:=defs[point.row.Inputs[0]]
     cv:=defs[point.row.Inputs[1]];copyRow:=defs[cv.row.Inputs[0]]
     inner:=defs[copyRow.row.Inputs[0]]
     if outer.row.Op!=IRLoad||inner.row.Op!=IRLoad||outer.block!=inner.block||outer.block!=point.block||
        outer.index>=inner.index||inner.index>=copyRow.index||copyRow.index>=cv.index||cv.index>=point.index{
      t.Fatal("different actual nested hoist control baseline")
     }
     cloned:=*f;cloned.Blocks=append([]IRBlock(nil),f.Blocks...)
     block:=&cloned.Blocks[outer.block];block.Instrs=append([]IRInstr(nil),block.Instrs...)
     block.Instrs[outer.index],block.Instrs[inner.index]=block.Instrs[inner.index],block.Instrs[outer.index]
     requireCopiedFiniteArgumentRefusal(t,p,b,&cloned,owner,call,"different checked nested argument subtree evaluation order")
    }
    if tc.name=="contextual_nil"{
     // A copied source-zero extent mismatch is a receipt-only
     // negative; do not claim this artificial frame is verifier-valid.
     cloned:=*f;cloned.Blocks=append([]IRBlock(nil),f.Blocks...)
     z:=defs[point.row.Inputs[0]];block:=&cloned.Blocks[z.block];block.Instrs=append([]IRInstr(nil),block.Instrs...)
     block.Instrs[z.index].Span.Start++
     copied,producers:=finiteArgumentBoundaryRows(t,p,&cloned,call)
     if rs,e:=typedIRArchiveCrossVerifyArguments(p,b,&cloned,owner,call,copied,producers);e==nil||rs!=nil||!strings.Contains(e.Error(),"different original argument physical producer/source order"){
      t.Fatalf("different copied nil source extent accepted: %v",e)
     }
    }
    return
   }
   if e==nil||result!=nil||!strings.Contains(e.Error(),tc.reason){t.Fatalf("different measured conservative source proof refusal: %v",e)}
   t.Logf("ordinary source IR verified; private argument source proof refused: %s",e)
  })
 }
}

func finiteArgumentBoundaryRows(t *testing.T,p *IRProgram,f *IRFunction,call *ast.CallExpr)(typedIRArchiveClosureOp,map[IRValueID]typedIRArchiveClosureOp){
 t.Helper()
 var point typedIRArchiveClosureOp
 defs:=map[IRValueID]typedIRArchiveClosureOp{}
 for i:=1;i<len(f.Blocks);i++{block:=&f.Blocks[i];for j:=range block.Instrs{
  op:=&block.Instrs[j];row:=typedIRArchiveClosureOp{block:block.ID,index:j,row:op}
  if op.Op==IRCall&&op.Span==p.SpanNode(call){if point.row!=nil{t.Fatal("duplicate copied direct source call")};point=row}
  for _,id:=range op.Results{if defs[id].row!=nil{t.Fatal("duplicate copied SSA producer")};defs[id]=row}
 }}
 if point.row==nil{t.Fatal("missing copied actual call")}
 return point,defs
}
func requireCopiedFiniteArgumentRefusal(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,owner *Package,call *ast.CallExpr,reason string){
 t.Helper()
 if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("copied same-type/order control is not ordinary verified IR",e)}
 point,defs:=finiteArgumentBoundaryRows(t,p,f,call)
 if rs,e:=typedIRArchiveCrossVerifyArguments(p,b,f,owner,call,point,defs);e==nil||rs!=nil||!strings.Contains(e.Error(),reason){
  t.Fatalf("copied nested physical operand not specifically refused: %v",e)
 }
}
