package compiler

// Final transaction join for the explicitly selected raw lexical and
// nil-observed ParseUint operation receipts. This leaf owns neither the
// manifest, native startup/effect representation, general stock member
// registry nor generated Rust emission. The final capsule binder must
// still revalidate its complete source, effect and actual observer census.

import (
    "fmt"
    "go/types"
    "sort"
)

func typedIRSelectedLexicalProviderRole(plan *typedIRDependencyCapsulePlan,path string)string{
    switch path{
    case "path/filepath":
        if plan!=nil&&plan.selectedLexicalExtendedPathRuntime(){return typedIRByteLexicalExtendedPathRuntimeRole}
        if plan!=nil&&plan.selectedLexicalExtendedPath(){return typedIRByteLexicalExtendedPathRole}
        return "stock_filepath_base_checked"
    case "strings":return "stock_strings_byte_lexical"
    case "strconv":return "stock_strconv_parse_uint"
    }
    return ""
}

// Additional plain-Go source graph inputs for this explicit checked
// scope. The five private dependencies are source inputs only; they
// have no selected supported members. The original internal/strconv
// checked source is independently rejoined to the existing native
// NumError source inventory and ParseUint delegate in its own proof.
// internal/bytealg is deliberately
// NOT a plain-Go graph node: its original foreign-containing inventory
// and canonical transitive dependency are authenticated separately by
// the actual selected IndexByte source proof.
func (plan *typedIRDependencyCapsulePlan) selectedLexicalPlainSourceOwner(o *typedIRDependencyCapsuleOwner)(bool,error){
    selected,err:=plan.checkedSelectedLexicalScope();if err!=nil{return false,err}
    if !selected{return false,nil}
    if o==nil||o.spec==nil{return false,fmt.Errorf("missing actual lexical source graph owner")}
    path:=o.spec.Path
    role:=typedIRSelectedLexicalProviderRole(plan,path)
    private:=false
    if role==""{
        switch path{
        case "internal/stringslite","internal/filepathlite","unicode","unicode/utf8","internal/strconv":private=true
        default:return false,nil
        }
    }
    fail:=func()(bool,error){return false,fmt.Errorf("different actual selected lexical plain-Go source owner: %s",path)}
    if !plan.localV5()||plan.owner(path)!=o||o.plan!=plan||plan.specs[path]!=o.spec||
        o.row==nil||!o.row.Standard||o.Package==nil||o.Package.Type==nil||
        o.Package.Type.Path()!=path||o.Export!=o.Package.Type{return fail()}
    if private{
        if o.spec.Role!="stock_inventory"||o.spec.Provider!="implementation_private"||
            o.Source!=nil||len(o.spec.Supported)!=0||len(o.supported)!=0{return fail()}
    }else if o.spec.Role!="stock_checked"||o.spec.Provider!=role||o.Source==nil||
        len(o.supported)==0||len(o.supported)!=len(o.spec.Supported){return fail()}
    if err:=o.revalidate();err!=nil{return false,err}
    if path!="strconv"&&path!="internal/strconv"{
        if err:=typedIRByteLexicalOwnerInventory(plan,o.Package.Type,path);err!=nil{return false,err}
    }
    // Numeric source candidates remain exact supported-empty private
    // ownership here; prepareOperationSourceGraph still checks every
    // selected physical file/role and canonical graph node. ParseUint's
    // independent source proof requires same actual inner inventory.
    return true,nil
}

type typedIRSelectedLexicalFinalScope struct{
    plan *typedIRDependencyCapsulePlan
    prepared *preparedTypedIRDependencyCapsules
    lexical *typedIRSelectedByteLexicalCalls
    parse *typedIRSelectedParseUintCalls
    stock *preparedTypedIRStock
    owners [3]*types.Package // filepath, strings, strconv; exact public operations only
    supported map[*types.Package][]types.Object
    metadata []types.Object // exact provider-owned NumError structural metadata only
}

