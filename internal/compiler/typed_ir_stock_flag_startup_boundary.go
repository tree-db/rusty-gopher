package compiler

// Independent selected-source and scheduler boundary for a future
// ordinary flag action. This does not admit a flag call, Args observer,
// startup import, error allocation, formatter, process exit or runtime
// action. Its final check requires the already completed stock transaction
// and actual separately prepared Args owner; effect authorization remains
// a separate prerequisite of its consumer.

import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "sort"
)

type typedIRFlagBoundaryEdge struct{
    source,dep *types.Package
    id IRPackageID
}
type typedIRFlagBoundaryStockRow struct{
    path, hash string
}
type typedIRFlagStartupBoundary struct{
    p *IRProgram
    b *typedIRInstanceBindings
    nomination *typedIRFlagBoolSourcePlan
    generic *flagCommandSourcePlan
    flag,os,encoding,strings *types.Package
    owner IRPackageID
    order []IRPackageID
    prior []IRPackageID
    baseline,delta []string
    edges []typedIRFlagBoundaryEdge
    rows []typedIRFlagBoundaryStockRow
    flagInventory,encodingInventory *typedIRStockInventoryReceipt
    stringsSelection typedIRMathPureSelection
    priorIter *typedIRIterStartup
    priorIterDue []IRPackageID
    redundant *typedIRFlagRedundantStrconv // one separately sealed relative source-only startup edge
    dormantFmt *typedIRFlagDormantFmtReceipt // retained nonredundant fmt startup edge, no source operation
}

func typedIRFlagBoundaryCanonicalStock(p *IRProgram,path string)(*types.Package,error){
    if p==nil||p.StockProfile==nil||p.Compiler==nil||p.Compiler.ext==nil||!p.StockPaths[path]{
        return nil,fmt.Errorf("missing actual flag startup selected stock owner: %s",path)
    }
    m,ok:=p.StockProfile.packages[path]
    if !ok||!m.Standard||!m.Goroot||m.ForTest!=""||m.ImportPath!=path||
        !filepath.IsAbs(m.Export){return nil,fmt.Errorf("different actual flag startup selected export: %s",path)}
    actual,err:=filepath.EvalSymlinks(m.Export)
    st,statErr:=os.Lstat(m.Export)
    if err!=nil||actual!=m.Export||statErr!=nil||!st.Mode().IsRegular(){return nil,fmt.Errorf("noncanonical flag startup export: %s",path)}
    pkg,err:=p.Compiler.ext.Import(path)
    if err!=nil{return nil,err}
    if pkg==nil||!pkg.Complete()||pkg.Path()!=path||pkg.Name()!=m.Name||p.packageIDs[pkg]!=0{
        return nil,fmt.Errorf("different actual flag startup stock package: %s",path)
    }
    return pkg,nil
}

// Actual selected stock graph membership, not an executable initializer
// proof. Keep exact imports and compiled rows in the surrounding receipt.
func typedIRFlagBoundaryStockClosure(p *IRProgram,roots []string)(map[string]bool,error){
    done,active:=map[string]bool{},map[string]bool{}
    var visit func(string)error
    visit=func(path string)error{
        if done[path]{return nil}
        if active[path]{return fmt.Errorf("cyclic actual flag startup stock closure: %s",path)}
        m,ok:=p.StockProfile.packages[path]
        if !ok||!p.StockPaths[path]||!m.Standard||!m.Goroot||m.ImportPath!=path||m.ForTest!=""{
            return fmt.Errorf("missing actual flag startup stock closure row: %s",path)
        }
        for from,to:=range m.ImportMap{if from!=to{return fmt.Errorf("remapped flag startup stock edge: %s",path)}}
        active[path]=true
        seen:=map[string]bool{}
        for _,dep:=range m.Imports{
            if dep==""||seen[dep]{return fmt.Errorf("different actual flag startup stock imports: %s",path)}
            seen[dep]=true
            if err:=visit(dep);err!=nil{return err}
        }
        delete(active,path);done[path]=true
        return nil
    }
    for _,path:=range roots{if err:=visit(path);err!=nil{return nil,err}}
    return done,nil
}

