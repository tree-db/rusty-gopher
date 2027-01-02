package compiler

// Unsealed prototype: generic finite direct flag source/physical operation
// nomination using the coordinated future common eager original call
// receipt. This is NOT a provider, startup action, process backing owner,
// manifest authority, emitter, or current integration. Actual ordinary
// source/linked qualification is required after the common receipt lands.

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
 "sort"
)

type flagCommandSourceSite struct{
 original typedIRStockOriginalCall
 frame *IRFunction
 block IRBlockID
 index int
 instruction IRInstr
}
type flagCommandRegistration struct{
 site flagCommandSourceSite
 name,usage string
 defaultString string
 defaultBool bool
 kind string
 initial *types.Initializer
 ordinal int
 assignment *ast.AssignStmt
 lhs *ast.Ident
 variable *types.Var
 slot IRSymbolID
 place IRPlaceID
 storeIndex int
 store IRInstr
}
type flagCommandSourcePlan struct{
 self *flagCommandSourcePlan
 p *IRProgram
 b *typedIRInstanceBindings
 source *Package
 original *typedIRStockOriginalCalls
 selectors []typedIRStockOriginalSelector
 canonical,os,console *types.Package
 stock typedIRFlagBoolStockSource
 entry,initFrame *IRFunction
 registrations []flagCommandRegistration
 parse flagCommandSourceSite
 args []flagCommandSourceSite
 usageOriginal *typedIRStockOriginalUsageReceipt
 usage *flagUsagePhysicalPlan
}

