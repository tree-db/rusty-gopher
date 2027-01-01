package compiler

// Canonical ordinary inherited stream writer ABI. The Go source and common
// typed IR remain authoritative. Only a complete, direct, discarded-result
// Fprintf call may consume one private sampled os.Stdout/os.Stderr token.
// No general *os.File value, io.Writer callback, fd state, error/count or
// retained writer is represented by this provider.
import (
 _ "embed"
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
 "sort"
)

//go:embed runtime/go_process_stream.rs
var typedIRProcessStreamRuntime []byte

type typedIRProcessStreamSource struct{
 source *Package
 file *ast.File
 call *ast.CallExpr
 target,stream *ast.SelectorExpr
 targetQualifier,streamQualifier *types.PkgName
 variable *types.Var
}
type typedIRProcessStreamSite struct{
 source typedIRProcessStreamSource
 fn *IRFunction
 block IRBlockID
 loadIndex,boxIndex,callIndex int
 place IRPlaceID
 sampled,writer IRValueID
 load,box,call IRInstr
 format *typedIRStdCallPlan
 pieces []typedIRFmtPiece
}
type typedIRProcessStreams struct{
 self *typedIRProcessStreams
 q *typedIRInterfacePlanner
 b *typedIRInstanceBindings
 os,fmt,io *types.Package
 filePointer,writerType types.Type
 target *types.Func
 allowed map[*ast.Ident]bool
 sources []typedIRProcessStreamSource
 sites []typedIRProcessStreamSite
 stock *preparedTypedIRStock
}

