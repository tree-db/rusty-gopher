package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

// New source-only ordinary aggregate-header transfer. Two positive
// capacity source buffers carry nested slice headers and ordinary
// records. Clearing their full backing is distinct from clearing the
// inner byte backing or copying an entire owner. No fixture execution.
func TestTypedIRGenericRetainedAggregateHeaderTransferSource(t *testing.T){
    root:=t.TempDir()
    source:=`package main
type Ref struct{ page uint64; count uint32 }
type Buffer struct { keys [][]byte; refs []Ref }
func retain[T any](s []T, limit int) []T {
    if cap(s)>limit { return nil }
    whole:=s[:cap(s)]
    clear(whole)
    return whole[:0]
}
func transfer(src *Buffer) Buffer {
    return Buffer{keys:retain(src.keys,4),refs:retain(src.refs,3)}
}
func install(dst *Buffer, b Buffer) {
    dst.keys=b.keys[:0]
    dst.refs=b.refs[:0]
}
func main(){
    inner:=[]byte{9,5}
    keys:=make([][]byte,1,4)
    allKeys:=keys[:cap(keys)]
    allKeys[3]=inner
    refs:=make([]Ref,1,3)
    allRefs:=refs[:cap(refs)]
    allRefs[2]=Ref{page:71,count:29}
    src:=&Buffer{keys:keys,refs:refs}
    out:=transfer(src)
    println(out.keys!=nil,len(out.keys),cap(out.keys),allKeys[3]==nil,inner[0]==9)
    println(out.refs!=nil,len(out.refs),cap(out.refs),allRefs[2].page==0,allRefs[2].count==0)
    dst:=&Buffer{}
    install(dst,out)
    dstKeys:=dst.keys[:cap(dst.keys)]
    dstRefs:=dst.refs[:cap(dst.refs)]
    dstKeys[2]=inner
    dstRefs[1]=Ref{page:18,count:2}
    println(allKeys[2][0]==9,allRefs[1].page==18,allRefs[1].count==2)
}`
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/retainedaggregate\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,b,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
    if e!=nil||p==nil||b==nil||q==nil{t.Fatal("actual ordinary typed aggregate source preparation",e)}
    type point struct{ block IRBlockID; index int; op IRInstr }
    find:=func(f *IRFunction,op IROp,n ast.Node)point{
        count:=0
        var found point
        for _,bb:=range f.Blocks[1:]{for j,i:=range bb.Instrs{
            if i.Op==op&&i.Span==p.SpanNode(n){found=point{bb.ID,j,i};count++}
        }}
        if count!=1{t.Fatalf("actual unique aggregate source operation %v, count %d",op,count)}
        return found
    }

    expectedPhysical:=map[*IRFunction][]string{}
    viewLine:=func(i IRInstr)string{
        if i.Op!=IRSliceView||i.BoundMask!=2||len(i.Inputs)!=2||len(i.Results)!=1{t.Fatal("actual high-only source view")}
        return fmt.Sprintf("t_%d = (t_%d).view(None, Some(i64::try_from(t_%d.clone()).unwrap_or(-1)), None);",
            i.Results[0],i.Inputs[0],i.Inputs[1])
    }
    returnLine:=func(i IRValueID)string{return fmt.Sprintf("return t_%d.clone();",i)}
    originalSlot:=func(f *IRFunction,id IRSymbolID,want string)string{
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Name!=want{t.Fatal("actual original ordinary local name",want)}
        return fmt.Sprintf("v_%d_%s",id,name(want))
    }
    slotLoadLine:=func(result IRValueID,slot string)string{return fmt.Sprintf("t_%d = (%s).load();",result,slot)}
    // These two nongeneric pointer formals are readonly by-value handles.
    // The independently checked source/IR field rows below still sample the
    // same pointer; only their private carrier has changed representation.
    pointerSampleLine:=func(result IRValueID,slot string)string{return fmt.Sprintf("t_%d = %s.clone();",result,slot)}
    pointerShadowLine:=func(slot string)string{return fmt.Sprintf("let mut %s = %s;",slot,slot)}
    pointerSlots:=map[*IRFunction]string{}
    funcs:=map[string]*IRFunction{}
    retained:=map[IRInstanceID]*IRFunction{}
    nested,record:=0,0
    for _,f:=range p.Functions{
        if f==nil||f.Decl==nil||f.Decl.Name==nil{continue}
        name:=f.Decl.Name.Name
        if name=="transfer"||name=="install"{
            if funcs[name]!=nil{t.Fatal("actual unique aggregate source function")}
            funcs[name]=f
        }
        if name!="retain"{continue}
        inst:=b.Graph.Instance(f.Instance)
        if inst==nil||inst.Decl!=f.Decl||inst.Origin==nil||inst.Package==nil||inst.Package.Info==nil||len(inst.Args)!=1||retained[f.Instance]!=nil{
            t.Fatal("actual concrete ordinary retained generic function")
        }
        retained[f.Instance]=f
        if sl,ok:=inst.Args[0].Underlying().(*types.Slice);ok&&types.Identical(sl.Elem(),types.Typ[types.Byte]){nested++
        }else if named,ok:=inst.Args[0].(*types.Named);ok&&named.Obj().Name()=="Ref"{
            st,ok:=named.Underlying().(*types.Struct)
            if !ok||st.NumFields()!=2||!types.Identical(st.Field(0).Type(),types.Typ[types.Uint64])||
                !types.Identical(st.Field(1).Type(),types.Typ[types.Uint32]){t.Fatal("actual ordinary stored record")}
            record++
        }

        info:=inst.Package.Info
        if info==nil||len(f.Params)!=2{t.Fatal("actual generic checked retained frame")}
        var declaration *ast.AssignStmt
        var whole,zeroView *ast.SliceExpr
        var capCall,clearCall *ast.CallExpr
        var ret *ast.ReturnStmt
        var guard *ast.IfStmt
        var wholeObj *types.Var
        ast.Inspect(f.Body,func(n ast.Node)bool{
            switch x:=n.(type){
            case *ast.IfStmt:
                if guard!=nil{t.Fatal("actual unique retained guard")};guard=x
            case *ast.AssignStmt:
                if x.Tok!=token.DEFINE||len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
                id,ok:=x.Lhs[0].(*ast.Ident)
                view,ok2:=x.Rhs[0].(*ast.SliceExpr)
                if ok&&ok2&&id.Name=="whole"{
                    wholeObj,_=info.Defs[id].(*types.Var)
                    declaration=x;whole=view;capCall,_=view.High.(*ast.CallExpr)
                }
            case *ast.CallExpr:
                if id,ok:=x.Fun.(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("clear"){clearCall=x}
            case *ast.ReturnStmt:
                if len(x.Results)==1{if view,ok:=x.Results[0].(*ast.SliceExpr);ok{zeroView=view;ret=x}}
            }
            return true
        })
        if wholeObj==nil||declaration==nil||whole==nil||zeroView==nil||capCall==nil||clearCall==nil||ret==nil||
            len(capCall.Args)!=1||len(clearCall.Args)!=1||whole.Low!=nil||zeroView.Low!=nil||whole.Slice3||zeroView.Slice3{
            t.Fatal("actual original full-cap retain/clear/zero-length return source")
        }
        capFun,ok:=capCall.Fun.(*ast.Ident)
        original,ok1:=whole.X.(*ast.Ident)
        capArg,ok2:=capCall.Args[0].(*ast.Ident)
        clearArg,ok3:=clearCall.Args[0].(*ast.Ident)
        zeroArg,ok4:=zeroView.X.(*ast.Ident)
        if !ok||!ok1||!ok2||!ok3||!ok4||info.Uses[capFun]!=types.Universe.Lookup("cap")||
            info.Uses[original]==nil||info.Uses[original]!=info.Uses[capArg]||
            p.Symbols[f.Params[0]].Object!=info.Uses[original]||info.Uses[clearArg]!=wholeObj||info.Uses[zeroArg]!=wholeObj{
            t.Fatal("actual retained source objects for header sampling")
        }
        checkedZero:=info.Types[zeroView.High].Value
        if checkedZero==nil||checkedZero.Kind()!=constant.Int||constant.Sign(checkedZero)!=0{t.Fatal("actual checked zero return high")}
        wholeSlot:=b.locals[f.Instance][wholeObj]
        if wholeSlot==0||p.Symbols[wholeSlot].Object!=wholeObj{t.Fatal("actual full-cap local header slot")}
        originalLoad:=find(f,IRLoad,whole.X)
        capLoad:=find(f,IRLoad,capCall.Args[0])
        capIR:=find(f,IRCap,capCall)
        full:=find(f,IRSliceView,whole)
        save:=find(f,IRStore,declaration)
        clearLoad:=find(f,IRLoad,clearCall.Args[0])
        clearIR:=find(f,IRClear,clearCall)
        zeroLoad:=find(f,IRLoad,zeroView.X)
        zero:=find(f,IRConst,zeroView.High)
        final:=find(f,IRSliceView,zeroView)
        local:=func(x point,id IRSymbolID)bool{
            if len(x.op.Places)!=1||x.op.Places[0]==0||int(x.op.Places[0])>=len(f.Places){return false}
            pl:=f.Places[x.op.Places[0]]
            return pl.Kind==IRPlaceSymbol&&pl.Symbol==id&&pl.Parent==0&&pl.Base==0
        }
        if !local(originalLoad,f.Params[0])||!local(capLoad,f.Params[0])||!local(save,wholeSlot)||
            !local(clearLoad,wholeSlot)||!local(zeroLoad,wholeSlot)||
            len(originalLoad.op.Results)!=1||len(capLoad.op.Results)!=1||len(capIR.op.Inputs)!=1||len(capIR.op.Results)!=1||
            capIR.op.Symbol==0||p.Symbols[capIR.op.Symbol].Object!=types.Universe.Lookup("cap")||capIR.op.Inputs[0]!=capLoad.op.Results[0]||
            full.op.BoundMask!=2||len(full.op.Inputs)!=2||len(full.op.Results)!=1||
            full.op.Inputs[0]!=originalLoad.op.Results[0]||full.op.Inputs[1]!=capIR.op.Results[0]||
            len(save.op.Inputs)!=1||save.op.Inputs[0]!=full.op.Results[0]||
            len(clearLoad.op.Results)!=1||len(clearIR.op.Inputs)!=1||len(clearIR.op.Results)!=0||
            clearIR.op.Symbol==0||p.Symbols[clearIR.op.Symbol].Object!=types.Universe.Lookup("clear")||clearIR.op.Inputs[0]!=clearLoad.op.Results[0]||
            len(zeroLoad.op.Results)!=1||len(zero.op.Results)!=1||zero.op.Constant==nil||constant.Sign(zero.op.Constant)!=0||
            final.op.BoundMask!=2||len(final.op.Inputs)!=2||len(final.op.Results)!=1||
            final.op.Inputs[0]!=zeroLoad.op.Results[0]||final.op.Inputs[1]!=zero.op.Results[0]{
            t.Fatal("actual full-cap sampled header/clear and zero-view dataflow")
        }
        order:=[]point{originalLoad,capLoad,capIR,full,save,clearLoad,clearIR,zeroLoad,zero,final}
        last:=-1
        for _,x:=range order{if x.block!=final.block||x.index<=last{t.Fatal("actual same-block retain selected source order")};last=x.index}
        term:=f.Blocks[final.block].Term
        if term.Kind!=IRReturn||term.Span!=p.SpanNode(ret)||len(term.Inputs)!=1||term.Inputs[0]!=final.op.Results[0]{
            t.Fatal("actual successful returned zero view")
        }
        // The exact source capacity gate must be a strict >, not
        // >=, and the false edge must reach this selected full backing
        // path. Both authored callers are exactly at the limit.
        if guard==nil||guard.Init!=nil||guard.Else!=nil||len(guard.Body.List)!=1{t.Fatal("actual original retained capacity guard")}
        condition,ok:=guard.Cond.(*ast.BinaryExpr)
        if !ok||condition.Op!=token.GTR{t.Fatal("actual strict source upper limit")}
        guardCap,ok:=condition.X.(*ast.CallExpr)
        guardLimit,ok2:=condition.Y.(*ast.Ident)
        if !ok||!ok2||len(guardCap.Args)!=1||guardCap.Ellipsis.IsValid(){t.Fatal("actual source guard operands")}
        guardFun,ok:=guardCap.Fun.(*ast.Ident)
        guardArg,ok2:=guardCap.Args[0].(*ast.Ident)
        if !ok||!ok2||info.Uses[guardFun]!=types.Universe.Lookup("cap")||
            info.Uses[guardArg]!=info.Uses[original]||info.Uses[guardLimit]!=p.Symbols[f.Params[1]].Object{
            t.Fatal("actual source capacity and checked limit formal")
        }
        guardLoad:=find(f,IRLoad,guardCap.Args[0])
        guardCapacity:=find(f,IRCap,guardCap)
        limitLoad:=find(f,IRLoad,guardLimit)
        gt:=find(f,IRBinary,condition)
        if !local(guardLoad,f.Params[0])||!local(limitLoad,f.Params[1])||
            len(guardLoad.op.Results)!=1||len(limitLoad.op.Results)!=1||len(guardCapacity.op.Inputs)!=1||
            len(guardCapacity.op.Results)!=1||guardCapacity.op.Symbol==0||p.Symbols[guardCapacity.op.Symbol].Object!=types.Universe.Lookup("cap")||
            guardCapacity.op.Inputs[0]!=guardLoad.op.Results[0]||gt.op.Token!=token.GTR||
            len(gt.op.Inputs)!=2||len(gt.op.Results)!=1||gt.op.Inputs[0]!=guardCapacity.op.Results[0]||gt.op.Inputs[1]!=limitLoad.op.Results[0]||
            guardLoad.block!=gt.block||guardCapacity.block!=gt.block||limitLoad.block!=gt.block||
            !(guardLoad.index<guardCapacity.index&&guardCapacity.index<limitLoad.index&&limitLoad.index<gt.index){
            t.Fatal("actual selected strict capacity guard source/IR dataflow")
        }
        branch:=f.Blocks[gt.block].Term
        if branch.Kind!=IRBranch||branch.Span!=p.SpanNode(guard)||len(branch.Inputs)!=1||branch.Inputs[0]!=gt.op.Results[0]||
            len(branch.Targets)!=2||branch.Targets[0]==0||branch.Targets[1]==0||branch.Targets[0]==branch.Targets[1]{
            t.Fatal("actual selected strict capacity guard branch")
        }
        trueBlock,falseBlock:=f.Blocks[branch.Targets[0]],f.Blocks[branch.Targets[1]]
        yes,ok:=guard.Body.List[0].(*ast.ReturnStmt)
        if !ok||len(yes.Results)!=1||trueBlock.Term.Kind!=IRReturn||trueBlock.Term.Span!=p.SpanNode(yes)||len(trueBlock.Term.Inputs)!=1||
            falseBlock.Term.Kind!=IRJump||falseBlock.Term.Span!=p.SpanNode(guard)||len(falseBlock.Term.Targets)!=1||falseBlock.Term.Targets[0]!=final.block||
            len(falseBlock.Instrs)!=0{
            t.Fatal("actual over-limit return and false edge to selected full-cap body")
        }
        nilIdent,ok:=yes.Results[0].(*ast.Ident)
        if !ok||info.Uses[nilIdent]!=types.Universe.Lookup("nil"){t.Fatal("actual checked guard returns nil")}
        nilCount:=0
        for _,i:=range trueBlock.Instrs{if i.Op==IRZero&&len(i.Results)==1&&i.Results[0]==trueBlock.Term.Inputs[0]{nilCount++}}
        if nilCount!=1{t.Fatal("actual selected nil return value")}
        param:=originalSlot(f,f.Params[0],"s")
        limitSlot:=originalSlot(f,f.Params[1],"limit")
        saved:=originalSlot(f,wholeSlot,"whole")
        expectedPhysical[f]=[]string{
            fmt.Sprintf("\n%d => {\n",gt.block),
            slotLoadLine(guardLoad.op.Results[0],param),
            fmt.Sprintf("t_%d = (t_%d).cap();",guardCapacity.op.Results[0],guardCapacity.op.Inputs[0]),
            slotLoadLine(limitLoad.op.Results[0],limitSlot),
            fmt.Sprintf("t_%d = (t_%d > t_%d);",gt.op.Results[0],gt.op.Inputs[0],gt.op.Inputs[1]),
            fmt.Sprintf("pc = if t_%d { %d } else { %d };",gt.op.Results[0],trueBlock.ID,falseBlock.ID),
            fmt.Sprintf("\n%d => {\n",trueBlock.ID),
            returnLine(trueBlock.Term.Inputs[0]),
            fmt.Sprintf("\n%d => {\n",falseBlock.ID),
            fmt.Sprintf("pc = %d;",final.block),
            fmt.Sprintf("\n%d => {\n",final.block),
            slotLoadLine(originalLoad.op.Results[0],param),
            slotLoadLine(capLoad.op.Results[0],param),
            fmt.Sprintf("t_%d = (t_%d).cap();",capIR.op.Results[0],capIR.op.Inputs[0]),
            viewLine(full.op),
            fmt.Sprintf("(%s).store((t_%d).clone());",saved,full.op.Results[0]),
            slotLoadLine(clearLoad.op.Results[0],saved),
            fmt.Sprintf("(t_%d).clear();",clearIR.op.Inputs[0]),
            slotLoadLine(zeroLoad.op.Results[0],saved),
            fmt.Sprintf("t_%d = (0i64);",zero.op.Results[0]),
            viewLine(final.op),
            returnLine(final.op.Results[0]),
        }
    }
    if len(retained)!=2||nested!=1||record!=1||funcs["transfer"]==nil||funcs["install"]==nil{
        t.Fatal("actual distinct concrete retained source and aggregate transfer functions")
    }
    // Authenticate the selected actual source field + concrete IR
    // ordinal and root. No same-typed unrelated field is evidence.
    field:=func(f *IRFunction,info *types.Info,sel *ast.SelectorExpr,plID IRPlaceID,owner IRSymbolID,indirect bool,ordinal int,anchor point)point{
        selection:=info.Selections[sel]
        if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||
            selection.Index()[0]!=ordinal||selection.Indirect()!=indirect||
            plID==0||int(plID)>=len(f.Places){
            t.Fatal("actual checked original aggregate field")
        }
        pl:=f.Places[plID]
        if pl.Kind!=IRPlaceField||len(pl.Field)!=1||pl.Field[0]!=ordinal||
            pl.Span!=p.SpanNode(sel)||pl.Parent==0||int(pl.Parent)>=len(f.Places){
            t.Fatal("actual aggregate field place and ordinal")
        }
        base:=f.Places[pl.Parent]
        if !indirect{
            if base.Kind!=IRPlaceSymbol||base.Symbol!=owner||base.Parent!=0||base.Base!=0{t.Fatal("actual value record formal field")}
            return point{}
        }
        if base.Kind!=IRPlaceDeref||base.Base==0{t.Fatal("actual sampled pointer record field")}
        load:=find(f,IRLoad,sel.X)
        if len(load.op.Results)!=1||load.op.Results[0]!=base.Base||len(load.op.Places)!=1||load.block!=anchor.block||load.index>=anchor.index{
            t.Fatal("actual original receiver value sampling")
        }
        if load.op.Places[0]==0||int(load.op.Places[0])>=len(f.Places){t.Fatal("actual sampled pointer slot")}
        slot:=f.Places[load.op.Places[0]]
        if slot.Kind!=IRPlaceSymbol||slot.Symbol!=owner||slot.Parent!=0||slot.Base!=0{t.Fatal("actual original pointer record formal")}
        return load
    }
    transfer:=funcs["transfer"]
    sourceInst:=b.Graph.Instance(transfer.Instance)
    if sourceInst==nil||sourceInst.Package==nil||sourceInst.Package.Info==nil||len(transfer.Params)!=1||len(transfer.Body.List)!=1{
        t.Fatal("actual selected original transfer")
    }
    info:=sourceInst.Package.Info
    ret,ok:=transfer.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{t.Fatal("actual direct record composite return")}
    lit,ok:=ret.Results[0].(*ast.CompositeLit)
    if !ok||len(lit.Elts)!=2{t.Fatal("actual returned two-field record")}
    composite:=find(transfer,IRComposite,lit)
    if len(composite.op.Inputs)!=2||len(composite.op.Results)!=1||len(composite.op.CompositeKeys)!=2{
        t.Fatal("actual returned record header inputs")
    }
    srcSlot:=originalSlot(transfer,transfer.Params[0],"src")
    pointerSlots[transfer]=srcSlot
    expectedPhysical[transfer]=[]string{pointerShadowLine(srcSlot)}
    previous:=-1
    for ordinal,raw:=range lit.Elts{
        keyed,ok:=raw.(*ast.KeyValueExpr)
        if !ok{t.Fatal("actual keyed record field")}
        call,ok:=keyed.Value.(*ast.CallExpr)
        if !ok||len(call.Args)!=2{t.Fatal("actual direct generic field transfer")}
        selector,ok:=call.Args[0].(*ast.SelectorExpr)
        if !ok{t.Fatal("actual selected pointer record header source")}
        op:=find(transfer,IRCall,call)
        target:=b.Graph.Instance(op.op.Instance)
        sampled:=find(transfer,IRLoad,selector)
        // The exact authored capacity limit is independent of the
        // already authenticated header operand. Rewire the second
        // argument to another same-typed literal and this must fail.
        checkedLimit:=info.Types[call.Args[1]].Value
        limitValue,exact:=int64(0),false
        if checkedLimit!=nil&&checkedLimit.Kind()==constant.Int{limitValue,exact=constant.Int64Val(checkedLimit)}
        if !exact||limitValue!=[]int64{4,3}[ordinal]{t.Fatal("actual original matching retain limit literal",ordinal)}
        limit:=find(transfer,IRConst,call.Args[1])
        if len(limit.op.Results)!=1||limit.op.Constant==nil||limit.op.Constant.Kind()!=constant.Int||
            !constant.Compare(limit.op.Constant,token.EQL,checkedLimit)||
            limit.op.Type==0||int(limit.op.Type)>=len(p.Types)||!types.Identical(p.Types[limit.op.Type].Go,types.Typ[types.Int])||
            len(op.op.Inputs)!=2||op.op.Inputs[1]!=limit.op.Results[0]||
            limit.block!=sampled.block||limit.block!=op.block||!(sampled.index<limit.index&&limit.index<op.index){
            t.Fatal("actual original checked typed retain limit SSA and source order",ordinal)
        }
        if target==nil||retained[op.op.Instance]==nil||!typedIRDiagnosticDirectCallSource(b,transfer,op.op,target)||
            len(sampled.op.Places)!=1||len(sampled.op.Results)!=1||len(op.op.Inputs)!=2||len(op.op.Results)!=1||
            op.op.Inputs[0]!=sampled.op.Results[0]||op.op.Results[0]!=composite.op.Inputs[ordinal]||
            len(composite.op.CompositeKeys[ordinal])!=1||composite.op.CompositeKeys[ordinal][0]!=ordinal||
            sampled.block!=op.block||op.block!=composite.block||!(previous<sampled.index&&sampled.index<op.index&&op.index<composite.index){
            t.Fatal("actual evaluation order, typed local call and selected record field transfer")
        }
        srcSample:=field(transfer,info,selector,sampled.op.Places[0],transfer.Params[0],true,ordinal,sampled)
        if srcSample.block!=sampled.block||srcSample.index>=sampled.index||srcSample.index<=previous{
            t.Fatal("actual per-field original src pointer sampled before the matching field load")
        }
        fieldRust:=fmt.Sprintf("f_%d_%s",ordinal,name(selector.Sel.Name))
        renderer:=irRustEmitter{p:p,interfaces:q,fn:transfer}
        if op.op.Symbol!=retained[op.op.Instance].Symbol{t.Fatal("actual selected emitted concrete call target")}
        expectedPhysical[transfer]=append(expectedPhysical[transfer],
            pointerSampleLine(srcSample.op.Results[0],srcSlot),
            fmt.Sprintf("t_%d = (((t_%d).deref_place()).field(%d, |v| &v.%s, |v| &mut v.%s)).load();",
                sampled.op.Results[0],srcSample.op.Results[0],ordinal,fieldRust,fieldRust),
            fmt.Sprintf("t_%d = (%di64);",limit.op.Results[0],limitValue),
            fmt.Sprintf("t_%d = %s(t_%d.clone(), t_%d.clone());",op.op.Results[0],
                renderer.symbol(op.op.Symbol),op.op.Inputs[0],op.op.Inputs[1]))
        previous=op.index
    }
    term:=transfer.Blocks[composite.block].Term
    if term.Kind!=IRReturn||len(term.Inputs)!=1||term.Inputs[0]!=composite.op.Results[0]||term.Span!=p.SpanNode(ret){
        t.Fatal("actual returned record value from the selected typed header inputs")
    }
    expectedPhysical[transfer]=append(expectedPhysical[transfer],
        fmt.Sprintf("t_%d = { let mut __rg_composite: crate::go_memory_types::Record_%d = Default::default();",composite.op.Results[0],composite.op.Type))
    for ordinal,fieldName:=range []string{"keys","refs"}{
        expectedPhysical[transfer]=append(expectedPhysical[transfer],
            fmt.Sprintf("__rg_composite.f_%d_%s = (t_%d).clone();",ordinal,name(fieldName),composite.op.Inputs[ordinal]))
    }
    expectedPhysical[transfer]=append(expectedPhysical[transfer],"__rg_composite };",returnLine(composite.op.Results[0]))
    install:=funcs["install"]
    sourceInst=b.Graph.Instance(install.Instance)
    if sourceInst==nil||sourceInst.Package==nil||sourceInst.Package.Info==nil||len(install.Params)!=2||len(install.Body.List)!=2{
        t.Fatal("actual selected original install")
    }
    info=sourceInst.Package.Info
    dstSlot:=originalSlot(install,install.Params[0],"dst")
    pointerSlots[install]=dstSlot
    expectedPhysical[install]=[]string{pointerShadowLine(dstSlot)}
    for ordinal,raw:=range install.Body.List{
        assign,ok:=raw.(*ast.AssignStmt)
        if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{t.Fatal("actual header assignment")}
        dst,ok:=assign.Lhs[0].(*ast.SelectorExpr)
        view,ok2:=assign.Rhs[0].(*ast.SliceExpr)
        if !ok||!ok2||view.Low!=nil||view.Slice3{t.Fatal("actual selected zero-length view source")}
        checkedZero:=info.Types[view.High].Value
        if checkedZero==nil||checkedZero.Kind()!=constant.Int||constant.Sign(checkedZero)!=0{
            t.Fatal("actual checked zero high bound for retained header")
        }
        source,ok:=view.X.(*ast.SelectorExpr)
        if !ok{t.Fatal("actual original value-record field source")}
        load:=find(install,IRLoad,source)
        v:=find(install,IRSliceView,view)
        store:=find(install,IRStore,assign)
        zero:=find(install,IRConst,view.High)
        if len(load.op.Results)!=1||len(load.op.Places)!=1||len(v.op.Results)!=1||
            len(v.op.Inputs)!=2||v.op.BoundMask!=2||v.op.Inputs[0]!=load.op.Results[0]||
            len(zero.op.Results)!=1||zero.op.Results[0]!=v.op.Inputs[1]||zero.op.Constant==nil||constant.Sign(zero.op.Constant)!=0||
            zero.block!=v.block||zero.index>=v.index||
            len(store.op.Places)!=1||len(store.op.Inputs)!=1||store.op.Inputs[0]!=v.op.Results[0]||
            load.block!=v.block||v.block!=store.block||!(load.index<v.index&&v.index<store.index){
            t.Fatal("actual sampled field view to exact installed header store")
        }
        field(install,info,source,load.op.Places[0],install.Params[1],false,ordinal,load)
        dstSample:=field(install,info,dst,store.op.Places[0],install.Params[0],true,ordinal,store)
        if dstSample.block!=load.block||dstSample.index>=load.index{
            t.Fatal("actual original destination pointer sampled before the matching RHS header")
        }
        fieldName:=[]string{"keys","refs"}[ordinal]
        if source.Sel.Name!=fieldName||dst.Sel.Name!=fieldName{t.Fatal("actual original matching field name",ordinal)}
        fieldRust:=fmt.Sprintf("f_%d_%s",ordinal,name(fieldName))
        sourceSlot:=originalSlot(install,install.Params[1],"b")
        destField:=install.Places[store.op.Places[0]]
        destPointer:=install.Places[destField.Parent].Base
        if dstSample.op.Results[0]!=destPointer{t.Fatal("actual sampled destination pointer used by the store")}
        expectedPhysical[install]=append(expectedPhysical[install],
            pointerSampleLine(dstSample.op.Results[0],dstSlot),
            fmt.Sprintf("t_%d = ((%s).field(%d, |v| &v.%s, |v| &mut v.%s)).load();",load.op.Results[0],sourceSlot,ordinal,fieldRust,fieldRust),
            fmt.Sprintf("t_%d = (0i64);",zero.op.Results[0]),
            viewLine(v.op),
            fmt.Sprintf("(((t_%d).deref_place()).field(%d, |v| &v.%s, |v| &mut v.%s)).store((t_%d).clone());",
                destPointer,ordinal,fieldRust,fieldRust,v.op.Results[0]))
    }
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary aggregate typed IR",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary aggregate header transfer emission",e)}
    rust:=string(p.Compiler.files["src/go/main.rs"])
    // Check the physical selected concrete functions independently
    // of the instruction renderer. Global counts could be satisfied
    // by the caller or another specialization.
    if len(expectedPhysical)!=4||len(pointerSlots)!=2{t.Fatal("actual retained / transfer / install source roster")}
    for f,lines:=range expectedPhysical{
        renderer:=irRustEmitter{p:p,interfaces:q,fn:f}
        marker:="pub fn "+renderer.unqualified(f.Symbol)+"("
        if b.functions[f.Instance]!=f.Symbol||strings.Count(rust,marker)!=1{
            t.Fatal("actual physical concrete function owner",marker)
        }
        body:=rust[strings.Index(rust,marker):]
        if next:=strings.Index(body[len(marker):],"\npub fn ");next>=0{body=body[:len(marker)+next]}
        if slot:=pointerSlots[f];slot!=""{
            if strings.Count(body,slot+".clone()")!=2||strings.Contains(body,"("+slot+").load()")||strings.Contains(body,"Place::new("+slot+")"){
                t.Fatal("actual exact readonly pointer carrier samples without slot allocation",marker,slot)
            }
        }
        at:=0
        for _,line:=range lines{
            if strings.Count(body,line)!=1{t.Fatal("actual independent selected emitted operation",marker,line)}
            relative:=strings.Index(body[at:],line)
            if relative<0{t.Fatal("actual independent selected emitted order",marker,line)}
            at+=relative+len(line)
        }
    }
}
