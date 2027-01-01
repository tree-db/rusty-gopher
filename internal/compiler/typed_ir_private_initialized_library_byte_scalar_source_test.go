package compiler

// Unhooked source/physical IR proof for a deliberately narrow, stock-free
// initialized byte-input library. This test-only predicate does not change
// ordinary library selection, rendering, runtime assets, or public ABI.
import (
 "bytes"
 "fmt"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

type rgLibraryByteFrameProof struct {
 frame *IRFunction
 byteFormal int
 scalarSlots, boolSlots, indexReads, calls int
}
type rgLibraryByteProof struct {
 program *IRProgram
 library *typedIRInitializedLibraryPlan
 frames map[*IRFunction]rgLibraryByteFrameProof
}

func rgLibraryByteProofNeed(ok bool, why string) {
 if !ok { panic(why) }
}
func rgLibraryByteBasic(t types.Type, untyped bool) bool {
 b,ok:=t.(*types.Basic)
 return ok&&b.Kind()!=types.Uintptr&&b.Info()&(types.IsInteger|types.IsBoolean)!=0&&(untyped||b.Info()&types.IsUntyped==0)
}
func rgLibraryByteSlice(t types.Type) bool {
 b,ok:=t.(*types.Slice)
 return ok&&types.Identical(b.Elem(),types.Typ[types.Byte])
}
func rgLibraryByteType(p *IRProgram,id IRTypeID) types.Type {
 rgLibraryByteProofNeed(id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id,"missing actual physical type")
 return p.Types[id].Go
}
func rgLibraryByteSymbol(p *IRProgram,id IRSymbolID) IRSymbol {
 rgLibraryByteProofNeed(id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].ID==id,"missing actual symbol")
 return p.Symbols[id]
}
func rgLibraryByteValue(f *IRFunction,id IRValueID) IRValue {
 rgLibraryByteProofNeed(id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id,"missing actual value")
 return f.Values[id]
}
func rgLibraryBytePlace(f *IRFunction,id IRPlaceID) IRPlace {
 rgLibraryByteProofNeed(id!=0&&int(id)<len(f.Places)&&f.Places[id].ID==id,"missing actual place")
 return f.Places[id]
}