func typedIRFlagStartupBoundarySource(p *IRProgram,flag *types.Package)(*typedIRFlagStartupBoundary,error){
    return typedIRFlagStartupBoundarySourceMode(p,flag,nil)
}

// The independent private flag backing is selected only by its exact
// already checked generic source nomination, never package presence.
func typedIRFlagStartupBoundarySourceMode(p *IRProgram,flag *types.Package,generic *flagCommandSourcePlan)(*typedIRFlagStartupBoundary,error){
    if generic!=nil&&(generic.self!=generic||generic.p!=p||generic.canonical!=flag||generic.source==nil){return nil,fmt.Errorf("different actual generic flag startup source nomination")}
    if p==nil||!typedIRMathPureOrdinaryCommand(p,p.StockProfile)||!typedIRChannelOrdinaryOwnership(p)||
        p.pureSDKDiagnostic!=nil||typedIRHasGoSource(p)||p.Compiler==nil||p.Compiler.ext==nil||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
        p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||
        p.StockProfile.GoArch!="amd64"||p.StockProfile.GoAMD64!="v1"||
        p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""{
        return nil,fmt.Errorf("flag startup boundary requires the exact ordinary selected command profile")
    }
    canonical,err:=typedIRFlagBoundaryCanonicalStock(p,"flag")
    if err!=nil||canonical!=flag{return nil,fmt.Errorf("different canonical flag startup owner")}
    osPkg,err:=typedIRFlagBoundaryCanonicalStock(p,"os");if err!=nil{return nil,err}
    enc,err:=typedIRFlagBoundaryCanonicalStock(p,"encoding");if err!=nil{return nil,err}
    str,err:=typedIRFlagBoundaryCanonicalStock(p,"strings");if err!=nil{return nil,err}

    flagSpec:=typedIRStockInventorySpec{path:"flag",name:"flag",selected:[]string{"flag.go"},
        sources:map[string]string{"flag.go":"eb3238110346601e8e014dac5e5fa873bde7c94bb2f33053f92fd175c1b2a1f1"}}
    fi,err:=authenticateTypedIRStockInventory(p.StockProfile,flagSpec);if err!=nil{return nil,err}
    if _,_,err=typedIRPrivateInitParseSelected(p.StockProfile,flagSpec,fi);err!=nil{return nil,err}
    if !typedIRStockInventorySameSet(p.StockProfile.packages["flag"].Imports,
        []string{"encoding","errors","fmt","io","os","reflect","runtime","slices","strconv","strings","time"}){
        return nil,fmt.Errorf("different actual flags stock direct dependency set")
    }
    // encoding contributes only type declarations to this selected
    // stock delta. Do not attach a direct-source no-op import receipt.
    encSpec:=typedIRStockEncodingSourceSpec()
    ei,err:=authenticateTypedIRStockInventory(p.StockProfile,encSpec);if err!=nil{return nil,err}
    if _,_,err=typedIRPrivateInitParseSelected(p.StockProfile,encSpec,ei);err!=nil{return nil,err}
    raw,err:=typedIRPrivateInitReadPinned(ei.dir,"encoding.go",encSpec.sources["encoding.go"]);if err!=nil{return nil,err}
    if err=typedIRStockNoopFile("encoding","encoding.go",raw);err!=nil{return nil,err}
    if len(p.StockProfile.packages["encoding"].Imports)!=0{
        return nil,fmt.Errorf("different selected encoding startup dependencies")
    }
    for _,name:=range enc.Scope().Names(){
        if _,ok:=enc.Scope().Lookup(name).(*types.Var);ok{return nil,fmt.Errorf("unexpected selected encoding state")}
    }
    // strings has exactly one static private constant bitmap; its
    // selected source has no explicit executable init. This is a
    // separate startup-only inspection, not the ordinary Index provider
    // and does not remove that provider's multiple-local restriction.
    fs:=token.NewFileSet()
    files,ss,err:=typedIRMathPureSelected(p.StockProfile,"strings",typedIRStringIndexPins(),fs)
    if err!=nil{return nil,err}
    strImports:=[]string{"errors","internal/abi","internal/bytealg","internal/stringslite","io","iter","math/bits","sync","unicode","unicode/utf8","unsafe"}
    if !typedIRStockInventorySameSet(p.StockProfile.packages["strings"].Imports,strImports){
        return nil,fmt.Errorf("different selected strings startup dependencies")
    }
    info:=typedIRMathPureInfo()
    conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(path string)(*types.Package,error){
        if path=="unsafe"{return types.Unsafe,nil}
        return typedIRFlagBoundaryCanonicalStock(p,path)
    })}
    checked,err:=conf.Check("strings",fs,files,info);if err!=nil{return nil,err}
    deps:=[]string{};for _,dep:=range checked.Imports(){deps=append(deps,dep.Path())}
    if !typedIRStockInventorySameSet(deps,strImports)||len(info.InitOrder)!=1{
        return nil,fmt.Errorf("different checked strings static startup census")
    }
    bitmap,_:=checked.Scope().Lookup("asciiSpace").(*types.Var)
    init:=info.InitOrder[0]
    if bitmap==nil||bitmap.Exported()||len(init.Lhs)!=1||init.Lhs[0]!=bitmap||!typedIRMathPureConstantInit(info,init.Rhs){
        return nil,fmt.Errorf("different checked strings private static bitmap")
    }
    arr,ok:=bitmap.Type().Underlying().(*types.Array)
    if !ok||arr.Len()!=256||!types.Identical(arr.Elem(),types.Typ[types.Uint8]){
        return nil,fmt.Errorf("different checked strings bitmap type")
    }
    for _,name:=range checked.Scope().Names(){
        if v,ok:=checked.Scope().Lookup(name).(*types.Var);ok&&v!=bitmap{return nil,fmt.Errorf("unexpected strings startup state")}
    }
    for _,name:=range str.Scope().Names(){
        if v,ok:=str.Scope().Lookup(name).(*types.Var);ok&&v.Exported(){return nil,fmt.Errorf("unexpected exported strings startup state")}
    }

    result:=&typedIRFlagStartupBoundary{p:p,flag:flag,os:osPkg,encoding:enc,strings:str,
        flagInventory:fi,encodingInventory:ei,stringsSelection:ss,order:append([]IRPackageID(nil),p.InitPackages...)}
    entry:=p.Function(p.Entry)
    if entry==nil||entry.Package==0||len(p.InitPackages)!=len(p.Packages)-1{
        return nil,fmt.Errorf("missing complete ordinary flag startup source order")
    }
    result.owner=entry.Package
    positions:=map[IRPackageID]int{}
    for j,id:=range p.InitPackages{
        if id==0||int(id)>=len(p.Packages)||p.Packages[id].ID!=id{
            return nil,fmt.Errorf("different actual flag startup source order")
        }
        if _,ok:=positions[id];ok{return nil,fmt.Errorf("duplicate flag startup source order")}
        positions[id]=j
    }
    if pos,ok:=positions[result.owner];!ok||pos!=len(p.InitPackages)-1{
        return nil,fmt.Errorf("flag startup requires the actual last entry source package")
    }
    roots:=map[string]bool{}
    flagEdges:=0
    for _,id:=range p.InitPackages{
        row:=p.Packages[id]
        src:=row.Source
        if src==nil||src.Type==nil||!src.Type.Complete()||src.Info==nil||
            p.SourcePackage(id)!=src||p.packageIDs[src.Type]!=id{
            return nil,fmt.Errorf("different actual flag startup source owner")
        }
        if id!=result.owner{
            // Initial narrow scheduler scope: no preceding observable
            // local initializers may cross the unmodeled stock rank.
            if len(row.InitOrder)!=0||len(row.InitFuncs)!=0||row.InitFunction!=0||len(src.Info.InitOrder)!=0{
                return nil,fmt.Errorf("flag startup boundary has an earlier live local initializer")
            }
            for _,file:=range src.Files{if file==nil{return nil,fmt.Errorf("missing earlier flag startup source file")};for _,decl:=range file.Decls{
                if fn,ok:=decl.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name.Name=="init"{
                    return nil,fmt.Errorf("flag startup boundary has an earlier explicit local initializer")
                }
            }}
            result.prior=append(result.prior,id)
        }
        direct:=[]string{};seen:=map[string]bool{}
        for _,dep:=range src.Type.Imports(){
            if dep==nil||seen[dep.Path()]{return nil,fmt.Errorf("different actual flag startup source imports")}
            seen[dep.Path()]=true;direct=append(direct,dep.Path())
            if local:=p.packageIDs[dep];local!=0{
                rank,ok:=positions[local];if !ok||rank>=positions[id]{return nil,fmt.Errorf("different actual flag startup local dependency order")}
                continue
            }
            canon,err:=typedIRFlagBoundaryCanonicalStock(p,dep.Path());if err!=nil||canon!=dep{
                return nil,fmt.Errorf("different actual flag startup stock import edge: %s",dep.Path())
            }
            if dep==flag{
                if id!=result.owner{return nil,fmt.Errorf("flag startup owner is not actual entry source")}
                flagEdges++;continue
            }
            roots[dep.Path()]=true
            result.edges=append(result.edges,typedIRFlagBoundaryEdge{src.Type,dep,id})
        }
        if !typedIRStockInventorySameSet(src.Imports,direct){
            return nil,fmt.Errorf("different actual flag startup local source metadata imports")
        }
        for from,to:=range src.ImportMap{if from!=to{return nil,fmt.Errorf("remapped actual flag startup source import")}}
    }
    if flagEdges!=1||!roots["fmt"]||generic==nil&&!roots["os"]||generic!=nil&&roots["os"]&&generic.usage==nil{
        return nil,fmt.Errorf("missing independent existing flag startup baseline source edges")
    }
    for path:=range roots{result.baseline=append(result.baseline,path)}
    sort.Strings(result.baseline)
    base,err:=typedIRFlagBoundaryStockClosure(p,result.baseline);if err!=nil{return nil,err}
    if generic!=nil&&(!base["os"]||generic.os!=osPkg||generic.stock.osArgs!=typedIRProcessArgsVariable(osPkg)){return nil,fmt.Errorf("different actual generic flag transitive os startup baseline")}
    delta,err:=typedIRFlagBoundaryStockClosure(p,[]string{"flag"});if err!=nil{return nil,err}
    for path:=range delta{if !base[path]{result.delta=append(result.delta,path)}}
    sort.Strings(result.delta)
    if !reflect.DeepEqual(result.delta,[]string{"encoding","flag","strings"}){
        return nil,fmt.Errorf("different actual additional flag startup dependency closure")
    }
    result.baseline=nil;for path:=range base{result.baseline=append(result.baseline,path)}
    sort.Strings(result.baseline)
    paths:=[]string{}
    for path,m:=range p.StockProfile.packages{
        if !m.Standard||!m.Goroot||m.ImportPath!=path||!p.StockPaths[path]||
            !base[path]&&!delta[path]{return nil,fmt.Errorf("unaccounted actual flag startup stock package: %s",path)}
        paths=append(paths,path)
    }
    for path,selected:=range p.StockPaths{
        if selected{if _,ok:=p.StockProfile.packages[path];!ok{return nil,fmt.Errorf("missing selected flag startup stock metadata")}}
    }
    sort.Strings(paths)
    for _,path:=range paths{
        raw,err:=json.Marshal(struct{Meta GoPackage;Compiled []string}{p.StockProfile.packages[path],p.StockProfile.compiledGoFiles[path]})
        if err!=nil{return nil,err}
        result.rows=append(result.rows,typedIRFlagBoundaryStockRow{path,externalSHA(raw)})
    }
    return result,nil
}

