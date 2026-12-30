package compiler

// Generic runtime target constants, plus a distinct, narrowly checked
// advisory Gosched operation where the generated Go-thread profile owns
// the whole source. An explicit GOARCH/GOOS-only import still grants no
// runtime calls/types/state/blank import or unproved initializer. The
// ordinary frontend folds the actual checker constant values.

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "os"
    "path/filepath"
    "strconv"
    "strings"
)

type typedIRRuntimeTargetSource struct {
    root string
    goos,goarch string
    compiledFiles [3]string // actual independent go list -compiled entries for the defining files
}

func typedIRRuntimeTargetSelectedOnce(files []string,name string)bool{
    n:=0
    for _,x:=range files{if x==name{n++}}
    return n==1
}

// Require the exact actual independently requested compiled entry,
// without treating another same-basename generated/cache file as the
// physical stock defining source. Only these three defining files are
// owned here; the runtime's other selected Go/assembly startup code is
// deliberately NOT authenticated or admitted by this receipt.
func typedIRRuntimeTargetCompiledFile(dir string,files []string,name string)(string,bool){
    var selected string
    for _,raw:=range files{
        if filepath.Base(raw)!=name{continue}
        if selected!=""||raw!=name&&raw!=filepath.Join(dir,name){return "",false}
        selected=raw
    }
    return selected,selected!=""
}

