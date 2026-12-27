package compiler

import (
 "bytes"
 "go/ast"
 "go/constant"
 "go/format"
 "go/token"
 "go/types"
 "maps"
 "reflect"
 "slices"
 "sort"
)

// Physical source occurrences are indexed once on the immutable
// checked frame index. Source ranges below are selected from actual
// source AST ownership, never inferred from the receiver SSA rows.
type typedIRCheckedSourceOccurrence struct{
 pos typedIRStaticCallablePosition
 span IRSpan
 op IROp
 term bool
}

func typedIRCheckedSourceSpanContains(parent,child IRSpan)bool{
 return parent.File!=0&&child.File==parent.File&&child.Start>=parent.Start&&child.End<=parent.End&&child.Start<child.End
}

func(ix *typedIRStaticCallableIndex) checkedSourceOccurrences(span IRSpan)[]typedIRCheckedSourceOccurrence{
 if ix==nil||ix.base==nil||ix.f==nil||span.File==0||span.Start>=span.End{return nil}
 if !ix.sourceChronologyBuilt{
  ix.sourceChronologyBuilt=true
  for _,block:=range ix.f.Blocks[1:]{
   for j,op:=range block.Instrs{
    if op.Span.File!=0&&op.Span.Start<op.Span.End{
     ix.sourceChronology=append(ix.sourceChronology,typedIRCheckedSourceOccurrence{typedIRStaticCallablePosition{block.ID,j},op.Span,op.Op,false})
    }
   }
   term:=block.Term
   if term.Span.File!=0&&term.Span.Start<term.Span.End{
    ix.sourceChronology=append(ix.sourceChronology,typedIRCheckedSourceOccurrence{typedIRStaticCallablePosition{block.ID,len(block.Instrs)},term.Span,IRInvalid,true})
   }
  }
  sort.Slice(ix.sourceChronology,func(a,b int)bool{
   x,y:=ix.sourceChronology[a].span,ix.sourceChronology[b].span
   if x.File!=y.File{return x.File<y.File};return x.Start<y.Start
  })
 }
 rows:=ix.sourceChronology
 begin:=sort.Search(len(rows),func(i int)bool{return rows[i].span.File>span.File||rows[i].span.File==span.File&&rows[i].span.Start>=span.Start})
 end:=sort.Search(len(rows),func(i int)bool{return rows[i].span.File>span.File||rows[i].span.File==span.File&&rows[i].span.Start>=span.End})
 result:=make([]typedIRCheckedSourceOccurrence,0,end-begin)
 for _,row:=range rows[begin:end]{if typedIRCheckedSourceSpanContains(span,row.span){result=append(result,row)}}
 return result
}

// This private chronology receipt is sealed by the real common source
// lowerer, not by a later static analysis of mutable IR. It independently
// preserves original checked source identity and complete physical frame
// ordering. It does not prove arbitrary receiver value, storage, target
// semantics, or effects: the existing source-origin/physical operand
// verifier must still independently authorize the selected receiver.
type typedIRLoweredReceiverSite struct{
 expression ast.Expr
 selector *ast.SelectorExpr
 ref typedIRCallableRef
 position typedIRStaticCallablePosition
 value,receiver IRValueID
 operand typedIRLoweredReceiverOperand // actual source root directly sampled by selectedReceiver
 source typedIRLoweredReceiverSourceSnapshot // source custody for every exact receiver route, never a Value/Place grant
}

// Common original evaluated expression source identity. The strict
// structural and cross-block routes need the same immutable syntax
// and checker metadata as the generic original-root route.
type typedIRLoweredReceiverSourceSnapshot struct{
 objects map[*ast.Ident]types.Object
 selections map[*ast.SelectorExpr]*types.Selection
 syntax []byte
 checked map[ast.Expr]typedIRLoweredReceiverCheckedExpression
}
// The actual checked selectedReceiver path records the source root
// it really lowered and the physical start of its evaluation. The
// original immutable whole-body custody separately protects all of
// that path's physical rows, places, symbols and control edges.
type typedIRLoweredReceiverOperand struct{
 expression ast.Expr
 selector ast.Expr
 typ types.Type
 addressable bool
 begin typedIRStaticCallablePosition // actual next row before original receiver evaluation
 place IRPlaceID
 value IRValueID
 sampled IRValueID
 objects map[*ast.Ident]types.Object // exact original checked source object identities
 selections map[*ast.SelectorExpr]*types.Selection
 syntax []byte // original actual checked AST expression syntax, never source span text
 checked map[ast.Expr]typedIRLoweredReceiverCheckedExpression
}