func rgLibraryByteSourceScope(p *IRProgram, library *typedIRInitializedLibraryPlan) (*Package,*typedIRInterfacePlanner,*typedIRInstanceBindings) {
 rgLibraryByteProofNeed(p!=nil&&p.Compiler!=nil&&library!=nil&&library.program==p&&library.resource==nil&&
  library.initializedErrors==nil&&library.errorIsCalls==0&&library.errorTupleScope==nil&&
  len(library.names)==0&&len(library.snapshotNames)==0&&len(library.errorTupleNames)==0&&len(library.inputNames)==1&&len(library.roots)==1,
  "not one actual explicit copy-in scalar session root")
 q,b:=library.planner,library.bindings
 rgLibraryByteProofNeed(q!=nil&&q.program==p&&!q.inventoryPending&&b!=nil&&b.Program==p&&q.familyBindings==b&&
  b.Graph!=nil&&q.stock!=nil&&q.stock.bindings==b&&q.stock.matches(p,q)&&len(q.stock.initializationActions())==0,
  "different finalized library graph/stock")
 rgLibraryByteProofNeed(p.Entry==0&&p.IntBits==64&&p.GoSizes!=nil&&p.GoSizes.Sizeof(types.Typ[types.Int])==8&&
  p.StockProfile!=nil&&p.StockProfile.GoVersion=="go1.26.3"&&p.StockProfile.GoOS=="linux"&&p.StockProfile.GoArch=="amd64"&&
  p.StockProfile.GoAMD64=="v1"&&p.StockProfile.GoExperiment==""&&(p.StockProfile.GoFlags==""||p.StockProfile.GoFlags=="-tags=purego")&&
  p.TestingPackage==nil&&p.TestingType==nil&&len(p.TestRoots)==0&&p.TestingGoVersion==""&&p.TestingGoRoot==""&&len(p.TestingProfile)==0&&
  !p.exampleSourceProofMode&&p.exampleSourceRoot==nil&&p.exampleCapture==nil&&p.archiveSource==nil&&p.pureSDKDiagnostic==nil&&
  p.readableModulePlan==nil&&!p.constantEarlyReturnExplicitAppend&&p.privateBoundedValueAppend==nil&&p.privateBoundedValueAppendPhases==nil&&
  p.manualPlan==nil&&p.localSourceDisposition==nil&&p.selectedSourceDispositions==nil&&p.selectedSourceModules==nil&&
  p.selectedSourceUse==nil&&p.privateInitializerPartition==nil&&p.selectedSubsetUse==nil&&p.selectedSubsetEndian==nil&&
  p.boundedSpreadAppend==nil&&p.manualResourcePlan==nil&&p.manualOrdinaryResources==nil&&p.ownedV7==nil&&
  p.archiveDisposableTerminal==nil&&p.archiveStartupPreview==nil&&p.manualLocalResourceSource==nil&&p.manualLocalResourcePlan==nil&&
  p.manualManifestPath==""&&len(p.manualBodies)==0&&len(p.manualInitializers)==0&&len(p.manualInitializerOwners)==0&&p.manualUnsafeRegions==nil&&
  p.externalPlan==nil&&p.externalValueStartup==nil&&p.externalValueEmission==nil&&p.externalManualProvider==nil&&len(p.externalManualEmissions)==0&&
  p.dependencyCapsuleInput==nil&&p.dependencyCapsuleProgram==nil&&p.capsuleProgress==nil&&
  !p.Compiler.typedIRReadableLocals&&!p.Compiler.typedIRReadableModules&&p.Compiler.heapProfileName==""&&p.Compiler.heapClasses==""&&
  len(p.Compiler.files)==0,"different ordinary private library source/profile")
 g:=b.Graph
 rgLibraryByteProofNeed(g.constantEarlyReturnProgram==p&&g.constantEarlyReturnOrdinaryGraph()&&g.expanded==len(g.instances)&&
  len(g.instances)>0&&len(g.instances)==len(p.Functions),"different ordinary complete graph marker")
 for i,inst:=range g.instances {
  rgLibraryByteProofNeed(inst!=nil&&inst.ID==IRInstanceID(i+1)&&inst.constantEarlyReturn==nil&&!inst.External&&!inst.InitOwner&&
   inst.Manual==nil&&inst.LocalResource==nil&&len(inst.Args)==0,"different actual ordinary unreduced concrete instance")
 }
 // This first profile is even narrower than the ordinary initialized library:
 // one actual local package, every checked file/declaration in the concrete graph,
 // no lexical imports, globals or initializer effects. No dormant declaration grant.
 rgLibraryByteProofNeed(len(p.Packages)==2&&len(p.InitPackages)==1&&p.InitPackages[0]==1,"not exactly one selected source package")
 pkg:=p.Packages[1];owner:=pkg.Source
 rgLibraryByteProofNeed(pkg.ID==1&&owner!=nil&&owner==library.owner&&owner.Type!=nil&&owner.Info!=nil&&owner.Module!=nil&&owner.Module.Main&&
  p.packageIDs[owner.Type]==1&&pkg.Path==owner.Type.Path()&&len(owner.Type.Imports())==0&&len(owner.Info.InitOrder)==0&&
  len(pkg.Globals)==0&&len(pkg.InitOrder)==0&&len(pkg.InitFuncs)==0&&pkg.InitFunction==0&&
  len(pkg.Files)>0&&len(pkg.Files)==len(owner.Files)&&len(pkg.Files)==len(p.Files)-1,"different actual stock-free source owner")
 seenFiles:=map[IRFileID]bool{};actualAST:=map[*ast.File]bool{}
 for _,f:=range owner.Files {rgLibraryByteProofNeed(f!=nil&&!actualAST[f],"duplicate checked file");actualAST[f]=true}
 for _,id:=range pkg.Files {
  rgLibraryByteProofNeed(id!=0&&int(id)<len(p.Files)&&!seenFiles[id],"invalid checked source file roster")
  f:=p.Files[id]
  rgLibraryByteProofNeed(f.ID==id&&f.Package==1&&f.AST!=nil&&actualAST[f.AST]&&p.fileIDs[f.AST]==id&&len(f.AST.Imports)==0&&
   f.Physical!=""&&filepath.IsAbs(f.Physical)&&filepath.Clean(f.Physical)==f.Physical&&len(f.Source)>0&&len(f.Source)<=4<<20,"different checked physical file")
  real,e:=filepath.EvalSymlinks(f.Physical);info,z:=os.Lstat(f.Physical);raw,x:=os.ReadFile(f.Physical)
  rgLibraryByteProofNeed(e==nil&&real==f.Physical&&z==nil&&info.Mode().IsRegular()&&x==nil&&bytes.Equal(raw,f.Source),"different original byte source")
  delete(actualAST,f.AST);seenFiles[id]=true
 }
 rgLibraryByteProofNeed(len(actualAST)==0&&len(seenFiles)==len(p.Files)-1&&p.checkSourceSnapshot()==nil&&verifyTypedIR(p)==nil&&
  library.recheck(p,q)==nil,"different actual unchanged source/library proof")
 row:=library.roots[0]
 rgLibraryByteProofNeed(row.ByteInputCopy&&!row.ByteSnapshot&&!row.ByteErrorTuple&&len(row.byteInputParameters)==1&&row.origin!=nil&&
  row.frame!=nil&&p.Function(row.Symbol)==row.frame&&row.frame.Instance==row.Instance&&row.frame.Decl!=nil&&
  row.Source==p.SpanNode(row.frame.Decl)&&row.origin==rgLibraryByteSymbol(p,row.Symbol).Object,"different actual copy-in root")
 return owner,q,b
}

