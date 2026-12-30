package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/constant"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strconv"
    "strings"
)

// A separate direct runtime.Version value receipt. The normal selected
// toolchain linker supplies runtime.buildVersion; we do not own that
// mutable runtime variable, arbitrary metadata, or runtime startup.
type typedIRRuntimeVersionSource struct {
    value, linkerVersion, releaseDigest, bootstrapDigest string
    linkerDigest, cfgDigest, experimentsDigest, generatorDigest string
}

func typedIRRuntimeVersionFile(root,rel string,size int,want string)([]byte,string,error){
    if !filepath.IsAbs(root)||!filepath.IsLocal(rel){return nil,"",fmt.Errorf("invalid runtime version toolchain source path")}
    path:=filepath.Join(root,filepath.FromSlash(rel))
    physical,err:=filepath.EvalSymlinks(path)
    if err!=nil{return nil,"",err}
    info,err:=os.Lstat(path)
    if err!=nil{return nil,"",err}
    if physical!=path||!info.Mode().IsRegular(){return nil,"",fmt.Errorf("runtime version source is not its actual regular toolchain file: %s",rel)}
    raw,err:=os.ReadFile(path)
    if err!=nil{return nil,"",err}
    digest:=fmt.Sprintf("%x",sha256.Sum256(raw))
    if len(raw)==0||size!=0&&len(raw)!=size||want!=""&&digest!=want{
        return nil,"",fmt.Errorf("different runtime version toolchain source digest: %s",rel)
    }
    return raw,digest,nil
}

func typedIRRuntimeVersionBootstrap(raw []byte,version string)bool{
    f,err:=parser.ParseFile(token.NewFileSet(),"zbootstrap.go",raw,parser.SkipObjectResolution)
    if err!=nil||f.Name==nil||f.Name.Name!="buildcfg"{return false}
    values:=map[string]string{}
    for _,decl:=range f.Decls{
        g,ok:=decl.(*ast.GenDecl)
        if !ok{continue}
        for _,spec:=range g.Specs{
            row,ok:=spec.(*ast.ValueSpec);if !ok{continue}
            for j,id:=range row.Names{
                if id==nil||id.Name!="version"&&id.Name!="defaultGOEXPERIMENT"{continue}
                if _,exists:=values[id.Name];exists||g.Tok!=token.CONST||len(row.Names)!=1||len(row.Values)!=1||j!=0{return false}
                lit,ok:=row.Values[0].(*ast.BasicLit)
                if !ok||lit.Kind!=token.STRING{return false}
                value,err:=strconv.Unquote(lit.Value);if err!=nil{return false}
                values[id.Name]=value
            }
        }
    }
    a,ok:=values["version"];b,has:=values["defaultGOEXPERIMENT"]
    return ok&&has&&len(values)==2&&a==version&&b==""
}

