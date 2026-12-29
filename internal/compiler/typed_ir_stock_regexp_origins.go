package compiler

// Bounded finite string origins for checked ordinary command graphs.
// This utility supplies only finite raw string origins, not stock or emitter authority. It borrows the current typed parent-origin graph shape and
// exact ordinary direct-call/source rejoin, with a bounded raw-byte lattice.
import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "sort"
)

type stringOriginNode struct {
 f *IRFunction
 value IRValueID
 slot IRSymbolID
 result bool
}
type stringOriginRow struct {
 strings map[string]bool
 top bool
}
type stringOriginEdge struct { dst,a,b stringOriginNode } // b zero means copy
type stringOriginGraph struct {
 rows map[stringOriginNode]*stringOriginRow
 edges []stringOriginEdge
 work int
 exhausted bool
}
const stringOriginMax=64
const stringOriginMaxBytes=4096
const stringOriginWork=250000
// Charge the same bounded edge, product and insertion work in a fixed
// order, refusing before an additional charged operation exceeds the cap.
func(g *stringOriginGraph) charge()bool{
 if g.exhausted||g.work>=stringOriginWork{g.exhausted=true;return false}
 g.work++;return true
}
func stringOriginSorted(r *stringOriginRow)[]string{
 out:=make([]string,0,len(r.strings))
 for s:=range r.strings{out=append(out,s)}
 sort.Strings(out);return out
}
func(g *stringOriginGraph) insert(n stringOriginNode,s string)bool{
 r:=g.rows[n];if r==nil||r.top||r.strings[s]{return false}
 if !g.charge(){return false}
 if len(s)>stringOriginMaxBytes||len(r.strings)>=stringOriginMax{
  r.top=true;return true
 }
 r.strings[s]=true;return true
}
func(g *stringOriginGraph) solve()bool{
 if g.exhausted||g.work>stringOriginWork{return false}
 pass:=func()bool{
  for {
   changed:=false
   for _,e:=range g.edges{
    d,a:=g.rows[e.dst],g.rows[e.a];if d==nil||a==nil{return false}
    if !g.charge(){return false}
    if d.top{continue}
    if a.top{d.top=true;changed=true;continue}
    if e.b==(stringOriginNode{}){
     for _,s:=range stringOriginSorted(a){if g.insert(e.dst,s){changed=true};if g.exhausted{return false}}
    }else{
     b:=g.rows[e.b];if b==nil{return false}
     if b.top{d.top=true;changed=true;continue}
     // Snapshots also close the self/alias case: inserting in a
     // destination must not change the current edge's input iteration.
     // Each input snapshot is bounded by stringOriginMax.
     left,right:=stringOriginSorted(a),stringOriginSorted(b)
     for _,x:=range left{for _,y:=range right{
      if !g.charge(){return false}
      if len(x)+len(y)>stringOriginMaxBytes{
       if !d.top{d.top=true;changed=true};continue
      }
      if g.insert(e.dst,x+y){changed=true};if g.exhausted{return false}
     }}
    }
   }
   if !changed{return true}
  }
 }
 if !pass(){return false}
 // An unseeded component never proves an impossible runtime string.
 for _,r:=range g.rows{if len(r.strings)==0{r.top=true}}
 return pass()
}
func(g *stringOriginGraph) values(n stringOriginNode)([]string,bool){
 if g==nil||g.exhausted{return nil,false}
 r:=g.rows[n];if r==nil||r.top||len(r.strings)==0{return nil,false}
 return stringOriginSorted(r),true
}

