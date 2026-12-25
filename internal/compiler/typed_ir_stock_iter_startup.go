package compiler

import (
    "encoding/json"
    "fmt"
    "go/types"
    "strings"
)

// Resolve the real selected iter export, including the case where a
// dependency is present only through the actual stock go-list graph.
// Completing an incomplete export must preserve any observed package
// object. The same configured importer is the only type authority.
func typedIRStockPushIteratorPackage(q *typedIRInterfacePlanner) (*types.Package,error) {
    if q==nil||q.program==nil||q.program.StockProfile==nil{
        return nil,fmt.Errorf("missing selected push iterator stock owner")
    }
    p:=q.program
    if p.Compiler==nil||p.Compiler.ext==nil||!p.StockPaths["iter"]{
        return nil,fmt.Errorf("missing selected iter stock export")
    }
    metadata,ok:=p.StockProfile.packages["iter"]
    if !ok||!metadata.Standard||!metadata.Goroot||metadata.ImportPath!="iter"||
        metadata.Name!="iter"||metadata.ForTest!=""||metadata.Export==""{
        return nil,fmt.Errorf("different selected iter stock export")
    }
    actual,err:=q.actualStockPackage("iter")
    if err!=nil{return nil,err}
    if actual==nil||!actual.Complete(){
        completed,err:=p.Compiler.ext.Import("iter")
        if err!=nil{return nil,fmt.Errorf("complete actual stock iter export: %w",err)}
        if completed==nil||(actual!=nil&&completed!=actual)||!completed.Complete(){
            return nil,fmt.Errorf("different or incomplete canonical iter export identity")
        }
        actual=completed
    }
    if actual.Path()!="iter"||actual.Name()!="iter"||p.packageIDs[actual]!=0||!actual.Complete(){
        return nil,fmt.Errorf("different canonical iter stock package")
    }
    return actual,nil
}

// The named Seq/Seq2 carrier is the actual canonical Go nominal
// instance, not an arbitrary callback that happens to have its Rust
// tuple ABI. Its operation/source/initialization ownership is checked
// independently by the prepared stock transaction.
func typedIRStockPushSeqArgs(iter *types.Package,t types.Type,arity int) ([]types.Type,error) {
    bad:=func()([]types.Type,error){return nil,fmt.Errorf("different actual canonical push iterator type")}
    if iter==nil||!iter.Complete()||iter.Path()!="iter"||iter.Name()!="iter"||t==nil||
        (arity!=1&&arity!=2){return bad()}
    name:="Seq"
    if arity==2{name="Seq2"}
    object,_:=iter.Scope().Lookup(name).(*types.TypeName)
    named,_:=types.Unalias(t).(*types.Named)
    if object==nil||object.Pkg()!=iter||object.IsAlias()||named==nil||
        named.NumMethods()!=0||named.Origin().Obj()!=object||
        named.TypeArgs().Len()!=arity{return bad()}
    origin,_:=object.Type().(*types.Named)
    if origin==nil||origin!=named.Origin()||origin.TypeParams().Len()!=arity||
        origin.NumMethods()!=0{return bad()}
    args:=typedIRCopyTypeArgs(named.TypeArgs())
    any:=types.Universe.Lookup("any").Type()
    for j,arg:=range args{
        if arg==nil||!types.Identical(origin.TypeParams().At(j).Constraint(),any){return bad()}
        if _,param:=types.Unalias(arg).(*types.TypeParam);param{return bad()}
    }
    checked,err:=types.Instantiate(nil,origin,args,true)
    if err!=nil||!types.Identical(checked,named){return bad()}
    sig,_:=named.Underlying().(*types.Signature)
    if sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||
        sig.Params().Len()!=1||sig.Results().Len()!=0{return bad()}
    yield,_:=types.Unalias(sig.Params().At(0).Type()).(*types.Signature)
    if yield==nil||yield.Recv()!=nil||yield.Variadic()||typedIRParamLen(yield.TypeParams())!=0||
        yield.Params().Len()!=arity||yield.Results().Len()!=1||
        !types.Identical(yield.Results().At(0).Type(),types.Typ[types.Bool]){return bad()}
    for j,arg:=range args{if !types.Identical(yield.Params().At(j).Type(),arg){return bad()}}
    return args,nil
}