func prepareTypedIRSelectedLexicalFinalScope(plan *typedIRDependencyCapsulePlan,r *preparedTypedIRDependencyCapsules)(*typedIRSelectedLexicalFinalScope,error){
    fail:=func()(*typedIRSelectedLexicalFinalScope,error){return nil,fmt.Errorf("different actual selected lexical/numeric final operation scope")}
    if plan==nil||r==nil||r.input==nil||r.input.plan!=plan{return fail()}
    selected,err:=plan.checkedSelectedLexicalScope();if err!=nil{return nil,err}
    if !selected{
        if r.lexical!=nil||r.parseUint!=nil{return fail()}
        return nil,nil
    }
    if !plan.localV5()||r.program==nil||r.planner==nil||r.planner.program!=r.program||
        r.planner.stock==nil||r.stockGraph==nil||r.bindings==nil||r.textErrors==nil||
        r.lexical==nil||r.parseUint==nil{return fail()}
    s,q:=r.planner.stock,r.planner
    l,u:=r.lexical,r.parseUint
    if l.extendedPath!=plan.selectedLexicalExtendedPath()||l.extendedRuntime!=plan.selectedLexicalExtendedPathRuntime()||
        l.extendedPath&&l.extendedRuntime!=(len(plan.manifest.ProviderObservers)!=0){return fail()}
    if !s.matches(r.program,q)||s.bindings!=r.bindings||
        l.stock!=s||u.stock!=s||l.graph!=r.stockGraph||u.graph!=r.stockGraph||
        u.constructors!=r.textErrors||u.mode!=typedIRSelectedParseUintNilObserved||
        u.native==nil||q.nativeNumError!=u.native||u.native.errorKey!=r.textErrors.errorMethod||
        u.parse==nil||u.parse!=u.native.parse||u.owner!=u.native.stock{return fail()}
    if err:=l.revalidate(s);err!=nil{return nil,err}
    if err:=u.revalidate(s);err!=nil{return nil,err}
    out:=&typedIRSelectedLexicalFinalScope{plan:plan,prepared:r,lexical:l,parse:u,stock:s,
        owners:[3]*types.Package{l.filepathOwner,l.stringsOwner,u.owner},
        supported:map[*types.Package][]types.Object{}}
    seenOwners:=map[*types.Package]bool{}
    for j,path:=range []string{"path/filepath","strings","strconv"}{
        owner:=out.owners[j]
        checked,err:=q.actualStockPackage(path);if err!=nil{return nil,err}
        o:=plan.owner(path)
        if owner==nil||owner!=checked||owner.Path()!=path||seenOwners[owner]||
            o==nil||o.Package==nil||o.Package.Type!=owner||o.Export!=owner||
            o.spec==nil||o.spec.Provider!=typedIRSelectedLexicalProviderRole(plan,path){return fail()}
        seenOwners[owner]=true
    }
    // Only exact actual physical operation proof objects, in canonical
    // member ordering. The independently checked schema fixes all
    // seven old lexical functions (or nine explicit expanded source-only
    // lexical functions) plus one ParseUint, no extra member or
    // supported-empty dummy operation.
    selectedOps:=typedIRByteLexicalOperationsForScope(l.extendedPath)
    if len(l.operations)!=len(selectedOps){return fail()}
    for _,op:=range selectedOps{
        o:=plan.owner(op.path)
        fn,_:=o.Package.Type.Scope().Lookup(op.name).(*types.Func)
        actual,ok:=l.operations[fn]
        if fn==nil||fn.Origin()!=fn||fn.Pkg()!=o.Package.Type||!ok||
            actual.path!=op.path||actual.name!=op.name||actual.role!=op.role||
            actual.kernel!=op.kernel||o.member(fn)==nil{return fail()}
        out.supported[fn.Pkg()]=append(out.supported[fn.Pkg()],fn)
    }
    no:=plan.owner("strconv")
    if u.parse.Pkg()!=u.owner||u.parse.Origin()!=u.parse||
        u.owner.Scope().Lookup("ParseUint")!=u.parse||no.member(u.parse)==nil{return fail()}
    out.supported[u.owner]=[]types.Object{u.parse}
    for _,owner:=range out.owners{
        o:=plan.owner(owner.Path())
        rows:=out.supported[owner]
        if len(rows)==0||len(rows)!=len(o.supported)||len(rows)!=len(o.spec.Supported){return fail()}
        sort.Slice(rows,func(i,j int)bool{return rows[i].Name()<rows[j].Name()})
    }
    // The native provider's exact actual type/method plan has already
    // been revalidated by u. These six canonical objects are structural
    // provider metadata, not declared supported runtime APIs and not
    // original generated carrier operations. Never admit ErrSyntax or
    // ErrRange as a direct retained stock member from their source proof.
    n:=u.native
    tn:=n.record.Obj()
    expected:=[]types.Object{tn,n.fields[0],n.fields[1],n.fields[2],n.errorMethod,n.unwrapMethod}
    if tn==nil||tn.Pkg()!=u.owner||tn!=u.owner.Scope().Lookup("NumError")||
        no.unsupported[tn]==nil||no.member(tn)!=nil||len(u.metadata)!=len(expected){return fail()}
    seen:=map[types.Object]bool{}
    for j,obj:=range expected{
        if typedIRImportOnlyAbsent(obj)||u.metadata[j]!=obj||obj.Pkg()!=u.owner||
            obj==u.parse||seen[obj]||no.member(obj)!=nil||
            (obj.Parent()==u.owner.Scope()&&obj!=tn){return fail()}
        seen[obj]=true
        out.metadata=append(out.metadata,obj)
    }
    return out,nil
}