// Bind both declared constants and their actual selected target
// definitions to the same frozen Go metadata and source. This is a
// Linux/amd64 Go 1.26.3 profile for constants only, not a pin/claim of
// the rest of the runtime language implementation or any CPU API.
func authenticateTypedIRRuntimeTarget(profile *typedIRStockProfile)(*typedIRRuntimeTargetSource,error){
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        !filepath.IsAbs(profile.GoRoot){
        return nil,fmt.Errorf("runtime target constants require the actual selected Go 1.26.3 linux/amd64 profile")
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{return nil,err}
    pins:=[]struct{pkg,name,file,digest string}{
        {"runtime","runtime","extern.go","1afbe8b480e8c6b6a4d54b0f88f07606077a061f653198fa150e5d2a45e2bc8a"},
        {"internal/goarch","goarch","zgoarch_amd64.go","e066117a2c61ae2aa5f4bcc817d75e91506094ba7cb721deb644bca314eeb1b6"},
        {"internal/goos","goos","zgoos_linux.go","5feca66bd7d6b109a6148fa229713908ca12ea80501895777684c6502f89fb4f"},
    }
    source:=&typedIRRuntimeTargetSource{root:root,goos:profile.GoOS,goarch:profile.GoArch}
    for index,pin:=range pins{
        m,ok:=profile.packages[pin.pkg]
        if !ok||!m.Standard||!m.Goroot||m.ImportPath!=pin.pkg||m.Name!=pin.name||m.ForTest!=""||
            m.Export==""||!filepath.IsAbs(m.Dir)||!typedIRRuntimeTargetSelectedOnce(m.GoFiles,pin.file){
            return nil,fmt.Errorf("missing actual selected runtime target source: %s/%s",pin.pkg,pin.file)
        }
        dir:=filepath.Join(root,"src",filepath.FromSlash(pin.pkg))
        actual,err:=filepath.EvalSymlinks(m.Dir)
        if err!=nil{return nil,err}
        physical,err:=filepath.EvalSymlinks(dir)
        if err!=nil{return nil,err}
        if actual!=dir||physical!=dir{return nil,fmt.Errorf("different runtime target source directory: %s",pin.pkg)}
        compiled,ok:=typedIRRuntimeTargetCompiledFile(dir,profile.compiledGoFiles[pin.pkg],pin.file)
        if !ok{return nil,fmt.Errorf("missing actual compiled runtime target source: %s/%s",pin.pkg,pin.file)}
        source.compiledFiles[index]=compiled
        path:=filepath.Join(dir,pin.file)
        info,err:=os.Lstat(path)
        if err!=nil{return nil,err}
        if !info.Mode().IsRegular(){return nil,fmt.Errorf("runtime target source is not regular: %s",pin.file)}
        data,err:=os.ReadFile(path)
        if err!=nil{return nil,err}
        if fmt.Sprintf("%x",sha256.Sum256(data))!=pin.digest{
            return nil,fmt.Errorf("runtime target source digest differs: %s/%s",pin.pkg,pin.file)
        }
    }
    runtime:=profile.packages["runtime"]
    if !typedIRRuntimeTargetSelectedOnce(runtime.Imports,"internal/goarch")||
        !typedIRRuntimeTargetSelectedOnce(runtime.Imports,"internal/goos"){
        return nil,fmt.Errorf("missing actual runtime target-definition dependencies")
    }
    return source,nil
}

type typedIRRuntimeTargetReceipt struct {
    imports,goos,goarch,gosched,version int
}

type typedIRRuntimeTargetProvider struct {
    program *IRProgram
    profile *typedIRStockProfile
    source *typedIRRuntimeTargetSource
    bindings *typedIRInstanceBindings
    scheduler *typedIRRuntimeSchedulerSource
    schedulerCalls map[*ast.CallExpr]*types.Package
    version *typedIRRuntimeVersionSource
    versionCalls map[*ast.CallExpr]*types.Package
    versionSpans map[IRSpan]*ast.CallExpr
    versionFolded map[*ast.CallExpr]typedIRRuntimeVersionFolded
    stock *types.Package
    owners map[*types.Package]typedIRRuntimeTargetReceipt
}

func(q *typedIRRuntimeTargetProvider) checkedConstant(obj types.Object)(*types.Const,error){
    c,ok:=obj.(*types.Const)
    if q==nil||q.source==nil||q.stock==nil||!ok||c.Pkg()!=q.stock||
        q.stock.Scope().Lookup(c.Name())!=c||!types.Identical(c.Type(),types.Typ[types.String])||
        c.Val()==nil||c.Val().Kind()!=constant.String{
        return nil,fmt.Errorf("runtime target-only import cannot own a noncanonical constant, call, type or state")
    }
    var want string
    switch c.Name(){
    case "GOOS":want=q.source.goos
    case "GOARCH":want=q.source.goarch
    default:return nil,fmt.Errorf("runtime target-only import cannot own %s",c.Name())
    }
    if constant.StringVal(c.Val())!=want{return nil,fmt.Errorf("checked runtime.%s differs from selected Go target",c.Name())}
    return c,nil
}

func(q *typedIRRuntimeTargetProvider) checkedExpression(info *types.Info,expr ast.Expr,obj types.Object)(*types.Const,error){
    c,err:=q.checkedConstant(obj)
    if err!=nil{return nil,err}
    tv,ok:=info.Types[expr]
    if !ok||tv.Type==nil||!types.Identical(tv.Type,c.Type())||
        tv.Value==nil||tv.Value.Kind()!=constant.String||
        constant.StringVal(tv.Value)!=constant.StringVal(c.Val()){
        return nil,fmt.Errorf("runtime.%s use lacks its actual checked compile-time value",c.Name())
    }
    return c,nil
}

// Prove the actual source import and every checked qualifier/declaration
// use, across full original files (not merely the emitted root graph).
// Both qualified aliases and dot imports retain their actual PkgName
// identity. An unsupported runtime API anywhere in that source package,
// or a target-unrelated blank import, cannot receive this owner.
func(q *typedIRRuntimeTargetProvider) census(pkg IRPackage)(typedIRRuntimeTargetReceipt,error){
    var receipt typedIRRuntimeTargetReceipt
    if pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil{return receipt,fmt.Errorf("missing checked source for runtime target import")}
    info:=pkg.Source.Info
    if pkg.ID==0||q.program.SourcePackage(pkg.ID)!=pkg.Source||
        q.program.packageIDs[pkg.Source.Type]!=pkg.ID||len(pkg.Files)!=len(pkg.Source.Files){
        return receipt,fmt.Errorf("different complete runtime target source package")
    }
    remaining:=map[*ast.File]bool{}
    for _,file:=range pkg.Source.Files{
        if file==nil||remaining[file]{return receipt,fmt.Errorf("duplicate or missing actual runtime target source file")}
        remaining[file]=true
    }
    seen:=map[*ast.Ident]bool{}
    for _,id:=range pkg.Files{
        if id==0||int(id)>=len(q.program.Files){return receipt,fmt.Errorf("missing actual runtime target source file")}
        f:=q.program.Files[id]
        if f.AST==nil||f.Package!=pkg.ID||f.ID!=id||q.program.fileIDs[f.AST]!=id||!remaining[f.AST]{
            return receipt,fmt.Errorf("different actual runtime target source file")
        }
        delete(remaining,f.AST)
        // This compile-time fact grant cannot stand in for foreign
        // linkage or compiler runtime directives. Keep the same
        // conservative boundary as the checked layout-only import.
        for _,group:=range f.AST.Comments{for _,comment:=range group.List{
            if comment==nil{return receipt,fmt.Errorf("missing runtime target source comment")}
            fields:=strings.Fields(comment.Text)
            if len(fields)!=0&&strings.HasPrefix(fields[0],"//go:")&&
                fields[0]!="//go:build"&&fields[0]!="//go:generate"{
                return receipt,fmt.Errorf("runtime target import does not own compiler linkage or runtime directives")
            }
        }}
        imports:=map[*types.PkgName]int{}
        var dot *types.PkgName
        for _,spec:=range f.AST.Imports{
            if spec==nil||spec.Path==nil{return receipt,fmt.Errorf("missing actual runtime import declaration")}
            path,err:=strconv.Unquote(spec.Path.Value)
            if err!=nil{return receipt,err}
            pn:=info.PkgNameOf(spec)
            actual:=pn!=nil&&pn.Imported()==q.stock
            if path!="runtime"&&!actual{continue}
            if path!="runtime"||!actual||pn.Pkg()!=pkg.Source.Type{
                return receipt,fmt.Errorf("different actual checked runtime import declaration")
            }
            if pn.Name()=="_"{return receipt,fmt.Errorf("blank runtime import is outside target-constant-only ownership")}
            if _,exists:=imports[pn];exists{return receipt,fmt.Errorf("duplicate checked runtime import identity")}
            imports[pn]=0
            receipt.imports++
            if pn.Name()=="."{
                if dot!=nil{return receipt,fmt.Errorf("duplicate actual runtime dot import")}
                dot=pn
            }
        }
        parents:=parentNodes(f.AST)
        qualifiers:=map[*ast.Ident]bool{}
        selectors:=map[*ast.Ident]bool{}
        var failure error
        count:=func(c *types.Const){
            if c.Name()=="GOOS"{receipt.goos++}else{receipt.goarch++}
        }
        ast.Inspect(f.AST,func(n ast.Node)bool{
            if failure!=nil{return false}
            switch x:=n.(type){
            case *ast.SelectorExpr:
                id,_:=ast.Unparen(x.X).(*ast.Ident)
                if id==nil{return true}
                pn,_:=info.Uses[id].(*types.PkgName)
                if pn==nil||pn.Imported()!=q.stock{return true}
                if _,ok:=imports[pn];!ok||pn.Pkg()!=pkg.Source.Type||pn.Name()=="."||info.Selections[x]!=nil{
                    failure=fmt.Errorf("runtime selector lacks its actual checked qualifier")
                    return false
                }
                obj:=info.Uses[x.Sel]
                if q.schedulerObject(obj){
                    if err:=q.checkedSchedulerSourceUse(pkg.Source,parents,x,obj);err!=nil{failure=err;return false}
                    receipt.gosched++
                }else if q.versionObject(obj){
                    if err:=q.checkedVersionSourceUse(pkg.Source,parents,x,obj);err!=nil{failure=err;return false}
                    receipt.version++
                }else{
                    c,err:=q.checkedExpression(info,x,obj)
                    if err!=nil{failure=err;return false}
                    count(c)
                }
                qualifiers[id],selectors[x.Sel]=true,true
                imports[pn]++
            case *ast.Ident:
                obj:=info.Uses[x]
                if pn,ok:=obj.(*types.PkgName);ok&&pn.Imported()==q.stock{
                    if !qualifiers[x]{failure=fmt.Errorf("runtime qualifier does not select a proved target constant");return false}
                    seen[x]=true
                    return true
                }
                if obj==nil||obj.Pkg()!=q.stock{return true}
                seen[x]=true
                if selectors[x]{return true}
                if dot==nil{failure=fmt.Errorf("runtime declaration use lacks its actual target-constant import");return false}
                if q.schedulerObject(obj){
                    if err:=q.checkedSchedulerSourceUse(pkg.Source,parents,x,obj);err!=nil{failure=err;return false}
                    receipt.gosched++
                }else if q.versionObject(obj){
                    if err:=q.checkedVersionSourceUse(pkg.Source,parents,x,obj);err!=nil{failure=err;return false}
                    receipt.version++
                }else{
                    c,err:=q.checkedExpression(info,x,obj)
                    if err!=nil{failure=err;return false}
                    count(c)
                }
                imports[dot]++
            }
            return true
        })
        if failure!=nil{return receipt,failure}
        for _,uses:=range imports{
            if uses==0{return receipt,fmt.Errorf("runtime import has no actual checked target-constant use")}
        }
    }
    if len(remaining)!=0{return receipt,fmt.Errorf("incomplete actual runtime target source census")}
    // The source loop must cover every relevant actual checker use,
    // including any qualifier in a syntactic context we did not admit.
    for id,obj:=range info.Uses{
        pn,_:=obj.(*types.PkgName)
        if (pn!=nil&&pn.Imported()==q.stock||obj!=nil&&obj.Pkg()==q.stock)&&!seen[id]{
            return receipt,fmt.Errorf("uncensused actual runtime target import use")
        }
    }
    if receipt.imports==0||receipt.goos+receipt.goarch+receipt.gosched+receipt.version==0{return receipt,fmt.Errorf("runtime import is not a proved target-constant-only use")}
    return receipt,nil
}

func(q *typedIRRuntimeTargetProvider) runtimeObject(id IRSymbolID)types.Object{
    if id==0||int(id)>=len(q.program.Symbols){return nil}
    obj:=q.program.Symbols[id].Object
    if obj!=nil&&obj.Pkg()==q.stock{return obj}
    return nil
}

// Normal constant folding uses IRConst without a runtime symbol.
// If retained, a constant symbol can only name the checked string in a
// pure constant instruction. The distinct scheduler receipt admits
// only its exact checked direct call, never a runtime place/state.
func(q *typedIRRuntimeTargetProvider) checkConcreteIR()error{
    for _,typ:=range q.program.Types[1:]{
        var obj *types.TypeName
        switch x:=typ.Go.(type){
        case *types.Named:obj=x.Obj()
        case *types.Alias:obj=x.Obj()
        }
        if obj!=nil&&obj.Pkg()==q.stock{return fmt.Errorf("runtime target constants do not own runtime named types")}
    }
    for _,sym:=range q.program.Symbols[1:]{
        if obj:=sym.Object;obj!=nil&&obj.Pkg()==q.stock{
            if q.schedulerObject(obj){
                if q.scheduler==nil{return fmt.Errorf("runtime.Gosched lacks its actual scheduler source receipt")}
                if _,err:=q.checkedSchedulerFunction(obj);err!=nil{return err}
            }else if q.versionObject(obj){
                if q.version==nil{return fmt.Errorf("runtime.Version lacks its actual direct version source receipt")}
                if _,err:=q.checkedVersionFunction(obj);err!=nil{return err}
            }else if _,err:=q.checkedConstant(obj);err!=nil{return err}
        }
    }
    for _,f:=range q.program.Functions{
        seenVersion:=map[*ast.CallExpr]bool{}
        for _,place:=range f.Places[1:]{
            if q.runtimeObject(place.Symbol)!=nil{return irUnsupported(place.Span,"runtime target constants cannot own a runtime place")}
        }
        for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
            obj:=q.runtimeObject(i.Symbol)
            if obj==nil{continue}
            if q.schedulerObject(obj){
                if err:=q.checkSchedulerCall(f,i);err!=nil{return err}
                continue
            }
            if q.versionObject(obj){
                call,err:=q.checkVersionCall(f,i);if err!=nil{return err}
                if seenVersion[call]{return irUnsupported(i.Span,"duplicate actual runtime.Version source call in one physical owner")}
                seenVersion[call]=true
                continue
            }
            c,err:=q.checkedConstant(obj)
            if err!=nil{return irUnsupported(i.Span,"%s",err)}
            if i.Op!=IRConst||i.Callee!=0||i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||
                i.DeclaringReceiver!=0||i.Spread||i.Ellipsis||len(i.FieldPath)!=0||
                len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)!=1||
                i.Constant==nil||i.Constant.Kind()!=constant.String||
                constant.StringVal(i.Constant)!=constant.StringVal(c.Val()){
                return irUnsupported(i.Span,"runtime target provider cannot own a nonconstant operation")
            }
            v:=i.Results[0]
            if v==0||int(v)>=len(f.Values){return irUnsupported(i.Span,"runtime target constant lacks its actual result value")}
            t:=f.Values[v].Type
            if t==0||int(t)>=len(q.program.Types)||q.program.Types[t].Go==nil||
                !types.Identical(q.program.Types[t].Go,c.Type()){
                return irUnsupported(i.Span,"runtime target constant result type differs")
            }
        }}
        // A physical canonical call must correspond to an independently
        // checked source occurrence, and every such occurrence in this
        // emitted owner must survive exactly once. Other owners (including
        // uninstantiated source) confer no authority on this frame.
        for call,owner:=range q.versionCalls{
            source,_:=typedIRMethodSiteSourceOwner(q.bindings,f,call)
            if source!=nil&&source.Type==owner&&!seenVersion[call]{
                return irUnsupported(q.program.SpanNode(call),"missing actual runtime.Version source call in physical owner")
            }
        }
    }
    return nil
}

