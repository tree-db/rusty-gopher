package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "io"
    "os"
    "path/filepath"
    "sort"
    "strings"
)

// This receipt proves only the selected source and the projected
// data/effect closure of four actual direct string operations. It is
// not an import owner, startup action, or native provider.
type typedIRStringsRawSourceSite struct{
    fn *IRFunction
    block, instruction int
    symbol IRSymbolID
    name string
}
type typedIRStringsRawSourceReceipt struct{
    program *IRProgram
    profile *typedIRStockProfile
    bindings *typedIRInstanceBindings
    stock *types.Package
    owners map[*types.Package]int
    sites []typedIRStringsRawSourceSite
    selections []typedIRMathPureSelection
    // The remaining imports are outside these four reachable roots.
    // Holding this roster does not authorize their startup omission.
    unprojected []string
    metadata []string
}
type typedIRStringsRawSourceOp struct{
    name string
    second,result types.BasicKind
}

func typedIRStringsRawSignature(fn *types.Func)(typedIRStringsRawSourceOp,bool){
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="strings"||fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return typedIRStringsRawSourceOp{},false}
    op:=typedIRStringsRawSourceOp{name:fn.Name()}
    switch op.name{
    case "HasPrefix","HasSuffix":op.second,op.result=types.String,types.Bool
    case "IndexByte","LastIndexByte":op.second,op.result=types.Uint8,types.Int
    default:return op,false
    }
    return op,typedIRStringsRawTwoArgSignature(fn,op.second,op.result)
}

func typedIRStringsRawTwoArgSignature(fn *types.Func,second,result types.BasicKind)bool{
    if fn==nil{return false}
    sig,ok:=fn.Type().(*types.Signature)
    return ok&&sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
        sig.Params().Len()==2&&sig.Results().Len()==1&&types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])&&
        types.Identical(sig.Params().At(1).Type(),types.Typ[second])&&types.Identical(sig.Results().At(0).Type(),types.Typ[result])
}

func typedIRStringsRawSourceCall(p *IRProgram,b *typedIRInstanceBindings,stock *types.Package,f *IRFunction,i IRInstr)(typedIRStringsRawSourceOp,error){
    bad:=func()(typedIRStringsRawSourceOp,error){return typedIRStringsRawSourceOp{},fmt.Errorf("different checked direct raw strings call")}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||stock==nil||f==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f||
        i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return bad()}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Type==nil||p.packageIDs[source.Type]==0{return bad()}
    if f.Closure!=0{
        frame:=b.Graph.Closure(f.Closure)
        if frame==nil||frame.Package!=source||b.closures[f.Closure]!=f.Symbol{return bad()}
    }else{
        if f.Instance==0{return bad()}
        frame:=b.Graph.Instance(f.Instance)
        if frame==nil||frame.External||frame.Package!=source||b.functions[f.Instance]!=f.Symbol{return bad()}
    }
    symbol:=p.Symbols[i.Symbol]
    obj,_:=symbol.Object.(*types.Func)
    op,ok:=typedIRStringsRawSignature(obj)
    if !ok||obj.Pkg()!=stock||!symbol.External||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||
        i.Closure!=0||i.DeclaringReceiver!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.CompositeKeys)!=0||
        i.Token!=token.ILLEGAL||i.Constant!=nil||i.Index!=0||len(i.SelectCases)!=0||i.SelectDefault||
        len(i.Places)!=0||len(i.FieldPath)!=0||len(i.Inputs)!=2||len(i.Results)>1||
        i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil{return bad()}
    if err:=checkTypedIRStockExternalInstance(p,b,i);err!=nil{return bad()}
    declaration,callable:=typedIRStockFunctionSignatures(obj,p.Types[i.Type].Go)
    if declaration==nil||callable==nil||!types.Identical(declaration,callable){return bad()}
    match:=func(id IRValueID,kind types.BasicKind)bool{
        if id==0||int(id)>=len(f.Values){return false}
        t:=f.Values[id].Type
        return t!=0&&int(t)<len(p.Types)&&p.Types[t].Go!=nil&&types.Identical(p.Types[t].Go,types.Typ[kind])
    }
    if !match(i.Inputs[0],types.String)||!match(i.Inputs[1],op.second)||len(i.Results)==1&&!match(i.Results[0],op.result){return bad()}
    for _,dep:=range source.Type.Imports(){if dep==stock{return op,nil}}
    return bad()
}