func typedIRProcessStreamDemand(p *IRProgram)bool{
 if p==nil||!p.StockPaths["os"]{return false}
 for _,row:=range p.Packages[1:]{if source:=row.Source;source!=nil&&source.Info!=nil{
  for _,obj:=range source.Info.Uses{
   if v,ok:=obj.(*types.Var);ok&&v!=nil&&v.Pkg()!=nil&&v.Pkg().Path()=="os"&&p.packageIDs[v.Pkg()]==0&&
      (v.Name()=="Stdout"||v.Name()=="Stderr"){return true}
  }
 }}
 return false
}
func(r *typedIRProcessStreams)qualifier(source *Package,file *ast.File,sel *ast.SelectorExpr,dep *types.Package)(*types.PkgName,bool){
 if source==nil||source.Type==nil||source.Info==nil||file==nil||sel==nil||source.Info.Selections[sel]!=nil{return nil,false}
 id,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok{return nil,false}
 q,ok:=source.Info.Uses[id].(*types.PkgName);if !ok||q.Pkg()!=source.Type||q.Imported()!=dep||q.Name()!=id.Name{return nil,false}
 count:=0;for _,im:=range file.Imports{if source.Info.PkgNameOf(im)==q{count++}}
 return q,count==1
}
func(r *typedIRProcessStreams)stream(v types.Object)*types.Var{
 obj,_:=v.(*types.Var)
 if obj==nil||obj.Pkg()!=r.os||(obj.Name()!="Stdout"&&obj.Name()!="Stderr")||r.os.Scope().Lookup(obj.Name())!=obj||!typedIRProcessIdentical(obj.Type(),r.filePointer){return nil}
 return obj
}
func(r *typedIRProcessStreams)sourceCensus()error{
 p:=r.q.program
 for _,row:=range p.Packages[1:]{
  source:=row.Source;if source==nil||source.Info==nil||source.Type==nil||p.packageIDs[source.Type]!=row.ID{return fmt.Errorf("missing actual process stream source")}
  if source.typedIRProcessOriginal!=nil{if e:=source.typedIRProcessOriginal.validate(source);e!=nil{return e}}
  for _,file:=range source.Files{
   fid:=p.fileIDs[file];if file==nil||fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST!=file||p.Files[fid].Package!=row.ID{return fmt.Errorf("different actual process stream source file")}
   parents:=parentNodes(file)
   ast.Inspect(file,func(n ast.Node)bool{
    c,ok:=n.(*ast.CallExpr);if !ok||c.Ellipsis.IsValid()||len(c.Args)<2{return true}
    target,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok||source.Info.Uses[target.Sel]!=r.target{return true}
    fq,ok:=r.qualifier(source,file,target,r.fmt);if !ok{return true}
    stmt,ok:=parents[c].(*ast.ExprStmt);if !ok||stmt.X!=c{return true}
    stream,ok:=ast.Unparen(c.Args[0]).(*ast.SelectorExpr);if !ok{return true}
    variable:=r.stream(source.Info.Uses[stream.Sel]);if variable==nil||!typedIRProcessIdentical(source.Info.TypeOf(stream),variable.Type())||!types.AssignableTo(variable.Type(),r.writerType){return true}
    oq,ok:=r.qualifier(source,file,stream,r.os);if !ok||r.allowed[stream.Sel]{return true}
    if !source.typedIRProcessOriginal.owns(file,target.Sel,r.target,target,fq)||!source.typedIRProcessOriginal.owns(file,stream.Sel,variable,stream,oq){return true}
    r.allowed[stream.Sel]=true
    r.sources=append(r.sources,typedIRProcessStreamSource{source:source,file:file,call:c,target:target,stream:stream,targetQualifier:fq,streamQualifier:oq,variable:variable})
    return true
   })
  }
  for id,obj:=range source.Info.Uses{if r.stream(obj)!=nil&&!r.allowed[id]{return fmt.Errorf("ordinary inherited stream cannot escape its direct discarded fmt.Fprintf source use")}}
 }
 if len(r.sources)==0{return fmt.Errorf("missing actual checked ordinary inherited stream use")}
 return nil
}
func(r *typedIRProcessStreams)callSource(f *IRFunction,i IRInstr)(typedIRProcessStreamSource,bool){
 p:=r.q.program
 source:=p.SourcePackage(f.Package)
 if source==nil||f.File==0||int(f.File)>=len(p.Files)||r.b.functions[f.Instance]!=f.Symbol{return typedIRProcessStreamSource{},false}
 file:=p.Files[f.File].AST
 count:=0;var found typedIRProcessStreamSource
 for _,s:=range r.sources{if s.source==source&&s.file==file&&p.SpanNode(s.call)==i.Span{found=s;count++}}
 if count!=1||f.Body==nil{return typedIRProcessStreamSource{},false}
 bodyMatches:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{if _,ok:=n.(*ast.FuncLit);ok{return false};if n==found.call{bodyMatches++};return true})
 if bodyMatches!=1{return typedIRProcessStreamSource{},false}
 ref,ok:=r.b.Graph.Resolve(f.Instance,found.call.Fun)
 if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=i.Instance||ref.Origin!=r.target||ref.Signature==nil||!typedIRProcessIdentical(ref.Signature,r.target.Type()){return typedIRProcessStreamSource{},false}
 return found,true
}
type typedIRProcessStreamDef struct{block IRBlockID;index int;op IRInstr}
func typedIRProcessStreamPlainTransfer(i IRInstr)bool{return i.Symbol==0&&i.Callee==0&&i.Instance==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&len(i.FieldPath)==0&&!i.Spread&&!i.Ellipsis&&i.BoundMask==0&&len(i.CompositeKeys)==0&&i.Token==0&&i.Constant==nil&&i.Index==0&&len(i.SelectCases)==0&&!i.SelectDefault}
func(r *typedIRProcessStreams)physicalCensus()error{
 p:=r.q.program
 seenSource:=map[*ast.CallExpr]int{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f{return fmt.Errorf("different actual process stream function graph")}
  defs:=map[IRValueID]typedIRProcessStreamDef{};uses:=map[IRValueID]int{};placeUses:=map[IRPlaceID]int{}
  add:=func(id IRValueID){if id!=0{uses[id]++}}
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   for _,id:=range op.Results{if id==0||defs[id].block!=0{return fmt.Errorf("duplicate actual process stream definition")};defs[id]=typedIRProcessStreamDef{block.ID,j,op}}
   for _,id:=range op.Inputs{add(id)};add(op.Callee)
   for _,c:=range op.SelectCases{add(c.Channel);add(c.Send)}
   for _,id:=range op.Places{placeUses[id]++}
  };for _,id:=range block.Term.Inputs{add(id)}}
  for _,place:=range f.Places[1:]{add(place.Base);add(place.Index);if place.Parent!=0{placeUses[place.Parent]++}}
  ownedValues:=map[IRValueID]bool{};ownedPlaces:=map[IRPlaceID]bool{}
  for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=r.target{continue}
   if op.Op!=IRCall||!p.Symbols[op.Symbol].External||op.Callee!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||
      op.DeclaringReceiver!=0||len(op.FieldPath)!=0||len(op.Places)!=0||op.Ellipsis||op.Spread||len(op.Inputs)!=3||len(op.Results)!=0||
      op.BoundMask!=0||len(op.CompositeKeys)!=0||op.Token!=0||op.Constant!=nil||op.Index!=0||len(op.SelectCases)!=0||op.SelectDefault||
      op.Type==0||int(op.Type)>=len(p.Types)||!typedIRProcessIdentical(p.Types[op.Type].Go,r.target.Type())||
      checkTypedIRStockExternalInstance(p,r.b,op)!=nil{return irUnsupported(op.Span,"ordinary inherited stream requires direct discarded fmt.Fprintf")}
   src,ok:=r.callSource(f,op);if !ok{return irUnsupported(op.Span,"different actual original inherited fmt.Fprintf source")}
   writer:=op.Inputs[0];wt,e:=irInterfaceValueType(p,f,writer)
   if e!=nil||!typedIRProcessIdentical(wt,r.writerType){return irUnsupported(op.Span,"different actual inherited stream writer type")}
   box:=defs[writer]
   if box.block!=block.ID||box.index>=j||box.op.Op!=IRBox||!typedIRProcessStreamPlainTransfer(box.op)||len(box.op.Places)!=0||len(box.op.Inputs)!=1||len(box.op.Results)!=1||
      box.op.Results[0]!=writer||box.op.Type!=f.Values[writer].Type||box.op.Span!=op.Span||uses[writer]!=1||ownedValues[writer]{return irUnsupported(op.Span,"ordinary inherited writer must be one sole actual box")}
   sampled:=box.op.Inputs[0];st,e:=irInterfaceValueType(p,f,sampled)
   if e!=nil||!typedIRProcessIdentical(st,r.filePointer){return irUnsupported(op.Span,"different actual inherited sampled stream type")}
   load:=defs[sampled]
   if load.block!=block.ID||load.index>=box.index||load.op.Op!=IRLoad||!typedIRProcessStreamPlainTransfer(load.op)||len(load.op.Inputs)!=0||len(load.op.Places)!=1||len(load.op.Results)!=1||
      load.op.Results[0]!=sampled||uses[sampled]!=1||ownedValues[sampled]{return irUnsupported(op.Span,"ordinary inherited stream must be one sole actual load")}
   pid:=load.op.Places[0]
   if pid==0||int(pid)>=len(f.Places)||placeUses[pid]!=1||ownedPlaces[pid]{return irUnsupported(op.Span,"ordinary inherited stream must own one direct place")}
   place:=f.Places[pid]
   if place.ID!=pid||place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
      place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Type==0||int(place.Type)>=len(p.Types){return irUnsupported(op.Span,"different inherited stream root place")}
   sym:=p.Symbols[place.Symbol]
   if sym.Object!=src.variable||!sym.External||!sym.Global||sym.Kind!=IRSymbolVar||sym.Type!=place.Type||load.op.Type!=place.Type||
      !typedIRProcessIdentical(p.Types[place.Type].Go,r.filePointer)||load.op.Span!=p.SpanNode(src.stream)||place.Span!=load.op.Span{
      return irUnsupported(op.Span,"different actual checked original inherited stream global")}
   r.sites=append(r.sites,typedIRProcessStreamSite{source:src,fn:f,block:block.ID,loadIndex:load.index,boxIndex:box.index,callIndex:j,place:pid,sampled:sampled,writer:writer,
     load:typedIRInterfaceInventoryCloneInstruction(load.op),box:typedIRInterfaceInventoryCloneInstruction(box.op),call:typedIRInterfaceInventoryCloneInstruction(op)})
   ownedValues[sampled]=true;ownedValues[writer]=true;ownedPlaces[pid]=true;seenSource[src.call]++
  }}
  for _,place:=range f.Places[1:]{
   if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&r.stream(p.Symbols[place.Symbol].Object)!=nil&&!ownedPlaces[place.ID]{return fmt.Errorf("unowned actual inherited stream physical place")}
   if place.Type!=0&&int(place.Type)<len(p.Types)&&typedIRProcessIdentical(p.Types[place.Type].Go,r.filePointer)&&!ownedPlaces[place.ID]{return fmt.Errorf("unsupported retained ordinary os.File place")}
  }
  for _,v:=range f.Values[1:]{if v.Type!=0&&int(v.Type)<len(p.Types)&&typedIRProcessIdentical(p.Types[v.Type].Go,r.filePointer)&&!ownedValues[v.ID]{return fmt.Errorf("unsupported retained ordinary os.File value")}}
  symbols:=append(append(append(append(append([]IRSymbolID{},f.Params...),f.Results...),f.Locals...),f.Captures...),f.CapturedCells...)
  if f.Receiver!=0{symbols=append(symbols,f.Receiver)}
  for _,sid:=range symbols{if sid==0||int(sid)>=len(p.Symbols){return fmt.Errorf("different actual process stream declared symbol")}
   typ:=p.Symbols[sid].Type;if typ!=0&&int(typ)<len(p.Types)&&typedIRProcessIdentical(p.Types[typ].Go,r.filePointer){return fmt.Errorf("unsupported stored ordinary os.File symbol")}}
 }
 for _,s:=range r.sources{if seenSource[s.call]==0{return fmt.Errorf("unentered original inherited stream source use")}}
 if len(r.sites)==0{return fmt.Errorf("missing actual lowered inherited stream graph")}
 return nil
}
// io.Writer is an actual named parameter of the canonical selected fmt
// declaration. Resolve its original package using the same frozen loader
// export importer, without adding a stock path, source import or operation.
func typedIRProcessActualWriter(q *typedIRInterfacePlanner,fmtPkg *types.Package,target *types.Func)(*types.Package,*types.TypeName,error){
 bad:=func()(*types.Package,*types.TypeName,error){return nil,nil,fmt.Errorf("different canonical selected fmt to io.Writer type owner")}
 if q==nil||q.program==nil||q.program.Compiler==nil||q.program.Compiler.ext==nil||fmtPkg==nil||target==nil||target.Pkg()!=fmtPkg||fmtPkg.Scope().Lookup("Fprintf")!=target{return bad()}
 p:=q.program;sig:=typedIRStockCallableSignature(target.Type())
 if sig==nil||sig.Params().Len()!=3{return bad()}
 named,_:=sig.Params().At(0).Type().(*types.Named)
 if named==nil||named.Obj()==nil||named.Origin()!=named||named.Obj().IsAlias()||named.Obj().Name()!="Writer"{return bad()}
 writer:=named.Obj();expected:=writer.Pkg()
 if expected==nil||expected.Path()!="io"||expected.Name()!="io"||p.packageIDs[expected]!=0||!p.StockPaths["io"]{return bad()}
 fmtMeta,e:=typedIRPrivateInitActualStockMetadata(p.StockProfile,"fmt","fmt")
 if e!=nil||len(fmtMeta.ImportMap)!=0||fmtMeta.Export==""||!typedIRProcessExitContainsOnce(fmtMeta.Imports,"io"){return bad()}
 ioMeta,e:=typedIRPrivateInitActualStockMetadata(p.StockProfile,"io","io")
 if e!=nil||len(ioMeta.ImportMap)!=0||ioMeta.Export==""{return bad()}
 // Importing from the actual loader's selected exports completes the
 // already named owner; it must not substitute a second checker world.
 actual,e:=p.Compiler.ext.Import("io")
 if e!=nil||actual!=expected||actual==nil||!actual.Complete()||actual.Scope().Lookup("Writer")!=writer||writer.Type()!=named{return bad()}
 // Some exported package graphs are shallow: selected Go-list metadata
 // supplies the direct dependency edge. Any checked io identity present
 // in the graph must agree with the exact signature and importer owner.
 queue:=[]*types.Package{fmtPkg};for _,row:=range p.Packages{if row.Source!=nil&&row.Source.Type!=nil{queue=append(queue,row.Source.Type)}}
 seen:=map[*types.Package]bool{}
 for len(queue)>0{owner:=queue[0];queue=queue[1:];if owner==nil||seen[owner]{continue};seen[owner]=true
  if owner.Path()=="io"&&owner!=actual{return bad()}
  queue=append(queue,owner.Imports()...)
 }
 iface,_:=named.Underlying().(*types.Interface)
 if iface==nil||iface.NumMethods()!=1||iface.NumExplicitMethods()!=1||iface.NumEmbeddeds()!=0{return bad()}
 method:=iface.ExplicitMethod(0)
 if method==nil||method.Pkg()!=actual||method.Name()!="Write"||!irStdSignature(typedIRStockCallableSignature(method.Type()),false,[]types.Type{types.NewSlice(types.Typ[types.Byte])},[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}){return bad()}
 return actual,writer,nil
}

