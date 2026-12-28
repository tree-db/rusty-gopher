package compiler

import(
 "bytes"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
 "regexp"
 "sort"
 "strings"
)

// The private broad fragment can render only the exact source-joined
// root and literal, using a finite typed caller-cut trait. It neither
// installs the ordinary program/provider nor implements any cut.
type typedIRFocusedBroadCallbackFragmentReceipt struct{
 Schema string `json:"schema"`
 Root typedIRArchiveDiagnosticSourceDeclaration `json:"root"`
 PackageModule string `json:"package_module"`
 RootSymbol string `json:"root_symbol"`
 RootRust string `json:"root_rust"`
 RootSHA256 string `json:"root_sha256"`
 ClosureSymbol string `json:"closure_symbol"`
 ClosureRust string `json:"closure_rust"`
 ClosureSHA256 string `json:"closure_sha256"`
 TypesRust string `json:"types_rust"`
 TypesSHA256 string `json:"types_sha256"`
 TraitRust string `json:"trait_rust"`
 TraitSHA256 string `json:"trait_sha256"`
 Params []typedIRFocusedMethodFragmentABI `json:"params"`
 Results []typedIRFocusedMethodFragmentABI `json:"results"`
 Cuts []typedIRFocusedRootCutABI `json:"cuts"`
 Callback typedIRArchiveRootCallbackBroadReceipt `json:"callback"`
 Records []typedIRFocusedMethodFragmentRecord `json:"records"`
 HeapProfile string `json:"heap_profile"`
 HeapReceipt string `json:"heap_receipt"`
 HeapSHA256 string `json:"heap_sha256"`
 StockSources map[string]string `json:"stock_source_sha256"`
 StockSelected map[string][]string `json:"stock_selected_go_files"`
 StockCompiled map[string][]string `json:"stock_compiled_go_files"`
 RuntimeSources []typedIRFocusedRootObservationRuntimeSource `json:"runtime_sources"`
 StartupAuthority bool `json:"startup_authority"`
 ApplicationAuthority bool `json:"application_authority"`
 ProviderAuthority bool `json:"provider_authority"`
 CutImplementationAuthority bool `json:"cut_implementation_authority"`
 ExecutionAuthority bool `json:"execution_authority"`
}
type typedIRFocusedBroadCallbackKey struct{frame IRSymbolID;block IRBlockID;index int}
type typedIRFocusedBroadCallbackSite struct{
 instruction IRInstr
 kind string
 cut *typedIRFocusedRootCutABI
 stockFn *types.Func
 endian *typedIREndianOwner
 slices typedIRSlicesSortCall
}
type typedIRFocusedBroadCallbackFragment struct{
 p *IRProgram
 b *typedIRInstanceBindings
 root,child *IRFunction
 source *typedIRArchiveFocusRootCallbackBroadPlan
 proof *typedIRArchiveRootObservationIRReport
 stock *typedIRPrivateCallbackStock
 cutRefs map[string]*typedIRArchiveFocusDecl
 sites map[typedIRFocusedBroadCallbackKey]typedIRFocusedBroadCallbackSite
 seen map[typedIRFocusedBroadCallbackKey]bool
}
func(c *typedIRFocusedBroadCallbackFragment) matches(e irRustEmitter)bool{
 return c!=nil&&e.focusedBroadCallback==c&&e.p==c.p&&c.p!=nil&&c.b!=nil&&c.b.Program==c.p&&
  (e.fn==c.root||e.fn==c.child)&&e.interfaces==nil&&c.source!=nil&&c.source.matchesGraph(c.b.Graph,c.source.root)&&
  c.proof!=nil&&c.proof.Status=="local_callback_broad_ir_observed"&&c.proof.RootCallbackBroad!=nil&&
  c.p.Entry==0&&len(c.p.InitPackages)==0&&len(c.p.Functions)==2&&c.p.Functions[0]==c.root&&c.p.Functions[1]==c.child&&
  c.p.Compiler.heapProfileName==heapMode&&c.p.Compiler.heapClasses!=""&&c.p.StockProfile==nil&&c.stock!=nil&&reflect.DeepEqual(c.p.StockPaths,c.stock.paths)
}
func(c *typedIRFocusedBroadCallbackFragment) key(e irRustEmitter)typedIRFocusedBroadCallbackKey{
 return typedIRFocusedBroadCallbackKey{e.fn.Symbol,e.block,e.instructionIndex}
}
func(c *typedIRFocusedBroadCallbackFragment) closureTarget(e irRustEmitter,i IRInstr,f *IRFunction)(string,error){
 if !c.matches(e)||e.fn!=c.root||f!=c.child||i.Op!=IRMakeClosure{return "",fmt.Errorf("different exact private lexical callback target")}
 row,ok:=c.sites[c.key(e)]
 if !ok||row.kind!="closure"||c.seen[c.key(e)]||!reflect.DeepEqual(row.instruction,i){return "",fmt.Errorf("different exact private lexical callback formation")}
 return e.symbol(f.Symbol)+"::<Cut>",nil
}
func(c *typedIRFocusedBroadCallbackFragment) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 fail:=func()(string,bool,error){return "",true,fmt.Errorf("different exact private broad callback render site")}
 if !c.matches(e){return fail()}
 key:=c.key(e);site,ok:=c.sites[key]
 if !ok{
  switch i.Op{case IRMethodRef,IRCall,IRMakeClosure,IRIsNil,IRFuncRef,IRCallInterface:return fail()}
  if i.Op==IRLoad{for _,id:=range i.Places{pl:=e.fn.Places[id];if pl.Kind==IRPlaceSymbol&&pl.Symbol!=0&&(e.p.Symbols[pl.Symbol].External||e.p.Symbols[pl.Symbol].Global){return fail()}}}
  return "",false,nil
 }
 if c.seen[key]||!reflect.DeepEqual(i,site.instruction)||key.block==0||int(key.block)>=len(e.fn.Blocks)||
  key.index<0||key.index>=len(e.fn.Blocks[key.block].Instrs)||!reflect.DeepEqual(e.fn.Blocks[key.block].Instrs[key.index],site.instruction){return fail()}
 var out string;var handled bool;var err error
 switch site.kind{
 case "direct_cut","cut_call","cut_method":
  if site.cut==nil{return fail()}
  out,handled,err=typedIRRenderVerifiedCutBinding(e,i,*site.cut,site.kind=="cut_method")
 case "closure":out,handled,err=e.callableInstruction(i)
 case "nil_error":out,handled,err=e.interfaceNilInstruction(i)
 case "endian_receiver","endian_method":
  actual,problem:=typedIREndianPlanSite(e.p,c.b,e.fn,i)
  if problem!=nil{return "",true,problem}
  if actual==nil||site.endian==nil||site.kind=="endian_receiver"&&(actual.global==nil||actual.global.variable!=site.endian.variable)||
   site.kind=="endian_method"&&(actual.method==nil||actual.method.owner.variable!=site.endian.variable||actual.method.method!=site.stockFn){return fail()}
  out,handled,err=e.standardEndianInstructionWithBindings(i,c.b)
 case "endian_call":out,err=e.callableIndirect(i);handled=true
 case "slices":out,err=typedIRPrivateCallbackSlicesRender(e,c.b,i,site.stockFn,site.slices);handled=true
 default:return fail()
 }
 if err!=nil{return "",true,err};if !handled||out==""{return fail()};c.seen[key]=true
 return out,true,nil
}

