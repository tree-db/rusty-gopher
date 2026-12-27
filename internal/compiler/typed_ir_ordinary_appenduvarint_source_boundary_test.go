package compiler

import (
    "bytes"
    "encoding/json"
    "go/ast"
    "go/constant"
    "go/types"
    "os"
    "os/exec"
    "path/filepath"
    "testing"
)

// Source-only ordinary AppendUvarint boundary. Observe actual checked
// local length/capacity, alias and returned slice shape, but do not
// infer an append allocation policy or execute either implementation.
func TestTypedIROrdinaryAppendUvarintCurrentSourceBoundary(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("private physical source root",err)}
    source:=filepath.Join(root,"source")
    if err=os.Mkdir(source,0700);err!=nil{t.Fatal(err)}
    const fixture=`package main
import "encoding/binary"
func spare()int{
    b:=make([]byte,2,16)
    alias:=b[:16]
    out:=binary.AppendUvarint(b,300)
    value,used:=binary.Uvarint(out[2:])
    return len(b)+cap(b)+len(out)+cap(out)+int(alias[2])+int(value)+used
}
func tight()int{
    b:=make([]byte,2,2)
    alias:=b[:2]
    out:=binary.AppendUvarint(b,300)
    value,used:=binary.Uvarint(out[2:])
    return len(b)+cap(b)+len(out)+cap(out)+int(alias[0])+int(value)+used
}
func main(){println(spare(),tight())}
`
    files:=map[string]string{"go.mod":"module example.test/ordinaryappenduvarintboundary\n\ngo 1.23\n","main.go":fixture}
    for path,body:=range files{if err=os.WriteFile(filepath.Join(source,path),[]byte(body),0600);err!=nil{t.Fatal(err)}}
    raw,err:=typedIRGoOutput(source,"env","-json","GOVERSION","GOOS","GOARCH")
    var profile typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&profile)!=nil||profile.GOVERSION==""||profile.GOOS==""||profile.GOARCH==""{
        t.Fatal("could not establish actual ordinary Go profile",err)
    }
    if profile.GOVERSION!="go1.26.3"||profile.GOOS!="linux"||profile.GOARCH!="amd64"{
        t.Skip("ordinary exact binary source boundary requires Go 1.26.3 linux/amd64")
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
    binaryPkg:=owner.Type.Imports()[0]
    if binaryPkg==nil||binaryPkg.Path()!="encoding/binary"||!p.StockPaths["encoding/binary"]||p.packageIDs[binaryPkg]!=0{
        t.Fatal("actual ordinary canonical encoding/binary")
    }
    appendFn,ok:=binaryPkg.Scope().Lookup("AppendUvarint").(*types.Func)
    read,yes:=binaryPkg.Scope().Lookup("Uvarint").(*types.Func)
    if !ok||!yes||appendFn==nil||read==nil||appendFn.Pkg()!=binaryPkg||read.Pkg()!=binaryPkg||
        appendFn.Origin()!=appendFn||read.Origin()!=read{t.Fatal("actual canonical original stock functions")}
    byts:=types.NewSlice(types.Typ[types.Uint8])
    sig,ok:=appendFn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=2||sig.Results().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),byts)||
        !types.Identical(sig.Params().At(1).Type(),types.Typ[types.Uint64])||
        !types.Identical(sig.Results().At(0).Type(),byts){t.Fatal("different actual AppendUvarint declaration")}
    if _,matched,e:=typedIRVarintSignature(read);e!=nil||!matched{
        t.Fatal("actual read declaration no longer owns established varint provider",e)
    }
    if _,matched,e:=typedIRVarintSignature(appendFn);e!=nil||matched{
        t.Fatal("actual AppendUvarint no longer an independently unowned source boundary",e)
    }

    type sourceRow struct{
        decl *ast.FuncDecl
        b,alias,out *types.Var
        makeCall,appendCall,readCall *ast.CallExpr
        aliasView,readView *ast.SliceExpr
        aliasIndex *ast.IndexExpr
        capacity,index int64
        observers map[*ast.CallExpr]types.Object
    }
    rows:=map[*ast.FuncDecl]*sourceRow{}
    for _,spec:=range []struct{name string; capacity,index int64}{{"spare",16,2},{"tight",2,0}}{
        fn,ok:=owner.Type.Scope().Lookup(spec.name).(*types.Func)
        if !ok||fn==nil{t.Fatal("actual local caller",spec.name)}
        row:=&sourceRow{capacity:spec.capacity,index:spec.index,observers:map[*ast.CallExpr]types.Object{}}
        for _,node:=range owner.Files[0].Decls{
            if d,ok:=node.(*ast.FuncDecl);ok&&info.Defs[d.Name]==fn{row.decl=d}
        }
        if row.decl==nil||row.decl.Body==nil{t.Fatal("actual local caller declaration",spec.name)}
        ast.Inspect(row.decl.Body,func(n ast.Node)bool{
            if a,ok:=n.(*ast.AssignStmt);ok&&len(a.Lhs)==1&&len(a.Rhs)==1&&a.Tok.String()==":="{
                id,ok:=a.Lhs[0].(*ast.Ident);if !ok{return true}
                actual,_:=info.Defs[id].(*types.Var)
                switch id.Name{
                case "b":row.b=actual;row.makeCall,_=a.Rhs[0].(*ast.CallExpr)
                case "alias":row.alias=actual;row.aliasView,_=a.Rhs[0].(*ast.SliceExpr)
                case "out":row.out=actual;row.appendCall,_=a.Rhs[0].(*ast.CallExpr)
                }
            }
            return true
        })
        if row.b==nil||row.alias==nil||row.out==nil||row.b==row.alias||row.b==row.out||row.alias==row.out||
            row.makeCall==nil||row.aliasView==nil||row.appendCall==nil||
            !types.Identical(row.b.Type(),byts)||!types.Identical(row.alias.Type(),byts)||!types.Identical(row.out.Type(),byts){
            t.Fatal("actual checked local original/alias/returned descriptors",spec.name)
        }
        sourceIdent:=func(expr ast.Expr,v *types.Var)bool{id,ok:=expr.(*ast.Ident);return ok&&info.Uses[id]==v}
        intValue:=func(expr ast.Expr,want int64)bool{
            v:=info.Types[expr].Value;if v==nil||v.Kind()!=constant.Int{return false}
            actual,ok:=constant.Int64Val(v);return ok&&actual==want
        }
        mk,ok:=row.makeCall.Fun.(*ast.Ident)
        if !ok||info.Uses[mk]!=types.Universe.Lookup("make")||len(row.makeCall.Args)!=3||
            !types.Identical(info.TypeOf(row.makeCall),byts)||
            !intValue(row.makeCall.Args[1],2)||!intValue(row.makeCall.Args[2],row.capacity){
            t.Fatal("actual original make length/capacity",spec.name)
        }
        view:=row.aliasView
        if view.Low!=nil||view.High==nil||view.Max!=nil||view.Slice3||!sourceIdent(view.X,row.b)||
            !intValue(view.High,row.capacity)||!types.Identical(info.TypeOf(view),byts){
            t.Fatal("actual alias view of original capacity",spec.name)
        }
        ast.Inspect(row.decl.Body,func(n ast.Node)bool{
            switch x:=n.(type){
            case *ast.CallExpr:
                if sel,ok:=x.Fun.(*ast.SelectorExpr);ok{
                    actual,_:=info.Uses[sel.Sel].(*types.Func)
                    if actual!=appendFn&&actual!=read{return true}
                    if info.Selections[sel]!=nil||x.Ellipsis.IsValid(){t.Fatal("different direct stock call")}
                    if actual==appendFn{
                        if x!=row.appendCall||len(x.Args)!=2||!sourceIdent(x.Args[0],row.b)||
                            !types.Identical(info.TypeOf(x),byts){t.Fatal("actual append source call identity")}
                        v:=info.Types[x.Args[1]].Value
                        if v==nil{t.Fatal("missing actual appended scalar")}
                        number,ok:=constant.Uint64Val(v)
                        if !ok||number!=300||!types.Identical(info.TypeOf(x.Args[1]),types.Typ[types.Uint64]){
                            t.Fatal("actual appended scalar constant/type")
                        }
                    }else{
                        if row.readCall!=nil||len(x.Args)!=1{t.Fatal("different actual read call")}
                        row.readCall=x;row.readView,_=x.Args[0].(*ast.SliceExpr)
                    }
                }else if id,ok:=x.Fun.(*ast.Ident);ok{
                    builtin:=info.Uses[id]
                    if builtin==types.Universe.Lookup("len")||builtin==types.Universe.Lookup("cap"){
                        if len(x.Args)!=1||(!sourceIdent(x.Args[0],row.b)&&!sourceIdent(x.Args[0],row.out))||
                            !types.Identical(info.TypeOf(x),types.Typ[types.Int]){t.Fatal("actual checked length/cap observation")}
                        row.observers[x]=builtin
                    }
                }
            case *ast.IndexExpr:
                if sourceIdent(x.X,row.alias){
                    if row.aliasIndex!=nil||!intValue(x.Index,row.index){t.Fatal("actual alias observation")}
                    row.aliasIndex=x
                }
            }
            return true
        })
        if row.readCall==nil||row.readView==nil||row.readView.Low==nil||row.readView.High!=nil||
            row.readView.Slice3||!sourceIdent(row.readView.X,row.out)||!intValue(row.readView.Low,2)||
            len(row.observers)!=4||row.aliasIndex==nil{t.Fatal("actual selected returned slice/read/alias observations",spec.name)}
        rows[row.decl]=row
    }
    bindings,err:=prepareTypedIRReachableFunctions(p)
    if err!=nil||bindings==nil||bindings.Graph==nil{t.Fatal("actual ordinary concrete graph",err)}
    if err=lowerTypedIRInstances(p,bindings);err!=nil{t.Fatal("actual ordinary typed lowering",err)}
    inventory,err:=collectTypedIRInterfaceInventory(p,bindings)
    if err!=nil{t.Fatal("actual checked ordinary interface inventory",err)}
    roots,err:=inventory.localRoots()
    if err!=nil||len(roots)!=0{t.Fatal("unexpected local dynamic method roots",err)}
    planner,err:=inventory.finish()
    if err!=nil{t.Fatal("actual checked ordinary interface planner",err)}
    stock,err:=prepareTypedIRStock(planner,bindings)
    if err!=nil||stock==nil||stock.varints==nil||stock.varints.profile==nil||
        !stock.varints.ownsStandardImport(owner.Type,binaryPkg)||!planner.ownsStandardImport(owner.Type,binaryPkg){
        t.Fatal("independent actual Uvarint read owner must prepare binary stock source",err)
    }

    observed:=0
    for _,f:=range p.Functions{
        row:=rows[f.Decl]
        if row==nil{continue}
        observed++
        producers:=map[IRValueID]IRInstr{}
        bySpan:=map[IRSpan][]IRInstr{}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            bySpan[i.Span]=append(bySpan[i.Span],i)
            for _,id:=range i.Results{
                if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{t.Fatal("invalid actual SSA result")}
                if _,exists:=producers[id];exists{t.Fatal("duplicate actual SSA result")}
                producers[id]=i
            }
        }}
        unique:=func(node ast.Node,op IROp)IRInstr{
            count:=0;var got IRInstr
            for _,i:=range bySpan[p.Span(f.File,node)]{if i.Op==op{count++;got=i}}
            if count!=1{t.Fatalf("different actual physical source operation %T %v %d",node,op,count)}
            return got
        }
        exactType:=func(id IRValueID,want types.Type)bool{
            return id!=0&&int(id)<len(f.Values)&&f.Values[id].Type!=0&&int(f.Values[id].Type)<len(p.Types)&&
                types.Identical(p.Types[f.Values[id].Type].Go,want)
        }
        whole:=func(id IRValueID,v *types.Var)bool{
            i,ok:=producers[id]
            if !ok||i.Op!=IRLoad||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places){return false}
            place:=f.Places[i.Places[0]]
            return place.ID==i.Places[0]&&place.Kind==IRPlaceSymbol&&place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&
                p.Symbols[place.Symbol].Object==v&&place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0&&
                exactType(id,v.Type())
        }
        intConst:=func(id IRValueID,want int64)bool{
            i,ok:=producers[id]
            if !ok||i.Op!=IRConst||i.Constant==nil||!exactType(id,types.Typ[types.Int]){return false}
            value,ok:=constant.Int64Val(i.Constant);return ok&&value==want
        }
        store:=func(v *types.Var,value IRValueID)bool{
            count:=0
            for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
                if i.Op!=IRStore||len(i.Inputs)!=1||i.Inputs[0]!=value||len(i.Places)!=1||
                    i.Places[0]==0||int(i.Places[0])>=len(f.Places){continue}
                place:=f.Places[i.Places[0]]
                if place.Kind==IRPlaceSymbol&&place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&p.Symbols[place.Symbol].Object==v{count++}
            }}
            return count==1
        }
        makeOp:=unique(row.makeCall,IRMake)
        if makeOp.Symbol==0||int(makeOp.Symbol)>=len(p.Symbols)||p.Symbols[makeOp.Symbol].Object!=types.Universe.Lookup("make")||
            len(makeOp.Inputs)!=2||len(makeOp.Results)!=1||!intConst(makeOp.Inputs[0],2)||
            !intConst(makeOp.Inputs[1],row.capacity)||!exactType(makeOp.Results[0],byts)||!store(row.b,makeOp.Results[0]){
            t.Fatal("actual sampled make length/capacity and original descriptor store")
        }
        aliasView:=unique(row.aliasView,IRSliceView)
        if aliasView.BoundMask!=2||len(aliasView.Places)!=0||len(aliasView.Inputs)!=2||len(aliasView.Results)!=1||
            !whole(aliasView.Inputs[0],row.b)||!intConst(aliasView.Inputs[1],row.capacity)||
            !exactType(aliasView.Results[0],byts)||!store(row.alias,aliasView.Results[0]){
            t.Fatal("actual capacity-wide alias view/store")
        }
        appendOp:=unique(row.appendCall,IRCall)
        readOp:=unique(row.readCall,IRCall)
        direct:=func(i IRInstr,fn *types.Func)bool{
            return i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==fn&&
                i.Callee==0&&i.Receiver==IRReceiverNone&&i.Closure==0&&!i.Spread&&!i.Ellipsis&&len(i.Places)==0
        }
        if !direct(appendOp,appendFn)||stock.varints.matchesSymbol(appendOp.Symbol)||len(appendOp.Inputs)!=2||
            len(appendOp.Results)!=1||!whole(appendOp.Inputs[0],row.b)||
            !exactType(appendOp.Inputs[1],types.Typ[types.Uint64])||!exactType(appendOp.Results[0],byts)||
            !store(row.out,appendOp.Results[0]){t.Fatal("actual unowned canonical append input/result/store")}
        scalar:=producers[appendOp.Inputs[1]]
        if scalar.Op!=IRConst||scalar.Constant==nil{t.Fatal("actual sampled append scalar producer")}
        number,ok:=constant.Uint64Val(scalar.Constant)
        if !ok||number!=300{t.Fatal("different actual sampled append scalar")}
        readView:=unique(row.readView,IRSliceView)
        if !direct(readOp,read)||!stock.varints.matchesSymbol(readOp.Symbol)||len(readOp.Inputs)!=1||len(readOp.Results)!=2||
            readView.BoundMask!=1||len(readView.Inputs)!=2||len(readView.Results)!=1||
            !whole(readView.Inputs[0],row.out)||!intConst(readView.Inputs[1],2)||readOp.Inputs[0]!=readView.Results[0]||
            !exactType(readOp.Results[0],types.Typ[types.Uint64])||!exactType(readOp.Results[1],types.Typ[types.Int]){
            t.Fatal("independently owned actual read on returned suffix")
        }
        for node,builtin:=range row.observers{
            op:=IRLen;if builtin==types.Universe.Lookup("cap"){op=IRCap}
            i:=unique(node,op)
            id,_:=node.Args[0].(*ast.Ident)
            v,_:=info.Uses[id].(*types.Var)
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=builtin||
                len(i.Inputs)!=1||len(i.Results)!=1||!whole(i.Inputs[0],v)||!exactType(i.Results[0],types.Typ[types.Int]){
                t.Fatal("actual old/returned descriptor length/capacity observation")
            }
        }
        alias:=unique(row.aliasIndex,IRLoad)
        if len(alias.Places)!=1||alias.Places[0]==0||int(alias.Places[0])>=len(f.Places){t.Fatal("actual alias element load")}
        place:=f.Places[alias.Places[0]]
        if place.Kind!=IRPlaceIndex||!whole(place.Base,row.alias)||!intConst(place.Index,row.index){
            t.Fatal("actual alias element original descriptor/index")
        }
    }
    if observed!=2||len(p.Compiler.files["src/go/main.rs"])!=0||len(p.Compiler.files["Cargo.toml"])!=0{
        t.Fatal("actual two source frames/no ordinary crate emission",observed)
    }

    // The ordinary production compiler must fail on the unowned stock
    // append call, after the separately authenticated read startup.
    executable,err:=os.Executable();if err!=nil{t.Fatal(err)}
    out:=filepath.Join(root,"output")
    cmd:=exec.Command(executable,"-test.run=^TestTypedIROrdinaryPutUvarintProvedViewCLIChild$","--","translate",
        "--source",source,"--package",".","--backend","typed-ir","--tests","omit","--postprocess","none","--out",out)
    cmd.Env=append(os.Environ(),"RG_ORDINARY_PUTUVARINT_PROVED_VIEW_CHILD=1")
    var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
    err=cmd.Run()
    status,ok:=err.(*exec.ExitError)
    if !ok||status.ExitCode()!=2||stdout.Len()!=0{t.Fatalf("expected actual compiler refusal: %v %s %s",err,stdout.String(),stderr.String())}
    var refusal Reject
    if err=json.Unmarshal(stderr.Bytes(),&refusal);err!=nil||refusal.Code!="typed-ir-unsupported"||
        refusal.Detail!="external call AppendUvarint needs a generic standard-library adapter"||
        refusal.Line<=0||refusal.Column<=0||filepath.Base(refusal.Path)!="main.go"{
        t.Fatalf("different actual first append boundary: %v %s",err,stderr.String())
    }
    // Tie the structured refusal to an independently checked canonical
    // append call's actual source position; the adjacent read is not
    // an acceptable first refusal even if other text mentions append.
    appendLocation:=false
    for _,f:=range p.Functions{
        row:=rows[f.Decl]
        if row==nil{continue}
        if f.File==0||int(f.File)>=len(p.Files){t.Fatal("missing actual append source file")}
        path:=p.Files[f.File].Path
        appendPos:=p.Compiler.fs.PositionFor(row.appendCall.Pos(),false)
        readPos:=p.Compiler.fs.PositionFor(row.readCall.Pos(),false)
        if appendPos.Line==refusal.Line&&appendPos.Column==refusal.Column&&path==refusal.Path{appendLocation=true}
        if readPos.Line==refusal.Line&&readPos.Column==refusal.Column&&path==refusal.Path{
            t.Fatal("adjacent read mistaken for actual append refusal",readPos)
        }
    }
    if !appendLocation{t.Fatalf("refusal is not at either actual canonical append source call: %s:%d:%d",refusal.Path,refusal.Line,refusal.Column)}
    if _,err=os.Lstat(out);!os.IsNotExist(err){t.Fatal("unexpected published Rust output",err)}
    for path,body:=range files{
        raw,e:=os.ReadFile(filepath.Join(source,path));if e!=nil||string(raw)!=body{t.Fatal("source changed",path,e)}
    }
}