func authenticateTypedIRRuntimeVersion(q *typedIRRuntimeTargetProvider)(*typedIRRuntimeVersionSource,error){
    if q==nil||q.program==nil||q.profile==nil||q.source==nil||q.stock==nil||
        q.bindings==nil||q.bindings.Program!=q.program||q.bindings.Graph==nil||
        q.profile!=q.program.StockProfile||q.profile.GoVersion!="go1.26.3"||q.profile.GoOS!="linux"||
        q.profile.GoArch!="amd64"||q.profile.GoAMD64!="v1"||q.profile.GoFlags!=""||q.profile.GoExperiment!=""||
        os.Getenv("GOCOMPILEDEBUG")!=""{
        return nil,fmt.Errorf("runtime.Version requires the actual ordinary Go1.26.3 linux/amd64/v1 normal build profile")
    }
    p:=q.program
    // The common ordinary command identity checks actual main source
    // and excludes manual/archive/test modes. typedIRHasGoSource is
    // specifically a GoStmt/spawn census, not a source-presence test.
    if !typedIRMathPureOrdinaryCommand(p,q.profile)||typedIRHasGoSource(p){
        return nil,fmt.Errorf("runtime.Version requires an ordinary generated command")
    }
    // The existing target receipt already authenticates the actual
    // selected runtime extern.go declaration (Version returns
    // buildVersion). The linker and its build configuration determine
    // that string. These exact released source definitions, actual
    // generated defaults, and normal toolchain version must agree.
    root:=q.source.root
    pins:=[]struct{rel string;size int;hash string}{
        {"src/cmd/link/internal/ld/main.go",17544,"8d2b430eca20c0fa76c214a40a8a94e1df0cf0fcba666ec1d2922acf444af567"},
        {"src/internal/buildcfg/cfg.go",11075,"f22eb5691bd1299ec46246380917693244239e459021bae776c58aba8f523db6"},
        {"src/internal/buildcfg/exp.go",6291,"eb81c42738c23056ba44561039c8ee09b337f045f852a1bf4bf81a24b5196b4d"},
        {"src/cmd/dist/buildruntime.go",2695,"d526f77bbe8a2118b29e5aad8c96d27fa2d8571d7aaecba1effece68f786c3a3"},
    }
    var digests []string
    for _,pin:=range pins{
        _,digest,err:=typedIRRuntimeVersionFile(root,pin.rel,pin.size,pin.hash)
        if err!=nil{return nil,err};digests=append(digests,digest)
    }
    release,releaseDigest,err:=typedIRRuntimeVersionFile(root,"VERSION",0,"")
    if err!=nil{return nil,err}
    line:=strings.SplitN(string(release),"\n",2)[0]
    if line!=q.profile.GoVersion{return nil,fmt.Errorf("runtime.Version actual release file differs from selected Go version")}
    bootstrap,bootstrapDigest,err:=typedIRRuntimeVersionFile(root,"src/internal/buildcfg/zbootstrap.go",0,"")
    if err!=nil{return nil,err}
    if !typedIRRuntimeVersionBootstrap(bootstrap,q.profile.GoVersion){
        return nil,fmt.Errorf("runtime.Version actual generated version or default experiments differ")
    }
    linker,err:=typedIRGoOutput(root,"tool","link","-V")
    if err!=nil{return nil,err}
    want:="link version "+q.profile.GoVersion
    if string(linker)!=want+"\n"{return nil,fmt.Errorf("runtime.Version actual normal linker version differs")}
    return &typedIRRuntimeVersionSource{value:q.profile.GoVersion,linkerVersion:want,
        releaseDigest:releaseDigest,bootstrapDigest:bootstrapDigest,linkerDigest:digests[0],cfgDigest:digests[1],
        experimentsDigest:digests[2],generatorDigest:digests[3]},nil
}

func(q *typedIRRuntimeTargetProvider) versionObject(obj types.Object)bool{
    return q!=nil&&q.stock!=nil&&obj!=nil&&obj.Pkg()==q.stock&&obj.Name()=="Version"
}

func(q *typedIRRuntimeTargetProvider) checkedVersionFunction(obj types.Object)(*types.Func,error){
    fn,ok:=obj.(*types.Func)
    if !ok||fn==nil||!q.versionObject(fn)||q.stock.Scope().Lookup("Version")!=fn||fn.Origin()!=fn{
        return nil,fmt.Errorf("runtime.Version lacks its actual canonical function")
    }
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=0||sig.Results().Len()!=1||
        typedIRParamLen(sig.TypeParams())!=0||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){
        return nil,fmt.Errorf("runtime.Version actual checked signature differs")
    }
    return fn,nil
}

type typedIRRuntimeVersionFolded struct{
    source *types.Package
    constant ast.Expr
}

