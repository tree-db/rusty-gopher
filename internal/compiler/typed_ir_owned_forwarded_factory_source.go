package compiler

// Checked forwarded interface-factory source only. This does not grant
// an implementation of the source's atomic guard, dynamic class exclusion,
// returned handle lifetime, hand lower, error identity, or concurrent use.
import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIROwnedForwardedFactoryCandidate struct {
    Declaration string `json:"declaration"`
    SourceABI string `json:"source_abi"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodySHA256 string `json:"body_sha256"`
    ForwardedDeclaration string `json:"forwarded_declaration"`
    ForwardedBodySHA256 string `json:"forwarded_body_sha256"`
    Field string `json:"field"`
    FieldOrdinal int `json:"field_ordinal"`
    ArgumentOrdinals []int `json:"argument_ordinals"`
    PublicInterface string `json:"public_interface"`
    LowerInterface string `json:"lower_interface"`
    Guard *typedIROwnedAtomicGuard `json:"source_guard"`
    Factory *typedIROwnedV11FactorySourceObservation `json:"factory_alternatives"`
    ForwardSpan IRSpan `json:"forward_span"`
    ForwardSHA256 string `json:"forward_sha256"`
    RootClassMethod typedIRDiagnosticDeclaration `json:"checked_root_class_method_source"`
    RootClassField typedIROwnedFactoryClassFieldReceipt `json:"checked_root_class_field"`
    FactoryChainSHA256 string `json:"factory_chain_sha256"`
    RootInput *typedIROwnedFactoryRootInputReceipt `json:"checked_root_input"`
    CandidateABI string `json:"candidate_abi"`
    AlternateGateProof []typedIROwnedFactoryAlternateReturnProof `json:"alternate_gate_proof"`
    NeedsIndependentOwnerGuard bool `json:"needs_independent_owner_guard"`
    NeedsIndependentFactoryAdmission bool `json:"needs_independent_factory_admission"`
    NeedsIndependentLiveParentChild bool `json:"needs_independent_live_parent_child"`
    NeedsIndependentErrorIdentity bool `json:"needs_independent_error_identity"`
}

func typedIROwnedForwardedFactorySourceFor(p *IRProgram, contract *typedIROwnedLifecycleContract, closed string, errorRoot, field *types.Var, lower *types.Func, rootInput typedIROwnedFactoryRootInputSpec)(*typedIROwnedForwardedFactoryCandidate,error){
    fail:=func(reason string)(*typedIROwnedForwardedFactoryCandidate,error){return nil,fmt.Errorf("unproved checked forwarded interface factory: %s",reason)}
    if p==nil||contract==nil||contract.Mode!="derive_owned_interface"||contract.Owner==nil||contract.Origin==nil||contract.Derived==nil||
        field==nil||field.Embedded()||field.Exported()||lower==nil||errorRoot==nil{return fail("exact selected source owner, child, field, lower and error root")}
    now,err:=typedIROwnedLifecycleContractFor(p,contract.Owner,contract.Origin,contract.Mode,contract.Derived)
    if err!=nil{return nil,err}
    if now.ABI!=contract.ABI||now.Declaration.decl!=contract.Declaration.decl||now.Declaration.BodySHA256!=contract.Declaration.BodySHA256{
        return fail("different checked contract")
    }
    pkg,file,decl,err:=typedIROwnedLifecycleSource(p,now.Origin)
    if err!=nil{return nil,err}
    sig:=now.Origin.Type().(*types.Signature)
    bytesType:=types.NewSlice(types.Typ[types.Uint8])
    if len(decl.Body.List)!=2||sig.Params().Len()!=2||sig.Results().Len()!=2||now.Interface==nil||
        !types.Identical(sig.Params().At(0).Type(),bytesType)||!types.Identical(sig.Params().At(1).Type(),bytesType){
        return fail("exact guard and direct byte bounds forwarding shape")
    }
    guard,err:=typedIROwnedLifecycleAtomicGuardFor(p,now,closed,errorRoot)
    if err!=nil{return nil,err}
    ret,ok:=decl.Body.List[1].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=2||!typedIROwnedLifecycleZero(pkg.Info,ret.Results[1],sig.Results().At(1).Type()){
        return fail("exact successful result and nil error")
    }
    call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2{return fail("one direct forwarded lower with two original arguments")}
    target,sel:=typedIROwnedFactoryTarget(pkg.Info,call)
    if target!=lower||sel==nil||target.Origin()!=target{return fail("different actual direct lower")}
    selected:=pkg.Info.Selections[sel]
    fieldExpr,ok:=ast.Unparen(sel.X).(*ast.SelectorExpr)
    if !ok||!typedIROwnedLifecycleLocal(pkg.Info,fieldExpr.X,sig.Recv()){return fail("different original receiver field path")}
    fieldSel:=pkg.Info.Selections[fieldExpr]
    st,ok:=now.Owner.Underlying().(*types.Struct)
    if !ok||fieldSel==nil||fieldSel.Kind()!=types.FieldVal||fieldSel.Obj()!=field||len(fieldSel.Index())!=1||
        !types.Identical(fieldSel.Recv(),sig.Recv().Type())||!types.Identical(pkg.Info.TypeOf(fieldExpr),field.Type()){
        return fail("different checked receiver field object")
    }
    idx:=fieldSel.Index()[0]
    if idx<0||idx>=st.NumFields()||st.Field(idx)!=field{return fail("different original owner field ordinal")}
    lsig,ok:=target.Type().(*types.Signature)
    if !ok||lsig.Recv()==nil||lsig.Variadic()||lsig.Params().Len()!=2||lsig.Results().Len()!=1||
        !types.Identical(lsig.Recv().Type(),field.Type())||selected==nil||selected.Kind()!=types.MethodVal||
        selected.Obj()!=target||len(selected.Index())!=1||!types.Identical(selected.Recv(),field.Type()){
        return fail("exact selected lower receiver and signature")
    }
    for j,arg:=range call.Args {
        if !types.Identical(lsig.Params().At(j).Type(),bytesType)||!typedIROwnedLifecycleLocal(pkg.Info,arg,sig.Params().At(j)){
            return fail("different ordered actual original byte bound formal")
        }
    }
    lowerResult:=lsig.Results().At(0).Type()
    publicResult:=sig.Results().At(0).Type()
    lowerIface,ok:=lowerResult.Underlying().(*types.Interface)
    if !ok||lowerIface.NumMethods()<=now.Interface.NumMethods()||!types.AssignableTo(lowerResult,publicResult)||
        !types.Identical(pkg.Info.TypeOf(call),lowerResult)||!types.Implements(types.NewPointer(now.Derived),lowerIface){
        return fail("exact wider checked lower interface assignable to public result")
    }
    lowerNode,err:=typedIROwnedFactoryNodeFor(p,lower)
    if err!=nil{return nil,err}
    factory,err:=typedIROwnedV11ObserveFactorySource(p,now.Origin,now.Derived)
    if err!=nil{return nil,err}
    if factory==nil||factory.Inventory==nil||factory.RootGate==nil||factory.Inventory.OwnershipAuthority||
        !factory.RequiresActualRuntimeRootClass||!factory.RequiresActualCursorLifetime||!factory.Inventory.RequiresRuntimeAlternativeExclusion{
        return fail("missing separate actual class/lifetime obligation")
    }
    coverage,err:=typedIROwnedFactoryAlternateGateCoverage(p,factory)
    if err!=nil{return nil,err}
    classSource,classField,err:=typedIROwnedFactoryRootClassMethodSource(p,factory)
    if err!=nil{return nil,err}
    rootProof,err:=typedIROwnedFactoryRootInputFor(p,factory,now.Origin,lower,rootInput,classSource.origin)
    if err!=nil{return nil,err}
    span:=p.Span(file,ret)
    sha,err:=typedIRManualMaintenanceRegionSHA(p,file,ret)
    if err!=nil{return nil,err}
    // The checked named result objects and actual assignability establish
    // the projection; no executable ABI is granted to extra methods of
    // the wider interface. The public method/selected child ABI remains
    // in the existing lifecycle contract.
    publicNamed,ok:=types.Unalias(publicResult).(*types.Named);if !ok{return fail("exact named public interface")}
    publicID,ok:=typedIROwnedLifecycleNominal(publicNamed);if !ok{return fail("exact public interface identity")}
    lowerNamed,ok:=types.Unalias(lowerResult).(*types.Named);if !ok{return fail("exact named lower interface")}
    lowerID,ok:=typedIROwnedLifecycleNominal(lowerNamed);if !ok||lowerID==publicID{return fail("exact distinct lower interface identity")}
    chain,err:=json.Marshal([]any{factory.Inventory.Declarations,factory.Inventory.Returns,factory.Inventory.Calls})
    if err!=nil{return nil,err}
    chainSHA:=typedIRManualDigest(chain)
    raw,err:=json.Marshal([]any{"go2rust-checked-forwarded-interface-factory-source/v6",now.ABI,guard.ABISHA256,
        lowerNode.row.ID,lowerNode.row.BodySHA256,idx,[]int{0,1},publicID,lowerID,
        factory.RootGate.Declaration.ID,factory.RootGate.Declaration.BodySHA256,factory.RootGate.RootMethod,
        factory.RootGate.GuardSHA256,factory.RootGate.RootParameter,factory.RootGate.ExcludedClass,factory.ExcludedClassValue,coverage,chainSHA,classSource.ID,classSource.GoSHA256,classSource.DeclarationSHA256,classSource.BodySHA256,classField,rootProof})
    if err!=nil{return nil,err}
    if err=p.checkSourceSnapshot();err!=nil{return nil,err}
    return &typedIROwnedForwardedFactoryCandidate{Declaration:now.Declaration.ID,SourceABI:now.ABI,
        DeclarationSHA256:now.Declaration.DeclarationSHA256,BodySHA256:now.Declaration.BodySHA256,
        ForwardedDeclaration:lowerNode.row.ID,ForwardedBodySHA256:lowerNode.row.BodySHA256,Field:field.Name(),FieldOrdinal:idx,
        ArgumentOrdinals:[]int{0,1},PublicInterface:publicID,
        LowerInterface:lowerID,Guard:guard,Factory:factory,
        ForwardSpan:span,ForwardSHA256:sha,RootClassMethod:classSource,RootClassField:classField,RootInput:rootProof,FactoryChainSHA256:chainSHA,CandidateABI:typedIRManualDigest(raw),AlternateGateProof:coverage,NeedsIndependentOwnerGuard:true,
        NeedsIndependentFactoryAdmission:true,NeedsIndependentLiveParentChild:true,NeedsIndependentErrorIdentity:true},nil
}

// Checked prior source class exclusion, not live root identity. Every
// alternate-return expression must be covered by the exact first gate
// through a direct tuple forwarding chain or an immutable local whose
// nonnil path is independently proved. No arbitrary interface value,
// indirect result, nested closure, or other alternate source is admitted.
type typedIROwnedFactoryAlternateReturnProof struct {
    Declaration string `json:"declaration"`
    ReturnSHA256 string `json:"return_sha256"`
    Kind string `json:"kind"`
    Target string `json:"target,omitempty"`
}

type typedIROwnedFactoryActualReturn struct {
    node typedIROwnedFactoryNode
    ret *ast.ReturnStmt
    row typedIROwnedFactoryReturn
}

func typedIROwnedFactoryAlternateGateCoverage(p *IRProgram,f *typedIROwnedV11FactorySourceObservation)([]typedIROwnedFactoryAlternateReturnProof,error){
    fail:=func(reason string)([]typedIROwnedFactoryAlternateReturnProof,error){return nil,fmt.Errorf("unproved complete original alternate gate source: %s",reason)}
    if p==nil||f==nil||f.Inventory==nil||f.RootGate==nil||f.Inventory.OwnershipAuthority||f.Inventory.NestedClosures!=0||
        len(f.Inventory.ConcreteAlternatives)!=2||!f.RootGate.RequiresIndependentRuntimeRootProof||f.ExcludedClassValue==""{return fail("exact closed two-class source roster and independent root gate")}
    alternate:=""
    for _,id:=range f.Inventory.ConcreteAlternatives{if id!=f.SelectedConcrete{if alternate!=""{return fail("unique alternate class")};alternate=id}}
    if alternate==""{return fail("actual distinct alternate class")}
    nodes:=map[string]typedIROwnedFactoryNode{}
    actual:=map[IRSpan]typedIROwnedFactoryActualReturn{}
    for _,row:=range f.Inventory.Declarations{
        if row.origin==nil||nodes[row.ID].origin!=nil{return fail("unique actual source chain declaration")}
        n,err:=typedIROwnedFactoryNodeFor(p,row.origin);if err!=nil{return nil,err}
        if n.row.ID!=row.ID||n.row.BodySHA256!=row.BodySHA256||n.decl!=row.decl{return fail("different actual source chain declaration")}
        // Returning a named result can permit a deferred call to change
        // the result after the checked return expression was evaluated.
        // We do not admit that result custody in this selected proof.
        sig,ok:=n.origin.Type().(*types.Signature);if !ok{return fail("actual selected forwarding signature")}
        for j:=0;j<sig.Results().Len();j++{if sig.Results().At(j).Name()!=""{return fail("unnamed forwarding result custody")}}
        nodes[row.ID]=n
        problem,async:=false,false
        ast.Inspect(n.decl.Body,func(v ast.Node)bool{
            switch v.(type){case *ast.GoStmt:async=true;return false;case *ast.FuncLit,*ast.DeferStmt:problem=true;return false}
            ret,ok:=v.(*ast.ReturnStmt);if !ok{return true}
            sp:=p.Span(n.file,ret)
            if sp.File==0||actual[sp].ret!=nil{problem=true;return false}
            actual[sp]=typedIROwnedFactoryActualReturn{node:n,ret:ret}
            return true
        })
        if async{return fail("actual forwarding chain without asynchronous calls")}
        if problem{return fail("unique nonnested actual source returns without deferred result effects")}
    }
    gate:=nodes[f.RootGate.Declaration.ID]
    if gate.origin==nil||gate.decl!=f.RootGate.Declaration.decl||gate.row.BodySHA256!=f.RootGate.Declaration.BodySHA256||
        len(gate.decl.Body.List)==0||p.Span(gate.file,gate.decl.Body.List[0])!=f.RootGate.Guard{return fail("exact first source root-class guard")}
    guardSHA,err:=typedIRManualMaintenanceRegionSHA(p,gate.file,gate.decl.Body.List[0])
    if err!=nil||guardSHA!=f.RootGate.GuardSHA256{return fail("exact checked first root guard digest")}
    tupleAlternate:=func(n typedIROwnedFactoryNode)bool{
        if n.origin==nil{return false}
        sig,ok:=n.origin.Type().(*types.Signature);if !ok||sig.Results().Len()!=2{return false}
        _,id,ok:=typedIROwnedFactoryConcrete(sig.Results().At(0).Type())
        return ok&&id==alternate&&types.Identical(sig.Results().At(1).Type(),types.Universe.Lookup("error").Type())
    }
    if !tupleAlternate(gate){return fail("root-gated helper returns exact alternate pointer/error tuple")}
    byID:=map[string][]typedIROwnedFactoryActualReturn{}
    ordered:=[]typedIROwnedFactoryActualReturn{}
    for _,row:=range f.Inventory.Returns{
        x,ok:=actual[row.Span]
        if !ok||x.node.row.ID!=row.Declaration||row.Kind=="opaque"{return fail("complete actual resolved return source roster")}
        switch row.Kind{
        case "nil","selected_forward","concrete","concrete_tuple":
        default:return fail("unknown actual source return kind")
        }
        if row.Concrete!=""&&row.Concrete!=alternate&&row.Concrete!=f.SelectedConcrete{return fail("different actual return class")}
        sha,e:=typedIRManualMaintenanceRegionSHA(p,x.node.file,x.ret);if e!=nil||sha!=row.SHA256{return fail("different actual return source digest")}
        x.row=row
        if row.Kind=="selected_forward"{
            if len(x.ret.Results)==0{return fail("missing actual direct forwarding return")}
            call,ok:=ast.Unparen(x.ret.Results[0]).(*ast.CallExpr)
            if !ok{return fail("actual direct forwarding return")}
            fn,_:=typedIROwnedFactoryTarget(x.node.pkg.Info,call)
            if nodes[row.Target].origin==nil||fn!=nodes[row.Target].origin{return fail("different actual direct forwarding target")}
        }
        delete(actual,row.Span)
        byID[row.Declaration]=append(byID[row.Declaration],x)
        ordered=append(ordered,x)
    }
    if len(actual)!=0{return fail("missing complete actual return inventory")}
    // Fixed point only over concrete pointer/error tuple helpers. A
    // direct tuple forward preserves the gated nil pointer and nil error;
    // it is not a conversion of typed nil to an interface.
    tupleForward:=func(x typedIROwnedFactoryActualReturn)string{
        if x.row.Kind!="concrete_tuple"||x.row.Concrete!=alternate||len(x.ret.Results)!=1||!tupleAlternate(x.node){return ""}
        call,ok:=ast.Unparen(x.ret.Results[0]).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid(){return ""}
        dst:=nodes[x.row.Target]
        fn,_:=typedIROwnedFactoryTarget(x.node.pkg.Info,call)
        if !tupleAlternate(dst)||fn!=dst.origin{return ""}
        return dst.row.ID
    }
    proved:=map[string]bool{gate.row.ID:true}
    for more:=true;more;{
        more=false
        for id,n:=range nodes{
            if proved[id]||!tupleAlternate(n)||len(byID[id])==0{continue}
            all,forward:=true,false
            for _,x:=range byID[id]{
                if x.row.Kind=="nil"{continue}
                to:=tupleForward(x)
                if to==""||!proved[to]{all=false;break};forward=true
            }
            if all&&forward{proved[id]=true;more=true}
        }
    }
    nonNilIdent:=func(info *types.Info,e ast.Expr,v *types.Var,op token.Token)*ast.Ident{
        b,ok:=ast.Unparen(e).(*ast.BinaryExpr);if !ok||b.Op!=op{return nil}
        pick:=func(a,b ast.Expr)*ast.Ident{
            id,ok:=ast.Unparen(a).(*ast.Ident)
            nilID,nilOK:=ast.Unparen(b).(*ast.Ident)
            if ok&&info.Uses[id]==v&&nilOK&&info.Uses[nilID]==types.Universe.Lookup("nil"){return id};return nil
        }
        if id:=pick(b.X,b.Y);id!=nil{return id};return pick(b.Y,b.X)
    }
    localProof:=func(x typedIROwnedFactoryActualReturn)(string,bool){
        if x.row.Kind!="concrete"||x.row.Concrete!=alternate||len(x.ret.Results)!=1{return "",false}
        sig:=x.node.origin.Type().(*types.Signature)
        if sig.Results().Len()!=1{return "",false}
        if _,ok:=sig.Results().At(0).Type().Underlying().(*types.Interface);!ok{return "",false}
        id,ok:=ast.Unparen(x.ret.Results[0]).(*ast.Ident);if !ok{return "",false}
        info:=x.node.pkg.Info
        object,ok:=info.Uses[id].(*types.Var);if !ok{return "",false}
        _,class,ok:=typedIROwnedFactoryConcrete(object.Type());if !ok||class!=alternate{return "",false}
        var bind *ast.AssignStmt
        var errVar *types.Var
        var guard *ast.IfStmt
        producer:=""
        ambiguous:=false
        ast.Inspect(x.node.decl.Body,func(n ast.Node)bool{
            switch v:=n.(type){
            case *ast.AssignStmt:
                if v.Tok!=token.DEFINE||len(v.Lhs)!=2||len(v.Rhs)!=1{return true}
                first,ok:=v.Lhs[0].(*ast.Ident);if !ok||info.Defs[first]!=object{return true}
                if bind!=nil{ambiguous=true;return false}
                second,ok:=v.Lhs[1].(*ast.Ident);if !ok{ambiguous=true;return false}
                errVar,ok=info.Defs[second].(*types.Var)
                call,callOK:=ast.Unparen(v.Rhs[0]).(*ast.CallExpr)
                if !ok||errVar==nil||!types.Identical(errVar.Type(),types.Universe.Lookup("error").Type())||!callOK||call.Ellipsis.IsValid(){ambiguous=true;return false}
                fn,_:=typedIROwnedFactoryTarget(info,call)
                for name,n:=range nodes{if n.origin==fn&&proved[name]{if producer!=""{ambiguous=true;return false};producer=name}}
                if producer==""{ambiguous=true;return false}
                bind=v
            case *ast.IfStmt:
                for _,stmt:=range v.Body.List{if stmt==x.ret{if guard!=nil{ambiguous=true;return false};guard=v}}
            }
            return true
        })
        if ambiguous||bind==nil||guard==nil||errVar==nil||guard.Else!=nil||
            (guard.Init!=nil&&guard.Init!=bind)||(guard.Init==nil&&bind.Pos()>=guard.Pos()){return "",false}
        var test *ast.Ident
        if len(guard.Body.List)==1&&guard.Body.List[0]==x.ret{
            test=nonNilIdent(info,guard.Cond,object,token.NEQ)
            if test==nil{b,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
                if !ok||b.Op!=token.LAND{return "",false}
                if nonNilIdent(info,b.X,errVar,token.EQL)!=nil{test=nonNilIdent(info,b.Y,object,token.NEQ)}else if nonNilIdent(info,b.Y,errVar,token.EQL)!=nil{test=nonNilIdent(info,b.X,object,token.NEQ)}
            }
        }else if guard.Init==bind&&len(guard.Body.List)==2&&guard.Body.List[1]==x.ret{
            b,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr);if !ok||b.Op!=token.LOR{return "",false}
            if nonNilIdent(info,b.X,errVar,token.NEQ)!=nil{test=nonNilIdent(info,b.Y,object,token.NEQ)}else if nonNilIdent(info,b.Y,errVar,token.NEQ)!=nil{test=nonNilIdent(info,b.X,object,token.NEQ)}
            inner,ok:=guard.Body.List[0].(*ast.IfStmt)
            if !ok||inner.Init!=nil||inner.Else!=nil||len(inner.Body.List)==0||nonNilIdent(info,inner.Cond,errVar,token.NEQ)==nil{return "",false}
            // The error-true branch exits by a direct selected concrete
            // return; intermediate statements are plain assignments, no
            // alternate control transfer or conditional fallthrough.
            for _,stmt:=range inner.Body.List[:len(inner.Body.List)-1]{
                a,ok:=stmt.(*ast.AssignStmt);if !ok||a.Tok!=token.ASSIGN{return "",false}
            }
            exit,ok:=inner.Body.List[len(inner.Body.List)-1].(*ast.ReturnStmt)
            if !ok||len(exit.Results)!=1{return "",false}
            _,class,ok:=typedIROwnedFactoryConcrete(info.TypeOf(exit.Results[0]))
            if !ok||class!=f.SelectedConcrete{return "",false}
        }else{return "",false}
        if test==nil||test==id{return "",false}
        count:=0
        for use,v:=range info.Uses{if v==object{if use!=test&&use!=id{return "",false};count++}}
        return producer,count==2
    }
    proofs:=[]typedIROwnedFactoryAlternateReturnProof{}
    for _,x:=range ordered{
        if x.row.Concrete!=alternate{continue}
        row:=typedIROwnedFactoryAlternateReturnProof{Declaration:x.row.Declaration,ReturnSHA256:x.row.SHA256}
        if x.row.Declaration==gate.row.ID{
            row.Kind="first_root_gate"
        }else if proved[x.row.Declaration]{
            row.Kind="concrete_tuple_gate_forward";row.Target=tupleForward(x)
            if row.Target==""{return fail("different actual gated tuple return")}
        }else{
            to,ok:=localProof(x);if !ok{return fail("alternate return not proved by exact gated helper and nonnil local source")}
            row.Kind="direct_gated_local_nonnil";row.Target=to
        }
        proofs=append(proofs,row)
    }
    if len(proofs)==0{return fail("actual alternate returns")}
    return proofs,nil
}

// The integer-returning root accessor is outside the interface-return
// forwarding inventory. Rejoin its actual checked source body directly
// from the same proved original guard, not a separately supplied name.
type typedIROwnedFactoryClassFieldReceipt struct {
    Owner string `json:"owner"`
    OwnerDeclarationSHA256 string `json:"owner_declaration_sha256"`
    Field string `json:"field"`
    Ordinal int `json:"ordinal"`
    Type string `json:"type"`
}
func typedIROwnedFactoryRootClassMethodSource(p *IRProgram,f *typedIROwnedV11FactorySourceObservation)(typedIRDiagnosticDeclaration,typedIROwnedFactoryClassFieldReceipt,error){
    fail:=func()(typedIRDiagnosticDeclaration,typedIROwnedFactoryClassFieldReceipt,error){return typedIRDiagnosticDeclaration{},typedIROwnedFactoryClassFieldReceipt{},fmt.Errorf("unproved checked original root class accessor source")}
    if p==nil||f==nil||f.RootGate==nil||f.RootGate.Declaration.origin==nil{return fail()}
    gate,err:=typedIROwnedFactoryNodeFor(p,f.RootGate.Declaration.origin);if err!=nil{return typedIRDiagnosticDeclaration{},typedIROwnedFactoryClassFieldReceipt{},err}
    if gate.row.ID!=f.RootGate.Declaration.ID||len(gate.decl.Body.List)==0||p.Span(gate.file,gate.decl.Body.List[0])!=f.RootGate.Guard{return fail()}
    stmt,ok:=gate.decl.Body.List[0].(*ast.IfStmt);if !ok{return fail()}
    bin,ok:=ast.Unparen(stmt.Cond).(*ast.BinaryExpr);if !ok||bin.Op!=token.NEQ{return fail()}
    call,ok:=ast.Unparen(bin.X).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=0{return fail()}
    target,sel:=typedIROwnedFactoryTarget(gate.pkg.Info,call);if target==nil||sel==nil{return fail()}
    getter,err:=typedIROwnedFactoryNodeFor(p,target);if err!=nil{return typedIRDiagnosticDeclaration{},typedIROwnedFactoryClassFieldReceipt{},err}
    if getter.row.ID!=f.RootGate.RootMethod||getter.row.origin!=target||getter.row.BodySHA256==""||
        !typedIRManualCanonicalDigest(getter.row.GoSHA256)||!typedIRManualCanonicalDigest(getter.row.DeclarationSHA256)||!typedIRManualCanonicalDigest(getter.row.BodySHA256){return fail()}
    // No transitive dependency is silently inferred from a method body
    // hash. This bounded class observer is one actual receiver field,
    // not a computed value, package constant, call, or opaque read.
    sig,ok:=target.Type().(*types.Signature)
    if !ok||sig.Recv()==nil||sig.Params().Len()!=0||sig.Results().Len()!=1||len(getter.decl.Body.List)!=1{return fail()}
    owner,ownerID,ok:=typedIROwnedFactoryConcrete(sig.Recv().Type())
    if !ok||owner.Obj().Pkg()!=getter.pkg.Type{return fail()}
    record,ok:=owner.Underlying().(*types.Struct);if !ok{return fail()}
    ret,ok:=getter.decl.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return fail()}
    fieldExpr,ok:=ast.Unparen(ret.Results[0]).(*ast.SelectorExpr)
    if !ok||!typedIROwnedLifecycleLocal(getter.pkg.Info,fieldExpr.X,sig.Recv()){return fail()}
    selection:=getter.pkg.Info.Selections[fieldExpr]
    if selection==nil||selection.Kind()!=types.FieldVal||len(selection.Index())!=1||
        !types.Identical(selection.Recv(),sig.Recv().Type()){return fail()}
    field,ok:=selection.Obj().(*types.Var);ordinal:=selection.Index()[0]
    if !ok||!field.IsField()||field.Embedded()||ordinal<0||ordinal>=record.NumFields()||record.Field(ordinal)!=field||
        getter.pkg.Info.Uses[fieldExpr.Sel]!=field||!types.Identical(getter.pkg.Info.TypeOf(fieldExpr),field.Type())||
        !types.Identical(field.Type(),sig.Results().At(0).Type()){return fail()}
    basic,ok:=field.Type().Underlying().(*types.Basic);if !ok||basic.Info()&types.IsInteger==0{return fail()}
    ownerSHA:=""
    for _,file:=range getter.pkg.Files{for _,decl:=range file.Decls{if g,ok:=decl.(*ast.GenDecl);ok{for _,raw:=range g.Specs{
        if ts,ok:=raw.(*ast.TypeSpec);ok&&getter.pkg.Info.Defs[ts.Name]==owner.Obj(){
            if ownerSHA!=""{return fail()}
            ownerSHA,err=typedIRManualMaintenanceRegionSHA(p,p.fileIDs[file],ts);if err!=nil{return typedIRDiagnosticDeclaration{},typedIROwnedFactoryClassFieldReceipt{},err}
        }
    }}}}
    if !typedIRManualCanonicalDigest(ownerSHA){return fail()}
    return getter.row,typedIROwnedFactoryClassFieldReceipt{Owner:ownerID,OwnerDeclarationSHA256:ownerSHA,Field:field.Name(),Ordinal:ordinal,
        Type:types.TypeString(field.Type(),func(p *types.Package)string{return p.Path()})},nil
}

// The caller independently selects the checked root field and optional
// checked loader declaration. Names are not recognized as semantic roles.
// A loader's exact source is custody, not proof of its runtime effects.
type typedIROwnedFactoryRootInputSpec struct {
    Field *types.Var
    Loader *types.Func
}
type typedIROwnedFactoryRootInputEdge struct {
    Call typedIROwnedFactoryCall `json:"call"`
    Kind string `json:"kind"`
    ArgumentSHA256 string `json:"root_argument_sha256,omitempty"`
    LoadCallSHA256 string `json:"load_call_sha256,omitempty"`
}
type typedIROwnedFactoryRootInputReceipt struct {
    Owner string `json:"owner"`
    Field string `json:"field"`
    FieldOrdinal int `json:"field_ordinal"`
    FieldType string `json:"field_type"`
    OwnerDeclarationSHA256 string `json:"owner_declaration_sha256"`
    Loader *typedIRDiagnosticDeclaration `json:"loader,omitempty"`
    Edges []typedIROwnedFactoryRootInputEdge `json:"edges"`
    NeedsIndependentRootLoadEffect bool `json:"needs_independent_root_load_effect"`
}

func typedIROwnedFactoryRootInputFor(p *IRProgram, f *typedIROwnedV11FactorySourceObservation, entry,lower *types.Func,spec typedIROwnedFactoryRootInputSpec,getter *types.Func)(*typedIROwnedFactoryRootInputReceipt,error){
    fail:=func(reason string)(*typedIROwnedFactoryRootInputReceipt,error){return nil,fmt.Errorf("unproved checked original factory root input: %s",reason)}
    if p==nil||f==nil||f.Inventory==nil||f.RootGate==nil||entry==nil||lower==nil||spec.Field==nil||getter==nil{return fail("actual root source roles")}
    ls,ok:=lower.Type().(*types.Signature);if !ok||ls.Recv()==nil{return fail("actual lower owner receiver")}
    owner,ownerID,ok:=typedIROwnedFactoryConcrete(ls.Recv().Type());if !ok{return fail("actual named lower owner")}
    st,ok:=owner.Underlying().(*types.Struct);if !ok{return fail("actual checked lower owner record")}
    ordinal:=-1
    for i:=0;i<st.NumFields();i++{if st.Field(i)==spec.Field{ordinal=i}}
    if ordinal<0||spec.Field.Embedded()||spec.Field.Pkg()!=owner.Obj().Pkg()||p.packageIDs[owner.Obj().Pkg()]==0{return fail("independently selected direct checked root field")}
    ownerPkg:=p.SourcePackage(p.packageIDs[owner.Obj().Pkg()]);if ownerPkg==nil||ownerPkg.Info==nil{return fail("actual owner source package")}
    ownerSHA:=""
    for _,file:=range ownerPkg.Files{for _,decl:=range file.Decls{if g,ok:=decl.(*ast.GenDecl);ok{for _,raw:=range g.Specs{if ts,ok:=raw.(*ast.TypeSpec);ok&&ownerPkg.Info.Defs[ts.Name]==owner.Obj(){if ownerSHA!=""{return fail("unique checked owner declaration")};var e error;ownerSHA,e=typedIRManualMaintenanceRegionSHA(p,p.fileIDs[file],ts);if e!=nil{return nil,e}}}}}}
    if ownerSHA==""{return fail("checked owner declaration source")}
    out:=&typedIROwnedFactoryRootInputReceipt{OwnerDeclarationSHA256:ownerSHA,Owner:ownerID,Field:spec.Field.Name(),FieldOrdinal:ordinal,FieldType:types.TypeString(spec.Field.Type(),func(p *types.Package)string{return p.Path()})}
    if spec.Loader!=nil{
        n,e:=typedIROwnedFactoryNodeFor(p,spec.Loader);if e!=nil{return nil,e}
        sig,ok:=spec.Loader.Type().(*types.Signature)
        if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ls.Recv().Type())||sig.Variadic()||sig.Params().Len()<2||sig.Results().Len()!=1||
            !types.Identical(sig.Results().At(0).Type(),types.Universe.Lookup("error").Type())||!types.Identical(sig.Params().At(1).Type(),spec.Field.Type()){return fail("actual checked root loader signature")}
        out.Loader=&n.row
        out.NeedsIndependentRootLoadEffect=true
    }
    nodes:=map[string]typedIROwnedFactoryNode{}
    byFunc:=map[*types.Func]string{}
    for _,row:=range f.Inventory.Declarations{
        if row.origin==nil||byFunc[row.origin]!=""{return fail("unique exact actual chain declaration")}
        n,e:=typedIROwnedFactoryNodeFor(p,row.origin);if e!=nil{return nil,e}
        if n.row.ID!=row.ID||n.row.BodySHA256!=row.BodySHA256||n.decl!=row.decl{return fail("different checked chain declaration")}
        sig:=row.origin.Type().(*types.Signature)
        if sig.Recv()==nil||(row.origin!=entry&&!types.Identical(sig.Recv().Type(),ls.Recv().Type())){return fail("one actual lower owner along forwarding chain")}
        nodes[row.ID]=n;byFunc[row.origin]=row.ID
    }
    if byFunc[entry]==""||byFunc[lower]==""||nodes[f.RootGate.Declaration.ID].origin==nil{return fail("complete actual root chain")}
    gate:=nodes[f.RootGate.Declaration.ID]
    gs:=gate.origin.Type().(*types.Signature)
    if f.RootGate.RootParameter<0||f.RootGate.RootParameter>=gs.Params().Len(){return fail("actual gate root parameter")}
    rootType:=gs.Params().At(f.RootGate.RootParameter).Type()
    address:=func(e ast.Expr)ast.Expr{
        if u,ok:=ast.Unparen(e).(*ast.UnaryExpr);ok&&u.Op==token.AND{return ast.Unparen(u.X)};return nil
    }
    rootField:=func(info *types.Info,e ast.Expr,recv *types.Var)bool{
        if e==nil{return false}
        sel,ok:=ast.Unparen(e).(*ast.SelectorExpr);if !ok||!typedIROwnedLifecycleLocal(info,sel.X,recv){return false}
        v:=info.Selections[sel]
        return v!=nil&&v.Kind()==types.FieldVal&&v.Obj()==spec.Field&&len(v.Index())==1&&v.Index()[0]==ordinal&&types.Identical(v.Recv(),recv.Type())&&types.Identical(info.TypeOf(sel),spec.Field.Type())
    }
    localID:=func(info *types.Info,e ast.Expr,v *types.Var)*ast.Ident{
        if e==nil{return nil}
        id,ok:=ast.Unparen(e).(*ast.Ident);if ok&&info.Uses[id]==v{return id};return nil
    }
    exactUses:=func(info *types.Info,v *types.Var,expected ...*ast.Ident)bool{
        set:=map[*ast.Ident]bool{}
        for _,id:=range expected{if id==nil||set[id]{return false};set[id]=true}
        for id,obj:=range info.Uses{if obj==v{if !set[id]{return false};delete(set,id)}}
        return len(set)==0
    }
    qualifiedFieldReads:=map[*ast.SelectorExpr]bool{}
    selectedMethodRefs:=map[*ast.SelectorExpr]bool{}
    checkedDirectMethodRefs:=map[*ast.SelectorExpr]bool{}
    loaded:=func(n typedIROwnedFactoryNode,call *ast.CallExpr,rootArg ast.Expr,recv *types.Var)(string,bool){
        if spec.Loader==nil||len(n.decl.Body.List)!=3{return "",false}
        info:=n.pkg.Info
        ds,ok:=n.decl.Body.List[0].(*ast.DeclStmt);if !ok{return "",false}
        gd,ok:=ds.Decl.(*ast.GenDecl);if !ok||gd.Tok!=token.VAR||len(gd.Specs)!=1{return "",false}
        vs,ok:=gd.Specs[0].(*ast.ValueSpec);if !ok||len(vs.Names)!=1||len(vs.Values)!=0||vs.Type==nil{return "",false}
        root,ok:=info.Defs[vs.Names[0]].(*types.Var);if !ok||!types.Identical(types.NewPointer(root.Type()),rootType){return "",false}
        rootUse:=localID(info,address(rootArg),root);if rootUse==nil{return "",false}
        iff,ok:=n.decl.Body.List[1].(*ast.IfStmt);if !ok||iff.Else!=nil||iff.Body==nil||len(iff.Body.List)!=1{return "",false}
        bind,ok:=iff.Init.(*ast.AssignStmt);if !ok||bind.Tok!=token.DEFINE||len(bind.Lhs)!=1||len(bind.Rhs)!=1{return "",false}
        errName,ok:=bind.Lhs[0].(*ast.Ident);if !ok{return "",false}
        errVar,ok:=info.Defs[errName].(*types.Var);if !ok||!types.Identical(errVar.Type(),types.Universe.Lookup("error").Type()){return "",false}
        lc,ok:=ast.Unparen(bind.Rhs[0]).(*ast.CallExpr);if !ok||lc.Ellipsis.IsValid(){return "",false}
        fn,sel:=typedIROwnedFactoryTarget(info,lc)
        if fn!=spec.Loader||sel==nil||!typedIROwnedLifecycleLocal(info,sel.X,recv){return "",false}
        sig:=fn.Type().(*types.Signature)
        if len(lc.Args)!=sig.Params().Len()||len(lc.Args)<2||!types.Identical(sig.Params().At(0).Type(),rootType){return "",false}
        output:=localID(info,address(lc.Args[0]),root)
        if output==nil||!rootField(info,lc.Args[1],recv)||!exactUses(info,root,output,rootUse){return "",false}
        qualifiedFieldReads[ast.Unparen(lc.Args[1]).(*ast.SelectorExpr)]=true
        // The narrowly selected loader's remaining arguments must be
        // checked constant booleans, not arbitrary additional effects.
        for i,a:=range lc.Args[2:]{v:=info.Types[a];if v.Value==nil||v.Value.Kind()!=constant.Bool||!constant.BoolVal(v.Value)||!types.Identical(sig.Params().At(i+2).Type(),types.Typ[types.Bool]){return "",false}}
        cmp,ok:=ast.Unparen(iff.Cond).(*ast.BinaryExpr);if !ok||cmp.Op!=token.NEQ{return "",false}
        check:=localID(info,cmp.X,errVar)
        if check==nil||!typedIROwnedLifecycleZero(info,cmp.Y,errVar.Type()){return "",false}
        r,ok:=iff.Body.List[0].(*ast.ReturnStmt);if !ok||len(r.Results)!=2||!typedIROwnedLifecycleZero(info,r.Results[0],gs.Results().At(0).Type())||!exactUses(info,errVar,check,localID(info,r.Results[1],errVar)){return "",false}
        ret,ok:=n.decl.Body.List[2].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1||ast.Unparen(ret.Results[0])!=call{return "",false}
        sha,e:=typedIRManualMaintenanceRegionSHA(p,n.file,lc)
        if e!=nil{return "",false}
        checkedDirectMethodRefs[sel]=true
        return sha,true
    }
    selectedRole:=func(fn *types.Func)bool{return fn!=nil&&(byFunc[fn.Origin()]!=""||(spec.Loader!=nil&&fn.Origin()==spec.Loader))}
    collectRef:=func(info *types.Info,sel *ast.SelectorExpr)bool{
        use,_:=info.Uses[sel.Sel].(*types.Func)
        selection:=info.Selections[sel]
        var fn *types.Func
        if selection!=nil{fn,_=selection.Obj().(*types.Func)}
        if selectedRole(use)||selectedRole(fn){
            if selection==nil||use==nil||fn==nil||use.Origin()!=fn.Origin(){return false}
            selectedMethodRefs[sel]=true
        }
        return true
    }
    // Only forwarding ancestors of the gate must preserve their exact
    // receiver and root operand corridor. Other selected construction
    // helpers may retain the owner in the returned handle; their effects
    // remain separately unadmitted.
    ancestors:=map[string]bool{gate.row.ID:true}
    for more:=true;more;{more=false;for _,edge:=range f.Inventory.Calls{if ancestors[edge.Target]&&!ancestors[edge.Declaration]{ancestors[edge.Declaration]=true;more=true}}}
    delete(ancestors,gate.row.ID)
    census:=map[IRSpan]typedIROwnedFactoryRootInputEdge{}
    actualFieldReads:=map[*ast.SelectorExpr]bool{}
    unprovedReceiverSelections:=map[*ast.SelectorExpr]bool{}
    gateCalls,entryCalls:=0,0
    addresses:=map[*ast.UnaryExpr]bool{}
    rootArguments:=map[*ast.UnaryExpr]bool{}
    for _,n:=range nodes{
        sig:=n.origin.Type().(*types.Signature);recv:=sig.Recv();info:=n.pkg.Info
        problem:=""
        strict:=ancestors[n.row.ID]&&n.origin!=entry
        allowedReceiverUses:=map[*ast.Ident]bool{}
        if strict{ast.Inspect(n.decl.Body,func(x ast.Node)bool{
            if sel,ok:=x.(*ast.SelectorExpr);ok{if id:=localID(info,sel.X,recv);id!=nil{
                allowedReceiverUses[id]=true
                if !rootField(info,sel,recv){unprovedReceiverSelections[sel]=true}
            }}
            return true
        })}
        ast.Inspect(n.decl.Body,func(x ast.Node)bool{
            if problem!=""{return false}
            // No direct replacement, address-taking, or root-field store
            // in this source corridor. Other dynamic owner/loader effects
            // remain explicitly outside the source-only receipt.
            invalidWrite:=func(e ast.Expr)bool{
                if typedIROwnedLifecycleLocal(info,e,recv){return true}
                found:=false
                ast.Inspect(e,func(z ast.Node)bool{
                    if sel,ok:=z.(*ast.SelectorExpr);ok{
                        if rootField(info,sel,recv){found=true}
                        // An owner-typed field write can traverse an alias
                        // to the original receiver, even when it does not
                        // start with its direct source identifier.
                        if strict&&info.TypeOf(sel.X)!=nil&&(types.Identical(info.TypeOf(sel.X),recv.Type())||types.Identical(info.TypeOf(sel.X),owner)){found=true}
                    }
                    return !found
                })
                return found
            }
            if sel,ok:=x.(*ast.SelectorExpr);ok&&!collectRef(info,sel){problem="different actual selected method reference identity";return false}
            if strict{
                if id,ok:=x.(*ast.Ident);ok&&info.Uses[id]==recv&&!allowedReceiverUses[id]{problem="unproved lower receiver alias or escape";return false}
                if sel,ok:=x.(*ast.SelectorExpr);ok&&rootField(info,sel,recv){actualFieldReads[sel]=true}
            }
            if n.origin!=entry{
                switch v:=x.(type){
                case *ast.AssignStmt:for _,e:=range v.Lhs{if invalidWrite(e){problem="changed lower receiver/root field";return false}}
                case *ast.IncDecStmt:if invalidWrite(v.X){problem="changed lower receiver/root field";return false}
                case *ast.RangeStmt:if v.Tok==token.ASSIGN&&((v.Key!=nil&&invalidWrite(v.Key))||(v.Value!=nil&&invalidWrite(v.Value))){problem="changed lower receiver/root field";return false}
                case *ast.UnaryExpr:if v.Op==token.AND{if typedIROwnedLifecycleLocal(info,v.X,recv){problem="address of lower receiver";return false};if rootField(info,v.X,recv){addresses[v]=true}}
                }
            }
            call,ok:=x.(*ast.CallExpr);if !ok{return true}
            target,sel:=typedIROwnedFactoryTarget(info,call);dst:=byFunc[target]
            if dst==""{return true}
            if sel==nil||call.Ellipsis.IsValid(){problem="direct actual forwarding call";return false}
            sha,e:=typedIRManualMaintenanceRegionSHA(p,n.file,call);if e!=nil{problem=e.Error();return false}
            span:=p.Span(n.file,call)
            row:=typedIROwnedFactoryRootInputEdge{Call:typedIROwnedFactoryCall{Declaration:n.row.ID,Target:dst,Span:span,SHA256:sha},Kind:"same_receiver"}
            row.Call.ReceiverField,_=typedIROwnedFactoryField(info,sel.X,n.origin)
            if n.origin==entry{
                if target!=lower||row.Call.ReceiverField==""{problem="different actual owner forwarding edge";return false}
                row.Kind="owner_field";entryCalls++
            }else if !typedIROwnedLifecycleLocal(info,sel.X,recv){problem="different actual lower receiver";return false}
            if dst==gate.row.ID{
                i:=f.RootGate.RootParameter
                if i>=len(call.Args)||!types.Identical(info.TypeOf(call.Args[i]),rootType){problem="actual gate root argument";return false}
                arg:=call.Args[i]
                if spec.Loader==nil{
                    if !rootField(info,arg,recv)&&!rootField(info,address(arg),recv){problem="different checked direct root field";return false}
                    row.Kind="direct_root_field"
                    fieldExpr:=ast.Unparen(arg);if address(arg)!=nil{fieldExpr=address(arg)}
                    qualifiedFieldReads[fieldExpr.(*ast.SelectorExpr)]=true
                    if addr,ok:=ast.Unparen(arg).(*ast.UnaryExpr);ok&&addr.Op==token.AND{rootArguments[addr]=true}
                }else{
                    loadSHA,ok:=loaded(n,call,arg,recv);if !ok{problem="different checked root loader corridor";return false}
                    row.Kind="loaded_root_field";row.LoadCallSHA256=loadSHA
                }
                row.ArgumentSHA256,e=typedIRManualMaintenanceRegionSHA(p,n.file,arg);if e!=nil{problem=e.Error();return false}
                gateCalls++
            }
            if span.File==0||census[span].Call.Target!=""{problem="unique actual forwarding span";return false}
            census[span]=row
            checkedDirectMethodRefs[sel]=true
            return true
        })
        if problem!=""{return fail(problem)}
    }
    // Both source-digest-bound dependencies are outside the forwarding
    // inventory. Census their references only; never add call edges or
    // give the loader/observer another forwarding capability.
    for _,origin:=range []*types.Func{getter,spec.Loader}{
        if origin==nil{continue}
        n,e:=typedIROwnedFactoryNodeFor(p,origin);if e!=nil{return nil,e}
        problem,async:=false,false
        ast.Inspect(n.decl.Body,func(x ast.Node)bool{
            if problem||async{return false}
            if _,ok:=x.(*ast.GoStmt);ok{async=true;return false}
            if sel,ok:=x.(*ast.SelectorExpr);ok&&!collectRef(n.pkg.Info,sel){problem=true}
            return !problem
        })
        if async{return fail("actual root dependency without asynchronous calls")}
        if problem{return fail("different actual selected method reference identity")}
    }
    // Every actual source reference to a selected factory or root
    // loader method object must be its validated direct call selector.
    // A method value/expression can otherwise bypass a direct call census
    // while the valid direct gate site remains present.
    if len(selectedMethodRefs)!=len(checkedDirectMethodRefs){return fail("unproved selected factory method reference")}
    for ref:=range selectedMethodRefs{if !checkedDirectMethodRefs[ref]{return fail("unproved selected factory method reference")}}
    // No arbitrary direct method can clear a strict receiver use. Only
    // an independently validated existing forwarding edge or the exact
    // selected loader has the actual source role required here.
    for sel:=range checkedDirectMethodRefs{delete(unprovedReceiverSelections,sel)}
    if len(unprovedReceiverSelections)!=0{return fail("unproved receiver-derived field or method access in gate corridor")}
    if len(actualFieldReads)!=len(qualifiedFieldReads){return fail("unproved direct root field use in gate corridor")}
    for a:=range actualFieldReads{if !qualifiedFieldReads[a]{return fail("unproved direct root field use in gate corridor")}}
    if len(addresses)!=len(rootArguments){return fail("unproved direct root field address use")}
    for a:=range addresses{if !rootArguments[a]{return fail("unproved direct root field address use")}}
    if entryCalls!=1||gateCalls==0||len(census)!=len(f.Inventory.Calls){return fail("complete actual root input edge roster")}
    for _,edge:=range f.Inventory.Calls{
        row,ok:=census[edge.Span];if !ok||row.Call!=edge{return fail("different actual forwarding call inventory")}
        out.Edges=append(out.Edges,row);delete(census,edge.Span)
    }
    if len(census)!=0{return fail("unrecorded actual forwarding call")}
    return out,nil
}