func typedIRStringsRawSourcePins()map[string]map[string]string{
    return map[string]map[string]string{
        "strings":{
            "builder.go":"02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b",
            "clone.go":"5c18eb3b45b7d9ae63d0cc43f9e337c077de05dd47fd5a1ea49dafeb7e1b862b",
            "compare.go":"af4e0fa7dfe63018d9808f89a4c511eeb8d773bd6f3b030f1c9592a1e0de7a85",
            "iter.go":"067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a",
            "reader.go":"cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
            "replace.go":"fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba",
            "search.go":"4fdef1f79f6e854789d9140b17ce2c2bbdbf0d4067a801e42607cf7877698cd1",
            "strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
        },
        "internal/stringslite":{"strings.go":"764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
        "internal/cpu":typedIRMathPurePins()["internal/cpu"],
    }
}
func typedIRStringsRawBytealgPins()map[string]string{
    return map[string]string{
        "bytealg.go":"d13371f1998de1505505052cfdf98f27e7bd8840ce5aa4736235ec3f629a9ba1",
        "compare_native.go":"a5de9fede104ba03d3c627fbb837ff870896d8a730359056c5e870147ea47023",
        "compare_amd64.s":"9e9482d340d3ff9a4b2aae6350fe02e80938d2cffea2ddf7f209d9c77ea93c15",
        "count_native.go":"d3eff88a61aafe415c85c0e9856bf1a22a3a0806ac116569cbc3451e8e01826f",
        "count_amd64.s":"c8a0ddfc1cc2c278d3076003a2b4fc7c7786669cdcee9f782bd9ecfaa0bb07cc",
        "equal_generic.go":"d6c5c106505c972fab2400024c14e04aa7eee1f972826e3b56787ee09f169247",
        "equal_native.go":"1db4aa0b4f804a208dbe4e8894fe05949d72e9b4492ef9fcac517e00571fe02f",
        "equal_amd64.s":"d5c88b17e90ab21582c77774684d90ca244f3224f09d05625de4d9c2d56b2b21",
        "index_amd64.go":"77d0b48b8915657b09447ba36b163134a0e3fd08a776668dbf2dadfda6915bb4",
        "index_native.go":"885de0c47293c3e4d7083972be04e365e66cc4e9411a59393b2b835fba3e3105",
        "index_amd64.s":"f475516c44e8a0bcffbef3a08daec4842d42f0f5eb211857e8af0a81d2bdad8e",
        "indexbyte_native.go":"3f9ee9987e6f71d2e7729feece762016488547d3762db2aa20030fe449898331",
        "indexbyte_amd64.s":"362335dc6a582b92f6def9f118dbdbb492194862b322b94dcedde6d90717549f",
        "lastindexbyte_generic.go":"632273eb2537352d9c14c6f37bf531bf95ff98431e212a24ce3777f436331c2d",
    }
}

// Pin actual selected Go/compiled/assembly bytes. The no-explicit-init
// file-selection utility does not confer any Math or bytes operation
// authority. Bytealg has an explicit init and is inspected separately.
func typedIRStringsRawSelectedFiles(profile *typedIRStockProfile)(*token.FileSet,map[string][]*ast.File,[]typedIRMathPureSelection,error){
    fs:=token.NewFileSet()
    files:=map[string][]*ast.File{}
    var selections []typedIRMathPureSelection
    pins:=typedIRStringsRawSourcePins()
    for _,path:=range []string{"internal/cpu","internal/stringslite","strings"}{
        source,selection,err:=typedIRMathPureSelected(profile,path,pins[path],fs)
        if err!=nil{return nil,nil,nil,err}
        files[path]=source
        selections=append(selections,selection)
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{return nil,nil,nil,err}
    if err=authenticateTypedIRBytesSearchSDKHeaders(root);err!=nil{return nil,nil,nil,err}
    const path="internal/bytealg"
    dir:=filepath.Join(root,"src","internal","bytealg")
    meta,ok:=profile.packages[path]
    bad:=func(reason string)(*token.FileSet,map[string][]*ast.File,[]typedIRMathPureSelection,error){
        return nil,nil,nil,fmt.Errorf("raw strings selected bytealg: %s",reason)
    }
    if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!=path||meta.Name!="bytealg"||meta.ForTest!=""||meta.Export==""{return bad("missing metadata")}
    canonical,err:=filepath.EvalSymlinks(meta.Dir)
    if err!=nil||canonical!=dir{return bad("different selected source directory")}
    canonical,err=filepath.EvalSymlinks(dir)
    if err!=nil||canonical!=dir{return bad("noncanonical selected source directory")}
    if len(meta.CgoFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.MFiles)+len(meta.HFiles)+len(meta.FFiles)+
        len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)+len(meta.EmbedFiles)+len(meta.EmbedPatterns)!=0{return bad("unexpected selected source category")}
    bytealg:=typedIRStringsRawBytealgPins()
    var expectedGo,expectedAsm []string
    for name,digest:=range bytealg{
        if err:=typedIRBytesPinnedFile(dir,name,digest);err!=nil{return nil,nil,nil,err}
        if strings.HasSuffix(name,".go"){expectedGo=append(expectedGo,name)}else{expectedAsm=append(expectedAsm,name)}
    }
    goFiles,err:=typedIRStockInventoryNames(dir,meta.GoFiles,false)
    if err!=nil{return nil,nil,nil,err}
    compiled,err:=typedIRStockInventoryNames(dir,profile.compiledGoFiles[path],true)
    if err!=nil||!typedIRStockInventorySameSet(goFiles,expectedGo)||!typedIRStockInventorySameSet(compiled,expectedGo)||
        !typedIRStockInventorySameSet(meta.SFiles,expectedAsm){return bad("different actual Go/compiled/asm selection")}
    for _,name:=range goFiles{
        raw,err:=os.ReadFile(filepath.Join(dir,name))
        if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=bytealg[name]{return bad("different selected Go bytes: "+name)}
        file,err:=parser.ParseFile(fs,filepath.Join(dir,name),raw,parser.SkipObjectResolution)
        if err!=nil{return nil,nil,nil,err}
        files[path]=append(files[path],file)
    }
    raw,err:=os.ReadFile(filepath.Join(dir,"indexbyte_amd64.s"))
    if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=bytealg["indexbyte_amd64.s"]||!typedIRStringsRawIndexByteAssembly(raw){
        return bad("different pinned IndexByteString source and CPU-read census")
    }
    selections=append(selections,typedIRMathPureSelection{path:path,root:root,dir:dir,goOrder:strings.Join(goFiles,"\x00"),compiledOrder:strings.Join(compiled,"\x00"),asmOrder:strings.Join(meta.SFiles,"\x00")})
    return fs,files,selections,nil
}

// Exact source provenance and a bounded data-dependency census for
// the specific private native leaf. This is not assembly lowering,
// an executable equivalence proof, or an authority for another symbol.
func typedIRStringsRawIndexByteAssembly(raw []byte)bool{
    texts:=map[string]bool{"·IndexByte(SB)":true,"·IndexByteString(SB)":true,"indexbytebody<>(SB)":true}
    jumps,cpuReads:=0,0
    for _,line:=range strings.Split(string(raw),"\n"){
        if !strings.Contains(line,"(SB)"){continue}
        line=strings.TrimSpace(line)
        split:=strings.IndexAny(line," \t")
        if split<1{return false}
        op,rest:=line[:split],strings.TrimSpace(line[split:])
        switch op{
        case "TEXT":
            symbol,flags,ok:=strings.Cut(rest,",")
            symbol=strings.TrimSpace(symbol)
            if !ok||strings.TrimSpace(flags)==""||!texts[symbol]{return false}
            delete(texts,symbol)
        case "JMP":
            if rest!="indexbytebody<>(SB)"{return false}
            jumps++
        case "CMPB":
            lhs,rhs,ok:=strings.Cut(rest,",")
            if !ok||strings.TrimSpace(lhs)!="internal∕cpu·X86+const_offsetX86HasAVX2(SB)"||strings.TrimSpace(rhs)!="$1"{return false}
            cpuReads++
        default:return false
        }
    }
    return len(texts)==0&&jumps==2&&cpuReads==1
}

type typedIRStringsRawCheckedSource struct{
    fs *token.FileSet
    files map[string][]*ast.File
    checked map[string]*types.Package
    infos map[string]*types.Info
}
func typedIRStringsRawCheckSelected(p *IRProgram,fs *token.FileSet,files map[string][]*ast.File)(*typedIRStringsRawCheckedSource,error){
    profile:=p.StockProfile
    out:=&typedIRStringsRawCheckedSource{fs:fs,files:files,checked:map[string]*types.Package{"unsafe":types.Unsafe},infos:map[string]*types.Info{}}
    exported:=importer.ForCompiler(fs,"gc",func(path string)(io.ReadCloser,error){
        row,ok:=profile.packages[path]
        if !ok||!row.Standard||!row.Goroot||row.ImportPath!=path||row.Export==""{return nil,fmt.Errorf("missing selected dependency export: %s",path)}
        return os.Open(row.Export)
    })
    imports:=map[string][]string{
        "internal/cpu":{"unsafe"},
        "internal/bytealg":{"internal/cpu","unsafe"},
        "internal/stringslite":{"internal/bytealg","unsafe"},
        "strings":{"errors","internal/abi","internal/bytealg","internal/stringslite","io","iter","math/bits","sync","unicode","unicode/utf8","unsafe"},
    }
    for _,path:=range []string{"internal/cpu","internal/bytealg","internal/stringslite","strings"}{
        info:=typedIRMathPureInfo()
        conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(dep string)(*types.Package,error){
            if pkg:=out.checked[dep];pkg!=nil{return pkg,nil}
            return exported.Import(dep)
        })}
        pkg,err:=conf.Check(path,fs,files[path],info)
        if err!=nil{return nil,fmt.Errorf("actual selected %s source type check: %w",path,err)}
        out.checked[path]=pkg
        out.infos[path]=info
        row:=profile.packages[path]
        if !typedIRStockInventorySameSet(row.Imports,imports[path]){return nil,fmt.Errorf("different selected %s import metadata",path)}
        for from,to:=range row.ImportMap{if from!=to{return nil,fmt.Errorf("unexpected remapped selected import %s",path)}}
        var observed []string
        for _,dep:=range pkg.Imports(){
            if expected:=out.checked[dep.Path()];expected!=nil&&expected!=dep{return nil,fmt.Errorf("different checked selected dependency object %s",path)}
            observed=append(observed,dep.Path())
        }
        if !typedIRStockInventorySameSet(observed,imports[path]){return nil,fmt.Errorf("different source-checked import census %s",path)}
    }
    return out,nil
}

