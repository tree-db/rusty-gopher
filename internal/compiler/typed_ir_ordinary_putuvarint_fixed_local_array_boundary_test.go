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
    "regexp"
    "strings"
    "testing"
)

// Source-only neutral fixed local array boundary. The checked actual
// addressable [N]byte storage, full/constant-low implicit-high slice,
// direct stock call and adjacent original array loads/stores are
// observed. No array-backed Put product, runtime, pointer or bounds
// fault semantics are admitted by this diagnostic.
func TestTypedIROrdinaryPutUvarintFixedLocalArraySourceBoundary(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("physical private root",err)}
    const fixture=`package main
import "encoding/binary"
func whole(v uint64) int {
    var buf [binary.MaxVarintLen64]byte
    n:=binary.PutUvarint(buf[:],v)
    return n+int(buf[0])+int(buf[9])
}
func tail(v uint64) int {
    var prefix [1+binary.MaxVarintLen64]byte
    prefix[0]=77
    n:=binary.PutUvarint(prefix[1:],v)
    return n+int(prefix[0])+int(prefix[1])+int(prefix[10])
}
func main(){println(whole(128),tail(^uint64(0)))}
`
    const memoryControl=`package main
func whole()int{
    var buf [10]byte
    alias:=buf[:]
    alias[0]=9
    return int(buf[0])
}
func tail()int{
    var prefix [11]byte
    prefix[0]=7
    alias:=prefix[1:]
    alias[0]=9
    return int(prefix[0])+int(prefix[1])
}
func main(){println(whole(),tail())}
`
    module:="module example.test/ordinaryfixedarrayvarint\n\ngo 1.23\n"
    writeSource:=func(label,body string)string{
        src:=filepath.Join(root,label)
        if e:=os.Mkdir(src,0700);e!=nil{t.Fatal(e)}
        for path,content:=range map[string]string{"go.mod":module,"main.go":body}{
            if e:=os.WriteFile(filepath.Join(src,path),[]byte(content),0600);e!=nil{t.Fatal(e)}
        }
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
        t.Fatal("actual sole local checked package/import")
    }
    info:=owner.Info
    stock:=owner.Type.Imports()[0]
    if stock==nil||stock.Path()!="encoding/binary"||!p.StockPaths[stock.Path()]||p.packageIDs[stock]!=0{
        t.Fatal("actual canonical stock binary import")
    }
    put,ok:=stock.Scope().Lookup("PutUvarint").(*types.Func)
    max,yes:=stock.Scope().Lookup("MaxVarintLen64").(*types.Const)
    if !ok||!yes||put==nil||max==nil||put.Pkg()!=stock||put.Origin()!=put||max.Pkg()!=stock{
        t.Fatal("actual canonical binary declarations")
    }
    maxValue,ok:=constant.Int64Val(max.Val())
    if !ok||maxValue!=10{t.Fatal("actual checked stock max width")}
    if op,matched,e:=typedIRVarintSignature(put);e!=nil||!matched||!op.put{t.Fatal("actual stock Put declaration",e)}
    byts:=types.NewSlice(types.Typ[types.Uint8])
    integer,usize:=types.Typ[types.Int],types.Typ[types.Uint64]
    use:=func(e ast.Expr,v *types.Var)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&info.Uses[id]==v}
    intConst:=func(expr ast.Expr,value int64)bool{
        tv:=info.Types[ast.Unparen(expr)]
        if tv.Value==nil||tv.Value.Kind()!=constant.Int||tv.Type==nil||!types.Identical(types.Default(tv.Type),integer){return false}
        n,ok:=constant.Int64Val(tv.Value);return ok&&n==value
    }
    type row struct{
        fn *types.Func
        decl *ast.FuncDecl
        spec *ast.ValueSpec
        array,result,scalar *types.Var
        arrayType *types.Array
        length,low int64
        mask uint8
        write *ast.AssignStmt
        writeIndex *ast.IndexExpr
        assign *ast.AssignStmt
        call *ast.CallExpr
        view *ast.SliceExpr
        ret *ast.ReturnStmt
        resultUse *ast.Ident
        reads []*ast.IndexExpr
        readIndices []int64
    }
    rows:=map[*ast.FuncDecl]*row{}
    for _,spec:=range []struct{label string;length,low int64;reads []int64}{{"whole",10,0,[]int64{0,9}},{"tail",11,1,[]int64{0,1,10}}}{
        fn,ok:=owner.Type.Scope().Lookup(spec.label).(*types.Func)
        if !ok||fn==nil||fn.Pkg()!=owner.Type||fn.Origin()!=fn{t.Fatal("actual local checked function",spec.label)}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=1||
            !types.Identical(sig.Params().At(0).Type(),usize)||!types.Identical(sig.Results().At(0).Type(),integer){
            t.Fatal("actual local scalar/result signature",spec.label)
        }
        x:=&row{fn:fn,scalar:sig.Params().At(0),length:spec.length,low:spec.low,readIndices:spec.reads}
        for _,node:=range owner.Files[0].Decls{
            if d,ok:=node.(*ast.FuncDecl);ok&&info.Defs[d.Name]==fn{
                if x.decl!=nil{t.Fatal("duplicate actual source function")};x.decl=d
            }
        }
        wantStatements:=3
        if x.low!=0{wantStatements++;x.mask=1}
        if x.decl==nil||x.decl.Body==nil||len(x.decl.Body.List)!=wantStatements{t.Fatal("actual local array source shape")}
        body:=x.decl.Body.List
        statement,ok:=body[0].(*ast.DeclStmt)
        if !ok{t.Fatal("actual explicit local array declaration")}
        declaration,ok:=statement.Decl.(*ast.GenDecl)
        if !ok||declaration.Tok!=token.VAR||len(declaration.Specs)!=1{t.Fatal("actual var declaration")}
        v,ok:=declaration.Specs[0].(*ast.ValueSpec)
        if !ok||len(v.Names)!=1||len(v.Values)!=0||v.Type==nil{t.Fatal("actual no-initializer local array spec")}
        arraySyntax,ok:=ast.Unparen(v.Type).(*ast.ArrayType)
        if !ok||arraySyntax.Len==nil{t.Fatal("actual explicit array syntax")}
        variable,ok:=info.Defs[v.Names[0]].(*types.Var)
        if !ok||variable==nil||variable.IsField()||variable.Parent()==owner.Type.Scope(){t.Fatal("actual checked local array variable")}
        a,ok:=variable.Type().(*types.Array)
        if !ok||a.Len()!=x.length||!types.Identical(a.Elem(),types.Typ[types.Uint8])||
            !types.Identical(info.TypeOf(v.Type),a)||!intConst(arraySyntax.Len,x.length){t.Fatal("actual checked fixed uint8 array type/length")}
        // The neutral source explicitly uses the real checked stock
        // maximum (with an extra constant prefix byte in the tail).
        lengthExpr:=ast.Unparen(arraySyntax.Len)
        if x.low!=0{
            sum,ok:=lengthExpr.(*ast.BinaryExpr)
            if !ok||sum.Op!=token.ADD||!intConst(sum.X,1){t.Fatal("actual constant extra prefix")}
            lengthExpr=ast.Unparen(sum.Y)
        }
        sel,ok:=lengthExpr.(*ast.SelectorExpr)
        if !ok||info.Selections[sel]!=nil||info.Uses[sel.Sel]!=max{t.Fatal("actual checked stock width constant")}
        x.spec,x.array,x.arrayType=v,variable,a
        offset:=1
        if x.low!=0{
            write,ok:=body[offset].(*ast.AssignStmt)
            if !ok||write.Tok!=token.ASSIGN||len(write.Lhs)!=1||len(write.Rhs)!=1{t.Fatal("actual prefix write")}
            index,ok:=ast.Unparen(write.Lhs[0]).(*ast.IndexExpr)
            value:=info.Types[ast.Unparen(write.Rhs[0])]
            if !ok||!use(index.X,x.array)||!intConst(index.Index,0)||value.Value==nil||
                !types.Identical(value.Type,types.Typ[types.Uint8]){t.Fatal("actual checked prefix element write")}
            n,ok:=constant.Uint64Val(value.Value)
            if !ok||n!=77{t.Fatal("actual checked prefix sentinel")}
            x.write,x.writeIndex=write,index
            offset++
        }
        assignment,ok:=body[offset].(*ast.AssignStmt)
        if !ok||assignment.Tok!=token.DEFINE||len(assignment.Lhs)!=1||len(assignment.Rhs)!=1{t.Fatal("actual stock result assignment")}
        id,ok:=ast.Unparen(assignment.Lhs[0]).(*ast.Ident)
        if !ok{t.Fatal("actual local result variable")}
        result,ok:=info.Defs[id].(*types.Var)
        if !ok||result==nil||!types.Identical(result.Type(),integer){t.Fatal("actual local stock result type")}
        call,ok:=ast.Unparen(assignment.Rhs[0]).(*ast.CallExpr)
        if !ok||len(call.Args)!=2||call.Ellipsis.IsValid()||!use(call.Args[1],x.scalar){t.Fatal("actual direct stock scalar")}
        selectPut,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
        if !ok||info.Selections[selectPut]!=nil||info.Uses[selectPut.Sel]!=put{t.Fatal("actual canonical direct Put selector")}
        view,ok:=ast.Unparen(call.Args[0]).(*ast.SliceExpr)
        if !ok||view.Slice3||view.High!=nil||view.Max!=nil||!use(view.X,x.array)||
            !info.Types[ast.Unparen(view.X)].Addressable()||!types.Identical(info.TypeOf(view),byts)||
            !types.Identical(info.TypeOf(ast.Unparen(view.X)),a){t.Fatal("actual whole addressable array slice implicit high")}
        if x.low==0&&view.Low!=nil||x.low!=0&&(view.Low==nil||!intConst(view.Low,x.low)){t.Fatal("actual full/constant-low suffix")}
        ret,ok:=body[offset+1].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1{t.Fatal("actual result observation")}
        resultUses:=0
        ast.Inspect(ret,func(node ast.Node)bool{
            if id,ok:=node.(*ast.Ident);ok&&info.Uses[id]==result{resultUses++;x.resultUse=id}
            if i,ok:=node.(*ast.IndexExpr);ok&&use(i.X,x.array){x.reads=append(x.reads,i)}
            return true
        })
        if resultUses!=1||len(x.reads)!=len(x.readIndices){t.Fatal("actual result and array element observations")}
        for j,index:=range x.reads{if !intConst(index.Index,x.readIndices[j]){t.Fatal("actual exact observed array element",j)}}
        x.result,x.assign,x.call,x.view,x.ret=result,assignment,call,view,ret
        rows[x.decl]=x
    }

    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||bindings==nil{t.Fatal("actual reachable checked graph",err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal("actual lowered checked graph",err)}
    type position struct{path string;line,column int}
    var putLocations []position
    observed:=0
    for _,f:=range p.Functions{
        x:=rows[f.Decl];if x==nil{continue}
        observed++
        if f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=x.fn||f.Body!=x.decl.Body||
            f.File==0||int(f.File)>=len(p.Files)||f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Params)!=1||
            f.Params[0]==0||int(f.Params[0])>=len(p.Symbols)||p.Symbols[f.Params[0]].Object!=x.scalar{
            t.Fatal("actual local checked frame")
        }
        block:=f.Blocks[f.Entry]
        type point struct{index int;op IRInstr}
        find:=func(node ast.Node,op IROp)point{
            var result point;count:=0
            for j,i:=range block.Instrs{if i.Op==op&&i.Span==p.Span(f.File,node){result=point{j,i};count++}}
            if count!=1{t.Fatal("nonunique actual source instruction",op,node.Pos(),count)}
            return result
        }
        producers:=map[IRValueID]point{}
        for j,i:=range block.Instrs{for _,v:=range i.Results{
            if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{t.Fatal("actual valid SSA result")}
            if _,ok:=producers[v];ok{t.Fatal("duplicate actual SSA producer")};producers[v]=point{j,i}
        }}
        valueType:=func(id IRValueID,typ types.Type)bool{
            if id==0||int(id)>=len(f.Values){return false};k:=f.Values[id].Type
            return k!=0&&int(k)<len(p.Types)&&p.Types[k].Go!=nil&&types.Identical(p.Types[k].Go,typ)
        }
        whole:=func(id IRPlaceID,v *types.Var)bool{
            if id==0||int(id)>=len(f.Places){return false}
            a:=f.Places[id]
            if a.ID!=id||a.Kind!=IRPlaceSymbol||a.Symbol==0||int(a.Symbol)>=len(p.Symbols)||
                a.Type==0||int(a.Type)>=len(p.Types)||p.Types[a.Type].Go==nil||!types.Identical(p.Types[a.Type].Go,v.Type()){return false}
            symbol:=p.Symbols[a.Symbol]
            return symbol.Object==v&&!symbol.Global&&!symbol.External&&symbol.Package==f.Package&&
                symbol.Type==a.Type&&a.Parent==0&&a.Base==0&&a.Index==0&&len(a.Field)==0
        }
        number:=func(id IRValueID,typ types.Type,n uint64)bool{
            pt,ok:=producers[id]
            if !ok||pt.op.Op!=IRConst||pt.op.Constant==nil||!valueType(id,typ){return false}
            v,ok:=constant.Uint64Val(pt.op.Constant);return ok&&v==n
        }
        indexPlace:=func(id IRPlaceID,n int64)bool{
            if id==0||int(id)>=len(f.Places){return false}
            a:=f.Places[id]
            return a.ID==id&&a.Kind==IRPlaceIndex&&a.Base==0&&whole(a.Parent,x.array)&&
                number(a.Index,integer,uint64(n))&&a.Type!=0&&int(a.Type)<len(p.Types)&&
                p.Types[a.Type].Go!=nil&&types.Identical(p.Types[a.Type].Go,types.Typ[types.Uint8])
        }
        declare,zero,init:=find(x.spec,IRDeclare),find(x.spec,IRZero),find(x.spec,IRStore)
        if declare.op.Symbol==0||int(declare.op.Symbol)>=len(p.Symbols)||p.Symbols[declare.op.Symbol].Object!=x.array||
            len(zero.op.Results)!=1||!valueType(zero.op.Results[0],x.arrayType)||len(init.op.Places)!=1||
            !whole(init.op.Places[0],x.array)||len(init.op.Inputs)!=1||init.op.Inputs[0]!=zero.op.Results[0]||
            declare.index>=zero.index||zero.index>=init.index{t.Fatal("actual explicit local array zero storage")}
        localCount:=0
        for _,id:=range f.Locals{if id==declare.op.Symbol{localCount++}}
        if localCount!=1{t.Fatal("actual local array frame ownership")}
        before:=init.index
        if x.write!=nil{
            store:=find(x.write,IRStore)
            if store.index<=before||len(store.op.Places)!=1||!indexPlace(store.op.Places[0],0)||
                len(store.op.Inputs)!=1||!number(store.op.Inputs[0],types.Typ[types.Uint8],77){
                t.Fatal("actual original array prefix element store")
            }
            before=store.index
        }
        view:=find(x.view,IRSliceView)
        if view.index<=before||view.op.BoundMask!=x.mask||len(view.op.Places)!=1||
            !whole(view.op.Places[0],x.array)||f.Places[view.op.Places[0]].Span!=p.Span(f.File,ast.Unparen(x.view.X))||
            len(view.op.Inputs)!=int(x.mask)||len(view.op.Results)!=1||!valueType(view.op.Results[0],byts){
            t.Fatal("actual one whole array storage place/full or low-only slice")
        }
        if x.mask!=0{
            low:=producers[view.op.Inputs[0]]
            if low.index<=before||low.index>=view.index||!number(view.op.Inputs[0],integer,uint64(x.low))||
                low.op.Span!=p.Span(f.File,ast.Unparen(x.view.Low)){t.Fatal("actual checked constant suffix low SSA")}
        }
        call:=find(x.call,IRCall)
        if call.index<=view.index||call.op.Symbol==0||int(call.op.Symbol)>=len(p.Symbols)||p.Symbols[call.op.Symbol].Object!=put||
            call.op.Callee!=0||call.op.Receiver!=IRReceiverNone||call.op.Closure!=0||call.op.Spread||call.op.Ellipsis||
            len(call.op.Places)!=0||len(call.op.Inputs)!=2||len(call.op.Results)!=1||
            call.op.Inputs[0]!=view.op.Results[0]||!valueType(call.op.Results[0],integer){t.Fatal("actual direct canonical Put on sampled array slice")}
        scalar,ok:=producers[call.op.Inputs[1]]
        if !ok||scalar.index<=view.index||scalar.index>=call.index||scalar.op.Op!=IRLoad||len(scalar.op.Places)!=1||
            !whole(scalar.op.Places[0],x.scalar)||!valueType(call.op.Inputs[1],usize)||
            scalar.op.Span!=p.Span(f.File,ast.Unparen(x.call.Args[1])){t.Fatal("actual checked scalar formal")}
        result:=find(x.assign,IRStore)
        if result.index<=call.index||len(result.op.Places)!=1||!whole(result.op.Places[0],x.result)||
            len(result.op.Inputs)!=1||result.op.Inputs[0]!=call.op.Results[0]{t.Fatal("actual Put result local store")}
        resultLoad:=find(x.resultUse,IRLoad)
        if resultLoad.index<=result.index||len(resultLoad.op.Places)!=1||!whole(resultLoad.op.Places[0],x.result)||
            len(resultLoad.op.Results)!=1||!valueType(resultLoad.op.Results[0],integer){t.Fatal("actual returned Put count observation")}
        prior:=resultLoad.index
        for j,node:=range x.reads{
            read:=find(node,IRLoad)
            if read.index<=prior||len(read.op.Places)!=1||!indexPlace(read.op.Places[0],x.readIndices[j])||
                len(read.op.Results)!=1||!valueType(read.op.Results[0],types.Typ[types.Uint8]){
                t.Fatal("actual ordered original array element post-Put read",j)
            }
            prior=read.index
        }
        if block.Term.Kind!=IRReturn||len(block.Term.Inputs)!=1||block.Term.Span!=p.Span(f.File,x.ret){
            t.Fatal("actual source return of observations")
        }
        pos:=p.Compiler.fs.PositionFor(x.call.Pos(),false)
        putLocations=append(putLocations,position{p.Files[f.File].Path,pos.Line,pos.Column})
    }
    if observed!=2||len(putLocations)!=2{t.Fatal("actual both checked local array frames")}

    // Compiler-only positive control for the existing ordinary
    // addressable-array view renderer, independent of stock Put.
    // Inspect actual emitted functions/caller rather than a crate shell.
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
    memory:=writeSource("memory",memoryControl)
    memoryOut:=filepath.Join(root,"memory-output")
    code,stdout,stderr:=run(memory,memoryOut)
    if code!=0||len(stderr)!=0{t.Fatalf("actual independent ordinary array-view source refused: %d %s %s",code,stdout,stderr)}
    if info,e:=os.Lstat(filepath.Join(memoryOut,"Cargo.toml"));e!=nil||!info.Mode().IsRegular(){t.Fatal("missing actual memory crate",e)}
    actual,err:=os.ReadFile(filepath.Join(memoryOut,"src","go","main.rs"));if err!=nil{t.Fatal("missing actual array counterpart",err)}
    text:=string(actual)
    bodyOf:=func(source string)(string,string){
        pattern:=regexp.MustCompile("(?m)^pub fn (s_[0-9]+_"+regexp.QuoteMeta(name(source))+")\\(")
        matches:=pattern.FindAllStringSubmatchIndex(text,-1)
        if len(matches)!=1{t.Fatal("actual unique memory control function",source)}
        m:=matches[0];end:=len(text)
        if n:=strings.Index(text[m[1]:],"\npub fn ");n>=0{end=m[1]+n}
        return text[m[2]:m[3]],text[m[0]:end]
    }
    fullSymbol,fullBody:=bodyOf("whole")
    tailSymbol,tailBody:=bodyOf("tail")
    _,entryBody:=bodyOf("main")
    if strings.Count(fullBody,"Slice::from_array(&(")!=1||!strings.Contains(fullBody,"None, None, None)")||
        strings.Count(tailBody,"Slice::from_array(&(")!=1||!strings.Contains(tailBody,"Some(")||!strings.Contains(tailBody,", None, None)")||
        !strings.Contains(fullBody,"Array::index_place(&(")||!strings.Contains(tailBody,"Array::index_place(&(")||
        !strings.Contains(entryBody,fullSymbol+"(")||!strings.Contains(entryBody,tailSymbol+"("){
        t.Fatal("missing actual array-backed view and original array observation/caller source")
    }

    // The actual stock program remains an expected located refusal.
    // Accept either original checked local frame (provider iteration
    // order is not a source contract), never another source location.
    out:=filepath.Join(root,"output")
    code,stdout,stderr=run(source,out)
    var refusal Reject
    if code!=2||len(stdout)!=0||json.Unmarshal(stderr,&refusal)!=nil||refusal.Code!="typed-ir-unsupported"||
        refusal.Detail!="canonical binary PutUvarint requires a proved sufficient byte slice view or exact whole-formal length guard"{
        t.Fatalf("different actual fixed local array source boundary: %d %s %s",code,stdout,stderr)
    }
    located:=false
    for _,pos:=range putLocations{if refusal.Path==pos.path&&refusal.Line==pos.line&&refusal.Column==pos.column{located=true}}
    if !located{t.Fatal("actual refusal is not either checked array Put site",refusal)}
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected ordinary published array Put crate",err)}
    for src,want:=range map[string]string{source:fixture,memory:memoryControl}{
        for path,body:=range map[string]string{"go.mod":module,"main.go":want}{
            raw,e:=os.ReadFile(filepath.Join(src,path));if e!=nil||string(raw)!=body{t.Fatal("source changed",src,path,e)}
        }
    }
}
