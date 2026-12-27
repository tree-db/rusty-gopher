package compiler

import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "strings"
)

// A presentation-only source local declaration. One original scalar
// IRDeclare can become its ordinary Rust let at that exact instruction;
// all real zero initialization, stores, and uses remain where they were.
type typedIRReadableLocalSlotBinding struct{
 block IRBlockID
 instruction int
 span IRSpan
 typ IRTypeID
 count,uses int
 eligible,prepared,declared bool
 rustType,zero string
}
type typedIRReadableLocalSlotCapture struct{
 id IRSymbolID
 count int
 invalid bool
 name,baseline string
}
type typedIRReadableLocalSlotPlan struct{
 owner *IRFunction
 bindings map[IRSymbolID]*typedIRReadableLocalSlotBinding
 active *typedIRReadableLocalSlotCapture
}
type typedIRReadableLocalPreludeRow struct{
 id IRSymbolID
 text string // original emitted row; an eligible prepared slot is deferred
}

func typedIRReadableLocalDeclareShape(op IRInstr)bool{
 return op.Op==IRDeclare&&op.Symbol!=0&&op.Type!=0&&len(op.Results)==0&&len(op.Inputs)==0&&len(op.Places)==0&&
  op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==0&&op.DeclaringReceiver==0&&len(op.FieldPath)==0&&
  !op.Spread&&!op.Ellipsis&&op.BoundMask==0&&len(op.CompositeKeys)==0&&len(op.SelectCases)==0&&!op.SelectDefault&&
  op.Token==token.ILLEGAL&&op.Constant==nil&&op.Index==0
}

// The exact checked binding map and original source-definition sites
// identify actual explicit local vars and newly declared := names.
// No synthetic or inferred slot declaration is admitted.
func typedIRReadableLocalSlotSources(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan)map[IRSymbolID]*typedIRReadableLocalSlotBinding{
 if p==nil||fn==nil||owner==nil||owner.program!=p||owner.bindings==nil||owner.bindings.Program!=p||
  owner.bindings.Graph==nil||owner.bindings.functions[fn.Instance]!=fn.Symbol||
  fn.Decl==nil||fn.Body==nil||fn.Decl.Body!=fn.Body||owner.declarations[fn.Decl]!=fn.File{return nil}
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Info==nil||pkg.Type==nil{return nil}
 actual:=owner.bindings.Graph.Instance(fn.Instance)
 if actual==nil||actual.Decl!=fn.Decl||actual.Package!=pkg{return nil}
 excluded:=map[IRSymbolID]bool{}
 for _,group:=range [][]IRSymbolID{fn.Params,fn.Results,fn.Captures,fn.CapturedCells,{fn.Receiver}}{
  for _,id:=range group{excluded[id]=true}
 }
 candidates:=make(map[*types.Var]IRSymbolID)
 for _,id:=range fn.Locals{
  if id==0||int(id)>=len(p.Symbols)||excluded[id]{continue}
  s:=p.Symbols[id]
  object,ok:=s.Object.(*types.Var)
  if !ok||object==nil||object.Name()==""||object.Name()=="_"||object.Pkg()!=pkg.Type||object.Parent()==pkg.Type.Scope()||
   s.ID!=id||s.Kind!=IRSymbolVar||s.Global||s.External||s.Package!=fn.Package||
   !typedIRReadableScalarType(p,s.Type)||owner.bindings.locals[fn.Instance][object]!=id{continue}
  if old:=candidates[object];old!=0&&old!=id{return nil}
  candidates[object]=id
 }
 if len(candidates)==0{return nil}
 rows:=make(map[IRSymbolID]*typedIRReadableLocalSlotBinding)
 record:=func(ident *ast.Ident,node ast.Node){
  object,ok:=pkg.Info.Defs[ident].(*types.Var)
  if !ok{return}
  id:=candidates[object]
  if id==0{return}
  if _,duplicate:=rows[id];duplicate{rows[id]=nil;return}
  s:=p.Symbols[id]
  if ident.Pos()!=object.Pos()||s.Span!=p.Span(fn.File,ident)||s.Name!=ident.Name||
   !types.Identical(p.Types[s.Type].Go,object.Type()){rows[id]=nil;return}
  rows[id]=&typedIRReadableLocalSlotBinding{span:p.Span(fn.File,node),typ:s.Type,eligible:true}
 }
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  switch node:=n.(type){
  case *ast.FuncLit:return false
  case *ast.AssignStmt:
   if node.Tok==token.DEFINE{
    for _,left:=range node.Lhs{
     if ident,ok:=ast.Unparen(left).(*ast.Ident);ok{record(ident,node)}
    }
   }
  case *ast.ValueSpec:
   for _,ident:=range node.Names{record(ident,node)}
  }
  return true
 })
 for id,row:=range rows{if row==nil{delete(rows,id)}}
 return rows
}

