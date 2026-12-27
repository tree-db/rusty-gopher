package compiler

import(
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

// Authenticate the actual bounded presentation paths in
// untouched official f4: a read-only float formal, checked conversion
// to int, and integer division by a nonzero checked constant. No broader grant.
func TestTypedIRUntouchedOfficialKenRobfuncConversionBoundary(t *testing.T){
 raw:=typedIRReadablePinnedOfficialSource(t,"ken/robfunc.go","885267e30c2a613a1cda64c18b81cb017d8047ba")
 p,owner:=readableStraightActualOutput(t,string(raw),true,true)
 fn:=readableStraightActualFunction(t,p,"f4")
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil||len(fn.Params)!=3||len(fn.Results)!=1{t.Fatal("different actual checked conversion owner")}
 formal:=p.Symbols[fn.Params[2]]
 obj,ok:=formal.Object.(*types.Var)
 if !ok||obj==nil||!types.Identical(obj.Type(),types.Typ[types.Float64])||formal.Global||formal.External{t.Fatal("different actual float formal")}
 var division *ast.BinaryExpr
 var conversion *ast.CallExpr
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  switch e:=n.(type){
  case *ast.BinaryExpr:if e.Op==token.QUO{if division!=nil{t.Fatal("multiple source divisions")};division=e}
  case *ast.CallExpr:
   if pkg.Info.Types[e.Fun].IsType(){if conversion!=nil{t.Fatal("multiple source conversions")};conversion=e}
  }
  return true
 })
 if division==nil||conversion==nil||len(conversion.Args)!=1||conversion.Ellipsis.IsValid(){t.Fatal("missing actual source conversion/division")}
 target,ok:=ast.Unparen(conversion.Fun).(*ast.Ident)
 if !ok||pkg.Info.Uses[target]!=types.Universe.Lookup("int")||!types.Identical(pkg.Info.TypeOf(conversion),types.Typ[types.Int]){t.Fatal("different checked conversion target")}
 operand,ok:=ast.Unparen(conversion.Args[0]).(*ast.Ident)
 if !ok||pkg.Info.Uses[operand]!=obj||!types.Identical(pkg.Info.TypeOf(operand),types.Typ[types.Float64]){t.Fatal("different checked float source operand")}
 divisor:=ast.Unparen(division.Y)
 sourceConst:=pkg.Info.Types[divisor].Value
 if sourceConst==nil||sourceConst.Kind()!=constant.Int||!constant.Compare(sourceConst,token.EQL,constant.MakeInt64(2)){
  t.Fatal("different checked nonzero divisor")
 }
 def:=map[IRValueID]IRInstr{}
 var quo,cast *IRInstr
 for _,block:=range fn.Blocks[1:]{for i:=range block.Instrs{
  op:=&block.Instrs[i]
  for _,id:=range op.Results{if _,seen:=def[id];seen{t.Fatal("duplicate actual definition",id)};def[id]=*op}
  if op.Op==IRBinary&&op.Token==token.QUO{if quo!=nil{t.Fatal("multiple actual quotients")};quo=op}
  if op.Op==IRConvert{if cast!=nil{t.Fatal("multiple actual conversions")};cast=op}
 }}
 if quo==nil||cast==nil||len(quo.Inputs)!=2||len(quo.Results)!=1||len(cast.Inputs)!=1||len(cast.Results)!=1||
  quo.Span!=p.Span(fn.File,division)||cast.Span!=p.Span(fn.File,conversion){t.Fatal("different actual physical conversion and division")}
 valueType:=func(id IRValueID)types.Type{
  if id==0||int(id)>=len(fn.Values){t.Fatal("different actual value ID",id)}
  v:=fn.Values[id]
  if v.ID!=id||v.Type==0||int(v.Type)>=len(p.Types){t.Fatal("different actual value type",id)}
  return p.Types[v.Type].Go
 }
 if !types.Identical(valueType(quo.Inputs[0]),types.Typ[types.Int])||!types.Identical(valueType(quo.Inputs[1]),types.Typ[types.Int])||
  !types.Identical(valueType(quo.Results[0]),types.Typ[types.Int])||!types.Identical(valueType(cast.Inputs[0]),types.Typ[types.Float64])||
  !types.Identical(valueType(cast.Results[0]),types.Typ[types.Int]){t.Fatal("different actual scalar operation types")}
 divisorOp:=def[quo.Inputs[1]]
 if divisorOp.Op!=IRConst||divisorOp.Constant==nil||!constant.Compare(divisorOp.Constant,token.EQL,sourceConst)||
  divisorOp.Span!=p.Span(fn.File,divisor){t.Fatal("different physical checked divisor producer")}
 loaded:=def[cast.Inputs[0]]
 if loaded.Op!=IRLoad||loaded.Span!=p.Span(fn.File,operand)||len(loaded.Places)!=1||loaded.Places[0]==0||
  int(loaded.Places[0])>=len(fn.Places)||fn.Places[loaded.Places[0]].Kind!=IRPlaceSymbol||
  fn.Places[loaded.Places[0]].Symbol!=fn.Params[2]{t.Fatal("different actual read-only float formal load")}
 extra,ok:=typedIRReadableExtras(p,fn,owner)
 if !ok||extra==nil||len(extra.divisions)!=1||extra.float==nil||len(extra.float.casts)!=1||
  !extra.float.valid(p,fn,owner)||!extra.constantDivisorAllowed(p,fn,*quo){t.Fatal("missing actual checked f4 bounded presentation receipts")}
 if typedIRReadablePhysicalGraph(p,fn)==nil||typedIRReadableRegions(p,fn,owner)==nil||
  strings.Contains(readableStraightFunctionText(t,p,fn),"match pc {"){t.Fatal("different actual admitted structured f4 presentation")}
}
