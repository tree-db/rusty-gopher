package compiler

import (
 "go/ast"
 "go/token"
 "go/types"
)

// Shared sampled scalar custody, not a parser or import grant. The exact
// checked []byte local/formal value is loaded immediately before the physical
// string conversion. This samples ordinary Go copy semantics at that source
// point; it does not authorize slice views, computed descriptor values,
// address-taking, captures, retained arguments, or a separate runtime owner.
func typedIRStockSampledByteStringConversion(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,frame *typedIRFormatFloatFrame,
 point typedIRFormatFloatPoint,op IRInstr,x *ast.CallExpr,v IRValueID,want types.Type,depth int,budget,last *int)bool{
 if p==nil||b==nil||b.Program!=p||f==nil||p.Function(f.Symbol)!=f||frame==nil||x==nil||
  budget==nil||last==nil||*budget<=0||depth>=32||v==0||int(v)>=len(f.Values)||
  !types.Identical(want,types.Typ[types.String])||x.Ellipsis.IsValid()||len(x.Args)!=1||
  !typedIRStockSampledIntegerOp(op,v,f.Values[v].Type,IRConvert,token.ILLEGAL,1)||op.Span!=p.SpanNode(x){return false}
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Type==nil||source.Info==nil{return false}
 fun,ok:=source.Info.Types[ast.Unparen(x.Fun)]
 if !ok||!fun.IsType()||!types.Identical(fun.Type,types.Typ[types.String])||!types.Identical(source.Info.TypeOf(x),want){return false}
 id,ok:=ast.Unparen(x.Args[0]).(*ast.Ident);if !ok{return false}
 obj,ok:=source.Info.Uses[id].(*types.Var)
 bt,typed:=source.Info.Types[id]
 bytesType:=types.NewSlice(types.Typ[types.Byte])
 if !ok||obj.Pkg()!=source.Type||obj.Parent()==source.Type.Scope()||!typed||!bt.Addressable()||
  bt.Type==nil||!types.Identical(bt.Type,bytesType)||!types.Identical(obj.Type(),bt.Type){return false}
 slot:=b.locals[f.Instance][obj];if slot==0||int(slot)>=len(p.Symbols)||f.Receiver==slot{return false}
 owned:=false
 for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{for _,s:=range group{if s==slot{owned=true}}}
 if !owned{return false}
 for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{for _,s:=range group{if s==slot{return false}}}
 symbol:=p.Symbols[slot]
 if symbol.ID!=slot||symbol.Object!=obj||symbol.Kind!=IRSymbolVar||symbol.Package!=f.Package||symbol.Global||symbol.External||
  symbol.Type==0||int(symbol.Type)>=len(p.Types)||p.Types[symbol.Type].Go==nil||!types.Identical(p.Types[symbol.Type].Go,bytesType){return false}
 arg:=op.Inputs[0]
 if arg==0||int(arg)>=len(f.Values){return false}
 load,at,ok:=frame.producer(f,arg,point)
 if !ok||at.block!=point.block||at.row+1!=point.row||at.row<=*last||
  load.Op!=IRLoad||!typedIRRetainedPlainLocalEffect(load)||load.Symbol!=0||len(load.Inputs)!=0||
  len(load.Places)!=1||len(load.Results)!=1||load.Results[0]!=arg||load.Type!=symbol.Type||
  f.Values[arg].Type!=symbol.Type||load.Span!=p.SpanNode(id){return false}
 placeID:=load.Places[0]
 if placeID==0||int(placeID)>=len(f.Places){return false}
 place:=f.Places[placeID]
 if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=slot||place.Type!=symbol.Type||
  place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||place.Span!=p.SpanNode(id){return false}
 // Reject address/indirect uses of this descriptor slot in the owning
 // frame. Ordinary stores before the sample (including assignment in a
 // selected branch) are legitimate: the observed immediate load copies
 // the then-current descriptor. No rewritten/reused argument is granted.
 related:=map[IRPlaceID]bool{}
 for _,pl:=range f.Places[1:]{if pl.Symbol==slot{if pl.Kind!=IRPlaceSymbol||pl.Type!=symbol.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return false};related[pl.ID]=true}}
 for _,pl:=range f.Places[1:]{if related[pl.Parent]{return false}}
 for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{for _,pid:=range i.Places{if related[pid]&&i.Op!=IRLoad&&i.Op!=IRStore{return false}}}}
 *budget=*budget-1
 *last=point.row
 return true
}