func(s *typedIRStringsRawCheckedSource) function(path,name string)(*types.Func,*ast.FuncDecl,error){
    pkg:=s.checked[path]
    if pkg==nil{return nil,nil,fmt.Errorf("missing selected source package %s",path)}
    fn,ok:=pkg.Scope().Lookup(name).(*types.Func)
    if !ok||fn.Pkg()!=pkg||fn.Parent()!=pkg.Scope()||fn.Origin()!=fn{return nil,nil,fmt.Errorf("missing actual selected function %s.%s",path,name)}
    var found *ast.FuncDecl
    for _,file:=range s.files[path]{
        for _,d:=range file.Decls{
            if f,ok:=d.(*ast.FuncDecl);ok&&s.infos[path].Defs[f.Name]==fn{
                if found!=nil{return nil,nil,fmt.Errorf("duplicate selected source declaration %s.%s",path,name)}
                found=f
            }
        }
    }
    if found==nil{return nil,nil,fmt.Errorf("missing selected source declaration %s.%s",path,name)}
    return fn,found,nil
}
func(s *typedIRStringsRawCheckedSource) forwards(path,name,toPath,toName string)bool{
    from,f,err:=s.function(path,name)
    if err!=nil||f.Body==nil||len(f.Body.List)!=1{return false}
    expected,_,err:=s.function(toPath,toName)
    if err!=nil{return false}
    ret,ok:=f.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return false}
    call,ok:=ret.Results[0].(*ast.CallExpr)
    if !ok||len(call.Args)!=2||call.Ellipsis.IsValid(){return false}
    target,ok:=call.Fun.(*ast.SelectorExpr)
    if !ok||s.infos[path].Uses[target.Sel]!=expected{return false}
    sig,ok:=from.Type().(*types.Signature)
    if !ok||sig.Params().Len()!=2{return false}
    for j,arg:=range call.Args{
        id,ok:=arg.(*ast.Ident)
        if !ok||s.infos[path].Uses[id]!=sig.Params().At(j){return false}
    }
    return true
}

