package compiler

// Unrelated ordinary multi-package source check for the next projected
// owner profile. This runs the real checked source loader and exact
// source-shape proofs, not a fake prior archive or an application.
import (
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const typedIRProjectedHasNeutralModule = "example.test/ownedprobe"

type typedIRProjectedHasNeutralFile struct{
    Path string `json:"path"`
    FixturePath string `json:"fixture_path"`
    Bytes int `json:"bytes"`
    SHA string `json:"sha256"`
}
type typedIRProjectedHasNeutralSourceManifest struct{
    Schema string `json:"schema"`
    SourceScope string `json:"source_scope"`
    Module string `json:"module"`
    Entry string `json:"entry"`
    Files []typedIRProjectedHasNeutralFile `json:"files"`
    RuntimeAuthority bool `json:"runtime_authority"`
    ApplicationExecuted bool `json:"application_executed"`
    SourceRoles struct{
        SourceErrorRoles []typedIRArchivedCheckedSingletonErrorSpec `json:"source_error_roles"`
    } `json:"source_roles"`
}

func typedIRProjectedHasNeutralFixture(t *testing.T)(map[string]string,typedIRProjectedHasNeutralSourceManifest){
    t.Helper()
    dir:="../../testdata/typed_ir/projected_has_neutral"
    raw,e:=os.ReadFile(filepath.Join(dir,"source-custody.json"));if e!=nil{t.Fatal(e)}
    var m typedIRProjectedHasNeutralSourceManifest
    if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
    if m.Schema!="go2rust-neutral-projected-has-source-custody/v1"||m.SourceScope!="ordinary_local_checked_source_only_no_runtime_or_provider_authority"||
        m.Module!=typedIRProjectedHasNeutralModule||m.Entry!="./cmd/probe"||m.RuntimeAuthority||m.ApplicationExecuted||len(m.SourceRoles.SourceErrorRoles)!=3{t.Fatal("wrong exact source fixture profile")}
    allowed:=map[string]bool{"go.mod":true,"gate/gate.go":true,"lookup/lookup.go":true,"cmd/probe/main.go":true}
    out:=map[string]string{}
    if len(m.Files)!=len(allowed){t.Fatal("different exact neutral source roster")}
    for _,r:=range m.Files{
        if !allowed[r.Path]||r.FixturePath!=r.Path+".txt"{t.Fatal("different exact neutral fixture source path")}
        delete(allowed,r.Path)
        b,e:=os.ReadFile(filepath.Join(dir,filepath.FromSlash(r.FixturePath)));if e!=nil{t.Fatal(e)}
        if r.Bytes!=len(b)||typedIRManualDigest(b)!=r.SHA{t.Fatal("changed exact neutral fixture source bytes",r.Path)}
        out[r.Path]=string(b)
    }
    return out,m
}

func typedIRProjectedHasNeutralLoad(t *testing.T,files map[string]string)*IRProgram{
    t.Helper()
    dir:=t.TempDir()
    for path,body:=range files{
        target:=filepath.Join(dir,filepath.FromSlash(path))
        if e:=os.MkdirAll(filepath.Dir(target),0700);e!=nil{t.Fatal(e)}
        if e:=os.WriteFile(target,[]byte(body),0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(dir,"./cmd/probe","omit")
    if e!=nil{t.Fatal("actual ordinary checked source",e)}
    if p==nil||p.Compiler==nil||p.archiveSource!=nil||p.ownedV7!=nil||p.manualPlan!=nil{t.Fatal("unexpected archive/manual credential in ordinary neutral source")}
    return p
}

type typedIRProjectedHasNeutralCheckedSource struct{
    program *IRProgram
    gate,lookup *Package
    owner,view,record *types.Named
    field,flags *types.Var
    parentHas,childHas,lower,open,close *types.Func
    missing,other,closed *typedIRArchivedCheckedSingletonErrorSource
    projected *typedIRArchivedProjectedResultFieldSource
    guarded *typedIRArchivedGuardedProjectedDelegateShape
    atomicGuard *typedIROwnedAtomicGuard
    retire *typedIROwnedAtomicRetirePrefix
    ownerProjection *typedIRArchivedGuardedOwnerProjectionSource
    ownerNonNil *typedIRArchivedProjectedOwnerNonNilSource
}

func typedIRProjectedHasNeutralObjects(t *testing.T,p *IRProgram)*typedIRProjectedHasNeutralCheckedSource{
    t.Helper()
    gate,lookup:=p.Compiler.pkgs[typedIRProjectedHasNeutralModule+"/gate"],p.Compiler.pkgs[typedIRProjectedHasNeutralModule+"/lookup"]
    if gate==nil||lookup==nil||gate.Type==nil||lookup.Type==nil||gate.Info==nil||lookup.Info==nil{t.Fatal("actual ordinary selected two-package checker")}
    imported:=false
    for _,pkg:=range gate.Type.Imports(){if pkg==lookup.Type{imported=true}}
    if !imported{t.Fatal("actual shared checked child package object")}
    named:=func(pkg *Package,name string)*types.Named{
        object:=pkg.Type.Scope().Lookup(name)
        n,ok:=object.Type().(*types.Named);if !ok{t.Fatal("actual named object",name)}
        return n
    }
    method:=func(n *types.Named,name string)*types.Func{
        sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),name)
        if sel==nil{t.Fatal("actual checked method",name)}
        fn,ok:=sel.Obj().(*types.Func);if !ok{t.Fatal("actual checked method object",name)}
        return fn
    }
    owner,view,record:=named(gate,"Owner"),named(lookup,"View"),named(lookup,"Record")
    fields:=owner.Underlying().(*types.Struct)
    return &typedIRProjectedHasNeutralCheckedSource{program:p,gate:gate,lookup:lookup,owner:owner,view:view,record:record,
        field:fields.Field(0),flags:record.Underlying().(*types.Struct).Field(2),parentHas:method(owner,"Has"),childHas:method(view,"Has"),
        lower:method(view,"GetEntry"),open:gate.Type.Scope().Lookup("Open").(*types.Func),close:method(owner,"Close")}
}

func typedIRProjectedHasNeutralSingleton(t *testing.T,x *typedIRProjectedHasNeutralCheckedSource,pkg *Package,name string,m typedIRProjectedHasNeutralSourceManifest)*typedIRArchivedCheckedSingletonErrorSource{
    t.Helper()
    var newFn *types.Func
    for _,dep:=range pkg.Type.Imports(){if dep.Path()=="errors"{newFn,_=dep.Scope().Lookup("New").(*types.Func)}}
    v,ok:=pkg.Type.Scope().Lookup(name).(*types.Var);if !ok||newFn==nil{t.Fatal("actual source root and canonical checked import",name)}
    fact,e:=typedIRArchivedCheckedSingletonErrorSourceFor(pkg.Type,pkg.Info,pkg.Files,v,newFn)
    if e!=nil{t.Fatal(e)}
    var spec *typedIRArchivedCheckedSingletonErrorSpec
    for i:=range m.SourceRoles.SourceErrorRoles{r:=&m.SourceRoles.SourceErrorRoles[i];if r.Package==pkg.Type.Path()&&r.Variable==name{if spec!=nil{t.Fatal("duplicate source role")};spec=r}}
    if spec==nil{t.Fatal("missing explicit original source role")}
    decl,rhs:=x.program.SpanNode(fact.declaration),x.program.SpanNode(fact.call)
    if decl.File==0||decl.File!=rhs.File||int(decl.File)>=len(x.program.Files){t.Fatal("actual original source role file")}
    file:=x.program.Files[decl.File]
    if file.Path!=spec.GoFile||typedIRManualDigest(file.Source)!=spec.GoSHA256||
        decl.Start<0||decl.End<=decl.Start||decl.End>len(file.Source)||rhs.Start<decl.Start||rhs.End<=rhs.Start||rhs.End>decl.End||
        typedIRManualDigest(file.Source[decl.Start:decl.End])!=spec.DeclarationSHA256||
        typedIRManualDigest(file.Source[rhs.Start:rhs.End])!=spec.RHSSHA256{t.Fatal("different exact checked physical source role")}
    return fact
}

func TestTypedIRProjectedHasNeutralActualSource(t *testing.T){
    files,m:=typedIRProjectedHasNeutralFixture(t)
    p:=typedIRProjectedHasNeutralLoad(t,files)
    x:=typedIRProjectedHasNeutralObjects(t,p)
    x.missing=typedIRProjectedHasNeutralSingleton(t,x,x.lookup,"Missing",m)
    x.other=typedIRProjectedHasNeutralSingleton(t,x,x.lookup,"Other",m)
    x.closed=typedIRProjectedHasNeutralSingleton(t,x,x.gate,"Closed",m)
    if x.missing.variable==x.other.variable||x.missing.variable==x.closed.variable||x.missing.GlobalID==x.other.GlobalID||
        x.missing.GlobalID==x.closed.GlobalID||x.missing.Text!="same"||x.missing.Text!=x.other.Text||x.other.Text!=x.closed.Text||
        x.missing.constructor!=x.closed.constructor{t.Fatal("distinct source roles or shared actual checked canonical constructor collapsed")}
    _,_,decl,e:=typedIROwnedLifecycleSource(p,x.childHas);if e!=nil{t.Fatal(e)}
    x.projected,e=typedIRArchivedProjectedResultFieldSourceFor(x.lookup.Info,decl,x.lower,x.record,x.flags,[]*types.Var{x.missing.variable})
    if e!=nil||x.projected==nil||x.projected.FieldIndex!=2||x.projected.FieldReads!=1{t.Fatal("actual checked child result projection",e)}
    if _,e=typedIRArchivedProjectedResultFieldSourceFor(x.lookup.Info,decl,x.lower,x.record,x.flags,[]*types.Var{x.closed.variable});e==nil{t.Fatal("same-text foreign owner role accepted")}
    if _,e=typedIRArchivedProjectedResultFieldSourceFor(x.lookup.Info,decl,x.lower,x.record,x.flags,[]*types.Var{x.other.variable});e==nil{t.Fatal("same-text other singleton accepted")}
    contract,e:=typedIROwnedLifecycleContractFor(p,x.owner,x.parentHas,"generated_method",nil);if e!=nil{t.Fatal(e)}
    retire,e:=typedIROwnedLifecycleContractFor(p,x.owner,x.close,"retire_idempotent",nil);if e!=nil{t.Fatal(e)}
    x.atomicGuard,e=typedIROwnedLifecycleAtomicNeutralProjectedGeneratedGuardFor(p,contract,"closed",x.closed.variable);if e!=nil{t.Fatal(e)}
    x.retire,e=typedIROwnedLifecycleAtomicRetirePrefixFor(p,retire,"closed","closeMu");if e!=nil{t.Fatal(e)}
    if x.atomicGuard.Closed.variable!=x.retire.Closed.variable||!x.atomicGuard.RequiresSequentialCaller||!x.retire.RequiresSequentialCaller||x.retire.CleanupAuthority{t.Fatal("actual exact lifecycle source shape")}
    _,_,parent,e:=typedIROwnedLifecycleSource(p,x.parentHas);if e!=nil{t.Fatal(e)}
    x.guarded,e=typedIRArchivedGuardedProjectedDelegateShapeFor(x.gate.Info,parent,x.parentHas,x.atomicGuard.guard,x.field,x.view,x.childHas)
    if e!=nil||x.guarded==nil||x.guarded.field!=x.field||x.guarded.index!=0||x.guarded.method!=x.childHas{t.Fatal("actual same-owner projected delegate source shape",e)}
    rows,init,e:=typedIRArchivedGuardedOwnerFieldInventory(p,x.gate,x.open,x.guarded)
    if e!=nil||init==nil||len(rows)!=2{t.Fatal("actual exact constructor and direct projected field uses",e)}
    factories:=[]*types.Func{x.lookup.Type.Scope().Lookup("New").(*types.Func),x.lookup.Type.Scope().Lookup("NewLimited").(*types.Func)}
    x.ownerProjection,e=typedIRNeutralGuardedOwnerProjectionSourceFor(p,contract,retire,"closed","closeMu",x.closed.variable,x.open,x.field,x.view,x.childHas)
    if e!=nil||x.ownerProjection==nil||x.ownerProjection.OwnershipAuthority{t.Fatal("actual neutral guarded source proof",e)}
    x.ownerNonNil,e=typedIRNeutralProjectedOwnerNonNilSourceFor(p,x.ownerProjection,factories)
    if e!=nil||x.ownerNonNil==nil||len(x.ownerNonNil.Factories)!=2||len(x.ownerNonNil.BranchAssignments)!=2||x.ownerNonNil.OwnershipAuthority{
        t.Fatal("actual neutral fresh/delegating owner nonnil constructor proof",e)
    }
    // This is a real shared ordinary graph/lowerer invocation, not a
    // handcrafted CFG or archived credential. Original lower body
    // remains expanded; the observation has no rendering authority.
    t.Run("actual-ordinary-q-p-projection",func(t *testing.T){
        b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal("actual ordinary instance graph",e)}
        if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual ordinary typed CFG",e)}
        for _,f:=range p.Functions{if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("actual ordinary common verifier",e)}}
        projected,e:=typedIRNeutralProjectedResultFieldIRFor(p,b,x.projected,"go.method/v1:"+typedIRProjectedHasNeutralModule+"/lookup#View.GetEntry")
        if e!=nil||projected==nil||projected.Status!="checked_actual_ordinary_neutral_projected_field_after_nil_edge_ir_only_no_provider_authority"||
            len(projected.FieldReads)!=1||projected.MethodValue==0||projected.ReceiverValue==0{
            t.Fatal("actual ordinary source/IR field and nil-edge observation",e)
        }
        roots:=map[string]*typedIRArchivedCheckedSingletonErrorIR{}
        symbols:=map[IRSymbolID]bool{}
        for _,role:=range []*typedIRArchivedCheckedSingletonErrorSource{x.missing,x.other,x.closed}{
            var spec *typedIRArchivedCheckedSingletonErrorSpec
            for j:=range m.SourceRoles.SourceErrorRoles{r:=&m.SourceRoles.SourceErrorRoles[j];if r.Package==role.Package&&r.Variable==role.variable.Name(){spec=r}}
            if spec==nil{t.Fatal("exact neutral source role specification")}
            root,e:=typedIRNeutralCheckedSingletonErrorRootIRFor(p,b,role,*spec)
            if e!=nil||root==nil||symbols[root.OriginalStore.Symbol]||root.GlobalID!=role.GlobalID{t.Fatal("actual distinct original neutral singleton root/store",e)}
            roots[root.GlobalID]=root;symbols[root.OriginalStore.Symbol]=true
        }
        cmp,e:=typedIRNeutralCheckedSingletonErrorIRComparisonFor(roots[x.missing.GlobalID],projected)
        if e!=nil||cmp==nil||cmp.OriginalRootLoad==0||cmp.OriginalErrorLoad==0{t.Fatal("actual distinct original neutral singleton equality IR",e)}
        if _,e=typedIRNeutralCheckedSingletonErrorIRComparisonFor(roots[x.other.GlobalID],projected);e==nil{t.Fatal("same-text nonmissing role admitted as actual Missing comparison")}
        guarded,e:=typedIRArchivedGuardedOwnerProjectionIRCore(p,p,b,x.ownerProjection,x.ownerNonNil,true)
        if e!=nil||guarded==nil||guarded.RendererAuthority||guarded.frame==nil||guarded.Delegate==nil||guarded.Delegate.Target!=projected.Caller{
            t.Fatal("actual ordinary guarded source/IR same-owner delegation",e)
        }
        typedIRProjectedHasNeutralCompile(t,p,b,guarded,projected,roots[x.missing.GlobalID],roots[x.other.GlobalID],roots[x.closed.GlobalID],cmp)
    })
    // Adverse legal source forms are independently reloaded, not AST
    // edits after checking. No changed expected source digest is treated
    // as a runtime provider authorization.
    for _,tc:=range []struct{path,old,new,kind string}{
        {"lookup/lookup.go","entry.Flags&DeletedFlag == 0","entry.Revision&uint64(DeletedFlag) == 0","field"},
        {"lookup/lookup.go","entry.Flags&DeletedFlag == 0","entryCopy(entry)","record"},
        {"lookup/lookup.go","if err == Missing","if err == Other","identity"},
        {"lookup/lookup.go","if err != nil","if err == nil","guard"},
        {"gate/gate.go","return o.view.Has(key)","view:=o.view; return view.Has(key)","owner_alias"},
        {"gate/gate.go","o == nil || o.closed.Load()","o.closed.Load() || o == nil","owner_guard"},
    }{
        t.Run(tc.kind,func(t *testing.T){
            mutated:=map[string]string{}
            for k,v:=range files{mutated[k]=v}
            if strings.Count(mutated[tc.path],tc.old)!=1{t.Fatal("different exact adverse source anchor")}
            mutated[tc.path]=strings.Replace(mutated[tc.path],tc.old,tc.new,1)
            if tc.kind=="record"{mutated[tc.path]+="\nfunc entryCopy(r Record) bool{return r.Flags&DeletedFlag==0}\n"}
            p:=typedIRProjectedHasNeutralLoad(t,mutated)
            x:=typedIRProjectedHasNeutralObjects(t,p)
            if tc.kind=="owner_alias"||tc.kind=="owner_guard"{
                contract,e:=typedIROwnedLifecycleContractFor(p,x.owner,x.parentHas,"generated_method",nil);if e!=nil{t.Fatal(e)}
                closed:=x.gate.Type.Scope().Lookup("Closed").(*types.Var)
                g,e:=typedIROwnedLifecycleAtomicNeutralProjectedGeneratedGuardFor(p,contract,"closed",closed)
                if tc.kind=="owner_guard"{if e==nil{t.Fatal("unguarded atomic read admitted")};return}
                // The strict generated guard can refuse this three-statement
                // original body before delegation. Still independently verify
                // the exact checked first IfStmt against the delegate checker.
                if e==nil||g!=nil||!strings.Contains(e.Error(),"actual narrow neutral generated bool/error guard shape"){t.Fatal("owner alias must refuse at the exact earlier guard shape",e)}
                _,_,decl,e:=typedIROwnedLifecycleSource(p,x.parentHas);if e!=nil{t.Fatal(e)}
                if decl.Body==nil||len(decl.Body.List)!=3{t.Fatal("different actual alias source body")}
                first,ok:=decl.Body.List[0].(*ast.IfStmt);if !ok{t.Fatal("missing original checked guard")}
                if _,e=typedIRArchivedGuardedProjectedDelegateShapeFor(x.gate.Info,decl,x.parentHas,first,x.field,x.view,x.childHas);e==nil{t.Fatal("owner field pointer alias admitted")}
                return
            }
            _,_,decl,e:=typedIROwnedLifecycleSource(p,x.childHas);if e!=nil{t.Fatal(e)}
            missing:=x.lookup.Type.Scope().Lookup("Missing").(*types.Var)
            got,e:=typedIRArchivedProjectedResultFieldSourceFor(x.lookup.Info,decl,x.lower,x.record,x.flags,[]*types.Var{missing})
            if e==nil||got!=nil{t.Fatal("unsupported checked projected source variant admitted")}
        })
    }
}



