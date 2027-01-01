package compiler

import (
 "go/ast"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "testing"
)

// Go's original checker deliberately records a nil *types.Tuple for
// a no-result call. Preserve it without treating all typed-nil types
// as legitimate checked values, and still bind the original receipt.
func TestTypedIRCommonEagerActualVoidCall(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,f:=range []struct{name,body,module string;calls int}{
  {"measured-global",typedIRGenericFlagMeasuredMain,typedIRGenericFlagMeasuredModule,5},
  {"local-no-args",typedIRGenericFlagLocalNoArgs,"module example.test/local_flag_no_args\n\ngo 1.26.3\n",3},
 }{t.Run(f.name,func(t *testing.T){
  dir:=t.TempDir()
  if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte(f.module),0600);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte(f.body),0600);err!=nil{t.Fatal(err)}
  p,err:=loadTypedIR(dir,".","omit")
  if err!=nil||p==nil||p.Entry==0||p.Function(p.Entry)==nil{t.Fatal("actual checked source",err)}
  source:=p.SourcePackage(p.Function(p.Entry).Package)
  if source==nil||source.Type==nil||source.Info==nil{t.Fatal("missing actual source owner")}
  expected:=typedIRStockOriginalSelectors()
  prior:=source.typedIRStockOriginalCalls
  if prior==nil||!prior.matches(source,source.Type,expected)||len(prior.calls)!=f.calls{t.Fatal("missing actual original void source receipt")}
  var parse *ast.CallExpr
  var value types.TypeAndValue
  for call,r:=range prior.calls{
   if r.origin.Pkg().Path()!="flag"{t.Fatal("different actual selected stock call")}
   if r.origin.Name()=="Parse"{
    if parse!=nil{t.Fatal("duplicate actual Parse")}
    parse=call
   }else if r.origin.Name()=="String"{value=source.Info.Types[call]}
  }
  tv,present:=source.Info.Types[parse]
  tuple,ok:=tv.Type.(*types.Tuple)
  if parse==nil||!present||!tv.IsVoid()||tv.Value!=nil||!ok||tuple!=nil||value.Type==nil||value.IsVoid(){t.Fatal("different actual Go void TypeAndValue",tv,present)}
  nodes,ok:=typedIRStockOriginalCheckedSubtree(source.Info,parse)
  if !ok||len(nodes)!=4{t.Fatal("different exact original Parse checked subtree",len(nodes))}
  cases:=[]types.TypeAndValue{tv,tv,tv,tv,value}
  cases[0].Type=nil
  cases[1].Type=(*types.Signature)(nil)
  cases[2].Type=types.NewTuple(types.NewVar(0,nil,"x",types.Typ[types.Int]))
  cases[3].Value=constant.MakeInt64(1)
  cases[4].Type=(*types.Tuple)(nil)
  for j,bad:=range cases{
   source.Info.Types[parse]=bad
   if _,ok:=typedIRStockOriginalCheckedSubtree(source.Info,parse);ok{t.Fatal("incorrect copied void TypeAndValue admitted",j)}
   if fresh,ok:=typedIRCaptureStockOriginalCalls(source,source.Type,expected);ok||fresh!=nil{t.Fatal("incorrect copied void source recaptured",j)}
   if prior.matches(source,source.Type,expected){t.Fatal("incorrect copied void source matched original receipt",j)}
   source.Info.Types[parse]=tv
   if !prior.matches(source,source.Type,expected){t.Fatal("original checker restoration lost source",j)}
  }
  t.Logf("EXACT_COMMON_EAGER_ACTUAL_VOID_CALL fixture=%s calls=%d copied=%d",f.name,len(prior.calls),len(cases))
 })}
}
