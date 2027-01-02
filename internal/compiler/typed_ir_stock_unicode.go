package compiler

import (
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
)

// The selected startup receipt is consumed only by actual checked direct
// predicate calls. There is no general Unicode package or table owner.
type typedIRUnicodeProvider struct{
 stock *types.Package
 receipt *typedIRUnicodeReceipt
 sites map[*IRFunction]map[typedIRFormatFloatPoint]*typedIRCheckedExternalFunctionSite
 owners map[*types.Package]bool
}
func typedIRUnicodeSignature(fn *types.Func,dep *types.Package)int{
 if fn==nil||fn.Pkg()!=dep||fn.Origin()!=fn||dep.Scope().Lookup(fn.Name())!=fn{return -1}
 sig,ok:=fn.Type().(*types.Signature)
 if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
  sig.Params().Len()!=1||sig.Results().Len()!=1||!types.Identical(sig.Params().At(0).Type(),types.Typ[types.Rune])||
  !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){return -1}
 for j,name:=range typedIRUnicodeNames{if fn.Name()==name{return j}}
 return -1
}
func(q *typedIRUnicodeProvider) owns(source,dep *types.Package)bool{return q!=nil&&q.stock==dep&&q.receipt!=nil&&q.owners[source]}
func(q *typedIRUnicodeProvider) symbol(p *IRProgram,id IRSymbolID)types.Object{
 if id==0||int(id)>=len(p.Symbols){return nil};return p.Symbols[id].Object
}
func(q *typedIRUnicodeProvider) checkedSite(s *preparedTypedIRStock,f *IRFunction,block IRBlockID,index int,fn *types.Func)(*typedIRCheckedExternalFunctionSite,error){
 site,err:=typedIRCheckedDirectDependencyFunctionCall(s.bindings,f,block,index,fn)
 if err!=nil{return nil,err}
 if site==nil{return nil,fmt.Errorf("missing actual selected Unicode call")}
 op:=site.instruction
 fail:=func()(*typedIRCheckedExternalFunctionSite,error){return nil,irUnsupported(op.Span,"unproved canonical Unicode scalar classifier source")}
 if typedIRUnicodeSignature(site.origin,q.stock)<0||site.source==nil||site.source.Info==nil||site.expression==nil||len(site.expression.Args)!=1||
  len(site.params)!=1||len(site.results)!=1||len(op.Inputs)!=1||len(op.Results)!=1||
  !types.Identical(site.source.Info.TypeOf(site.expression),types.Typ[types.Bool]){return fail()}
 if f.InitOwner{return fail()}
 if err=s.checkExternalInstance(op);err!=nil{return nil,err}
 p:=s.program;at:=typedIRFormatFloatPoint{block:block,row:index}
 frame:=typedIRStockScalarProducerFrame(p,f,nil);if frame==nil{return fail()}
 _,sample,ok:=typedIRStockSampledScalarArgument(p,f,frame,op,at,site.expression.Args[0],op.Inputs[0],types.Typ[types.Rune],false)
 budget,last:=256,-1
 if !ok||!typedIRStockSampledScalarDynamicArgument(p,s.bindings,f,frame,at,sample,site.expression.Args[0],op.Inputs[0],types.Typ[types.Rune],0,&budget,&last){return fail()}
 return site,nil
}
func prepareTypedIRUnicodeProvider(s *preparedTypedIRStock)(*typedIRUnicodeProvider,error){
 p:=s.program
 if !p.StockPaths["unicode"]{return nil,nil}
 // A selected transitive Unicode dependency alone does not nominate this
 // provider. Only a canonical direct physical call activates the stricter
 // import/contact census.
 q:=&typedIRUnicodeProvider{sites:map[*IRFunction]map[typedIRFormatFloatPoint]*typedIRCheckedExternalFunctionSite{},owners:map[*types.Package]bool{}}
 for _,f:=range p.Functions{if f==nil||len(f.Blocks)<2{continue};for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
  fn,_:=q.symbol(p,i.Symbol).(*types.Func)
  if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="unicode"||typedIRUnicodeSignature(fn,fn.Pkg())<0||i.Op!=IRCall||p.packageIDs[fn.Pkg()]!=0{continue}
  if q.stock!=nil&&q.stock!=fn.Pkg(){return nil,fmt.Errorf("different actual Unicode identities")};q.stock=fn.Pkg()
 }}}
 if q.stock==nil{return nil,nil}
 if !typedIRMathPureOrdinaryCommand(p,s.profile){return nil,fmt.Errorf("selected Unicode scalar requires ordinary command owner")}
 for _,row:=range p.Packages[1:]{
  source:=row.Source;if source==nil||source.Type==nil||source.Info==nil{return nil,fmt.Errorf("missing actual Unicode command source")}
  imported:=false
  for _,dep:=range source.Type.Imports(){
   if dep==q.stock{imported=true;continue}
   // Keep the selected static package private: no outside stock package
   // may observe or mutate its tables via another API in this projection.
   if p.packageIDs[dep]==0{return nil,fmt.Errorf("mixed external selected package outside Unicode scalar ownership")}
  }
  if imported{q.owners[source.Type]=true}
 }
 if len(q.owners)==0{return nil,fmt.Errorf("missing actual direct Unicode import")}
 expected:=map[*ast.CallExpr]bool{}
 for _,row:=range p.Packages[1:]{
  source:=row.Source;if !q.owners[source.Type]{continue}
  original:=source.typedIRStockOriginalCalls
  if !original.matches(source,source.Type,typedIRStockOriginalSelectors()){return nil,fmt.Errorf("different original Unicode checked source custody")}
  allowed:=map[*ast.Ident]bool{}
  for call,orig:=range original.calls{
   if orig.origin.Pkg()!=q.stock{continue}
   sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
   if !ok||typedIRUnicodeSignature(orig.origin,q.stock)<0||orig.qualifierObject==nil||orig.qualifierObject.Imported()!=q.stock||
       source.Info.Uses[sel.Sel]!=orig.origin{return nil,fmt.Errorf("different original canonical Unicode direct call")}
   allowed[sel.Sel]=true;expected[call]=false
  }
  for id,obj:=range source.Info.Uses{
   if obj==nil||obj.Pkg()!=q.stock{continue}
   if !allowed[id]{return nil,fmt.Errorf("Unicode table, retained function or unsupported contact outside scalar ownership")}
  }
  if len(allowed)==0{return nil,fmt.Errorf("unowned direct Unicode import without ordinary predicate")}
 }
 for _,f:=range p.Functions{
  if f==nil||len(f.Blocks)<2{continue}
  for _,place:=range f.Places[1:]{if obj:=q.symbol(p,place.Symbol);obj!=nil&&obj.Pkg()==q.stock{return nil,irUnsupported(place.Span,"Unicode package storage outside scalar ownership")}}
  for _,b:=range f.Blocks[1:]{for index,i:=range b.Instrs{
   obj:=q.symbol(p,i.Symbol);if obj==nil||obj.Pkg()!=q.stock{continue}
   fn,_:=obj.(*types.Func)
   source:=p.SourcePackage(f.Package)
   if i.Op!=IRCall||fn==nil||source==nil||!q.owners[source.Type]{return nil,irUnsupported(i.Span,"unowned canonical Unicode contact")}
   site,err:=q.checkedSite(s,f,b.ID,index,fn);if err!=nil{return nil,err}
   if _,ok:=expected[site.expression];!ok{return nil,irUnsupported(i.Span,"Unicode physical call absent from original checked source")}
   expected[site.expression]=true
   if q.sites[f]==nil{q.sites[f]=map[typedIRFormatFloatPoint]*typedIRCheckedExternalFunctionSite{}}
   q.sites[f][typedIRFormatFloatPoint{block:b.ID,row:index}]=site
  }}
 }
 for _,seen:=range expected{if !seen{return nil,fmt.Errorf("unemitted Unicode canonical call outside scalar ownership")}}
 receipt,err:=authenticateTypedIRUnicodeSource(p,q.stock);if err!=nil{return nil,err}
 q.receipt=receipt
 return q,nil
}
func(q *typedIRUnicodeProvider) revalidate(s *preparedTypedIRStock)error{
 fresh,err:=prepareTypedIRUnicodeProvider(s);if err!=nil{return err}
 if fresh==nil||fresh.stock!=q.stock||!reflect.DeepEqual(fresh.receipt,q.receipt)||!reflect.DeepEqual(fresh.owners,q.owners)||len(fresh.sites)!=len(q.sites){return fmt.Errorf("different final selected Unicode proof")}
 for f,sites:=range q.sites{
  now:=fresh.sites[f];if len(now)!=len(sites){return fmt.Errorf("different final Unicode physical census")}
  for k,site:=range sites{n:=now[k];if n==nil||n.expression!=site.expression||n.origin!=site.origin||n.source!=site.source||!reflect.DeepEqual(n.instruction,site.instruction){return fmt.Errorf("different final Unicode physical call")}}
 }
 return nil
}
func(q *typedIRUnicodeProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 obj:=q.symbol(e.p,i.Symbol);if obj==nil||obj.Pkg()!=q.stock{return "",false,nil}
 fail:=func()(string,bool,error){return "",true,irUnsupported(i.Span,"different actual emitted Unicode classifier")}
 if e.fn==nil{return fail()}
 var prior *typedIRCheckedExternalFunctionSite
 for _,site:=range q.sites[e.fn]{if reflect.DeepEqual(site.instruction,i){if prior!=nil{return fail()};prior=site}}
 if prior==nil{return fail()}
 j:=typedIRUnicodeSignature(prior.origin,q.stock);if j<0{return fail()}
 s:=e.interfaces.stock
 site,err:=q.checkedSite(s,e.fn,prior.block,prior.index,prior.origin);if err!=nil{return "",true,err}
 if site.expression!=prior.expression||!reflect.DeepEqual(site.instruction,i)||!q.owns(site.source.Type,q.stock){return fail()}
 for j,id:=range []IRValueID{i.Inputs[0],i.Results[0]}{
  ty,err:=e.valueType(id);if err!=nil{return "",true,err}
  rust,err:=e.rustType(ty);if err!=nil{return "",true,err}
  if rust!=[]string{"i32","bool"}[j]{return fail()}
 }
 return e.value(i.Results[0])+" = crate::go_unicode_classify::is_"+[]string{"letter","digit","space"}[j]+"("+e.value(i.Inputs[0])+");\n",true,nil
}
