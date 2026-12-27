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

// Source-only neutral boundary: independently checked exact uint64
// varint width helper and the same dynamic scalar in a guarded stock
// Put suffix. This measures a missing proof, not runtime or cursor
// allocation semantics, and is not a product eligibility grant.
func TestTypedIROrdinaryPutUvarintExactWidthSourceBoundary(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("physical private root",err)}
    const helper = `func encodedWidth(v uint64) int {
    switch {
    case v < 1<<7: return 1
    case v < 1<<14: return 2
    case v < 1<<21: return 3
    case v < 1<<28: return 4
    case v < 1<<35: return 5
    case v < 1<<42: return 6
    case v < 1<<49: return 7
    case v < 1<<56: return 8
    case v < 1<<63: return 9
    default: return 10
    }
}
`
    const fixture = "package main\nimport \"encoding/binary\"\n"+helper+`
func write(dst []byte,pos int,v uint64)int{
    if pos>=0 {
        if len(dst)-pos>=encodedWidth(v){
            return binary.PutUvarint(dst[pos:],v)
        }
    }
    return -1
}
func main(){
    dst:=make([]byte,6)
    println(write(dst,5,127),write(dst,4,128),write(dst,3,16384))
}
`
    const widthOnly = "package main\n"+helper+`
func main(){println(encodedWidth(0),encodedWidth(128),encodedWidth(^uint64(0)))}
`
    writeSource:=func(name,body string)string{
        src:=filepath.Join(root,name)
        if err:=os.Mkdir(src,0700);err!=nil{t.Fatal(err)}
        if err:=os.WriteFile(filepath.Join(src,"go.mod"),[]byte("module example.test/ordinaryvarintwidth\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
        if err:=os.WriteFile(filepath.Join(src,"main.go"),[]byte(body),0600);err!=nil{t.Fatal(err)}
        return src
    }
    source:=writeSource("source",fixture)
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
        t.Fatal("actual sole local package and checked stock import")
    }
    info:=owner.Info
    stock:=owner.Type.Imports()[0]
    if stock==nil||stock.Path()!="encoding/binary"||!p.StockPaths[stock.Path()]||p.packageIDs[stock]!=0{
        t.Fatal("actual external canonical encoding/binary")
    }
    put,ok:=stock.Scope().Lookup("PutUvarint").(*types.Func)
    if !ok||put==nil||put.Pkg()!=stock||put.Origin()!=put{t.Fatal("actual canonical Put")}
    if x,matched,e:=typedIRVarintSignature(put);e!=nil||!matched||!x.put{t.Fatal("actual established stock Put declaration",e)}
    lookup:=func(name string)(*types.Func,*ast.FuncDecl){
        fn,ok:=owner.Type.Scope().Lookup(name).(*types.Func)
        if !ok||fn==nil||fn.Pkg()!=owner.Type||fn.Origin()!=fn{t.Fatal("actual local checked declaration",name)}
        var d *ast.FuncDecl
        for _,node:=range owner.Files[0].Decls{
            if v,ok:=node.(*ast.FuncDecl);ok&&info.Defs[v.Name]==fn{
                if d!=nil{t.Fatal("duplicate actual checked declaration")};d=v
            }
        }
        if d==nil||d.Body==nil{t.Fatal("actual local checked body",name)}
        return fn,d
    }
    width,widthDecl:=lookup("encodedWidth")
    writer,writerDecl:=lookup("write")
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
    cs:=sig(writer,[]types.Type{byts,integer,usize},integer)
    isUse:=func(e ast.Expr,v *types.Var)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==v}
    exactUint:=func(e ast.Expr,n uint64)bool{
        tv:=info.Types[ast.Unparen(e)];if tv.Value==nil||tv.Type==nil||!types.Identical(tv.Type,usize){return false}
        x,ok:=constant.Uint64Val(tv.Value);return ok&&x==n
    }
    exactInt:=func(e ast.Expr,n int64)bool{
        tv:=info.Types[ast.Unparen(e)];if tv.Value==nil||tv.Type==nil||!types.Identical(types.Default(tv.Type),integer){return false}
        x,ok:=constant.Int64Val(tv.Value);return ok&&x==n
    }
    if len(widthDecl.Body.List)!=1{t.Fatal("actual width body")}
    sw,ok:=widthDecl.Body.List[0].(*ast.SwitchStmt)
    if !ok||sw.Init!=nil||sw.Tag!=nil||sw.Body==nil||len(sw.Body.List)!=10{t.Fatal("actual width expressionless threshold partition")}
    var compares []*ast.BinaryExpr
    var returns []*ast.ReturnStmt
    for j,statement:=range sw.Body.List{
        clause,ok:=statement.(*ast.CaseClause)
        if !ok||len(clause.Body)!=1{t.Fatal("actual width clause",j)}
        ret,ok:=clause.Body[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1||!exactInt(ret.Results[0],int64(j+1)){t.Fatal("actual width return",j)}
        returns=append(returns,ret)
        if j==9{if len(clause.List)!=0{t.Fatal("actual width default")};continue}
        if len(clause.List)!=1{t.Fatal("actual width single threshold",j)}
        cmp,ok:=ast.Unparen(clause.List[0]).(*ast.BinaryExpr)
        if !ok||cmp.Op!=token.LSS||!isUse(cmp.X,ws.Params().At(0))||!exactUint(cmp.Y,uint64(1)<<uint(7*(j+1))){
            t.Fatal("actual checked unsigned threshold",j)
        }
        compares=append(compares,cmp)
    }

    if len(writerDecl.Body.List)!=2{t.Fatal("actual guarded suffix source body")}
    outer,ok:=writerDecl.Body.List[0].(*ast.IfStmt)
    if !ok||outer.Init!=nil||outer.Else!=nil||outer.Body==nil||len(outer.Body.List)!=1{t.Fatal("actual nonnegative guard")}
    outerCmp,ok:=ast.Unparen(outer.Cond).(*ast.BinaryExpr)
    if !ok||outerCmp.Op!=token.GEQ||!isUse(outerCmp.X,cs.Params().At(1))||!exactInt(outerCmp.Y,0){t.Fatal("actual checked nonnegative position")}
    inner,ok:=outer.Body.List[0].(*ast.IfStmt)
    if !ok||inner.Init!=nil||inner.Else!=nil||inner.Body==nil||len(inner.Body.List)!=1{t.Fatal("actual remaining-width guard")}
    innerCmp,ok:=ast.Unparen(inner.Cond).(*ast.BinaryExpr)
    if !ok||innerCmp.Op!=token.GEQ{t.Fatal("actual remaining-width comparison")}
    diff,ok:=ast.Unparen(innerCmp.X).(*ast.BinaryExpr)
    if !ok||diff.Op!=token.SUB||!isUse(diff.Y,cs.Params().At(1))||!types.Identical(info.TypeOf(diff),integer){t.Fatal("actual remaining-length subtraction")}
    lenCall,ok:=ast.Unparen(diff.X).(*ast.CallExpr)
    if !ok||len(lenCall.Args)!=1||!isUse(lenCall.Args[0],cs.Params().At(0)){t.Fatal("actual len operand")}
    lenName,ok:=ast.Unparen(lenCall.Fun).(*ast.Ident)
    if !ok||info.Uses[lenName]!=types.Universe.Lookup("len"){t.Fatal("actual universe len")}
    widthCall,ok:=ast.Unparen(innerCmp.Y).(*ast.CallExpr)
    if !ok||len(widthCall.Args)!=1||widthCall.Ellipsis.IsValid()||!isUse(widthCall.Args[0],cs.Params().At(2))||
        !types.Identical(info.TypeOf(widthCall),integer){t.Fatal("actual width scalar/result")}
    widthName,ok:=ast.Unparen(widthCall.Fun).(*ast.Ident)
    if !ok||info.Uses[widthName]!=width{t.Fatal("actual local width direct object")}
    ret,ok:=inner.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{t.Fatal("actual true return")}
    putCall,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
    if !ok||len(putCall.Args)!=2||putCall.Ellipsis.IsValid()||!isUse(putCall.Args[1],cs.Params().At(2)){t.Fatal("actual same scalar in Put")}
    sel,ok:=ast.Unparen(putCall.Fun).(*ast.SelectorExpr)
    if !ok||info.Selections[sel]!=nil||info.Uses[sel.Sel]!=put{t.Fatal("actual canonical direct Put object")}
    view,ok:=ast.Unparen(putCall.Args[0]).(*ast.SliceExpr)
    if !ok||view.Slice3||view.Low==nil||view.High!=nil||view.Max!=nil||
        !isUse(view.X,cs.Params().At(0))||!isUse(view.Low,cs.Params().At(1))||!types.Identical(info.TypeOf(view),byts){
        t.Fatal("actual same descriptor/position implicit-high suffix")
    }
    no,ok:=writerDecl.Body.List[1].(*ast.ReturnStmt)
    if !ok||len(no.Results)!=1||!exactInt(no.Results[0],-1){t.Fatal("actual false return")}
    counts:=map[*types.Var]int{}
    ast.Inspect(writerDecl.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok{if v,ok:=info.Uses[id].(*types.Var);ok{counts[v]++}}
        return true
    })
    for j,want:=range []int{2,3,2}{if counts[cs.Params().At(j)]!=want{t.Fatal("actual immutable source uses",j,counts)}}

    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||bindings==nil{t.Fatal("actual reachable checked graph",err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal("actual lowered checked graph",err)}
    getFrame:=func(fn *types.Func,d *ast.FuncDecl)*IRFunction{
        var result *IRFunction
        for _,f:=range p.Functions{
            if f.Decl!=d{continue}
            if result!=nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=fn||
                f.Body!=d.Body||f.Receiver!=0||f.Closure!=0||f.InitOwner{t.Fatal("actual frame identity",fn)}
            result=f
        }
        if result==nil{t.Fatal("missing actual frame",fn)}
        return result
    }
    wf,cf:=getFrame(width,widthDecl),getFrame(writer,writerDecl)
    type point struct{block IRBlockID;index int;op IRInstr}
    find:=func(f *IRFunction,n ast.Node,op IROp,tok token.Token)point{
        var result point;count:=0
        for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{
            if i.Span==p.Span(f.File,n)&&i.Op==op&&(tok==token.ILLEGAL||i.Token==tok){result=point{b.ID,j,i};count++}
        }}
        if count!=1{t.Fatal("nonunique actual source IR instruction",op,tok,n.Pos(),count)}
        return result
    }
    producers:=func(f *IRFunction)map[IRValueID]point{
        result:=map[IRValueID]point{}
        for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{for _,v:=range i.Results{
            if v==0||int(v)>=len(f.Values){t.Fatal("invalid actual SSA result")}
            if _,ok:=result[v];ok{t.Fatal("duplicate actual SSA producer")};result[v]=point{b.ID,j,i}
        }}}
        return result
    }
    wp,cp:=producers(wf),producers(cf)
    actualType:=func(f *IRFunction,id IRValueID,typ types.Type)bool{
        if id==0||int(id)>=len(f.Values){return false};k:=f.Values[id].Type
        return k!=0&&int(k)<len(p.Types)&&p.Types[k].Go!=nil&&types.Identical(p.Types[k].Go,typ)
    }
    whole:=func(f *IRFunction,ps map[IRValueID]point,id IRValueID,v *types.Var)bool{
        a,ok:=ps[id];i:=a.op
        if !ok||i.Op!=IRLoad||len(i.Inputs)!=0||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places)||!actualType(f,id,v.Type()){return false}
        place:=f.Places[i.Places[0]]
        return place.Kind==IRPlaceSymbol&&place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&p.Symbols[place.Symbol].Object==v&&
            place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
    }
    num:=func(ps map[IRValueID]point,id IRValueID,n uint64)bool{
        a,ok:=ps[id];if !ok||a.op.Op!=IRConst||a.op.Constant==nil{return false}
        v,ok:=constant.Uint64Val(a.op.Constant);return ok&&v==n
    }
    branch:=wf.Entry
    for j,n:=range compares{
        lt:=find(wf,n,IRBinary,token.LSS)
        eq:=find(wf,n,IRBinary,token.EQL)
        if lt.block!=branch||eq.block!=branch||lt.index>=eq.index||len(lt.op.Inputs)!=2||len(lt.op.Results)!=1||
            !whole(wf,wp,lt.op.Inputs[0],ws.Params().At(0))||!actualType(wf,lt.op.Inputs[1],usize)||
            !num(wp,lt.op.Inputs[1],uint64(1)<<uint(7*(j+1)))||len(eq.op.Inputs)!=2||len(eq.op.Results)!=1{
            t.Fatal("actual ordered checked threshold SSA",j)
        }
        // The ordinary expressionless switch compares against a
        // captured typed true. Its source comparison may remain
        // checked untyped bool and have exactly one contextual bool
        // conversion before that equality; retain actual SSA custody.
        value:=lt.op.Results[0]
        if eq.op.Inputs[1]!=value{
            converted,ok:=wp[eq.op.Inputs[1]]
            if !ok||converted.block!=branch||converted.index<=lt.index||converted.index>=eq.index||
                converted.op.Op!=IRConvert||converted.op.Span!=p.Span(wf.File,n)||
                len(converted.op.Inputs)!=1||converted.op.Inputs[0]!=value||
                !actualType(wf,value,types.Typ[types.UntypedBool])||
                !actualType(wf,eq.op.Inputs[1],types.Typ[types.Bool]){t.Fatal("actual contextual width comparison",j)}
        }else if !actualType(wf,value,types.Typ[types.Bool])&&!actualType(wf,value,types.Typ[types.UntypedBool]){
            t.Fatal("actual checked width comparison boolean",j)
        }
        tag,ok:=wp[eq.op.Inputs[0]]
        if !ok||tag.op.Op!=IRConst||tag.op.Constant==nil||tag.op.Constant.Kind()!=constant.Bool||!constant.BoolVal(tag.op.Constant){t.Fatal("actual expressionless switch true tag")}
        term:=wf.Blocks[branch].Term
        if term.Kind!=IRBranch||len(term.Inputs)!=1||term.Inputs[0]!=eq.op.Results[0]||len(term.Targets)!=2{t.Fatal("actual threshold branch",j)}
        yes:=wf.Blocks[term.Targets[0]].Term
        if yes.Kind!=IRReturn||yes.Span!=p.Span(wf.File,returns[j])||len(yes.Inputs)!=1||
            !actualType(wf,yes.Inputs[0],integer)||!num(wp,yes.Inputs[0],uint64(j+1)){t.Fatal("actual width return SSA",j)}
        branch=term.Targets[1]
    }
    miss:=wf.Blocks[branch].Term
    if miss.Kind!=IRJump||len(miss.Targets)!=1{t.Fatal("actual default width edge")}
    defaultRet:=wf.Blocks[miss.Targets[0]].Term
    if defaultRet.Kind!=IRReturn||defaultRet.Span!=p.Span(wf.File,returns[9])||len(defaultRet.Inputs)!=1||
        !actualType(wf,defaultRet.Inputs[0],integer)||!num(wp,defaultRet.Inputs[0],10){t.Fatal("actual checked default width result")}

    wc:=find(cf,widthCall,IRCall,token.ILLEGAL)
    pc:=find(cf,putCall,IRCall,token.ILLEGAL)
    exactCall:=func(i IRInstr,fn *types.Func)bool{return i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==fn&&
        i.Callee==0&&i.Receiver==IRReceiverNone&&i.Closure==0&&!i.Spread&&!i.Ellipsis&&len(i.Places)==0}
    if !exactCall(wc.op,width)||len(wc.op.Inputs)!=1||len(wc.op.Results)!=1||
        !whole(cf,cp,wc.op.Inputs[0],cs.Params().At(2))||!actualType(cf,wc.op.Results[0],integer)||
        !exactCall(pc.op,put)||len(pc.op.Inputs)!=2||len(pc.op.Results)!=1||
        !whole(cf,cp,pc.op.Inputs[1],cs.Params().At(2))||!actualType(cf,pc.op.Results[0],integer){
        t.Fatal("actual checked direct helper and Put same scalar SSA")
    }
    length:=find(cf,lenCall,IRLen,token.ILLEGAL)
    sub:=find(cf,diff,IRBinary,token.SUB)
    cmp:=find(cf,innerCmp,IRBinary,token.GEQ)
    outerIR:=find(cf,outerCmp,IRBinary,token.GEQ)
    sv:=find(cf,view,IRSliceView,token.ILLEGAL)
    if length.block!=wc.block||sub.block!=wc.block||cmp.block!=wc.block||
        length.index>=sub.index||sub.index>=wc.index||wc.index>=cmp.index||
        len(length.op.Inputs)!=1||len(length.op.Results)!=1||!whole(cf,cp,length.op.Inputs[0],cs.Params().At(0))||
        len(sub.op.Inputs)!=2||len(sub.op.Results)!=1||sub.op.Inputs[0]!=length.op.Results[0]||
        !whole(cf,cp,sub.op.Inputs[1],cs.Params().At(1))||len(cmp.op.Inputs)!=2||len(cmp.op.Results)!=1||
        cmp.op.Inputs[0]!=sub.op.Results[0]||cmp.op.Inputs[1]!=wc.op.Results[0]||
        sv.block!=pc.block||sv.index>=pc.index||sv.op.BoundMask!=1||len(sv.op.Places)!=0||
        len(sv.op.Inputs)!=2||len(sv.op.Results)!=1||
        !whole(cf,cp,sv.op.Inputs[0],cs.Params().At(0))||!whole(cf,cp,sv.op.Inputs[1],cs.Params().At(1))||
        pc.op.Inputs[0]!=sv.op.Results[0]{t.Fatal("actual checked remaining-width and sampled suffix SSA")}
    first:=cf.Blocks[outerIR.block].Term
    second:=cf.Blocks[cmp.block].Term
    trueRet:=cf.Blocks[pc.block].Term
    if outerIR.block!=cf.Entry||len(outerIR.op.Inputs)!=2||len(outerIR.op.Results)!=1||
        !whole(cf,cp,outerIR.op.Inputs[0],cs.Params().At(1))||!num(cp,outerIR.op.Inputs[1],0)||
        first.Kind!=IRBranch||len(first.Inputs)!=1||first.Inputs[0]!=outerIR.op.Results[0]||len(first.Targets)!=2||first.Targets[0]!=cmp.block||
        second.Kind!=IRBranch||len(second.Inputs)!=1||second.Inputs[0]!=cmp.op.Results[0]||len(second.Targets)!=2||second.Targets[0]!=pc.block||
        trueRet.Kind!=IRReturn||trueRet.Span!=p.Span(cf.File,ret)||len(trueRet.Inputs)!=1||trueRet.Inputs[0]!=pc.op.Results[0]{
        t.Fatal("actual ordered true-edge guards and direct Put return")
    }

    // Actual production compiler-only translates the independent width
    // helper but still refuses the guarded call at its precise source
    // location. No Go or Rust workload runs in this source-only test.
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    run:=func(src,out string)(int,[]byte,[]byte){
        cmd:=exec.Command(executable,"-test.run=^TestTypedIROrdinaryPutUvarintProvedViewCLIChild$","--","translate",
            "--source",src,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
        cmd.Env=append(os.Environ(),"RG_ORDINARY_PUTUVARINT_PROVED_VIEW_CHILD=1")
        var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
        code:=0
        if err:=cmd.Run();err!=nil{e,ok:=err.(*exec.ExitError);if !ok{t.Fatal(err)};code=e.ExitCode()}
        return code,stdout.Bytes(),stderr.Bytes()
    }
    positive:=writeSource("width-only",widthOnly)
    widthOut:=filepath.Join(root,"width-output")
    code,stdout,stderr:=run(positive,widthOut)
    if code!=0||len(stderr)!=0{t.Fatalf("actual independent width source refused: %d %s %s",code,stdout,stderr)}
    if info,e:=os.Lstat(filepath.Join(widthOut,"Cargo.toml"));e!=nil||!info.Mode().IsRegular(){t.Fatal("actual independent width crate",e)}
    out:=filepath.Join(root,"output")
    code,stdout,stderr=run(source,out)
    var refusal Reject
    pos:=p.Compiler.fs.PositionFor(putCall.Pos(),false)
    if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||refusal.Code!="typed-ir-unsupported"||
        refusal.Detail!="canonical binary PutUvarint requires a proved sufficient byte slice view or exact whole-formal length guard"||
        cf.File==0||int(cf.File)>=len(p.Files)||refusal.Path!=p.Files[cf.File].Path||
        refusal.Line!=pos.Line||refusal.Column!=pos.Column{
        t.Fatalf("different actual remaining-width source boundary: %d %s %s",code,stdout,stderr)
    }
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected ordinary partial crate",err)}
    for src,want:=range map[string]string{source:fixture,positive:widthOnly}{
        got,e:=os.ReadFile(filepath.Join(src,"main.go"));if e!=nil||string(got)!=want{t.Fatal("actual input changed",src,e)}
    }
}