// Closed data/effect predicate for the selected string/byte leaf
// bodies. These bodies use only checked local scalar/string values,
// slicing/indexing, comparisons, control and builtin len. In particular
// a package variable or another function call cannot acquire authority
// simply by being named from a pinned source package.
func typedIRStringsRawPureLeaf(pkg *types.Package,info *types.Info,fn *types.Func,decl *ast.FuncDecl,second,result types.BasicKind)bool{
    if pkg==nil||info==nil||fn==nil||fn.Pkg()!=pkg||fn.Parent()!=pkg.Scope()||decl==nil||decl.Body==nil||
        info.Defs[decl.Name]!=fn||!typedIRStringsRawTwoArgSignature(fn,second,result){return false}
    local:=func(e ast.Expr)bool{
        id,ok:=e.(*ast.Ident)
        if !ok{return false}
        obj:=info.Defs[id];if obj==nil{obj=info.Uses[id]}
        v,ok:=obj.(*types.Var)
        return ok&&v.Pkg()==pkg&&v.Parent()!=pkg.Scope()
    }
    good:=true
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if !good{return false}
        switch x:=n.(type){
        case *ast.CallExpr:
            id,ok:=x.Fun.(*ast.Ident)
            if !ok||info.Uses[id]!=types.Universe.Lookup("len")||len(x.Args)!=1||x.Ellipsis.IsValid(){good=false}
        case *ast.AssignStmt:
            for _,lhs:=range x.Lhs{if !local(lhs){good=false}}
        case *ast.IncDecStmt:
            if !local(x.X){good=false}
        case *ast.UnaryExpr:
            if x.Op==token.AND||x.Op==token.ARROW{good=false}
        case *ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt,*ast.TypeAssertExpr,*ast.StarExpr,*ast.SelectorExpr,*ast.FuncLit:
            good=false
        case *ast.Ident:
            obj:=info.Uses[x]
            if obj==nil{return true}
            switch v:=obj.(type){
            case *types.Var:
                if v.Pkg()!=pkg||v.Parent()==pkg.Scope(){good=false}
            case *types.Builtin:
                if v!=types.Universe.Lookup("len"){good=false}
            case *types.Func,*types.PkgName:
                good=false
            default:
                if obj.Pkg()!=nil{good=false}
            }
        }
        return good
    })
    return good
}