// A used stock push provider lends its independently authenticated
// physical stock source dependency edge, not a transitive import
// waiver or a permission to execute another package's functions.
type typedIRStockIterDependency struct {
    owner *types.Package
    spec typedIRStockInventorySpec
    inventory *typedIRStockInventoryReceipt
}

func typedIRCloneIterDependencies(deps []typedIRStockIterDependency) []typedIRStockIterDependency {
    out:=make([]typedIRStockIterDependency,len(deps))
    for j,d:=range deps{
        out[j]=d
        // Do not retain mutable maps/slices of source pins.
        out[j].spec.selected=append([]string(nil),d.spec.selected...)
        out[j].spec.sources=map[string]string{}
        for name,sum:=range d.spec.sources{out[j].spec.sources[name]=sum}
        if d.inventory!=nil{receipt:=*d.inventory;out[j].inventory=&receipt}
    }
    return out
}
func typedIRSameIterDependencies(a,b []typedIRStockIterDependency) bool {
    if len(a)!=len(b){return false}
    for j,x:=range a{
        y:=b[j]
        if x.owner!=y.owner||x.spec.path!=y.spec.path||x.spec.name!=y.spec.name||
            !typedIRStockInventorySameSet(x.spec.selected,y.spec.selected)||len(x.spec.sources)!=len(y.spec.sources)||
            !x.inventory.same(y.inventory){return false}
        for name,sum:=range x.spec.sources{if y.spec.sources[name]!=sum{return false}}
    }
    return true
}
func typedIRCheckIterDependencies(q *typedIRInterfacePlanner,deps []typedIRStockIterDependency) error {
    p:=q.program
    seen:=map[*types.Package]bool{}
    for _,d:=range deps{
        if d.owner==nil||d.inventory==nil||seen[d.owner]||d.spec.path==""||
            d.spec.path=="iter"||d.owner.Path()!=d.spec.path||!d.owner.Complete()||
            p.packageIDs[d.owner]!=0||!p.StockPaths[d.spec.path]{
            return fmt.Errorf("missing actual selected push-provider iter dependency")
        }
        seen[d.owner]=true
        canonical,err:=q.actualStockPackage(d.spec.path)
        if err!=nil{return err}
        if canonical!=d.owner{return fmt.Errorf("different canonical push-provider source owner")}
        direct:=false
        for _,pkg:=range p.Packages[1:]{
            if pkg.Source==nil||pkg.Source.Type==nil{return fmt.Errorf("missing actual push-provider source package")}
            for _,im:=range pkg.Source.Type.Imports(){if im==d.owner{direct=true}}
        }
        if !direct{return fmt.Errorf("push-provider has no actual direct local source import")}
        now,err:=authenticateTypedIRStockInventory(p.StockProfile,d.spec)
        if err!=nil{return err}
        if !d.inventory.same(now){return fmt.Errorf("different push-provider source inventory")}
        if _,_,err=typedIRPrivateInitParseSelected(p.StockProfile,d.spec,now);err!=nil{return err}
        linked:=false
        for _,im:=range p.StockProfile.packages[d.spec.path].Imports{if im=="iter"{linked=true}}
        if !linked{return fmt.Errorf("push-provider selected source does not directly import iter")}
    }
    return nil
}

