package compiler

// This receipt proves a redundant direct fmt import edge relative to the
// EXISTING selected canonical testing test profile. It is not a fmt
// operation, general stock startup, GC, sync.Pool or allocator receipt.
// The caller MUST independently prove every actual fmt source use belongs
// exclusively to an unselected, unentered Example. This helper alone does
// not authorize an import or change any provider registry.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "sort"
)

type typedIRTestingFmtBaseline struct {
    stock *preparedTypedIRStock
    source *Package
    fmtPkg,testingPkg *types.Package
    fmtSource,testingSource *typedIRStockInventoryReceipt
    stockRows []string
    localRows []string
    order,due []IRPackageID
    reach map[string][]string
    iter *typedIRIterStartup
    roots []IRTestRoot
    testingProfile []byte
    diagnostics []typedIRFmtSite
}

func typedIRTestingFmtBaselineStock(p *IRProgram,q *typedIRInterfacePlanner,path string)(*types.Package,error){
    meta,ok:=p.StockProfile.packages[path]
    if !ok||!p.StockPaths[path]||!meta.Standard||!meta.Goroot||meta.ImportPath!=path||meta.ForTest!=""||
        !filepath.IsAbs(meta.Export){return nil,fmt.Errorf("missing actual selected testing fmt baseline export: %s",path)}
    canonical,err:=filepath.EvalSymlinks(meta.Export)
    st,statErr:=os.Lstat(meta.Export)
    if err!=nil||canonical!=meta.Export||statErr!=nil||!st.Mode().IsRegular(){
        return nil,fmt.Errorf("different actual testing fmt baseline export path: %s",path)
    }
    actual,err:=q.actualStockPackage(path);if err!=nil{return nil,err}
    completed,err:=p.Compiler.ext.Import(path);if err!=nil{return nil,err}
    if actual==nil||completed!=actual||!actual.Complete()||actual.Path()!=path||actual.Name()!=meta.Name||p.packageIDs[actual]!=0{
        return nil,fmt.Errorf("different actual testing fmt baseline stock owner: %s",path)
    }
    return actual,nil
}

func typedIRTestingFmtBaselineTestingSpec()typedIRStockInventorySpec{
    return typedIRStockInventorySpec{path:"testing",name:"testing",
        selected:[]string{"allocs.go","benchmark.go","cover.go","example.go","fuzz.go","match.go","newcover.go","run_example.go","testing.go","testing_other.go"},
        sources:map[string]string{
            "allocs.go":"4fa935b51bd22e94d35d285234c4fb42329708348901915565990e64e8864a72",
            "benchmark.go":"ce7b0158ea5c5b0911cfb14ba50c0f1fdc631bf86ec6a5b5530d0f3aaac0ba20",
            "cover.go":"18dbd25f782023cb72e2b1847e960313ff6eeb62b749433752e51c51dca2d4ec",
            "example.go":"52e4417a3bec0e28c77e8009c06984fca5158226abf559ff08857e389c1f374e",
            "fuzz.go":"f26c1704f1c914b29197f7e4a5099c94cb53bd8fed9ec09dd70d2c5a6ee9879c",
            "match.go":"f28418759ed48c72821b5ecc3700041b74151108557618f50d355ea98a1bbebe",
            "newcover.go":"2c9331c056e707a8d6fc527108f1f3ec835e8fd2b9841c39637e2113275a3f43",
            "run_example.go":"eb8b54a7ebab3c437dd5ac67b56fdb4ee11ac2aa6796f5a8ce362730f276ad38",
            "run_example_wasm.go":"2f14b5853fbebaa7e3715989fb39984a90b78ba11cdc98a3d5238bcb74fc2965",
            "testing.go":"bb48f8fd36ad46a7d67dfe720dd367a25cdac91739f568830d1b0863ae0255ce",
            "testing_other.go":"9b5a2b1dcede8e25ee003f6921ac3c6566a71fe27e7d42d3f662cab4255239e2",
            "testing_windows.go":"94163b9140aaf534fd76cf2e6175f8682ac77c66854b84156b7890e13cc4afc6",
        }}
}
func typedIRTestingFmtBaselineFmtSpec()typedIRStockInventorySpec{
    return typedIRStockInventorySpec{path:"fmt",name:"fmt",
        selected:[]string{"doc.go","errors.go","format.go","print.go","scan.go"},
        sources:map[string]string{
            "doc.go":"400732eb804a960f2c1bdfbd88a5cb183e11e7a46bbb44f2b0784d0b1b171a05",
            "errors.go":"01fd304868493a3aa1198cc79a56274930f687353e9405211ca063c1b8195ea6",
            "format.go":"a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335",
            "print.go":"57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
            "scan.go":"ac416ad4fba7f9901c737a203950d5d57220d1401e4bc7f0a2420389b88a86cd",
        }}
}