// Capture the original checked expression tree's actual syntax and
// the checker metadata at each original expression node. Object and
// Selection identity alone would not detect changing a pure operator,
// literal, or bound in the same AST nodes after lowering.
type typedIRLoweredReceiverCheckedExpression struct{
 known bool
 typ types.Type
 hasConstant bool
 constantKind constant.Kind
 exactConstant string
 void,typeSyntax,builtin,value,isNil,addressable,assignable,hasOK bool
}

func typedIRLoweredReceiverSyntax(p *IRProgram,info *types.Info,expr ast.Expr)([]byte,map[ast.Expr]typedIRLoweredReceiverCheckedExpression,bool){
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||info==nil||expr==nil{return nil,nil,false}
 var out bytes.Buffer
 if err:=format.Node(&out,p.Compiler.fs,expr);err!=nil||out.Len()==0{return nil,nil,false}
 checked:=map[ast.Expr]typedIRLoweredReceiverCheckedExpression{}
 ast.Inspect(expr,func(node ast.Node)bool{
  if node==nil{return false}
  if e,ok:=node.(ast.Expr);ok{
   tv,known:=info.Types[e]
   row:=typedIRLoweredReceiverCheckedExpression{known:known,typ:tv.Type,
    void:tv.IsVoid(),typeSyntax:tv.IsType(),builtin:tv.IsBuiltin(),value:tv.IsValue(),isNil:tv.IsNil(),
    addressable:tv.Addressable(),assignable:tv.Assignable(),hasOK:tv.HasOk()}
   if tv.Value!=nil{
    row.hasConstant=true;row.constantKind=tv.Value.Kind();row.exactConstant=tv.Value.ExactString()
   }
   checked[e]=row
  }
  if _,literal:=node.(*ast.FuncLit);literal{return false}
  return true
 })
 return bytes.Clone(out.Bytes()),checked,true
}

func typedIRLoweredReceiverSourceObjects(info *types.Info,expr ast.Expr)(map[*ast.Ident]types.Object,map[*ast.SelectorExpr]*types.Selection){
 objects:=map[*ast.Ident]types.Object{};selections:=map[*ast.SelectorExpr]*types.Selection{}
 if info==nil||expr==nil{return objects,selections}
 ast.Inspect(expr,func(node ast.Node)bool{
  if node==nil{return false}
  switch q:=node.(type){
  case *ast.FuncLit:return false // its body is not an evaluated operand
  case *ast.Ident:
   if object:=info.Uses[q];object!=nil{objects[q]=object}
  case *ast.SelectorExpr:
   if selection:=info.Selections[q];selection!=nil{selections[q]=selection}
  }
  return true
 })
 return objects,selections
}

func(l *irASTLower) rememberLoweredReceiverOperand(n ast.Node,ref typedIRCallableRef,begin typedIRStaticCallablePosition,place IRPlaceID,value,sampled IRValueID,addressable bool){
 if l==nil||l.binding==nil||l.fn==nil||l.p==nil||l.p.Info==nil||l.program==nil||
    ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.ReceiverBase==nil||ref.DeclaredReceiver==nil||
    begin.block==0||begin.index<0||sampled==0||len(ref.ReceiverPath)!=0||
    !typedIRMethodSiteIdentical(ref.ReceiverType,ref.DeclaredReceiver){return}
 selector,ok:=n.(ast.Expr)
 if !ok{return}
 sel,ok:=ast.Unparen(selector).(*ast.SelectorExpr)
 if !ok||sel.X!=ref.ReceiverBase||l.p.Info.Selections[sel]!=ref.Selection||
    l.p.Info.Types[ast.Unparen(ref.ReceiverBase)].Addressable()!=addressable||
    !typedIRMethodSiteIdentical(l.valueTypes[sampled],ref.DeclaredReceiver){return}
 if addressable{
  if place==0||value!=0||!typedIRMethodSiteIdentical(l.placeTypes[place],ref.DeclaredReceiver){return}
 }else if place!=0||value!=sampled{return}
 if l.receiverChronologyOperands==nil{l.receiverChronologyOperands=map[IRValueID]typedIRLoweredReceiverOperand{}}
 if _,exists:=l.receiverChronologyOperands[sampled];exists{l.receiverChronologyInvalid=true;return}
 objects,selections:=typedIRLoweredReceiverSourceObjects(l.p.Info,ref.ReceiverBase)
 syntax,checked,ok:=typedIRLoweredReceiverSyntax(l.program,l.p.Info,ref.ReceiverBase)
 if !ok{return}
 l.receiverChronologyOperands[sampled]=typedIRLoweredReceiverOperand{expression:ref.ReceiverBase,selector:selector,
  typ:ref.DeclaredReceiver,addressable:addressable,begin:begin,place:place,value:value,sampled:sampled,objects:objects,selections:selections,syntax:syntax,checked:checked}
}