func planTypedIRReadableLocalSlots(p *IRProgram,fn *IRFunction,owner *typedIRReadableModulePlan,region *typedIRReadableRegionPlan)*typedIRReadableLocalSlotPlan{
 if p==nil||fn==nil||region==nil||region.program!=p||region.owner!=fn||region.moduleOwner!=owner||region.dominators==nil{return nil}
 dom:=region.dominators
 if len(dom.up)==0||len(dom.depth)!=len(fn.Blocks)+1{return nil}
 for _,level:=range dom.up{if len(level)!=len(dom.depth){return nil}}
 rows:=typedIRReadableLocalSlotSources(p,fn,owner)
 if len(rows)==0{return nil}
 scopes,blockScope,blockEvent,ok:=typedIRReadableSSAScopes(fn,region)
 if !ok{return nil}
 // Census the one physical checked declaration before considering any
 // uses. A second declaration of that slot is not one lexical lifetime.
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   if op.Op==IRDeclare{
    if row:=rows[op.Symbol];row!=nil{
     row.count++
     if row.count!=1||op.Span!=row.span||op.Type!=row.typ||!typedIRReadableLocalDeclareShape(op){row.eligible=false}
     row.block,row.instruction=block.ID,index
    }
    for _,place:=range op.Places{
     if place==0||int(place)>=len(fn.Places){return nil}
     if row:=rows[fn.Places[place].Symbol];row!=nil{row.eligible=false}
    }
   }
  }
 }
 for id,row:=range rows{
  if !row.eligible||row.count!=1||row.block==0{delete(rows,id)}
 }
 // A scalar direct-call input is an already sampled SSA value. It has
 // no hidden local place use. All remaining local accesses in the
 // authenticated region are the actual explicit places/zero symbols.
 use:=func(id IRSymbolID,block IRBlockID,index int){
  row:=rows[id]
  if row==nil||!row.eligible{return}
  row.uses++
  d,u:=scopes[blockScope[row.block]],scopes[blockScope[block]]
  if dom.lca(row.block,block)!=row.block||d.start>u.start||u.end>d.end||
   blockEvent[row.block]>blockEvent[block]||row.block==block&&row.instruction>=index{row.eligible=false}
 }
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   if op.Op!=IRDeclare&&op.Symbol!=0{
    if row:=rows[op.Symbol];row!=nil{
     if op.Op!=IRZero{row.eligible=false}else{use(op.Symbol,block.ID,index)}
    }
   }
   for _,id:=range op.Places{
    if id==0||int(id)>=len(fn.Places){return nil}
    place:=fn.Places[id]
    if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{return nil}
    use(place.Symbol,block.ID,index)
   }
  }
 }
 for id,row:=range rows{if !row.eligible||row.uses==0{delete(rows,id)}}
 if len(rows)==0{return nil}
 return &typedIRReadableLocalSlotPlan{owner:fn,bindings:rows}
}