// Combine only after the separate actual checked flag/Args source and
// physical-call nomination. Do not make a second canonical importer.
func prepareTypedIRFlagStartupBoundary(plan *typedIRFlagBoolSourcePlan)(*typedIRFlagStartupBoundary,error){
    if plan==nil{return nil,fmt.Errorf("missing actual flag startup nomination")}
    if err:=plan.revalidate();err!=nil{return nil,err}
    r,err:=typedIRFlagStartupBoundarySource(plan.p,plan.canonical)
    if err!=nil{return nil,err}
    if r.os!=plan.os||r.owner!=plan.entry.Package||!r.flagInventory.same(plan.stock.inventory)||
        plan.stock.osArgs!=typedIRProcessArgsVariable(r.os){
        return nil,fmt.Errorf("different exact flag startup source/IR nomination")
    }
    r.b=plan.b;r.nomination=plan
    return r,nil
}

// Rejoin actual independently prepared previous/import owners. Source
// receipt construction never records a stock effect. Registration must
// preserve the actual iter predecessor (fmt -> slices -> iter), and
// final consumption must name the same single new flag action.
func(r *typedIRFlagStartupBoundary) rejoinExistingOwners(s *preparedTypedIRStock)error{
    return r.rejoinOwners(s,nil)
}

func(r *typedIRFlagStartupBoundary) revalidateExistingOwners(s *preparedTypedIRStock,expected typedIRStockStartupAction)error{
    if expected==nil{return fmt.Errorf("missing actual final flag startup action")}
    return r.rejoinOwners(s,expected)
}