// Original complete source-root custody is distinct from exact
// receiver expression custody. Root pointers alone do not detect
// moving original sibling statements in a mutable BlockStmt.List.
// Keep both ordered actual node identities/positions and original
// syntax, including explicit nil range key/value roots.
type typedIRLoweredReceiverRootNode struct{
 node ast.Node
 pos,end token.Pos
}
type typedIRLoweredReceiverRootSnapshot struct{
 root ast.Node
 nodes []typedIRLoweredReceiverRootNode
 syntax []byte
}
func typedIRLoweredReceiverRootSnapshots(p *IRProgram,roots []ast.Node)([]typedIRLoweredReceiverRootSnapshot,bool){
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||len(roots)==0{return nil,false}
 result:=make([]typedIRLoweredReceiverRootSnapshot,0,len(roots))
 for _,root:=range roots{
  row:=typedIRLoweredReceiverRootSnapshot{root:root}
  if root!=nil{
   var out bytes.Buffer
   if err:=format.Node(&out,p.Compiler.fs,root);err!=nil||out.Len()==0{return nil,false}
   row.syntax=bytes.Clone(out.Bytes())
   ast.Inspect(root,func(node ast.Node)bool{
    if node==nil{return false}
    row.nodes=append(row.nodes,typedIRLoweredReceiverRootNode{node:node,pos:node.Pos(),end:node.End()})
    return true
   })
   if len(row.nodes)==0{return nil,false}
  }
  result=append(result,row)
 }
 return result,true
}
func typedIRLoweredReceiverRootSnapshotsMatch(p *IRProgram,roots []ast.Node,saved []typedIRLoweredReceiverRootSnapshot)bool{
 actual,ok:=typedIRLoweredReceiverRootSnapshots(p,roots)
 if !ok||len(actual)!=len(saved){return false}
 for j,row:=range actual{
  prior:=saved[j]
  if row.root!=prior.root||!slices.Equal(row.nodes,prior.nodes)||!bytes.Equal(row.syntax,prior.syntax){return false}
 }
 return true
}

type typedIRLoweredReceiverChronology struct{
 program *IRProgram
 bindings *typedIRInstanceBindings
 function *IRFunction
 instance *typedIRInstance
 source *Package
 info *types.Info
 roots []ast.Node
 rootSnapshots []typedIRLoweredReceiverRootSnapshot
 sites map[IRValueID]typedIRLoweredReceiverSite
 body IRFunction
 symbols map[IRSymbolID]IRSymbol
}