func flagCommandOriginalSelectors() []typedIRStockOriginalSelector{
 return []typedIRStockOriginalSelector{{path:"flag",operation:"Bool"},{path:"flag",operation:"String"},{path:"flag",operation:"Parse"},{path:"flag",operation:"Args"},{path:"flag",operation:"PrintDefaults"}}
}
func flagCommandSelectorSubset(expected []typedIRStockOriginalSelector)bool{
 need:=map[typedIRStockOriginalSelector]int{}
 for _,x:=range flagCommandOriginalSelectors(){need[x]=1}
 for _,x:=range expected{if _,ok:=need[x];ok{need[x]--}}
 for _,n:=range need{if n!=0{return false}}
 return true
}
func flagCommandTypePresent(t types.Type)bool{return typedIRStockOriginalPresent(t)}
func flagCommandEntryOnce(f *IRFunction)bool{
 if f==nil||f.Entry==0||int(f.Entry)>=len(f.Blocks)||f.Blocks[f.Entry].ID!=f.Entry{return false}
 for _,block:=range f.Blocks[1:]{for _,target:=range block.Term.Targets{if target==f.Entry{return false}}}
 return true
}
// A CFG entry without a back-edge is not a once-invoked Go function.
// The generated startup call is outside ordinary Go IR. Refuse any
// reachable checked direct invocation or callable formation of main,
// including an init/helper calling it before or after flag registration.
func flagCommandRejectRepeatedEntry(p *IRProgram,b *typedIRInstanceBindings,entry *IRFunction)error{
 bad:=func(detail string)error{return fmt.Errorf("unproved generic ordinary canonical flag source/IR: "+detail)}
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||entry==nil||entry.Symbol!=p.Entry||entry.Symbol==0||
  int(entry.Symbol)>=len(p.Symbols)||entry.Instance==0{return bad("actual once-only generated entry")}
 origin,ok:=p.Symbols[entry.Symbol].Object.(*types.Func)
 inst:=b.Graph.Instance(entry.Instance)
 if !ok||origin==nil||inst==nil||inst.Origin!=origin||inst.External||inst.InitOwner||b.functions[entry.Instance]!=entry.Symbol{return bad("actual once-only generated entry identity")}
 // The original checker Use identity and exact lowered-frame source
 // owner are the boundary, not a closed list of calling opcodes. A
 // canonical main occurrence in any actual generated frame can repeat
 // or escape the entry, even if represented by a new physical call form.
 source:=p.SourcePackage(entry.Package)
 if source==nil||source.Type==nil||source.Info==nil||origin.Pkg()!=source.Type||source.Type.Scope().Lookup("main")!=origin{return bad("actual once-only checked entry owner")}
 for id,obj:=range source.Info.Uses{
  if obj!=origin{continue}
  if id==nil{return bad("different checked source generated entry reference")}
  for _,f:=range p.Functions{
   if f==nil{return bad("actual once-only physical frame")}
   if f.Package!=entry.Package{continue}
   checked,parent:=typedIRMethodSiteSourceOwner(b,f,id)
   if checked==nil||parent==nil{continue}
   if checked!=source{return bad("different checked source generated entry owner")}
   ref,ok:=b.Graph.Resolve(f.Instance,id)
   if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=entry.Instance||ref.Origin!=origin{return bad("different checked source generated entry reference")}
   return bad("reachable repeated or escaped flag-bearing generated entry invocation")
  }
 }
 // Independently fail closed on every physical occurrence of the real
 // entry symbol/object/instance, including forms not admitted above.
 for _,f:=range p.Functions{
  if f==nil{return bad("actual once-only physical frame")}
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   targetObject:=false
   if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){targetObject=p.Symbols[i.Symbol].Object==origin}
   targetInstance:=i.Instance!=0&&i.Instance==entry.Instance
   if !targetObject&&!targetInstance&&i.Symbol!=entry.Symbol{continue}
   if !targetObject||!targetInstance||i.Symbol!=entry.Symbol||i.Callee!=0{return bad("different physical generated entry reference")}
   expr,source,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(expr ast.Expr)bool{
    if i.Op==IRCall||i.Op==IRDefer||i.Op==IRGo{call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok{return false};expr=call.Fun}
    ref,ok:=b.Graph.Resolve(f.Instance,expr)
    return ok&&ref.Kind==typedIRDirectFunction&&ref.Instance==entry.Instance&&ref.Origin==origin
   })
   if !ok||expr==nil||source==nil||source.Info==nil{return bad("different checked source generated entry reference")}
   return bad("reachable repeated or escaped flag-bearing generated entry invocation")
  }}
 }
 return nil
}
func flagCommandDirectParent(parents map[ast.Node]ast.Node,n ast.Node)ast.Node{
 for {p:=parents[n];if x,ok:=p.(*ast.ParenExpr);ok&&x.X==n{n=x;continue};return p}
}
func flagCommandPhysicalCall(p *IRProgram,b *typedIRInstanceBindings,r typedIRStockOriginalCall,frame *IRFunction,block IRBlockID,index int,i IRInstr,params,results []types.Type)bool{
 if p==nil||b==nil||frame==nil||r.call==nil||r.origin==nil||i.Op!=IRCall||i.Span!=p.SpanNode(r.call)||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=r.origin||checkTypedIRStockExternalInstance(p,b,i)!=nil||len(i.Inputs)!=len(params)||len(i.Results)!=len(results)||i.Type==0||int(i.Type)>=len(p.Types)||!flagCommandTypePresent(p.Types[i.Type].Go){return false}
 if !reflect.DeepEqual(i,IRInstr{Op:IRCall,Type:i.Type,Span:i.Span,Symbol:i.Symbol,Instance:i.Instance,Inputs:i.Inputs,Results:i.Results})||!irStdSignature(typedIRStockCallableSignature(p.Types[i.Type].Go),false,params,results){return false}
 for j,id:=range i.Inputs{
  if id==0||int(id)>=len(frame.Values)||frame.Values[id].ID!=id||frame.Values[id].Type==0||int(frame.Values[id].Type)>=len(p.Types)||!flagCommandTypePresent(p.Types[frame.Values[id].Type].Go)||!types.Identical(p.Types[frame.Values[id].Type].Go,params[j]){return false}
 }
 for j,id:=range i.Results{
  if id==0||int(id)>=len(frame.Values)||frame.Values[id].ID!=id||frame.Values[id].Span!=i.Span||frame.Values[id].Type==0||int(frame.Values[id].Type)>=len(p.Types)||!flagCommandTypePresent(p.Types[frame.Values[id].Type].Go)||!types.Identical(p.Types[frame.Values[id].Type].Go,results[j]){return false}
 }
 return block!=0&&int(block)<len(frame.Blocks)&&frame.Blocks[block].ID==block&&index>=0&&index<len(frame.Blocks[block].Instrs)&&reflect.DeepEqual(frame.Blocks[block].Instrs[index],i)
}
func flagCommandSourceRegistration(p *IRProgram,b *typedIRInstanceBindings,source *Package,pkg *IRPackage,entry,initFrame *IRFunction,site flagCommandSourceSite)(flagCommandRegistration,error){
 bad:=func() (flagCommandRegistration,error){return flagCommandRegistration{},fmt.Errorf("unproved exact flag registration source/physical owner")}
 r:=flagCommandRegistration{site:site,ordinal:-1,storeIndex:-1}
 call:=site.original.call;kind:=site.original.origin.Name()
 if len(call.Args)!=3||len(site.instruction.Results)!=1||site.block!=site.frame.Entry||!flagCommandEntryOnce(site.frame){return bad()}
 r.kind=kind
 st,bt:=types.Typ[types.String],types.Typ[types.Bool]
 params:=[]types.Type{st,bt,st};resultType:=types.NewPointer(bt)
 if kind=="String"{params[1]=st;resultType=types.NewPointer(st)}else if kind!="Bool"{return bad()}
 args:=make([]constant.Value,3)
 for j,e:=range call.Args{
  expr:=ast.Unparen(e);tv,ok:=source.Info.Types[expr]
  if !ok||tv.Value==nil||!flagCommandTypePresent(tv.Type)||!typedIRFlagBoolConstant(p,site.frame,site.block,site.index,site.instruction.Inputs[j],expr,tv.Type,tv.Value,params[j],site.instruction.Span){return bad()}
  args[j]=tv.Value
 }
 if args[0].Kind()!=constant.String||args[2].Kind()!=constant.String{return bad()}
 r.name,r.usage=constant.StringVal(args[0]),constant.StringVal(args[2])
 if r.name==""||r.name[0]=='-'||flagCommandContainsByte(r.name,'='){return bad()}
 for _,x:=range []byte(r.name){if x<32||x>126{return bad()}}
 for _,x:=range []byte(r.usage){if (x<32||x>126)&&x!='\n'{return bad()}}
 if kind=="Bool"{if args[1].Kind()!=constant.Bool{return bad()};r.defaultBool=constant.BoolVal(args[1])}else{if args[1].Kind()!=constant.String{return bad()};r.defaultString=constant.StringVal(args[1])}
 // Match actual checked InitOrder rows; never infer a package owner
 // from a source string, filename, or the physical store alone.
 for j,init:=range source.Info.InitOrder{
  if init==nil||init.Rhs==nil||ast.Unparen(init.Rhs)!=call{continue}
  if r.initial!=nil||j>=len(pkg.InitOrder)||pkg.InitOrder[j]!=init||len(init.Lhs)!=1{return bad()}
  v:=init.Lhs[0]
  if v==nil||v.Pkg()!=source.Type||v.Name()=="_"||source.Type.Scope().Lookup(v.Name())!=v{return bad()}
  original:=source.typedIRStockOriginalCalls
  owner,ok:=original.initializerFor(source,source.Type,typedIRStockOriginalSelectors(),call,v)
  if !ok||owner!=init{return bad()}
  r.initial,r.ordinal,r.variable=init,j,v
 }
 var span,placeSpan IRSpan
 if r.initial!=nil{
  if initFrame==nil||site.frame!=initFrame||!initFrame.InitOwner||initFrame.Instance!=b.Graph.Initializer(source.Type){return bad()}
  r.slot=p.symbolIDs[r.variable]
  span=p.SpanNode(r.initial.Rhs);placeSpan=span
 }else{
  if site.frame!=entry||entry.InitOwner||site.original.file==nil{return bad()}
  parents:=parentNodes(site.original.file)
  assign,ok:=flagCommandDirectParent(parents,call).(*ast.AssignStmt)
  if !ok||assign.Tok!=token.DEFINE||len(assign.Rhs)!=1||ast.Unparen(assign.Rhs[0])!=call||len(assign.Lhs)!=1{return bad()}
  lhs,ok:=ast.Unparen(assign.Lhs[0]).(*ast.Ident);if !ok||lhs.Name=="_"{return bad()}
  v,ok:=source.Info.Defs[lhs].(*types.Var);if !ok||v.Pkg()!=source.Type{return bad()}
  r.assignment,r.lhs,r.variable=assign,lhs,v
  r.slot=b.locals[entry.Instance][v]
  span=p.SpanNode(assign);placeSpan=p.SpanNode(lhs)
 }
 if !flagCommandTypePresent(r.variable.Type())||!types.Identical(r.variable.Type(),resultType)||r.slot==0||int(r.slot)>=len(p.Symbols){return bad()}
 sym:=p.Symbols[r.slot];if sym.ID!=r.slot||sym.Object!=r.variable||sym.Package!=pkg.ID||sym.External||sym.Global!=(r.initial!=nil){return bad()}
 value:=site.instruction.Results[0];uses:=0
 for _,place:=range site.frame.Places[1:]{if place.Base==value{uses++};if place.Index==value{uses++}}
 for _,block:=range site.frame.Blocks[1:]{
  for _,id:=range block.Term.Inputs{if id==value{uses++}}
  for j,i:=range block.Instrs{
   for _,id:=range i.Inputs{if id==value{uses++}}
   if i.Callee==value{uses++};for _,c:=range i.SelectCases{if c.Channel==value{uses++};if c.Send==value{uses++}}
   if i.Op!=IRStore||len(i.Inputs)!=1||i.Inputs[0]!=value{continue}
   if r.storeIndex!=-1||block.ID!=site.block||j<=site.index||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(site.frame.Places)||i.Span!=span{return bad()}
   place:=site.frame.Places[i.Places[0]]
   if place.ID!=i.Places[0]||place.Kind!=IRPlaceSymbol||place.Symbol!=r.slot||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Span!=placeSpan||place.Type!=sym.Type||place.Type==0||int(place.Type)>=len(p.Types)||!flagCommandTypePresent(p.Types[place.Type].Go)||!types.Identical(p.Types[place.Type].Go,resultType)||!reflect.DeepEqual(i,IRInstr{Op:IRStore,Span:span,Inputs:[]IRValueID{value},Places:[]IRPlaceID{place.ID}}){return bad()}
   r.place,r.storeIndex,r.store=place.ID,j,typedIRRecoverCopiedInstruction(i)
  }
 }
 if uses!=1||r.storeIndex<0{return bad()}
 return r,nil
}
// Byte-exact name validation for the already checked source constant.
func flagCommandContainsByte(s string,want byte)bool{for j:=0;j<len(s);j++{if s[j]==want{return true}};return false}

