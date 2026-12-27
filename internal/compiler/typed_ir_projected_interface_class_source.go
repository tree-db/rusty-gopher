package compiler

// Neutral immutable class-field source custody only. A proved false
// source alternative is not a claim about an actual native owner.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRProjectedClassSourceReceipt struct{
    projection *typedIRProjectedInterfaceSourceReceipt
    discriminator, constructorFormal *types.Var
    initializer, guard IRSpan
    selected *types.Named
    selectedWhen bool
    needsIndependentLiveOwnerAdmission bool
}

type typedIRProjectedClassRoles struct{
    owner,child,selected,alternate *types.Named
}
func(r typedIRProjectedClassRoles) record(t types.Type)*types.Named{
    if t==nil{return nil}
    n,ok:=types.Unalias(t).(*types.Named)
    if ok&&(n==r.owner||n==r.child||n==r.selected||n==r.alternate){return n}
    return nil
}
func(r typedIRProjectedClassRoles) pointer(t types.Type)*types.Named{
    if t==nil{return nil}
    ptr,ok:=types.Unalias(t).(*types.Pointer)
    if !ok{return nil}
    return r.record(ptr.Elem())
}
// Only exact known nominal pointers are admitted as values. A
// containing aggregate, callable or nested pointer is never a grant.
func(r typedIRProjectedClassRoles) related(t types.Type)bool{
    seen:=map[types.Type]bool{}
    var visit func(types.Type)bool
    visit=func(t types.Type)bool{
        if t==nil{return false}
        t=types.Unalias(t)
        if r.record(t)!=nil{return true}
        if seen[t]{return false};seen[t]=true
        switch v:=t.(type){
        case *types.Named:return visit(v.Underlying())
        case *types.Pointer:return visit(v.Elem())
        case *types.Array:return visit(v.Elem())
        case *types.Slice:return visit(v.Elem())
        case *types.Map:return visit(v.Key())||visit(v.Elem())
        case *types.Chan:return visit(v.Elem())
        case *types.Struct:
            for j:=0;j<v.NumFields();j++{if visit(v.Field(j).Type()){return true}}
        case *types.Tuple:
            for j:=0;j<v.Len();j++{if visit(v.At(j).Type()){return true}}
        case *types.Signature:
            if v.Recv()!=nil&&visit(v.Recv().Type()){return true}
            return visit(v.Params())||visit(v.Results())
        case *types.Interface:
            for j:=0;j<v.NumMethods();j++{
                sig,_:=v.Method(j).Type().(*types.Signature)
                // Interface declaration receiver is not a stored
                // concrete pointer; inspect its callable arguments.
                if sig!=nil&&(visit(sig.Params())||visit(sig.Results())){return true}
            }
        }
        return false
    }
    return visit(t)
}
func typedIRProjectedClassSourceFor(p *IRProgram,q *typedIRInterfacePlanner,spec typedIRProjectedInterfaceSourceSpec,formal *types.Var)(*typedIRProjectedClassSourceReceipt,error){
    fail:=func(reason string)(*typedIRProjectedClassSourceReceipt,error){return nil,fmt.Errorf("unproved neutral projected class source: %s",reason)}
    receipt,e:=typedIRProjectedInterfaceSourceFor(p,q,spec)
    if e!=nil{return nil,e}
    b:=q.familyBindings
    parent,e:=typedIRProjectedInterfaceSourceFrame(p,b,spec.Wrapper);if e!=nil{return nil,e}
    lower,e:=typedIRProjectedInterfaceSourceFrame(p,b,spec.Factory);if e!=nil{return nil,e}
    roles:=typedIRProjectedClassRoles{
        owner:types.Unalias(parent.inst.Signature.Recv().Type()).(*types.Pointer).Elem().(*types.Named),
        child:types.Unalias(lower.inst.Signature.Recv().Type()).(*types.Pointer).Elem().(*types.Named),
        selected:spec.Selected,alternate:spec.Alternate,
    }
    pkg,_,decl,e:=typedIROwnedLifecycleSource(p,spec.Constructor);if e!=nil{return nil,e}
    if parent.pkg!=pkg||lower.pkg!=pkg||roles.owner.Obj().Pkg()!=pkg.Type||roles.child.Obj().Pkg()!=pkg.Type||roles.selected.Obj().Pkg()!=pkg.Type||roles.alternate.Obj().Pkg()!=pkg.Type{
        return fail("single exact checked local nominal source package")
    }
    sig,ok:=spec.Constructor.Type().(*types.Signature)
    if !ok||formal==nil||!types.Identical(formal.Type(),types.Typ[types.Bool])||!types.Identical(spec.AlternateFlag.Type(),formal.Type()){
        return fail("actual constructor boolean formal and class field")
    }
    formalIndex:=-1
    for j:=0;j<sig.Params().Len();j++{if sig.Params().At(j)==formal{formalIndex=j}}
    if formalIndex<0||spec.AlternateFlag.Exported()||spec.AlternateFlag.Embedded(){return fail("actual private constructor class formal")}
    ret:=decl.Body.List[0].(*ast.ReturnStmt)
    ownerAddress:=ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
    ownerLiteral:=ast.Unparen(ownerAddress.X).(*ast.CompositeLit)
    findKey:=func(lit *ast.CompositeLit,field *types.Var)(*ast.KeyValueExpr,error){
        var out *ast.KeyValueExpr
        for _,el:=range lit.Elts{
            kv,ok:=el.(*ast.KeyValueExpr);if !ok{return nil,fmt.Errorf("unproved keyed class construction")}
            id,ok:=ast.Unparen(kv.Key).(*ast.Ident)
            if !ok{return nil,fmt.Errorf("unproved class constructor field")}
            if pkg.Info.Uses[id]==field{if out!=nil{return nil,fmt.Errorf("duplicate class constructor field")};out=kv}
        }
        if out==nil{return nil,fmt.Errorf("missing actual class constructor field")}
        return out,nil
    }
    projected,e:=findKey(ownerLiteral,spec.Projection);if e!=nil{return nil,e}
    childAddress:=ast.Unparen(projected.Value).(*ast.UnaryExpr)
    childLiteral:=ast.Unparen(childAddress.X).(*ast.CompositeLit)
    initializer,e:=findKey(childLiteral,spec.AlternateFlag);if e!=nil{return nil,e}
    if !typedIROwnedLifecycleLocal(pkg.Info,initializer.Value,formal){return fail("actual immutable class initializer samples original formal")}
    guard:=lower.decl.Body.List[0].(*ast.IfStmt)
    selector:=ast.Unparen(guard.Cond).(*ast.SelectorExpr)
    // Only the actual class initialization and original discriminator
    // read may name that field anywhere in its checked source package.
    expectedField:=map[*ast.Ident]bool{ast.Unparen(initializer.Key).(*ast.Ident):true,selector.Sel:true}
    for _,file:=range pkg.Files{ast.Inspect(file,func(n ast.Node)bool{
        id,ok:=n.(*ast.Ident)
        if ok&&pkg.Info.Uses[id]==spec.AlternateFlag{
            if !expectedField[id]{expectedField[n.(*ast.Ident)]=false}else{delete(expectedField,id)}
        }
        return true
    })}
    if len(expectedField)!=0{return fail("additional or missing source class field use")}
    // The neutral factory already proves exact returned records and
    // method roots. Inspect the actual source families, not spelling.
    sourceMethods:=map[*types.Func]bool{}
    for _,n:=range []*types.Named{roles.selected,roles.alternate}{
        ms:=types.NewMethodSet(types.NewPointer(n))
        for j:=0;j<ms.Len();j++{
            sel:=ms.At(j);fn,ok:=sel.Obj().(*types.Func)
            if !ok||len(sel.Index())!=1||fn.Pkg()!=pkg.Type||fn.Origin()!=fn{return fail("actual direct candidate methods only")}
            mp,_,md,e:=typedIROwnedLifecycleSource(p,fn);if e!=nil{return nil,e}
            if mp!=pkg||len(md.Body.List)!=1{return fail("actual readonly scalar candidate method")}
            rr,ok:=md.Body.List[0].(*ast.ReturnStmt)
            if !ok||len(rr.Results)!=1{return fail("actual candidate scalar return")}
            t:=mp.Info.TypeOf(rr.Results[0]);if t==nil{return fail("missing actual candidate scalar result type")}
            basic,ok:=t.Underlying().(*types.Basic)
            if !ok||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString)==0{return fail("actual candidate ordinary scalar result")}
            readonly:=true
            ast.Inspect(rr,func(n ast.Node)bool{
                switch v:=n.(type){
                case *ast.CallExpr,*ast.FuncLit,*ast.CompositeLit,*ast.TypeAssertExpr,*ast.IndexExpr,*ast.IndexListExpr,*ast.SliceExpr,*ast.StarExpr:readonly=false
                case *ast.UnaryExpr:if v.Op==token.AND||v.Op==token.ARROW{readonly=false}
                }
                return readonly
            })
            if !readonly{return fail("unproved candidate source effect")}
            sourceMethods[fn]=true
        }
    }
    entry:=p.Function(p.Entry)
    if entry==nil||entry.Decl==nil||entry.Body!=entry.Decl.Body||p.SourcePackage(entry.Package)!=pkg{
        return fail("actual direct neutral entry caller")
    }
    // Source address and capture census is independent of the physical
    // IR use census. Only the four exact authorized pointer literals
    // may take an address of a related nominal carrier.
    addresses:=map[ast.Node]bool{ownerAddress:true,childAddress:true}
    for _,statement:=range []ast.Stmt{guard.Body.List[0],lower.decl.Body.List[1]}{
        ret:=statement.(*ast.ReturnStmt);addresses[ast.Unparen(ret.Results[0])]=true
    }
    for _,file:=range pkg.Files{
        unsafeUse:=false
        ast.Inspect(file,func(n ast.Node)bool{
            if unsafeUse{return false}
            switch v:=n.(type){
            case *ast.UnaryExpr:
                if v.Op==token.AND&&roles.related(pkg.Info.TypeOf(v.X))&&!addresses[v]{unsafeUse=true}
            case *ast.AssignStmt:
                for _,lhs:=range v.Lhs{if roles.record(pkg.Info.TypeOf(lhs))!=nil{unsafeUse=true}}
            case *ast.FuncLit:
                ast.Inspect(v.Body,func(n ast.Node)bool{
                    if e,ok:=n.(ast.Expr);ok&&roles.related(pkg.Info.TypeOf(e)){unsafeUse=true}
                    return !unsafeUse
                })
                return false
            }
            return !unsafeUse
        })
        if unsafeUse{return fail("source class carrier address, whole-record write or capture")}
    }
    for _,file:=range pkg.Files{for _,d:=range file.Decls{
        decl,ok:=d.(*ast.GenDecl)
        if !ok||decl.Tok!=token.VAR{continue}
        for _,row:=range decl.Specs{if values,ok:=row.(*ast.ValueSpec);ok{
            for _,id:=range values.Names{if obj,ok:=pkg.Info.Defs[id].(*types.Var);ok&&roles.related(obj.Type()){
                return fail("source related global carrier")
            }}
        }}
    }}
    // No unentered or other helper can acquire these nominal carrier
    // types. The initial proof does not cover indirect call routes.
    for _,file:=range pkg.Files{for _,d:=range file.Decls{
        f,ok:=d.(*ast.FuncDecl);if !ok{continue}
        fn,_:=pkg.Info.Defs[f.Name].(*types.Func)
        if f==entry.Decl||fn==spec.Constructor||fn==spec.Wrapper||fn==spec.Factory||sourceMethods[fn]{continue}
        if fn!=nil&&roles.related(fn.Type()){return fail("unentered related source declaration")}
        if f.Body==nil{continue}
        related:=false
        ast.Inspect(f.Body,func(n ast.Node)bool{
            if x,ok:=n.(ast.Expr);ok&&roles.related(pkg.Info.TypeOf(x)){related=true}
            return !related
        })
        if related{return fail("unentered source class carrier use")}
    }}
    ctorIDs:=b.Graph.byOrigin[spec.Constructor]
    if len(ctorIDs)!=1{return fail("actual unique constructor instance")}
    ctor:=p.Function(b.functions[ctorIDs[0]])
    if ctor==nil||ctor.Decl!=decl||ctor.Body!=decl.Body||ctor.Receiver!=0||ctor.Closure!=0||ctor.ManualAdapter!=0||
        len(ctor.Params)!=sig.Params().Len(){return fail("actual generated constructor frame")}
    if e:=verifyTypedIRFunction(p,ctor);e!=nil{return nil,e}
    cf:=&typedIRProjectedInterfaceFrame{program:p,frame:ctor,pkg:pkg,decl:decl}
    childIR,e:=cf.sourceOp(childAddress,IRComposite);if e!=nil{return nil,e}
    ownerIR,e:=cf.sourceOp(ownerAddress,IRComposite);if e!=nil{return nil,e}
    flagIR,e:=cf.actualSlot(initializer.Value,ctor.Params[formalIndex]);if e!=nil{return nil,e}
    keyed:=func(row typedIRArchivedOwnerProjectionActualInstr,n *types.Named,lit *ast.CompositeLit,field *types.Var)(IRValueID,bool){
        ptr:=types.NewPointer(n)
        if len(row.op.Inputs)!=len(row.op.CompositeKeys)||len(row.op.Inputs)!=len(lit.Elts)||len(row.op.Results)!=1||
            row.op.Symbol!=0||len(row.op.Places)!=0||
            !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,row.op.Type),ptr)||
            !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,ctor,row.op.Results[0]),ptr){return 0,false}
        record:=n.Underlying().(*types.Struct)
        var out IRValueID
        seen:=map[int]bool{}
        for j,key:=range row.op.CompositeKeys{
            if len(key)!=1||key[0]<0||key[0]>=record.NumFields()||seen[key[0]]{return 0,false}
            seen[key[0]]=true
            actual:=record.Field(key[0])
            kv,ok:=lit.Elts[j].(*ast.KeyValueExpr);if !ok{return 0,false}
            id,ok:=ast.Unparen(kv.Key).(*ast.Ident)
            if !ok||pkg.Info.Uses[id]!=actual||!typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,ctor,row.op.Inputs[j]),actual.Type()){return 0,false}
            if actual==field{if out!=0{return 0,false};out=row.op.Inputs[j]}
        }
        return out,out!=0
    }
    flag,ok:=keyed(childIR,roles.child,childLiteral,spec.AlternateFlag)
    child,ok2:=keyed(ownerIR,roles.owner,ownerLiteral,spec.Projection)
    if !ok||!ok2||flag!=flagIR.op.Results[0]||child!=childIR.op.Results[0]||
        flagIR.b!=childIR.b||childIR.b!=ownerIR.b||flagIR.i>=childIR.i||childIR.i>=ownerIR.i||
        !typedIRArchivedOwnerProjectionOneUse(ctor,flag,typedIRArchivedOwnerProjectionUse{childIR.b,childIR.i,"input",0})||
        !typedIRArchivedOwnerProjectionOneUse(ctor,child,typedIRArchivedOwnerProjectionUse{ownerIR.b,ownerIR.i,"input",0}){
        return fail("actual constructor class sample and fresh child-to-owner keyed value custody")
    }
    term:=ctor.Blocks[ownerIR.b].Term
    if term.Kind!=IRReturn||term.UseResultSlots||term.Span!=p.SpanNode(ret)||len(term.Inputs)!=1||term.Inputs[0]!=ownerIR.op.Results[0]||
        !typedIRArchivedOwnerProjectionOneUse(ctor,term.Inputs[0],typedIRArchivedOwnerProjectionUse{ownerIR.b,len(ctor.Blocks[ownerIR.b].Instrs),"term",0}){
        return fail("actual fresh owner constructor returns its original allocation")
    }
    scope:=typedIRProjectedClassIRScope{p:p,q:q,roles:roles,spec:spec,receipt:receipt,entry:entry,ctor:ctor,parent:parent.frame,lower:lower.frame,
        sourceMethods:sourceMethods,classFormal:formalIndex,child:childIR.op.Results[0],owner:ownerIR.op.Results[0]}
    if e=scope.audit();e!=nil{return nil,e}
    if e=p.checkSourceSnapshot();e!=nil{return nil,e}
    return &typedIRProjectedClassSourceReceipt{projection:receipt,discriminator:spec.AlternateFlag,constructorFormal:formal,
        initializer:p.SpanNode(initializer),guard:p.SpanNode(guard),selected:spec.Selected,selectedWhen:false,needsIndependentLiveOwnerAdmission:true},nil
}