// Record the actual checked source selection at its original
// physical constructor, before any later planning or graph expansion.
func(l *irASTLower) rememberLoweredReceiverChronology(n ast.Expr,ref typedIRCallableRef,result IRValueID){
 if l==nil||l.binding==nil||l.fn==nil||l.program==nil||l.p==nil||l.p.Info==nil||
    ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Origin==nil||ref.Selection==nil||
    ref.ReceiverBase==nil||ref.Signature==nil||result==0{return}
 selector,ok:=ast.Unparen(n).(*ast.SelectorExpr)
 if !ok||selector.X!=ref.ReceiverBase||l.p.Info.Selections[selector]!=ref.Selection{return}
 block:=l.current();at:=typedIRStaticCallablePosition{l.cur,len(block.Instrs)-1}
 if at.index<0{return}
 i:=block.Instrs[at.index]
 if i.Op!=IRMethodRef||i.Span!=l.program.SpanNode(n)||len(i.Results)!=1||i.Results[0]!=result||
    len(i.Inputs)!=1||i.Inputs[0]==0{return}
 if l.receiverChronologySites==nil{l.receiverChronologySites=map[IRValueID]typedIRLoweredReceiverSite{}}
 if _,exists:=l.receiverChronologySites[result];exists{l.receiverChronologyInvalid=true;return}
 ref.ReceiverPath=slices.Clone(ref.ReceiverPath)
 operand:=l.receiverChronologyOperands[i.Inputs[0]]
 if operand.sampled!=0&&(operand.selector!=n||operand.expression!=ref.ReceiverBase){l.receiverChronologyInvalid=true;return}
 // Reuse the original selectedReceiver snapshot where that exact
 // Value/Place root exists. Otherwise bind only source syntax and
 // checker identity here at the actual MethodRef formation. Such
 // a source-only row cannot manufacture an original operand root.
 snapshot:=typedIRLoweredReceiverSourceSnapshot{objects:operand.objects,selections:operand.selections,syntax:operand.syntax,checked:operand.checked}
 if operand.sampled==0{
  objects,selections:=typedIRLoweredReceiverSourceObjects(l.p.Info,ref.ReceiverBase)
  syntax,checked,ok:=typedIRLoweredReceiverSyntax(l.program,l.p.Info,ref.ReceiverBase)
  if !ok{return}
  snapshot=typedIRLoweredReceiverSourceSnapshot{objects:objects,selections:selections,syntax:syntax,checked:checked}
 }
 if snapshot.objects==nil||snapshot.selections==nil||len(snapshot.syntax)==0||snapshot.checked==nil{return}
 l.receiverChronologySites[result]=typedIRLoweredReceiverSite{expression:n,selector:selector,ref:ref,position:at,value:result,receiver:i.Inputs[0],operand:operand,source:snapshot}
}

// The successful original checked body is sealed once, after its
// actual source lowering. The existing common interface inventory
// owns a complete nested-slice physical clone helper; reuse that
// representation, but retain our different source origin/owner and
// never reconstruct or reseal the receipt from later mutable IR.
func(l *irASTLower) sealLoweredReceiverChronology(){
 if l==nil||l.binding==nil||l.program==nil||l.fn==nil||l.receiverChronologyInvalid||len(l.receiverChronologySites)==0{return}
 b,p,f:=l.binding,l.program,l.fn
 if b.Program!=p||b.Graph==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2||len(f.Places)==0||b.receiverChronology[f]!=nil{return}
 source,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
 if source==nil||source!=l.p||inst==nil||source.Info==nil||len(roots)==0{return}
 rootSnapshots,ok:=typedIRLoweredReceiverRootSnapshots(p,roots)
 if !ok{return}
 o:=&typedIRLoweredReceiverChronology{program:p,bindings:b,function:f,instance:inst,source:source,info:source.Info,
  roots:slices.Clone(roots),rootSnapshots:rootSnapshots,sites:map[IRValueID]typedIRLoweredReceiverSite{},symbols:map[IRSymbolID]IRSymbol{}}
 rememberSymbol:=func(id IRSymbolID)bool{
  if id==0{return true}
  if int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return false}
  o.symbols[id]=p.Symbols[id];return true
 }
 if !rememberSymbol(f.Symbol)||!rememberSymbol(f.Receiver){return}
 for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{if !rememberSymbol(id){return}}}
 for _,place:=range f.Places[1:]{if !rememberSymbol(place.Symbol){return}}
 for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{if !rememberSymbol(op.Symbol){return}}}
 for value,row:=range l.receiverChronologySites{
  at:=row.position
  if at.block==0||int(at.block)>=len(f.Blocks)||at.index<0||at.index>=len(f.Blocks[at.block].Instrs){return}
  i:=f.Blocks[at.block].Instrs[at.index]
  if i.Op!=IRMethodRef||len(i.Results)!=1||i.Results[0]!=value||len(i.Inputs)!=1||i.Inputs[0]!=row.receiver{return}
  o.sites[value]=row
 }
 o.body=typedIRInterfaceInventoryCloneBody(f)
 // Presentation-specific metadata is not part of physical lowering
 // chronology and cannot invalidate an otherwise identical body.
 o.body.readableGlobalOrigin=nil
 if b.receiverChronology==nil{b.receiverChronology=map[*IRFunction]*typedIRLoweredReceiverChronology{}}
 b.receiverChronology[f]=o
}

