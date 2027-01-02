package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// Exact selected Join and its ordinary receiverless signature. No
// authority for Builder, panic, or any other stock operation.
func typedIRJoinSignature(fn *types.Func)bool{
 if fn==nil||fn.Origin()!=fn||fn.Name()!="Join"||fn.Pkg()==nil||fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup("Join")!=fn{return false}
 sig,ok:=fn.Type().(*types.Signature)
 return ok&&sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
  irStdSignature(sig,false,[]types.Type{types.NewSlice(types.Typ[types.String]),types.Typ[types.String]},[]types.Type{types.Typ[types.String]})
}

// Exact pinned strings.go and builder.go are authenticated by the
// parent selected source transaction. Rejoin the checked Join body,
// local Builder receiver, exact selected call and constant census.
// The overflow guards are source facts, not an unwind/panic grant.
func typedIRJoinSelectedBody(pkg *types.Package,info *types.Info,fn *types.Func,d *ast.FuncDecl)bool{
 if pkg==nil||info==nil||fn==nil||fn.Pkg()!=pkg||!typedIRJoinSignature(fn)||d==nil||d.Recv!=nil||d.Body==nil||info.Defs[d.Name]!=fn||len(d.Body.List)!=9{return false}
 str,num:=types.Typ[types.String],types.Typ[types.Int]
 builderObj,ok:=pkg.Scope().Lookup("Builder").(*types.TypeName)
 if !ok||builderObj.Pkg()!=pkg{return false}
 builder,ok:=builderObj.Type().(*types.Named)
 if !ok||builder.Obj()!=builderObj{return false}
 ptr:=types.NewPointer(builder)
 methods:=types.NewMethodSet(ptr)
 method:=func(name string,params,results []types.Type)*types.Func{
  selected:=methods.Lookup(pkg,name)
  if selected==nil{return nil}
  fn,ok:=selected.Obj().(*types.Func);if !ok||fn.Pkg()!=pkg||fn.Origin()!=fn{return nil}
  sig,ok:=fn.Type().(*types.Signature)
  if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ptr)||!irStdSignature(typedIRStockCallableSignature(sig),false,params,results){return nil}
  return fn
 }
 grow:=method("Grow",[]types.Type{num},nil)
 write:=method("WriteString",[]types.Type{str},[]types.Type{num,types.Universe.Lookup("error").Type()})
 finish:=method("String",nil,[]types.Type{str})
 if grow==nil||write==nil||finish==nil{return false}
 max,ok:=pkg.Scope().Lookup("maxInt").(*types.Const)
 if !ok||max.Pkg()!=pkg||!types.Identical(max.Type(),num)||max.Val()==nil||!constant.Compare(max.Val(),token.EQL,constant.MakeInt64(9223372036854775807)){return false}
 stmt,ok:=d.Body.List[4].(*ast.DeclStmt);if !ok{return false}
 gen,ok:=stmt.Decl.(*ast.GenDecl);if !ok||gen.Tok!=token.VAR||len(gen.Specs)!=1{return false}
 spec,ok:=gen.Specs[0].(*ast.ValueSpec);if !ok||len(spec.Names)!=1||len(spec.Values)!=0{return false}
 id,ok:=ast.Unparen(spec.Type).(*ast.Ident);if !ok||info.Uses[id]!=builderObj{return false}
 local,ok:=info.Defs[spec.Names[0]].(*types.Var)
 if !ok||local.Pkg()!=pkg||!types.Identical(local.Type(),builder){return false}
 wants:=map[types.Object]int{types.Universe.Lookup("len"):8,types.Universe.Lookup("panic"):2,grow:1,write:3,finish:1}
 seen:=map[types.Object]int{};receivers:=map[*ast.Ident]bool{};maxUses:=0
 valid:=true
 ast.Inspect(d.Body,func(n ast.Node)bool{
  if !valid{return false}
  switch x:=n.(type){
  case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:valid=false;return false
  case *ast.CallExpr:
   var id *ast.Ident
   switch target:=ast.Unparen(x.Fun).(type){
   case *ast.Ident:id=target
   case *ast.SelectorExpr:
    id=target.Sel;obj:=info.Uses[id]
    if obj!=grow&&obj!=write&&obj!=finish{valid=false;return false}
    recv,ok:=ast.Unparen(target.X).(*ast.Ident);sel:=info.Selections[target]
    if !ok||info.Uses[recv]!=local||sel==nil||sel.Obj()!=obj||sel.Kind()!=types.MethodVal||!types.Identical(sel.Recv(),builder){valid=false;return false}
    receivers[recv]=true
   }
   if id==nil||x.Ellipsis.IsValid()||wants[info.Uses[id]]==0{valid=false;return false}
   seen[info.Uses[id]]++
  case *ast.Ident:
   obj:=info.Uses[x]
   if obj==nil||obj.Pkg()==nil{return true}
   if obj==local{if !receivers[x]{valid=false;return false};return true}
   if obj==builderObj{return true}
   if obj==max{maxUses++;return true}
   if obj.Pkg()==pkg&&obj.Parent()!=pkg.Scope(){return true}
   if wants[obj]==0{valid=false;return false}
  }
  return true
 })
 if !valid||len(seen)!=len(wants)||len(receivers)!=5||maxUses!=2{return false}
 for obj,count:=range wants{if seen[obj]!=count{return false}}
 return true
}