func typedIRPrepareBroadCallbackRenderScope(c *typedIRFocusedBroadCallbackFragment,budget *typedIRArchiveFocusBudget)([]typedIRFocusedRootCutABI,error){
 fail:=func(reason string)([]typedIRFocusedRootCutABI,error){return nil,fmt.Errorf("unproved private broad callback render scope: %s",reason)}
 p,b,source:=c.p,c.b,c.source
 abi:=func(t types.Type)(typedIRFocusedMethodFragmentABI,error){return c.abi(t,budget)}
 frames:=map[IRSymbolID]*IRFunction{c.root.Symbol:c.root,c.child.Symbol:c.child}
 producers:=map[IRSymbolID]map[IRValueID]typedIRArchiveRootCutProducer{}
 for _,f:=range frames{
  points:=map[IRValueID]typedIRArchiveRootCutProducer{}
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{for _,id:=range op.Results{
   if _,ok:=points[id];ok{return fail("duplicate actual checked value producer")};points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}
  }}}
  producers[f.Symbol]=points
 }
 sourceCalls:=map[IRSpan]typedIRArchiveRootCallbackBroadCall{}
 for call,row:=range source.calls{sourceCalls[p.SpanNode(call)]=row}
 targets:=map[*types.Func]*typedIRArchiveFocusDecl{}
 for _,row:=range source.focus.CutDeclarations{
  d:=c.cutRefs[row.ID]
  if d==nil||d.row!=row||d.origin==nil||targets[d.origin]!=nil{return fail("different exact checked caller cut registry")}
  targets[d.origin]=d
 }
 if len(targets)!=len(source.focus.CutDeclarations){return fail("different finite actual direct cut declarations")}
 cuts:=map[*types.Func]*typedIRFocusedRootCutABI{}
 track:=func(f *IRFunction,block IRBlockID,index int,kind string,cut *typedIRFocusedRootCutABI,fn *types.Func,endian *typedIREndianOwner,scalar typedIRSlicesSortCall)bool{
  key:=typedIRFocusedBroadCallbackKey{f.Symbol,block,index}
  if _,exists:=c.sites[key];exists||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return false}
  c.sites[key]=typedIRFocusedBroadCallbackSite{instruction:typedIRRecoverCopiedInstruction(f.Blocks[block].Instrs[index]),kind:kind,cut:cut,stockFn:fn,endian:endian,slices:scalar}
  return true
 }
 var cutCounts=map[*types.Func]int{}
 physicalCalls:=0
 for _,site:=range c.proof.RootCallbackBroad.Sites{
  f:=frames[site.Frame];if f==nil||site.Block==0||int(site.Block)>=len(f.Blocks)||site.Index<0||site.Index>=len(f.Blocks[site.Block].Instrs){return fail("different actual original source site frame")}
  op:=f.Blocks[site.Block].Instrs[site.Index]
  row,ok:=sourceCalls[op.Span];if !ok||!reflect.DeepEqual(row.edge.Site,site.Source){return fail("different actual source/physical call")}
  if row.origin==nil{
   if row.edge.Site.Kind=="builtin"&&op.Op!=IRConst{
    if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=types.Universe.Lookup(row.edge.Site.Name){return fail("different actual canonical builtin object")}
   };continue
  }
  physicalCalls++
  points:=producers[f.Symbol]
  q:=&typedIRPrivateCallbackOperands{p:p,f:f,info:source.root.owner.Info,block:site.Block,points:points,literal:source.literal,
   closure:c.child.Closure,closureSymbol:c.child.Symbol}
  after:=-1
  if row.selection!=nil{
   method,ok:=points[site.MethodValue];receiver,rok:=points[site.ReceiverValue]
   if !ok||!rok||method.block!=site.Block||receiver.block!=site.Block||receiver.index>=method.index||method.index>=site.Index||
    !q.receiver(row.node,row,site.ReceiverValue,method.index){return fail("different original checked receiver sampling")}
   after=method.index
  }
  if !q.arguments(row.node,op,after,site.Index){return fail("different exact sampled original cut or stock operand order")}
  if row.stock{
   if row.origin.Pkg().Path()=="encoding/binary"{
    method,e:=typedIREndianMethodPlan(p,row.origin);if e!=nil||method==nil{return fail("different exact canonical endian method")}
    receiver,sample:=points[site.ReceiverValue],points[site.MethodValue]
    if !track(f,receiver.block,receiver.index,"endian_receiver",nil,row.origin,method.owner,typedIRSlicesSortCall{})||
     !track(f,sample.block,sample.index,"endian_method",nil,row.origin,method.owner,typedIRSlicesSortCall{})||
     !track(f,site.Block,site.Index,"endian_call",nil,row.origin,method.owner,typedIRSlicesSortCall{}){return fail("different exact endian site roster")}
   }else if row.origin.Pkg().Path()=="slices"{
    scalar,e:=typedIRPrivateCallbackSlicesPlan(p,b,f,op,row.origin)
    if e!=nil{return nil,e}
    if !track(f,site.Block,site.Index,"slices",nil,row.origin,nil,scalar){return fail("different exact scalar slices site roster")}
   }else{return fail("unregistered actual canonical stock operation")}
   continue
  }
  declaration:=targets[row.origin]
  if declaration==nil{return fail("different actual caller cut")}
  cut:=cuts[row.origin]
  if cut==nil{
   sig,ok:=row.origin.Type().(*types.Signature);if !ok{return fail("different checked cut signature")}
   item:=typedIRFocusedRootCutABI{Declaration:declaration.row,Instance:site.TargetInstance,Symbol:site.TargetSymbol,
    RustName:"cut_"+name(row.origin.Name())+"_"+externalSHA([]byte(declaration.row.ID))[:16],
    Params:[]typedIRFocusedMethodFragmentABI{},Results:[]typedIRFocusedMethodFragmentABI{},NeedsIndependentImplementation:true}
   if sig.Recv()!=nil{x,e:=abi(sig.Recv().Type());if e!=nil{return nil,e};item.Receiver=&x}
   for j:=0;j<sig.Params().Len();j++{x,e:=abi(sig.Params().At(j).Type());if e!=nil{return nil,e};item.Params=append(item.Params,x)}
   for j:=0;j<sig.Results().Len();j++{x,e:=abi(sig.Results().At(j).Type());if e!=nil{return nil,e};item.Results=append(item.Results,x)}
   cuts[row.origin]=&item;cut=&item
  }
  if cut.Instance!=site.TargetInstance||cut.Symbol!=site.TargetSymbol{return fail("different exact checked repeated cut binding")}
  if row.selection!=nil{
   at:=points[site.MethodValue]
   if !track(f,at.block,at.index,"cut_method",cut,nil,nil,typedIRSlicesSortCall{})||
    !track(f,site.Block,site.Index,"cut_call",cut,nil,nil,typedIRSlicesSortCall{}){return fail("different sampled caller-owned method roster")}
  }else if !track(f,site.Block,site.Index,"direct_cut",cut,nil,nil,typedIRSlicesSortCall{}){return fail("different direct caller-owned cut roster")}
  cutCounts[row.origin]++
 }
 if len(cuts)!=len(targets)||physicalCalls==0{return fail("complete exact caller-cut/stock roster")}
 // Both frames of the ordinary lowering contain a bounded, complete
 // callable census. Rejoin the unique construction and every actual
 // error nil source/destination; no generic interface operation grant.
 parents:=parentNodes(source.root.decl.Body)
 guardSites:=map[IRSpan]*ast.BinaryExpr{}
 ast.Inspect(source.root.decl.Body,func(n ast.Node)bool{
  if x,ok:=n.(*ast.BinaryExpr);ok&&(x.Op==token.EQL||x.Op==token.NEQ){
   a,aok:=ast.Unparen(x.X).(*ast.Ident);nilID,nok:=ast.Unparen(x.Y).(*ast.Ident)
   if aok&&nok&&source.root.owner.Info.Uses[nilID]==types.Universe.Lookup("nil")&&
    types.Identical(source.root.owner.Info.TypeOf(a),types.Universe.Lookup("error").Type()){guardSites[p.SpanNode(x)]=x}
  };return true
 })
 usedGuards:=map[IRSpan]bool{};ctors:=0
 for _,f:=range frames{for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  switch op.Op{
  case IRMakeClosure:
   if f!=c.root||op.Closure!=c.child.Closure||op.Symbol!=c.child.Symbol||op.Span!=p.SpanNode(source.literal)||ctors!=0||
    !track(f,block.ID,j,"closure",nil,nil,nil,typedIRSlicesSortCall{}){return fail("different exact lexical constructor")}
   ctors++
  case IRIsNil:
   sourceGuard:=guardSites[op.Span]
   if sourceGuard==nil||usedGuards[op.Span]||sourceGuard.Op!=op.Token||len(op.Inputs)!=1||len(op.Results)!=1{return fail("different exact checked canonical error guard")}
   guardIdent:=ast.Unparen(sourceGuard.X).(*ast.Ident);obj:=source.root.owner.Info.Uses[guardIdent]
   points:=producers[f.Symbol];load,ok:=points[op.Inputs[0]]
   if !ok||load.block!=block.ID||load.index>=j||load.op.Op!=IRLoad||len(load.op.Places)!=1||load.op.Span!=p.SpanNode(guardIdent){return fail("different actual original guard error sample")}
   pl:=f.Places[load.op.Places[0]]
   if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||p.Symbols[pl.Symbol].Object!=obj{return fail("different checked local error destination")}
   var assign *ast.AssignStmt
   for _,row:=range source.calls{
    a,aok:=parents[row.node].(*ast.AssignStmt);if !aok||a.Tok!=token.DEFINE{continue}
    for _,lhs:=range a.Lhs{if id,ok:=ast.Unparen(lhs).(*ast.Ident);ok&&source.root.owner.Info.Defs[id]==obj{
     if assign!=nil{return fail("duplicate original cut error declaration")};assign=a
    }}
   }
   if assign==nil||len(assign.Rhs)!=1{return fail("missing exact original checked cut error source")}
   call,ok:=ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
   row,known:=source.calls[call];if !ok||!known||row.origin==nil||row.stock{return fail("missing exact checked caller error cut")}
   matched:=false
   for _,site:=range c.proof.RootCallbackBroad.Sites{
    if site.Frame!=f.Symbol||site.Block!=block.ID||site.Index>=load.index||site.Source.Start!=p.SpanNode(call).Start||site.Source.End!=p.SpanNode(call).End{continue}
    for _,id:=range site.Results{if typedIRPrivateCheckedCutErrorSample(p,f,pl.Symbol,obj,assign,site.Block,site.Index,id,load.index){
      if matched{return fail("duplicate actual sampled caller-cut error")};matched=true
    }}
   }
   if !matched||!track(f,block.ID,j,"nil_error",nil,nil,nil,typedIRSlicesSortCall{}){return fail("different complete actual error destination chronology")}
   if !typedIRPrivateBroadErrorGuardControl(p,f,source.root.owner.Info,parents,sourceGuard,typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}){
    return fail("different actual checked error predicate successor and return control")
   }
   usedGuards[op.Span]=true
  case IRCall,IRMethodRef,IRFuncRef,IRCallInterface:
   if _,ok:=c.sites[typedIRFocusedBroadCallbackKey{f.Symbol,block.ID,j}];!ok{return fail("unregistered actual callable operation")}
  }
 }}}
 if ctors!=1||len(usedGuards)!=len(guardSites){return fail("complete exact lexical constructor/error source census")}
 out:=[]typedIRFocusedRootCutABI{}
 for fn,cut:=range cuts{cut.Calls=cutCounts[fn];out=append(out,*cut)}
 sort.Slice(out,func(i,j int)bool{return out[i].Declaration.ID<out[j].Declaration.ID})
 return out,nil
}