func(q *typedIRRuntimeTargetProvider) checkedVersionSourceUse(source *Package,parents map[ast.Node]ast.Node,expr ast.Expr,obj types.Object)error{
    fn,err:=q.checkedVersionFunction(obj);if err!=nil{return err}
    if source==nil||source.Info==nil||source.Type==nil{return fmt.Errorf("missing actual checked runtime version source")}
    actual,known:=source.Info.Types[expr]
    if !known||actual.Type==nil||!types.Identical(actual.Type,fn.Type()){
        return fmt.Errorf("runtime.Version actual source callable type differs")
    }
    n:=ast.Node(expr)
    for{
        par,ok:=parents[n].(*ast.ParenExpr);if !ok{break}
        if par.X!=n{return fmt.Errorf("different actual runtime.Version callable expression")};n=par
    }
    call,ok:=parents[n].(*ast.CallExpr)
    if !ok||call.Fun!=n||len(call.Args)!=0||call.Ellipsis.IsValid()||
        !types.Identical(source.Info.TypeOf(call),types.Typ[types.String]){
        return fmt.Errorf("runtime.Version requires an actual direct value-producing call")
    }
    // A checker-proved constant ancestor is lowered without
    // evaluating its operands. Retain this source occurrence separately;
    // no physical Version call or runtime operation is authorized by it.
    if folded:=typedIRStockFoldedOperandOrClosure(q.program,q.bindings,source,parents,call);folded!=nil{
        if q.version==nil{q.version,err=authenticateTypedIRRuntimeVersion(q);if err!=nil{return err}}
        if q.versionFolded==nil||q.versionFolded[call].constant!=nil||q.versionCalls[call]!=nil||
            q.program.SpanNode(call).File==0||q.program.SpanNode(folded).File==0{return fmt.Errorf("different actual folded runtime.Version source occurrence")}
        q.versionFolded[call]=typedIRRuntimeVersionFolded{source:source.Type,constant:folded}
        return nil
    }
    n=call
    for{
        par,ok:=parents[n].(*ast.ParenExpr);if !ok{break}
        if par.X!=n{return fmt.Errorf("different actual runtime.Version call expression")};n=par
    }
    switch parents[n].(type){
    case nil,*ast.ExprStmt,*ast.GoStmt,*ast.DeferStmt:
        return fmt.Errorf("runtime.Version direct unused, go, or deferred result is outside version ownership")
    }
    switch owner:=typedIRNearestOwner(parents,call).(type){
    case *ast.FuncDecl:
        if owner.Name==nil||owner.Name.Name=="init"{return fmt.Errorf("runtime.Version does not own an initializer")}
    case *ast.FuncLit:
    default:return fmt.Errorf("runtime.Version does not own package initialization")
    }
    if q.version==nil{
        q.version,err=authenticateTypedIRRuntimeVersion(q)
        if err!=nil{return err}
    }
    span:=q.program.SpanNode(call)
    if span.File==0||q.versionCalls==nil||q.versionSpans==nil||
        q.versionCalls[call]!=nil||q.versionSpans[span]!=nil||q.versionFolded[call].constant!=nil{
        return fmt.Errorf("missing or duplicate actual runtime.Version source call")
    }
    q.versionCalls[call]=source.Type
    q.versionSpans[span]=call
    return nil
}

func(q *typedIRRuntimeTargetProvider) versionSymbol(id IRSymbolID)bool{
    return q!=nil&&q.versionObject(q.runtimeObject(id))
}

func(q *typedIRRuntimeTargetProvider) checkVersionCall(f *IRFunction,i IRInstr)(*ast.CallExpr,error){
    bad:=func()(*ast.CallExpr,error){return nil,irUnsupported(i.Span,"runtime.Version lacks its actual prepared direct checked value call")}
    if q==nil||q.version==nil||q.bindings==nil||q.bindings.Program!=q.program||
        f==nil||f.InitOwner||q.program.Function(f.Symbol)!=f||i.Op!=IRCall||
        i.Callee!=0||i.Closure!=0||i.Symbol==0||int(i.Symbol)>=len(q.program.Symbols)||i.Instance==0||
        i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
        len(i.Inputs)!=0||len(i.Results)!=1||len(i.Places)!=0||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0{return bad()}
    p,b:=q.program,q.bindings
    row:=p.Symbols[i.Symbol]
    fn,err:=q.checkedVersionFunction(row.Object);if err!=nil{return bad()}
    instance:=b.Graph.Instance(i.Instance)
    if !row.External||instance==nil||!instance.External||instance.Origin!=fn||
        b.functions[i.Instance]!=i.Symbol||instance.Signature==nil||!types.Identical(instance.Signature,fn.Type())||
        row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].Go==nil||!types.Identical(p.Types[row.Type].Go,fn.Type())||
        i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil||!types.Identical(p.Types[i.Type].Go,fn.Type()){return bad()}
    v:=i.Results[0]
    if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||f.Values[v].Span!=i.Span{return bad()}
    result:=f.Values[v].Type
    if result==0||int(result)>=len(p.Types)||p.Types[result].Go==nil||
        !types.Identical(p.Types[result].Go,types.Typ[types.String]){return bad()}
    call:=q.versionSpans[i.Span]
    if call==nil||p.SpanNode(call)!=i.Span{return bad()}
    source,_:=typedIRMethodSiteSourceOwner(b,f,call)
    if source==nil||source.Type==nil||q.versionCalls[call]!=source.Type{return bad()}
    receipt,ok:=q.owners[source.Type]
    if !ok||receipt.version==0{return bad()}
    ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Closure!=0||ref.Origin!=fn||ref.Instance!=i.Instance||
        ref.Signature==nil||!types.Identical(ref.Signature,fn.Type()){return bad()}
    return call,nil
}

func(q *typedIRRuntimeTargetProvider) versionInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if !q.versionSymbol(i.Symbol){return "",false,nil}
    if e.p!=q.program{return "",true,fmt.Errorf("different prepared runtime.Version program")}
    if _,err:=q.checkVersionCall(e.fn,i);err!=nil{return "",true,err}
    t,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
    expr,err:=e.constantExpr(t,constant.MakeString(q.version.value));if err!=nil{return "",true,err}
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