func typedIRJoinSlot(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,src *Package,v *types.Var)IRSymbolID{
 if v==nil||v.Pkg()!=src.Type||v.Parent()==src.Type.Scope(){return 0}
 slot:=b.locals[f.Instance][v];if slot==0||int(slot)>=len(p.Symbols){return 0}
 sym:=p.Symbols[slot]
 if sym.ID!=slot||sym.Object!=v||sym.Kind!=IRSymbolVar||sym.Global||sym.External||sym.Package!=f.Package||sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,v.Type()){return 0}
 for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{for _,id:=range group{if id==slot{return 0}}}
 n:=0;for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{for _,id:=range group{if id==slot{n++}}}
 if n!=1{return 0};return slot
}
func typedIRJoinUseCount(f *IRFunction,id IRValueID)int{
 n:=0
 for _,pl:=range f.Places[1:]{if pl.Base==id{n++};if pl.Index==id{n++}}
 for _,block:=range f.Blocks[1:]{
  for _,op:=range block.Instrs{
   for _,in:=range op.Inputs{if in==id{n++}}
   if op.Callee==id{n++}
   for _,sc:=range op.SelectCases{if sc.Channel==id{n++};if sc.Send==id{n++}}
  }
  for _,in:=range block.Term.Inputs{if in==id{n++}}
 }
 return n
}