// The loader captures actual selected go-list -deps metadata. Follow
// its stock Imports only to determine when a real initializer has to
// run relative to local package initialization; this is not admission
// of any other stock package or operation. Local edges use actual
// checked package objects. The first due package is necessarily after
// all its local dependencies in the existing initialization schedule.
func typedIRIterDuePackages(p *IRProgram) ([]IRPackageID,error) {
    if p==nil||p.StockProfile==nil{return nil,fmt.Errorf("missing actual iter initialization schedule")}
    if !p.StockPaths["iter"]{return nil,nil}
    if p.dependencyCapsuleInput!=nil{
        // Membership only, from the actual selected source/owner
        // closure. Final capsule startup uses the authenticated native
        // linked effect projection, not this local due-package roster.
        return typedIRDependencyCapsuleIterDuePackages(p)
    }
    stockDone:=map[string]bool{}
    stockMemo:=map[string]bool{}
    stockActive:=map[string]bool{}
    var stock func(string)(bool,error)
    stock=func(path string)(bool,error){
        if path=="unsafe"{return false,nil} // compiler pseudo-package
        if stockDone[path]{return stockMemo[path],nil}
        if stockActive[path]{return false,fmt.Errorf("cyclic selected stock initialization dependencies: %s",path)}
        m,ok:=p.StockProfile.packages[path]
        if !ok||!p.StockPaths[path]||!m.Standard||!m.Goroot||m.ImportPath!=path||m.ForTest!=""{
            return false,fmt.Errorf("missing actual selected stock initialization dependency: %s",path)
        }
        if path=="iter"{stockDone[path]=true;stockMemo[path]=true;return true,nil}
        stockActive[path]=true
        defer delete(stockActive,path)
        var due bool
        for _,dep:=range m.Imports{
            found,err:=stock(dep)
            if err!=nil{return false,err}
            due=due||found
        }
        stockDone[path],stockMemo[path]=true,due
        return due,nil
    }
    localDone:=map[IRPackageID]bool{}
    localMemo:=map[IRPackageID]bool{}
    localActive:=map[IRPackageID]bool{}
    var local func(IRPackageID)(bool,error)
    local=func(id IRPackageID)(bool,error){
        if localDone[id]{return localMemo[id],nil}
        if localActive[id]{return false,fmt.Errorf("cyclic actual source initialization dependencies")}
        pkg:=p.SourcePackage(id)
        if pkg==nil||pkg.Type==nil||p.packageIDs[pkg.Type]!=id{return false,fmt.Errorf("missing actual iter-dependent source")}
        localActive[id]=true
        defer delete(localActive,id)
        var due bool
        for _,im:=range pkg.Type.Imports(){
            if im==nil{return false,fmt.Errorf("missing checked source import")}
            var found bool
            var err error
            if child:=p.packageIDs[im];child!=0{found,err=local(child)}else{found,err=stock(im.Path())}
            if err!=nil{return false,err}
            due=due||found
        }
        localDone[id],localMemo[id]=true,due
        return due,nil
    }
    var out []IRPackageID
    seen:=map[IRPackageID]bool{}
    for _,id:=range p.InitPackages{
        if id==0||seen[id]||p.SourcePackage(id)==nil{return nil,fmt.Errorf("different actual iter package initialization order")}
        seen[id]=true
        due,err:=local(id)
        if err!=nil{return nil,err}
        if due{out=append(out,id)}
    }
    for _,pkg:=range p.Packages[1:]{
        due,err:=local(pkg.ID)
        if err!=nil{return nil,err}
        if due&&!seen[pkg.ID]{return nil,fmt.Errorf("iter-dependent local source lacks initialization boundary")}
    }
    return out,nil
}

type typedIRIterStartup struct {
    stock *preparedTypedIRStock
    facts *typedIRStockPrivateInitSourceFacts
    dependencies []typedIRStockIterDependency
    due []IRPackageID
    box *typedIRInterfaceBox
    pointer,interfaceType IRTypeID
}

// Prepare a real selected startup action. The actual stock source has
// one private package variable initialized by assigning new(int) to
// any; it does not have an explicit init body. Do not treat that
// allocation as no-work. The same typed interface planner registers
// the actual nonnil *int payload before dynamic root saturation.
func prepareTypedIRIterStartup(s *preparedTypedIRStock,deps []typedIRStockIterDependency) (*typedIRIterStartup,error) {
    if s==nil||s.program==nil||s.owner==nil||s.owner.program!=s.program||
        s.profile==nil||s.program.StockProfile!=s.profile||s.bindings==nil||
        s.bindings.Program!=s.program||s.bindings.Graph==nil||
        (s.owner.stock!=nil&&s.owner.stock!=s){
        return nil,fmt.Errorf("missing actual iter startup transaction")
    }
    p,q:=s.program,s.owner
    due,err:=typedIRIterDuePackages(p)
    if err!=nil{return nil,err}
    if len(due)==0{
        if len(deps)!=0{return nil,fmt.Errorf("push-provider iter startup lacks actual local initialization boundary")}
        return nil,nil
    }
    dep,err:=typedIRStockPushIteratorPackage(q)
    if err!=nil{return nil,err}
    if err=typedIRCheckIterDependencies(q,deps);err!=nil{return nil,err}
    facts,err:=prepareTypedIRStockIterPrivateSourceFacts(q,dep)
    if err!=nil{return nil,err}
    if p.IntBits!=64{return nil,fmt.Errorf("different checked iter private int target")}
    pointer:=types.NewPointer(types.Typ[types.Int])
    any:=types.Universe.Lookup("any").Type()
    box,err:=q.Box(pointer,any)
    if err!=nil{return nil,err}
    ptrID,anyID:=p.TypeID(pointer),p.TypeID(any)
    if box==nil||box.Nil||box.ReuseDynamic||box.Dynamic==nil||
        !types.Identical(box.Source,pointer)||!types.Identical(box.Target,any)||
        box.Dynamic.ID!=ptrID||!types.Identical(box.Dynamic.Go,pointer)||len(box.Required)!=0||
        len(box.Dynamic.Methods)!=0||!box.Dynamic.Comparable {
        return nil,fmt.Errorf("different actual iter private allocation payload")
    }
    return &typedIRIterStartup{stock:s,facts:facts,dependencies:typedIRCloneIterDependencies(deps),
        due:append([]IRPackageID(nil),due...),box:box,pointer:ptrID,interfaceType:anyID},nil
}