// An explicit return of the verified local is not a nonnil guarantee if
// the original source can mutate its implicit named result during defer.
// These legal checked source cases also preserve an unrelated explicit
// cleanup defer; no source body is executed in this proof test.
func TestTypedIRProjectedHasNeutralNamedResultSlots(t *testing.T){
    files,_:=typedIRProjectedHasNeutralFixture(t)
    for _,tc:=range []struct{name,path,signature,revised,body,revisedBody,extra string;factory,deny bool}{
        {"factory_named_result_mutation","lookup/lookup.go","func New(limit int) *View {","func New(limit int) (result *View) {",
            "v := &View{limit: limit}\n    return v","v := &View{limit: limit}\n    defer resetView(&result)\n    return v",
            "\nfunc resetView(slot **View){*slot=nil}\n",true,true},
        {"factory_named_result_unobserved_cleanup","lookup/lookup.go","func New(limit int) *View {","func New(limit int) (result *View) {",
            "v := &View{limit: limit}\n    return v","v := &View{limit: limit}\n    scratch:=1; defer clearTemp(&scratch)\n    return v",
            "\nfunc clearTemp(slot *int){*slot=0}\n",true,false},
        {"owner_named_result_mutation","gate/gate.go","func Open(opts Options) (*Owner,error) {","func Open(opts Options) (result *Owner, failure error) {",
            "owner := &Owner{view:view}\n    return owner,nil","owner := &Owner{view:view}\n    defer resetOwner(&result)\n    return owner,nil",
            "\nfunc resetOwner(slot **Owner){*slot=nil}\n",false,true},
        {"owner_named_result_unobserved_cleanup","gate/gate.go","func Open(opts Options) (*Owner,error) {","func Open(opts Options) (result *Owner, failure error) {",
            "owner := &Owner{view:view}\n    return owner,nil","owner := &Owner{view:view}\n    scratch:=1; defer clearTemp(&scratch)\n    return owner,nil",
            "\nfunc clearTemp(slot *int){*slot=0}\n",false,false},
        {"factory_recovered_panic","lookup/lookup.go","func New(limit int) *View {","func New(limit int) (result *View) {",
            "v := &View{limit: limit}\n    return v","v := &View{limit: limit}\n    defer recoverView(); panic(\"before return\")\n    return v",
            "\nfunc recoverView(){_ = recover()}\n",true,true},
        {"owner_recovered_panic","gate/gate.go","func Open(opts Options) (*Owner,error) {","func Open(opts Options) (*Owner,error) {",
            "owner := &Owner{view:view}\n    return owner,nil","owner := &Owner{view:view}\n    defer recoverOwner(); panic(\"before return\")\n    return owner,nil",
            "\nfunc recoverOwner(){_ = recover()}\n",false,true},
    }{
        t.Run(tc.name,func(t *testing.T){
            mutated:=map[string]string{}
            for k,v:=range files{mutated[k]=v}
            if strings.Count(mutated[tc.path],tc.signature)!=1||strings.Count(mutated[tc.path],tc.body)!=1{t.Fatal("different exact named result source anchor")}
            mutated[tc.path]=strings.Replace(strings.Replace(mutated[tc.path],tc.signature,tc.revised,1),tc.body,tc.revisedBody,1)+tc.extra
            p:=typedIRProjectedHasNeutralLoad(t,mutated)
            x:=typedIRProjectedHasNeutralObjects(t,p)
            newView:=x.lookup.Type.Scope().Lookup("New").(*types.Func)
            refusal:="checked result slots must not be directly referenced or captured"
            if strings.Contains(tc.name,"recovered_panic"){refusal="unproved deferred recovery behavior before explicit nonnil return"}
            if tc.factory{
                proof,e:=typedIRArchivedProjectedNonNilFactoryFor(p,newView,x.view,nil)
                if tc.deny{
                    if e==nil||proof!=nil||!strings.Contains(e.Error(),refusal){t.Fatal("named factory result mutation must refuse",e)}
                }else if e!=nil||proof==nil{t.Fatal("untouched named factory result with unrelated cleanup defer",e)}
                return
            }
            contract,e:=typedIROwnedLifecycleContractFor(p,x.owner,x.parentHas,"generated_method",nil);if e!=nil{t.Fatal(e)}
            retire,e:=typedIROwnedLifecycleContractFor(p,x.owner,x.close,"retire_idempotent",nil);if e!=nil{t.Fatal(e)}
            closed:=x.gate.Type.Scope().Lookup("Closed").(*types.Var)
            projected,e:=typedIRNeutralGuardedOwnerProjectionSourceFor(p,contract,retire,"closed","closeMu",closed,x.open,x.field,x.view,x.childHas)
            if e!=nil||projected==nil{t.Fatal("actual named original owner field source precondition",e)}
            proof,e:=typedIRNeutralProjectedOwnerNonNilSourceFor(p,projected,[]*types.Func{newView,x.lookup.Type.Scope().Lookup("NewLimited").(*types.Func)})
            if tc.deny{
                if e==nil||proof!=nil||!strings.Contains(e.Error(),refusal){t.Fatal("named owner result mutation must refuse",e)}
            }else if e!=nil||proof==nil{t.Fatal("untouched named owner result with unrelated cleanup defer",e)}
        })
    }
}


