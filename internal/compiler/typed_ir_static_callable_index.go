package compiler

import (
 "go/ast"
 "reflect"
)

// Reuse the checked file/frame index used by the ordinary recursive
// immediate-method proof. Add only the physical producer positions and
// CFG reachability needed by the existing static callable edge check.
// This index is local to one immutable planning transaction.
type typedIRStaticCallableIndex struct{
 bindings *typedIRInstanceBindings
 p *IRProgram
 f *IRFunction
 base *typedIRRecursiveMethodIndex
 definitions map[IRValueID]int
 positions map[IRValueID]typedIRStaticCallablePosition
 reachable map[IRBlockID]bool
 domination map[[2]IRBlockID]bool
 explicitOrigins *typedIRExplicitOriginFlow
 explicitOriginsAttempted bool
 argumentEventOccurrences map[IRSpan][]typedIRStaticCallablePosition
 sourceChronology []typedIRCheckedSourceOccurrence // immutable indexed actual rows/terminators
 sourceChronologyBuilt bool
}

func newTypedIRStaticCallableIndex(b *typedIRInstanceBindings,f *IRFunction,files *typedIRRecursiveMethodFileIndex)*typedIRStaticCallableIndex{
 if b==nil||b.Program==nil||f==nil||len(f.Blocks)<2||f.Blocks[0].ID!=0||
    len(f.Blocks[0].Instrs)!=0||len(f.Blocks[0].Term.Inputs)!=0||len(f.Blocks[0].Term.Targets)!=0{return nil}
 p:=b.Program
 base:=newTypedIRRecursiveMethodIndex(b,p,f,files)
 return newTypedIRStaticCallableIndexFromCheckedBase(b,f,base)
}

// The legacy unindexed static method edge has already authenticated
// its actual source selection and concrete body. Rejoin independently
// the original checker source roots before building the same physical
// producer/CFG index, including a real literal/range/init owner if that
// source method site belongs there. Never fabricate an ordinary frame
// or borrow an unrelated file or source root for receiver custody.
func newTypedIRBoundReceiverStaticCallableIndex(b *typedIRInstanceBindings,f *IRFunction,source *Package,parent *typedIRInstance,selector *ast.SelectorExpr)*typedIRStaticCallableIndex{
 if b==nil||b.Program==nil||b.Graph==nil||f==nil||source==nil||source.Info==nil||parent==nil||selector==nil{return nil}
 p:=b.Program
 actual,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
 owner,checkedParent:=typedIRMethodSiteSourceOwner(b,f,selector)
 if actual!=source||inst!=parent||owner!=source||checkedParent!=parent||len(roots)==0{return nil}
 span:=p.SpanNode(selector)
 if span.File==0||int(span.File)>=len(p.Files){return nil}
 file:=p.Files[span.File]
 if file.ID!=span.File||file.Package!=f.Package||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=span.File{return nil}
 files:=newTypedIRRecursiveMethodFileIndex(p)
 spans:=files.expressions(p,span.File)
 base:=newTypedIRCheckedMethodExpressionIndex(b,p,f,source,parent,spans,roots,span.File)
 return newTypedIRStaticCallableIndexFromCheckedBase(b,f,base)
}

func newTypedIRStaticCallableIndexFromCheckedBase(b *typedIRInstanceBindings,f *IRFunction,base *typedIRRecursiveMethodIndex)*typedIRStaticCallableIndex{
 if b==nil||b.Program==nil||f==nil||base==nil||base.p!=b.Program||base.f!=f||
    b.Program.Function(f.Symbol)!=f||len(f.Blocks)<2||f.Blocks[0].ID!=0||
    len(f.Blocks[0].Instrs)!=0||len(f.Blocks[0].Term.Inputs)!=0||len(f.Blocks[0].Term.Targets)!=0{return nil}
 p:=b.Program
 reachable,ok:=typedIRStaticCallableReach(f,0);if !ok{return nil}
 x:=&typedIRStaticCallableIndex{bindings:b,p:p,f:f,base:base,definitions:map[IRValueID]int{},
  positions:map[IRValueID]typedIRStaticCallablePosition{},reachable:reachable,domination:map[[2]IRBlockID]bool{}}
 for j,block:=range f.Blocks[1:]{
  if block.ID!=IRBlockID(j+1){return nil}
  for k,i:=range block.Instrs{for _,v:=range i.Results{
   if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return nil}
   x.definitions[v]++
   x.positions[v]=typedIRStaticCallablePosition{block.ID,k}
  }}
 }
 // Independent exact correspondence to the reusable producer census.
 // A frame not eligible for the existing indexed owner remains on its
 // original checked (unindexed) path.
 if len(x.definitions)!=len(base.producers){return nil}
 for v,count:=range x.definitions{
  r:=base.producers[v]
  if r.count!=count||!x.instructionAt(x.positions[v],r.instruction){return nil}
 }
 return x
}
func(x *typedIRStaticCallableIndex) matches(b *typedIRInstanceBindings,f *IRFunction)bool{
 return x!=nil&&b!=nil&&x.bindings==b&&x.p==b.Program&&x.f==f&&x.p.Function(f.Symbol)==f&&
  x.base!=nil&&x.base.p==x.p&&x.base.f==f
}
func(x *typedIRStaticCallableIndex) instructionAt(pos typedIRStaticCallablePosition,i IRInstr)bool{
 return x!=nil&&x.f!=nil&&pos.block!=0&&int(pos.block)<len(x.f.Blocks)&&x.f.Blocks[pos.block].ID==pos.block&&
  pos.index>=0&&pos.index<len(x.f.Blocks[pos.block].Instrs)&&reflect.DeepEqual(x.f.Blocks[pos.block].Instrs[pos.index],i)
}
func(x *typedIRStaticCallableIndex) producer(v IRValueID)(IRInstr,bool){
 if x==nil||x.definitions[v]!=1{return IRInstr{},false}
 r:=x.base.producers[v]
 if r.count!=1||!x.instructionAt(x.positions[v],r.instruction){return IRInstr{},false}
 return r.instruction,true
}
func(x *typedIRStaticCallableIndex) dominates(def,use typedIRStaticCallablePosition)bool{
 if x==nil||x.f==nil||def.block==0||use.block==0||!x.reachable[def.block]||!x.reachable[use.block]{return false}
 if def.block==use.block{return def.index<use.index}
 key:=[2]IRBlockID{def.block,use.block}
 if known,ok:=x.domination[key];ok{return known}
 // Exact old checked reach-with-definition-removed criterion; cache
 // only observed block pairs, not an eager quadratic dominance table.
 without,ok:=typedIRStaticCallableReach(x.f,def.block)
 result:=ok&&!without[use.block];x.domination[key]=result
 return result
}