func(r *typedIRFlagStartupBoundary) rejoinOwners(s *preparedTypedIRStock,expected typedIRStockStartupAction)error{
    if r==nil||r.nomination==nil||s==nil||s.program!=r.p||!s.matches(r.p,s.owner)||s.bindings!=r.b||
        s.processExit==nil||s.processExit.os!=r.os||s.processExit.console!=r.nomination.console||s.processExit.args==nil||
        s.processExit.args.transaction!=s||s.processExit.args.variable!=typedIRProcessArgsVariable(r.os)||
        s.processExit.args.variable!=r.nomination.stock.osArgs||s.processExit.args.classes==""||s.processExit.args.proof==""{
        return fmt.Errorf("missing actual shared process Args flag startup transaction")
    }
    // The actual fmt baseline already has an owned iter allocation.
    // Do not bypass or recreate it, and do not admit any additional
    // startup action. This scope is a sequential command, not archive
    // rank projection.
    prior:=s.iterStartup
    actions:=s.initializationActions()
    if prior==nil||prior.stock!=s||s.flagBool==nil||s.flagBool.plan!=r.nomination||s.flagBool.boundary!=r||
        s.processExit.args.flagObserver!=s.flagBool{
        return fmt.Errorf("missing independently owned iter/flag startup action transaction")
    }
    if expected==nil{
        if len(actions)!=1||actions[0]!=prior||s.flagBool.ready{
            return fmt.Errorf("different flag startup pre-registration actions")
        }
    }else{
        if expected!=s.flagBool||!s.flagBool.ready||len(actions)!=2||actions[0]!=prior||actions[1]!=expected||
            r.priorIter!=prior{
            return fmt.Errorf("different final ordered iter/flag startup actions")
        }
    }
    iter,err:=prior.startupOwner(r.p,s.owner);if err!=nil{return err}
    actual,err:=typedIRFlagBoundaryCanonicalStock(r.p,"iter");if err!=nil||actual!=iter{
        return fmt.Errorf("different actual canonical iter startup package")
    }
    if !typedIRProcessExitContainsOnce(s.profile.packages["fmt"].Imports,"slices")||
        !typedIRProcessExitContainsOnce(s.profile.packages["slices"].Imports,"iter")||
        !typedIRProcessExitContainsOnce(s.profile.packages["flag"].Imports,"slices"){
        return fmt.Errorf("different exact flag and fmt iter predecessor edges")
    }
    if err:=prior.revalidate();err!=nil{return err}
    due,err:=typedIRIterDuePackages(r.p);if err!=nil{return err}
    if len(due)==0||!reflect.DeepEqual(due,prior.due)||!prior.dueFor(r.owner){
        return fmt.Errorf("different actual iter-before-flag due package order")
    }
    // Each earlier local package was proved to have no initializer;
    // the first actual due package is therefore before (or exactly at)
    // the entry boundary. If equal, registry order executes iter first.
    first:=-1
    for j,id:=range r.order{
        if prior.dueFor(id)&&first<0{first=j}
    }
    if first<0||r.order[len(r.order)-1]!=r.owner{
        return fmt.Errorf("missing actual earlier or same-boundary iter startup")
    }
    for _,id:=range r.order{
        if expected!=nil&&expected.dueFor(id)!=(id==r.owner){
            return fmt.Errorf("different exact flag startup entry boundary")
        }
    }
    if expected!=nil&&!reflect.DeepEqual(r.priorIterDue,due){
        return fmt.Errorf("different retained iter startup due order")
    }
    now,err:=prepareTypedIRFlagStartupBoundary(r.nomination);if err!=nil{return err}
    if r.nomination!=now.nomination||r.b!=now.b||r.flag!=now.flag||r.os!=now.os||r.encoding!=now.encoding||r.strings!=now.strings||
        r.owner!=now.owner||!reflect.DeepEqual(r.order,now.order)||!reflect.DeepEqual(r.prior,now.prior)||
        !reflect.DeepEqual(r.baseline,now.baseline)||!reflect.DeepEqual(r.delta,now.delta)||
        !reflect.DeepEqual(r.edges,now.edges)||!reflect.DeepEqual(r.rows,now.rows)||
        !r.flagInventory.same(now.flagInventory)||!r.encodingInventory.same(now.encodingInventory)||
        r.stringsSelection!=now.stringsSelection{
        return fmt.Errorf("different actual flag startup source/dependency boundary")
    }
    var redundant *typedIRFlagRedundantStrconv
    var dormantFmt *typedIRFlagDormantFmtReceipt
    for _,edge:=range r.edges{
        // A single missing ordinary strconv operation edge can instead
        // retain a separately proved relative startup-only receipt. Its
        // own physical stock use remains absent. Never recurse through
        // the relative emitter predicate to prove this very edge.
        if edge.dep.Path()=="strconv"&&!s.owner.standardUses[edge.source][edge.dep]{
            if redundant==nil&&dormantFmt==nil{
                candidate,proofErr:=prepareTypedIRFlagRedundantStrconv(r,s,edge)
                if proofErr==nil&&candidate!=nil{redundant=candidate;continue}
            }
            return fmt.Errorf("missing independently admitted flag startup baseline edge: %s -> %s",edge.source.Path(),edge.dep.Path())
        }
        // fmt is a nonredundant original dependency. Retain the
        // earlier source edge and complete startup graph, and consume
        // independently proved dormant-source absence and existing
        // actual active formatter/effect ownership only in this scope.
        if edge.dep.Path()=="fmt"&&!s.owner.standardUses[edge.source][edge.dep]{
            if redundant==nil&&dormantFmt==nil{
                source,sourceErr:=prepareTypedIRFlagDormantFmtSource(r,edge)
                if sourceErr==nil&&source!=nil{
                    effects,effectErr:=prepareTypedIRFlagDormantFmtEffects(r,s,edge)
                    if effectErr==nil&&effects!=nil{
                        dormantFmt=&typedIRFlagDormantFmtReceipt{source:source,effects:effects}
                        continue
                    }
                }
            }
            return fmt.Errorf("missing independently admitted flag startup baseline edge: %s -> %s",edge.source.Path(),edge.dep.Path())
        }
        if !s.owner.ownsStandardImport(edge.source,edge.dep){
            return fmt.Errorf("missing independently admitted flag startup baseline edge: %s -> %s",edge.source.Path(),edge.dep.Path())
        }
    }
    if expected!=nil||r.priorIter!=nil{
        if !r.redundant.same(redundant){return fmt.Errorf("different final flag relative strconv startup receipt")}
        if !r.dormantFmt.same(dormantFmt){return fmt.Errorf("different final flag dormant fmt startup receipt")}
    }
    if expected==nil{r.redundant=redundant;r.dormantFmt=dormantFmt}
    if expected==nil{
        if r.priorIter!=nil&&(r.priorIter!=prior||!reflect.DeepEqual(r.priorIterDue,due)){
            return fmt.Errorf("different repeated flag startup pre-registration predecessor")
        }
        r.priorIter=prior
        r.priorIterDue=append([]IRPackageID(nil),due...)
    }
    return nil
}