// Removing an otherwise unused predeclaration may not remove an
// effectful zero constructor or a destructor-bearing local carrier.
func typedIRReadableLocalPureZero(rt,zero string)bool{
 switch rt{
 case "bool":return zero=="false"
 case "i8","i16","i32","i64","u8","u16","u32","u64":return zero=="0"
 }
 return false
}
func(p *typedIRReadableLocalSlotPlan) prepare(id IRSymbolID,rt,zero string)bool{
 if p==nil{return false}
 row:=p.bindings[id]
 if row==nil||row.prepared||!typedIRReadableLocalPureZero(rt,zero){return false}
 row.rustType,row.zero,row.prepared=rt,zero,true
 return true
}
func(p *typedIRReadableLocalSlotPlan) matches(fn *IRFunction,block IRBlockID,index int,op IRInstr,id IRSymbolID)bool{
 if p==nil||fn!=p.owner||block==0||int(block)>=len(fn.Blocks)||index<0||index>=len(fn.Blocks[block].Instrs){return false}
 row:=p.bindings[id]
 actual:=fn.Blocks[block].Instrs[index]
 return row!=nil&&row.prepared&&row.eligible&&row.block==block&&row.instruction==index&&row.span==op.Span&&row.typ==op.Type&&
  op.Symbol==id&&actual.Symbol==id&&actual.Span==op.Span&&actual.Type==op.Type&&
  typedIRReadableLocalDeclareShape(op)&&typedIRReadableLocalDeclareShape(actual)
}
func(p *typedIRReadableLocalSlotPlan) begin(fn *IRFunction,block IRBlockID,index int,op IRInstr){
 p.active=nil
 id:=op.Symbol
 if !p.matches(fn,block,index,op,id)||p.bindings[id].declared{return}
 p.active=&typedIRReadableLocalSlotCapture{id:id}
}
func(p *typedIRReadableLocalSlotPlan) observe(fn *IRFunction,block IRBlockID,index int,op IRInstr,name,zero,baseline string){
 if p.active==nil{return}
 c:=p.active
 c.count++
 if c.count!=1||!p.matches(fn,block,index,op,c.id)||zero!=p.bindings[c.id].zero||
  name==""||baseline!=name+" = "+zero+";\n"{
  c.invalid=true
  return
 }
 c.name,c.baseline=name,baseline
}
func(p *typedIRReadableLocalSlotPlan) finish(fn *IRFunction,block IRBlockID,index int,op IRInstr,baseline string)string{
 c:=p.active
 p.active=nil
 if c==nil||c.invalid||c.count!=1||!p.matches(fn,block,index,op,c.id)||
  p.bindings[c.id].declared||baseline!=c.baseline{return baseline}
 row:=p.bindings[c.id]
 row.declared=true
 return fmt.Sprintf("let mut %s: %s = %s;\n",c.name,row.rustType,row.zero)
}

// The typed prefix/body segments are assembled once. Only retained
// deferred rows allocate their original local occurrence at this stage;
// a removed prelude never issues an orphan template marker.
func(p *typedIRReadableLocalSlotPlan) assemble(raw string,start int,rows []typedIRReadableLocalPreludeRow,name func(IRSymbolID)string)(string,error){
 if p==nil||p.active!=nil||start<0||start>len(raw)||name==nil{return "",fmt.Errorf("invalid readable local slot prelude custody")}
 var out strings.Builder
 out.WriteString(raw[:start])
 seen:=make(map[IRSymbolID]bool)
 for _,entry:=range rows{
  if entry.id==0||seen[entry.id]{return "",fmt.Errorf("duplicate or missing readable local prelude row")}
  seen[entry.id]=true
  row:=p.bindings[entry.id]
  if row!=nil&&row.prepared{
   if entry.text!=""{return "",fmt.Errorf("unexpected materialized readable local candidate")}
   if !row.declared{fmt.Fprintf(&out,"let mut %s: %s = %s;\n",name(entry.id),row.rustType,row.zero)}
  }else{
   if entry.text==""{return "",fmt.Errorf("missing original readable local prelude row")}
   out.WriteString(entry.text)
  }
 }
 for id,row:=range p.bindings{if row.prepared&&!seen[id]{return "",fmt.Errorf("missing prepared readable local slot row")}}
 out.WriteString(raw[start:])
 return out.String(),nil
}