// A fresh owner must not be passed to an arbitrary receiver method before
// return. A precise one-assignment separate callback slot is a source-only
// storage exception, with no original callback invocation inferred.
func TestTypedIRProjectedHasNeutralOwnerCallbackStorage(t *testing.T){
    files,_:=typedIRProjectedHasNeutralFixture(t)
    const structure="    closed atomic.Bool\n"
    const ownerTail="    owner := &Owner{view:view}\n    return owner,nil"
    const storageTail="    store:=&CallbackStore{}\n    owner := &Owner{view:view,store:store}\n    if store!=nil {store.setCallback(owner.callback)}\n    return owner,nil"
    const storeType="\ntype CallbackStore struct{ callback func(int)(int,error) }\n"
    const normalSetter="func (s *CallbackStore) setCallback(fn func(int)(int,error)){s.callback=fn}\n"
    const normalCallback="func (o *Owner) callback(n int)(int,error){if o==nil||o.closed.Load()||o.store==nil{return 0,nil};return n,nil}\n"
    for _,tc:=range []struct{name,tail,declarations string;deny bool}{
        {"exact_noninvoking_storage",storageTail,normalSetter+normalCallback,false},
        {"direct_owner_mutator","    store:=&CallbackStore{}\n    owner := &Owner{view:view,store:store}\n    owner.clear()\n    return owner,nil",
            "func (o *Owner) clear(){*o=Owner{}}\n",true},
        {"invoking_setter",storageTail,"func (s *CallbackStore) setCallback(fn func(int)(int,error)){_,_=fn(0);s.callback=fn}\n"+normalCallback,true},
        {"whole_owner_callback_mutation",storageTail,normalSetter+"func (o *Owner) callback(n int)(int,error){*o=Owner{};return n,nil}\n",true},
        {"value_receiver_setter","    store:=CallbackStore{}\n    owner := &Owner{view:view,store:store}\n    store.setCallback(owner.callback)\n    return owner,nil",
            "func (s CallbackStore) setCallback(fn func(int)(int,error)){s.callback=fn}\nfunc (o *Owner) callback(n int)(int,error){if o==nil||o.closed.Load(){return 0,nil};return n,nil}\n",true},
        {"protected_closed_store",storageTail,normalSetter+"func (o *Owner) callback(n int)(int,error){o.closed.Store(true);return n,nil}\n",true},
    }{
        t.Run(tc.name,func(t *testing.T){
            mutated:=map[string]string{}
            for k,v:=range files{mutated[k]=v}
            gate:=mutated["gate/gate.go"]
            if strings.Count(gate,structure)!=1||strings.Count(gate,ownerTail)!=1{t.Fatal("different exact owner callback source anchors")}
            storeField:="    store *CallbackStore\n"
            if tc.name=="value_receiver_setter"{storeField="    store CallbackStore\n"}
            gate=strings.Replace(gate,structure,structure+storeField,1)
            mutated["gate/gate.go"]=strings.Replace(gate,ownerTail,tc.tail,1)+storeType+tc.declarations
            p:=typedIRProjectedHasNeutralLoad(t,mutated)
            x:=typedIRProjectedHasNeutralObjects(t,p)
            contract,e:=typedIROwnedLifecycleContractFor(p,x.owner,x.parentHas,"generated_method",nil);if e!=nil{t.Fatal(e)}
            retire,e:=typedIROwnedLifecycleContractFor(p,x.owner,x.close,"retire_idempotent",nil);if e!=nil{t.Fatal(e)}
            closed:=x.gate.Type.Scope().Lookup("Closed").(*types.Var)
            projected,e:=typedIRNeutralGuardedOwnerProjectionSourceFor(p,contract,retire,"closed","closeMu",closed,x.open,x.field,x.view,x.childHas)
            if e!=nil||projected==nil{t.Fatal("actual callback owner field source precondition",e)}
            factories:=[]*types.Func{x.lookup.Type.Scope().Lookup("New").(*types.Func),x.lookup.Type.Scope().Lookup("NewLimited").(*types.Func)}
            proof,e:=typedIRNeutralProjectedOwnerNonNilSourceFor(p,projected,factories)
            if tc.deny{
                if e==nil||proof!=nil||!strings.Contains(e.Error(),"unproved exact nonexecuting owner callback storage"){t.Fatal("unsupported owner callback/mutator must refuse",e)}
                if tc.name=="value_receiver_setter"&&!strings.Contains(e.Error(),"setter pointer receiver"){t.Fatal("value-copy setter must specifically refuse",e)}
                if tc.name=="protected_closed_store"&&!strings.Contains(e.Error(),"protected callback lifecycle field requires exact canonical checked Load"){t.Fatal("closed.Store must specifically refuse",e)}
            }else if e!=nil||proof==nil||proof.CallbackStorage==nil||proof.CallbackStorage.SetterOwnerField!="store"||proof.OwnershipAuthority{
                t.Fatal("actual exact checked noninvoking owner callback storage proof",e)
            }
        })
    }
}