func prepareTypedIRFlagGenericStartupBoundary(g *flagCommandSourcePlan)(*typedIRFlagStartupBoundary,error){
    if g==nil{return nil,fmt.Errorf("missing actual generic flag startup nomination")}
    if err:=g.revalidate();err!=nil{return nil,err}
    r,err:=typedIRFlagStartupBoundarySourceMode(g.p,g.canonical,g)
    if err!=nil{return nil,err}
    if r.os!=g.os||g.entry==nil||r.owner!=g.entry.Package||!r.flagInventory.same(g.stock.inventory)||
        g.stock.osArgs!=typedIRProcessArgsVariable(r.os){
        return nil,fmt.Errorf("different exact generic flag startup source/IR nomination")
    }
    r.b=g.b;r.generic=g
    return r,nil
}

// One existing ordered startup registry, with exact private backing
// rather than an invented direct caller os.Args/Exit operation.
func(r *typedIRFlagStartupBoundary) rejoinGenericOwners(s *preparedTypedIRStock,final bool)error{
    if r==nil||r.nomination!=nil||r.generic==nil||s==nil||s.program!=r.p||!s.matches(r.p,s.owner)||s.bindings!=r.b||
        s.flagBool==nil||s.flagBool.plan!=nil||s.flagBool.generic!=r.generic||s.flagBool.boundary!=r||
        s.processExit==nil||s.processExit.internalFlag!=r.generic||s.processExit.exit!=typedIRFlagLogPairedExit(s,r.generic)||s.processExit.os!=r.os||
        s.processExit.console!=r.generic.console||s.processExit.args==nil||s.processExit.args.flagObserver!=s.flagBool||
        s.processExit.args.internalFlag!=r.generic||s.processExit.args.transaction!=s||s.processExit.args.variable!=r.generic.stock.osArgs||
        s.processExit.args.classes==""||s.processExit.args.proof==""{
        return fmt.Errorf("missing actual exact shared private flag process Args startup transaction")
    }
    role,err:=typedIRFlagGenericDirectStreamRole(s,r.generic);if err!=nil{return err};if role!=s.processExit.streams{return fmt.Errorf("different final generic flag stream role")}
    prior:=s.iterStartup;actions:=s.initializationActions()
    if prior==nil||prior.stock!=s{return fmt.Errorf("missing actual existing iter predecessor")}
    if !final{
        if s.flagBool.ready||len(actions)!=1||actions[0]!=prior{return fmt.Errorf("different actual generic flag pre-registration startup actions")}
    }else{
        paired:=typedIRFlagLogPairedExit(s,r.generic)
        if !s.flagBool.ready||r.priorIter!=prior||(!paired&&(len(actions)!=2||actions[0]!=prior||actions[1]!=s.flagBool))||paired&&!typedIRFlagLogPairedActions(s){
            return fmt.Errorf("different actual final generic iter/flag startup actions")
        }
    }
    iter,err:=prior.startupOwner(r.p,s.owner);if err!=nil{return err}
    actual,err:=typedIRFlagBoundaryCanonicalStock(r.p,"iter");if err!=nil||actual!=iter{return fmt.Errorf("different actual generic flag iter package")}
    if !typedIRProcessExitContainsOnce(s.profile.packages["fmt"].Imports,"slices")||
        !typedIRProcessExitContainsOnce(s.profile.packages["os"].Imports,"slices")||
        !typedIRProcessExitContainsOnce(s.profile.packages["slices"].Imports,"iter")||
        !typedIRProcessExitContainsOnce(s.profile.packages["flag"].Imports,"os")||
        !typedIRProcessExitContainsOnce(s.profile.packages["flag"].Imports,"slices"){
        return fmt.Errorf("different exact generic flag/os/actual fmt iterator predecessor edges")
    }
    if err:=prior.revalidate();err!=nil{return err}
    due,err:=typedIRIterDuePackages(r.p);if err!=nil||len(due)==0||!reflect.DeepEqual(due,prior.due)||!prior.dueFor(r.owner){return fmt.Errorf("different actual generic iter-before-flag due package order")}
    first:=-1
    for j,id:=range r.order{
        if prior.dueFor(id)&&first<0{first=j}
        if final&&s.flagBool.dueFor(id)!=(id==r.owner){return fmt.Errorf("different exact final generic flag startup boundary")}
    }
    if first<0||len(r.order)==0||r.order[len(r.order)-1]!=r.owner{return fmt.Errorf("missing actual earlier or same-boundary generic flag iter startup")}
    now,err:=prepareTypedIRFlagGenericStartupBoundary(r.generic);if err!=nil{return err}
    if now.generic!=r.generic||r.b!=now.b||r.flag!=now.flag||r.os!=now.os||r.encoding!=now.encoding||r.strings!=now.strings||
        r.owner!=now.owner||!reflect.DeepEqual(r.order,now.order)||!reflect.DeepEqual(r.prior,now.prior)||!reflect.DeepEqual(r.baseline,now.baseline)||
        !reflect.DeepEqual(r.delta,now.delta)||!reflect.DeepEqual(r.edges,now.edges)||!reflect.DeepEqual(r.rows,now.rows)||
        !r.flagInventory.same(now.flagInventory)||!r.encodingInventory.same(now.encodingInventory)||r.stringsSelection!=now.stringsSelection{
        return fmt.Errorf("different actual generic flag startup source/dependency receipt")
    }
    // The first generic scope requires actual independently owned
    // direct formatter baseline, not the legacy relative/dormant path.
    // No extra source import acquires startup permission from this role.
    if r.redundant!=nil||r.dormantFmt!=nil{return fmt.Errorf("unexpected legacy relative flag startup receipt")}
    for _,edge:=range r.edges{
        if !s.owner.ownsStandardImport(edge.source,edge.dep){
            paired,e:=typedIRFlagLogPairedNomination(s,r.generic)
            if final||e!=nil||paired==nil||edge.source!=paired.source.Type||edge.dep!=paired.log||edge.id!=paired.entry.Package||s.owner.ordinaryLog.actionOrder.nomination!=paired{return fmt.Errorf("missing independently admitted generic flag startup baseline edge: %s -> %s",edge.source.Path(),edge.dep.Path())}
        }
    }
    if final||r.priorIter!=nil{
        if r.priorIter!=prior||!reflect.DeepEqual(r.priorIterDue,due){return fmt.Errorf("different actual retained generic flag iter predecessor")}
    }else{r.priorIter=prior;r.priorIterDue=append([]IRPackageID(nil),due...)}
    return nil
}