func(s *typedIRSelectedLexicalFinalScope) matches(plan *typedIRDependencyCapsulePlan,r *preparedTypedIRDependencyCapsules)bool{
    return s!=nil&&plan!=nil&&r!=nil&&s.plan==plan&&s.prepared==r&&plan.selectedLexicalScope()&&
        s.stock!=nil&&s.lexical!=nil&&s.lexical.extendedPath==plan.selectedLexicalExtendedPath()&&
        s.lexical.extendedRuntime==plan.selectedLexicalExtendedPathRuntime()&&
        (!s.lexical.extendedPath||s.lexical.extendedRuntime==(len(plan.manifest.ProviderObservers)!=0))&&
        s.parse!=nil&&r.planner!=nil&&r.planner.stock==s.stock&&r.lexical==s.lexical&&r.parseUint==s.parse&&
        r.planner.nativeNumError==s.parse.native&&s.parse.constructors==r.textErrors&&
        s.lexical.stock==s.stock&&s.parse.stock==s.stock&&s.lexical.graph==r.stockGraph&&s.parse.graph==r.stockGraph
}

// Called only from the complete final member scanner. Return the
// actual selected supported objects, and a separate metadata-only
// exception list; the caller must not merge the exception into its
// manifest supported API set.
func(s *typedIRSelectedLexicalFinalScope) memberObjects(o *typedIRDependencyCapsuleOwner)(supported,metadata []types.Object,matched bool,err error){
    fail:=func()([]types.Object,[]types.Object,bool,error){return nil,nil,true,fmt.Errorf("different actual selected lexical/numeric member owner")}
    if s==nil||o==nil||o.spec==nil{return nil,nil,false,nil}
    role:=typedIRSelectedLexicalProviderRole(s.plan,o.spec.Path)
    if role==""||o.spec.Provider!=role{return nil,nil,false,nil}
    if !s.matches(s.plan,s.prepared)||s.plan.owner(o.spec.Path)!=o||
        o.Package==nil||o.Package.Type==nil||s.supported[o.Package.Type]==nil{return fail()}
    supported=append([]types.Object(nil),s.supported[o.Package.Type]...)
    if o.Package.Type==s.parse.owner{
        metadata=append([]types.Object(nil),s.metadata...)
    }
    return supported,metadata,true,nil
}

// Exact actual public stock owner addition to the old closed observer
// scope. Private lexical source dependencies and NumError cause
// declarations are not extra supported operation owners.
func(s *typedIRSelectedLexicalFinalScope) standardOwners()[]*types.Package{
    if s==nil{return nil}
    return append([]*types.Package(nil),s.owners[:]...)
}

// The enclosing final binder still has to match the genuine complete
// known provider census and separately approved owner role declaration.
// This returns actual pointer owners and their exact public operation/
// error-family source observation relation, never a granted manifest.
func(s *typedIRSelectedLexicalFinalScope) observerOwners(add func(string,*types.Package))([]typedIRImportOnlyProviderOwner,error){
    if s==nil||add==nil||!s.matches(s.plan,s.prepared)||
        s.parse.constructors==nil||s.parse.constructors.owner==nil||
        s.parse.constructors.owner.Path()!="errors"||s.parse.constructors.owner!=s.prepared.textErrors.owner{
        return nil,fmt.Errorf("different actual selected lexical/numeric provider observer scope")
    }
    for _,owner:=range s.owners[:2]{add("capsule.lexical",owner)}
    for _,owner:=range []*types.Package{s.parse.owner,s.parse.constructors.owner}{
        add("capsule.parse_uint",owner)
        add("interface.nativeNumError",owner) // actual previously known native provider pointer
    }
    return []typedIRImportOnlyProviderOwner{{"capsule.lexical",s.lexical},{"capsule.parse_uint",s.parse}},nil
}
