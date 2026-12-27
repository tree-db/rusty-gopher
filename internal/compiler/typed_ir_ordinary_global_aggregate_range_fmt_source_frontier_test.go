package compiler

import (
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

// Independently observe the actual typed storage path that precedes
// ordinary formatting. The neutral program is distinct from initialize.go;
// no source, emitter or runtime authority is added and no command is run.
func TestTypedIROrdinaryGlobalAggregateRangeFmtSourceFrontier(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    const src="package main\nimport \"fmt\"\ntype Pair struct{ Left, Right any }\nvar table=[]Pair{{17, \"alpha\"},{23, \"beta\"}}\nfunc main(){ for _,r:=range table{fmt.Printf(\"%v|%v\\n\",r.Left,r.Right)} }\n"
    p:=readableStraightActualSource(t,src)
    q,stock,attempt:=typedIRErrorsJoinPrepareOrdinary(p)
    if attempt==nil{
        if q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different ordinary checked source profile")}
        attempt=emitTypedIR(p,q)
    }
    if err:=verifyTypedIR(p);err!=nil{t.Fatal("ordinary actual lowered graph not verified",err)}
    f:=readableStraightActualFunction(t,p,"main")
    sp:=p.SourcePackage(f.Package)
    if sp==nil||sp.Info==nil||sp.Type==nil{t.Fatal("missing actual checked original source owner")}
    info:=sp.Info
    anyType:=types.Universe.Lookup("any").Type()
    table,ok:=sp.Type.Scope().Lookup("table").(*types.Var)
    if !ok||table.Parent()!=sp.Type.Scope(){t.Fatal("different actual global declaration")}
    slice,ok:=table.Type().Underlying().(*types.Slice)
    if !ok{t.Fatal("missing checked slice descriptor")}
    pair,ok:=slice.Elem().(*types.Named)
    if !ok||pair.Obj()!=sp.Type.Scope().Lookup("Pair"){t.Fatal("different actual nominal record")}
    rec,ok:=pair.Underlying().(*types.Struct)
    if !ok||rec.NumFields()!=2{t.Fatal("different actual checked field census")}
    for i:=0;i<2;i++{if !types.Identical(rec.Field(i).Type(),anyType){t.Fatal("different actual interface field")}}
    var loop *ast.RangeStmt
    var call *ast.CallExpr
    ast.Inspect(f.Body,func(n ast.Node)bool{
        switch x:=n.(type){
        case *ast.RangeStmt:if loop!=nil{t.Fatal("duplicate actual original range")};loop=x
        case *ast.CallExpr:if call!=nil{t.Fatal("duplicate actual original call")};call=x
        }
        return true
    })
    if loop==nil||call==nil||len(call.Args)!=3{t.Fatal("missing original range/format call")}
    srcTable,ok:=ast.Unparen(loop.X).(*ast.Ident)
    localID,ok2:=ast.Unparen(loop.Value).(*ast.Ident)
    if !ok||!ok2||info.Uses[srcTable]!=table{t.Fatal("actual original range source")}
    local,ok:=info.Defs[localID].(*types.Var)
    if !ok||!types.Identical(local.Type(),pair){t.Fatal("actual copied record binding")}
    sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok{t.Fatal("actual selected stock format call")}
    fmtFn,ok:=info.Uses[sel.Sel].(*types.Func)
    if !ok||fmtFn.Pkg()==nil||fmtFn.Pkg().Path()!="fmt"||fmtFn.Pkg().Scope().Lookup("Printf")!=fmtFn{t.Fatal("actual canonical format object")}
    for i,arg:=range call.Args[1:]{
        s,ok:=ast.Unparen(arg).(*ast.SelectorExpr)
        if !ok{t.Fatal("actual selected interface field")}
        receiver,ok:=ast.Unparen(s.X).(*ast.Ident)
        selection:=info.Selections[s]
        if !ok||info.Uses[receiver]!=local||selection==nil||selection.Kind()!=types.FieldVal||selection.Indirect()||
            len(selection.Index())!=1||selection.Index()[0]!=i||selection.Obj()!=rec.Field(i)||info.Uses[s.Sel]!=rec.Field(i){t.Fatal("actual exact source record field")}
    }
    symbol:=func(id IRSymbolID)types.Object{
        if id==0||int(id)>=len(p.Symbols){return nil}
        return p.Symbols[id].Object
    }
    type point struct{ block IRBlockID; index int; op IRInstr }
    defs:=func(fn *IRFunction)map[IRValueID]point{
        out:=map[IRValueID]point{}
        for _,b:=range fn.Blocks[1:]{for j,op:=range b.Instrs{for _,v:=range op.Results{
            if v==0||out[v].block!=0{t.Fatal("nonunique actual producer")}
            out[v]=point{b.ID,j,op}
        }}}
        return out
    }
    // Actual global initialization: prove the ordered record values
    // are the exact two field-wise interface boxes, rather than infer
    // dynamic values from the named struct's static field type.
    var initStore point
    var owner *IRFunction
    for _,fn:=range p.Functions{for _,b:=range fn.Blocks[1:]{for j,op:=range b.Instrs{
        if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1{continue}
        pl:=fn.Places[op.Places[0]]
        if pl.Kind==IRPlaceSymbol&&symbol(pl.Symbol)==table{
            if owner!=nil{t.Fatal("global table written more than once")}
            owner=fn;initStore=point{b.ID,j,op}
        }
    }}}
    if owner==nil||!owner.InitOwner{t.Fatal("missing actual global initializer frame")}
    id:=defs(owner)
    root:=id[initStore.op.Inputs[0]]
    if root.block!=initStore.block||root.index>=initStore.index||root.op.Op!=IRComposite||len(root.op.Inputs)!=2||
        len(root.op.CompositeKeys)!=2{t.Fatal("different actual global slice initialization")}
    var concrete [2][2]string
    for row,v:=range root.op.Inputs{
        item:=id[v]
        if item.block!=root.block||item.index>=root.index||item.op.Op!=IRComposite||len(item.op.Inputs)!=2||
            len(root.op.CompositeKeys[row])!=1||root.op.CompositeKeys[row][0]!=row||len(item.op.CompositeKeys)!=2{t.Fatal("actual ordered global composite rows")}
        for col,bv:=range item.op.Inputs{
            box:=id[bv]
            if box.block!=item.block||box.index>=item.index||box.op.Op!=IRBox||len(box.op.Inputs)!=1||
                len(item.op.CompositeKeys[col])!=1||item.op.CompositeKeys[col][0]!=col{t.Fatal("actual field-wise boxed producer")}
            scalar:=id[box.op.Inputs[0]]
            if scalar.block!=box.block||scalar.index>=box.index||scalar.op.Op!=IRConst||scalar.op.Constant==nil{t.Fatal("actual boxed concrete scalar")}
            concrete[row][col]=scalar.op.Constant.ExactString()
        }
    }
    if concrete!=[2][2]string{{"17","\"alpha\""},{"23","\"beta\""}}{t.Fatal("different exact global initializer scalar values",concrete)}
    md:=defs(f)
    var init,next,fmtPoint,binding point
    for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
        switch op.Op{
        case IRRangeInit:if init.block!=0{t.Fatal("duplicate actual range initialization")};init=point{b.ID,j,op}
        case IRRangeNext:if next.block!=0{t.Fatal("duplicate actual range next")};next=point{b.ID,j,op}
        case IRCall:if symbol(op.Symbol)==fmtFn{if fmtPoint.block!=0{t.Fatal("duplicate actual format instruction")};fmtPoint=point{b.ID,j,op}}
        }
    }}
    if init.block==0||next.block==0||fmtPoint.block==0||len(init.op.Inputs)!=1||len(init.op.Results)!=1||
        len(next.op.Inputs)!=1||next.op.Inputs[0]!=init.op.Results[0]||len(next.op.Results)!=3||
        len(fmtPoint.op.Inputs)!=2{t.Fatal("different exact actual range/format SSA geometry")}
    header:=md[init.op.Inputs[0]]
    if header.block!=init.block||header.index>=init.index||header.op.Op!=IRLoad||len(header.op.Places)!=1||
        symbol(f.Places[header.op.Places[0]].Symbol)!=table{t.Fatal("actual global header sample")}
    term:=f.Blocks[next.block].Term
    if term.Kind!=IRBranch||len(term.Inputs)!=1||term.Inputs[0]!=next.op.Results[0]||len(term.Targets)!=2{t.Fatal("actual range result guard")}
    for j,op:=range f.Blocks[term.Targets[0]].Instrs{
        if op.Op==IRStore&&len(op.Places)==1&&len(op.Inputs)==1&&symbol(f.Places[op.Places[0]].Symbol)==local&&op.Inputs[0]==next.op.Results[2]{
            if binding.block!=0{t.Fatal("duplicate actual range value binding")}
            binding=point{term.Targets[0],j,op}
        }
    }
    if binding.block==0||fmtPoint.block!=binding.block||binding.index>=fmtPoint.index{t.Fatal("actual copied range value before formatter")}
    pack:=md[fmtPoint.op.Inputs[1]]
    if pack.block!=fmtPoint.block||pack.index>=fmtPoint.index||pack.op.Op!=IRComposite||len(pack.op.Inputs)!=2||len(pack.op.CompositeKeys)!=2{t.Fatal("actual checked packed format operands")}
    fields:=[2]IRPlaceID{}
    for i,v:=range pack.op.Inputs{
        load:=md[v]
        if load.block!=binding.block||load.index<=binding.index||load.index>=pack.index||load.op.Op!=IRLoad||
            load.op.Span!=p.SpanNode(call.Args[i+1])||len(load.op.Places)!=1||len(pack.op.CompositeKeys[i])!=1||pack.op.CompositeKeys[i][0]!=i{t.Fatal("actual selected dynamic field load in original argument order")}
        fields[i]=load.op.Places[0];pl:=f.Places[fields[i]]
        if pl.Kind!=IRPlaceField||pl.Parent==0||len(pl.Field)!=1||pl.Field[0]!=i||
            symbol(f.Places[pl.Parent].Symbol)!=local{t.Fatal("actual nonlocal-to-format-proof field place")}
    }
    t.Logf("actual checked aggregate format: init owner=%d, global rows=%v, range init block=%d, next block=%d value=%d, bound copied local block=%d row=%d, field places=%v, ordered packed args=%v",owner.Symbol,concrete,init.block,next.block,next.op.Results[2],binding.block,binding.index,fields,pack.op.Inputs)
    // This is a diagnostic measurement, not an expected-refusal fence
    // promoted to maintained product tests. Record precise actual ordinary
    // attempt independently of the checked source/IR topology.
    if attempt!=nil{
        t.Logf("actual ordinary source/emitter refused: %v",attempt)
        if !strings.Contains(attempt.Error(),"native fmt dynamic nonlocal storage is not yet proved"){t.Log("distinct first gate; no interface-field formatter admission inferred")}
    }else{t.Log("actual ordinary source emitted; no native or Rust command executed")}
}