func (r *typedIRIterStartup) ownsStandardImport(p *IRProgram,source,dep *types.Package) bool {
    if r==nil||r.stock==nil||r.stock.program!=p||r.facts==nil||r.facts.program!=p||
        r.facts.planner!=r.stock.owner||r.facts.profile!=p.StockProfile||
        r.facts.stock!=dep||source==nil||dep==nil||p.packageIDs[source]==0{return false}
    for _,im:=range source.Imports(){
        if im==dep{
            for _,use:=range r.facts.typeUses{
                if use.owner!=nil&&use.owner.Type==source&&use.source==p.packageIDs[source]&&
                    use.object!=nil&&use.object.Pkg()==dep&&r.dueFor(use.source){return true}
            }
            return false
        }
    }
    return false
}
func(r *typedIRIterStartup) startupOwner(p *IRProgram,q *typedIRInterfacePlanner)(*types.Package,error){
    if r==nil||r.stock==nil||r.facts==nil||!r.stock.matches(p,q)||
        r.facts.stock==nil||r.facts.program!=p||r.facts.planner!=q{
        return nil,fmt.Errorf("different actual prepared iter startup owner")
    }
    actual,err:=typedIRStockPushIteratorPackage(q)
    if err!=nil{return nil,err}
    if actual!=r.facts.stock{return nil,fmt.Errorf("different checked iter startup package identity")}
    return actual,nil
}

func (r *typedIRIterStartup) dueFor(id IRPackageID) bool {
    if r==nil||id==0{return false}
    for _,actual:=range r.due{if id==actual{return true}}
    return false
}
func (r *typedIRIterStartup) matchesEmitter(e irRustEmitter) bool {
    return r!=nil&&r.stock!=nil&&r.facts!=nil&&r.box!=nil&&e.p!=nil&&
        r.stock.program==e.p&&r.stock.owner==e.interfaces&&e.interfaces!=nil&&
        e.interfaces.stock==r.stock&&r.facts.profile==e.p.StockProfile&&r.facts.planner==e.interfaces
}
func (r *typedIRIterStartup) startupCode(e irRustEmitter) (string,error) {
    if !r.matchesEmitter(e)||len(r.due)==0{return "",fmt.Errorf("different final iter initialization owner")}
    return "    crate::go_iter_startup::initialize();\n",nil
}
func (r *typedIRIterStartup) revalidate() error {
    if r==nil||r.stock==nil||r.facts==nil||r.box==nil{return fmt.Errorf("missing retained iter startup")}
    p:=r.stock.program
    before:=len(p.Types)
    now,err:=prepareTypedIRIterStartup(r.stock,r.dependencies)
    if err!=nil{return err}
    if now==nil||len(p.Types)!=before||now.stock!=r.stock||now.pointer!=r.pointer||
        now.interfaceType!=r.interfaceType||now.box.Dynamic!=r.box.Dynamic||
        !typedIRSameIterDependencies(r.dependencies,now.dependencies)||len(now.due)!=len(r.due){
        return fmt.Errorf("different final prepared iter startup")
    }
    for j,id:=range r.due{if now.due[j]!=id{return fmt.Errorf("different actual iter initialization boundary")}}
    a,b:=r.facts,now.facts
    if a.stock!=b.stock||a.program!=b.program||a.planner!=b.planner||a.profile!=b.profile||
        !a.inventory.same(b.inventory)||!a.nonrace.same(b.nonrace)||a.runtimeFile!=b.runtimeFile||
        a.privateName!=b.privateName||a.privateUseCount!=b.privateUseCount||
        !typedIRStockInventorySameSet(a.consumers,b.consumers)||len(a.typeUses)!=len(b.typeUses){
        return fmt.Errorf("different final iter private initializer source")
    }
    for j,use:=range a.typeUses{if use!=b.typeUses[j]{return fmt.Errorf("different retained iter type-use edge")}}
    return nil
}