// Actual local packages importing the canonical stock runtime obtain
// the existing target-constant proof or the separate direct Gosched
// receipt. The Go runtime is inherent in Go execution, not a user
// initializer; the scheduler hint uses the existing generated OS-thread
// execution profile. Neither receipt translates or admits arbitrary
// runtime startup code, state, types, or another opaque package.
func prepareTypedIRRuntimeTargetProvider(p *IRProgram,profile *typedIRStockProfile,concrete ...*typedIRInstanceBindings)(*typedIRRuntimeTargetProvider,error){
    if p==nil||len(p.Packages)==0||len(concrete)>1{return nil,fmt.Errorf("missing actual runtime target typed IR program")}
    var bindings *typedIRInstanceBindings
    if len(concrete)==1{bindings=concrete[0]}
    q:=&typedIRRuntimeTargetProvider{program:p,profile:profile,bindings:bindings,owners:map[*types.Package]typedIRRuntimeTargetReceipt{},
        schedulerCalls:map[*ast.CallExpr]*types.Package{},versionCalls:map[*ast.CallExpr]*types.Package{},versionSpans:map[IRSpan]*ast.CallExpr{},versionFolded:map[*ast.CallExpr]typedIRRuntimeVersionFolded{}}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return nil,fmt.Errorf("missing actual checked source package")}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep.Path()!="runtime"||!p.StockPaths[dep.Path()]||p.packageIDs[dep]!=0{continue}
            if q.stock!=nil&&q.stock!=dep{return nil,fmt.Errorf("duplicate actual stock runtime identities")}
            q.stock=dep
            if profile==nil||profile!=p.StockProfile||p.IntBits!=64||p.GoSizes==nil||
                p.GoSizes.Sizeof(types.Typ[types.Int])!=8||p.GoSizes.Sizeof(types.Typ[types.Uintptr])!=8{
                return nil,fmt.Errorf("runtime target constants lack actual Go loader profile")
            }
            if q.source==nil{
                var err error
                q.source,err=authenticateTypedIRRuntimeTarget(profile)
                if err!=nil{return nil,err}
            }
            receipt,err:=q.census(pkg)
            if err!=nil{return nil,err}
            if _,exists:=q.owners[pkg.Source.Type];exists{return nil,fmt.Errorf("duplicate runtime target import owner")}
            q.owners[pkg.Source.Type]=receipt
        }
    }
    if q.stock!=nil{
        if err:=q.checkConcreteIR();err!=nil{return nil,err}
    }
    return q,nil
}