func prepareFlagCommandSourcePlan(p *IRProgram,b *typedIRInstanceBindings,original *typedIRStockOriginalCalls,expected []typedIRStockOriginalSelector)(result *flagCommandSourcePlan,err error){
 bad:=func(detail string)(*flagCommandSourcePlan,error){return nil,fmt.Errorf("unproved generic ordinary canonical flag source/IR: %s",detail)}
 defer func(){if recover()!=nil{result,err=bad("invalid copied source/graph object")}}()
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||p.Compiler==nil||p.StockProfile==nil||!typedIRMathPureOrdinaryCommand(p,p.StockProfile)||!typedIRProcessExitOrdinary(p)||typedIRHasGoSource(p)||!flagCommandSelectorSubset(expected)||!reflect.DeepEqual(expected,typedIRStockOriginalSelectors()){return bad("ordinary source profile")}
 entry:=p.Function(p.Entry);if entry==nil||entry.InitOwner||entry.Closure!=0||entry.Receiver!=0||entry.Decl==nil||entry.Body!=entry.Decl.Body||!flagCommandEntryOnce(entry)||entry.Package==0||int(entry.Package)>=len(p.Packages){return bad("actual entry frame")}
 if err:=flagCommandRejectRepeatedEntry(p,b,entry);err!=nil{return nil,err}
 pkg:=&p.Packages[entry.Package];source:=pkg.Source
 if source==nil||source.Type==nil||source.Info==nil||p.SourcePackage(pkg.ID)!=source||original==nil||original!=source.typedIRStockOriginalCalls||!original.matches(source,source.Type,expected){return bad("actual eager original flag call custody")}
 r:=&flagCommandSourcePlan{p:p,b:b,source:source,original:original,selectors:append([]typedIRStockOriginalSelector(nil),expected...),entry:entry};r.self=r
 for _,dep:=range source.Type.Imports(){if dep==nil{return bad("actual checked caller import")};switch dep.Path(){case "flag":r.canonical=dep;case "fmt":r.console=dep}}
 if r.canonical==nil||r.console==nil{return bad("direct actual canonical flag/fmt owners")}
 var e error;r.os,e=p.Compiler.ext.Import("os");if e!=nil||r.os==nil{return bad("canonical transitive os export owner")}
 transitive:=0;for _,dep:=range r.canonical.Imports(){if dep==r.os{transitive++}}
 if transitive!=1{return bad("actual canonical flag dependency os")}
 for _,dep:=range []*types.Package{r.canonical,r.os,r.console}{if p.packageIDs[dep]!=0||!p.StockPaths[dep.Path()]||!dep.Complete(){return bad("actual canonical stock profile owner")}}
 r.stock,e=typedIRFlagBoolActualStockSource(p,r.canonical,r.os);if e!=nil{return nil,e}
 if e=flagCommandStockAddedABI(p,r.canonical,r.stock,source.typedIRStockOriginalUsage!=nil&&len(source.typedIRStockOriginalUsage.occurrences)!=0);e!=nil{return nil,e}
 for _,row:=range p.Packages[1:]{
  src:=row.Source;if src==nil||src.Type==nil||src.Info==nil||p.SourcePackage(row.ID)!=src{return bad("actual source package owner")}
  for _,dep:=range src.Type.Imports(){if dep==nil{return bad("actual source dependency")};if dep.Path()=="flag"&&(src!=source||dep!=r.canonical){return bad("different actual flag source owner")}}
 }
 if len(pkg.InitOrder)!=len(source.Info.InitOrder){return bad("actual initializer roster")}
 for j,row:=range pkg.InitOrder{if row!=source.Info.InitOrder[j]{return bad("actual initializer identity")}}
 if pkg.InitFunction!=0{r.initFrame=p.Function(pkg.InitFunction);if r.initFrame==nil||!r.initFrame.InitOwner||r.initFrame.Package!=pkg.ID||r.initFrame.Instance!=b.Graph.Initializer(source.Type){return bad("actual ordinary initializer frame")}}
 st,bt:=types.Typ[types.String],types.Typ[types.Bool]
 signatures:=map[string]struct{in,out []types.Type}{
  "Bool":{[]types.Type{st,bt,st},[]types.Type{types.NewPointer(bt)}},
  "String":{[]types.Type{st,st,st},[]types.Type{types.NewPointer(st)}},
  "Parse":{nil,nil},"Args":{nil,[]types.Type{types.NewSlice(st)}},"PrintDefaults":{nil,nil},
 }
 bySpan:=map[IRSpan]typedIRStockOriginalCall{};byIdent:=map[*ast.Ident]bool{}
 for call,site:=range original.calls{
  if site.origin==nil||site.origin.Pkg()!=r.canonical{continue}
  spec,ok:=signatures[site.origin.Name()]
  if !ok||site.call!=call||site.origin!=r.canonical.Scope().Lookup(site.origin.Name())||!irStdSignature(typedIRStockCallableSignature(site.origin.Type()),false,spec.in,spec.out)||call.Ellipsis.IsValid(){return bad("canonical original flag ABI")}
  sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||source.Info.Uses[sel.Sel]!=site.origin||source.Info.Selections[sel]!=nil||site.qualifierObject==nil||site.qualifierObject.Imported()!=r.canonical{return bad("actual original direct qualified flag call")}
  span:=p.SpanNode(call);if bySpan[span].call!=nil||byIdent[sel.Sel]{return bad("duplicate source flag occurrence")}
  bySpan[span]=site;byIdent[sel.Sel]=true
 }
 r.usageOriginal=source.typedIRStockOriginalUsage
 usageOriginal,hasUsage,e:=flagUsageOriginalFrom(r.usageOriginal,source,nil)
 if e!=nil{return bad("additional selected flag source observation")}
 if hasUsage{
  if usageOriginal.canonical!=r.canonical{return bad("different actual original Usage canonical owner")}
  for _,id:=range usageOriginal.allowed{if id==nil||byIdent[id]{return bad("duplicate original canonical flag variable occurrence")};byIdent[id]=true}
 }
 for _,row:=range p.Packages[1:]{for id,obj:=range row.Source.Info.Uses{if obj!=nil&&obj.Pkg()!=nil&&obj.Pkg().Path()=="flag"&&(row.Source!=source||obj.Pkg()!=r.canonical||!byIdent[id]){return bad("additional selected flag source observation")}}}
 seen:=map[IRSpan]bool{};names:=map[string]bool{};slots:=map[IRSymbolID]bool{}
 var usageDefaults []flagCommandSourceSite
 for _,frame:=range p.Functions{
  if frame==nil{return bad("actual physical frame")}
  for _,block:=range frame.Blocks[1:]{for j,i:=range block.Instrs{
   if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
   obj,ok:=p.Symbols[i.Symbol].Object.(*types.Func);if !ok||obj.Pkg()==nil||obj.Pkg().Path()!="flag"{continue}
   site:=bySpan[i.Span];spec,ok:=signatures[obj.Name()]
   if !ok||site.origin!=obj||seen[i.Span]||!flagCommandPhysicalCall(p,b,site,frame,block.ID,j,i,spec.in,spec.out){return bad("actual checked direct flag physical operation")}
   seen[i.Span]=true
   physical:=flagCommandSourceSite{original:site,frame:frame,block:block.ID,index:j,instruction:typedIRRecoverCopiedInstruction(i)}
   switch obj.Name(){
   case "String","Bool":
    reg,e:=flagCommandSourceRegistration(p,b,source,pkg,entry,r.initFrame,physical)
    if e!=nil{return nil,e};if names[reg.name]||slots[reg.slot]{return bad("duplicate checked registration name/storage")}
    names[reg.name]=true;slots[reg.slot]=true;r.registrations=append(r.registrations,reg)
   case "Parse":
    if r.parse.frame!=nil||frame!=entry||block.ID!=entry.Entry{return bad("unique actual Parse entry operation")}
    parent:=flagCommandDirectParent(parentNodes(site.file),site.call)
    stmt,ok:=parent.(*ast.ExprStmt);if !ok||ast.Unparen(stmt.X)!=site.call{return bad("actual discarded Parse source statement")}
    r.parse=physical
   case "Args":
    if frame!=entry||block.ID!=entry.Entry{return bad("actual Args result after entry Parse")}
    r.args=append(r.args,physical)
   case "PrintDefaults":
    if !hasUsage{return bad("additional selected flag source observation")}
    parent:=flagCommandDirectParent(parentNodes(site.file),site.call)
    stmt,ok:=parent.(*ast.ExprStmt);if !ok||ast.Unparen(stmt.X)!=site.call{return bad("actual discarded PrintDefaults source statement")}
    usageDefaults=append(usageDefaults,physical)
   }
  }}
 }
 // Every actual Args use is rejoined, but no Args call is invented or
 // required if the source only registers and parses flags.
 if len(seen)!=len(bySpan)||len(r.registrations)==0||r.parse.frame==nil{return bad("complete source/physical registration/Parse/Args roster")}
 sort.Slice(r.registrations,func(i,j int)bool{a,b:=r.registrations[i],r.registrations[j];if (a.initial!=nil)!=(b.initial!=nil){return a.initial!=nil};return a.site.index<b.site.index})
 for j,reg:=range r.registrations{
  if j>0{previous:=r.registrations[j-1];if previous.site.frame==reg.site.frame&&(previous.storeIndex>=reg.site.index||previous.initial!=nil&&previous.ordinal>=reg.ordinal){return bad("actual registration order")}}
  if reg.initial==nil&&(reg.site.frame!=r.parse.frame||reg.site.block!=r.parse.block||reg.storeIndex>=r.parse.index){return bad("actual local registration before Parse")}
 }
 for _,site:=range r.args{if site.frame!=r.parse.frame||site.block!=r.parse.block||site.index<=r.parse.index{return bad("actual Args after Parse")}}
 if hasUsage{
  original,ok,e:=flagUsageOriginalFrom(r.usageOriginal,source,usageDefaults)
  if e!=nil||!ok{return bad("actual original Usage/PrintDefaults receipt")}
  r.usage,e=prepareFlagUsagePhysicalPlan(p,b,entry,r.parse,original)
  if e!=nil{return nil,e}
  if r.usage==nil{return bad("missing actual Usage physical owner")}
 }
 return r,nil
}