// Render the actual allocation once and keep the ordinary interface
// payload alive for this sequential program invocation. The private
// slot is not an exported provider operation. Pull/Pull2 are not
// supplied by this module, nor are Go runtime/GC introspection APIs.
func (r *typedIRIterStartup) appendAssets(e irRustEmitter,root *strings.Builder,out map[string][]byte) error {
    if !r.matchesEmitter(e)||root==nil||out==nil{return fmt.Errorf("different iter startup asset owner")}
    if err:=r.revalidate();err!=nil{return err}
    boxed,err:=e.interfaceBoxExpression(r.box,"pointer")
    if err!=nil{return err}
    var body strings.Builder
    body.WriteString("// Actual selected iter private initializer: goexitPanicValue any = new(int).\n")
    body.WriteString("// Sequential runtime: one retained private interface slot, no Pull/Pull2 provider.\n")
    body.WriteString("thread_local! { static GOEXIT_PANIC_VALUE: std::cell::OnceCell<crate::go_interface::InterfaceValue> = const { std::cell::OnceCell::new() }; }\n")
    body.WriteString("pub(crate) fn initialize() {\n")
    body.WriteString("    let pointer = crate::go_memory::Ptr::new(0i64);\n")
    fmt.Fprintf(&body,"    let boxed = %s;\n",boxed)
    body.WriteString("    GOEXIT_PANIC_VALUE.with(|slot| assert!(slot.set(boxed).is_ok(), \"duplicate iter private initialization\"));\n}\n")
    path:="src/go_iter_startup.rs"
    receiptPath:="go2rust-stock-iter-init.json"
    if _,exists:=out[path];exists{return fmt.Errorf("duplicate iter startup module")}
    if _,exists:=out[receiptPath];exists{return fmt.Errorf("duplicate iter startup source receipt")}
    due:=[]string{}
    for _,id:=range r.due{due=append(due,e.p.Packages[id].Path)}
    dependencies:=[]string{}
    for _,d:=range r.dependencies{dependencies=append(dependencies,d.owner.Path())}
    receipt:=struct{
        Package string
        PrivateVar string
        Initializer string
        PayloadType IRTypeID
        InterfaceType IRTypeID
        DuePackages []string
        SelectedProviderDependencies []string
        Consumers []string
        PrivateUseCount int
        GoFiles []string
        CompiledGoFiles []string
        IgnoredGoFiles []string
        SourcePins map[string]string
        NonraceSourcePins map[string]string
        RuntimeBaseline string
        RuntimeBaselineSHA256 string
    }{"iter",r.facts.privateName,"new(int) boxed into any",r.pointer,r.interfaceType,due,dependencies,
        append([]string(nil),r.facts.consumers...),r.facts.privateUseCount,
        strings.Split(r.facts.inventory.goOrder,"\x00"),strings.Split(r.facts.inventory.compiledOrder,"\x00"),
        strings.Split(r.facts.inventory.ignoredOrder,"\x00"),typedIRStockIterPrivateSourceSpec().sources,
        typedIRStockNonraceSourceSpec().sources,"runtime/proc.go","b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6"}
    encoded,err:=json.MarshalIndent(receipt,"","  ")
    if err!=nil{return err}
    root.WriteString("mod go_iter_startup;\n")
    out[path]=[]byte(body.String())
    out[receiptPath]=append(encoded,'\n')
    return nil
}