func(q *typedIRRuntimeTargetProvider) ownsStandardImport(source,dep *types.Package)bool{
    if q==nil||q.source==nil||q.stock==nil||dep!=q.stock||source==nil{return false}
    r,ok:=q.owners[source]
    return ok&&r.imports>0&&(r.goos+r.goarch>0||r.gosched>0&&q.scheduler!=nil||r.version>0&&q.version!=nil)
}

// Final same-program check before publishing generated output. Do not
// manufacture a native operation or IR symbol to claim the import:
// retain this explicit actual source-and-target receipt in the shared
// registry. No Rust runtime module is emitted for a compile-time fact.
func(q *typedIRRuntimeTargetProvider) revalidate(p *IRProgram,profile *typedIRStockProfile)error{
    if q==nil||q.program!=p||q.profile!=profile{return fmt.Errorf("different runtime target provider transaction")}
    current,err:=prepareTypedIRRuntimeTargetProvider(p,profile,q.bindings)
    if err!=nil{return err}
    if current.stock!=q.stock||len(current.owners)!=len(q.owners){return fmt.Errorf("different actual runtime target import owners")}
    if (current.source==nil)!=(q.source==nil){return fmt.Errorf("different actual runtime target source")}
    if q.source!=nil&&*current.source!=*q.source{return fmt.Errorf("different actual runtime target source")}
    if current.bindings!=q.bindings||(current.scheduler==nil)!=(q.scheduler==nil)||
        len(current.schedulerCalls)!=len(q.schedulerCalls){return fmt.Errorf("different actual runtime scheduler receipt")}
    if q.scheduler!=nil&&*current.scheduler!=*q.scheduler{return fmt.Errorf("different actual runtime scheduler source")}
    for call,source:=range q.schedulerCalls{if current.schedulerCalls[call]!=source{return fmt.Errorf("different actual runtime scheduler call")}}
    if (current.version==nil)!=(q.version==nil)||len(current.versionCalls)!=len(q.versionCalls)||len(current.versionSpans)!=len(q.versionSpans)||len(current.versionFolded)!=len(q.versionFolded){return fmt.Errorf("different actual runtime version receipt")}
    if q.version!=nil&&*current.version!=*q.version{return fmt.Errorf("different actual runtime version source")}
    for call,source:=range q.versionCalls{if current.versionCalls[call]!=source{return fmt.Errorf("different actual runtime version call")}}
    for span,call:=range q.versionSpans{if current.versionSpans[span]!=call{return fmt.Errorf("different actual runtime version call span")}}
    for call,folded:=range q.versionFolded{if current.versionFolded[call]!=folded{return fmt.Errorf("different actual folded runtime.Version source occurrence")}}
    for source,receipt:=range q.owners{
        if current.owners[source]!=receipt{return fmt.Errorf("different checked runtime target constant use receipt")}
    }
    return nil
}