// Match the specific explicit selected bytealg CPU-dependent init.
// The written MaxLen is not reachable from the four source roots;
// record that fact, never grant a startup action from this receipt.
func(s *typedIRStringsRawCheckedSource) bytealgInit()bool{
    pkg,cpu,info:=s.checked["internal/bytealg"],s.checked["internal/cpu"],s.infos["internal/bytealg"]
    if pkg==nil||cpu==nil||info==nil||len(info.InitOrder)!=0{return false}
    maxLen,ok:=pkg.Scope().Lookup("MaxLen").(*types.Var)
    if !ok||!types.Identical(maxLen.Type(),types.Typ[types.Int]){return false}
    count:=0
    for _,file:=range s.files["internal/bytealg"]{
        for _,d:=range file.Decls{
            f,ok:=d.(*ast.FuncDecl)
            if !ok||f.Recv!=nil||f.Name.Name!="init"{continue}
            count++
            if filepath.Base(s.fs.Position(f.Pos()).Filename)!="index_amd64.go"||f.Body==nil||len(f.Body.List)!=1{return false}
            branch,ok:=f.Body.List[0].(*ast.IfStmt)
            if !ok||branch.Init!=nil{return false}
            cond,ok:=branch.Cond.(*ast.SelectorExpr)
            if !ok||cond.Sel.Name!="HasAVX2"{return false}
            x86,ok:=cond.X.(*ast.SelectorExpr)
            if !ok||info.Uses[x86.Sel]!=cpu.Scope().Lookup("X86"){return false}
            field:=info.Selections[cond]
            if field==nil||field.Kind()!=types.FieldVal||field.Obj()!=info.Uses[cond.Sel]||!types.Identical(field.Obj().Type(),types.Typ[types.Bool]){return false}
            writes:=func(body *ast.BlockStmt,expected string)bool{
                if body==nil||len(body.List)!=1{return false}
                a,ok:=body.List[0].(*ast.AssignStmt)
                if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return false}
                id,ok:=a.Lhs[0].(*ast.Ident)
                value:=info.Types[a.Rhs[0]].Value
                return ok&&info.Uses[id]==maxLen&&value!=nil&&value.ExactString()==expected
            }
            other,ok:=branch.Else.(*ast.BlockStmt)
            if !ok||!writes(branch.Body,"63")||!writes(other,"31"){return false}
        }
    }
    return count==1
}