func rgLibraryByteCheckedProof(p *IRProgram, library *typedIRInitializedLibraryPlan) (out *rgLibraryByteProof, err error) {
 defer func(){if r:=recover();r!=nil{out=nil;err=fmt.Errorf("unhooked initialized byte proof: %v",r)}}()
 owner,q,b:=rgLibraryByteSourceScope(p,library)
 out=&rgLibraryByteProof{program:p,library:library,frames:map[*IRFunction]rgLibraryByteFrameProof{}}
 byObj:=map[*types.Func]*IRFunction{};byDecl:=map[*ast.FuncDecl]*IRFunction{}
 formal:=map[*IRFunction]IRSymbolID{}
 // Rejoin exact source, concrete instances and checked signatures before
 // accepting any call or descriptor sample.
 for _,f:=range p.Functions{
  rgLibraryByteProofNeed(f!=nil&&f.Symbol!=0&&p.Function(f.Symbol)==f&&f.Instance!=0&&f.Package==1&&f.File!=0&&int(f.File)<len(p.Files)&&
   f.Decl!=nil&&f.Decl.Name!=nil&&f.Decl.Recv==nil&&f.Body!=nil&&f.Body==f.Decl.Body&&f.Receiver==0&&f.Closure==0&&
   !f.InitOwner&&f.ManualAdapter==0&&f.localResource==nil&&f.RangeDeferOwner==0&&len(f.Captures)==0&&len(f.CapturedCells)==0,
   "different actual ordinary library frame")
  obj,_:=owner.Info.Defs[f.Decl.Name].(*types.Func);inst:=b.Graph.Instance(f.Instance);file:=p.Files[f.File]
  rgLibraryByteProofNeed(obj!=nil&&obj.Origin()==obj&&obj.Pkg()==owner.Type&&owner.Type.Scope().Lookup(obj.Name())==obj&&
   inst!=nil&&inst.ID==f.Instance&&inst.Origin==obj&&inst.Decl==f.Decl&&inst.Package==owner&&inst.Signature!=nil&&
   b.functions[f.Instance]==f.Symbol&&rgLibraryByteSymbol(p,f.Symbol).Object==obj&&
   types.Identical(obj.Type(),rgLibraryByteType(p,f.Signature))&&types.Identical(inst.Signature,obj.Type())&&
   file.Package==1&&file.AST!=nil&&byObj[obj]==nil&&byDecl[f.Decl]==nil,"different checked concrete source identity")
  sig,ok:=obj.Type().(*types.Signature)
  rgLibraryByteProofNeed(ok&&sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
   sig.Params().Len()==len(f.Params)&&sig.Results().Len()==1&&len(f.Results)==1&&sig.Results().At(0).Name()==""&&rgLibraryByteBasic(sig.Results().At(0).Type(),false),
   "not ordinary scalar-result frame")
  ordinal:=-1
  for j,id:=range f.Params{
   sym:=rgLibraryByteSymbol(p,id);v:=sig.Params().At(j)
   rgLibraryByteProofNeed(sym.Object==v&&b.locals[f.Instance][v]==id&&sym.Kind==IRSymbolVar&&!sym.Global&&!sym.External&&
    sym.Package==1&&types.Identical(rgLibraryByteType(p,sym.Type),v.Type()),"different actual formal slot")
   if rgLibraryByteSlice(v.Type()){
    rgLibraryByteProofNeed(ordinal<0,"multiple byte formals");ordinal=j;formal[f]=id
   }else{rgLibraryByteProofNeed(rgLibraryByteBasic(v.Type(),false),"nonprimitive formal")}
  }
  rgLibraryByteProofNeed(ordinal>=0,"no byte input formal")
  result:=rgLibraryByteSymbol(p,f.Results[0]);rgLibraryByteProofNeed(types.Identical(rgLibraryByteType(p,result.Type),sig.Results().At(0).Type()),"different scalar result")
  byObj[obj]=f;byDecl[f.Decl]=f;out.frames[f]=rgLibraryByteFrameProof{frame:f,byteFormal:ordinal}
 }
 root:=library.roots[0]
 rgLibraryByteProofNeed(root.frame==byObj[root.origin]&&out.frames[root.frame].byteFormal==root.byteInputParameters[0],"different public byte formal ordinal")
 seenDecl:=map[*ast.FuncDecl]bool{}
 for _,id:=range p.Packages[1].Files{
  for _,decl:=range p.Files[id].AST.Decls{
   d,ok:=decl.(*ast.FuncDecl)
   rgLibraryByteProofNeed(ok&&d!=nil&&byDecl[d]!=nil&&!seenDecl[d]&&byDecl[d].File==id,"unselected or nonfunction source declaration")
   seenDecl[d]=true
  }
 }
 rgLibraryByteProofNeed(len(seenDecl)==len(p.Functions),"incomplete selected source declaration roster")
 boolProof:=prepareTypedIRSharedBoolTemps(p,q)
 sealedBool:=map[*IRFunction]map[IRSymbolID]IRSymbol{}
 for f,slots:=range boolProof.slots{
  rgLibraryByteProofNeed(byDecl[f.Decl]==f,"different checked bool temporary owner")
  for id:=range slots{
   sym:=rgLibraryByteSymbol(p,id)
   rgLibraryByteProofNeed(sym.Object==nil&&sym.Kind==IRSymbolVar&&!sym.Global&&!sym.External&&sym.Package==1&&
    types.Identical(rgLibraryByteType(p,sym.Type),types.Typ[types.UntypedBool]),"different checked anonymous bool cell")
   if sealedBool[f]==nil{sealedBool[f]=map[IRSymbolID]IRSymbol{}}
   sealedBool[f][id]=sym
  }
 }
 privateBool:=&typedIRPlainScalarBoolTemps{program:p,planner:q,proof:boolProof,symbols:sealedBool}
 callEdges:=map[*IRFunction]map[*IRFunction]bool{}
 for _,f:=range p.Functions{
  result:=out.frames[f];sliceSlot:=formal[f]
  actualSource:=map[IRSpan][]ast.Node{};callSites:=map[IRSpan]*ast.CallExpr{};directIDs:=map[*ast.Ident]bool{}
  ast.Inspect(f.Decl,func(n ast.Node)bool{
   if n==nil{return true}
   sp:=p.Span(f.File,n)
   rgLibraryByteProofNeed(sp.File==f.File&&sp.Start>=0&&sp.End>sp.Start&&sp.End<=len(p.Files[f.File].Source),"different checked source span")
   actualSource[sp]=append(actualSource[sp],n)
   if call,ok:=n.(*ast.CallExpr);ok{
    id,isID:=ast.Unparen(call.Fun).(*ast.Ident)
    if isID{
     if obj,yes:=owner.Info.Uses[id].(*types.Func);yes{
      rgLibraryByteProofNeed(byObj[obj]!=nil&&!call.Ellipsis.IsValid()&&callSites[sp]==nil,"different actual checked direct call")
      directIDs[id]=true;callSites[sp]=call
     }
    }
   }
   switch n.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt:panic("unsupported source effect")}
   return true
  })
  ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
   if id,ok:=n.(*ast.Ident);ok{
    if _,yes:=owner.Info.Uses[id].(*types.Func);yes{rgLibraryByteProofNeed(directIDs[id],"noncall source function ingress")}
   }
   return true
  })
  sourceNode:=func(sp IRSpan,pred func(ast.Node)bool)bool{
   for _,n:=range actualSource[sp]{if pred(n){return true}}
   return false
  }
  slots:=map[IRSymbolID]bool{}
  for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{
   for _,id:=range group{
    sym:=rgLibraryByteSymbol(p,id)
    rgLibraryByteProofNeed(!slots[id]&&sym.Kind==IRSymbolVar&&!sym.External&&!sym.Global&&sym.Package==1,"different private symbol storage")
    slots[id]=true
    typ:=rgLibraryByteType(p,sym.Type)
    if id==sliceSlot{rgLibraryByteProofNeed(rgLibraryByteSlice(typ),"different exact slice formal")} else if sym.Object==nil{rgLibraryByteProofNeed(sealedBool[f][id]==sym&&rgLibraryByteBasic(typ,true),"unproved internal temporary")} else{
     v,ok:=sym.Object.(*types.Var)
     rgLibraryByteProofNeed(ok&&v.Pkg()==owner.Type&&b.locals[f.Instance][v]==id&&rgLibraryByteBasic(typ,false),"different checked scalar slot")
    }
   }
  }
  sliceValues:=map[IRValueID]bool{};defined:=map[IRValueID]bool{};sliceUses:=map[IRValueID]int{}
  for j,v:=range f.Values[1:]{
   rgLibraryByteProofNeed(v.ID==IRValueID(j+1),"different physical value roster")
   typ:=rgLibraryByteType(p,v.Type)
   if rgLibraryByteSlice(typ){sliceValues[v.ID]=true}else{rgLibraryByteProofNeed(rgLibraryByteBasic(typ,true),"different scalar-only physical value")}
  }
  placeSources:=map[IRPlaceID]*ast.IndexExpr{}
  for j,pl:=range f.Places[1:]{
   rgLibraryByteProofNeed(pl.ID==IRPlaceID(j+1)&&pl.Parent==0&&len(pl.Field)==0,"different unprojected physical place")
   switch pl.Kind{
   case IRPlaceSymbol:
    rgLibraryByteProofNeed(slots[pl.Symbol]&&pl.Base==0&&pl.Index==0&&pl.Type==rgLibraryByteSymbol(p,pl.Symbol).Type,"different local symbol place")
   case IRPlaceIndex:
    rgLibraryByteProofNeed(pl.Symbol==0&&sliceValues[pl.Base]&&pl.Index!=0&&!sliceValues[pl.Index]&&
     types.Identical(rgLibraryByteType(p,pl.Type),types.Typ[types.Byte]),"different checked byte place")
    var exact *ast.IndexExpr
    for _,n:=range actualSource[pl.Span]{
     x,ok:=n.(*ast.IndexExpr);if !ok{continue}
     id,ok:=ast.Unparen(x.X).(*ast.Ident)
     if ok&&owner.Info.Uses[id]==rgLibraryByteSymbol(p,sliceSlot).Object&&
      p.Span(f.File,ast.Unparen(x.X))==rgLibraryByteValue(f,pl.Base).Span&&p.Span(f.File,ast.Unparen(x.Index))==rgLibraryByteValue(f,pl.Index).Span{
      exact=x;break
     }
    }
    rgLibraryByteProofNeed(exact!=nil,"different physical source byte index/base")
    placeSources[pl.ID]=exact;sliceUses[pl.Base]++
   default:panic("unsupported addressable physical place")
   }
  }
  usedPlaces:=map[IRPlaceID]int{};seenCalls:=map[IRSpan]bool{}
  for j,block:=range f.Blocks[1:]{
   rgLibraryByteProofNeed(block.ID==IRBlockID(j+1)&&!block.Term.UseResultSlots,"different physical CFG block")
   switch block.Term.Kind{case IRJump,IRBranch,IRReturn,IRUnreachable:default:panic("unsupported terminal")}
   for _,id:=range block.Term.Inputs{rgLibraryByteProofNeed(!sliceValues[id]&&rgLibraryByteValue(f,id).ID==id,"slice terminal escape")}
   for _,r:=range block.Instrs{
    rgLibraryByteProofNeed(r.Callee==0&&r.Closure==0&&r.Receiver==IRReceiverNone&&r.DeclaringReceiver==0&&len(r.FieldPath)==0&&
     !r.Spread&&!r.Ellipsis&&r.BoundMask==0&&len(r.CompositeKeys)==0&&len(r.SelectCases)==0&&!r.SelectDefault&&r.Index==0,"unsupported hidden physical operand")
    if r.Op!=IRCall{rgLibraryByteProofNeed(r.Instance==0,"unexpected hidden concrete instance")}
    if r.Op!=IRCall&&r.Op!=IRLen&&r.Op!=IRDeclare{rgLibraryByteProofNeed(r.Symbol==0,"unexpected hidden symbol")}
    for _,id:=range r.Results{
     rgLibraryByteProofNeed(!defined[id]&&rgLibraryByteValue(f,id).ID==id,"duplicate result producer")
     defined[id]=true
     if sliceValues[id]{
      rgLibraryByteProofNeed(r.Op==IRLoad&&len(r.Places)==1&&len(r.Results)==1&&len(r.Inputs)==0,"unsupported byte descriptor production")
      pl:=rgLibraryBytePlace(f,r.Places[0])
      rgLibraryByteProofNeed(pl.Kind==IRPlaceSymbol&&pl.Symbol==sliceSlot&&sourceNode(r.Span,func(n ast.Node)bool{
       id,ok:=n.(*ast.Ident);return ok&&owner.Info.Uses[id]==rgLibraryByteSymbol(p,sliceSlot).Object
      }),"different byte descriptor source sample")
     }
    }
    for _,id:=range r.Inputs{
     rgLibraryByteProofNeed(rgLibraryByteValue(f,id).ID==id,"different input value")
     if sliceValues[id]{
      rgLibraryByteProofNeed(r.Op==IRLen||r.Op==IRCall,"unsupported descriptor consumer");sliceUses[id]++
     }
    }
    for _,id:=range r.Places{rgLibraryBytePlace(f,id);usedPlaces[id]++}
    switch r.Op {
    case IRDeclare:
     rgLibraryByteProofNeed(slots[r.Symbol]&&r.Symbol!=sliceSlot&&len(r.Places)+len(r.Inputs)+len(r.Results)==0,"different local scalar declaration")
    case IRLoad:
     rgLibraryByteProofNeed(len(r.Places)==1&&len(r.Inputs)==0&&len(r.Results)==1,"different value load")
     pl:=rgLibraryBytePlace(f,r.Places[0])
     if pl.Kind==IRPlaceIndex{
      rgLibraryByteProofNeed(placeSources[pl.ID]!=nil&&r.Span==pl.Span&&r.Type==pl.Type&&rgLibraryByteValue(f,r.Results[0]).Type==pl.Type,"different immediate checked byte read")
      result.indexReads++
     }
    case IRStore:
     rgLibraryByteProofNeed(len(r.Places)==1&&len(r.Inputs)==1&&len(r.Results)==0&&rgLibraryBytePlace(f,r.Places[0]).Kind==IRPlaceSymbol&&
      rgLibraryBytePlace(f,r.Places[0]).Symbol!=sliceSlot&&!sliceValues[r.Inputs[0]],"mutation or descriptor assignment")
    case IRLen:
     rgLibraryByteProofNeed(len(r.Inputs)==1&&sliceValues[r.Inputs[0]]&&len(r.Results)==1&&len(r.Places)==0&&r.Symbol!=0&&
      rgLibraryByteSymbol(p,r.Symbol).Object==types.Universe.Lookup("len"),"different actual byte length")
     rgLibraryByteProofNeed(sourceNode(r.Span,func(n ast.Node)bool{
      c,ok:=n.(*ast.CallExpr);if !ok||len(c.Args)!=1{return false};id,ok:=ast.Unparen(c.Fun).(*ast.Ident)
      return ok&&owner.Info.Uses[id]==types.Universe.Lookup("len")&&p.Span(f.File,ast.Unparen(c.Args[0]))==rgLibraryByteValue(f,r.Inputs[0]).Span
     }),"different checked len operand")
    case IRCall:
     c:=callSites[r.Span]
     rgLibraryByteProofNeed(c!=nil&&!seenCalls[r.Span]&&r.Symbol!=0&&r.Instance!=0&&len(r.Places)==0,"different physical local call")
     id,_:=ast.Unparen(c.Fun).(*ast.Ident);obj,_:=owner.Info.Uses[id].(*types.Func);target:=byObj[obj]
     rgLibraryByteProofNeed(target!=nil&&r.Symbol==target.Symbol&&r.Instance==target.Instance&&r.Type==target.Signature&&
      len(r.Inputs)==len(c.Args)&&len(r.Inputs)==len(target.Params)&&len(r.Results)==1&&
      rgLibraryByteValue(f,r.Results[0]).Type==rgLibraryByteSymbol(p,target.Results[0]).Type,"different actual direct call signature")
     ref,ok:=b.Graph.Resolve(f.Instance,c.Fun)
     rgLibraryByteProofNeed(ok&&ref.Kind==typedIRDirectFunction&&ref.Origin==obj&&ref.Instance==target.Instance&&ref.Signature!=nil&&
      types.Identical(ref.Signature,rgLibraryByteType(p,target.Signature)),"different actual graph call edge")
     for ordinal,value:=range r.Inputs{
      rgLibraryByteProofNeed(rgLibraryByteValue(f,value).Type==rgLibraryByteSymbol(p,target.Params[ordinal]).Type&&
       rgLibraryByteValue(f,value).Span==p.Span(f.File,ast.Unparen(c.Args[ordinal]))&&
       sliceValues[value]==(ordinal==out.frames[target].byteFormal),"different checked call operand ordinal")
     }
     seenCalls[r.Span]=true;result.calls++
     if callEdges[f]==nil{callEdges[f]=map[*IRFunction]bool{}}
     callEdges[f][target]=true
    case IRConst,IRZero,IRUnary,IRBinary,IRConvert:
     rgLibraryByteProofNeed(len(r.Places)==0,"unexpected scalar operation place")
    default:panic(fmt.Sprintf("unsupported actual operation %d",r.Op))
    }
   }
  }
  rgLibraryByteProofNeed(len(seenCalls)==len(callSites),"missing selected source call")
  for id:=range placeSources{rgLibraryByteProofNeed(usedPlaces[id]==1,"different actual sole immediate byte read")}
  for id:=range sliceValues{rgLibraryByteProofNeed(defined[id]&&sliceUses[id]>0,"unjoined whole descriptor value census")}
  // Reuse the existing per-frame stack proof only in this unhooked
  // private test. No production emitter is constructed or authorized here.
  e:=irRustEmitter{p:p,interfaces:q,fn:f,plainScalarEnabled:true,plainScalarBoolTemps:privateBool}
  scalar:=prepareTypedIRPlainScalarSlots(e)
  rgLibraryByteProofNeed(scalar!=nil&&!scalar.owns(p,f,sliceSlot),"missing actual ordinary scalar ownership proof")
  for id:=range scalar.slots{if sealedBool[f]!=nil&&sealedBool[f][id].ID==id{result.boolSlots++};result.scalarSlots++}
  out.frames[f]=result
 }
 // Complete direct-effect ingress from the sole explicit selected root:
 // a cycle or any orphan concrete body is outside this initial theorem.
 visited,active:=map[*IRFunction]bool{},map[*IRFunction]bool{}
 var visit func(*IRFunction)
 visit=func(f *IRFunction){
  rgLibraryByteProofNeed(f!=nil&&!active[f]&&out.frames[f].frame==f,"cyclic or foreign concrete library call")
  if visited[f]{return};active[f]=true
  for next:=range callEdges[f]{visit(next)}
  delete(active,f);visited[f]=true
 }
 visit(root.frame)
 rgLibraryByteProofNeed(len(visited)==len(out.frames),"unjoined concrete call graph ingress")
 rgLibraryByteProofNeed(p.checkSourceSnapshot()==nil&&verifyTypedIR(p)==nil&&len(p.Compiler.files)==0,"changed actual unhooked library graph/source")
 return out,nil
}