// Actual same-block ordered direct samples from checked lexical slots,
// with a single ordinary local result declaration/store. Does not
// infer descriptor provenance through arbitrary expressions or escapes.
func(s *typedIRStringIndexProvider) checkedJoinArguments(site *typedIRCheckedExternalFunctionSite)error{
 if s==nil||site==nil{return fmt.Errorf("missing exact actual Join site")}
 p,b,f,i,src:=s.program,s.bindings,site.caller,site.instruction,site.source
 fail:=func()error{return irUnsupported(i.Span,"unproved checked direct strings.Join sampled descriptor and result receipt")}
 if p==nil||b==nil||b.Graph==nil||f==nil||f.Decl==nil||f.Body==nil||f.Closure!=0||src==nil||src.Info==nil||
  site.origin!=s.joinStrings||!typedIRJoinSignature(site.origin)||verifyTypedIRFunction(p,f)!=nil||
  i.Op!=IRCall||len(i.Inputs)!=2||len(i.Results)!=1||site.expression==nil||len(site.expression.Args)!=2||site.expression.Ellipsis.IsValid()||
  site.block==0||int(site.block)>=len(f.Blocks)||site.index<2||site.index+2>=len(f.Blocks[site.block].Instrs){return fail()}
 str:=types.Typ[types.String]
 wants:=[]types.Type{types.NewSlice(str),str}
 for j,arg:=range site.expression.Args{
  id,ok:=ast.Unparen(arg).(*ast.Ident);if !ok{return fail()}
  v,ok:=src.Info.Uses[id].(*types.Var);if !ok||!types.Identical(v.Type(),wants[j]){return fail()}
  slot:=typedIRJoinSlot(p,b,f,src,v);if slot==0{return fail()}
  sample,ok:=typedIRNoGrowthDirectLoad(p,f,i.Inputs[j],arg,v,slot)
  if !ok||sample.block!=site.block||sample.index!=site.index-2+j||typedIRJoinUseCount(f,i.Inputs[j])!=1{return fail()}
 }
 var assign *ast.AssignStmt;matches:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  if a,ok:=n.(*ast.AssignStmt);ok&&a.Tok==token.DEFINE&&len(a.Lhs)==1&&len(a.Rhs)==1&&a.Rhs[0]==site.expression{assign=a;matches++}
  return true
 })
 if matches!=1||assign==nil{return fail()}
 lhs,ok:=assign.Lhs[0].(*ast.Ident);if !ok{return fail()}
 res,ok:=src.Info.Defs[lhs].(*types.Var);if !ok||!types.Identical(res.Type(),str){return fail()}
 slot:=typedIRJoinSlot(p,b,f,src,res);if slot==0{return fail()}
 local:=false;for _,id:=range f.Locals{if id==slot{local=true}};if !local{return fail()}
 value:=i.Results[0]
 if value==0||int(value)>=len(f.Values)||!types.Identical(typedIRNoGrowthValueType(p,f,value),str)||f.Values[value].Span!=i.Span||typedIRJoinUseCount(f,value)!=1{return fail()}
 block:=f.Blocks[site.block]
 declare,store:=block.Instrs[site.index+1],block.Instrs[site.index+2]
 if !reflect.DeepEqual(declare,IRInstr{Op:IRDeclare,Symbol:slot,Type:p.Symbols[slot].Type,Span:p.SpanNode(assign)})||len(store.Places)!=1{return fail()}
 pid:=store.Places[0]
 if !typedIRDefaultGlobalAppendPlace(p,f,pid,res,p.SpanNode(lhs),false)||f.Places[pid].Symbol!=slot||
  !reflect.DeepEqual(store,IRInstr{Op:IRStore,Span:p.SpanNode(assign),Places:[]IRPlaceID{pid},Inputs:[]IRValueID{value}}){return fail()}
 return nil
}

// Go string raw bytes, ordered scalar descriptor loads, exact empty
// and singleton behavior. Ordinary successful finite lengths only;
// no allocation failure or overflow unwind behavior is promised.
const typedIRJoinBody=`let __rg_n = __rg_elems.len(); if __rg_n == 0 { Vec::<u8>::new() } else if __rg_n == 1 { __rg_elems.get(0) } else { let mut __rg_out = Vec::<u8>::new(); let mut __rg_j:i64 = 0; while __rg_j < __rg_n { if __rg_j != 0 { __rg_out.extend_from_slice(__rg_sep); } let __rg_part = __rg_elems.get(__rg_j); __rg_out.extend_from_slice(&__rg_part); __rg_j += 1; } __rg_out }`
func typedIRJoinInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if len(i.Inputs)!=2||len(i.Results)!=1{return "",true,irUnsupported(i.Span,"different checked Join argument or result count")}
 for j,v:=range []IRValueID{i.Inputs[0],i.Inputs[1],i.Results[0]}{
  id,err:=e.valueType(v);if err!=nil{return "",true,err}
  carrier,err:=e.rustType(id);if err!=nil{return "",true,err}
  want:="Vec<u8>";if j==0{want="crate::go_memory::Slice<Vec<u8>>"}
  if carrier!=want{return "",true,irUnsupported(i.Span,"different checked Join byte/slice carrier")}
 }
 expr:=fmt.Sprintf("{ let __rg_elems = &(%s); let __rg_sep = &(%s); %s }",e.value(i.Inputs[0]),e.value(i.Inputs[1]),typedIRJoinBody)
 return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