func(s *typedIRStringsRawCheckedSource) projection(actual *types.Package)error{
    bad:=func(reason string)error{return fmt.Errorf("raw strings projected source closure: %s",reason)}
    for _,name:=range []string{"HasPrefix","HasSuffix","IndexByte","LastIndexByte"}{
        actualFn,ok:=actual.Scope().Lookup(name).(*types.Func)
        if !ok{return bad("missing loaded exported root "+name)}
        op,ok:=typedIRStringsRawSignature(actualFn)
        if !ok||actualFn.Pkg()!=actual{return bad("different loaded root "+name)}
        from,_,err:=s.function("strings",name)
        if err!=nil||!types.Identical(from.Type(),actualFn.Type()){return bad("different source root "+name)}
        if name=="LastIndexByte"{
            if !s.forwards("strings",name,"internal/bytealg","LastIndexByteString"){return bad("different checked reverse wrapper")}
        }else{
            lite,decl,err:=s.function("internal/stringslite",name)
            if err!=nil||!typedIRStringsRawTwoArgSignature(lite,op.second,op.result)||!s.forwards("strings",name,"internal/stringslite",name){return bad("different checked stringslite wrapper "+name)}
            if name=="IndexByte"{
                if !s.forwards("internal/stringslite",name,"internal/bytealg","IndexByteString"){return bad("different checked forward byte index wrapper")}
            }else if !typedIRStringsRawPureLeaf(s.checked["internal/stringslite"],s.infos["internal/stringslite"],lite,decl,op.second,op.result){
                return bad("different pure string boundary leaf "+name)
            }
        }
    }
    native,nativeDecl,err:=s.function("internal/bytealg","IndexByteString")
    if err!=nil||!typedIRStringsRawTwoArgSignature(native,types.Uint8,types.Int)||nativeDecl.Body!=nil||filepath.Base(s.fs.Position(nativeDecl.Pos()).Filename)!="indexbyte_native.go"{
        return bad("different pinned native source declaration")
    }
    reverse,reverseDecl,err:=s.function("internal/bytealg","LastIndexByteString")
    if err!=nil||filepath.Base(s.fs.Position(reverseDecl.Pos()).Filename)!="lastindexbyte_generic.go"||
        !typedIRStringsRawPureLeaf(s.checked["internal/bytealg"],s.infos["internal/bytealg"],reverse,reverseDecl,types.Uint8,types.Int){
        return bad("different pure reverse byte leaf")
    }
    ascii:=s.checked["strings"].Scope().Lookup("asciiSpace")
    initOrder:=s.infos["strings"].InitOrder
    if len(initOrder)!=1||len(initOrder[0].Lhs)!=1||initOrder[0].Lhs[0]!=ascii||!typedIRMathPureConstantInit(s.infos["strings"],initOrder[0].Rhs)||
        len(s.infos["internal/stringslite"].InitOrder)!=0||!s.bytealgInit(){return bad("different selected private initializer census")}
    for _,init:=range s.infos["internal/cpu"].InitOrder{
        if !typedIRMathPureConstantInit(s.infos["internal/cpu"],init.Rhs){return bad("different selected CPU initializer source")}
    }
    return nil
}