func rgLibraryByteFixture(t *testing.T,source string, roots []string) (*IRProgram,*typedIRInitializedLibraryPlan) {
 t.Helper()
 root:=t.TempDir()
 if e:=os.Mkdir(filepath.Join(root,"lib"),0700);e!=nil{t.Fatal(e)}
 for path,text:=range map[string]string{"go.mod":"module example.invalid/librarybyteproof\n\ngo 1.26\n","lib/lib.go":source}{
  if e:=os.WriteFile(filepath.Join(root,filepath.FromSlash(path)),[]byte(text),0600);e!=nil{t.Fatal(e)}
 }
 p,e:=loadTypedIR(root,"./lib","omit");if e!=nil||p==nil{t.Fatal("actual checked selected library",e)}
 l,e:=prepareTypedIRInitializedLibrary(p,nil,nil,roots);if e!=nil||l==nil{t.Fatal("actual ordinary initialized library selection",e)}
 return p,l
}
const rgLibraryByteA=`package lib
func CountAbove(b []byte,floor int) int {
 total:=0
 for i:=0;i<len(b);i++ {
  c:=b[i]
  if int(c)>=floor && c!=255 {total++}
 }
 return total
}
`
const rgLibraryByteB=`//go:build purego

package lib
func SeekBack(min int,payload []byte) int {
 if min<0 {min=0}
 return inspect(payload,min)
}
func inspect(data []byte,min int) int {
 for i:=len(data)-1;i>=min;i-- {
  c:=data[i]
  if c==0 || c>=240 {return i}
 }
 return len(data)
}
`