// Independently recheck the same selected physical flagged source member
// for the added ABI connections. The fresh package can never replace
// the canonical actual export owner. The previously authenticated Bool,
// Parse, startup sentinels and exact four os.Args uses remain required.
func flagCommandStockAddedABI(p *IRProgram,canonical *types.Package,stock typedIRFlagBoolStockSource,usage bool)error{
 bad:=func(detail string)error{return fmt.Errorf("unproved generic flag added stock ABI: %s",detail)}
 if p==nil||p.Compiler==nil||p.StockProfile==nil||canonical==nil||stock.inventory==nil{return bad("owner")}
 spec:=typedIRStockInventorySpec{path:"flag",name:"flag",selected:[]string{"flag.go"},sources:map[string]string{"flag.go":typedIRFlagBoolStockDigest}}
 fs,files,e:=typedIRPrivateInitParseSelected(p.StockProfile,spec,stock.inventory);if e!=nil{return e}
 if len(files)!=1{return bad("selected source member")}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},Implicits:map[ast.Node]types.Object{}}
 cfg:=types.Config{Importer:p.Compiler.ext,GoVersion:p.StockProfile.GoVersion,Sizes:p.GoSizes}
 checked,e:=cfg.Check("flag",fs,files,info);if e!=nil{return e}
 if checked==nil||checked==canonical||!checked.Complete(){return bad("independent checked source")}
 st:=types.Typ[types.String];want:=map[string]struct{in,out []types.Type}{"String":{[]types.Type{st,st,st},[]types.Type{types.NewPointer(st)}},"Args":{nil,[]types.Type{types.NewSlice(st)}}}
 if usage{want["PrintDefaults"]=struct{in,out []types.Type}{nil,nil}}
 functions:=map[string]*types.Func{};decls:=map[string]*ast.FuncDecl{}
 for name,sig:=range want{
  actual,aok:=canonical.Scope().Lookup(name).(*types.Func);source,sok:=checked.Scope().Lookup(name).(*types.Func)
  if !aok||!sok||actual.Pkg()!=canonical||source.Pkg()!=checked||!types.Identical(actual.Type(),source.Type())||!irStdSignature(typedIRStockCallableSignature(source.Type()),false,sig.in,sig.out){return bad("canonical source/export signature "+name)}
  functions[name]=source
 }
 for _,d:=range files[0].Decls{
  decl,ok:=d.(*ast.FuncDecl);if !ok||decl.Recv!=nil||functions[decl.Name.Name]==nil{continue}
  if decls[decl.Name.Name]!=nil||info.Defs[decl.Name]!=functions[decl.Name.Name]||decl.Body==nil||len(decl.Body.List)!=1{return bad("actual global stock operation declaration")}
  decls[decl.Name.Name]=decl
 }
 command,ok:=checked.Scope().Lookup("CommandLine").(*types.Var);if !ok||command.Pkg()!=checked{return bad("actual CommandLine source variable")}
 set,ok:=checked.Scope().Lookup("FlagSet").(*types.TypeName);if !ok||set.Pkg()!=checked||!types.Identical(command.Type(),types.NewPointer(set.Type())){return bad("actual checked FlagSet source type")}
 // Top-level Args directly returns the existing actual CommandLine.args
 // field descriptor; no new allocation or copy in the selected source.
 args:=decls["Args"];if args==nil{return bad("actual Args declaration")}
 ret,ok:=args.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return bad("actual Args return")}
 sel,ok:=ret.Results[0].(*ast.SelectorExpr);if !ok{return bad("actual Args field selection")}
 base,ok:=sel.X.(*ast.Ident);field:=info.Selections[sel]
 if !ok||info.Uses[base]!=command||field==nil||field.Kind()!=types.FieldVal||field.Obj().Name()!="args"||field.Obj().Pkg()!=checked||!types.Identical(field.Type(),types.NewSlice(st)){return bad("actual residual slice field identity")}
 // Top-level String forwards exactly its checked name/default/usage
 // operands to the actual canonical CommandLine.String method.
 str:=decls["String"];if str==nil{return bad("actual String declaration")}
 ret,ok=str.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return bad("actual String return")}
 call,ok:=ret.Results[0].(*ast.CallExpr);if !ok||len(call.Args)!=3||call.Ellipsis.IsValid(){return bad("actual String method call")}
 sel,ok=call.Fun.(*ast.SelectorExpr);if !ok{return bad("actual String method selection")}
 base,ok=sel.X.(*ast.Ident);method:=info.Selections[sel]
 expected,_,_:=types.LookupFieldOrMethod(command.Type(),true,checked,"String")
 if !ok||info.Uses[base]!=command||method==nil||method.Kind()!=types.MethodVal||method.Obj()!=expected||!irStdSignature(typedIRStockCallableSignature(method.Type()),false,want["String"].in,want["String"].out){return bad("actual canonical String method identity")}
 sig,ok:=functions["String"].Type().(*types.Signature);if !ok||sig.Params().Len()!=3{return bad("actual String formal identity")}
 for j,arg:=range call.Args{id,ok:=arg.(*ast.Ident);if !ok||info.Uses[id]!=sig.Params().At(j){return bad("actual String forwarded operand")}}
 methodObject,ok:=expected.(*types.Func);if !ok{return bad("actual String method declaration")}
 if e=flagCommandStockStringImplementation(files[0],checked,info,command.Type(),methodObject);e!=nil{return e}
 if usage{if e=flagCommandStockUsageImplementation(files[0],canonical,checked,info,command,functions["PrintDefaults"],decls["PrintDefaults"]);e!=nil{return e}}
 return nil
}

