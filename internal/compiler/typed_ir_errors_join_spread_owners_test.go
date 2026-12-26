package compiler

import (
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

func TestTypedIRErrorsJoinSpreadOwnersActualSource(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RG_ERRORS_JOIN_SPREAD_OWNERS_OUT")!="")
    fixture:=filepath.Join("..","..","testdata","typed_ir","errors_join_spread_owners")
    mod,e:=os.ReadFile(filepath.Join(fixture,"go.mod.txt"));if e!=nil||len(mod)!=42||typedIRManualDigest(mod)!="c3fa6cbb8d7815c526ecc75a735e145ef3cfa023bad97665498a0d4dacfe5682"{t.Fatal("exact selected Join spread owners module",e)}
    main,e:=os.ReadFile(filepath.Join(fixture,"main.go.txt"));if e!=nil||len(main)!=789||typedIRManualDigest(main)!="ecd8a921f03a30c1e4f94d904c8b46564a0a0d42f0a7997d699f17b638ae94c4"{t.Fatal("exact selected Join spread owners source",e)}
    dir:=t.TempDir()
    for name,raw:=range map[string][]byte{"go.mod":mod,"main.go":main}{
        if e=os.WriteFile(filepath.Join(dir,name),raw,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil{t.Fatal("actual ordinary checked source",e)}
    planner,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
    if e!=nil||planner==nil||stock==nil||stock.errorWrapping==nil||stock.bindings==nil||stock.bindings.Graph==nil{
        t.Fatal("actual ordinary checked source-owner graph/stock",e)
    }
    sites:=[]typedIRErrorsJoinSite{}
    roles:=map[string]int{}
    counts:=map[string]int{}
    for _,site:=range stock.errorWrapping.sites{
        name:=""
        switch site.kind{
        case typedIRStdErrorJoin:name="Join"
        case typedIRStdErrorIs:name="Is"
        default:t.Fatal("unexpected actual selected canonical operation")
        }
        if site.function==nil||site.function.Instance==0||site.owner==nil||site.owner.Path()!="errors"||site.errorMethod==0||
            !stock.errorWrapping.owns(stock,site.function,site.original){t.Fatal("actual checked stock source site",name)}
        if name=="Join"{
            if !site.original.Ellipsis||len(site.original.Inputs)!=1||site.original.Span.File==0||
                int(site.original.Span.File)>=len(p.Files){t.Fatal("actual explicit Join spread")}
            file:=p.Files[site.original.Span.File]
            var call *ast.CallExpr
            count:=0
            ast.Inspect(file.AST,func(n ast.Node)bool{
                candidate,ok:=n.(*ast.CallExpr)
                if ok&&p.SpanNode(candidate)==site.original.Span{call=candidate;count++}
                return true
            })
            if count!=1||call==nil||len(call.Args)!=1||!call.Ellipsis.IsValid(){t.Fatal("unique actual explicit spread source")}
            source,owner:=typedIRMethodSiteSourceOwner(stock.bindings,site.function,call)
            if source==nil||source.Info==nil||owner==nil{t.Fatal("actual independently checked source-owner identity")}
            if site.function.InitOwner{
                roles["package_initializer"]++
            }else if site.function.Closure!=0{
                closure:=stock.bindings.Graph.Closure(site.function.Closure)
                if closure==nil||closure.Range==nil||closure.Range.Key==nil||
                    !typedIRMethodSiteInFrame(stock.bindings,site.function.Instance,closure.Range.Key,call){
                    t.Fatal("actual checked range yield assignment target source")
                }
                roles["range_assignment_callback"]++
            }else{
                typ,e:=stock.bindings.Graph.ActualType(site.function.Instance,source.Info.TypeOf(call.Args[0]))
                formal:=types.NewSlice(types.Universe.Lookup("error").Type())
                if e!=nil||typ==nil||!types.AssignableTo(typ,formal){t.Fatal("actual instantiated assignable spread slice",e)}
                final,e:=irInterfaceValueType(p,site.function,site.original.Inputs[0]);if e!=nil||!types.Identical(final,formal){
                    t.Fatal("actual lowered exact unnamed error slice",e)
                }
                if id,ok:=ast.Unparen(call.Args[0]).(*ast.Ident);ok&&source.Info.Uses[id]==types.Universe.Lookup("nil"){
                    roles["ordinary_canonical_nil"]++
                }else{
                    named,ok:=typ.(*types.Named)
                    if !ok||named.Obj().Name()!="Causes"||types.Identical(named,formal){
                        t.Fatal("actual named assignable spread slice")
                    }
                    roles["ordinary_named_slice"]++
                }
            }
        }else if site.original.Ellipsis{t.Fatal("non-Join spread")}
        sites=append(sites,typedIRErrorsJoinSite{site.function.Instance,site.block,site.index,site.original.Span,
            site.original.Symbol,site.original.Inputs,site.original.Results,name,site.original.Ellipsis,site.errorMethod,site.unwrapManyMethod})
        counts[name]++
    }
    if len(sites)!=5||counts["Join"]!=4||counts["Is"]!=1||len(roles)!=4||roles["package_initializer"]!=1||
        roles["ordinary_canonical_nil"]!=1||
        roles["ordinary_named_slice"]!=1||roles["range_assignment_callback"]!=1||stock.errorWrapping.inventory["errors"]==nil||
        stock.errorWrapping.comparableSource==nil{t.Fatal("different actual source owner census",counts,roles)}
    if e=emitTypedIR(p,planner);e!=nil{t.Fatal("actual common ordinary Join spread source owner Rust emission",e)}
    if len(p.Compiler.files["Cargo.toml"])==0||len(p.Compiler.files["src/main.rs"])==0{t.Fatal("actual ordinary Rust crate")}
    physical:=map[string]typedIRErrorsJoinPhysical{};names:=[]string{}
    for name,code:=range p.Compiler.files{
        if name==""||filepath.IsAbs(name)||filepath.ToSlash(filepath.Clean(name))!=name||strings.Contains(name,"\\")||strings.HasPrefix(name,"../"){t.Fatal("different actual emitted source path",name)}
        physical[name]=typedIRErrorsJoinPhysical{len(code),typedIRManualDigest([]byte(code))}
        names=append(names,name)
    }
    receipt:=struct{
        Schema,Status string
        SourceFiles map[string]typedIRErrorsJoinPhysical
        Sites []typedIRErrorsJoinSite
        Counts,OwnerRoles map[string]int
        ActualCanonicalStockJoin,RuntimeExecuted bool
        PhysicalFiles map[string]typedIRErrorsJoinPhysical
    }{"typed-ir-ordinary-errors-join-spread-owners-source-ir-emission/v1","checked_actual_ordinary_errors_join_spread_owners_source_graph_ir_emitted_not_executed",
        map[string]typedIRErrorsJoinPhysical{"go.mod":{len(mod),typedIRManualDigest(mod)},"main.go":{len(main),typedIRManualDigest(main)}},
        sites,counts,roles,true,false,physical}
    sort.Strings(names)
    if out:=os.Getenv("RG_ERRORS_JOIN_SPREAD_OWNERS_OUT");out!=""{
        if !filepath.IsAbs(out)||filepath.Clean(out)!=out{t.Fatal("fresh absolute ordinary output")}
        parent,e:=filepath.EvalSymlinks(filepath.Dir(out));if e!=nil||parent!=filepath.Dir(out){t.Fatal("exact output parent",e)}
        if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("output already exists")}
        if _,e=os.Lstat(out+".receipt.json");!os.IsNotExist(e){t.Fatal("receipt exists")}
        if e=os.Mkdir(out,0700);e!=nil{t.Fatal(e)}
        for _,name:=range names{
            path:=filepath.Join(out,filepath.FromSlash(name))
            if e=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)}
            if e=os.WriteFile(path,[]byte(p.Compiler.files[name]),0600);e!=nil{t.Fatal(e)}
        }
        raw,e:=json.MarshalIndent(receipt,"","  ");if e!=nil{t.Fatal(e)}
        if e=os.WriteFile(out+".receipt.json",append(raw,'\n'),0600);e!=nil{t.Fatal(e)}
    }
}
