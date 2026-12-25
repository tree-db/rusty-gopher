package compiler

// A final source-disposition receipt for the explicitly opted-in
// mixed-source manual command. The original complete Go source has
// already been checked, all normal roots expanded and dynamic methods
// bound, and every selected manual site verified. This code NEVER
// suppresses a source root, changes a checked AST/InitOrder, lowers
// unsafe operations, or uses a manual/omitted source body as an
// import grant for any other package.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
    "sort"
    "strconv"
    "strings"
)

// A receipt request for an original non-reached local declaration.
// ReceiverType locates a checked local nominal TypeName, not an
// asserted signature. The actual receiver and Func.Origin must agree.
type typedIRManualOmissionEntry struct {
    Package string `json:"package"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Function string `json:"function"`
    ReceiverType string `json:"receiver_type"`
    Pointer bool `json:"pointer"`
}

type typedIRManualUnsafeOmission struct {
    entry typedIRManualOmissionEntry
    pkg *Package
    file IRFileID
    decl *ast.FuncDecl
    origin *types.Func
    receiver *types.TypeName
}

type typedIRManualUnsafeRegion struct {
    file IRFileID
    body *ast.BlockStmt
    role string
    owner IRSpan
    function IRSymbolID
    instance IRInstanceID
    manualID int
    omission *typedIRManualUnsafeOmission
}

type typedIRManualUnsafeUse struct {
    Package string `json:"package"`
    File string `json:"file"`
    GoSHA256 string `json:"go_sha256"`
    Span IRSpan `json:"span"`
    Member string `json:"member"` // actual checker object; qualifier recorded separately
    Role string `json:"role"`
    Owner IRSpan `json:"owner"`
    Function IRSymbolID `json:"function_symbol,omitempty"`
    Instance IRInstanceID `json:"instance,omitempty"`
    ManualID int `json:"manual_id,omitempty"`
    Omission int `json:"omission,omitempty"`
}

type typedIRManualUnsafeOmissionRow struct {
    Entry typedIRManualOmissionEntry `json:"entry"`
    Declaration IRSpan `json:"declaration"`
    Role string `json:"role"`
}

type typedIRManualUnsafeRegionProof struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    graph *typedIRInstanceGraph
    planner *typedIRInterfacePlanner
    plan *typedIRManualPlan
    manifestDigest string
    entries []typedIRManualOmissionEntry
    omitted []*typedIRManualUnsafeOmission
    uses []typedIRManualUnsafeUse
    owned map[*types.Package]bool
    instances,closures,functions int
    instanceRows []*typedIRInstance
    closureRows []*typedIRClosure
    functionRows []*IRFunction
    methodRows map[*types.Selection]IRSymbolID
}

func typedIRManualUnsafeOmissionSource(p *IRProgram,g *typedIRInstanceGraph,
    e typedIRManualOmissionEntry)(*typedIRManualUnsafeOmission,error){
    fail:=func()(*typedIRManualUnsafeOmission,error){
        return nil,fmt.Errorf("unproved explicit omitted local declaration: %s.%s",e.Package,e.Function)
    }
    if p==nil||g==nil||p.manualPlan==nil||g.manualPlan!=p.manualPlan||
        e.Package==""||!typedIRManualRelative(e.GoFile,".go")||strings.HasSuffix(e.GoFile,"_test.go")||
        !typedIRManualCanonicalDigest(e.GoSHA256)||!token.IsIdentifier(e.Function)||
        e.Function=="_"||e.Function=="init"||e.Function=="main"||
        e.ReceiverType==""&&e.Pointer||
        e.ReceiverType!=""&&(!token.IsIdentifier(e.ReceiverType)||e.ReceiverType=="_"){return fail()}
    var fid IRFileID
    for j:=1;j<len(p.Files);j++{
        f:=p.Files[j]
        if f.Path!=e.GoFile{continue}
        if fid!=0||f.ID!=IRFileID(j)||f.AST==nil||f.Source==nil||
            typedIRManualDigest(f.Source)!=e.GoSHA256{return fail()}
        fid=f.ID
    }
    if fid==0{return fail()}
    f:=p.Files[fid]
    pkg:=p.SourcePackage(f.Package)
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Type.Path()!=e.Package||
        p.packageIDs[pkg.Type]!=f.Package||g.packages[pkg.Type]!=pkg||p.fileIDs[f.AST]!=fid{return fail()}
    out:=&typedIRManualUnsafeOmission{entry:e,pkg:pkg,file:fid}
    var effective types.Type
    if e.ReceiverType!=""{
        obj,_:=pkg.Type.Scope().Lookup(e.ReceiverType).(*types.TypeName)
        if obj==nil||obj.IsAlias()||obj.Pkg()!=pkg.Type||obj.Parent()!=pkg.Type.Scope(){return fail()}
        named,ok:=obj.Type().(*types.Named)
        if !ok||named.Obj()!=obj||typedIRParamLen(named.TypeParams())!=0{return fail()}
        out.receiver=obj;effective=named
        if e.Pointer{effective=types.NewPointer(named)}
    }
    for _,node:=range f.AST.Decls{
        d,ok:=node.(*ast.FuncDecl)
        if !ok||d.Name==nil||d.Name.Name!=e.Function||d.Body==nil{continue}
        fn,_:=pkg.Info.Defs[d.Name].(*types.Func)
        if fn==nil||fn.Pkg()!=pkg.Type||fn.Origin()!=fn{return fail()}
        sig,_:=fn.Type().(*types.Signature)
        if sig==nil{return fail()}
        if effective==nil{
            if d.Recv!=nil||sig.Recv()!=nil{continue}
            if fn.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(e.Function)!=fn{return fail()}
        }else{
            if d.Recv==nil||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),effective){continue}
            selection:=types.NewMethodSet(effective).Lookup(pkg.Type,e.Function)
            if selection==nil||len(selection.Index())!=1||selection.Obj()!=fn{return fail()}
        }
        if out.origin!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
            !typedIRManualUnsafeFreeType(sig,map[types.Type]bool{})||
            effective!=nil&&!typedIRManualUnsafeFreeType(effective,map[types.Type]bool{}){return fail()}
        row,ok:=g.decls[fn]
        if !ok||row.p!=pkg||row.decl!=d||p.manualPlan.declaration(fn)!=nil||
            p.SpanNode(d).File!=fid||p.SpanNode(d.Body).File!=fid{return fail()}
        out.origin,out.decl=fn,d
    }
    if out.origin==nil{return fail()}
    return out,nil
}

func typedIRManualUnsafeFunc(o types.Object)*types.Func{
    fn,_:=o.(*types.Func)
    if fn==nil{return nil}
    return fn.Origin()
}

func typedIRManualUnsafeOmissionUnreached(p *IRProgram,b *typedIRInstanceBindings,
    q *typedIRInterfacePlanner,d *typedIRManualUnsafeOmission)bool{
    g:=b.Graph
    if d==nil||d.origin==nil||d.decl==nil||len(g.byOrigin[d.origin])!=0||
        p.symbolIDs[d.origin]!=0{return false}
    // Exact original AST ancestry, not textual call or name search.
    nodes:=map[ast.Node]bool{}
    ast.Inspect(d.decl,func(n ast.Node)bool{if n!=nil{nodes[n]=true};return true})
    for _,inst:=range g.instances{
        if inst==nil||inst.Origin==d.origin||inst.Decl==d.decl{return false}
    }
    for _,c:=range g.closures{
        if c==nil||c.Literal!=nil&&nodes[c.Literal]||c.Range!=nil&&nodes[c.Range]||
            c.LexicalOwner!=nil&&nodes[c.LexicalOwner]{return false}
    }
    for _,refs:=range g.refs{for _,ref:=range refs{
        if typedIRManualUnsafeFunc(ref.Origin)==d.origin||
            ref.Selection!=nil&&typedIRManualUnsafeFunc(ref.Selection.Obj())==d.origin{return false}
    }}
    // The concrete symbol table is rebuilt from the reached graph.
    // This also refuses an unexpected symbolic reference without an
    // expanded body instead of assuming it is harmless.
    for _,sym:=range p.Symbols[1:]{if typedIRManualUnsafeFunc(sym.Object)==d.origin{return false}}
    for _,f:=range p.Functions{if f==nil||f.Decl==d.decl||f.Body!=nil&&nodes[f.Body]{return false}}
    for sel,sym:=range q.methodSymbols{
        if sel==nil||sym==0||int(sym)>=len(p.Symbols)||
            typedIRManualUnsafeFunc(sel.Obj())==d.origin||
            typedIRManualUnsafeFunc(p.Symbols[sym].Object)==d.origin{return false}
    }
    return true
}

// Never infer a raw-pointer-free interface or record merely from its
// top-level representation. Recursive ordinary shapes are finite in
// the actual type graph. Generic constraint/template types are not
// an additional admissible emitted storage boundary.
func typedIRManualUnsafeFreeType(t types.Type,seen map[types.Type]bool)bool{
    return typedIRManualUnsafeFreeActiveType(t,seen,nil)
}

// An independently completed explicit opaque resource use proof may
// terminate only the exact ordinary pointer-to-that-canonical-referent.
// The original source type remains checked; its private layout is not
// generated. The ordinary source/signature fence above passes nil.
func typedIRManualUnsafeFreeActiveType(t types.Type,seen map[types.Type]bool,opaque *types.Named)bool{
    if opaque==nil{return typedIRManualUnsafeFreeActiveTypeWithOpaqueTerminals(t,seen,nil)}
    return typedIRManualUnsafeFreeActiveTypeWithOpaqueTerminals(t,seen,map[*types.Named]bool{opaque:true})
}

func typedIRManualUnsafeFreeActiveTypeWithOpaqueTerminals(t types.Type,seen map[types.Type]bool,opaque map[*types.Named]bool)bool{
    if t==nil{return false}
    t=types.Unalias(t)
    if seen[t]{return true};seen[t]=true
    one:=func(x types.Type)bool{return typedIRManualUnsafeFreeActiveTypeWithOpaqueTerminals(x,seen,opaque)}
    switch x:=t.(type){
    case *types.Basic:return x.Kind()!=types.UnsafePointer
    case *types.Named:
        args:=x.TypeArgs()
        count:=0;if args!=nil{count=args.Len()}
        if count!=typedIRParamLen(x.TypeParams()){return false}
        for j:=0;j<count;j++{if !one(args.At(j)){return false}}
        return one(x.Underlying())
    case *types.Pointer:
        if named,ok:=types.Unalias(x.Elem()).(*types.Named);ok&&opaque[named]{return true}
        return one(x.Elem())
    case *types.Array:return one(x.Elem())
    case *types.Slice:return one(x.Elem())
    case *types.Map:return one(x.Key())&&one(x.Elem())
    case *types.Chan:return one(x.Elem())
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{if !one(x.Field(j).Type()){return false}}
    case *types.Tuple:
        for j:=0;j<x.Len();j++{if !one(x.At(j).Type()){return false}}
    case *types.Signature:
        // Canonical Go callable types may retain receiver metadata;
        // the actual emitted receiver slot is checked separately.
        if typedIRParamLen(x.TypeParams())!=0||x.Params()!=nil&&!one(x.Params())||
            x.Results()!=nil&&!one(x.Results()){return false}
    case *types.Interface:
        for j:=0;j<x.NumMethods();j++{if !one(x.Method(j).Type()){return false}}
        for j:=0;j<x.NumEmbeddeds();j++{if !one(x.EmbeddedType(j)){return false}}
    default:return false
    }
    return true
}

func typedIRManualUnsafeObject(obj types.Object)bool{
    if obj==nil{return false}
    if obj.Pkg()==types.Unsafe{return true}
    if pn,ok:=obj.(*types.PkgName);ok&&pn.Imported()==types.Unsafe{return true}
    // The pseudo-package's builtins may not have an ordinary Pkg.
    return types.Unsafe.Scope().Lookup(obj.Name())==obj
}

// The explicitly selected v5 local resource is a second, independent
// terminal. The operation transaction must already have completed its
// actual local/dual use and private-layout no-observer proofs. Recheck
// those same proof objects, never admit an unsafe nominal by source name,
// underlying shape, package membership, or a candidate layout receipt.
func typedIRManualUnsafeCapsuleLocalOpaqueTerminal(p *IRProgram,q *typedIRInterfacePlanner,outer *types.Named)(*types.Named,error){
    fail:=func()(*types.Named,error){return nil,fmt.Errorf("missing actual completed second opaque resource terminal for active raw Go unsafe fence")}
    if p==nil{return fail()}
    input:=p.dependencyCapsuleInput
    selected:=input!=nil&&input.plan!=nil&&input.plan.localV5()
    local,source:=p.manualLocalResourcePlan,p.manualLocalResourceSource
    if !selected{
        if local!=nil||source!=nil{return fail()}
        return nil,nil
    }
    if q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p||q.inventoryPending||
        p.manualOrdinaryResources!=nil||outer==nil||p.manualResourcePlan==nil||
        p.manualResourcePlan.source==nil||p.manualResourcePlan.source.named!=outer||
        p.manualResourcePlan.use==nil||local==nil||source==nil||source.named==nil||
        source.named==outer||types.Identical(source.named,outer)||local.ordinary!=nil||
        local.program!=p||local.input!=input||local.local==nil||local.local!=p.localSourceDisposition||
        local.source!=source||source.disposition!=local.local||!source.matchesProgram(p){return fail()}
    b:=q.familyBindings
    prepared:=p.dependencyCapsuleProgram
    if prepared==nil||prepared.program!=p||prepared.input!=input||prepared.bindings!=b||
        prepared.planner!=q||prepared.resource!=p.manualResourcePlan{return fail()}
    use,dual,owned:=local.use,local.dual,source.capsuleOwnedTypes
    if use==nil||use.program!=p||use.bindings!=b||use.planner!=q||use.source!=source||
        dual==nil||dual.program!=p||dual.bindings!=b||dual.planner!=q||
        dual.outer!=p.manualResourcePlan.use||dual.local!=use||owned==nil||owned.source!=source||
        owned.verifiedProgram!=p||owned.verifiedBindings!=b||owned.verifiedPlanner!=q||
        owned.verifiedUse!=use||owned.verifiedDual!=dual||
        use.namedType==0||int(use.namedType)>=len(p.Types)||
        use.pointerType==0||int(use.pointerType)>=len(p.Types){return fail()}
    named,pointer:=p.Types[use.namedType],p.Types[use.pointerType]
    if named.ID!=use.namedType||named.Go!=source.named||named.Kind!=IRTypeNamed||named.Underlying!=0||
        pointer.ID!=use.pointerType||pointer.Kind!=IRTypePointer||pointer.Elem!=use.namedType||
        pointer.Go==nil||!types.Identical(pointer.Go,types.NewPointer(source.named)){return fail()}
    if err:=local.revalidateInputs();err!=nil{return nil,err}
    // This rechecks the complete actual same dual lifetime/use,
    // original checked source and independent private TypeSpec/graph/
    // observer closure. The local use proof also revalidates the exact
    // layout-empty nominal IR row, pointer identity and interface fence.
    if err:=owned.verifyProgram(p,b,q,use,dual);err!=nil{return nil,err}
    return source.named,nil
}

func typedIRManualUnsafeActiveIR(p *IRProgram,q *typedIRInterfacePlanner)error{
    var opaque *types.Named
    if p!=nil&&p.manualResourcePlan!=nil{
        resource:=p.manualResourcePlan
        use:=resource.use
        if q==nil||resource.program!=p||resource.input!=p.dependencyCapsuleInput||
            resource.local==nil||resource.local!=p.localSourceDisposition||
            resource.source==nil||resource.source.named==nil||use==nil||use.views==nil||
            use.program!=p||use.bindings!=q.familyBindings||use.source!=resource.source||
            use.namedType==0||int(use.namedType)>=len(p.Types)||p.Types[use.namedType].Go!=resource.source.named||
            use.pointerType==0||int(use.pointerType)>=len(p.Types)||
            p.Types[use.pointerType].Kind!=IRTypePointer||p.Types[use.pointerType].Elem!=use.namedType{
            return fmt.Errorf("missing actual opaque resource terminal for active raw Go unsafe fence")
        }
        if err:=use.revalidate();err!=nil{return err}
        if err:=use.interfaceScope(q);err!=nil{return err}
        opaque=resource.source.named
    }
    local,err:=typedIRManualUnsafeCapsuleLocalOpaqueTerminal(p,q,opaque)
    if err!=nil{return err}
    var terminals map[*types.Named]bool
    if opaque!=nil{terminals=map[*types.Named]bool{opaque:true}}
    if local!=nil{terminals[local]=true}
    seen:=map[types.Type]bool{}
    ids:=map[IRTypeID]bool{}
    var typeID func(IRTypeID)bool
    typeID=func(id IRTypeID)bool{
        if id==0{return true} // absent metadata, checked by common verifier
        if ids[id]{return true}
        if int(id)>=len(p.Types)||p.Types[id].ID!=id{return false}
        row:=p.Types[id];ids[id]=true
        if row.Kind==IRTypeRangeState{return typeID(row.RangeSource)&&typeID(row.RangeKey)&&typeID(row.RangeValue)}
        return typedIRManualUnsafeFreeActiveTypeWithOpaqueTerminals(row.Go,seen,terminals)
    }
    for _,sym:=range p.Symbols[1:]{
        if typedIRManualUnsafeObject(sym.Object)||!typeID(sym.Type){return irUnsupported(sym.Span,"active raw Go unsafe symbol/type cannot cross manual source disposition")}
    }
    for _,f:=range p.Functions{
        if f==nil||len(f.Values)==0||len(f.Places)==0||!typeID(f.Signature){
            return fmt.Errorf("missing actual or active raw Go unsafe callable type")
        }
        for _,v:=range f.Values[1:]{if !typeID(v.Type){return irUnsupported(v.Span,"active raw Go unsafe value type")}}
        for _,v:=range f.Places[1:]{if !typeID(v.Type){return irUnsupported(v.Span,"active raw Go unsafe place type")}}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if !typeID(i.Type)||!typeID(i.DeclaringReceiver){return irUnsupported(i.Span,"active raw Go unsafe operation type")}
        }}
    }
    for _,d:=range q.dynamic{if d==nil||!typeID(d.ID){return fmt.Errorf("active raw Go unsafe dynamic type")}}
    for _,m:=range q.methods{if !typeID(m.SignatureID){return fmt.Errorf("active raw Go unsafe interface method signature")}}
    return nil
}

// This is a verification of completed ordinary graph/root expansion,
// never a reason to skip a prospective unsupported instance. The
// common coordinator installs this receipt only after final binding.
func typedIRManualUnsafeFinalGraph(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)error{
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||q==nil||q.program!=p||
        q.familyBindings!=b||q.methodSymbols==nil||q.stock==nil||!q.stock.matches(p,q)||
        p.manualPlan==nil||b.Graph.manualPlan!=p.manualPlan||p.manualPlan.program!=p||
        p.Entry==0||len(p.TestRoots)!=0||len(p.Packages)<2||len(p.Symbols)<2||
        len(p.Types)<2||len(p.Files)<2{return fmt.Errorf("missing final actual manual unsafe source graph")}
    g:=b.Graph
    if g.expanded!=len(g.instances){return fmt.Errorf("incomplete actual manual unsafe source graph")}
    for j,x:=range g.instances{
        if x==nil||x.ID!=IRInstanceID(j+1){return fmt.Errorf("different actual instance graph census")}
        if x.External{continue}
        fn:=p.Function(b.functions[x.ID])
        if fn==nil||fn.Instance!=x.ID||fn.Closure!=0||fn.Entry==0||fn.Decl!=x.Decl||len(fn.Blocks)<2{
            return fmt.Errorf("incomplete reached manual source body graph")
        }
    }
    for j,c:=range g.closures{
        if c==nil||c.ID!=IRClosureID(j+1){return fmt.Errorf("different actual closure graph census")}
        fn:=p.Function(b.closures[c.ID])
        if fn==nil||fn.Closure!=c.ID||fn.Instance!=c.Instance||fn.Entry==0||len(fn.Blocks)<2{
            return fmt.Errorf("incomplete reached manual source closure graph")
        }
    }
    roots,err:=q.dynamicMethodRoots();if err!=nil{return err}
    boundRoots:=map[IRSymbolID]bool{}
    for sel,sym:=range q.methodSymbols{
        if sel==nil||sym==0||int(sym)>=len(p.Symbols)||p.Function(sym)==nil||
            typedIRManualUnsafeFunc(sel.Obj())!=typedIRManualUnsafeFunc(p.Symbols[sym].Object){
            return fmt.Errorf("unbound final dynamic method body")
        }
        boundRoots[sym]=true
    }
    for _,r:=range roots{
        id,ok:=g.concreteOrigin(r.Func,r.TypeArgs)
        sym:=b.functions[id]
        if !ok||p.Function(sym)==nil||!boundRoots[sym]{return fmt.Errorf("unexpanded or unbound final dynamic method root")}
    }
    if err:=verifyTypedIRManualProgram(p);err!=nil{return err}
    for _,bound:=range p.manualBodies{if bound==nil||bound.bindings!=b{return fmt.Errorf("different manual unsafe body binding graph")}}
    for _,bound:=range p.manualInitializers{if bound==nil||bound.bindings!=b{return fmt.Errorf("different manual unsafe initializer graph")}}
    return typedIRManualUnsafeActiveIR(p,q)
}

func typedIRManualUnsafeTarget(p *IRProgram,source *types.Package)bool{
    if p==nil||source==nil||p.GoSizes==nil||p.StockProfile==nil||
        p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||p.StockProfile.GoVersion!="go1.26.3"||p.IntBits!=64||
        p.packageIDs[source]==0||p.packageIDs[types.Unsafe]!=0||!p.StockPaths["unsafe"]||
        p.GoSizes.Sizeof(types.Typ[types.Int])*8!=int64(p.IntBits)||
        p.GoSizes.Sizeof(types.Typ[types.Uintptr])*8!=int64(p.IntBits){return false}
    meta,ok:=p.StockProfile.packages["unsafe"]
    return ok&&meta.Standard&&meta.Goroot&&meta.ImportPath=="unsafe"&&meta.ForTest==""
}

// Use exactly the existing layout-call authority, even inside
// excluded source. Manual/omitted regions take disposition priority
// because their original source expressions do not execute.
func typedIRManualUnsafeLayoutIDs(pkg *Package,file *ast.File)map[*ast.Ident]*ast.CallExpr{
    out:=map[*ast.Ident]*ast.CallExpr{}
    ast.Inspect(file,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr)
        if !ok{return true}
        if _,owned:=typedIRGoLayoutCall(pkg,call);!owned||len(call.Args)!=1||call.Ellipsis.IsValid(){return true}
        switch fun:=ast.Unparen(call.Fun).(type){
        case *ast.Ident:out[fun]=call
        case *ast.SelectorExpr:
            qualifier,_:=ast.Unparen(fun.X).(*ast.Ident)
            if qualifier==nil{return true}
            imported,_:=pkg.Info.Uses[qualifier].(*types.PkgName)
            if imported==nil||imported.Imported()!=types.Unsafe||imported.Pkg()!=pkg.Type{return true}
            out[qualifier]=call;out[fun.Sel]=call
        }
        return true
    })
    return out
}

func prepareTypedIRManualUnsafeRegions(p *IRProgram,b *typedIRInstanceBindings,
    q *typedIRInterfacePlanner,entries []typedIRManualOmissionEntry)(*typedIRManualUnsafeRegionProof,error){
    if len(entries)==0{return nil,fmt.Errorf("explicit unsafe source dispositions require selected omissions")}
    if err:=typedIRManualUnsafeFinalGraph(p,b,q);err!=nil{return nil,err}
    // Explicit generated-subset source metadata is not a general
    // directive exemption. Require the same completed no-observer
    // receipt before classifying even one original bodyless directive.
    subset:=p.selectedSubsetUse
    if p.privateInitializerPartition!=nil||subset!=nil{
        if subset==nil||subset.program!=p||subset.bindings!=b||subset.planner!=q||
            subset.partition!=p.privateInitializerPartition||subset.foreign!=p.selectedSourceDispositions{
            return nil,fmt.Errorf("different actual selected subset unsafe source scope")
        }
        if err:=subset.revalidate();err!=nil{return nil,err}
    }
    if !reflect.DeepEqual(entries,p.manualPlan.omissions){return nil,fmt.Errorf("different actual explicit manual omission requests")}
    out:=&typedIRManualUnsafeRegionProof{program:p,bindings:b,graph:b.Graph,planner:q,plan:p.manualPlan,
        manifestDigest:typedIRManualDigest(p.manualPlan.manifest),
        entries:append([]typedIRManualOmissionEntry(nil),entries...),owned:map[*types.Package]bool{},
        instances:len(b.Graph.instances),closures:len(b.Graph.closures),functions:len(p.Functions),
        instanceRows:append([]*typedIRInstance(nil),b.Graph.instances...),
        closureRows:append([]*typedIRClosure(nil),b.Graph.closures...),
        functionRows:append([]*IRFunction(nil),p.Functions...),methodRows:map[*types.Selection]IRSymbolID{}}
    for sel,sym:=range q.methodSymbols{out.methodRows[sel]=sym}
    regions:=map[*ast.Ident]*typedIRManualUnsafeRegion{}
    add:=func(r *typedIRManualUnsafeRegion)error{
        if r==nil||r.body==nil||r.file==0||r.owner.File!=r.file||p.SpanNode(r.body).File!=r.file{
            return fmt.Errorf("different actual manual unsafe source region")
        }
        overlap:=false
        ast.Inspect(r.body,func(n ast.Node)bool{
            id,ok:=n.(*ast.Ident);if !ok{return true}
            if regions[id]!=nil{overlap=true;return false}
            regions[id]=r;return true
        })
        if overlap{return fmt.Errorf("overlapping actual manual source dispositions")}
        return nil
    }
    for _,bound:=range p.manualBodies{
        d:=bound.decl;f:=bound.function
        if d==nil||f==nil||d.decl==nil||f.Decl!=d.decl||d.program!=p||p.manualPlan.declaration(d.origin)!=d{
            return nil,fmt.Errorf("different actual manually owned source region")
        }
        if err:=add(&typedIRManualUnsafeRegion{file:d.file,body:d.decl.Body,role:"manual_body",
            owner:p.SpanNode(d.decl),function:f.Symbol,instance:f.Instance,manualID:d.id});err!=nil{return nil,err}
    }
    for _,bound:=range p.manualInitializers{
        d:=bound.decl;f:=bound.function
        if d==nil||f==nil||d.literal==nil||d.init==nil||d.rhs==nil||
            d.program!=p||p.manualPlan.byInitializer[d.init]!=d||ast.Unparen(d.init.Rhs)!=d.rhs||
            ast.Unparen(d.rhs.Fun)!=d.literal{return nil,fmt.Errorf("different actual manually owned initializer source region")}
        if err:=add(&typedIRManualUnsafeRegion{file:d.file,body:d.literal.Body,role:"manual_initializer",
            owner:p.SpanNode(d.init.Rhs),function:f.Symbol,instance:f.Instance,manualID:d.id});err!=nil{return nil,err}
    }
    byOrigin:=map[*types.Func]bool{}
    byOmission:=map[*typedIRManualUnsafeOmission]int{}
    usedOmission:=map[*typedIRManualUnsafeOmission]bool{}
    for _,entry:=range entries{
        d,err:=typedIRManualUnsafeOmissionSource(p,b.Graph,entry);if err!=nil{return nil,err}
        if byOrigin[d.origin]||!typedIRManualUnsafeOmissionUnreached(p,b,q,d){
            return nil,fmt.Errorf("explicit omitted function is repeated or reached: %s.%s",entry.Package,entry.Function)
        }
        byOrigin[d.origin]=true;out.omitted=append(out.omitted,d);byOmission[d]=len(out.omitted)
        if err:=add(&typedIRManualUnsafeRegion{file:d.file,body:d.decl.Body,role:"omitted_unreached",
            owner:p.SpanNode(d.decl),omission:d});err!=nil{return nil,err}
    }
    manualUse:=false
    for _,row:=range p.Packages[1:]{
        pkg:=row.Source
        if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Info.Uses==nil||pkg.Info.Defs==nil||
            p.packageIDs[pkg.Type]!=row.ID||len(row.Files)!=len(pkg.Files){return nil,fmt.Errorf("missing actual source package")}
        exactFiles:=map[*ast.File]bool{}
        for _,file:=range pkg.Files{
            if file==nil||exactFiles[file]{return nil,fmt.Errorf("different actual selected source files")}
            exactFiles[file]=true
        }
        direct:=false
        for _,dep:=range pkg.Type.Imports(){if dep==types.Unsafe{direct=true}}
        found:=map[*ast.Ident]bool{}
        special:=false
        imports:=0
        for _,fid:=range row.Files{
            if fid==0||int(fid)>=len(p.Files){return nil,fmt.Errorf("missing actual selected source file")}
            file:=p.Files[fid]
            if file.AST==nil||file.Source==nil||file.Package!=row.ID||file.ID!=fid||p.fileIDs[file.AST]!=fid||!exactFiles[file.AST]{
                return nil,fmt.Errorf("different actual selected source file")
            }
            delete(exactFiles,file.AST)
            hasUnsafe:=false
            for _,spec:=range file.AST.Imports{
                if spec==nil||spec.Path==nil{return nil,fmt.Errorf("missing selected source import")}
                path,err:=strconv.Unquote(spec.Path.Value);if err!=nil{return nil,err}
                if path!="unsafe"{continue}
                if !direct||!typedIRManualUnsafeTarget(p,pkg.Type)||spec.Name!=nil&&spec.Name.Name=="_"{
                    return nil,fmt.Errorf("unproved actual canonical unsafe source import")
                }
                imported:=pkg.Info.PkgNameOf(spec)
                if imported==nil||imported.Imported()!=types.Unsafe||imported.Pkg()!=pkg.Type{
                    return nil,fmt.Errorf("different actual canonical unsafe source import")
                }
                imports++;hasUnsafe=true
            }
            // Preserve the ordinary full-file foreign/runtime directive
            // fence for every selected file of this unsafe-using package.
            if direct{
                for _,group:=range file.AST.Comments{for _,comment:=range group.List{
                    if comment==nil{return nil,fmt.Errorf("missing actual source comment")}
                    fields:=strings.Fields(comment.Text)
                    if len(fields)!=0&&strings.HasPrefix(fields[0],"//go:")&&fields[0]!="//go:build"&&fields[0]!="//go:generate"{
                        if fields[0]=="//go:noescape"&&subset!=nil&&subset.sourceOnlyNoescape(pkg,file,comment){continue}
                        return nil,fmt.Errorf("unowned runtime/foreign directive in mixed unsafe source")
                    }
                }}
            }
            layout:=typedIRManualUnsafeLayoutIDs(pkg,file.AST)
            var scanErr error
            count:=0
            ast.Inspect(file.AST,func(n ast.Node)bool{
                if scanErr!=nil{return false}
                id,ok:=n.(*ast.Ident);if !ok{return true}
                object:=pkg.Info.Uses[id]
                if !typedIRManualUnsafeObject(object){return true}
                if !hasUnsafe||found[id]{scanErr=fmt.Errorf("unowned actual unsafe source use");return false}
                span:=p.SpanNode(id)
                if span.File!=fid||span.Start<0||span.End<=span.Start||span.End>len(file.Source){
                    scanErr=fmt.Errorf("different actual physical unsafe use");return false
                }
                found[id]=true;count++
                use:=typedIRManualUnsafeUse{Package:pkg.Type.Path(),File:file.Path,GoSHA256:typedIRManualDigest(file.Source),
                    Span:span,Member:object.Name()}
                if _,qualifier:=object.(*types.PkgName);qualifier{use.Member="qualifier:"+object.Name()}
                if r:=regions[id];r!=nil{
                    if r.file!=fid{scanErr=fmt.Errorf("different actual unsafe region file");return false}
                    special=true
                    use.Role,use.Owner,use.Function,use.Instance,use.ManualID=r.role,r.owner,r.function,r.instance,r.manualID
                    if r.omission!=nil{
                        use.Omission=byOmission[r.omission];usedOmission[r.omission]=true
                    }else{manualUse=true}
                }else if call:=layout[id];call!=nil{
                    use.Role,use.Owner="checked_layout_query",p.SpanNode(call)
                }else{scanErr=irUnsupported(span,"unclassified raw unsafe source use");return false}
                out.uses=append(out.uses,use);return true
            })
            if scanErr!=nil{return nil,scanErr}
            if hasUnsafe&&count==0{return nil,fmt.Errorf("unaccounted actual unsafe source import")}
        }
        if len(exactFiles)!=0{return nil,fmt.Errorf("incomplete actual selected source file census")}
        for id,obj:=range pkg.Info.Uses{
            if typedIRManualUnsafeObject(obj)&&!found[id]{return nil,fmt.Errorf("uncovered actual checker unsafe use")}
        }
        if direct!=(imports!=0){return nil,fmt.Errorf("different actual unsafe source import census")}
        // Layout-only packages keep the existing independent gate.
        if direct&&special{out.owned[pkg.Type]=true}
    }
    for _,d:=range out.omitted{if !usedOmission[d]{return nil,fmt.Errorf("explicit omission does not own an actual raw unsafe source occurrence")}}
    if !manualUse||len(out.owned)==0{return nil,fmt.Errorf("missing actual selected manual raw unsafe source disposition")}
    sort.Slice(out.uses,func(i,j int)bool{
        a,b:=out.uses[i].Span,out.uses[j].Span
        if a.File!=b.File{return a.File<b.File}
        return a.Start<b.Start
    })
    return out,nil
}

// Gate only the canonical unsafe checker pseudo-package. This cannot
// satisfy a different external dependency's import/startup.
func(r *typedIRManualUnsafeRegionProof) owns(source,dep *types.Package)bool{
    return r!=nil&&dep==types.Unsafe&&r.program!=nil&&r.bindings!=nil&&r.planner!=nil&&
        r.bindings.Program==r.program&&r.graph!=nil&&r.bindings.Graph==r.graph&&
        r.plan==r.program.manualPlan&&r.planner.program==r.program&&r.owned[source]&&
        len(r.bindings.Graph.instances)==r.instances&&r.bindings.Graph.expanded==r.instances&&
        len(r.bindings.Graph.closures)==r.closures&&len(r.program.Functions)==r.functions
}

func(r *typedIRManualUnsafeRegionProof) revalidate()error{
    if r==nil||r.program==nil||r.bindings==nil||r.graph==nil||r.bindings.Graph!=r.graph||
        r.plan==nil||r.program.manualPlan!=r.plan||typedIRManualDigest(r.plan.manifest)!=r.manifestDigest{
        return fmt.Errorf("missing final actual manual unsafe source dispositions")
    }
    next,err:=prepareTypedIRManualUnsafeRegions(r.program,r.bindings,r.planner,r.entries);if err!=nil{return err}
    if next.instances!=r.instances||next.closures!=r.closures||next.functions!=r.functions||
        len(next.omitted)!=len(r.omitted)||!reflect.DeepEqual(next.uses,r.uses)||!reflect.DeepEqual(next.owned,r.owned){
        return fmt.Errorf("different final actual manual unsafe source disposition census")
    }
    for j,x:=range r.instanceRows{if x!=next.instanceRows[j]{return fmt.Errorf("different final actual instance roots")}}
    for j,x:=range r.closureRows{if x!=next.closureRows[j]{return fmt.Errorf("different final actual closure roots")}}
    for j,x:=range r.functionRows{if x!=next.functionRows[j]{return fmt.Errorf("different final actual emitted functions")}}
    if len(r.methodRows)!=len(next.methodRows){return fmt.Errorf("different final actual method demand bindings")}
    for sel,sym:=range r.methodRows{if next.methodRows[sel]!=sym{return fmt.Errorf("different final actual method demand binding")}}
    for j,a:=range r.omitted{
        b:=next.omitted[j]
        if a.entry!=b.entry||a.pkg!=b.pkg||a.file!=b.file||a.decl!=b.decl||a.origin!=b.origin||a.receiver!=b.receiver{
            return fmt.Errorf("different final actual omitted declaration owner")
        }
    }
    return nil
}

func(r *typedIRManualUnsafeRegionProof) ledger()([]byte,error){
    if err:=r.revalidate();err!=nil{return nil,err}
    value:=struct{
        Schema string `json:"schema"`
        ManifestSHA256 string `json:"manifest_sha256"`
        GraphInstances int `json:"graph_instances"`
        ClosureBodies int `json:"closure_bodies"`
        Omitted []typedIRManualUnsafeOmissionRow `json:"omitted_declarations"`
        Uses []typedIRManualUnsafeUse `json:"uses"`
    }{Schema:"go2rust-manual-unsafe-regions/v1",ManifestSHA256:r.manifestDigest,
        GraphInstances:r.instances,ClosureBodies:r.closures,Uses:r.uses}
    for _,d:=range r.omitted{value.Omitted=append(value.Omitted,typedIRManualUnsafeOmissionRow{d.entry,r.program.SpanNode(d.decl),"omitted_unreached"})}
    raw,err:=json.MarshalIndent(value,"","  ");if err!=nil{return nil,err}
    return append(raw,'\n'),nil
}