// All source string assignment and return rows and direct helper calls
// are independently rejoined. The graph deliberately loses correlations
// between branch paths and call sites and conservatively seeds local zero.
func prepareTypedIRFiniteStringOrigins(p *IRProgram,b *typedIRInstanceBindings,stock *typedIRRegexpProvider)*stringOriginGraph{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||p.Entry==0||len(p.Packages)!=2||len(p.TestRoots)!=0||
 p.archiveSource!=nil||p.manualPlan!=nil||p.externalPlan!=nil||p.ownedV7!=nil||p.externalManualProvider!=nil||
 p.checkSourceSnapshot()!=nil||verifyTypedIR(p)!=nil{return nil}
 src:=p.SourcePackage(1);if src==nil||src.Type==nil||src.Info==nil||!src.Type.Complete(){return nil}
 if stock==nil{if len(src.Type.Imports())!=0{return nil}
 }else if stock.program!=p||stock.bindings!=b||stock.owner==nil||len(src.Type.Imports())!=1||src.Type.Imports()[0]!=stock.owner.pkg{return nil}
 g:=&stringOriginGraph{rows:map[stringOriginNode]*stringOriginRow{}}
 // Bound actual source/physical observation as well as lattice work.
 // The existing exact expression lookup uses one reusable file index.
 sourceNodes,operationRows:=0,0
 files:=newTypedIRRecursiveMethodFileIndex(p)
 add:=func(n stringOriginNode)bool{
  if g.rows[n]!=nil{return false};g.rows[n]=&stringOriginRow{strings:map[string]bool{}};return len(g.rows)<=4096
 }
 exactString:=func(t types.Type)bool{return t!=nil&&types.Identical(types.Default(t),types.Typ[types.String])}
 typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
 value:=func(f *IRFunction,v IRValueID)stringOriginNode{return stringOriginNode{f:f,value:v}}
 slot:=func(f *IRFunction,s IRSymbolID)stringOriginNode{return stringOriginNode{f:f,slot:s}}
 result:=func(f *IRFunction)stringOriginNode{return stringOriginNode{f:f,result:true}}
 edge:=func(dst,a,other stringOriginNode)bool{
  if g.rows[dst]==nil||g.rows[a]==nil||other!=(stringOriginNode{})&&g.rows[other]==nil{return false}
  if len(g.edges)>=8192{return false};g.edges=append(g.edges,stringOriginEdge{dst,a,other});return true
 }
 plans:=map[*IRFunction]*types.Signature{}
 objects:=map[types.Object]*IRFunction{}
 for _,f:=range p.Functions{
  if f==nil||p.Function(f.Symbol)!=f||f.Package!=1||f.Closure!=0||f.Receiver!=0||len(f.Captures)+len(f.CapturedCells)!=0||f.ManualAdapter!=0{return nil}
  if f.InitOwner { // only the ordinary synthetic empty local package initializer
   if len(f.Params)+len(f.Results)+len(f.Locals)!=0{return nil}
   for _,bl:=range f.Blocks[1:]{if len(bl.Instrs)!=0||bl.Term.Kind!=IRReturn&&bl.Term.Kind!=IRJump{return nil}}
   continue
  }
  inst:=b.Graph.Instance(f.Instance)
  if inst==nil||inst.External||inst.InitOwner||inst.Decl==nil||inst.Decl!=f.Decl||f.Body!=f.Decl.Body||
   inst.Origin==nil||src.Info.Defs[f.Decl.Name]!=inst.Origin||inst.Signature==nil||
   b.functions[f.Instance]!=f.Symbol||objects[inst.Origin]!=nil{return nil}
  sig:=inst.Signature
  if sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.Params().Len()!=len(f.Params)||sig.Results().Len()!=len(f.Results)||len(f.Results)>1{return nil}
  plans[f]=sig;objects[inst.Origin]=f
  for _,ids:=range [][]IRSymbolID{f.Params,f.Locals}{
   for _,id:=range ids{
    if id==0||int(id)>=len(p.Symbols){return nil};s:=p.Symbols[id]
    if !exactString(typ(s.Type)){continue}
    ob,ok:=s.Object.(*types.Var)
    if !ok||s.ID!=id||s.Kind!=IRSymbolVar||s.Global||s.External||s.Package!=f.Package||
     !types.Identical(typ(s.Type),ob.Type())||b.locals[f.Instance][ob]!=id||!add(slot(f,id)){return nil}
   }
  }
  for _,id:=range f.Locals{n:=slot(f,id);if g.rows[n]!=nil{g.insert(n,"")}}
  for j,id:=range f.Params{
   if exactString(sig.Params().At(j).Type())&&(g.rows[slot(f,id)]==nil||p.Symbols[id].Object!=sig.Params().At(j)){return nil}
  }
  if sig.Results().Len()==1&&exactString(sig.Results().At(0).Type()){
   if sig.Results().At(0).Name()!=""||!add(result(f)){return nil}
  }
  for j,v:=range f.Values[1:]{
   if v.ID!=IRValueID(j+1)||typ(v.Type)==nil{return nil}
   if exactString(typ(v.Type))&&!add(value(f,v.ID)){return nil}
  }
  // No global/alternate/projected storage may masquerade as a tracked local.
  for _,pl:=range f.Places[1:]{
   n:=slot(f,pl.Symbol);if g.rows[n]!=nil&&(pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||p.Symbols[pl.Symbol].Type!=pl.Type){return nil}
   if pl.Parent!=0&&int(pl.Parent)<len(f.Places)&&g.rows[slot(f,f.Places[pl.Parent].Symbol)]!=nil{return nil}
  }
 }
 if len(plans)==0||plans[p.Function(p.Entry)]==nil{return nil}
 // Edge discovery order is part of the bounded closure proof. Use
 // actual canonical physical function symbols, not Go map iteration.
 ordered:=make([]*IRFunction,0,len(plans))
 for f:=range plans{ordered=append(ordered,f)}
 sort.Slice(ordered,func(i,j int)bool{return ordered[i].Symbol<ordered[j].Symbol})
 incoming:=map[*IRFunction]int{}
 producers:=map[stringOriginNode]int{}
 for _,f:=range ordered{
  stores:=map[IRSpan]*ast.AssignStmt{}
  declarations:=map[IRSpan]*ast.AssignStmt{}
  returns:=map[IRSpan]*ast.ReturnStmt{}
  callsites:=map[IRSpan]*ast.CallExpr{}
  callableUses:=map[*ast.Ident]bool{}
  stockSites:=map[IRSpan]*ast.CallExpr{}
  bad:=false
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if bad{return false}
   if n!=nil{sourceNodes++;if sourceNodes>8192{bad=true;return false}}
   switch x:=n.(type){
   case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:bad=true;return false
   case *ast.ValueSpec:
    for _,id:=range x.Names{if exactString(src.Info.TypeOf(id)){bad=true;return false}}
   case *ast.AssignStmt:
    stringDest:=false
    for _,dst:=range x.Lhs{if exactString(src.Info.TypeOf(dst)){stringDest=true}}
    if stringDest{
     if len(x.Lhs)!=1||len(x.Rhs)!=1||(x.Tok!=token.ASSIGN&&x.Tok!=token.DEFINE){bad=true;return false}
     id,ok:=ast.Unparen(x.Lhs[0]).(*ast.Ident);if !ok||id.Name=="_"{bad=true;return false}
     ob:=src.Info.Uses[id];if x.Tok==token.DEFINE{ob=src.Info.Defs[id]}
     v,ok:=ob.(*types.Var);if !ok||g.rows[slot(f,b.locals[f.Instance][v])]==nil{bad=true;return false}
     sp:=p.SpanNode(x);if stores[sp]!=nil{bad=true;return false};stores[sp]=x
     if x.Tok==token.DEFINE{declarations[sp]=x}
    }
   case *ast.ReturnStmt:
    if g.rows[result(f)]!=nil{
     if len(x.Results)!=1{bad=true;return false};sp:=p.SpanNode(x);if returns[sp]!=nil{bad=true;return false};returns[sp]=x
    }
   case *ast.CallExpr:
    if stock!=nil{
     sp:=p.SpanNode(x)
     if site:=stock.site(f,sp);site!=nil{
      if site.call!=x||stockSites[sp]!=nil{bad=true;return false};stockSites[sp]=x
      return true
     }
    }
    id,ok:=ast.Unparen(x.Fun).(*ast.Ident);if !ok{return true}
    if fn,ok:=src.Info.Uses[id].(*types.Func);ok{
     if objects[fn]==nil{bad=true;return false}
     sp:=p.SpanNode(x);if callsites[sp]!=nil{bad=true;return false};callsites[sp]=x;callableUses[id]=true
    }
   }
   return true
  })
  if bad{return nil}
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if id,ok:=n.(*ast.Ident);ok{
    if fn,ok:=src.Info.Uses[id].(*types.Func);ok&&objects[fn]!=nil&&!callableUses[id]{bad=true;return false}
   };return !bad
  })
  if bad{return nil}
  exprValue:=func(id IRValueID,e ast.Expr)bool{
   if g.rows[value(f,id)]==nil||id==0||int(id)>=len(f.Values){return false}
   e=ast.Unparen(e);v:=f.Values[id]
   return v.Span==p.SpanNode(e)&&exactString(src.Info.TypeOf(e))&&exactString(typ(v.Type))
  }
  place:=func(id IRPlaceID)(stringOriginNode,bool){
   if id==0||int(id)>=len(f.Places){return stringOriginNode{},false};pl:=f.Places[id]
   n:=slot(f,pl.Symbol)
   return n,g.rows[n]!=nil&&pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&p.Symbols[pl.Symbol].Type==pl.Type
  }
  for _,bl:=range f.Blocks[1:]{
   if bl.Term.Kind==IRReturn&&g.rows[result(f)]!=nil{
    r:=returns[bl.Term.Span]
    if r==nil||bl.Term.UseResultSlots||len(bl.Term.Inputs)!=1||!exprValue(bl.Term.Inputs[0],r.Results[0])||!edge(result(f),value(f,bl.Term.Inputs[0]),stringOriginNode{}){return nil}
    delete(returns,bl.Term.Span)
   }
   for _,i:=range bl.Instrs{
    operationRows++;if operationRows>8192{return nil}
    if n:=slot(f,i.Symbol);g.rows[n]!=nil{
     // A copied storage reset of a formal must not evade the origin
     // census. Only the exact source short-local declaration is allowed.
     a:=declarations[i.Span]
     if i.Op!=IRDeclare||a==nil||len(i.Inputs)+len(i.Results)+len(i.Places)!=0||i.Type!=p.Symbols[n.slot].Type||
      !typedIRReadableInstructionMetadata(i){return nil}
     id,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident);if !ok||src.Info.Defs[id]!=p.Symbols[n.slot].Object{return nil}
     for _,param:=range f.Params{if param==n.slot{return nil}}
     delete(declarations,i.Span)
    }
    var out []stringOriginNode
    for _,id:=range i.Results{n:=value(f,id);if g.rows[n]!=nil{producers[n]++;out=append(out,n)}}
    for _,id:=range i.Places{
     if n,ok:=place(id);ok&&g.rows[n]!=nil&&i.Op!=IRLoad&&i.Op!=IRStore{return nil}
     if id==0||int(id)>=len(f.Places){return nil}
     pl:=f.Places[id];if pl.Parent!=0{if _,ok:=place(pl.Parent);ok{return nil}}
    }
    if i.Callee!=0||i.Op==IRFuncRef||i.Op==IRMethodRef||i.Op==IRCallInterface||i.Op==IRMakeClosure||i.Op==IRDefer||i.Op==IRGo||i.Op==IRGoClosure||i.Op==IRGoIndirect||i.Op==IRGoMethod||i.Op==IRRangeFuncCall{return nil}
    single:=len(out)==1&&len(i.Results)==1
    if i.Op==IRCall{
     if stock!=nil{
      if site:=stock.site(f,i.Span);site!=nil{
       if !site.sameInstruction(i)||stockSites[i.Span]!=site.call{return nil}
       delete(stockSites,i.Span)
       for _,n:=range out{g.rows[n].top=true} // arbitrary replacement data cannot authorize patterns
       continue
      }
     }
     if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return nil}
     if p.Symbols[i.Symbol].Kind==IRSymbolBuiltin{
      // String is immutable. No opaque/user callable can receive an
      // address-taken string slot; known print/len consume copies only.
      obj:=p.Symbols[i.Symbol].Object
      if len(out)!=0||obj!=types.Universe.Lookup("println")&&obj!=types.Universe.Lookup("print")&&obj!=types.Universe.Lookup("len"){return nil}
      continue
     }
     target,ok:=typedIRParentDirectTarget(b,f,i);call:=callsites[i.Span]
     if !ok||target==nil||plans[target]==nil||call==nil||len(call.Args)!=len(i.Inputs)||len(target.Params)!=len(i.Inputs){return nil}
     id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||objects[src.Info.Uses[id]]!=target{return nil}
     delete(callsites,i.Span);incoming[target]++
     for j,pid:=range target.Params{
      dst:=slot(target,pid);if g.rows[dst]!=nil{
       if !exprValue(i.Inputs[j],call.Args[j])||!edge(dst,value(f,i.Inputs[j]),stringOriginNode{}){return nil}
      }
     }
     if single{
      if !exprValue(i.Results[0],call)||!edge(out[0],result(target),stringOriginNode{}){return nil}
     }else if len(out)!=0{return nil}
     continue
    }
    if i.Op==IRStore{
     if len(i.Places)!=1||len(i.Inputs)!=1{return nil}
     n,ok:=place(i.Places[0]);if !ok{
      if g.rows[value(f,i.Inputs[0])]!=nil{return nil};continue
     }
     a:=stores[i.Span];if a==nil||!exprValue(i.Inputs[0],a.Rhs[0]){return nil}
     lhs,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident);if !ok{return nil}
     ob:=src.Info.Uses[lhs];if a.Tok==token.DEFINE{ob=src.Info.Defs[lhs]}
     if p.Symbols[n.slot].Object!=ob||f.Places[i.Places[0]].Span!=p.SpanNode(lhs)||!edge(n,value(f,i.Inputs[0]),stringOriginNode{}){return nil}
     delete(stores,i.Span);continue
    }
    if len(out)==0 {continue}
    if !single{return nil}
    n:=out[0]
    if i.Span!=f.Values[n.value].Span||i.Type!=f.Values[n.value].Type||!typedIRReadableInstructionMetadata(i){return nil}
    expr,owner,_,ok:=typedIRWorkerLocalSourceWithFileIndex(b,f,i.Span,func(e ast.Expr)bool{return exactString(src.Info.TypeOf(e))},files)
    if !ok||owner!=src||expr==nil{return nil}
    switch i.Op{
    case IRConst:
     c:=src.Info.Types[expr].Value
     if len(i.Inputs)+len(i.Places)!=0||c==nil||i.Constant==nil||c.Kind()!=constant.String||i.Constant.Kind()!=constant.String||constant.StringVal(c)!=constant.StringVal(i.Constant){return nil}
     g.insert(n,constant.StringVal(c))
    case IRLoad:
     if len(i.Inputs)!=0||len(i.Places)!=1{return nil}
     s,ok:=place(i.Places[0]);id,yes:=expr.(*ast.Ident)
     if !ok {
      if stock==nil{return nil};g.rows[n].top=true
     }else if !yes||src.Info.Uses[id]!=p.Symbols[s.slot].Object||!edge(n,s,stringOriginNode{}){return nil}
    case IRBinary:
     x,ok:=expr.(*ast.BinaryExpr)
     if !ok||x.Op!=token.ADD||i.Token!=token.ADD||len(i.Inputs)!=2||len(i.Places)!=0||
      !exprValue(i.Inputs[0],x.X)||!exprValue(i.Inputs[1],x.Y)||!edge(n,value(f,i.Inputs[0]),value(f,i.Inputs[1])){return nil}
    default:
     if stock==nil{return nil}
     // The ordinary checker owns data operations; arbitrary string
     // data remains Top through every reaching pattern edge.
     g.rows[n].top=true
    }
   }
  }
  if len(stores)+len(declarations)+len(returns)+len(callsites)+len(stockSites)!=0{return nil}
 }
 for _,f:=range ordered{
  if f.Symbol!=p.Entry&&incoming[f]==0{return nil}
  if f.Symbol==p.Entry{for _,id:=range f.Params{if g.rows[slot(f,id)]!=nil{return nil}}}
 }
 for n:=range g.rows{if n.value!=0&&producers[n]!=1{return nil}}
 if !g.solve(){return nil};return g
}