// Rejoin the selected receiver to original source and the complete
// original frame physical chronology. Independent receiver value/Place
// and source-event proofs still run; this is the additional protection
// against an intact local receiver window or a surrounding source store,
// declaration, or conditional edge moved after real checked lowering.
func typedIRCheckedLoweredReceiverPhysicalChronology(ix *typedIRStaticCallableIndex,selected ast.Expr,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition)bool{
 if ix==nil||ix.bindings==nil||ix.bindings.Graph==nil||ix.p==nil||ix.f==nil||ix.base==nil||selected==nil||
    !ix.matches(ix.bindings,ix.f)||len(ctor.Results)!=1||len(ctor.Inputs)!=1||!ix.instructionAt(formation,ctor){return false}
 b,p,f:=ix.bindings,ix.p,ix.f
 o:=b.receiverChronology[f]
 if o==nil||o.bindings!=b||o.program!=p||o.function!=f||o.instance!=b.Graph.Instance(f.Instance)||
    o.source==nil||o.source!=ix.base.source||o.info==nil||o.info!=ix.base.source.Info||!ix.base.frame[selected]{return false}
 source,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
 if source!=o.source||inst!=o.instance||!slices.Equal(roots,o.roots){return false}
 row,ok:=o.sites[ctor.Results[0]]
 if !ok||row.value!=ctor.Results[0]||row.receiver!=ctor.Inputs[0]||row.position!=formation||
    row.expression!=selected||row.selector!=ast.Unparen(selected)||source.Info.Selections[row.selector]!=ref.Selection||
    !typedIRSameBoundMethodRef(row.ref,ref){return false}
 actual,ok:=b.Graph.Resolve(f.Instance,row.selector)
 if !ok||!typedIRSameBoundMethodRef(actual,row.ref){return false}
 for id,saved:=range o.symbols{if id==0||int(id)>=len(p.Symbols)||p.Symbols[id]!=saved{return false}}
 physical:=*f;physical.readableGlobalOrigin=nil
 return reflect.DeepEqual(physical,o.body)
}

// Every receipt route first rejoins the actual immutable physical
// lowering chronology and the separately captured original receiver
// expression syntax and checker metadata. A structurally valid pure
// receiver mutation with a stale checker value or unchanged span is
// not the originally evaluated source expression.
func typedIRCheckedLoweredReceiverChronology(ix *typedIRStaticCallableIndex,selected ast.Expr,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition)bool{
 if !typedIRCheckedLoweredReceiverPhysicalChronology(ix,selected,ref,ctor,formation){return false}
 sealed:=ix.bindings.receiverChronology[ix.f]
 if !typedIRLoweredReceiverRootSnapshotsMatch(ix.p,sealed.roots,sealed.rootSnapshots){return false}
 snapshot:=sealed.sites[ctor.Results[0]].source
 if snapshot.objects==nil||snapshot.selections==nil||len(snapshot.syntax)==0||snapshot.checked==nil{return false}
 expr:=ref.ReceiverBase;source:=ix.base.source
 objects,selections:=typedIRLoweredReceiverSourceObjects(source.Info,expr)
 if !maps.Equal(objects,snapshot.objects)||!maps.Equal(selections,snapshot.selections){return false}
 syntax,metadata,ok:=typedIRLoweredReceiverSyntax(ix.p,source.Info,expr)
 return ok&&bytes.Equal(syntax,snapshot.syntax)&&maps.Equal(metadata,snapshot.checked)
}