// The broad private profile admits only checked nominal records and
// concrete ordinary data types that its exact two frames actually own.
// A lexical TypeSpec is authenticated by its original checked definition;
// external named types must come from a selected checked source owner.
func(c *typedIRFocusedBroadCallbackFragment) dataTypes(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage)error{
 fail:=func()error{return fmt.Errorf("different complete checked broad callback type roster")}
 if l==nil||len(c.p.Types)>4097{return fail()}
 p:=c.p;source:=c.source
 localTypes:=map[*types.TypeName]bool{}
 ast.Inspect(source.root.decl.Body,func(n ast.Node)bool{
  if x,ok:=n.(*ast.TypeSpec);ok{if obj,ok:=source.root.owner.Info.Defs[x.Name].(*types.TypeName);ok{localTypes[obj]=true}}
  return true
 })
 standard:=[]types.Type{}
 for v:=range source.stockReceivers{standard=append(standard,v.Type(),v.Type().Underlying())}
 allowedSig:=[]types.Type{source.root.origin.Type(),source.signature}
 for _,row:=range source.calls{if row.signature!=nil{allowedSig=append(allowedSig,row.signature,row.origin.Type())}}
 canonicalError:=types.Universe.Lookup("error").Type()
 owners:=map[*types.Package]bool{}
 seen:=map[types.Type]uint8{};work:=0
 var visit func(types.Type,int)bool
 visit=func(t types.Type,depth int)bool{
  work++;if t==nil||depth>48||work>16384{return false}
  t=types.Unalias(t)
  if tuple,ok:=t.(*types.Tuple);ok&&tuple==nil{return true}
  if types.Identical(t,canonicalError)||types.Identical(t,canonicalError.Underlying()){return true}
  for _,s:=range standard{if types.Identical(s,t){return true}}
  if seen[t]!=0{return seen[t]==2};seen[t]=1
  switch x:=t.(type){
  case *types.Basic:
   if x.Info()&(types.IsBoolean|types.IsInteger|types.IsString)==0&&x.Kind()!=types.UntypedNil{return false}
  case *types.Named:
   obj:=x.Obj()
   if obj==nil||obj.Pkg()==nil||x.Origin()!=x||typedIRParamLen(x.TypeParams())!=0||(x.TypeArgs()!=nil&&x.TypeArgs().Len()!=0){return false}
   pkg:=obj.Pkg()
   if obj.Parent()!=pkg.Scope()||pkg.Scope().Lookup(obj.Name())!=obj{
    if pkg!=source.root.owner.Type||!localTypes[obj]{return false}
   }
   if !owners[pkg]{
    row:=entries[pkg.Path()]
    if row==nil||row.Package!=pkg.Path()||row.Status!="source_typechecked"{return false}
    actual,e:=l.check(pkg.Path());if e!=nil||actual!=pkg||!pkg.Complete(){return false};owners[pkg]=true
   }
   if !visit(x.Underlying(),depth+1){return false}
  case *types.Pointer:if !visit(x.Elem(),depth+1){return false}
  case *types.Array:if x.Len()<0||x.Len()>4096||!visit(x.Elem(),depth+1){return false}
  case *types.Slice:if !visit(x.Elem(),depth+1){return false}
  case *types.Struct:
   if x.NumFields()>128{return false}
   for j:=0;j<x.NumFields();j++{if x.Field(j).Embedded()||!visit(x.Field(j).Type(),depth+1){return false}}
  case *types.Tuple:
   if x.Len()>16{return false};for j:=0;j<x.Len();j++{if !visit(x.At(j).Type(),depth+1){return false}}
  case *types.Signature:
   found:=false;for _,sig:=range allowedSig{if types.Identical(sig,x){found=true}}
   if !found||x.Variadic()||typedIRParamLen(x.TypeParams())!=0||!visit(x.Params(),depth+1)||!visit(x.Results(),depth+1){return false}
  default:return false
  }
  seen[t]=2;return true
 }
 builtinOps:=map[string]IROp{"len":IRLen,"cap":IRCap,"make":IRMake,"append":IRAppend,"copy":IRCopy}
 for j:=1;j<len(p.Types);j++{
  row:=p.Types[j]
  if row.ID!=IRTypeID(j){return fail()}
  if row.Kind==IRTypeRangeState{
   if row.Go!=nil||row.RangeSource==0||int(row.RangeSource)>=len(p.Types)||row.RangeKey==0||int(row.RangeKey)>=len(p.Types)||row.RangeValue==0||int(row.RangeValue)>=len(p.Types){return fail()}
   actual:=p.Types[row.RangeSource].Go;if actual==nil{return fail()}
   sl,ok:=actual.Underlying().(*types.Slice)
   if !ok||!types.Identical(p.Types[row.RangeKey].Go,types.Typ[types.Int])||!types.Identical(p.Types[row.RangeValue].Go,sl.Elem())||
    !visit(actual,0){return fail()}
   continue
  }
  if row.Go==types.Typ[types.Invalid]{
   for _,f:=range []*IRFunction{c.root,c.child}{if _,e:=typedIRFocusedInvalidMetadataDemand(p,f,row.ID,builtinOps);e!=nil{return e}}
   continue
  }
  if row.Go==nil||!visit(row.Go,0){return fail()}
 }
 return nil
}
func(c *typedIRFocusedBroadCallbackFragment) abi(t types.Type,budget *typedIRArchiveFocusBudget)(typedIRFocusedMethodFragmentABI,error){
 e:=irRustEmitter{p:c.p,fn:c.root,focusedBroadCallback:c}
 for _,row:=range c.p.Types[1:]{if row.Go!=nil&&types.Identical(row.Go,t){
  goText,err:=budget.typeText(t);if err!=nil{return typedIRFocusedMethodFragmentABI{},err}
  rust,err:=e.rustType(row.ID)
  return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rust},err
 }}
 return typedIRFocusedMethodFragmentABI{},fmt.Errorf("missing actual original broad callback ABI type")
}
func typedIRObserveFocusedBroadCallbackFragment(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
 root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,cutRefs map[string]*typedIRArchiveFocusDecl,p *IRProgram,b *typedIRInstanceBindings,
 result typedIRBodyDiagnosticResult,source *typedIRArchiveFocusRootCallbackBroadPlan,proof *typedIRArchiveRootObservationIRReport,
 profile *typedIRStockProfile,mode string,budget *typedIRArchiveFocusBudget)(out *typedIRFocusedRootObservationFragmentObservation){
 fail:=func(reason string)*typedIRFocusedRootObservationFragmentObservation{return &typedIRFocusedRootObservationFragmentObservation{Status:"refused",Failure:reason}}
 defer func(){if recover()!=nil{out=fail("private broad callback renderer interrupted")}}()
 r,err:=typedIREmitFocusedBroadCallbackFragment(l,rows,entries,root,focus,cutRefs,p,b,result,source,proof,profile,mode,budget)
 if err!=nil{return fail(err.Error())}
 return &typedIRFocusedRootObservationFragmentObservation{Status:"fragment_rendered",BroadCallback:r}
}
func typedIREmitFocusedBroadCallbackFragment(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
 root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,cutRefs map[string]*typedIRArchiveFocusDecl,p *IRProgram,b *typedIRInstanceBindings,
 result typedIRBodyDiagnosticResult,source *typedIRArchiveFocusRootCallbackBroadPlan,proof *typedIRArchiveRootObservationIRReport,
 profile *typedIRStockProfile,mode string,budget *typedIRArchiveFocusBudget)(*typedIRFocusedBroadCallbackFragmentReceipt,error){
 fail:=func(reason string)(*typedIRFocusedBroadCallbackFragmentReceipt,error){return nil,fmt.Errorf("unproved private broad callback fragment: %s",reason)}
 if l==nil||p==nil||p.Compiler==nil||p.Compiler!=l.c||b==nil||b.Program!=p||root==nil||source==nil||source.root!=root||!source.matchesGraph(b.Graph,root)||
  proof==nil||proof.Status!="local_callback_broad_ir_observed"||proof.RootCallbackBroad==nil||proof.Fragment!=nil||
  proof.StartupExpanded||proof.EmissionAuthority||proof.ProviderAuthority||proof.CutImplementationAuthority||proof.ExecutionAuthority||
  focus==nil||!focus.RootObservationRequested||!focus.RootObservationFragmentRequested||profile==nil||mode!=heapMode||budget==nil||
  p.Entry!=0||len(p.TestRoots)!=0||len(p.InitPackages)!=0||len(p.Packages)!=2||len(p.Files)!=2||len(p.Functions)!=2||len(result.frames)!=2||
  p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||len(p.Packages[1].Globals)!=0||
  p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||p.StockProfile!=nil||len(p.StockPaths)!=0||p.IntBits!=64||
  p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline{return fail("different exact disposable source/IR/heap scope")}
 frame,child:=result.frames[0],result.frames[1]
 c:=&typedIRFocusedBroadCallbackFragment{p:p,b:b,root:frame,child:child,source:source,proof:proof,cutRefs:cutRefs,
  sites:map[typedIRFocusedBroadCallbackKey]typedIRFocusedBroadCallbackSite{},seen:map[typedIRFocusedBroadCallbackKey]bool{}}
 rejoin:=func()error{
  checked:=map[*ast.File]*typedIRArchiveFocusDecl{}
  files:=[]*typedIRArchiveFocusDecl{root}
  for _,d:=range cutRefs{files=append(files,d)}
  for _,d:=range files{
   if d==nil||d.file==nil{return fmt.Errorf("missing exact original cut source file")}
   if old,exists:=checked[d.file];exists{if old.fileSHA!=d.fileSHA||!bytes.Equal(old.raw.raw,d.raw.raw){return fmt.Errorf("different actual shared source digest")};continue}
   if e:=budget.spendHash(len(d.raw.raw));e!=nil{return e}
   if externalSHA(d.raw.raw)!=d.fileSHA{return fmt.Errorf("different exact original root or cut source")}
   checked[d.file]=d
  }
  if p.SourcePackage(frame.Package)!=root.owner||p.fileIDs[root.file]!=frame.File||p.Files[frame.File].AST!=root.file||
   !bytes.Equal(p.Files[frame.File].Source,root.raw.raw){return fmt.Errorf("different actual checked private root source file")}
  fresh,e:=typedIRArchiveRootCallbackBroadSource(l,rows,entries,root,focus,cutRefs,budget);if e!=nil{return e}
  if !reflect.DeepEqual(fresh,source){return fmt.Errorf("different exact checked broad source/cut identities")}
  for _,f:=range result.frames{if e=typedIRFocusedLocalExtent(f);e!=nil{return e};if e=verifyTypedIRFunction(p,f);e!=nil{return e}}
  r,e:=fresh.verifiedIR(p,b,result,budget);if e!=nil{return e}
  if !reflect.DeepEqual(r,proof){return fmt.Errorf("different exact locally verified broad two-frame graph")}
  return nil
 }
 if e:=rejoin();e!=nil{return nil,e}
 stock,e:=typedIRPrivateCallbackStockFor(l,rows,profile,source,budget);if e!=nil{return nil,e};c.stock=stock
 environment:=map[string]string{"GOVERSION":profile.GoVersion,"GOOS":profile.GoOS,"GOARCH":profile.GoArch,"GOAMD64":profile.GoAMD64,
  "GOEXPERIMENT":profile.GoExperiment,"GOFLAGS":profile.GoFlags,"GOROOT":profile.GoRoot}
 classes,heap,flag,goRoot,e:=verifiedHeapProfileFromEnvironment(mode,environment)
 if e!=nil{return nil,e}
 if classes==""||len(heap)==0||len(heap)>16<<10||flag!=heapBuildFlag||goRoot!=profile.GoRoot{return fail("different authenticated heap source")}
 p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName=classes,goRoot,mode
 originalStockPaths:=p.StockPaths;p.StockPaths=stock.paths
 defer func(){p.StockPaths=originalStockPaths;p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName="","",""}()
 if e=c.dataTypes(l,entries);e!=nil{return nil,e}
 cuts,e:=typedIRPrepareBroadCallbackRenderScope(c,budget);if e!=nil{return nil,e}
 emitter:=irRustEmitter{p:p,fn:frame,focusedBroadCallback:c}
 records,typesRust,e:=typedIRRenderFocusedNominalRecords(emitter,p,budget);if e!=nil{return nil,e}
 params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
 for _,id:=range frame.Params{x,e:=c.abi(p.Types[p.Symbols[id].Type].Go,budget);if e!=nil{return nil,e};params=append(params,x)}
 for _,id:=range frame.Results{x,e:=c.abi(p.Types[p.Symbols[id].Type].Go,budget);if e!=nil{return nil,e};results=append(results,x)}
 var trait strings.Builder
 trait.WriteString("pub trait RootCuts: 'static {\n")
 for _,cut:=range cuts{
  args:=[]string{};if cut.Receiver!=nil{args=append(args,"receiver: "+cut.Receiver.RustType)}
  for j,arg:=range cut.Params{args=append(args,fmt.Sprintf("arg%d: %s",j,arg.RustType))}
  returns:=[]string{};for _,r:=range cut.Results{returns=append(returns,r.RustType)}
  trait.WriteString("    fn "+cut.RustName+"("+strings.Join(args,", ")+") -> "+irResultType(returns)+";\n")
 }
 trait.WriteString("}\n")
 traitRust:=trait.String()
 typeCount:=len(p.Types);rootSymbol,childSymbol:=emitter.unqualified(frame.Symbol),emitter.unqualified(child.Symbol)
 rootRust,e:=emitter.function(frame);if e!=nil{return nil,e}
 childEmitter:=irRustEmitter{p:p,fn:child,focusedBroadCallback:c}
 childRust,e:=childEmitter.function(child);if e!=nil{return nil,e}
 if len(c.seen)!=len(c.sites)||len(p.Types)!=typeCount||len(rootRust)==0||len(childRust)==0||len(rootRust)+len(childRust)>256<<10||
  !strings.HasPrefix(rootRust,"pub fn "+rootSymbol+"<Cut: crate::go_root_observation_abi::RootCuts>(")||
  !strings.HasPrefix(childRust,"pub fn "+childSymbol+"<Cut: crate::go_root_observation_abi::RootCuts>("){return fail("different complete exact private two-frame renderer")}
 module:=emitter.packageName(frame.Package)
 code,e:=typedIRRustCodeOnly(rootRust+"\n"+childRust+"\n"+typesRust+"\n"+traitRust);if e!=nil{return nil,e}
 for _,cut:=range cuts{if strings.Count(code,"Cut::"+cut.RustName+"(")!=cut.Calls{return fail("different complete actual caller cut marker census")}}
 if strings.Count(code,"crate::"+module+"::"+childSymbol+"::<Cut>(")!=1{return fail("different exact lexical cut-aware callable target")}
 required:=map[string]bool{};primitive:=false
 for _,row:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(code,-1){
  switch row[1]{case "go_memory","go_memory_types","go_callable","go_interface","go_root_observation_abi",module:required[row[1]]=true
  case "typed_ir_runtime":primitive=true
  default:return fail("unexpected private renderer module "+row[1])
  }
 }
 for _,name:=range []string{"go_memory","go_memory_types","go_callable","go_interface","go_root_observation_abi",module}{if !required[name]{return fail("missing actual private runtime/callable module "+name)}}
 fmtRuntime,e:=typedIRFmtRuntimeAssets(l.c);if e!=nil{return nil,e}
 assets:=[]struct{path string;raw []byte}{{"go_memory.rs",[]byte(genericMemoryRuntime)},{"go_callable.rs",typedIRCallableRuntime()},
  {"go_interface.rs",typedIRInterfaceRuntime},{"go_interface_std.rs",typedIRInterfaceStdRuntime},{"go_fmt_scalar.rs",fmtRuntime}}
 if primitive{assets=append(assets,struct{path string;raw []byte}{"typed_ir_runtime.rs",[]byte(typedIRRustRuntime)})}
 runtime:=[]typedIRFocusedRootObservationRuntimeSource{}
 for _,asset:=range assets{h:=externalSHA(asset.raw);if e=budget.spendReceipt(1,asset.path,h,string(asset.raw));e!=nil{return nil,e}
  runtime=append(runtime,typedIRFocusedRootObservationRuntimeSource{Path:asset.path,SHA256:h,Source:string(asset.raw)})}
 again,heapAgain,flagAgain,rootAgain,e:=verifiedHeapProfileFromEnvironment(mode,environment)
 if e!=nil||again!=classes||!bytes.Equal(heapAgain,heap)||flagAgain!=flag||rootAgain!=goRoot{return fail("different final actual authenticated heap source")}
 if e=stock.recheck(budget);e!=nil{return nil,e}
 if e=rejoin();e!=nil{return nil,e}
 if e=budget.spendReceipt(0,rootRust,childRust,typesRust,traitRust,string(heap),module,rootSymbol,childSymbol);e!=nil{return nil,e}
 selected,compiled:=map[string][]string{},map[string][]string{}
 for _,spec:=range stock.specs{selected[spec.path]=append([]string(nil),stock.profile.packages[spec.path].GoFiles...);compiled[spec.path]=append([]string(nil),stock.profile.compiledGoFiles[spec.path]...)}
 return &typedIRFocusedBroadCallbackFragmentReceipt{Schema:"go2rust-focused-broad-callback-fragment/v1",Root:root.row,PackageModule:module,
  RootSymbol:rootSymbol,RootRust:rootRust,RootSHA256:externalSHA([]byte(rootRust)),ClosureSymbol:childSymbol,ClosureRust:childRust,ClosureSHA256:externalSHA([]byte(childRust)),
  TypesRust:typesRust,TypesSHA256:externalSHA([]byte(typesRust)),TraitRust:traitRust,TraitSHA256:externalSHA([]byte(traitRust)),Params:params,Results:results,
  Cuts:cuts,Callback:*proof.RootCallbackBroad,Records:records,HeapProfile:mode,HeapReceipt:string(heap),HeapSHA256:externalSHA(heap),
  StockSources:stock.sources,StockSelected:selected,StockCompiled:compiled,RuntimeSources:runtime},nil
}