func observeTypedIRProcessStreams(q *typedIRInterfacePlanner)(*typedIRProcessStreams,error){
 if q==nil||q.program==nil{return nil,fmt.Errorf("missing actual process stream planner")}
 p,b:=q.program,q.familyBindings
 if !typedIRProcessStreamDemand(p){return nil,nil}
 if b==nil||b.Program!=p||b.Graph==nil||!typedIRProcessExitOrdinary(p)||p.pureSDKDiagnostic!=nil||p.archiveSource!=nil||p.ownedV7!=nil||p.exampleSourceProofMode{return nil,fmt.Errorf("ordinary inherited stream requires the actual ordinary command graph")}
 if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
 osPkg,e:=q.actualStockPackage("os");if e!=nil||osPkg==nil||!osPkg.Complete(){return nil,fmt.Errorf("missing canonical actual os process stream owner")}
 fmtPkg,e:=q.actualStockPackage("fmt");if e!=nil||fmtPkg==nil||!fmtPkg.Complete(){return nil,fmt.Errorf("missing canonical actual fmt process stream owner")}
 file,_:=osPkg.Scope().Lookup("File").(*types.TypeName);target,_:=fmtPkg.Scope().Lookup("Fprintf").(*types.Func)
 ioPkg,writer,e:=typedIRProcessActualWriter(q,fmtPkg,target);if e!=nil{return nil,e}
 if file==nil||writer==nil||target==nil||target.Origin()!=target||!irStdSignature(typedIRStockCallableSignature(target.Type()),true,
    []types.Type{writer.Type(),types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())},
    []types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}){return nil,fmt.Errorf("different canonical inherited fmt.Fprintf ABI")}
 r:=&typedIRProcessStreams{q:q,b:b,os:osPkg,fmt:fmtPkg,io:ioPkg,filePointer:types.NewPointer(file.Type()),writerType:writer.Type(),target:target,allowed:map[*ast.Ident]bool{}}
 r.self=r
 if e=r.sourceCensus();e!=nil{return nil,e};if e=r.physicalCensus();e!=nil{return nil,e}
 return r,nil
}
func(r *typedIRProcessStreams)sameGeometry(other *typedIRProcessStreams)bool{
 if r==nil||other==nil{return r==other}
 if r.self!=r||other.self!=other||r.q!=other.q||r.b!=other.b||r.os!=other.os||r.fmt!=other.fmt||r.io!=other.io||r.target!=other.target||
    !typedIRProcessIdentical(r.filePointer,other.filePointer)||!typedIRProcessIdentical(r.writerType,other.writerType)||len(r.sources)!=len(other.sources)||len(r.sites)!=len(other.sites)||len(r.allowed)!=len(other.allowed){return false}
 for j,x:=range r.sources{if x!=other.sources[j]{return false}}
 for id:=range r.allowed{if !other.allowed[id]{return false}}
 for j,x:=range r.sites{y:=other.sites[j]
  if x.source!=y.source||x.fn!=y.fn||x.block!=y.block||x.loadIndex!=y.loadIndex||x.boxIndex!=y.boxIndex||x.callIndex!=y.callIndex||x.place!=y.place||
     x.sampled!=y.sampled||x.writer!=y.writer||!reflect.DeepEqual(x.load,y.load)||!reflect.DeepEqual(x.box,y.box)||!reflect.DeepEqual(x.call,y.call){return false}
 }
 return true
}
func(r *typedIRProcessStreams)revalidateGeometry()error{
 if r==nil{return nil}
 if r.self!=r||r.q==nil||r.q.processStreams!=r{return fmt.Errorf("different actual prepared inherited stream owner")}
 fresh,e:=observeTypedIRProcessStreams(r.q)
 if e!=nil||!r.sameGeometry(fresh){return fmt.Errorf("different final inherited stream source/physical proof: %v",e)}
 return nil
}
func(r *typedIRProcessStreams)prepareFormats()error{
 if r==nil{return nil}
 if r.q==nil||!r.q.inventoryPending||r.stock!=nil{return fmt.Errorf("different inherited stream interface proof phase")}
 if e:=r.revalidateGeometry();e!=nil{return e}
 for j:=range r.sites{
  s:=&r.sites[j]
  if s.format!=nil{return fmt.Errorf("duplicate inherited stream format proof")}
  plan,e:=r.q.proveNativeFormatOperands(s.fn,s.call,true,s.call.Inputs[1:]);if e!=nil{return e}
  key:=typedIRFmtSite{fn:s.fn,format:s.call.Inputs[1],pack:s.call.Inputs[2],symbol:s.call.Symbol}
  pieces,ok:=r.q.fmtPieces[key];if plan==nil||!ok{return fmt.Errorf("missing actual checked inherited stream format pieces")}
  s.format=plan;if pieces!=nil{s.pieces=append(make([]typedIRFmtPiece,0,len(pieces)),pieces...)}
  if e=r.q.recordStandardUse(s.fn.Package,s.call.Symbol);e!=nil{return e}
  if e=r.q.recordStandardUse(s.fn.Package,s.fn.Places[s.place].Symbol);e!=nil{return e}
 }
 return nil
}
func(r *typedIRProcessStreams)prepared(s *preparedTypedIRStock)bool{return r!=nil&&r.self==r&&r.stock==s&&s!=nil&&s.owner==r.q&&r.q.processStreams==r&&r.q.stock==s&&s.program==r.q.program&&s.bindings==r.b&&s.processExit!=nil&&s.processExit.streams==r}
func(r *typedIRProcessStreams)revalidate(s *preparedTypedIRStock)error{
 if r==nil{return nil}
 if !r.prepared(s){return fmt.Errorf("different final inherited stream stock transaction")}
 if e:=r.revalidateGeometry();e!=nil{return e}
 for j:=range r.sites{
  x:=&r.sites[j];key:=typedIRFmtSite{fn:x.fn,format:x.call.Inputs[1],pack:x.call.Inputs[2],symbol:x.call.Symbol}
  pieces,ok:=r.q.fmtPieces[key];if x.format==nil||!ok||!reflect.DeepEqual(x.pieces,pieces){return fmt.Errorf("different final inherited stream format receipt")}
  plan,e:=r.q.proveNativeFormatOperands(x.fn,x.call,true,x.call.Inputs[1:])
  if e!=nil||plan==nil||*plan!=*x.format||!reflect.DeepEqual(x.pieces,r.q.fmtPieces[key]){return fmt.Errorf("different final inherited stream formatted domain: %v",e)}
  if !r.q.ownsStandardImport(x.source.source.Type,r.fmt)||!r.q.ownsStandardImport(x.source.source.Type,r.os){return fmt.Errorf("missing actual inherited stream startup owner")}
 }
 return nil
}
func(r *typedIRProcessStreams)ownsInventoryBox(f *IRFunction,block IRBlockID,index int,op IRInstr)bool{
 if r==nil{return false}
 for _,site:=range r.sites{if site.fn==f&&site.block==block&&site.boxIndex==index&&reflect.DeepEqual(site.box,op){return true}}
 return false
}
func(r *typedIRProcessStreams)ownsValue(f *IRFunction,id IRValueID)bool{
 if r==nil||!r.prepared(r.stock){return false}
 for _,site:=range r.sites{if site.fn==f&&(site.sampled==id||site.writer==id){return true}}
 return false
}
func(r *typedIRProcessStreams)ownsPlace(f *IRFunction,id IRPlaceID)bool{
 if r==nil||!r.prepared(r.stock){return false}
 for _,site:=range r.sites{if site.fn==f&&site.place==id{return true}}
 return false
}
func(r *typedIRProcessStreams)instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if r==nil{return "",false,nil}
 if !r.prepared(r.stock)||e.p!=r.q.program||e.interfaces!=r.q{return "",true,fmt.Errorf("different actual inherited stream emitter owner")}
 for _,site:=range r.sites{
  if site.fn!=e.fn||site.block!=e.block{continue}
  switch e.instructionIndex{
  case site.loadIndex:
   if !reflect.DeepEqual(site.load,i){return "",true,fmt.Errorf("different actual inherited stream load")}
   stream:="Stdout";if site.source.variable.Name()=="Stderr"{stream="Stderr"}
   return fmt.Sprintf("%s = Some(crate::go_process_stream::InheritedStream::%s);",e.value(site.sampled),stream),true,nil
  case site.boxIndex:
   if !reflect.DeepEqual(site.box,i){return "",true,fmt.Errorf("different actual inherited stream box")}
   return fmt.Sprintf("%s = %s;",e.value(site.writer),e.value(site.sampled)),true,nil
  case site.callIndex:
   if !reflect.DeepEqual(site.call,i)||site.format==nil{return "",true,fmt.Errorf("different actual inherited stream call")}
   key:=typedIRFmtSite{fn:e.fn,format:i.Inputs[1],pack:i.Inputs[2],symbol:i.Symbol}
   pieces,ok:=r.q.fmtPieces[key];if !ok||!reflect.DeepEqual(pieces,site.pieces){return "",true,fmt.Errorf("different actual inherited stream format receipt")}
   keys:=fmt.Sprintf("crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }",irStdMethod(site.format.errorMethod),irStdMethod(site.format.stringer),irStdMethod(site.format.formatter))
   return fmt.Sprintf("crate::go_process_stream::write_discard(%s.expect(\"checked inherited stream\"),&(%s).to_vec(),%s,%s).expect(\"checked Go scalar fmt domain\");",e.value(site.writer),e.value(i.Inputs[2]),typedIRFmtRustPieces(pieces),keys),true,nil
  }
 }
 return "",false,nil
}
func(r *typedIRProcessStreams)ownerNames()[]string{
 set:=map[string]bool{};if r!=nil{for _,site:=range r.sites{set[site.source.source.Type.Path()]=true}}
 out:=[]string{};for name:=range set{out=append(out,name)};sort.Strings(out);return out
}