type typedIRProjectedClassIRScope struct{
    p *IRProgram
    q *typedIRInterfacePlanner
    roles typedIRProjectedClassRoles
    spec typedIRProjectedInterfaceSourceSpec
    receipt *typedIRProjectedInterfaceSourceReceipt
    entry,ctor,parent,lower *IRFunction
    sourceMethods map[*types.Func]bool
    classFormal int
    child,owner IRValueID
}
func(s typedIRProjectedClassIRScope) audit()error{
    fail:=func(reason string)error{return fmt.Errorf("unproved projected class physical custody: %s",reason)}
    p,r:=s.p,s.roles
    for _,row:=range p.Symbols[1:]{if row.Global&&row.Kind==IRSymbolVar&&r.related(typedIRArchivedOwnerProjectionType(p,row.Type)){
        return fail("actual related global carrier")
    }}
    b:=s.q.familyBindings
    // Go creates a symbol-table row for every signature result, even
    // an anonymous direct return with no physical local storage. Admit
    // only this original constructor's inert result metadata, after
    // the actual fresh allocation/direct return receipt above.
    constructorSig,ok:=s.spec.Constructor.Type().(*types.Signature)
    constructorInstance:=b.Graph.Instance(s.ctor.Instance)
    if !ok||constructorSig.Results().Len()!=1||constructorInstance==nil||constructorInstance.Origin!=s.spec.Constructor||
        constructorInstance.Signature==nil||constructorInstance.Signature.Results().Len()!=1||len(s.ctor.Results)!=1{
        return fail("actual sole checked constructor result metadata")
    }
    resultObject:=constructorSig.Results().At(0)
    inertResult:=s.ctor.Results[0]
    if resultObject.Name()!=""||constructorInstance.Signature.Results().At(0)!=resultObject||
        inertResult==0||int(inertResult)>=len(p.Symbols)||b.locals[s.ctor.Instance][resultObject]!=inertResult||
        p.Symbols[inertResult].ID!=inertResult||p.Symbols[inertResult].Kind!=IRSymbolVar||
        p.Symbols[inertResult].Object!=resultObject||p.Symbols[inertResult].Name!=""||p.Symbols[inertResult].Global||
        r.pointer(typedIRArchivedOwnerProjectionType(p,p.Symbols[inertResult].Type))!=r.owner{
        return fail("actual original anonymous inert constructor result metadata")
    }
    for _,frame:=range p.Functions{
        if frame==nil||frame.Receiver==inertResult||frame.Symbol==inertResult||frame.RangeDeferOwner==inertResult{
            return fail("unproved constructor result metadata owner")
        }
        for _,id:=range append(append(append(append([]IRSymbolID(nil),frame.Locals...),frame.Params...),frame.Captures...),frame.CapturedCells...){
            if id==inertResult{return fail("constructor result metadata has storage or capture roster")}
        }
        if frame!=s.ctor{for _,id:=range frame.Results{if id==inertResult{return fail("constructor result metadata appears in another frame")}}}
        for _,place:=range frame.Places[1:]{if place.Symbol==inertResult{return fail("constructor result metadata has a physical place")}}
        for _,bb:=range frame.Blocks[1:]{
            if frame==s.ctor&&bb.Term.UseResultSlots{return fail("constructor result metadata has result-slot return")}
            for _,op:=range bb.Instrs{if op.Symbol==inertResult{return fail("constructor result metadata has a physical symbol operation")}}
        }
    }
    type point struct{block IRBlockID;index int;op IRInstr}
    for _,f:=range p.Functions{
        if f==nil{return fail("actual complete ordinary frame roster")}
        rows:=map[IRValueID]point{}
        for _,bb:=range f.Blocks[1:]{for at,i:=range bb.Instrs{for _,v:=range i.Results{
            if v==0||rows[v].block!=0{return fail("unique actual source value producer")}
            rows[v]=point{bb.ID,at,i}
        }}}
        // Only the measured ordinary immediate bound methods may carry
        // receiver-related callable type metadata. No function value
        // earns class custody merely by having a matching signature.
        immediateBound:=func(value IRValueID,def point,typ types.Type)bool{
            i:=def.op
            var target *IRFunction
            var origin *types.Func
            var role *types.Named
            if f==s.entry&&i.Symbol==s.parent.Symbol&&i.Instance==s.parent.Instance{
                target,origin,role=s.parent,s.spec.Wrapper,r.owner
            }else if f==s.parent&&i.Symbol==s.lower.Symbol&&i.Instance==s.lower.Instance{
                target,origin,role=s.lower,s.spec.Factory,r.child
            }else{return false}
            if !typedIRCheckedMethodInstructionShape(i)||i.Receiver!=IRReceiverPointer||len(i.FieldPath)!=0||
                i.Results[0]!=value||r.pointer(typedIRArchivedOwnerProjectionValueType(p,f,i.Inputs[0]))!=role{return false}
            receiver,ok:=rows[i.Inputs[0]]
            if !ok||receiver.block!=def.block||receiver.index>=def.index||receiver.op.Op!=IRLoad||
                receiver.op.Span!=i.Span||!typedIRArchivedOwnerProjectionOneUse(f,i.Inputs[0],typedIRArchivedOwnerProjectionUse{def.block,def.index,"input",0}){return false}
            uses:=typedIRArchivedOwnerProjectionUses(f,value)
            if len(uses)!=1||uses[0].kind!="callee"||uses[0].b!=def.block||uses[0].i<=def.index{return false}
            call:=f.Blocks[def.block].Instrs[uses[0].i]
            if call.Op!=IRCall||call.Callee!=value||call.Symbol!=0||call.Instance!=0||call.Receiver!=IRReceiverNone||
                call.Ellipsis||call.Spread||len(call.FieldPath)!=0||len(call.Places)!=0{return false}
            var source *ast.CallExpr
            count:=0
            ast.Inspect(f.Body,func(n ast.Node)bool{
                if _,ok:=n.(*ast.FuncLit);ok{return false}
                if c,ok:=n.(*ast.CallExpr);ok&&p.SpanNode(c)==call.Span&&p.SpanNode(c.Fun)==i.Span{source=c;count++}
                return true
            })
            if count!=1||source.Ellipsis.IsValid(){return false}
            selector,ok:=ast.Unparen(source.Fun).(*ast.SelectorExpr)
            if !ok{return false}
            pkg:=p.SourcePackage(f.Package)
            if pkg==nil||pkg.Info==nil{return false}
            selected:=pkg.Info.Selections[selector]
            ref,ok:=b.Graph.Resolve(f.Instance,source.Fun)
            inst:=b.Graph.Instance(target.Instance)
            if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Origin!=origin||ref.Instance!=target.Instance||
                ref.Selection!=selected||selected==nil||selected.Kind()!=types.MethodVal||selected.Obj()!=origin||
                ref.ReceiverMode!=typedIRPointerReceiver||len(ref.ReceiverPath)!=0||ref.ReceiverBase==nil||
                ast.Unparen(ref.ReceiverBase)!=ast.Unparen(selector.X)||inst==nil||inst.Origin!=origin||
                inst.Signature==nil||inst.Signature.Recv()==nil||ref.Signature==nil||ref.Signature.Variadic(){return false}
            if f==s.entry{
                base,ok:=ast.Unparen(selector.X).(*ast.Ident)
                if !ok||len(receiver.op.Places)!=1{return false}
                object,ok:=pkg.Info.Uses[base].(*types.Var)
                place:=f.Places[receiver.op.Places[0]]
                if !ok||place.Kind!=IRPlaceSymbol||place.Symbol==0||p.Symbols[place.Symbol].Object!=object||
                    b.locals[f.Instance][object]!=place.Symbol||p.Symbols[place.Symbol].Global{return false}
            }
            receiverType:=types.NewPointer(role)
            sig:=ref.Signature
            if !typedIRArchivedOwnerProjectionSame(ref.ReceiverType,receiverType)||
                !typedIRArchivedOwnerProjectionSame(ref.DeclaredReceiver,receiverType)||
                !typedIRArchivedOwnerProjectionSame(inst.Signature.Recv().Type(),receiverType)||
                !typedIRArchivedOwnerProjectionSame(sig,inst.Signature)||
                !typedIRArchivedOwnerProjectionSame(typ,sig)||
                !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,i.Type),sig)||
                !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,call.Type),sig)||
                len(call.Inputs)!=sig.Params().Len()||len(call.Results)!=sig.Results().Len(){return false}
            for j,v:=range call.Inputs{if !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,v),sig.Params().At(j).Type()){return false}}
            for j,v:=range call.Results{if !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,v),sig.Results().At(j).Type()){return false}}
            return true
        }
        var candidate *types.Named
        if f.Receiver!=0{
            candidate=r.pointer(typedIRArchivedOwnerProjectionType(p,p.Symbols[f.Receiver].Type))
            if candidate!=r.selected&&candidate!=r.alternate{candidate=nil}
        }
        var candidateProof *typedIRProjectedInterfaceAlternative
        if candidate==r.selected{candidateProof=&s.receipt.Selected}
        if candidate==r.alternate{candidateProof=&s.receipt.Alternate}
        knownFrame:=f==s.entry||f==s.ctor||f==s.parent||f==s.lower||candidateProof!=nil
        if f==s.ctor{for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
            switch op.Op{case IRLoad,IRConst,IRZero,IRComposite:default:return fail("unexpected constructor physical effect")}
        }}}
        if candidateProof!=nil{
            inst:=b.Graph.Instance(f.Instance)
            if inst==nil||!s.sourceMethods[inst.Origin]||f.Body==nil||len(f.Captures)!=0||len(f.CapturedCells)!=0||
                f.Closure!=0||f.ManualAdapter!=0{return fail("actual readonly original candidate method frame")}
            for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
                switch op.Op{
                case IRLoad,IRConst,IRUnary,IRBinary,IRConvert:
                default:return fail("unexpected candidate method physical effect")
                }
            }}
        }
        entryOwnerSource:=func(store IRInstr,slot IRSymbolID,producer point)bool{
            if f!=s.entry||f.Body==nil{return false}
            pkg:=p.SourcePackage(f.Package)
            if pkg==nil||pkg.Info==nil{return false}
            object,ok:=p.Symbols[slot].Object.(*types.Var)
            if !ok||b.locals[f.Instance][object]!=slot||p.Symbols[slot].Global{return false}
            matched:=0
            ast.Inspect(f.Body,func(n ast.Node)bool{
                if n==nil{return false}
                if _,ok:=n.(*ast.FuncLit);ok{return false}
                if p.SpanNode(n)!=store.Span{return true}
                var names []ast.Expr
                var values []ast.Expr
                var implicitZero bool
                switch x:=n.(type){
                case *ast.AssignStmt:
                    if x.Tok!=token.DEFINE&&x.Tok!=token.ASSIGN{return true}
                    names=x.Lhs;values=x.Rhs
                case *ast.ValueSpec:
                    for _,id:=range x.Names{names=append(names,id)}
                    values=x.Values;implicitZero=len(values)==0
                default:return true
                }
                for j,name:=range names{
                    id,ok:=ast.Unparen(name).(*ast.Ident)
                    if !ok||pkg.Info.Defs[id]!=object&&pkg.Info.Uses[id]!=object{continue}
                    if implicitZero{
                        if producer.op.Op==IRZero&&producer.op.Span==store.Span{matched++}
                        continue
                    }
                    // Each selected constructor has exactly one result;
                    // no source tuple expression can lend a different slot.
                    if len(names)!=len(values)||producer.op.Op!=IRCall{continue}
                    call,ok:=ast.Unparen(values[j]).(*ast.CallExpr)
                    if ok&&p.SpanNode(call)==producer.op.Span{matched++}
                }
                return true
            })
            return matched==1
        }
        ownerSlots:=map[IRSymbolID]int{}
        ownerDecls:=map[IRSymbolID]int{}
        ownerObjects:=map[*types.Var]IRSymbolID{}
        // A related symbol can be only the exact original receiver or
        // an ordinary entry-local owner handle, never a captured or
        // indirect class carrier.
        for _,symbol:=range append(append(append(append(append([]IRSymbolID(nil),f.Locals...),f.Params...),f.Results...),f.Captures...),f.CapturedCells...){
            if symbol==0||int(symbol)>=len(p.Symbols){return fail("actual frame symbol roster")}
            typ:=typedIRArchivedOwnerProjectionType(p,p.Symbols[symbol].Type)
            if !r.related(typ){continue}
            if f==s.ctor&&symbol==inertResult{continue}
            if f!=s.entry||r.pointer(typ)!=r.owner||p.Symbols[symbol].Global{return fail(fmt.Sprintf("unproved related local/parameter/capture: frame symbol=%d instance=%d related symbol=%d checked=%v",f.Symbol,f.Instance,symbol,typ))}
            obj,ok:=p.Symbols[symbol].Object.(*types.Var)
            if !ok||ownerObjects[obj]!=0{return fail("actual unique entry owner local object")}
            if _,duplicate:=ownerSlots[symbol];duplicate{return fail("captured or duplicate actual owner local")}
            ownerObjects[obj]=symbol;ownerSlots[symbol]=0;ownerDecls[symbol]=0
        }
        for _,id:=range append(append(append(append([]IRSymbolID(nil),f.Params...),f.Results...),f.Captures...),f.CapturedCells...){
            if _,ok:=ownerSlots[id];ok{return fail("non-private entry owner local")}
        }
        // Rejoin every actual field place to the checked field selection;
        // a direct record place may only be a dereference parent, never
        // a load, store, address or copied aggregate.
        type fieldUse struct{record *types.Named; field *types.Var}
        recordPlaces:=map[IRPlaceID]*types.Named{}
        wholeSlots:=map[IRPlaceID]bool{}
        fields:=map[IRPlaceID]fieldUse{}
        for _,place:=range f.Places[1:]{
            typ:=typedIRArchivedOwnerProjectionType(p,place.Type)
            direct,ptr:=r.record(typ),r.pointer(typ)
            if direct!=nil{
                if !knownFrame||place.Kind!=IRPlaceDeref||place.Parent!=0||place.Base==0||place.Symbol!=0||place.Index!=0||
                    r.pointer(typedIRArchivedOwnerProjectionValueType(p,f,place.Base))!=direct{return fail("whole record place is not an exact original pointer dereference")}
                recordPlaces[place.ID]=direct
            }else if ptr!=nil&&place.Kind==IRPlaceSymbol{
                if place.Parent!=0||place.Base!=0||place.Index!=0||place.Symbol==0||len(place.Field)!=0{return fail("actual whole pointer slot")}
                if place.Symbol!=f.Receiver{
                    if _,ok:=ownerSlots[place.Symbol];!ok||ptr!=r.owner{return fail("unproved whole related pointer slot")}
                }else if !(f==s.parent&&ptr==r.owner||f==s.lower&&ptr==r.child||candidateProof!=nil&&ptr==candidate){
                    return fail("unexpected nominal pointer receiver")
                }
                wholeSlots[place.ID]=true
            }else if r.related(typ)&&ptr==nil{return fail("unproved related aggregate place")}
        }
        pkg:=p.SourcePackage(f.Package)
        selectorFor:=func(span IRSpan,field *types.Var)bool{
            if pkg==nil||pkg.Info==nil||f.Body==nil{return false}
            count:=0
            ast.Inspect(f.Body,func(node ast.Node)bool{
                if _,ok:=node.(*ast.FuncLit);ok{return false}
                sel,ok:=node.(*ast.SelectorExpr)
                if ok&&p.SpanNode(sel)==span{
                    checked:=pkg.Info.Selections[sel]
                    if checked!=nil&&checked.Kind()==types.FieldVal&&checked.Obj()==field&&len(checked.Index())==1{count++}
                }
                return true
            })
            return count==1
        }
        for _,place:=range f.Places[1:]{
            typ:=typedIRArchivedOwnerProjectionType(p,place.Type)
            if record:=recordPlaces[place.Parent];record!=nil{
                shape:=record.Underlying().(*types.Struct)
                if place.Kind!=IRPlaceField||place.Base!=0||place.Symbol!=0||place.Index!=0||
                    len(place.Field)!=1||place.Field[0]<0||place.Field[0]>=shape.NumFields(){return fail("unproved related record field projection")}
                field:=shape.Field(place.Field[0])
                if !types.Identical(typ,field.Type())||!selectorFor(place.Span,field){return fail("actual exact source field selection")}
                if r.related(typ){
                    allowed:=record==r.owner&&field==s.spec.Projection&&f==s.parent||
                        candidateProof!=nil&&record==candidate&&field==candidateProof.ParentField
                    if !allowed||r.pointer(typ)!=r.child{return fail("unproved class pointer field exposure")}
                }else{
                    basic,ok:=typ.Underlying().(*types.Basic)
                    if !ok||basic.Info()&(types.IsBoolean|types.IsInteger|types.IsString)==0{return fail("unproved non-scalar related record field")}
                }
                fields[place.ID]=fieldUse{record,field}
            }else if r.pointer(typ)!=nil&&!wholeSlots[place.ID]{
                return fail("unproved related pointer place origin")
            }
        }
        for _,place:=range f.Places[1:]{
            if wholeSlots[place.Parent]||fields[place.Parent].field!=nil{return fail("additional class place ancestry")}
        }
        for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
            if op.Symbol!=0&&p.Symbols[op.Symbol].Kind==IRSymbolVar&&r.related(typedIRArchivedOwnerProjectionType(p,p.Symbols[op.Symbol].Type)){
                if _,ok:=ownerSlots[op.Symbol];!ok||op.Op!=IRDeclare||len(op.Inputs)!=0||len(op.Results)!=0||len(op.Places)!=0||
                    !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,op.Type),typedIRArchivedOwnerProjectionType(p,p.Symbols[op.Symbol].Type)){
                    return fail("unexpected class-related symbol write or operation")
                }
                ownerDecls[op.Symbol]++
            }
            for _,id:=range op.Places{
            if recordPlaces[id]!=nil{return fail("whole record copy/store/address")}
            if wholeSlots[id]{
                if len(op.Places)!=1||op.Op!=IRLoad&&op.Op!=IRStore{return fail("address or unknown related slot use")}
                if op.Op==IRStore{
                    symbol:=f.Places[id].Symbol
                    if _,ok:=ownerSlots[symbol];!ok||len(op.Inputs)!=1{return fail("related pointer replacement")}
                    ownerSlots[symbol]++
                    producer,defined:=rows[op.Inputs[0]]
                    if !defined||producer.op.Op!=IRZero&&(producer.op.Op!=IRCall||producer.op.Symbol!=s.ctor.Symbol||producer.op.Instance!=s.ctor.Instance){
                        return fail("unproved entry-owner pointer alias/store")
                    }
                    if !entryOwnerSource(op,symbol,producer){return fail("actual source owner initialization destination and corresponding RHS")}
                }
            }
            if field:=fields[id];field.field!=nil{
                if len(op.Places)!=1||op.Op!=IRLoad&&!(op.Op==IRStore&&f==s.entry&&field.record==r.owner&&field.field==s.spec.Closed&&len(op.Inputs)==1){
                    return fail("class carrier field write/address/escape")
                }
            }
        }}}
        for symbol,count:=range ownerSlots{if count!=1||ownerDecls[symbol]!=1{return fail("entry owner local must have one actual declaration and initialization")}}
        // Every actual related pointer result has one classified
        // consumer; values containing a related record/pointer in any
        // other aggregate or callable are conservatively refused.
        for _,value:=range f.Values[1:]{
            typ:=typedIRArchivedOwnerProjectionType(p,value.Type)
            role:=r.pointer(typ)
            if role==nil{
                if r.related(typ){
                    producer,defined:=rows[value.ID]
                    if defined&&immediateBound(value.ID,producer,typ){continue}
                    return fail(fmt.Sprintf("unproved related aggregate/callable value: frame symbol=%d instance=%d value=%d type=%d checked=%v defined=%t producer=%v span=%+v",f.Symbol,f.Instance,value.ID,value.Type,typ,defined,producer.op.Op,producer.op.Span))
                }
                continue
            }
            if !knownFrame{return fail("unproved related source frame")}
            def,ok:=rows[value.ID]
            uses:=typedIRArchivedOwnerProjectionUses(f,value.ID)
            if !ok||len(uses)!=1{return fail("actual related pointer must have one classified value use")}
            use:=uses[0]
            var consumer IRInstr
            if use.kind=="input"||use.kind=="callee"{consumer=f.Blocks[use.b].Instrs[use.i]}
            switch def.op.Op{
            case IRComposite:
                if f==s.ctor&&value.ID==s.child&&role==r.child{
                    if use.kind!="input"||consumer.Op!=IRComposite||len(consumer.Results)!=1||consumer.Results[0]!=s.owner{return fail("fresh child leaves constructor owner path")}
                }else if f==s.ctor&&value.ID==s.owner&&role==r.owner{
                    if use.kind!="term"||f.Blocks[use.b].Term.Kind!=IRReturn{return fail("fresh owner escapes constructor return")}
                }else if f==s.lower&&(role==r.selected||role==r.alternate){
                    want:=s.receipt.Selected.Box;if role==r.alternate{want=s.receipt.Alternate.Box}
                    if use.kind!="input"||consumer.Op!=IRBox||len(consumer.Results)!=1||consumer.Results[0]!=want{return fail("candidate leaves exact source alternative box")}
                }else{return fail("unknown related construction")}
            case IRZero,IRCall:
                if f!=s.entry||role!=r.owner||use.kind!="input"||consumer.Op!=IRStore||
                    len(consumer.Places)!=1||!wholeSlots[consumer.Places[0]]{return fail("unproved owner value initialization path")}
                if def.op.Op==IRZero&&!typedIRProjectedInterfaceValueZero(p,def.op,value.ID,types.NewPointer(r.owner)){
                    return fail("actual pure nil entry owner initialization")
                }
                if def.op.Op==IRCall{
                    if def.op.Symbol!=s.ctor.Symbol||def.op.Instance!=s.ctor.Instance||def.op.Callee!=0||len(def.op.Results)!=1||
                        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,def.op.Type),s.spec.Constructor.Type()){
                        return fail("unproved owner construction call")
                    }
                    found:=0
                    var sourceCall *ast.CallExpr
                    ast.Inspect(f.Body,func(n ast.Node)bool{
                        if _,ok:=n.(*ast.FuncLit);ok{return false}
                        call,ok:=n.(*ast.CallExpr)
                        if ok&&p.SpanNode(call)==def.op.Span{
                            ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
                            if ok&&ref.Kind==typedIRDirectFunction&&ref.Origin==s.spec.Constructor&&ref.Instance==s.ctor.Instance{found++;sourceCall=call}
                        }
                        return true
                    })
                    if found!=1||sourceCall==nil{return fail("unproved checked original owner construction call")}
                    // The discriminator is an actual checked source
                    // constant in this bounded neutral receipt. Do not
                    // infer its class from another same-typed argument.
                    pkg:=p.SourcePackage(f.Package)
                    if pkg==nil||pkg.Info==nil||sourceCall.Ellipsis.IsValid()||
                        len(sourceCall.Args)!=constructorSig.Params().Len()||len(def.op.Inputs)!=constructorSig.Params().Len()||
                        s.classFormal<0||s.classFormal>=len(sourceCall.Args){return fail("actual source constructor discriminator operand")}
                    for j,v:=range def.op.Inputs{if !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionValueType(p,f,v),constructorSig.Params().At(j).Type()){
                        return fail("actual checked owner constructor argument type")
                    }}
                    arg:=ast.Unparen(sourceCall.Args[s.classFormal])
                    checked,ok:=pkg.Info.Types[arg]
                    v:=def.op.Inputs[s.classFormal];sample,defined:=rows[v]
                    if !ok||checked.Value==nil||checked.Value.Kind()!=constant.Bool||!defined||
                        sample.block!=def.block||sample.index>=def.index||sample.op.Op!=IRConst||
                        len(sample.op.Results)!=1||sample.op.Results[0]!=v||len(sample.op.Inputs)!=0||len(sample.op.Places)!=0||sample.op.Symbol!=0||
                        !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,sample.op.Type),constructorSig.Params().At(s.classFormal).Type())||
                        sample.op.Constant==nil||sample.op.Constant.Kind()!=constant.Bool||constant.BoolVal(sample.op.Constant)!=constant.BoolVal(checked.Value)||
                        sample.op.Span!=p.SpanNode(arg)||!typedIRArchivedOwnerProjectionOneUse(f,v,typedIRArchivedOwnerProjectionUse{def.block,def.index,"input",0}){
                        return fail("actual original checked constructor discriminator operand")
                    }
                }
            case IRLoad:
                if len(def.op.Places)!=1||len(def.op.Results)!=1||len(def.op.Inputs)!=0||def.op.Symbol!=0||
                    !typedIRArchivedOwnerProjectionSame(typedIRArchivedOwnerProjectionType(p,def.op.Type),types.NewPointer(role))||
                    (!wholeSlots[def.op.Places[0]]&&fields[def.op.Places[0]].field==nil){
                    return fail("actual related pointer load custody")
                }
                switch use.kind{
                case "place_base":
                    if recordPlaces[use.place]!=role{return fail("unproved related pointer dereference")}
                case "input":
                    switch consumer.Op{
                    case IRIsNil:
                        if f!=s.parent||role!=r.owner{return fail("unproved related nil observation")}
                    case IRComposite:
                        if f!=s.lower||role!=r.child||len(consumer.Results)!=1{return fail("unproved retained child pointer")}
                        resultRole:=r.pointer(typedIRArchivedOwnerProjectionValueType(p,f,consumer.Results[0]))
                        if resultRole!=r.selected&&resultRole!=r.alternate{return fail("unproved related pointer recipient")}
                    case IRMethodRef:
                        if !(f==s.entry&&role==r.owner&&consumer.Symbol==s.parent.Symbol&&consumer.Instance==s.parent.Instance||
                            f==s.parent&&role==r.child&&consumer.Symbol==s.lower.Symbol&&consumer.Instance==s.lower.Instance)||
                            len(consumer.Results)!=1{return fail("unproved related method receiver")}
                        methodUses:=typedIRArchivedOwnerProjectionUses(f,consumer.Results[0])
                        if len(methodUses)!=1||methodUses[0].kind!="callee"||f.Blocks[methodUses[0].b].Instrs[methodUses[0].i].Op!=IRCall{
                            return fail("retained related bound method escape")
                        }
                    default:return fail("unproved related pointer recipient")
                    }
                default:return fail("unproved related pointer escape")
                }
            default:return fail("unproved related pointer producer")
            }
        }
    }
    return nil
}