// Exact transitive dependency relation over the captured selected stock
// AND checked local vertices. Compare the whole relation, not merely a
// count or one topological order. Removing a truly redundant edge
// preserves every dependency constraint, including existing action due
// boundaries. Extra captured tool/test-main stock rows remain unchanged;
// this does not grant their initialization or any newly reached package.
func typedIRTestingFmtBaselineClosure(edges map[string][]string,removeFrom,removeTo string)(map[string][]string,error){
    active:=map[string]bool{}
    memo:=map[string][]string{}
    var visit func(string)([]string,error)
    visit=func(v string)([]string,error){
        if r,ok:=memo[v];ok{return r,nil}
        deps,ok:=edges[v]
        if !ok||active[v]{return nil,fmt.Errorf("missing or cyclic testing fmt baseline node: %s",v)}
        active[v]=true
        defer delete(active,v)
        seen:=map[string]bool{}
        for _,dep:=range deps{
            if v==removeFrom&&dep==removeTo{continue}
            child,err:=visit(dep);if err!=nil{return nil,err}
            seen[dep]=true
            for _,id:=range child{seen[id]=true}
        }
        r:=[]string{}
        for id:=range seen{r=append(r,id)}
        sort.Strings(r)
        memo[v]=r
        return r,nil
    }
    for v:=range edges{if _,err:=visit(v);err!=nil{return nil,err}}
    return memo,nil
}

