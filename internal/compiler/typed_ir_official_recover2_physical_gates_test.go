package compiler

import (
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

// A distinct physical diagnostic after the complete original recover2
// checked-source frontier. Do not emit or execute the original or Rust.
// Measure the existing ordinary verified frames and independent recovery
// gates without mutating the program or conferring new recovery authority.
func TestTypedIRUntouchedOfficialRecover2PhysicalGates(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RG_RECOVER2_PHYSICAL_REQUIRED")=="1")
 root,e:=filepath.EvalSymlinks(runtime.GOROOT());if e!=nil||!filepath.IsAbs(root){t.Fatal("actual physical SDK root",e)}
 filename:=filepath.Join(root,"test","recover2.go")
 info,e:=os.Lstat(filename)
 if os.IsNotExist(e)&&os.Getenv("RG_RECOVER2_PHYSICAL_REQUIRED")!="1"{t.Skip("optional pinned official source absent")}
 physical,pe:=filepath.EvalSymlinks(filename)
 if e!=nil||pe!=nil||!info.Mode().IsRegular()||physical!=filename{t.Fatal("actual pinned regular source",e,pe)}
 source,e:=typedIRReadableOfficialSourceRead(filename,"31c06ba2dc1449a0dd51bef2b446461fcba93d67")
 if e!=nil||len(source)!=1251||fmt.Sprintf("%x",sha256.Sum256(source))!="f4e5ab71292999d98e8dc807f525770d4b531888fff1b06fab85a795b08c9848"{t.Fatal("different measured exact original source",e)}
 dir:=t.TempDir()
 if e=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.test/official-recover2\n\ngo 1.23\n"),0600);e!=nil{t.Fatal(e)}
 copyFile:=filepath.Join(dir,"main.go")
 if e=os.WriteFile(copyFile,source,0600);e!=nil{t.Fatal(e)}
 defer func(){for _,name:=range []string{filename,copyFile}{got,e:=os.ReadFile(name);if e!=nil||!bytes.Equal(got,source){t.Fatal("actual source custody changed",name,e)}}}()
 p,e:=loadTypedIR(dir,".","omit")
 if e!=nil||p==nil||p.StockProfile==nil||p.Compiler==nil||p.archiveSource!=nil||p.manualPlan!=nil{t.Fatal("different previously measured ordinary source load",e)}
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||q.stock!=stock||!stock.matches(p,q)||verifyTypedIR(p)!=nil||len(p.Functions)!=10{t.Fatal("different previously measured complete ordinary verified graph",e)}
 entry:=p.Function(p.Entry)
 if entry==nil||entry.Decl==nil||entry.Decl.Name.Name!="main"{t.Fatal("different original main frame")}
 src:=p.SourcePackage(entry.Package)
 if src==nil||src.Info==nil||src.Type==nil||!src.Type.Complete()||len(src.Type.Imports())!=1||src.Type.Imports()[0].Path()!="strings"{t.Fatal("different actual checked original source owner")}
 // Independently observe each actual existing entry/import/descriptor
 // gate even though the ordinary recovery plan stops on its first
 // refusal. No mutation or call to later implementation routines.
 entryOK:=typedIRChannelOrdinaryOwnership(p)&&p.Entry!=0&&p.Function(p.Entry)!=nil&&p.IntBits==64&&
    p.StockProfile.GoVersion=="go1.26.3"&&p.StockProfile.GoOS=="linux"&&p.StockProfile.GoArch=="amd64"&&
    p.StockProfile.GoFlags==""&&p.StockProfile.GoExperiment==""&&p.StockProfile.GoAMD64=="v1"&&
    len(p.TestRoots)==0&&p.TestingPackage==nil&&p.TestingType==nil&&p.ownedV7==nil&&q.program==p&&
    q.stock==stock&&stock.matches(p,q)&&q.familyBindings!=nil&&q.familyBindings.Program==p&&!q.inventoryPending&&len(p.Packages)>=2
 indexSites,indexOK:=typedIRRecoverIndexSites(p,q)
 slicePlan,sliceOK:=typedIRRecoverSliceIndexes(p)
 provider:=stock.stringIndex
 global,ok:=src.Type.Scope().Lookup("x").(*types.Var)
 if !ok||len(src.Info.InitOrder)!=1||len(src.Info.InitOrder[0].Lhs)!=1||src.Info.InitOrder[0].Lhs[0]!=global||
    len(p.Packages[entry.Package].InitOrder)!=1||len(p.InitPackages)!=1{t.Fatal("different actual checked global initialization roster")}
 init:=p.Function(p.Packages[entry.Package].InitFunction)
 if init==nil||!init.InitOwner{t.Fatal("missing actual ordinary checked global initializer")}
 first:="none"
 if !entryOK{first="ordinary_entry_profile"}else if !indexOK{first="stock_import_composition"}else if !sliceOK||slicePlan!=nil&&len(indexSites)!=0{first="descriptor_composition"}
 providerOwner,sealed,sameProgram,sameBindings,sameOrigin:=false,false,false,false,false
 if provider!=nil{
  sealed=provider.sealed;sameProgram=provider.program==p;sameBindings=provider.bindings==q.familyBindings
  if provider.origin!=nil{sameOrigin=provider.origin.Pkg()==src.Type.Imports()[0];providerOwner=provider.owns(src.Type,src.Type.Imports()[0])}
 }
 gates:=map[string]any{"entry_profile":entryOK,"stock_import_gate":indexOK,"stock_index_sites":len(indexSites),"stock_index_provider_present":provider!=nil,
  "stock_index_provider_sealed":sealed,"stock_index_provider_program":sameProgram,"stock_index_provider_bindings":sameBindings,"stock_index_provider_import_origin":sameOrigin,
  "stock_index_provider_source_owner":providerOwner,"stock_owned_strings_import":q.ownsStandardImport(src.Type,src.Type.Imports()[0]),
  "checked_source_imports":len(src.Type.Imports()),"ordinary_packages":len(p.Packages),"explicit_init_functions":len(p.Packages[entry.Package].InitFuncs),
  "checked_source_init_order":len(src.Info.InitOrder),"physical_init_packages":len(p.InitPackages),"slice_descriptor_gate":sliceOK,
  "slice_descriptor_plan_present":slicePlan!=nil,"first_gate":first,"whole_recover_plan_present":prepareTypedIRRecover(p,q)!=nil}
 gateRaw,e:=json.Marshal(gates);if e!=nil{t.Fatal(e)}
 t.Logf("OFFICIAL_RECOVER2_ACTUAL_GATE_ORDER %s",gateRaw)
 // Do not assert the inferred first gate. Report actual gate order
 // and continue the independent physical operation census even if a
 // genuinely different condition explains the existing refusal.
 opNames:=map[IROp]string{IRConst:"const",IRDeclare:"declare",IRZero:"zero",IRLoad:"load",IRStore:"store",IRFuncRef:"func_ref",IRUnary:"unary",IRBinary:"binary",IRConvert:"convert",IRCall:"call",IRDefer:"defer",IRSliceView:"slice_view",IRMake:"make",IRBox:"box",IRTypeAssert:"type_assert",IRMethodRef:"method_ref",IRCallInterface:"call_interface",IRIsNil:"is_nil"}
 qualifier:=func(p *types.Package)string{if p==nil{return ""};return p.Path()}
 typeText:=func(id IRTypeID)string{if id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil{return ""};return types.TypeString(p.Types[id].Go,qualifier)}
 valueType:=func(f *IRFunction,id IRValueID)types.Type{if id==0||int(id)>=len(f.Values){return nil};typ:=f.Values[id].Type;if typ==0||int(typ)>=len(p.Types){return nil};return p.Types[typ].Go}
 isInterface:=func(t types.Type)bool{if t==nil{return false};_,ok:=t.Underlying().(*types.Interface);return ok}
 isMap:=func(t types.Type)bool{if t==nil{return false};_,ok:=t.Underlying().(*types.Map);return ok}
 isSlice:=func(t types.Type)bool{if t==nil{return false};_,ok:=t.Underlying().(*types.Slice);return ok}
 frameCounts:=map[string]map[string]int{}
 groups:=map[string][]map[string]any{}
 frames:=map[string]*IRFunction{}
 for _,f:=range p.Functions{
  name:="<init>"
  if f.Decl!=nil{name=f.Decl.Name.Name}else if !f.InitOwner{t.Fatal("different actual original function owner")}
  if frames[name]!=nil{t.Fatal("duplicate verified frame",name)};frames[name]=f
  counts:=map[string]int{"blocks":len(f.Blocks)-1,"values":len(f.Values)-1,"places":len(f.Places)-1}
  frameCounts[name]=counts
  row:=func(group string,b IRBlockID,j int,op IRInstr){
   span:=op.Span
   if span.File!=f.File||span.Start<0||span.End<=span.Start||span.End>len(source){t.Fatal("different exact verified source operation span",name,group,span)}
   inputs,outputs:=[]string{},[]string{}
   for _,id:=range op.Inputs{inputs=append(inputs,typeText(f.Values[id].Type))}
   for _,id:=range op.Results{outputs=append(outputs,typeText(f.Values[id].Type))}
   groups[group]=append(groups[group],map[string]any{"frame":name,"block":b,"instruction":j,"op":opNames[op.Op],"token":op.Token.String(),
    "start":span.Start,"end":span.End,"source":string(source[span.Start:span.End]),"inputs":inputs,"outputs":outputs,"places":op.Places,"input_values":op.Inputs,"result_values":op.Results})
  }
  for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
   counts["operations"]++
   if label:=opNames[op.Op];label!=""{counts[label]++}
   if op.Op==IRCall&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols){
    sym:=p.Symbols[op.Symbol]
    if sym.Object==types.Universe.Lookup("recover"){row("recover_value",b.ID,j,op)}
    if sym.Object==types.Universe.Lookup("panic")&&name=="mustRecover"{row("callback_guard_panic",b.ID,j,op)}
    if fn,ok:=sym.Object.(*types.Func);ok&&fn.Pkg()==src.Type.Imports()[0]&&fn.Name()=="Index"{row("stock_error_text_search",b.ID,j,op)}
   }
   if op.Op==IRTypeAssert{row("interface_assertion",b.ID,j,op)}
   if op.Op==IRSliceView{row("slice_descriptor_view",b.ID,j,op)}
   if op.Op==IRBinary&&op.Token==token.NEQ&&len(op.Inputs)==2&&isInterface(valueType(f,op.Inputs[0])){row("interface_equality",b.ID,j,op)}
   if op.Op==IRBinary&&op.Token==token.QUO{
    row("integer_divide",b.ID,j,op)
    if !typedIRRecoverIntegerDivision(p,typedIRRecoverSite{f,b.ID,j},op){t.Fatal("existing exact direct integer divide site proof unexpectedly refused")}
   }
   if op.Op==IRLoad||op.Op==IRStore{
    for _,id:=range op.Places{
     pl:=f.Places[id]
     if pl.Kind!=IRPlaceIndex{continue}
     if op.Op==IRLoad&&isSlice(valueType(f,pl.Base)){row("slice_index",b.ID,j,op)}
     if op.Op==IRStore&&isMap(valueType(f,pl.Base)){row("interface_map_store",b.ID,j,op)}
    }
   }
   if op.Op==IRMake&&len(op.Results)==1&&isMap(valueType(f,op.Results[0])){row("interface_map_make",b.ID,j,op)}
  }}
 }
 must:=frames["mustRecover"]
 if must==nil||len(must.Params)!=1||len(must.Results)!=0{t.Fatal("different actual deferred observer frame")}
 // Bind the physical recovered value to the actual original source
 // short declaration and its subsequent interface assertion, rather
 // than merely counting an IRTypeAssert near a recover call.
 var vobj types.Object;var errCall *ast.CallExpr
 ast.Inspect(must.Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.AssignStmt:
   if x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1{
    lhs,lok:=x.Lhs[0].(*ast.Ident);call,cok:=x.Rhs[0].(*ast.CallExpr)
    if lok&&cok{if id,ok:=call.Fun.(*ast.Ident);ok&&src.Info.Uses[id]==types.Universe.Lookup("recover"){vobj=src.Info.Defs[lhs]}}
   }
  case *ast.CallExpr:
   if sel,ok:=x.Fun.(*ast.SelectorExpr);ok&&sel.Sel.Name=="Error"{
    choose:=src.Info.Selections[sel]
    if choose==nil||choose.Kind()!=types.MethodVal||!types.Identical(choose.Recv(),types.Universe.Lookup("error").Type())||errCall!=nil{t.Fatal("different original checked dynamic Error call")}
    errCall=x
   }
  }
  return true
 })
 if vobj==nil||errCall==nil{t.Fatal("missing original checked recovered local/dynamic method")}
 var slot IRSymbolID
 for _,id:=range must.Locals{if p.Symbols[id].Object==vobj{if slot!=0{t.Fatal("duplicate recovered local slot")};slot=id}}
 if slot==0{t.Fatal("missing actual recovered value slot")}
 whole:=func(id IRPlaceID)bool{if id==0||int(id)>=len(must.Places){return false};pl:=must.Places[id];return pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0}
 defs:=map[IRValueID]IRInstr{};var recoverValue IRValueID
 for _,b:=range must.Blocks[1:]{for _,op:=range b.Instrs{
  for _,v:=range op.Results{if _,exists:=defs[v];exists{t.Fatal("duplicate recovered source producer")};defs[v]=op}
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("recover"){
   if len(op.Results)!=1||recoverValue!=0{t.Fatal("different single actual recovered SSA")};recoverValue=op.Results[0]
  }
 }}
 stores,assertions,nilUses,dynamicCalls:=0,0,0,0
 for _,b:=range must.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Op==IRStore&&len(op.Places)==1&&whole(op.Places[0]){
   if len(op.Inputs)!=1||op.Inputs[0]!=recoverValue{t.Fatal("different original recovered value store")};stores++
  }
  if (op.Op==IRTypeAssert||op.Op==IRIsNil)&&len(op.Inputs)==1{
   prod:=defs[op.Inputs[0]]
   if prod.Op==IRLoad&&len(prod.Places)==1&&whole(prod.Places[0]){
    if op.Op==IRTypeAssert{assertions++}else{nilUses++}
   }
  }
  if (op.Op==IRCall||op.Op==IRCallInterface)&&op.Span==p.SpanNode(errCall){
   dynamicCalls++
   groups["dynamic_recovered_error_call"]=append(groups["dynamic_recovered_error_call"],map[string]any{"frame":"mustRecover","block":b.ID,"instruction":j,"op":opNames[op.Op],"callee":op.Callee,"symbol":op.Symbol,"inputs":op.Inputs,"results":op.Results})
  }
 }}
 if recoverValue==0||stores!=1||assertions!=1||nilUses!=1||dynamicCalls!=1{t.Fatal("different recovered SSA/store/assertion/nil/dynamic call census",recoverValue,stores,assertions,nilUses,dynamicCalls)}
 for key,count:=range map[string]int{"recover_value":1,"callback_guard_panic":2,"stock_error_text_search":1,"interface_assertion":2,"slice_descriptor_view":2,"interface_equality":1,"integer_divide":1,"slice_index":1,"interface_map_store":1,"interface_map_make":1,"dynamic_recovered_error_call":1}{
  if len(groups[key])!=count{t.Fatal("different actual verified full-source operation group",key,len(groups[key]),count)}
 }
 if verifyTypedIR(p)!=nil{t.Fatal("read-only physical source diagnostic changed ordinary graph")}
 receipt:=map[string]any{"source_git_blob":"31c06ba2dc1449a0dd51bef2b446461fcba93d67","verified_functions":len(p.Functions),"gates":gates,"frames":frameCounts,"physical_groups":groups,
  "recovered_slot":slot,"recovered_value":recoverValue,"recovered_slot_store":stores,"recovered_slot_assertion":assertions,"recovered_slot_nil_check":nilUses,
  "existing_direct_divide_receipt":true,"original_or_rust_executed":false,"emission_attempted":false}
 raw,e:=json.Marshal(receipt);if e!=nil{t.Fatal(e)}
 t.Logf("OFFICIAL_RECOVER2_PHYSICAL_GATES %s",raw)
}