// Clone only original frozen chronology evidence for the disposable
// formatter diagnostic graph/program. Never reseal changed live IR,
// re-read changed source into a receipt, or inherit original mutable
// map/slice storage. Shared AST, checked checker objects and lowered
// functions are read-only identities of this exact diagnostic fork.
func typedIRCloneLoweredReceiverChronologyForFork(old,next *typedIRInstanceBindings)(map[*IRFunction]*typedIRLoweredReceiverChronology,bool){
 fail:=func()(map[*IRFunction]*typedIRLoweredReceiverChronology,bool){return nil,false}
 if old==nil||next==nil||old==next||old.Program==nil||next.Program==nil||old.Program==next.Program||
    old.Graph==nil||next.Graph==nil||old.Graph==next.Graph{return fail()}
 result:=map[*IRFunction]*typedIRLoweredReceiverChronology{}
 cloneSource:=func(snapshot typedIRLoweredReceiverSourceSnapshot)typedIRLoweredReceiverSourceSnapshot{
  return typedIRLoweredReceiverSourceSnapshot{objects:maps.Clone(snapshot.objects),selections:maps.Clone(snapshot.selections),
   syntax:bytes.Clone(snapshot.syntax),checked:maps.Clone(snapshot.checked)}
 }
 for f,saved:=range old.receiverChronology{
  if f==nil||saved==nil||saved.program!=old.Program||saved.bindings!=old||saved.function!=f||
     saved.instance==nil||old.Graph.Instance(saved.instance.ID)!=saved.instance||
     old.Program.Function(f.Symbol)!=f||next.Program.Function(f.Symbol)!=f{return fail()}
  source,instance,roots:=typedIRMethodSiteSourceRoots(old,f)
  freshSource,freshInstance,freshRoots:=typedIRMethodSiteSourceRoots(next,f)
  if source==nil||source.Info==nil||source!=saved.source||saved.info!=source.Info||instance!=saved.instance||
     !slices.Equal(roots,saved.roots)||!typedIRLoweredReceiverRootSnapshotsMatch(old.Program,roots,saved.rootSnapshots)||
     freshSource!=source||freshInstance==nil||freshInstance!=next.Graph.Instance(instance.ID)||freshInstance.ID!=instance.ID||
     freshInstance.Origin!=instance.Origin||freshInstance.Decl!=instance.Decl||!slices.Equal(freshRoots,roots){return fail()}
  physical:=*f;physical.readableGlobalOrigin=nil
  if !reflect.DeepEqual(physical,saved.body){return fail()}
  for id,symbol:=range saved.symbols{
   if id==0||int(id)>=len(old.Program.Symbols)||int(id)>=len(next.Program.Symbols)||
      old.Program.Symbols[id]!=symbol||next.Program.Symbols[id]!=symbol{return fail()}
  }
  copied:=*saved
  copied.program=next.Program;copied.bindings=next;copied.instance=freshInstance
  copied.roots=slices.Clone(saved.roots)
  copied.rootSnapshots=slices.Clone(saved.rootSnapshots)
  for k,row:=range copied.rootSnapshots{
   copied.rootSnapshots[k].nodes=slices.Clone(row.nodes)
   copied.rootSnapshots[k].syntax=bytes.Clone(row.syntax)
  }
  copied.body=typedIRInterfaceInventoryCloneBody(&saved.body)
  copied.symbols=maps.Clone(saved.symbols)
  copied.sites=map[IRValueID]typedIRLoweredReceiverSite{}
  for value,row:=range saved.sites{
   at:=row.position
   if value==0||row.value!=value||row.expression==nil||row.selector==nil||ast.Unparen(row.expression)!=row.selector||
      row.ref.ReceiverBase==nil||row.selector.X!=row.ref.ReceiverBase||source.Info.Selections[row.selector]!=row.ref.Selection||
      at.block==0||int(at.block)>=len(f.Blocks)||at.index<0||at.index>=len(f.Blocks[at.block].Instrs){return fail()}
   op:=f.Blocks[at.block].Instrs[at.index]
   if op.Op!=IRMethodRef||len(op.Results)!=1||op.Results[0]!=value||len(op.Inputs)!=1||op.Inputs[0]!=row.receiver{return fail()}
   snapshot:=row.source
   objects,selections:=typedIRLoweredReceiverSourceObjects(source.Info,row.ref.ReceiverBase)
   syntax,metadata,ok:=typedIRLoweredReceiverSyntax(old.Program,source.Info,row.ref.ReceiverBase)
   if !ok||snapshot.objects==nil||snapshot.selections==nil||len(snapshot.syntax)==0||snapshot.checked==nil||
      !maps.Equal(objects,snapshot.objects)||!maps.Equal(selections,snapshot.selections)||
      !bytes.Equal(syntax,snapshot.syntax)||!maps.Equal(metadata,snapshot.checked){return fail()}
   row.ref=typedIRMethodSiteCloneRef(row.ref)
   row.source=cloneSource(snapshot)
   if row.operand.sampled!=0{
    if row.operand.sampled!=row.receiver||row.operand.selector!=row.expression||row.operand.expression!=row.ref.ReceiverBase||
       !maps.Equal(row.operand.objects,snapshot.objects)||!maps.Equal(row.operand.selections,snapshot.selections)||
       !bytes.Equal(row.operand.syntax,snapshot.syntax)||!maps.Equal(row.operand.checked,snapshot.checked){return fail()}
    // Where an independently proved actual original operand exists,
    // preserve its separately real root geometry and share only the
    // new fork's immutable source snapshot storage.
    row.operand.objects=row.source.objects;row.operand.selections=row.source.selections
    row.operand.syntax=row.source.syntax;row.operand.checked=row.source.checked
   }else{
    row.operand.objects=maps.Clone(row.operand.objects);row.operand.selections=maps.Clone(row.operand.selections)
    row.operand.syntax=bytes.Clone(row.operand.syntax);row.operand.checked=maps.Clone(row.operand.checked)
   }
   copied.sites[value]=row
  }
  result[f]=&copied
 }
 return result,true
}