func TestTypedIRPrivateInitializedLibraryByteScalarSourceProof(t *testing.T){
 for _,c:=range []struct{name,flags,source,export string;frames,ordinal,calls int}{
  {"forward","",""+rgLibraryByteA,"CountAbove",1,0,0},
  {"reverse-forwarded","-tags=purego",rgLibraryByteB,"SeekBack",2,1,1},
 }{
  t.Run(c.name,func(t *testing.T){
   t.Setenv("GOFLAGS",c.flags)
   p,l:=rgLibraryByteFixture(t,c.source,[]string{c.export})
   x,e:=rgLibraryByteCheckedProof(p,l);if e!=nil||x==nil||len(x.frames)!=c.frames||x.frames[l.roots[0].frame].byteFormal!=c.ordinal{t.Fatal("actual unhooked library proof",e)}
   reads,calls,scalars,booleans:=0,0,0,0
   for _,f:=range x.frames{reads+=f.indexReads;calls+=f.calls;scalars+=f.scalarSlots;booleans+=f.boolSlots}
   if reads!=1||calls!=c.calls||scalars<3||booleans!=1{t.Fatal("actual source-distinct storage/read census",reads,calls,scalars,booleans)}
   if len(p.Compiler.files)!=0{t.Fatal("unhooked source proof emitted a file")}
   // Existing actual ordinary library rendering remains entirely unhooked.
   if e=emitTypedIRInitializedLibrary(p,l.planner,l);e!=nil{t.Fatal("existing actual library emission",e)}
   if string(p.Compiler.files["src/go_memory.rs"])!=genericMemoryRuntime||
    !strings.Contains(string(p.Compiler.files["src/lib.rs"]),"pub fn copy_in_"+c.export+"("){t.Fatal("different existing ordinary initialized public/runtime bytes")}
   slots,indices:=false,false
   for path,raw:=range p.Compiler.files{
    if strings.HasPrefix(path,"src/go/")&&strings.HasSuffix(path,".rs"){
     s:=string(raw);slots=slots||strings.Contains(s,"crate::go_memory::Place::new(");indices=indices||strings.Contains(s,".index_place(")
     if strings.Contains(s,"Slice::read_value("){t.Fatal("unhooked proof unexpectedly activated product")}
    }
   }
   if !slots||!indices{t.Fatal("existing source ordinary Place/index preimage absent")}
  })
 }
}