// Authenticate the actual selected string registration pointer and its
// setter/default formatting, not just the exported String wrapper's ABI.
// Other flag.Value implementations, retained callbacks and dynamic user
// registration remain outside this bounded source nomination.
func flagCommandStockStringImplementation(file *ast.File,checked *types.Package,info *types.Info,commandType types.Type,stringMethod *types.Func)error{
 bad:=func(detail string)error{return fmt.Errorf("unproved selected flag string implementation: %s",detail)}
 if file==nil||checked==nil||info==nil||stringMethod==nil||stringMethod.Pkg()!=checked{return bad("actual owner")}
 matching:=func(obj *types.Func)(*ast.FuncDecl,*types.Signature,bool){
  if obj==nil||obj.Pkg()!=checked{return nil,nil,false}
  sig,ok:=obj.Type().(*types.Signature);if !ok{return nil,nil,false}
  var result *ast.FuncDecl
  for _,d:=range file.Decls{fn,yes:=d.(*ast.FuncDecl);if yes&&info.Defs[fn.Name]==obj{if result!=nil{return nil,nil,false};result=fn}}
  return result,sig,result!=nil&&result.Body!=nil
 }
 idIs:=func(expr ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(expr).(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj}
 methodCall:=func(call *ast.CallExpr,receiver types.Object,method *types.Func,count int)bool{
  if call==nil||len(call.Args)!=count||call.Ellipsis.IsValid()||method==nil{return false}
  sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||!idIs(sel.X,receiver){return false}
  pick:=info.Selections[sel];return pick!=nil&&pick.Kind()==types.MethodVal&&pick.Obj()==method
 }
 method:=func(receiver types.Type,name string)*types.Func{x,_,_:=types.LookupFieldOrMethod(receiver,true,checked,name);f,_:=x.(*types.Func);return f}
 getExprCall:=func(stmt ast.Stmt)*ast.CallExpr{e,ok:=stmt.(*ast.ExprStmt);if !ok{return nil};c,_:=ast.Unparen(e.X).(*ast.CallExpr);return c}
 returned:=func(stmt ast.Stmt)ast.Expr{r,ok:=stmt.(*ast.ReturnStmt);if !ok||len(r.Results)!=1{return nil};return r.Results[0]}
 starOf:=func(expr ast.Expr,obj types.Object)bool{x,ok:=ast.Unparen(expr).(*ast.StarExpr);return ok&&idIs(x.X,obj)}
 assignment:=func(stmt ast.Stmt)(*ast.AssignStmt,bool){a,ok:=stmt.(*ast.AssignStmt);return a,ok&&len(a.Lhs)==1&&len(a.Rhs)==1}
 st:=types.Typ[types.String]
 strPtr:=types.NewPointer(st)
 namedObj,ok:=checked.Scope().Lookup("stringValue").(*types.TypeName);if !ok||namedObj.Pkg()!=checked||namedObj.IsAlias(){return bad("actual private named string value")}
 named,ok:=namedObj.Type().(*types.Named);if !ok||named.Origin()!=named||!types.Identical(named.Underlying(),st){return bad("actual private string value underlying type")}
 namedPtr:=types.NewPointer(named)
 stringVar:=method(commandType,"StringVar");varMethod:=method(commandType,"Var")
 alloc,allocSig,ok:=matching(stringMethod)
 if !ok||allocSig.Recv()==nil||allocSig.Params().Len()!=3||allocSig.Results().Len()!=1||!types.Identical(allocSig.Results().At(0).Type(),strPtr)||len(alloc.Body.List)!=3{return bad("actual String pointer allocating body")}
 a,ok:=assignment(alloc.Body.List[0]);if !ok||a.Tok!=token.DEFINE{return bad("actual String local pointer declaration")}
 id,ok:=a.Lhs[0].(*ast.Ident);if !ok{return bad("actual String local pointer identifier")}
 slot,ok:=info.Defs[id].(*types.Var);if !ok||slot.Pkg()!=checked||!types.Identical(slot.Type(),strPtr){return bad("actual String pointer local type")}
 n,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if !ok||len(n.Args)!=1||n.Ellipsis.IsValid()||!idIs(n.Fun,types.Universe.Lookup("new"))||!idIs(n.Args[0],types.Universe.Lookup("string"))||!types.Identical(info.TypeOf(n),strPtr){return bad("actual new(string) allocation")}
 pass:=getExprCall(alloc.Body.List[1]);if !methodCall(pass,allocSig.Recv(),stringVar,4)||!idIs(pass.Args[0],slot){return bad("actual StringVar receiver and pointer")}
 for j:=0;j<3;j++{if !idIs(pass.Args[j+1],allocSig.Params().At(j)){return bad("actual StringVar forwarded formal")}}
 if result:=returned(alloc.Body.List[2]);result==nil||!idIs(result,slot){return bad("actual original returned allocation")}
 // The same pointer is converted to private stringValue and passed to
 // the canonical FlagSet.Var registration, where the selected Value
 // methods operate on that storage.
 register,regSig,ok:=matching(stringVar)
 if !ok||regSig.Recv()==nil||regSig.Params().Len()!=4||len(register.Body.List)!=1{return bad("actual StringVar body")}
 reg:=getExprCall(register.Body.List[0]);if !methodCall(reg,regSig.Recv(),varMethod,3)||!idIs(reg.Args[1],regSig.Params().At(1))||!idIs(reg.Args[2],regSig.Params().At(3)){return bad("actual canonical Var registration")}
 constructor,ok:=checked.Scope().Lookup("newStringValue").(*types.Func);if !ok{return bad("actual private constructor")}
 construct,ok:=ast.Unparen(reg.Args[0]).(*ast.CallExpr);if !ok||construct.Ellipsis.IsValid()||len(construct.Args)!=2||!idIs(construct.Fun,constructor)||!idIs(construct.Args[0],regSig.Params().At(2))||!idIs(construct.Args[1],regSig.Params().At(0)){return bad("actual private constructor forwarding")}
 ctor,ctorSig,ok:=matching(constructor)
 if !ok||ctorSig.Recv()!=nil||ctorSig.Params().Len()!=2||ctorSig.Results().Len()!=1||!types.Identical(ctorSig.Results().At(0).Type(),namedPtr)||len(ctor.Body.List)!=2{return bad("actual stringValue constructor body")}
 a,ok=assignment(ctor.Body.List[0]);if !ok||a.Tok!=token.ASSIGN||!starOf(a.Lhs[0],ctorSig.Params().At(1))||!idIs(a.Rhs[0],ctorSig.Params().At(0)){return bad("actual default stored through returned pointer")}
 r:=returned(ctor.Body.List[1]);if r==nil{return bad("missing actual private pointer conversion")}
 conv,ok:=ast.Unparen(r).(*ast.CallExpr);if !ok||len(conv.Args)!=1||conv.Ellipsis.IsValid()||!info.Types[ast.Unparen(conv.Fun)].IsType()||!types.Identical(info.TypeOf(conv),namedPtr)||!idIs(conv.Args[0],ctorSig.Params().At(1)){return bad("actual pointer conversion without fresh allocation")}
 setter:=method(namedPtr,"Set")
 setDecl,setSig,ok:=matching(setter)
 if !ok||setSig.Recv()==nil||setSig.Params().Len()!=1||setSig.Results().Len()!=1||!types.Identical(setSig.Results().At(0).Type(),types.Universe.Lookup("error").Type())||len(setDecl.Body.List)!=2{return bad("actual private String Set body")}
 a,ok=assignment(setDecl.Body.List[0]);if !ok||a.Tok!=token.ASSIGN||!starOf(a.Lhs[0],setSig.Recv()){return bad("actual same-slot String Set")}
 conv,ok=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if !ok||conv.Ellipsis.IsValid()||len(conv.Args)!=1||!idIs(conv.Fun,namedObj)||!idIs(conv.Args[0],setSig.Params().At(0))||!types.Identical(info.TypeOf(conv),named){return bad("actual same-slot String conversion")}
 if r=returned(setDecl.Body.List[1]);r==nil||!idIs(r,types.Universe.Lookup("nil")){return bad("actual String Set nil result")}
 render:=method(namedPtr,"String")
 renderDecl,renderSig,ok:=matching(render)
 if !ok||renderSig.Recv()==nil||renderSig.Params().Len()!=0||renderSig.Results().Len()!=1||!types.Identical(renderSig.Results().At(0).Type(),st)||len(renderDecl.Body.List)!=1{return bad("actual stored default String body")}
 r=returned(renderDecl.Body.List[0]);if r==nil{return bad("actual stored default return")}
 conv,ok=ast.Unparen(r).(*ast.CallExpr);if !ok||conv.Ellipsis.IsValid()||len(conv.Args)!=1||!idIs(conv.Fun,types.Universe.Lookup("string"))||!starOf(conv.Args[0],renderSig.Recv())||!types.Identical(info.TypeOf(conv),st){return bad("actual stored default dereference")}
 return nil
}

func(r *flagCommandSourcePlan) same(other *flagCommandSourcePlan)bool{
 if r==nil||other==nil{return r==other}
 if r.self!=r||other.self!=other||r.p!=other.p||r.b!=other.b||r.source!=other.source||r.original!=other.original||r.canonical!=other.canonical||r.os!=other.os||r.console!=other.console||r.entry!=other.entry||r.initFrame!=other.initFrame||!reflect.DeepEqual(r.selectors,other.selectors)||r.stock.osArgs!=other.stock.osArgs||r.stock.observerOffsets!=other.stock.observerOffsets||r.stock.initNames!=other.stock.initNames||!r.stock.inventory.same(other.stock.inventory){return false}
 return reflect.DeepEqual(r.registrations,other.registrations)&&reflect.DeepEqual(r.parse,other.parse)&&reflect.DeepEqual(r.args,other.args)&&r.usageOriginal==other.usageOriginal&&reflect.DeepEqual(r.usage,other.usage)
}
func(r *flagCommandSourcePlan) revalidate()error{
 if r==nil||r.self!=r{return fmt.Errorf("missing actual generic flag source owner")}
 next,e:=prepareFlagCommandSourcePlan(r.p,r.b,r.original,r.selectors)
 if e!=nil{return e};if !r.same(next){return fmt.Errorf("different actual generic flag original source/physical nomination")}
 return nil
}

// Rejoin the actual selected flag.go wrapper and late callback variable.
// The existing exact selected file digest and writable Parse/error proof
// remain mandatory; this corroborates new public variable/call ABI roles.
func flagCommandStockUsageImplementation(file *ast.File,canonical,checked *types.Package,info *types.Info,command *types.Var,defaults *types.Func,wrapper *ast.FuncDecl)error{
 bad:=func(detail string)error{return fmt.Errorf("unproved selected flag Usage/PrintDefaults implementation: %s",detail)}
 if file==nil||canonical==nil||checked==nil||info==nil||command==nil||defaults==nil||wrapper==nil||wrapper.Body==nil||len(wrapper.Body.List)!=1{return bad("actual source owner")}
 usage,ok:=checked.Scope().Lookup("Usage").(*types.Var);actual,yes:=canonical.Scope().Lookup("Usage").(*types.Var)
 if !ok||!yes||usage==nil||actual==nil||usage.Pkg()!=checked||actual.Pkg()!=canonical||!flagUsageExactSignature(usage.Type())||!flagUsageExactSignature(actual.Type())||!types.Identical(usage.Type(),actual.Type()){return bad("canonical Usage variable signature")}
 exprCall:=func(stmt ast.Stmt)*ast.CallExpr{e,ok:=stmt.(*ast.ExprStmt);if !ok{return nil};c,_:=ast.Unparen(e.X).(*ast.CallExpr);return c}
 idIs:=func(expr ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(expr).(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj}
 call:=exprCall(wrapper.Body.List[0]);if call==nil||len(call.Args)!=0||call.Ellipsis.IsValid(){return bad("actual PrintDefaults wrapper expression")}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||!idIs(sel.X,command){return bad("actual PrintDefaults CommandLine receiver")}
 method,_,_:=types.LookupFieldOrMethod(command.Type(),true,checked,"PrintDefaults")
 selection:=info.Selections[sel]
 if selection==nil||selection.Kind()!=types.MethodVal||selection.Obj()!=method||!flagUsageExactSignature(selection.Type()){return bad("actual canonical PrintDefaults method")}
 late,ok:=checked.Scope().Lookup("commandLineUsage").(*types.Func);if !ok||late.Pkg()!=checked||!flagUsageExactSignature(late.Type()){return bad("actual late Usage function")}
 var initial *ast.FuncLit;var forwarding *ast.FuncDecl;var startup *ast.FuncDecl
 for _,d:=range file.Decls{
  switch x:=d.(type){
  case *ast.GenDecl:
   if x.Tok!=token.VAR{continue}
   for _,row:=range x.Specs{spec,ok:=row.(*ast.ValueSpec);if !ok{continue};for _,id:=range spec.Names{if info.Defs[id]!=usage{continue}
    if initial!=nil||len(spec.Names)!=1||len(spec.Values)!=1{return bad("different actual Usage default source declaration")}
    initial,_=ast.Unparen(spec.Values[0]).(*ast.FuncLit);if initial==nil||initial.Body==nil||len(initial.Body.List)!=2||!flagUsageExactSignature(info.TypeOf(initial)){return bad("actual default Usage function literal")}
   }}
  case *ast.FuncDecl:
   if info.Defs[x.Name]==late{if forwarding!=nil{return bad("duplicate late Usage forwarding declaration")};forwarding=x}
   if x.Recv==nil&&x.Name.Name=="init"{if startup!=nil{return bad("different actual flag startup declaration")};startup=x}
  }
 }
 if initial==nil||forwarding==nil||forwarding.Body==nil||len(forwarding.Body.List)!=1||startup==nil||startup.Body==nil{return bad("actual Usage initializer/forwarding/startup owner")}
 finalDefault:=exprCall(initial.Body.List[1])
 if finalDefault==nil||len(finalDefault.Args)!=0||!idIs(finalDefault.Fun,defaults){return bad("actual default Usage calls PrintDefaults")}
 dynamic:=exprCall(forwarding.Body.List[0])
 if dynamic==nil||len(dynamic.Args)!=0||dynamic.Ellipsis.IsValid()||!idIs(dynamic.Fun,usage){return bad("actual late mutable global Usage call")}
 // The selected startup installs the forwarding function, not a copy
 // of Usage, so Parse help/error observes the current callback slot.
 count:=0
 for _,stmt:=range startup.Body.List{
  assign,ok:=stmt.(*ast.AssignStmt);if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{continue}
  field,ok:=ast.Unparen(assign.Lhs[0]).(*ast.SelectorExpr);if !ok||!idIs(field.X,command){continue}
  pick:=info.Selections[field];if pick==nil||pick.Kind()!=types.FieldVal||pick.Obj().Name()!="Usage"||pick.Obj().Pkg()!=checked||!flagUsageExactSignature(pick.Type()){continue}
  if !idIs(assign.Rhs[0],late){return bad("different startup Usage forwarding value")};count++
 }
 if count!=1{return bad("missing single late Usage startup binding")}
 return nil
}
