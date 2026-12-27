package compiler

import (
 "bytes"
 "go/ast"
 "go/types"
 "strings"
 "testing"
)

// Untouched official signature census. Distinguish the original
// checked result-slot/float/receiver boundaries from already admitted
// ordinary direct functions. No new presentation or runtime claim.
func TestTypedIRUntouchedOfficialKenRobfuncReadableSourceCensus(t *testing.T){
 source:=typedIRReadablePinnedOfficialSource(t,"ken/robfunc.go","885267e30c2a613a1cda64c18b81cb017d8047ba")
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,string(source),profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual official source manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3];owner:=owners[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(p.Compiler.files["go2rust-manifest.json"],other.Compiler.files["go2rust-manifest.json"]){t.Fatal("official source ownership changed by layout")}
 }
 for _,row:=range []struct{name string;structured bool;params,results int}{
  {"assertequal",true,3,0},{"f1",true,0,0},{"f2",true,1,0},{"f3",true,2,1},
  {"f4",false,3,1},{"f5",true,1,1},{"f6",true,1,1},{"f7",false,1,2},
  {"f8",false,1,2},{"f9",false,1,2},{"m10",false,2,1},{"main",false,0,0},
 }{
  fn:=readableStraightActualFunction(t,p,row.name)
  pkg:=p.SourcePackage(fn.Package)
  if pkg==nil||pkg.Info==nil||fn.Decl.Name==nil{t.Fatal("missing actual checked function source",row.name)}
  object,ok:=p.Symbols[fn.Symbol].Object.(*types.Func)
  if !ok||object==nil||pkg.Info.Defs[fn.Decl.Name]!=object{t.Fatal("different actual checked function object",row.name)}
  sig,ok:=object.Type().(*types.Signature)
  if !ok||sig.Params().Len()!=row.params||sig.Results().Len()!=row.results||len(fn.Params)!=row.params||len(fn.Results)!=row.results{t.Fatal("different actual checked signature",row.name)}
  if row.name=="f4"&&!types.Identical(sig.Params().At(2).Type(),types.Typ[types.Float64]){t.Fatal("different actual float parameter")}
  if row.name=="m10"{
   if sig.Recv()==nil||fn.Receiver==0{t.Fatal("missing actual checked method receiver")}
   if _,ok:=sig.Recv().Type().(*types.Pointer);!ok{t.Fatal("different actual pointer receiver")}
  }else if sig.Recv()!=nil||fn.Receiver!=0{t.Fatal("unexpected receiver",row.name)}
  if row.name=="f6"||row.name=="f7"||row.name=="f8"||row.name=="f9"{
   declared:=make(map[types.Object]bool)
   if fn.Decl.Type.Results==nil{t.Fatal("missing actual named result declarations",row.name)}
   for _,field:=range fn.Decl.Type.Results.List{
    for _,name:=range field.Names{if value:=pkg.Info.Defs[name];value!=nil{declared[value]=true}}
   }
   ids:=make(map[IRSymbolID]int)
   for i,id:=range fn.Results{
    if id==0||int(id)>=len(p.Symbols){t.Fatal("missing actual result slot")}
    sym:=p.Symbols[id];checked:=sig.Results().At(i)
    if checked.Name()==""||!declared[checked]||sym.ID!=id||sym.Object!=checked||sym.Global||sym.External||
     sym.Kind!=IRSymbolVar||sym.Package!=fn.Package||!types.Identical(p.Types[sym.Type].Go,checked.Type()){t.Fatal("different actual checked result slot",row.name,sym)}
    if i==0&&!types.Identical(checked.Type(),types.Typ[types.Int])||i==1&&!types.Identical(checked.Type(),types.Typ[types.Float64]){t.Fatal("different actual result type",row.name)}
    ids[id]=i
   }
   returns:=make(map[IRSpan]*ast.ReturnStmt)
   ast.Inspect(fn.Body,func(n ast.Node)bool{
    if _,lit:=n.(*ast.FuncLit);lit{return false}
    if ret,ok:=n.(*ast.ReturnStmt);ok{returns[p.Span(fn.File,ret)]=ret}
    return true
   })
   if len(returns)!=1{t.Fatal("different actual named return source census",row.name)}
   stores,terms:=0,0
   initialized,stored:=make(map[IRSymbolID]bool),make(map[IRSymbolID]bool)
   declSpan:=p.Span(fn.File,fn.Decl)
   for _,block:=range fn.Blocks[1:]{
    for opIndex,op:=range block.Instrs{
     if op.Op!=IRStore{continue}
     for _,placeID:=range op.Places{
      if placeID==0||int(placeID)>=len(fn.Places){t.Fatal("different actual store place")}
      place:=fn.Places[placeID]
      position,known:=ids[place.Symbol]
      if !known{continue}
      if op.Span==declSpan{
       // Named results are initialized at entry using the original
       // function declaration span, separately from return expression stores.
       if initialized[place.Symbol]||block.ID!=fn.Entry||opIndex<2||place.ID!=placeID||
        place.Kind!=IRPlaceSymbol||place.Span!=declSpan||place.Type!=p.Symbols[place.Symbol].Type||
        len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0{t.Fatal("different named result initialization",row.name,op)}
       decl,zero:=block.Instrs[opIndex-2],block.Instrs[opIndex-1]
       input:=op.Inputs[0]
       if decl.Op!=IRDeclare||decl.Symbol!=place.Symbol||decl.Type!=place.Type||decl.Span!=declSpan||
        zero.Op!=IRZero||zero.Span!=declSpan||len(zero.Results)!=1||zero.Results[0]!=input||
        input==0||int(input)>=len(fn.Values)||fn.Values[input].ID!=input||fn.Values[input].Type!=place.Type||
        fn.Values[input].Span!=declSpan{t.Fatal("different original result zero producer",row.name,op)}
       initialized[place.Symbol]=true
       continue
      }
      ret:=returns[op.Span]
      if ret==nil||len(ret.Results)!=row.results||stored[place.Symbol]||place.ID!=placeID||
       place.Kind!=IRPlaceSymbol||place.Span!=op.Span||place.Type!=p.Symbols[place.Symbol].Type||
       len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0{t.Fatal("different actual named result store",row.name,op)}
      input:=op.Inputs[0]
      if input==0||int(input)>=len(fn.Values)||fn.Values[input].ID!=input||fn.Values[input].Type!=place.Type||
       fn.Values[input].Span!=p.Span(fn.File,ast.Unparen(ret.Results[position])){t.Fatal("different actual sampled return operand",row.name,op)}
      stored[place.Symbol]=true;stores++
     }
    }
    if block.Term.Kind==IRReturn{
     if !block.Term.UseResultSlots||len(block.Term.Inputs)!=0||len(block.Term.Targets)!=0||returns[block.Term.Span]==nil{t.Fatal("different actual result-slot terminator",row.name)}
     terms++
    }
   }
   if stores!=row.results||len(initialized)!=row.results||terms!=1||(typedIRReadablePhysicalGraph(p,fn)!=nil)!=(row.name=="f6"){t.Fatal("different actual named-result presentation boundary",row.name,stores,terms)}
  }
  region:=typedIRReadableRegions(p,fn,owner)
  if (region!=nil)!=row.structured{t.Fatal("different actual structured function census",row.name,region!=nil)}
  body:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(body,"match pc {")==row.structured||readableLocalRawControl(body){t.Fatal("different actual combined source presentation",row.name,body)}
  for _,other:=range programs[:3]{
   raw:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,row.name))
   if !strings.Contains(raw,"match pc {")||readableLocalRawControl(raw){t.Fatal("different actual default/separate presentation",row.name,raw)}
  }
 }
}