// Rejoin the actual original source operand (not merely a same-span
// result) to the independently original checked lowering transaction.
// Only this real same-block boundary is supplied to the generic
// physical operand/event verifier. Cross-block source operands retain
// their separate exact structural CFG proof.
func typedIRCheckedOriginalLoweredReceiverOperand(ix *typedIRStaticCallableIndex,selected ast.Expr,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition)(typedIRLoweredReceiverOperand,bool){
 fail:=func()(typedIRLoweredReceiverOperand,bool){return typedIRLoweredReceiverOperand{},false}
 if !typedIRCheckedLoweredReceiverChronology(ix,selected,ref,ctor,formation){return fail()}
 seen:=ix.bindings.receiverChronology[ix.f].sites[ctor.Results[0]].operand
 if seen.expression!=ref.ReceiverBase||seen.selector!=selected||seen.sampled!=ctor.Inputs[0]||
    seen.begin.block!=formation.block||seen.begin.index<0||seen.begin.index>=formation.index||
    !typedIRMethodSiteIdentical(seen.typ,ref.DeclaredReceiver){return fail()}
 expr:=seen.expression;source:=ix.base.source
 // The common chronology check already verifies the same exact
 // snapshot retained by this original-root row. Independently
 // retain the original Value/Place, actual type and geometry below.
 checked:=source.Info.TypeOf(ast.Unparen(expr));if checked==nil{return fail()}
 actual,err:=ix.bindings.Graph.ActualType(ix.f.Instance,checked)
 if err!=nil||!typedIRMethodSiteIdentical(actual,seen.typ)||
    source.Info.Types[ast.Unparen(expr)].Addressable()!=seen.addressable{return fail()}
 sample,ok:=ix.producer(seen.sampled);at:=ix.positions[seen.sampled]
 if !ok||at.block!=formation.block||at.index<seen.begin.index||at.index+1!=formation.index||
    len(sample.Results)!=1||sample.Results[0]!=seen.sampled||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(ix.p,ix.f,seen.sampled),seen.typ){return fail()}
 originalSpan:=func(span IRSpan)bool{return span.File!=0&&(span==ix.p.SpanNode(expr)||span==ix.p.SpanNode(ast.Unparen(expr)))}
 if seen.addressable{
  if seen.place==0||seen.value!=0||int(seen.place)>=len(ix.f.Places)||sample.Op!=IRLoad||
     !typedIRRetainedPlainLocalEffect(sample)||sample.Symbol!=0||len(sample.Inputs)!=0||len(sample.Places)!=1||
     sample.Places[0]!=seen.place||sample.Span!=ctor.Span||
     !typedIRMethodSiteIdentical(typedIRMethodSiteType(ix.p,sample.Type),seen.typ){return fail()}
  place:=ix.f.Places[seen.place]
  if place.ID!=seen.place||!originalSpan(place.Span)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(ix.p,place.Type),seen.typ){return fail()}
 }else if seen.place!=0||seen.value!=seen.sampled||!originalSpan(sample.Span){return fail()}
 return seen,true
}