func TestTypedIRPrivateInitializedLibraryByteScalarRefusals(t *testing.T){
 t.Setenv("GOFLAGS","")
 for _,c:=range []struct{name,source string;roots []string}{
  {"private-mutation", "package lib\nfunc F(b []byte,x int) int {if len(b)>0 {b[0]=byte(x)};return len(b)}\n",[]string{"F"}},
  {"retained", "package lib\nvar keep []byte\nfunc F(b []byte) int {keep=b;return len(b)}\n",[]string{"F"}},
  {"addressed","package lib\nfunc F(b []byte,x int) int {p:=&x;if len(b)>0 {*p+=int(b[0])};return *p}\n",[]string{"F"}},
  {"two-input","package lib\nfunc F(a,b []byte) int {return len(a)+len(b)}\n",[]string{"F"}},
  {"snapshot","package lib\nfunc F(b []byte) []byte {return b}\n",[]string{"F"}},
  {"additional","package lib\nfunc F(b []byte) int {return len(b)}\nfunc G(b []byte) int {return len(b)}\n",[]string{"F","G"}},
  {"initializer","package lib\nvar state=1\nfunc F(b []byte) int {return state+len(b)}\n",[]string{"F"}},
 }{
  t.Run(c.name,func(t *testing.T){
   p,l:=rgLibraryByteFixture(t,c.source,c.roots)
   if r,e:=rgLibraryByteCheckedProof(p,l);e==nil||r!=nil{t.Fatal("unsupported exact existing ordinary library acquired private proof")}
   if len(p.Compiler.files)!=0{t.Fatal("refusal emitted a file")}
   if e:=emitTypedIRInitializedLibrary(p,l.planner,l);e!=nil{t.Fatal("existing ordinary library behavior changed",e)}
  })
 }
 p,l:=rgLibraryByteFixture(t,rgLibraryByteA,[]string{"CountAbove"})
 q,g:=l.planner,l.bindings.Graph
 if x,e:=rgLibraryByteCheckedProof(p,l);x==nil||e!=nil{t.Fatal("copied-control positive baseline",e)}
 old:=g.constantEarlyReturnProgram;g.constantEarlyReturnProgram=nil
 if x,e:=rgLibraryByteCheckedProof(p,l);x!=nil||e==nil{t.Fatal("missing actual eligible graph marker accepted")}
 g.constantEarlyReturnProgram=old
 pending:=q.inventoryPending;q.inventoryPending=true
 if x,e:=rgLibraryByteCheckedProof(p,l);x!=nil||e==nil{t.Fatal("incomplete actual planner accepted")}
 q.inventoryPending=pending
 p2,l2:=rgLibraryByteFixture(t,rgLibraryByteA,[]string{"CountAbove"})
 copied:=*l;copied.roots=append([]typedIRInitializedLibraryRoot(nil),l.roots...);copied.roots[0].frame=l2.roots[0].frame
 if x,e:=rgLibraryByteCheckedProof(p,&copied);x!=nil||e==nil{t.Fatal("foreign checked root accepted")}
 if p2==p{t.Fatal("test did not create independent checked source")}
 f:=l.roots[0].frame;changed:=false
 for j:=range f.Places{
  pl:=&f.Places[j];if pl.Kind!=IRPlaceIndex{continue}
  for _,v:=range f.Values[1:]{
   if v.ID==pl.Base||v.ID>=pl.Base||v.Type!=f.Values[pl.Base].Type||v.Span==f.Values[pl.Base].Span{continue}
   prior:=pl.Base;pl.Base=v.ID
   if x,e:=rgLibraryByteCheckedProof(p,l);x!=nil||e==nil{t.Fatal("same-typed different source sample accepted")}
   pl.Base=prior;changed=true;break
  }
  if changed{break}
 }
 if !changed{t.Fatal("missing actual same-type source sample adverse")}
 hidden:=false
 for j:=range f.Blocks{for k:=range f.Blocks[j].Instrs{
  r:=&f.Blocks[j].Instrs[k];if r.Op!=IRLoad||r.Symbol!=0{continue}
  r.Symbol=f.Symbol
  if x,e:=rgLibraryByteCheckedProof(p,l);x!=nil||e==nil{t.Fatal("copied hidden function ingress accepted")}
  r.Symbol=0;hidden=true;break
 };if hidden{break}}
 if !hidden{t.Fatal("missing actual copied hidden symbol control")}
 if x,e:=rgLibraryByteCheckedProof(p,l);x==nil||e!=nil||len(p.Compiler.files)!=0{t.Fatal("restored actual unhooked proof failed",e)}
}
