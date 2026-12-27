package compiler

import (
    "bytes"
    "encoding/json"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "os/exec"
    "path/filepath"
    "testing"
)

// Source-only neutral finite preallocation/cursor boundary. The
// actual three unsigned widths range 1..10, known 4-byte header,
// allocation size and cursor relation are observed in checked
// source/IR. This does not grant unguarded writes, arbitrary loops,
// allocator limits, fault behavior or a TreeDB program translation.
func TestTypedIROrdinaryPutUvarintFiniteCursorSourceBoundary(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("physical private root",err)}
    source:=filepath.Join(root,"source")
    if err=os.Mkdir(source,0700);err!=nil{t.Fatal(err)}
    const fixture=`package main
import "encoding/binary"
func spanwidth(value uint64) int {
    switch {
    case value < 1<<7: return 1
    case value < 1<<14: return 2
    case value < 1<<21: return 3
    case value < 1<<28: return 4
    case value < 1<<35: return 5
    case value < 1<<42: return 6
    case value < 1<<49: return 7
    case value < 1<<56: return 8
    case value < 1<<63: return 9
    default: return 10
    }
}
func encodeFields(a,b,c uint64) []byte {
    out:=make([]byte,4+spanwidth(a)+spanwidth(b)+spanwidth(c))
    off:=4
    off+=binary.PutUvarint(out[off:],a)
    off+=binary.PutUvarint(out[off:],b)
    off+=binary.PutUvarint(out[off:],c)
    return out
}
func main(){println(len(encodeFields(1,128,^uint64(0))))}
`
    files:=map[string]string{"go.mod":"module example.test/ordinaryvarintfinitecursor\n\ngo 1.23\n","main.go":fixture}
    for path,body:=range files{if err=os.WriteFile(filepath.Join(source,path),[]byte(body),0600);err!=nil{t.Fatal(err)}}
    raw,err:=typedIRGoOutput(source,"env","-json","GOVERSION","GOOS","GOARCH")
    var profile typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&profile)!=nil||profile.GOVERSION==""||profile.GOOS==""||profile.GOARCH==""{
        t.Fatal("actual ordinary Go profile",err)
    }
    if profile.GOVERSION!="go1.26.3"||profile.GOOS!="linux"||profile.GOARCH!="amd64"{
        t.Skip("ordinary exact binary source requires Go 1.26.3 linux/amd64")
    }
    p,err:=loadTypedIR(source,".","omit")
    if err!=nil||p==nil||p.Compiler==nil||p.Entry==0||int(p.Entry)>=len(p.Symbols)||
        p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||p.StockProfile==nil||p.IntBits!=64{
        t.Fatal("actual ordinary checked source",err)
    }
    owner:=p.SourcePackage(p.Symbols[p.Entry].Package)
    if owner==nil||owner.Info==nil||owner.Type==nil||len(owner.Files)!=1||len(owner.Type.Imports())!=1{
        t.Fatal("actual sole local checked package/import")
    }
    info:=owner.Info
    stock:=owner.Type.Imports()[0]
    if stock==nil||stock.Path()!="encoding/binary"||!p.StockPaths[stock.Path()]||p.packageIDs[stock]!=0{
        t.Fatal("actual external canonical encoding/binary")
    }
    put,ok:=stock.Scope().Lookup("PutUvarint").(*types.Func)
    if !ok||put==nil||put.Pkg()!=stock||put.Origin()!=put{t.Fatal("actual canonical stock Put")}
    if op,matched,e:=typedIRVarintSignature(put);e!=nil||!matched||!op.put{t.Fatal("actual established Put stock declaration",e)}
    lookup:=func(name string)(*types.Func,*ast.FuncDecl){
        fn,ok:=owner.Type.Scope().Lookup(name).(*types.Func)
        if !ok||fn==nil||fn.Pkg()!=owner.Type||fn.Origin()!=fn{t.Fatal("actual checked local declaration",name)}
        var d *ast.FuncDecl
        for _,node:=range owner.Files[0].Decls{
            if v,ok:=node.(*ast.FuncDecl);ok&&info.Defs[v.Name]==fn{
                if d!=nil{t.Fatal("duplicate actual checked declaration")};d=v
            }
        }
        if d==nil||d.Body==nil{t.Fatal("actual checked local body",name)}
        return fn,d
    }
    width,widthDecl:=lookup("spanwidth")
    encoder,encoderDecl:=lookup("encodeFields")
    byts:=types.NewSlice(types.Typ[types.Uint8])
    usize,integer:=types.Typ[types.Uint64],types.Typ[types.Int]
    sig:=func(fn *types.Func,params []types.Type,result types.Type)*types.Signature{
        s,ok:=fn.Type().(*types.Signature)
        if !ok||s.Recv()!=nil||s.Variadic()||s.TypeParams()!=nil&&s.TypeParams().Len()!=0||
            s.Params().Len()!=len(params)||s.Results().Len()!=1||s.Results().At(0).Name()!=""||
            !types.Identical(s.Results().At(0).Type(),result){t.Fatal("actual local checked signature",fn)}
        for j,typ:=range params{if !types.Identical(s.Params().At(j).Type(),typ){t.Fatal("actual checked formal",fn,j)}}
        return s
    }
    ws:=sig(width,[]types.Type{usize},integer)
    es:=sig(encoder,[]types.Type{usize,usize,usize},byts)
    use:=func(e ast.Expr,v *types.Var)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==v}
    isUint:=func(e ast.Expr,n uint64)bool{
        tv:=info.Types[ast.Unparen(e)];if tv.Value==nil||tv.Type==nil||!types.Identical(tv.Type,usize){return false}
        v,ok:=constant.Uint64Val(tv.Value);return ok&&v==n
    }
    isInt:=func(e ast.Expr,n int64)bool{
        tv:=info.Types[ast.Unparen(e)];if tv.Value==nil||tv.Type==nil||!types.Identical(types.Default(tv.Type),integer){return false}
        v,ok:=constant.Int64Val(tv.Value);return ok&&v==n
    }
    if len(widthDecl.Body.List)!=1{t.Fatal("actual semantic width helper")}
    sw,ok:=widthDecl.Body.List[0].(*ast.SwitchStmt)
    if !ok||sw.Init!=nil||sw.Tag!=nil||sw.Body==nil||len(sw.Body.List)!=10{t.Fatal("actual width partition")}
    for j,statement:=range sw.Body.List{
        clause,ok:=statement.(*ast.CaseClause)
        if !ok||len(clause.Body)!=1{t.Fatal("actual width clause",j)}
        ret,ok:=clause.Body[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1||!isInt(ret.Results[0],int64(j+1)){t.Fatal("actual width return",j)}
        if j==9{if len(clause.List)!=0{t.Fatal("actual width default")};continue}
        if len(clause.List)!=1{t.Fatal("actual width threshold arity",j)}
        cmp,ok:=ast.Unparen(clause.List[0]).(*ast.BinaryExpr)
        if !ok||cmp.Op!=token.LSS||!use(cmp.X,ws.Params().At(0))||!isUint(cmp.Y,uint64(1)<<uint(7*(j+1))){
            t.Fatal("actual width checked uint64 threshold",j)
        }
    }

    body:=encoderDecl.Body.List
    if len(body)!=6{t.Fatal("actual fixed three-field encoder body")}
    definition:=func(st ast.Stmt,typ types.Type)(*ast.AssignStmt,*types.Var){
        a,ok:=st.(*ast.AssignStmt)
        if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{t.Fatal("actual local definition")}
        id,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident)
        if !ok{t.Fatal("actual local definition identifier")}
        v,ok:=info.Defs[id].(*types.Var)
        if !ok||v==nil||!types.Identical(v.Type(),typ){t.Fatal("actual checked local definition")}
        return a,v
    }
    outDef,outVar:=definition(body[0],byts)
    offsetDef,offVar:=definition(body[1],integer)
    if outVar==offVar||!isInt(offsetDef.Rhs[0],4){t.Fatal("actual allocation/cursor starting header")}
    allocation,ok:=ast.Unparen(outDef.Rhs[0]).(*ast.CallExpr)
    if !ok||len(allocation.Args)!=2||allocation.Ellipsis.IsValid()||
        !types.Identical(info.TypeOf(allocation),byts)||!types.Identical(info.TypeOf(allocation.Args[0]),byts){
        t.Fatal("actual checked byte allocation")
    }
    makeName,ok:=ast.Unparen(allocation.Fun).(*ast.Ident)
    if !ok||info.Uses[makeName]!=types.Universe.Lookup("make"){t.Fatal("actual universe make")}
    var widthCalls [3]*ast.CallExpr
    var sums [3]*ast.BinaryExpr
    head:=allocation.Args[1]
    // The actual source is left associative 4 + width(a) + width(b)
    // + width(c); retain each source arithmetic/call node, not just
    // equal counts or a guessed length formula.
    for j:=2;j>=0;j--{
        sum,ok:=ast.Unparen(head).(*ast.BinaryExpr)
        if !ok||sum.Op!=token.ADD||!types.Identical(info.TypeOf(sum),integer){t.Fatal("actual checked allocation sum",j)}
        call,ok:=ast.Unparen(sum.Y).(*ast.CallExpr)
        if !ok||len(call.Args)!=1||call.Ellipsis.IsValid()||!types.Identical(info.TypeOf(call),integer)||
            !use(call.Args[0],es.Params().At(j)){t.Fatal("actual width argument in allocation",j)}
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
        if !ok||info.Uses[id]!=width{t.Fatal("actual local width call object",j)}
        widthCalls[j],sums[j],head=call,sum,sum.X
    }
    if !isInt(head,4){t.Fatal("actual allocation header constant")}
    var assigns [3]*ast.AssignStmt
    var putCalls [3]*ast.CallExpr
    var views [3]*ast.SliceExpr
    for j,st:=range body[2:5]{
        a,ok:=st.(*ast.AssignStmt)
        if !ok||a.Tok!=token.ADD_ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1||!use(a.Lhs[0],offVar){
            t.Fatal("actual checked sequential cursor update",j)
        }
        call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
        if !ok||len(call.Args)!=2||call.Ellipsis.IsValid()||!use(call.Args[1],es.Params().At(j))||
            !types.Identical(info.TypeOf(call),integer){t.Fatal("actual same width and Put scalar formal",j)}
        selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
        if !ok||info.Selections[selector]!=nil||info.Uses[selector.Sel]!=put{t.Fatal("actual canonical direct Put",j)}
        view,ok:=ast.Unparen(call.Args[0]).(*ast.SliceExpr)
        if !ok||view.Slice3||view.Low==nil||view.High!=nil||view.Max!=nil||
            !use(view.X,outVar)||!use(view.Low,offVar)||!types.Identical(info.TypeOf(view),byts){
            t.Fatal("actual same allocated descriptor and cursor suffix",j)
        }
        assigns[j],putCalls[j],views[j]=a,call,view
    }
    ret,ok:=body[5].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1||!use(ret.Results[0],outVar){t.Fatal("actual allocated descriptor return")}
    counts:=map[*types.Var]int{}
    ast.Inspect(encoderDecl.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok{if v,ok:=info.Uses[id].(*types.Var);ok{counts[v]++}}
        return true
    })
    if counts[outVar]!=4||counts[offVar]!=6{t.Fatal("actual exact cursor and descriptor source uses")}
    for j:=0;j<3;j++{if counts[es.Params().At(j)]!=2{t.Fatal("actual immutable paired scalar source uses",j)}}

    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||bindings==nil{t.Fatal("actual reachable checked graph",err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal("actual lowered checked graph",err)}
    frame:=func(fn *types.Func,d *ast.FuncDecl)*IRFunction{
        var result *IRFunction
        for _,f:=range p.Functions{
            if f.Decl!=d{continue}
            if result!=nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=fn||
                f.Instance==0||p.Function(f.Symbol)!=f||f.Body!=d.Body||f.Receiver!=0||f.Closure!=0||f.InitOwner{
                t.Fatal("actual checked local frame identity",fn)
            }
            result=f
        }
        if result==nil{t.Fatal("missing actual checked local frame",fn)}
        return result
    }
    wf,ef:=frame(width,widthDecl),frame(encoder,encoderDecl)
    if ef.Entry==0||int(ef.Entry)>=len(ef.Blocks)||len(ef.Params)!=3{t.Fatal("actual straight-line encoder frame")}
    block:=ef.Blocks[ef.Entry]
    if block.ID!=ef.Entry||block.Term.Kind!=IRReturn||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=0{
        t.Fatal("actual finite sequential encoder termination")
    }
    for _,other:=range ef.Blocks[1:]{
        if other.ID!=ef.Entry&&(len(other.Instrs)!=0||other.Term.Kind!=IRUnreachable||len(other.Term.Targets)!=0){
            t.Fatal("unexpected extra actual encoder block")
        }
    }
    type point struct{index int;op IRInstr}
    find:=func(n ast.Node,op IROp,tok token.Token)point{
        var result point;count:=0
        for j,i:=range block.Instrs{
            if i.Span==p.Span(ef.File,n)&&i.Op==op&&(tok==token.ILLEGAL||i.Token==tok){result=point{j,i};count++}
        }
        if count!=1{t.Fatal("nonunique actual encoder source IR",op,tok,n.Pos(),count)}
        return result
    }
    producer:=map[IRValueID]point{}
    for j,i:=range block.Instrs{for _,v:=range i.Results{
        if v==0||int(v)>=len(ef.Values)||ef.Values[v].ID!=v{t.Fatal("actual valid encoder SSA result")}
        if _,ok:=producer[v];ok{t.Fatal("duplicate actual encoder SSA producer")};producer[v]=point{j,i}
    }}
    valueType:=func(id IRValueID,typ types.Type)bool{
        if id==0||int(id)>=len(ef.Values){return false};k:=ef.Values[id].Type
        return k!=0&&int(k)<len(p.Types)&&p.Types[k].Go!=nil&&types.Identical(p.Types[k].Go,typ)
    }
    slot:=func(id IRPlaceID,v *types.Var)bool{
        if id==0||int(id)>=len(ef.Places){return false}
        place:=ef.Places[id]
        return place.ID==id&&place.Kind==IRPlaceSymbol&&place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&
            p.Symbols[place.Symbol].Object==v&&place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
    }
    load:=func(id IRValueID,v *types.Var)(point,bool){
        pt,ok:=producer[id];i:=pt.op
        return pt,ok&&i.Op==IRLoad&&len(i.Inputs)==0&&len(i.Results)==1&&len(i.Places)==1&&
            slot(i.Places[0],v)&&valueType(id,v.Type())
    }
    number:=func(id IRValueID,n int64)bool{
        pt,ok:=producer[id]
        if !ok||pt.op.Op!=IRConst||pt.op.Constant==nil||!valueType(id,integer){return false}
        x,ok:=constant.Int64Val(pt.op.Constant);return ok&&x==n
    }
    store:=func(pt point,v *types.Var,id IRValueID)bool{
        i:=pt.op
        return i.Op==IRStore&&len(i.Inputs)==1&&i.Inputs[0]==id&&len(i.Places)==1&&slot(i.Places[0],v)
    }
    direct:=func(i IRInstr,fn *types.Func)bool{
        return i.Op==IRCall&&i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==fn&&
            i.Callee==0&&i.Receiver==IRReceiverNone&&i.Closure==0&&!i.Spread&&!i.Ellipsis&&len(i.Places)==0
    }
    base:=find(head,IRConst,token.ILLEGAL)
    if len(base.op.Results)!=1||!number(base.op.Results[0],4){t.Fatal("actual allocation header SSA")}
    prev:=base
    for j:=0;j<3;j++{
        wc:=find(widthCalls[j],IRCall,token.ILLEGAL)
        sum:=find(sums[j],IRBinary,token.ADD)
        if !direct(wc.op,width)||wc.op.Symbol!=wf.Symbol||wc.op.Instance!=wf.Instance||
            len(wc.op.Inputs)!=1||len(wc.op.Results)!=1||!valueType(wc.op.Results[0],integer)||
            len(sum.op.Inputs)!=2||len(sum.op.Results)!=1||!valueType(sum.op.Results[0],integer)||
            sum.op.Inputs[0]!=prev.op.Results[0]||sum.op.Inputs[1]!=wc.op.Results[0]{
            t.Fatal("actual concrete ordered allocation-width call and sum SSA",j)
        }
        arg,ok:=load(wc.op.Inputs[0],es.Params().At(j))
        if !ok||arg.op.Span!=p.Span(ef.File,ast.Unparen(widthCalls[j].Args[0]))||
            prev.index>=arg.index||arg.index>=wc.index||wc.index>=sum.index{
            t.Fatal("actual allocation left-to-right scalar/sum order",j)
        }
        prev=sum
    }
    mk:=find(allocation,IRMake,token.ILLEGAL)
    if mk.op.Symbol==0||int(mk.op.Symbol)>=len(p.Symbols)||p.Symbols[mk.op.Symbol].Object!=types.Universe.Lookup("make")||
        len(mk.op.Inputs)!=1||len(mk.op.Results)!=1||mk.op.Inputs[0]!=prev.op.Results[0]||
        !valueType(mk.op.Results[0],byts)||prev.index>=mk.index{t.Fatal("actual allocation consumes exact finite total")}
    outStore:=find(outDef,IRStore,token.ILLEGAL)
    if !store(outStore,outVar,mk.op.Results[0])||mk.index>=outStore.index{t.Fatal("actual allocated descriptor store")}
    offConst:=find(offsetDef.Rhs[0],IRConst,token.ILLEGAL)
    offStore:=find(offsetDef,IRStore,token.ILLEGAL)
    if len(offConst.op.Results)!=1||!number(offConst.op.Results[0],4)||!store(offStore,offVar,offConst.op.Results[0])||
        outStore.index>=offConst.index||offConst.index>=offStore.index{t.Fatal("actual initial cursor store")}
    expectedStores:=map[int]bool{outStore.index:true,offStore.index:true}
    cursor:=offStore
    for j:=0;j<3;j++{
        view:=find(views[j],IRSliceView,token.ILLEGAL)
        call:=find(putCalls[j],IRCall,token.ILLEGAL)
        sum:=find(assigns[j],IRBinary,token.ADD)
        update:=find(assigns[j],IRStore,token.ILLEGAL)
        if view.op.BoundMask!=1||len(view.op.Places)!=0||len(view.op.Inputs)!=2||len(view.op.Results)!=1||
            !valueType(view.op.Results[0],byts)||!direct(call.op,put)||len(call.op.Inputs)!=2||len(call.op.Results)!=1||
            call.op.Inputs[0]!=view.op.Results[0]||!valueType(call.op.Results[0],integer)||
            len(sum.op.Inputs)!=2||len(sum.op.Results)!=1||sum.op.Inputs[1]!=call.op.Results[0]||
            !valueType(sum.op.Results[0],integer)||!store(update,offVar,sum.op.Results[0]){
            t.Fatal("actual canonical Put writes sampled suffix and returned count updates cursor",j)
        }
        descriptor,ok:=load(view.op.Inputs[0],outVar)
        position,yes:=load(view.op.Inputs[1],offVar)
        scalar,found:=load(call.op.Inputs[1],es.Params().At(j))
        old,valid:=load(sum.op.Inputs[0],offVar)
        if !ok||!yes||!found||!valid||cursor.index>=descriptor.index||descriptor.index>=position.index||
            position.index>=view.index||view.index>=scalar.index||scalar.index>=call.index||
            call.index>=old.index||old.index>=sum.index||sum.index>=update.index||
            descriptor.op.Span!=p.Span(ef.File,ast.Unparen(views[j].X))||
            position.op.Span!=p.Span(ef.File,ast.Unparen(views[j].Low))||
            scalar.op.Span!=p.Span(ef.File,ast.Unparen(putCalls[j].Args[1]))||
            old.op.Span!=p.Span(ef.File,assigns[j])||old.op.Places[0]!=update.op.Places[0]{
            t.Fatal("actual sampled cursor, RHS Put, old-cursor read and update sequence",j)
        }
        expectedStores[update.index]=true
        cursor=update
    }
    for j,i:=range block.Instrs{
        if i.Op!=IRStore{continue}
        if len(i.Places)!=1{t.Fatal("actual encoder store arity")}
        if slot(i.Places[0],outVar)||slot(i.Places[0],offVar){
            if !expectedStores[j]{t.Fatal("unexpected actual descriptor/cursor store")}
        }else{t.Fatal("unexpected other actual encoder store")}
    }
    final,ok:=load(block.Term.Inputs[0],outVar)
    if !ok||final.index<=cursor.index||final.op.Span!=p.Span(ef.File,ast.Unparen(ret.Results[0]))||
        block.Term.Span!=p.Span(ef.File,ret){t.Fatal("actual original allocated descriptor returned after all cursor updates")}

    // Production compiler only: current unguarded cursor source still
    // fails before publication at the first actual canonical Put call.
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    out:=filepath.Join(root,"output")
    cmd:=exec.Command(executable,"-test.run=^TestTypedIROrdinaryPutUvarintProvedViewCLIChild$","--","translate",
        "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
    cmd.Env=append(os.Environ(),"RG_ORDINARY_PUTUVARINT_PROVED_VIEW_CHILD=1")
    var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
    err=cmd.Run()
    status,ok:=err.(*exec.ExitError)
    if !ok||status.ExitCode()!=2||stdout.Len()!=0{t.Fatalf("expected actual finite cursor source refusal: %v %s %s",err,stdout.String(),stderr.String())}
    var refusal Reject
    pos:=p.Compiler.fs.PositionFor(putCalls[0].Pos(),false)
    if err=json.Unmarshal(stderr.Bytes(),&refusal);err!=nil||refusal.Code!="typed-ir-unsupported"||
        refusal.Detail!="canonical binary PutUvarint requires a proved sufficient byte slice view or exact whole-formal length guard"||
        ef.File==0||int(ef.File)>=len(p.Files)||refusal.Path!=p.Files[ef.File].Path||
        refusal.Line!=pos.Line||refusal.Column!=pos.Column{
        t.Fatalf("different actual finite cursor source boundary: %v %s",err,stderr.String())
    }
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected ordinary published crate",err)}
    for path,body:=range files{
        raw,e:=os.ReadFile(filepath.Join(source,path));if e!=nil||string(raw)!=body{t.Fatal("source changed",path,e)}
    }
}
