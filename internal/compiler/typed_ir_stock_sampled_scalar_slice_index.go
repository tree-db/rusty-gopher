package compiler

// Checked ordinary scalar operand sampled from a direct local/formal
// slice. This is not a new indexed operation or storage lowering.
// Rejoin the actual existing IRLoad/PlaceIndex carrier and the exact
// source evaluation chronology using the same scalar sibling cursor.
// No arbitrary aggregate, map, array, string index, pointer, global,
// capture, or computed descriptor is introduced by this proof.
import (
    "go/ast"
    "go/types"
)

func typedIRStockSampledScalarSliceIndex(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,frame *typedIRFormatFloatFrame,
    point typedIRFormatFloatPoint,op IRInstr,x *ast.IndexExpr,v IRValueID,want types.Type,depth int,budget,last *int)bool{
    if p==nil||b==nil||b.Program!=p||f==nil||p.Function(f.Symbol)!=f||frame==nil||x==nil||want==nil||
        budget==nil||last==nil||*budget<=0||depth>=32||v==0||int(v)>=len(f.Values)||
        op.Op!=IRLoad||!typedIRRetainedPlainLocalEffect(op)||op.Symbol!=0||len(op.Inputs)!=0||
        len(op.Places)!=1||len(op.Results)!=1||op.Results[0]!=v||op.Type!=f.Values[v].Type||
        op.Span!=p.SpanNode(x){return false}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Type==nil||source.Info==nil||!types.Identical(source.Info.TypeOf(x),want){return false}
    // A direct value slice descriptor is sampled from its actual
    // canonical local/formal symbol before evaluating the index. A
    // place with a parent would be different array/pointer storage.
    base,ok:=ast.Unparen(x.X).(*ast.Ident)
    if !ok{return false}
    obj,ok:=source.Info.Uses[base].(*types.Var)
    bt,typed:=source.Info.Types[base]
    if !ok||obj.Pkg()!=source.Type||obj.Parent()==obj.Pkg().Scope()||!typed||!bt.Addressable()||
        bt.Type==nil||!types.Identical(obj.Type(),bt.Type){return false}
    slice,ok:=types.Unalias(bt.Type).Underlying().(*types.Slice)
    if !ok||!types.Identical(slice.Elem(),want){return false}
    placeID:=op.Places[0]
    if placeID==0||int(placeID)>=len(f.Places){return false}
    place:=f.Places[placeID]
    if place.ID!=placeID||place.Kind!=IRPlaceIndex||place.Type!=f.Values[v].Type||
        place.Symbol!=0||place.Parent!=0||place.Base==0||place.Index==0||
        place.Base==place.Index||len(place.Field)!=0||place.Span!=p.SpanNode(x){return false}
    slot:=b.locals[f.Instance][obj]
    if slot==0||int(slot)>=len(p.Symbols){return false}
    owned:=false
    for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{
        for _,candidate:=range group{if candidate==slot{owned=true}}
    }
    if !owned||f.Receiver==slot{return false}
    for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results}{
        for _,candidate:=range group{if candidate==slot{return false}}
    }
    symbol:=p.Symbols[slot]
    if symbol.ID!=slot||symbol.Object!=obj||symbol.Kind!=IRSymbolVar||symbol.Package!=f.Package||
        symbol.External||symbol.Global||symbol.Type==0||int(symbol.Type)>=len(p.Types)||
        p.Types[symbol.Type].Go==nil||!types.Identical(p.Types[symbol.Type].Go,bt.Type){return false}
    baseValue,baseAt,ok:=frame.producer(f,place.Base,point)
    if !ok||baseAt.row<=*last||baseValue.Op!=IRLoad||!typedIRRetainedPlainLocalEffect(baseValue)||
        baseValue.Symbol!=0||len(baseValue.Inputs)!=0||len(baseValue.Places)!=1||
        baseValue.Type!=symbol.Type||f.Values[place.Base].Type!=symbol.Type||
        baseValue.Span!=p.SpanNode(base){return false}
    basePlaceID:=baseValue.Places[0]
    if basePlaceID==0||int(basePlaceID)>=len(f.Places){return false}
    basePlace:=f.Places[basePlaceID]
    if basePlace.ID!=basePlaceID||basePlace.Kind!=IRPlaceSymbol||basePlace.Symbol!=slot||basePlace.Type!=symbol.Type||
        basePlace.Parent!=0||basePlace.Base!=0||basePlace.Index!=0||len(basePlace.Field)!=0||
        basePlace.Span!=p.SpanNode(base){return false}
    // Same physical producer frame, bounded recursive index proof,
    // and one cursor shared with all enclosing source siblings. A
    // helper in the integer index may have genuine effects: preserve
    // the earlier descriptor sample and actual subsequent element
    // load, not merely source spans or type equality.
    key,err:=irInterfaceValueType(p,f,place.Index)
    if err!=nil||!typedIRStockSampledIntegerType(key){return false}
    *budget=*budget-1
    *last=baseAt.row
    _,sample,ok:=typedIRStockSampledScalarArgument(p,f,frame,op,point,x.Index,place.Index,key,false)
    if !ok||!typedIRStockSampledScalarDynamicArgument(p,b,f,frame,point,sample,x.Index,place.Index,key,depth+1,budget,last)||
        point.row<=*last{return false}
    *last=point.row
    return true
}