func typedIRStringsRawMetadata(profile *typedIRStockProfile)([]string,error){
    visited:=map[string]bool{}
    var census []string
    var visit func(string)error
    visit=func(path string)error{
        if visited[path]{return nil}
        visited[path]=true
        if path=="unsafe"{census=append(census,"unsafe");return nil}
        row,ok:=profile.packages[path]
        if !ok||!row.Standard||!row.Goroot||row.ImportPath!=path{return fmt.Errorf("missing selected transitive stock metadata %s",path)}
        deps:=append([]string(nil),row.Imports...)
        sort.Strings(deps)
        // Metadata is recorded as context, not physical source proof
        // or permission to omit an unrelated startup effect.
        census=append(census,fmt.Sprintf("%s:%s:%s:%s:%s",path,strings.Join(row.GoFiles,"\x00"),strings.Join(profile.compiledGoFiles[path],"\x00"),strings.Join(row.SFiles,"\x00"),strings.Join(deps,"\x00")))
        for _,dep:=range deps{if err:=visit(dep);err!=nil{return err}}
        return nil
    }
    if err:=visit("strings");err!=nil{return nil,err}
    sort.Strings(census)
    return census,nil
}

// The checked graph can carry an otherwise-unused concrete type
// argument even when no concrete callable signature or IR type row
// materializes it. Follow actual type identity and structural children,
// including alias RHS and generic arguments. Named methods are not a
// materialized type child; interface methods are part of their type.
func typedIRStringsRawContainsStockType(t types.Type,stock *types.Package,seen map[types.Type]bool)bool{
    if t==nil{return false}
    if seen[t]{return false}
    seen[t]=true
    visit:=func(child types.Type)bool{return typedIRStringsRawContainsStockType(child,stock,seen)}
    args:=func(list *types.TypeList)bool{
        if list==nil{return false}
        for i:=0;i<list.Len();i++{if visit(list.At(i)){return true}}
        return false
    }
    params:=func(list *types.TypeParamList)bool{
        if list==nil{return false}
        for i:=0;i<list.Len();i++{if visit(list.At(i)){return true}}
        return false
    }
    switch x:=t.(type){
    case *types.Named:
        return x.Obj()==nil||x.Obj().Pkg()==stock||args(x.TypeArgs())||visit(x.Underlying())
    case *types.Alias:
        return x.Obj()==nil||x.Obj().Pkg()==stock||args(x.TypeArgs())||visit(x.Rhs())
    case *types.Pointer:return visit(x.Elem())
    case *types.Slice:return visit(x.Elem())
    case *types.Array:return visit(x.Elem())
    case *types.Map:return visit(x.Key())||visit(x.Elem())
    case *types.Chan:return visit(x.Elem())
    case *types.Struct:
        for i:=0;i<x.NumFields();i++{if visit(x.Field(i).Type()){return true}}
    case *types.Tuple:
        for i:=0;i<x.Len();i++{if visit(x.At(i).Type()){return true}}
    case *types.Signature:
        if x.Recv()!=nil&&visit(x.Recv().Type()){return true}
        return params(x.TypeParams())||params(x.RecvTypeParams())||visit(x.Params())||visit(x.Results())
    case *types.Interface:
        for i:=0;i<x.NumExplicitMethods();i++{if visit(x.ExplicitMethod(i).Type()){return true}}
        for i:=0;i<x.NumEmbeddeds();i++{if visit(x.EmbeddedType(i)){return true}}
    case *types.Union:
        for i:=0;i<x.Len();i++{if visit(x.Term(i).Type()){return true}}
    case *types.TypeParam:return visit(x.Constraint())
    case *types.Basic:
    default:
        return true // an unrecognized concrete type shape has no receipt
    }
    return false
}