func prepareTypedIRTestingFmtBaseline(s *preparedTypedIRStock,source *Package)(*typedIRTestingFmtBaseline,error){
    bad:=func(why string)(*typedIRTestingFmtBaseline,error){return nil,fmt.Errorf("unproved redundant testing fmt baseline: %s",why)}
    if s==nil||s.program==nil||!s.matches(s.program,s.owner){return bad("missing actual final stock transaction")}
    p,q:=s.program,s.owner
    if !typedIRMathPureOrdinaryUnit(p,s.profile)||!typedIRChannelOrdinaryOwnership(p)||
        p.pureSDKDiagnostic!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
        s.bindings.Graph.archiveCutObservation!=nil||s.bindings.Graph.selectedSourceProgram!=nil||s.bindings.Graph.manualPlan!=nil||
        p.Compiler==nil||p.Compiler.ext==nil||p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||typedIRHasGoSource(p)||
        s.profile.GoVersion!="go1.26.3"||s.profile.GoOS!="linux"||s.profile.GoArch!="amd64"||
        s.profile.GoAMD64!="v1"||s.profile.GoFlags!=""||s.profile.GoExperiment!=""{
        return bad("ordinary selected pinned synchronous unit profile")
    }
    // Reuse the established actual testing root and physical source
    // check. The math-named reach helper makes no package admission;
    // it checks precisely this shared test/source/startup root contract.
    if _,err:=typedIRMathPureUnitReach(p,s.profile);err!=nil{return nil,err}
    testing,err:=typedIRTestingFmtBaselineStock(p,q,"testing");if err!=nil{return nil,err}
    console,err:=typedIRTestingFmtBaselineStock(p,q,"fmt");if err!=nil{return nil,err}
    if source==nil||source.Type==nil||source.Info==nil||testing!=p.TestingPackage||
        p.SourcePackage(p.packageIDs[source.Type])!=source||!p.testingOwnsStandardImport(source.Type,testing){
        return bad("actual same-source existing canonical testing import")
    }
    testingSpec,fmtSpec:=typedIRTestingFmtBaselineTestingSpec(),typedIRTestingFmtBaselineFmtSpec()
    ti,err:=authenticateTypedIRStockInventory(s.profile,testingSpec);if err!=nil{return nil,err}
    if _,_,err=typedIRPrivateInitParseSelected(s.profile,testingSpec,ti);err!=nil{return nil,err}
    fi,err:=authenticateTypedIRStockInventory(s.profile,fmtSpec);if err!=nil{return nil,err}
    fs,files,err:=typedIRPrivateInitParseSelected(s.profile,fmtSpec,fi);if err!=nil{return nil,err}
    if !typedIRProcessExitContainsOnce(s.profile.packages["testing"].Imports,"fmt"){
        return bad("actual pinned testing does not directly depend on fmt")
    }
    // These five original fmt initializers are not no-work, even where
    // a native linked image folds or discards a private leaf. No fmt
    // initializer is issued here. The already-selected testing baseline
    // contains the same package and the same init constraints.
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},Implicits:map[ast.Node]types.Object{}}
    config:=types.Config{Importer:p.Compiler.ext,GoVersion:s.profile.GoVersion,Sizes:p.GoSizes}
    checked,err:=config.Check("fmt",fs,files,info)
    if err!=nil{return nil,err}
    names:=[]string{"ppFree","space","ssFree","errComplex","errBool"}
    if checked==nil||checked==console||!checked.Complete()||len(info.InitOrder)!=len(names){return bad("exact selected fmt initializer inventory")}
    for i,name:=range names{
        row:=info.InitOrder[i]
        if row==nil||len(row.Lhs)!=1||row.Lhs[0]!=checked.Scope().Lookup(name)||row.Lhs[0].Pkg()!=checked{
            return bad("exact selected fmt ordered initializer objects")
        }
    }
    for _,file:=range files{for _,decl:=range file.Decls{
        if f,ok:=decl.(*ast.FuncDecl);ok&&f.Recv==nil&&f.Name.Name=="init"{return bad("unexpected explicit fmt initializer")}
    }}
    r:=&typedIRTestingFmtBaseline{stock:s,source:source,fmtPkg:console,testingPkg:testing,fmtSource:fi,testingSource:ti,
        order:append([]IRPackageID(nil),p.InitPackages...),roots:append([]IRTestRoot(nil),p.TestRoots...),testingProfile:append([]byte(nil),p.TestingProfile...)}
    edges:=map[string][]string{}
    paths:=[]string{}
    for path,m:=range s.profile.packages{
        if path==""||!m.Standard||!m.Goroot||m.ImportPath!=path||m.ForTest!=""||!p.StockPaths[path]{return bad("different selected stock metadata "+path)}
        paths=append(paths,path)
        deps:=map[string]bool{}
        for _,dep:=range m.Imports{
            if deps[dep]||!p.StockPaths[dep]{return bad("different selected stock dependency "+path)}
            deps[dep]=true
        }
        for from,to:=range m.ImportMap{
            if from==""||to==""||!deps[to]{return bad("different selected stock import remap "+path)}
        }
        edges[path]=append([]string(nil),m.Imports...)
    }
    for path,selected:=range p.StockPaths{if selected{if _,ok:=edges[path];!ok{return bad("missing selected stock row "+path)}}}
    sort.Strings(paths)
    for _,path:=range paths{
        raw,err:=json.Marshal(struct{Meta GoPackage;Compiled []string}{s.profile.packages[path],s.profile.compiledGoFiles[path]})
        if err!=nil{return nil,err}
        r.stockRows=append(r.stockRows,path+"="+externalSHA(raw))
    }
    // First scope: no local initializer, global or explicit init can
    // observe a difference in relative startup timing. No other directly
    // imported stock effect/allocator observer is admitted. The selected
    // Test package alone has the exact fmt/testing pair.
    if len(p.InitPackages)!=len(p.Packages)-1{return bad("incomplete actual local startup order")}
    positions:=map[IRPackageID]int{}
    for k,id:=range p.InitPackages{
        if id==0||int(id)>=len(p.Packages)||p.Packages[id].ID!=id{return bad("different local initialization boundary")}
        if _,duplicate:=positions[id];duplicate{return bad("duplicate actual local initialization boundary")}
        positions[id]=k
    }
    key:=func(pkg *types.Package)string{
        if p.packageIDs[pkg]!=0{return "local:"+pkg.Path()}
        return pkg.Path()
    }
    sourceKey:=key(source.Type)
    foundFmt,foundTesting,fmtImports:=0,0,0
    for _,id:=range p.InitPackages{
        pkg:=p.Packages[id]
        src:=pkg.Source
        if src==nil||src.Type==nil||src.Info==nil||p.SourcePackage(id)!=src||p.packageIDs[src.Type]!=id||
            len(pkg.Globals)!=0||len(pkg.InitOrder)!=0||len(pkg.InitFuncs)!=0||pkg.InitFunction!=0||len(src.Info.InitOrder)!=0{
            return bad("actual local global or initializer observer")
        }
        for _,file:=range src.Files{
            if file==nil{return bad("missing exact local source file")}
            for _,im:=range file.Imports{
                pn:=src.Info.PkgNameOf(im)
                if pn==nil||pn.Imported()!=console{continue}
                if src!=source||pn.Pkg()!=src.Type||pn.Name()=="_"||pn.Name()=="."{
                    return bad("different or blank actual fmt source import")
                }
                fmtImports++
            }
            for _,decl:=range file.Decls{
                if fn,ok:=decl.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name.Name=="init"{return bad("actual explicit local initializer")}
            }
            for _,group:=range file.Comments{for _,comment:=range group.List{
                if len(comment.Text)>=13&&comment.Text[:13]=="//go:linkname"{return bad("unowned local linked observer")}
            }}
        }
        // All local testing observations must still be on the existing
        // restricted T type/method family. In particular AllocsPerRun,
        // Benchmark, F, M, arbitrary package functions and runtime
        // counters are not described by this redundant edge.
        for _,obj:=range src.Info.Uses{
            if obj==nil||obj.Pkg()!=testing{continue}
            if obj==testing.Scope().Lookup("T"){continue}
            fn,ok:=obj.(*types.Func)
            if !ok||testingCanonicalMethod(p,fn)==nil{return bad("unowned local testing observer")}
            switch fn.Name(){case "Run","Helper","Error","Errorf","Fatal","Fatalf","Log","Logf":default:return bad("unowned local testing method observer")}
        }
        direct:=[]string{}
        seen:=map[string]bool{}
        for _,dep:=range src.Type.Imports(){
            if dep==nil||seen[dep.Path()]{return bad("different actual local dependency")}
            seen[dep.Path()]=true
            if local:=p.packageIDs[dep];local!=0{
                rank,ok:=positions[local]
                if !ok||rank>=positions[id]{return bad("different actual local dependency order")}
            }else{
                if src!=source{return bad("additional local stock importer")}
                switch dep{
                case console:foundFmt++
                case testing:foundTesting++
                default:return bad("other directly imported stock observer")
                }
            }
            direct=append(direct,key(dep))
        }
        // The actual test augmentation may repeat a local path in the
        // physical Go-list Imports roster. Preserve that raw metadata
        // while comparing its canonical set to the checked source.
        metadata:=map[string]bool{}
        for _,path:=range src.Imports{metadata[path]=true}
        for from,to:=range src.ImportMap{if from!=to{return bad("different actual local import remap")}}
        if len(metadata)!=len(seen){return bad("different actual local import metadata")}
        for dep:=range seen{if !metadata[dep]{return bad("different actual local import metadata")}}
        node:=key(src.Type)
        if _,existing:=edges[node];existing{return bad("duplicate actual local node")}
        sort.Strings(direct)
        edges[node]=direct
        raw,err:=json.Marshal(struct{Direct []string;Imports []string;ImportMap map[string]string}{direct,src.Imports,src.ImportMap})
        if err!=nil{return nil,err}
        r.localRows=append(r.localRows,node+"="+externalSHA(raw))
    }
    if foundFmt!=1||foundTesting!=1||fmtImports!=1||q.standardUses[source.Type][console]{
        return bad("not the exact otherwise unowned redundant direct fmt import")
    }
    actual,err:=typedIRTestingFmtBaselineClosure(edges,"","");if err!=nil{return nil,err}
    without,err:=typedIRTestingFmtBaselineClosure(edges,sourceKey,"fmt");if err!=nil{return nil,err}
    if !reflect.DeepEqual(actual,without){return bad("direct fmt edge changes actual transitive initialization relation")}
    r.reach=actual
    // Real testing adapter already owns the actual formatter domain at
    // its physical testing diagnostic sites. This independently proves
    // the current baseline, not a synthetic fmt.Print/Println call.
    for _,fn:=range p.Functions{
        if fn==nil{return bad("missing actual lowered unit frame")}
        for _,place:=range fn.Places[1:]{
            if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols){
                obj:=p.Symbols[place.Symbol].Object
                if obj!=nil&&obj.Pkg()==console{return bad("actual fmt storage in selected unit")}
            }
        }
        for _,block:=range fn.Blocks[1:]{for _,i:=range block.Instrs{
            switch i.Op{
            case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRChanSend,IRChanRecv,IRSelectReady,IRSelectChoose,IRSelectDeadlock,IRSelectCommit:
                return bad("asynchronous or channel observer in restricted unit baseline")
            }
            if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
                obj:=p.Symbols[i.Symbol].Object
                if obj!=nil&&obj.Pkg()==console{return bad("actual fmt operation in selected unit")}
            }
            e:=irRustEmitter{p:p,fn:fn,interfaces:q}
            _,formatted,operands,handled,err:=e.testingFormatOperands(i)
            if err!=nil{return nil,err}
            if !handled{continue}
            site:=typedIRFmtSite{fn:fn,pack:operands[0],symbol:i.Symbol}
            if formatted{site.format,site.pack=operands[0],operands[1]}
            if _,ok:=q.fmtPieces[site];!ok{return bad("missing actual existing testing formatter site")}
            r.diagnostics=append(r.diagnostics,site)
        }}
    }
    if len(r.diagnostics)==0{return bad("no independently existing testing formatter domain")}
    actions:=s.initializationActions()
    iter:=s.iterStartup
    if iter==nil||len(actions)!=1||actions[0]!=iter||iter.stock!=s{
        return bad("missing or different existing iter baseline action")
    }
    iterPkg,err:=iter.startupOwner(p,q);if err!=nil{return nil,err}
    actualIter,err:=typedIRStockPushIteratorPackage(q)
    if err!=nil||actualIter!=iterPkg{return bad("different actual iter startup identity")}
    if err:=iter.revalidate();err!=nil{return nil,err}
    due,err:=typedIRIterDuePackages(p);if err!=nil{return nil,err}
    var hypothetical []IRPackageID
    for _,id:=range p.InitPackages{
        for _,dep:=range without[key(p.SourcePackage(id).Type)]{
            if dep=="iter"{hypothetical=append(hypothetical,id);break}
        }
    }
    if len(due)==0||!reflect.DeepEqual(due,iter.due)||!reflect.DeepEqual(due,hypothetical){
        return bad("redundant edge changes actual iter due action")
    }
    r.iter=iter
    r.due=append([]IRPackageID(nil),due...)
    return r,nil
}

func(r *typedIRTestingFmtBaseline) revalidate(s *preparedTypedIRStock,source *Package)error{
    if r==nil||r.stock!=s||r.source!=source{return fmt.Errorf("different testing fmt redundant baseline receipt")}
    n,err:=prepareTypedIRTestingFmtBaseline(s,source)
    if err!=nil{return err}
    if n.fmtPkg!=r.fmtPkg||n.testingPkg!=r.testingPkg||!n.fmtSource.same(r.fmtSource)||!n.testingSource.same(r.testingSource)||
        !reflect.DeepEqual(n.stockRows,r.stockRows)||!reflect.DeepEqual(n.localRows,r.localRows)||
        !reflect.DeepEqual(n.order,r.order)||!reflect.DeepEqual(n.due,r.due)||!reflect.DeepEqual(n.reach,r.reach)||n.iter!=r.iter||
        !reflect.DeepEqual(n.roots,r.roots)||!bytes.Equal(n.testingProfile,r.testingProfile)||!reflect.DeepEqual(n.diagnostics,r.diagnostics){
        return fmt.Errorf("different actual testing fmt baseline/source dependency receipt")
    }
    return nil
}
