package compiler

import (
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
        if inst==nil||inst.Decl!=f.Decl||inst.Origin==nil||len(inst.Args)!=1||retained[f.Instance]!=nil{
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
        clears:=0
        for _,bb:=range f.Blocks[1:]{for _,i:=range bb.Instrs{
            if i.Op==IRClear{
                if i.Symbol==0||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("clear")||len(i.Inputs)!=1{t.Fatal("actual canonical concrete clear")}
                value:=i.Inputs[0]
                if value==0||int(value)>=len(f.Values)||
                    !types.Identical(p.Types[f.Values[value].Type].Go,types.NewSlice(inst.Args[0])){
                    t.Fatal("actual clear of concrete nested header or record slice")
                }
                clears++
            }
        }}
        if clears!=1{t.Fatal("actual clear census in selected generic source")}
    }
    if len(retained)!=2||nested!=1||record!=1||funcs["transfer"]==nil||funcs["install"]==nil{
        t.Fatal("actual distinct concrete retained source and aggregate transfer functions")
    }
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
    // Authenticate the selected actual source field + concrete IR
    // ordinal and root. No same-typed unrelated field is evidence.
    field:=func(f *IRFunction,info *types.Info,sel *ast.SelectorExpr,plID IRPlaceID,owner IRSymbolID,indirect bool,ordinal int,anchor point){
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
            return
        }
        if base.Kind!=IRPlaceDeref||base.Base==0{t.Fatal("actual sampled pointer record field")}
        load:=find(f,IRLoad,sel.X)
        if len(load.op.Results)!=1||load.op.Results[0]!=base.Base||len(load.op.Places)!=1||load.block!=anchor.block||load.index>=anchor.index{
            t.Fatal("actual original receiver value sampling")
        }
        if load.op.Places[0]==0||int(load.op.Places[0])>=len(f.Places){t.Fatal("actual sampled pointer slot")}
        slot:=f.Places[load.op.Places[0]]
        if slot.Kind!=IRPlaceSymbol||slot.Symbol!=owner||slot.Parent!=0||slot.Base!=0{t.Fatal("actual original pointer record formal")}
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
        if target==nil||retained[op.op.Instance]==nil||!typedIRDiagnosticDirectCallSource(b,transfer,op.op,target)||
            len(sampled.op.Places)!=1||len(sampled.op.Results)!=1||len(op.op.Inputs)!=2||len(op.op.Results)!=1||
            op.op.Inputs[0]!=sampled.op.Results[0]||op.op.Results[0]!=composite.op.Inputs[ordinal]||
            len(composite.op.CompositeKeys[ordinal])!=1||composite.op.CompositeKeys[ordinal][0]!=ordinal||
            sampled.block!=op.block||op.block!=composite.block||!(previous<sampled.index&&sampled.index<op.index&&op.index<composite.index){
            t.Fatal("actual evaluation order, typed local call and selected record field transfer")
        }
        field(transfer,info,selector,sampled.op.Places[0],transfer.Params[0],true,ordinal,sampled)
        previous=op.index
    }
    term:=transfer.Blocks[composite.block].Term
    if term.Kind!=IRReturn||len(term.Inputs)!=1||term.Inputs[0]!=composite.op.Results[0]||term.Span!=p.SpanNode(ret){
        t.Fatal("actual returned record value from the selected typed header inputs")
    }
    install:=funcs["install"]
    sourceInst=b.Graph.Instance(install.Instance)
    if sourceInst==nil||sourceInst.Package==nil||sourceInst.Package.Info==nil||len(install.Params)!=2||len(install.Body.List)!=2{
        t.Fatal("actual selected original install")
    }
    info=sourceInst.Package.Info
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
        field(install,info,dst,store.op.Places[0],install.Params[0],true,ordinal,store)
    }
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual ordinary aggregate typed IR",e)}
    if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual ordinary aggregate header transfer emission",e)}
    rust:=string(p.Compiler.files["src/go/main.rs"])
    if strings.Count(rust,".clear()")<2||strings.Count(rust,".view(")<6{
        t.Fatal("actual concrete retained views and clear Rust source")
    }
}