func authenticateTypedIRStringsRawSource(p *IRProgram,b *typedIRInstanceBindings,actual *types.Package)(*typedIRStringsRawSourceReceipt,error){
    bad:=func(reason string)(*typedIRStringsRawSourceReceipt,error){return nil,fmt.Errorf("raw strings source evidence: %s",reason)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||p.StockProfile==nil||actual==nil||actual.Path()!="strings"||actual.Name()!="strings"||!actual.Complete()||
        p.packageIDs[actual]!=0||!p.StockPaths["strings"]||p.GoSizes==nil||p.IntBits!=64||!typedIRMathPureOrdinaryCommand(p,p.StockProfile){return bad("requires actual ordinary checked stock command")}
    profile:=p.StockProfile
    if profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        os.Getenv("GOCOMPILEDEBUG")!=""||os.Getenv("GOEXPERIMENT")!=""||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||p.GoSizes.Sizeof(types.Typ[types.Uint8])!=1{return bad("different pinned default Go profile")}
    receipt:=&typedIRStringsRawSourceReceipt{program:p,profile:profile,bindings:b,stock:actual,owners:map[*types.Package]int{}}
    for _,row:=range p.Packages[1:]{
        if row.Source==nil||row.Source.Type==nil{return bad("missing actual source import row")}
        for _,dep:=range row.Source.Type.Imports(){
            if dep.Path()!="strings"{continue}
            if dep!=actual{return bad("different actual stock import object")}
            receipt.owners[row.Source.Type]=0
        }
    }
    if len(receipt.owners)==0{return bad("missing actual direct source import owner")}
    // This proof is raw-only. Inspect the actual concrete graph
    // arguments even for a phantom type parameter that never appears
    // in a callable signature or registered IR type. The same closed
    // structural walk covers the materialized type table.
    seenTypes:=map[types.Type]bool{}
    for n,instance:=range b.Graph.instances{
        if instance==nil||instance.ID!=IRInstanceID(n+1){return bad("different actual concrete instance census")}
        for _,arg:=range instance.Args{
            if arg==nil||typedIRStringsRawContainsStockType(arg,actual,seenTypes){return bad("unprojected selected strings graph type argument")}
        }
    }
    for _,row:=range p.Types{
        if typedIRStringsRawContainsStockType(row.Go,actual,seenTypes){return bad("unprojected selected strings materialized type")}
    }
    for _,f:=range p.Functions{
        if f==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f||f.Entry==0||int(f.Entry)>=len(f.Blocks){return bad("different actual source frame")}
        for bi,block:=range f.Blocks{
            if bi==0{if len(block.Instrs)!=0{return bad("unexpected sentinel block instructions")};continue}
            if block.ID!=IRBlockID(bi){return bad("different actual source block identity")}
            for ii,i:=range block.Instrs{
                if i.Symbol==0{continue}
                if int(i.Symbol)>=len(p.Symbols){return bad("invalid actual source instruction symbol")}
                row:=p.Symbols[i.Symbol]
                obj:=row.Object
                if obj==nil{if row.External{return bad("missing actual external instruction object")};continue}
                if obj.Pkg()!=actual{continue}
                op,err:=typedIRStringsRawSourceCall(p,b,actual,f,i)
                if err!=nil{return nil,err}
                source:=p.SourcePackage(f.Package).Type
                if _,ok:=receipt.owners[source];!ok{return bad("unowned direct source call")}
                receipt.owners[source]++
                receipt.sites=append(receipt.sites,typedIRStringsRawSourceSite{fn:f,block:bi,instruction:ii,symbol:i.Symbol,name:op.name})
            }
        }
    }
    for _,count:=range receipt.owners{if count==0{return bad("unprojected import-only stock source owner")}}
    fs,files,selections,err:=typedIRStringsRawSelectedFiles(profile)
    if err!=nil{return nil,err}
    checked,err:=typedIRStringsRawCheckSelected(p,fs,files)
    if err!=nil{return nil,err}
    if err=checked.projection(actual);err!=nil{return nil,err}
    receipt.selections=selections
    for _,dep:=range profile.packages["strings"].Imports{
        if dep!="internal/stringslite"&&dep!="internal/bytealg"{receipt.unprojected=append(receipt.unprojected,dep)}
    }
    sort.Strings(receipt.unprojected)
    receipt.metadata,err=typedIRStringsRawMetadata(profile)
    if err!=nil{return nil,err}
    return receipt,nil
}
