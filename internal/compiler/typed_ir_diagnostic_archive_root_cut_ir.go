package compiler

// Private checked root-cut method input only. The direct cut target
// declarations remain actual checked source objects, not fake bodies,
// manual adapters or stock providers. A disposable root can be locally
// lowered while every cut remains deliberately unexpanded.
import (
    "bytes"
    "fmt"
    "reflect"
    "go/ast"
    "go/token"
    "go/types"
)

type typedIRArchiveRootCutCall struct{
    call *ast.CallExpr
    site typedIRArchiveDiagnosticFocusedCall
    target *typedIRArchiveFocusDecl
}
type typedIRArchiveRootCutField struct{
    expr *ast.SelectorExpr
    field *types.Var
    ordinal int
    receiver *typedIRArchiveReceiverFieldSource
    base types.Type
}
type typedIRArchiveRootCutAlias struct{
    local *types.Var
    index *ast.IndexExpr
    address *ast.UnaryExpr
    assign *ast.AssignStmt
}
type typedIRArchiveFocusRootCutPlan struct{
    root *typedIRArchiveFocusDecl
    focus *typedIRArchiveDiagnosticFocusedCalls
    targets map[*types.Func]*typedIRArchiveFocusDecl
    calls map[*ast.CallExpr]typedIRArchiveRootCutCall
    fields map[*ast.SelectorExpr]typedIRArchiveRootCutField
    alias *typedIRArchiveRootCutAlias
    readIndexes map[*ast.IndexExpr]bool
    errorReads map[*ast.SelectorExpr]typedIRArchiveRootCutErrorSource
    sameOwnerErrorReads map[*ast.Ident]typedIRArchiveRootCutSameOwnerErrorSource
    scalarReads map[*ast.SelectorExpr]typedIRRootCutImportedScalarRead
    descriptor *typedIRArchiveRootDescriptorSource // explicit operation-checked no-cut descriptor only
    metadata *typedIRArchiveRootMetadataSource // explicit caller-owned opaque metadata, source/IR only
    bytesEqual map[*ast.CallExpr]*typedIRArchiveRootCutBytesEqualSource // exact canonical stock call source/IR only
    callbacks map[*ast.CallExpr]*typedIRArchiveRootCutCallbackSource // exact caller-owned function formal, local IR only
    loops map[ast.Stmt]*typedIRArchiveRootCutLoopSource // checked loop-control source/IR only
    structured bool // independently checked bounded structured counted tuple root
    structuredContinue bool // explicit continue-only nested terminal region, no stock grant
}

// Bound the actual represented checked Go type graph before the
// ordinary TypeID interner can recursively materialize layout. This
// is independent of text-display budgets and not a runtime/layout grant.
func typedIRArchiveRootCutTypeExtent(typesToCheck []types.Type)error{
    seen:=map[types.Type]bool{}
    fields:=0
    var visit func(types.Type,int)error
    visit=func(t types.Type,depth int)error{
        if t==nil{return fmt.Errorf("missing checked root-cut type")}
        t=types.Unalias(t)
        if seen[t]{return nil}
        if depth>128||len(seen)>=4096{return fmt.Errorf("focused root-cut type extent exceeds bound")}
        seen[t]=true
        child:=func(t types.Type)error{return visit(t,depth+1)}
        tuple:=func(t *types.Tuple)error{
            if t==nil{return nil}
            if t.Len()>65536-fields{return fmt.Errorf("focused root-cut field extent exceeds bound")}
            fields+=t.Len()
            for i:=0;i<t.Len();i++{if e:=child(t.At(i).Type());e!=nil{return e}}
            return nil
        }
        switch x:=t.(type){
        case *types.Basic:if x.Kind()==types.Invalid{return fmt.Errorf("invalid checked root-cut basic type")}
        case *types.Named:return child(x.Underlying())
        case *types.Pointer:return child(x.Elem())
        case *types.Slice:return child(x.Elem())
        case *types.Array:return child(x.Elem())
        case *types.Map:if e:=child(x.Key());e!=nil{return e};return child(x.Elem())
        case *types.Chan:return child(x.Elem())
        case *types.Struct:
            if x.NumFields()>65536-fields{return fmt.Errorf("focused root-cut field extent exceeds bound")}
            fields+=x.NumFields()
            for i:=0;i<x.NumFields();i++{if e:=child(x.Field(i).Type());e!=nil{return e}}
        case *types.Tuple:return tuple(x)
        case *types.Signature:
            if x.Recv()!=nil{if e:=child(x.Recv().Type());e!=nil{return e}}
            if e:=tuple(x.Params());e!=nil{return e};return tuple(x.Results())
        case *types.Interface: // TypeID retains the actual Go interface identity, not an expanded method record.
        default:return fmt.Errorf("unproved focused root-cut type shape")
        }
        return nil
    }
    for _,t:=range typesToCheck{if e:=visit(t,0);e!=nil{return e}}
    return nil
}

func typedIRArchiveFocusRootCutSource(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,
    root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,
    cutRefs map[string]*typedIRArchiveFocusDecl,budget *typedIRArchiveFocusBudget,selectedRows ...map[string]typedIRSelectedListPackage)(*typedIRArchiveFocusRootCutPlan,error){
    fail:=func(reason string)(*typedIRArchiveFocusRootCutPlan,error){return nil,fmt.Errorf("focused root-cut method source: %s",reason)}
    if l==nil||l.c==nil||l.c.fs==nil||root==nil||budget==nil||focus==nil||
        !focus.RootCutsOnly||!focus.CompleteRootCutCensus||focus.Complete||focus.Status!="complete_root_cut_census"||
        focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||len(focus.CutDeclarations)!=len(cutRefs)||
        len(cutRefs)>32||len(focus.Sites)>128||focus.VisitedNodes<=0||focus.VisitedNodes>4096||
        root.row.End-root.row.Start>64<<10{return fail("exact bounded checked root and cut receipt")}
    sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
    if e!=nil||sig==nil||owner==nil||sig.Recv()==nil||sig.Variadic(){return fail("ordinary checked pointer receiver")}
    plan:=&typedIRArchiveFocusRootCutPlan{root:root,focus:focus,targets:map[*types.Func]*typedIRArchiveFocusDecl{},calls:map[*ast.CallExpr]typedIRArchiveRootCutCall{},fields:map[*ast.SelectorExpr]typedIRArchiveRootCutField{},
        readIndexes:map[*ast.IndexExpr]bool{},errorReads:map[*ast.SelectorExpr]typedIRArchiveRootCutErrorSource{},sameOwnerErrorReads:map[*ast.Ident]typedIRArchiveRootCutSameOwnerErrorSource{},scalarReads:map[*ast.SelectorExpr]typedIRRootCutImportedScalarRead{}}
    if len(cutRefs)==0{
        source,e:=typedIRArchiveRootDescriptorSourcePlan(l,root,focus,sig,owner,plan,budget)
        if e!=nil{return nil,e}
        plan.descriptor=source;return plan,nil
    }
    typesToCheck:=[]types.Type{sig}
    if len(selectedRows)==1{
        bytesOpaque:=false
        for _,edge:=range focus.Sites{if edge.Site.Kind=="opaque_callable"&&edge.Site.Package=="bytes"{bytesOpaque=true}}
        if bytesOpaque{
            found,e:=typedIRArchiveRootCutBytesEqualSourceFor(l,selectedRows[0],entries,root,focus,sig,budget);if e!=nil{return fail(e.Error())}
            plan.bytesEqual=found
            for _,row:=range found{if _,ok:=plan.targets[row.fn];!ok{plan.targets[row.fn]=nil;typesToCheck=append(typesToCheck,row.fn.Type())}}
        }else{
            for _,edge:=range focus.Sites{if edge.Site.Kind=="opaque_callable"{
                metadata,e:=typedIRArchiveRootMetadataSourceFor(l,selectedRows[0],entries,root,focus,sig,budget);if e!=nil{return fail(e.Error())}
                plan.metadata=metadata;plan.targets[metadata.method]=nil;typesToCheck=append(typesToCheck,metadata.method.Type());break
            }}
        }
    }
    for _,row:=range focus.CutDeclarations{
        n:=cutRefs[row.ID]
        if n==nil||n.row!=row||n.origin==nil||n.origin.Origin()!=n.origin||n.origin==root.origin||n.owner==nil||n.owner.Type==nil||
            n.owner.Info==nil||n.owner.Info.Defs[n.decl.Name]!=n.origin||n.origin.Pkg()!=n.owner.Type||
            row.Generic||row.Status!="source_checked_unprobed"||n.decl.Body==nil||plan.targets[n.origin]!=nil{return fail("exact ordinary checked unexpanded source cut declaration")}
        cs,ok:=n.origin.Type().(*types.Signature)
        if !ok||cs.Variadic()||typedIRParamLen(cs.TypeParams())!=0||typedIRParamLen(cs.RecvTypeParams())!=0{return fail("exact nongeneric cut signature")}
        shown,e:=budget.typeText(cs)
        if e!=nil||shown!=row.Signature{return fail("different actual checked cut signature")}
        typesToCheck=append(typesToCheck,cs)
        plan.targets[n.origin]=n
    }
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different actual root physical file")}
    at:=func(n ast.Node)[2]int{return [2]int{tf.Offset(n.Pos()),tf.Offset(n.End())}}
    sites:=map[[2]int]typedIRArchiveDiagnosticFocusedCall{}
    callbackSpans:=map[[2]int]*typedIRArchiveRootCutCallbackSource{}
    bytesSpans:=map[[2]int]*typedIRArchiveRootCutBytesEqualSource{}
    bytesQualifiers:=map[*ast.Ident]bool{}
    for call,row:=range plan.bytesEqual{sp:=at(call);if bytesSpans[sp]!=nil||bytesQualifiers[row.qualifier]{return fail("unique actual canonical bytes.Equal source occurrence")};bytesSpans[sp]=row;bytesQualifiers[row.qualifier]=true}
    for _,edge:=range focus.Sites{if edge.Site.Kind=="indirect"{
        callbacks,e:=typedIRArchiveRootCutCallbackSources(root.decl,root.owner.Info,sig);if e!=nil{return fail(e.Error())}
        plan.callbacks=callbacks
        for call,cb:=range callbacks{
            named,ok:=types.Unalias(cb.signature.Params().At(0).Type()).(*types.Named)
            if !ok||named.Obj()==nil||named.Obj().Pkg()==nil{return fail("exact checked caller callback record owner")}
            pkg:=named.Obj().Pkg();actual:=l.c.pkgs[pkg.Path()];item:=entries[pkg.Path()]
            if actual==nil||actual.Type!=pkg||actual.State!=2||item==nil||item.Status!="source_typechecked"{return fail("exact selected caller callback record source owner")}
            span:=at(call);if callbackSpans[span]!=nil{return fail("duplicate actual callback source span")};callbackSpans[span]=cb
        }
        break
    }}
    seenCallbacks:=0;seenBytes:=0
    for _,edge:=range focus.Sites{
        s:=edge.Site;key:=[2]int{s.Start,s.End}
        if s.Owner!=root.row.ID||s.GoFile!=root.row.GoFile||s.GoSHA256!=root.fileSHA||s.Invocation!="call"||
            s.Generic||s.ClosureDepth!=0||s.Start<root.row.Start||s.End<=s.Start||s.End>root.row.End||sites[key].Site.Owner!=""{return fail("exact ordinary root source site")}
        switch s.Kind{
        case "direct_method","direct_function":if edge.Boundary!="explicit_root_cut"||cutRefs[s.Target]==nil{return fail("exact checked direct source cut")}
        case "builtin","conversion":if edge.Boundary!=""||s.Target!=""{return fail("ordinary builtin or conversion source")}
        case "opaque_callable":
            if stock:=bytesSpans[key];stock!=nil{
                if plan.metadata!=nil||!reflect.DeepEqual(edge,stock.site){return fail("different exact canonical bytes.Equal source site")};seenBytes++
            }else if plan.metadata==nil||key!=at(plan.metadata.call)||!reflect.DeepEqual(edge,plan.metadata.site){return fail("unproved dynamic/opaque root call effect")}
        case "indirect":
            cb:=callbackSpans[key]
            if cb==nil||edge.Boundary!="indirect"||s.Target!=""||s.Package!=root.owner.Type.Path()||s.Name!=cb.formal.Name()||s.Receiver!=""||len(s.Selection)!=0||s.Indirect{return fail("different exact caller callback source site")}
            seenCallbacks++
        default:return fail("unproved dynamic/opaque root call effect")
        }
        sites[key]=edge
    }
    if seenCallbacks!=len(callbackSpans){return fail("incomplete exact caller callback source site census")}
    if seenBytes!=len(bytesSpans){return fail("incomplete exact canonical bytes.Equal source site census")}
    if typedIRFocusedRootCutCountedTupleSignature(sig){
        continuation:=len(plan.bytesEqual)==0&&typedIRRootStructuredContinueIntent(root.decl)
        if len(plan.bytesEqual)==1||continuation{
            if e:=typedIRRootStructuredSource(root.decl,root.owner.Info,sig,continuation);e!=nil{return fail(e.Error())}
            plan.structured=true;plan.structuredContinue=continuation
        }
    }
    loops,e:=typedIRArchiveRootCutLoopSources(root.decl,root.owner.Info,plan.structured,plan.structuredContinue)
    if e!=nil{return fail("unproved root source control or callback: "+e.Error())}
    if len(loops)!=0{
        tails:=map[ast.Stmt]bool{}
        for _,cb:=range plan.callbacks{if cb.loop!=nil{
            if loops[cb.loop]==nil||tails[cb.loop]||cb.next!=nil{return fail("exact caller callback loop-tail source")}
            tails[cb.loop]=true
        }}
        required:=0
        for stmt,row:=range loops{
            if row.kind=="unsigned_count_tuple"{
                if tails[stmt]||len(plan.callbacks)!=0||!typedIRFocusedRootCutCountedTupleSignature(sig){return fail("separate checked counted tuple loop without caller callback")}
            }else{required++}
        }
        if len(tails)!=required{return fail("each checked source loop requires exact caller callback tail")}
        plan.loops=loops
    }
    info:=root.owner.Info
    locals:=map[*types.Var]bool{sig.Recv():true}
    for _,tuple:=range []*types.Tuple{sig.Params(),sig.Results()}{for i:=0;i<tuple.Len();i++{locals[tuple.At(i)]=true}}
    callNames:=map[*ast.Ident]types.Object{}
    fieldNames:=map[*ast.Ident]*types.Var{}
    scalarNames:=map[*ast.Ident]*types.Var{}
    scalarDecls:=map[*types.Var]typedIRRootCutImportedScalarDecl{}
    parents:=typedIRArchiveRootCutParents(root.decl.Body)
    matched:=map[[2]int]bool{}
    usedCuts:=map[*types.Func]bool{}
    aliasUses:=map[*ast.Ident]bool{}
    receiverUses:=map[*ast.Ident]bool{}
    problem:=""
    // First collect actual source declarations, the complete source call
    // census and direct/nested field selection identities independently.
    ast.Inspect(root.decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        if x,ok:=n.(ast.Expr);ok{if tv,exists:=info.Types[x];exists&&tv.Type!=nil{typesToCheck=append(typesToCheck,tv.Type)}}
        switch x:=n.(type){
        case *ast.RangeStmt:
            if plan.loops[x]==nil{problem="unproved root source control or callback";return false}
        case *ast.ForStmt:
            if plan.loops[x]==nil{problem="unproved root source control or callback";return false}
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt,*ast.TypeSwitchStmt,*ast.SwitchStmt:
            problem="unproved root source control or callback";return false
        case *ast.Ident:
            if v,ok:=info.Defs[x].(*types.Var);ok&&v!=nil&&x.Name!="_"{
                if v.IsField()||v.Pkg()!=root.owner.Type||v.Parent()==root.owner.Type.Scope(){problem="different checked local source object";return false}
                locals[v]=true
            }
        case *ast.CallExpr:
            key:=at(x);edge,ok:=sites[key]
            if !ok||matched[key]||l.c.fs.File(x.Pos())!=tf||l.c.fs.File(x.End())!=tf||externalSHA(root.raw.raw[key[0]:key[1]])!=edge.Site.SHA256{
                problem="different physical root call source";return false
            }
            matched[key]=true
            obj,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(info,x.Fun)
            metadataCall:=plan.metadata!=nil&&x==plan.metadata.call
            stock:=plan.bytesEqual[x]
            if generic||kind!=edge.Site.Kind&&!(metadataCall&&kind=="direct_method"&&edge.Site.Kind=="opaque_callable")&&!(stock!=nil&&kind=="direct_function"&&edge.Site.Kind=="opaque_callable")||x.Ellipsis.IsValid(){problem="different checked root call shape";return false}
            plan.calls[x]=typedIRArchiveRootCutCall{call:x,site:edge}
            if kind=="conversion"{return true}
            var ident *ast.Ident
            switch f:=ast.Unparen(x.Fun).(type){case *ast.Ident:ident=f;case *ast.SelectorExpr:ident=f.Sel}
            if ident==nil||obj==nil||info.Uses[ident]!=obj||callNames[ident]!=nil{problem="different actual root callable source object";return false}
            callNames[ident]=obj
            if kind=="builtin"{
                if obj.Parent()!=types.Universe||types.Universe.Lookup(obj.Name())!=obj||edge.Site.Name!=obj.Name(){problem="different actual root builtin";return false}
                return true
            }
            if cb:=plan.callbacks[x];cb!=nil{
                if kind!="indirect"||obj!=cb.formal||ident!=cb.fn||sel!=nil||info.Uses[cb.fn]!=cb.formal{problem="different checked caller callback formal";return false}
                return true
            }
            fn,ok:=obj.(*types.Func);if !ok||fn.Origin()!=fn{problem="unproved checked root-cut callable";return false}
            target:=plan.targets[fn]
            if stock!=nil{
                if target!=nil||fn!=stock.fn||sel!=nil||kind!="direct_function"{problem="different exact canonical bytes.Equal source object";return false}
                usedCuts[fn]=true;return true
            }
            if metadataCall{
                if fn!=plan.metadata.method||target!=nil||!typedIRArchiveClosureSelectionMatches(sel,edge.Site)||sel.Obj()!=fn{problem="different exact opaque metadata source method";return false}
                usedCuts[fn]=true;return true
            }
            if target==nil||target.row.ID!=edge.Site.Target||edge.Site.Name!=fn.Name()||
                edge.Site.Package!=fn.Pkg().Path(){problem="different checked direct cut target";return false}
            if kind=="direct_method"{
                if !typedIRArchiveClosureSelectionMatches(sel,edge.Site)||sel.Obj()!=fn{problem="different actual direct cut selection";return false}
                text,e:=budget.typeText(sel.Recv());if e!=nil||text!=edge.Site.Receiver{problem="different actual cut source receiver";return false}
            }else if sel!=nil||edge.Site.Receiver!=""||len(edge.Site.Selection)!=0{problem="different direct function cut";return false}
            plan.calls[x]=typedIRArchiveRootCutCall{call:x,site:edge,target:target}
            usedCuts[fn]=true
        case *ast.SelectorExpr:
            sel:=info.Selections[x]
            if sel==nil{
                if obj,ok:=info.Uses[x.Sel].(*types.Var);ok&&obj!=nil&&obj.Pkg()!=root.owner.Type&&typedIRRootCutImportedScalar(obj.Type()){
                    read,e:=typedIRArchiveRootCutScalarReadSource(l,entries,physical,root,x,parents,scalarDecls,budget)
                    if e!=nil{problem=e.Error();return false}
                    if len(plan.scalarReads)>=32||plan.scalarReads[x].expr!=nil{problem="bounded unique imported scalar source occurrences";return false}
                    plan.scalarReads[x]=read;scalarNames[x.Sel]=obj
                }
                return true
            }
            if sel.Kind()!=types.FieldVal{return true}
            field,ok:=sel.Obj().(*types.Var)
            base:=types.Unalias(info.TypeOf(x.X))
            if ptr,ok:=base.(*types.Pointer);ok{base=types.Unalias(ptr.Elem())}
            record,recordOK:=base.Underlying().(*types.Struct)
            if !ok||!recordOK||field.Embedded()||len(sel.Index())!=1||sel.Index()[0]<0||sel.Index()[0]>=record.NumFields()||
                record.Field(sel.Index()[0])!=field||info.Uses[x.Sel]!=field||!types.Identical(info.TypeOf(x),field.Type())||
                !types.Identical(info.TypeOf(x.X),sel.Recv()){problem="different actual checked direct field source";return false}
            fs:=typedIRArchiveRootCutField{expr:x,field:field,ordinal:sel.Index()[0],base:base}
            if id,ok:=ast.Unparen(x.X).(*ast.Ident);ok&&info.Uses[id]==sig.Recv(){
                fs.receiver,e=typedIRArchiveCheckedDirectReceiverFieldSource(root,x)
                if e!=nil{problem=e.Error();return false}
            }
            plan.fields[x]=fs;fieldNames[x.Sel]=field
        case *ast.AssignStmt:
            if x.Tok!=token.DEFINE||len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
            addr,ok:=ast.Unparen(x.Rhs[0]).(*ast.UnaryExpr);if !ok||addr.Op!=token.AND{return true}
            index,ok:=ast.Unparen(addr.X).(*ast.IndexExpr);if !ok{problem="unproved root address source";return false}
            id,ok:=x.Lhs[0].(*ast.Ident);if !ok{problem="unproved root local alias";return false}
            v,ok:=info.Defs[id].(*types.Var)
            slice,ok2:=types.Unalias(info.TypeOf(index.X)).Underlying().(*types.Slice)
            if !ok||!ok2||plan.alias!=nil||!types.Identical(v.Type(),types.NewPointer(slice.Elem())){problem="different exact root slice element alias";return false}
            plan.alias=&typedIRArchiveRootCutAlias{local:v,index:index,address:addr,assign:x}
        case *ast.CompositeLit:
            _,named:=types.Unalias(info.TypeOf(x)).(*types.Named)
            _,record:=info.TypeOf(x).Underlying().(*types.Struct)
            if len(x.Elts)!=0||!named||!record{problem="unproved nonzero or nonrecord root composite source";return false}
        }
        return problem==""
    })
    if problem!=""||len(matched)!=len(sites)||len(usedCuts)!=len(plan.targets){if problem==""{problem="incomplete exact root source call census"};return fail(problem)}
    if plan.alias!=nil{
        sel,ok:=ast.Unparen(plan.alias.index.X).(*ast.SelectorExpr)
        fs:=plan.fields[sel]
        if !ok||fs.receiver==nil{return fail("root alias not rooted in checked direct receiver slice")}
    }
    for sel,field:=range plan.fields{
        switch base:=ast.Unparen(sel.X).(type){
        case *ast.Ident:
            if field.receiver!=nil{receiverUses[base]=true}else{
                if plan.alias==nil||info.Uses[base]!=plan.alias.local{return fail("unproved checked field receiver path")}
                aliasUses[base]=true
            }
        case *ast.SelectorExpr:if plan.fields[base].field==nil{return fail("unproved checked nested field receiver path")}
        default:return fail("unproved checked field source operand")
        }
    }
    for call,row:=range plan.calls{
        if row.target==nil||row.site.Site.Kind!="direct_method"{continue}
        if sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);ok{if id,ok:=ast.Unparen(sel.X).(*ast.Ident);ok&&info.Uses[id]==sig.Recv(){receiverUses[id]=true}}
    }
    if plan.metadata!=nil{receiverUses[plan.metadata.recv]=true}
    actualPackage:=func(pkg *types.Package)bool{
        if pkg==nil{return false}
        n:=l.c.pkgs[pkg.Path()]
        item:=entries[pkg.Path()]
        return n!=nil&&n.Type==pkg&&n.Info!=nil&&n.State==2&&item!=nil&&item.Status=="source_typechecked"
    }
    errorNames:=map[*ast.Ident]*types.Var{}
    errorDeclarations:=map[*types.Var]typedIRArchiveRootCutErrorDeclaration{}
    ast.Inspect(root.decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        if a,ok:=n.(*ast.UnaryExpr);ok&&a.Op==token.AND&&(plan.alias==nil||a!=plan.alias.address){problem="unproved root address use";return false}
        if x,ok:=n.(*ast.IndexExpr);ok&&(plan.alias==nil||x!=plan.alias.index){
            if plan.structuredContinue{
                if !typedIRRootStructuredByteIndexSource(info,x,parents){problem="unproved structured direct byte index comparison source";return false}
            }else if !typedIRArchiveRootCutReadIndexSource(info,x,parents){problem="unproved root index use";return false}
            plan.readIndexes[x]=true
        }
        if x,ok:=n.(*ast.SelectorExpr);ok&&info.Selections[x]==nil{
            if obj,ok:=info.Uses[x.Sel].(*types.Var);ok&&obj.Pkg()!=nil&&obj.Pkg()!=root.owner.Type&&plan.scalarReads[x].expr==nil{
                read,e:=typedIRArchiveRootCutErrorSourceFor(l,entries,physical,root,x,parents,budget,errorDeclarations)
                if e!=nil{problem=e.Error();return false}
                plan.errorReads[x]=read;errorNames[x.Sel]=obj
            }
        }
        id,ok:=n.(*ast.Ident);if !ok||id.Name=="_"||info.Defs[id]!=nil{return true}
        obj:=info.Uses[id]
        switch v:=obj.(type){
        case *types.Var:
            // Same-owner package globals are not implicit local storage.
            // Only a canonical error's exact direct source return admits
            // a per-occurrence caller-owned read receipt.
            if v.Pkg()==root.owner.Type&&v.Parent()==root.owner.Type.Scope()&&types.Identical(v.Type(),types.Universe.Lookup("error").Type()){
                read,e:=typedIRArchiveRootCutSameOwnerErrorSourceFor(l,entries,physical,root,id,parents,budget,errorDeclarations)
                if e!=nil{problem=e.Error();return false}
                if len(plan.sameOwnerErrorReads)>=32||plan.sameOwnerErrorReads[id].expr!=nil{problem="bounded unique same-owner error read source occurrences";return false}
                plan.sameOwnerErrorReads[id]=read;errorNames[id]=v
            }
            if v==sig.Recv()&&!receiverUses[id]{problem="unproved root receiver value escape"}else if plan.alias!=nil&&v==plan.alias.local&&!aliasUses[id]{problem="unproved root local alias escape"}else if !locals[v]&&fieldNames[id]!=v&&errorNames[id]!=v&&scalarNames[id]!=v{problem="unproved root nonlocal variable"}
        case *types.Func,*types.Builtin:
            if callNames[id]!=obj{problem="unproved root callable value"}
        case *types.Const:
            if v.Pkg()==nil{if types.Universe.Lookup(v.Name())!=v{problem="unproved root predeclared constant"}}else if !actualPackage(v.Pkg())||v.Parent()!=v.Pkg().Scope()||v.Pkg().Scope().Lookup(v.Name())!=v||v.Val()==nil{problem="unproved root package constant"}
        case *types.TypeName:
            if v.Pkg()==nil{if types.Universe.Lookup(v.Name())!=v{problem="unproved root predeclared type"}}else if !actualPackage(v.Pkg())||v.Parent()!=v.Pkg().Scope()||v.Pkg().Scope().Lookup(v.Name())!=v{problem="unproved root package type"}
        case *types.PkgName:if !actualPackage(v.Imported())&&!bytesQualifiers[id]{problem="unproved root source import"}
        case *types.Nil:if v!=types.Universe.Lookup("nil"){problem="different canonical root nil"}
        default:problem="unproved root lexical source object"
        }
        return problem==""
    })
    if problem!=""{return fail(problem)}
    if e:=typedIRArchiveRootCutTypeExtent(typesToCheck);e!=nil{return fail(e.Error())}
    return plan,nil
}

func(s *typedIRArchiveFocusRootCutPlan) matchesRoot(root *typedIRArchiveFocusDecl)bool{
    if s==nil||s.root!=root||root==nil||s.focus==nil||s.focus.Root!=root.row.ID||(len(s.targets)==0)!=(s.descriptor!=nil){return false}
    _,owner,e:=typedIRArchiveFocusLocalSignature(root);return e==nil&&owner!=nil
}
func typedIRRootCutSignatureEqual(actual,expected *types.Signature)bool{
    if actual==nil||expected==nil||!types.Identical(actual,expected)||(actual.Recv()==nil)!=(expected.Recv()==nil){return false}
    return actual.Recv()==nil||types.Identical(actual.Recv().Type(),expected.Recv().Type())
}

// The same existing root-only graph naturally interns the checked cut
// declarations as unexpanded instances. No provider is installed or
// fictitious body registered; even same-package cut symbols retain their
// actual local source object's original symbol identity.
func(s *typedIRArchiveFocusRootCutPlan) matchesGraph(q *typedIRInstanceGraph,root *typedIRArchiveFocusDecl)bool{
    if !s.matchesRoot(root)||q==nil||len(q.decls)!=1||len(q.initOwners)!=0||len(q.closures)!=0||
        len(q.instances)!=len(s.targets)+1||q.expanded!=len(q.instances){return false}
    seen:=map[*types.Func]bool{}
    for _,x:=range q.Instances(){
        if x==nil||x.Origin==nil||seen[x.Origin]||len(x.Args)!=0||x.InitOwner||x.Manual!=nil||x.LocalResource!=nil{return false}
        seen[x.Origin]=true
        original,ok:=x.Origin.Type().(*types.Signature)
        if !ok||!typedIRRootCutSignatureEqual(x.Signature,original){return false}
        if x.Origin==root.origin{
            if x.External||x.Decl!=root.decl||x.Package!=root.owner{return false}
        }else{
            n,exists:=s.targets[x.Origin]
            stock:=false;for _,row:=range s.bytesEqual{if row.fn==x.Origin{stock=true}}
            if !exists||n==nil&&(s.metadata==nil||s.metadata.method!=x.Origin)&&!stock||!x.External||x.Decl!=nil||x.Package!=q.packages[x.Origin.Pkg()]{return false}
        }
    }
    return seen[root.origin]&&len(seen)==len(s.targets)+1
}


// A typed call ABI does not by itself bind two equal-typed operands to
// their original Go expressions. Rejoin every admitted scalar/field
// argument to its actual source-sampled local/field/constant/conversion
// producer in the same block, strictly after the preceding sample.
// This is private source/IR evidence, not source-store/effect authority.
type typedIRArchiveRootCutProducer struct{op IRInstr; block IRBlockID; index int}
func typedIRArchiveRootCutArgument(p *IRProgram,f *IRFunction,info *types.Info,
    expr ast.Expr,id IRValueID,points map[IRValueID]typedIRArchiveRootCutProducer,
    fields map[IRPlaceID]typedIRArchiveRootCutField,block IRBlockID,after,before int)(int,error){
    fail:=func()(int,error){return -1,fmt.Errorf("different checked source root-cut argument producer or order")}
    if p==nil||f==nil||info==nil||expr==nil||id==0||int(id)>=len(f.Values){return fail()}
    x:=ast.Unparen(expr)
    point,ok:=points[id]
    sp:=p.SpanNode(x)
    row:=f.Values[id]
    if !ok||point.block!=block||point.index<=after||point.index>=before||row.ID!=id||row.Type==0||int(row.Type)>=len(p.Types)||
        point.op.Span!=sp||row.Span!=sp||len(point.op.Results)!=1||point.op.Results[0]!=id{return fail()}
    op:=point.op
    actual,want:=p.Types[row.Type].Go,info.TypeOf(x)
    if actual==nil||want==nil{return fail()}
    if !types.Identical(actual,want){
        // Only the ordinary checked contextual conversion of an exact
        // sampled source constant. Rejoin its actual earlier producer.
        tv,ok:=info.Types[x]
        if !ok||tv.Value==nil||!irIsUntyped(want)||!types.AssignableTo(want,actual)||irRuntimeInterface(actual)||
            op.Op!=IRConvert||len(op.Inputs)!=1||len(op.Places)!=0{return fail()}
        if _,e:=typedIRArchiveRootCutArgument(p,f,info,x,op.Inputs[0],points,fields,block,after,point.index);e!=nil{return fail()}
        return point.index,nil
    }
    constantValue:=func()bool{
        tv,ok:=info.Types[x]
        return ok&&tv.Value!=nil&&op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==tv.Value.Kind()&&
            op.Constant.ExactString()==tv.Value.ExactString()&&len(op.Places)==0&&len(op.Inputs)==0&&op.Symbol==0&&op.Callee==0
    }
    switch n:=x.(type){
    case *ast.Ident:
        object:=info.Uses[n]
        if v,ok:=object.(*types.Const);ok{
            if v.Val()==nil||!constantValue(){return fail()};return point.index,nil
        }
        if _,ok:=object.(*types.Var);!ok||op.Op!=IRLoad||len(op.Places)!=1||len(op.Inputs)!=0||
            op.Places[0]==0||int(op.Places[0])>=len(f.Places){return fail()}
        slot:=f.Places[op.Places[0]]
        if slot.Kind!=IRPlaceSymbol||slot.Span!=sp||slot.Symbol==0||int(slot.Symbol)>=len(p.Symbols)||
            p.Symbols[slot.Symbol].Object!=object||slot.Type!=row.Type||slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0{return fail()}
        // Instance-bound ordinary local symbols are not necessarily
        // the package-global symbolIDs entry. Require the exact unique
        // owned slot for this checked source object, not a second
        // verifier-valid symbol with identical type/object metadata.
        owned:=map[IRSymbolID]bool{}
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,candidate:=range group{owned[candidate]=true}}
        if f.Receiver!=0{owned[f.Receiver]=true}
        matches:=0
        for candidate:=range owned{
            if candidate==0||int(candidate)>=len(p.Symbols){return fail()}
            if p.Symbols[candidate].Object==object{matches++}
        }
        if !owned[slot.Symbol]||matches!=1||p.Symbols[slot.Symbol].Global||p.Symbols[slot.Symbol].External{return fail()}
    case *ast.SelectorExpr:
        if info.Selections[n]==nil{
            v,ok:=info.Uses[n.Sel].(*types.Const)
            pkg,ok2:=ast.Unparen(n.X).(*ast.Ident)
            if !ok||!ok2||v.Pkg()==nil||v.Parent()!=v.Pkg().Scope()||v.Pkg().Scope().Lookup(v.Name())!=v{return fail()}
            pn,ok:=info.Uses[pkg].(*types.PkgName)
            if !ok||pn.Imported()!=v.Pkg()||!constantValue(){return fail()}
            return point.index,nil
        }
        if op.Op!=IRLoad||len(op.Places)!=1||len(op.Inputs)!=0||op.Places[0]==0||int(op.Places[0])>=len(f.Places)||
            fields[op.Places[0]].expr!=n{return fail()}
        slot:=f.Places[op.Places[0]]
        if slot.Span!=sp||slot.Type!=row.Type||slot.Parent==0||int(slot.Parent)>=len(f.Places){return fail()}
        parent:=f.Places[slot.Parent]
        // The bounded checked direct receiver or local alias base is
        // sampled before this argument's field load, not an earlier
        // argument or the receiver's own sampled callable.
        if parent.Kind!=IRPlaceDeref||parent.Base==0{return fail()}
        base,ok:=points[parent.Base]
        if !ok||base.block!=block||base.index<=after||base.index>=point.index{return fail()}
    case *ast.SliceExpr:
        // Only actual two-index slice descriptor views in checked cut
        // arguments. The sampled base is an ordinary checked lexical
        // slice or already authenticated receiver/local alias field;
        // no copied array, string, full slice, or nested view grant.
        if n.Slice3||n.Max!=nil||op.Op!=IRSliceView||op.Type!=row.Type||op.Symbol!=0||op.Callee!=0||op.Instance!=0||len(op.Places)!=0||
            op.Spread||op.Ellipsis||op.Token!=token.ILLEGAL||op.Constant!=nil||len(op.FieldPath)!=0{return fail()}
        bt,rt:=info.TypeOf(n.X),info.TypeOf(n)
        if bt==nil||rt==nil{return fail()}
        base,baseOK:=types.Unalias(bt).Underlying().(*types.Slice)
        result,resultOK:=types.Unalias(rt).Underlying().(*types.Slice)
        if !baseOK||!resultOK||!types.Identical(base.Elem(),result.Elem()){return fail()}
        switch ast.Unparen(n.X).(type){case *ast.Ident,*ast.SelectorExpr:default:return fail()}
        args:=[]ast.Expr{n.X};mask:=uint8(0)
        for j,bound:=range []ast.Expr{n.Low,n.High}{
            if bound==nil{continue}
            t:=info.TypeOf(bound);if t==nil{return fail()}
            basic,ok:=types.Unalias(t).Underlying().(*types.Basic)
            if !ok||basic.Info()&types.IsInteger==0{return fail()}
            args=append(args,bound);mask|=1<<uint(j)
        }
        if op.BoundMask!=mask||len(op.Inputs)!=len(args){return fail()}
        floor:=after
        for j,arg:=range args{
            next,e:=typedIRArchiveRootCutArgument(p,f,info,arg,op.Inputs[j],points,fields,block,floor,point.index)
            if e!=nil{return fail()};floor=next
        }
    case *ast.CallExpr:
        tv,ok:=info.Types[n.Fun]
        if !ok||!tv.IsType()||len(n.Args)!=1||n.Ellipsis.IsValid()||op.Op!=IRConvert||len(op.Inputs)!=1||len(op.Places)!=0{return fail()}
        if _,e:=typedIRArchiveRootCutArgument(p,f,info,n.Args[0],op.Inputs[0],points,fields,block,after,point.index);e!=nil{return fail()}
    case *ast.BasicLit:
        if !constantValue(){return fail()}
    case *ast.BinaryExpr:
        if !typedIRArchiveRootCutInteger(actual)||(n.Op!=token.ADD&&n.Op!=token.SUB&&n.Op!=token.MUL)||op.Op!=IRBinary||op.Token!=n.Op||len(op.Inputs)!=2||len(op.Places)!=0{return fail()}
        left,e:=typedIRArchiveRootCutArgument(p,f,info,n.X,op.Inputs[0],points,fields,block,after,point.index)
        if e!=nil{return fail()}
        if _,e=typedIRArchiveRootCutArgument(p,f,info,n.Y,op.Inputs[1],points,fields,block,left,point.index);e!=nil{return fail()}
    default:return fail()
    }
    return point.index,nil
}


// The source alias address is supported only for the checked direct
// last element of the same source slice. A physically valid operator
// or operand change must not survive the source credential.
func typedIRArchiveRootCutAliasIndex(p *IRProgram,f *IRFunction,info *types.Info,
    index *ast.IndexExpr,indexPlace IRPlaceID,points map[IRValueID]typedIRArchiveRootCutProducer,
    fields map[IRPlaceID]typedIRArchiveRootCutField,address typedIRArchiveRootCutProducer)error{
    fail:=func()error{return fmt.Errorf("different actual checked last-element alias index and order")}
    if p==nil||f==nil||info==nil||index==nil||indexPlace==0||int(indexPlace)>=len(f.Places){return fail()}
    pl:=f.Places[indexPlace]
    if pl.Kind!=IRPlaceIndex||pl.Span!=p.SpanNode(index)||pl.Base==0||pl.Index==0||
        address.op.Op!=IRAddress||len(address.op.Places)!=1||address.op.Places[0]!=indexPlace{return fail()}
    expr,ok:=ast.Unparen(index.Index).(*ast.BinaryExpr)
    if !ok||expr.Op!=token.SUB||!types.Identical(info.TypeOf(expr),types.Typ[types.Int]){return fail()}
    call,ok:=ast.Unparen(expr.X).(*ast.CallExpr)
    if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return fail()}
    lenName,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if !ok||info.Uses[lenName]!=types.Universe.Lookup("len")||!types.Identical(info.TypeOf(call),types.Typ[types.Int]){return fail()}
    baseExpr,baseOK:=ast.Unparen(index.X).(*ast.SelectorExpr)
    lenExpr,lenOK:=ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
    if !baseOK||!lenOK||baseExpr==lenExpr||info.Selections[baseExpr]==nil||info.Selections[lenExpr]==nil||
        info.Selections[baseExpr].Obj()!=info.Selections[lenExpr].Obj(){return fail()}
    baseID,baseIDOK:=ast.Unparen(baseExpr.X).(*ast.Ident)
    lenID,lenIDOK:=ast.Unparen(lenExpr.X).(*ast.Ident)
    if !baseIDOK||!lenIDOK||info.Uses[baseID]!=info.Uses[lenID]{return fail()}
    lit,ok:=ast.Unparen(expr.Y).(*ast.BasicLit)
    if !ok||lit.Kind!=token.INT||info.Types[lit].Value==nil||info.Types[lit].Value.ExactString()!="1"{return fail()}
    bp,ok:=points[pl.Base];ip,ok2:=points[pl.Index]
    if !ok||!ok2||bp.block!=address.block||ip.block!=address.block||bp.index>=ip.index||ip.index>=address.index||
        ip.op.Op!=IRBinary||ip.op.Token!=token.SUB||ip.op.Span!=p.SpanNode(expr)||len(ip.op.Inputs)!=2||
        len(ip.op.Results)!=1||ip.op.Results[0]!=pl.Index||len(ip.op.Places)!=0{return fail()}
    if _,e:=typedIRArchiveRootCutArgument(p,f,info,baseExpr,pl.Base,points,fields,address.block,-1,ip.index);e!=nil{return fail()}
    lp,ok:=points[ip.op.Inputs[0]];one,ok2:=points[ip.op.Inputs[1]]
    if !ok||!ok2||lp.block!=address.block||one.block!=address.block||bp.index>=lp.index||lp.index>=one.index||one.index>=ip.index||
        lp.op.Op!=IRLen||lp.op.Symbol==0||int(lp.op.Symbol)>=len(p.Symbols)||p.Symbols[lp.op.Symbol].Object!=types.Universe.Lookup("len")||lp.op.Span!=p.SpanNode(call)||len(lp.op.Inputs)!=1||len(lp.op.Results)!=1||
        lp.op.Results[0]!=ip.op.Inputs[0]||len(lp.op.Places)!=0||one.op.Op!=IRConst||one.op.Span!=p.SpanNode(lit)||
        one.op.Constant==nil||one.op.Constant.ExactString()!="1"||len(one.op.Results)!=1||one.op.Results[0]!=ip.op.Inputs[1]||
        len(one.op.Inputs)!=0||len(one.op.Places)!=0{return fail()}
    if _,e:=typedIRArchiveRootCutArgument(p,f,info,lenExpr,lp.op.Inputs[0],points,fields,address.block,bp.index,lp.index);e!=nil{return fail()}
    for _,value:=range []IRValueID{lp.op.Results[0],one.op.Results[0],pl.Index}{
        if value==0||int(value)>=len(f.Values)||f.Values[value].Type==0||int(f.Values[value].Type)>=len(p.Types)||
            !types.Identical(p.Types[f.Values[value].Type].Go,types.Typ[types.Int]){return fail()}
    }
    return nil
}

type typedIRArchiveRootCutIRCallRow struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    Site typedIRArchiveDiagnosticSourceCall `json:"site"`
    Instance IRInstanceID `json:"instance"`
    Symbol IRSymbolID `json:"symbol"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    MethodValue IRValueID `json:"method_value,omitempty"`
    ReceiverValue IRValueID `json:"receiver_value,omitempty"`
    Inputs []IRValueID `json:"inputs"`
    Results []IRValueID `json:"results"`
}
type typedIRArchiveRootCutFieldRow struct{
    Span typedIRArchiveLocalIRSpan `json:"source_span"`
    Name string `json:"name"`
    Ordinal int `json:"ordinal"`
    Type string `json:"go_type"`
    Place IRPlaceID `json:"place"`
    Parent IRPlaceID `json:"parent"`
    DirectReceiver bool `json:"direct_receiver"`
}
type typedIRArchiveRootCutAliasRow struct{
    IndexPlace IRPlaceID `json:"index_place"`
    AddressValue IRValueID `json:"address_value"`
    Local IRSymbolID `json:"local"`
}
// Slice-view cut arguments are explicitly source/IR only until a
// separately qualified fragment ABI can preserve their trap behavior.
func typedIRArchiveRootCutSliceArgumentCount(plan *typedIRArchiveFocusRootCutPlan)int{
    if plan==nil{return 0}
    count:=0
    for _,row:=range plan.calls{
        if row.target==nil||row.call==nil{continue}
        for _,arg:=range row.call.Args{
            ast.Inspect(arg,func(n ast.Node)bool{if _,ok:=n.(*ast.SliceExpr);ok{count++};return true})
        }
    }
    return count
}
type typedIRArchiveRootCutTerminatorRow struct{
    Block IRBlockID `json:"block"`
    Kind string `json:"kind"`
    Inputs []IRValueID `json:"inputs"`
    Targets []IRBlockID `json:"targets"`
    UseResultSlots bool `json:"use_result_slots"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
}
type typedIRArchiveRootCutIRReport struct{
    Schema string `json:"schema"`
    Root string `json:"root"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Declaration *typedIRArchiveDiagnosticSourceDeclaration `json:"declaration,omitempty"`
    StartupExpanded bool `json:"startup_expanded"`
    EmissionAuthority bool `json:"emission_authority"`
    ProviderAuthority bool `json:"provider_authority"`
    TypeRows int `json:"type_rows"`
    Blocks int `json:"blocks"`
    Instructions int `json:"instructions"`
    Values int `json:"values"`
    Places int `json:"places"`
    Operations map[string]int `json:"operations"`
    Calls []typedIRArchiveRootCutIRCallRow `json:"calls"`
    Fields []typedIRArchiveRootCutFieldRow `json:"fields"`
    Alias *typedIRArchiveRootCutAliasRow `json:"slice_element_alias,omitempty"`
    ReadIndexes []typedIRArchiveRootCutReadIndexRow `json:"read_indexes,omitempty"`
    ErrorReads []typedIRArchiveRootCutErrorReadRow `json:"error_reads,omitempty"`
    SameOwnerErrorReads []typedIRArchiveRootCutErrorReadRow `json:"same_owner_error_reads,omitempty"`
    BytesEqualCalls []typedIRArchiveRootCutBytesEqualRow `json:"canonical_bytes_equal_calls,omitempty"`
    ReceiverDescriptor *typedIRArchiveRootDescriptorReport `json:"receiver_descriptor,omitempty"`
    Metadata *typedIRArchiveRootMetadataReceipt `json:"readonly_metadata,omitempty"`
    CallbackCalls []typedIRArchiveRootCutCallbackRow `json:"caller_callback_calls,omitempty"`
    Loops []typedIRArchiveRootCutLoopRow `json:"checked_root_loops,omitempty"`
    Structured *typedIRRootStructuredReceipt `json:"checked_structured_counted_tuple,omitempty"`
    ScalarReads []typedIRRootCutImportedScalarReceipt `json:"scalar_global_reads,omitempty"`
    SliceArgumentViews int `json:"slice_argument_views,omitempty"`
    Entry IRBlockID `json:"entry,omitempty"`
    TerminatorRows []typedIRArchiveRootCutTerminatorRow `json:"terminator_rows,omitempty"`
    FormalRows []typedIRArchiveLocalIRFormal `json:"formal_rows"`
    ValueRows []typedIRArchiveLocalIRValue `json:"value_rows"`
    PlaceRows []typedIRArchiveLocalIRPlace `json:"place_rows"`
    InstructionRows []typedIRArchiveLocalIRInstruction `json:"instruction_rows"`
    Returns []typedIRArchiveLocalIRReturn `json:"returns"`
    Fragment *typedIRFocusedRootCutFragmentReceipt `json:"fragment,omitempty"`
}

// Rejoin the physical ordinary typed IR to the actual root source and
// independently checked cut signatures. The cut symbol may have a
// local source package or an external symbol table row, but it never
// has an IRFunction body or active provider in this private program.
func(s *typedIRArchiveFocusRootCutPlan) verifiedIR(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,budget *typedIRArchiveFocusBudget)(*typedIRArchiveRootCutIRReport,error){
    fail:=func(reason string)(*typedIRArchiveRootCutIRReport,error){return nil,fmt.Errorf("focused root-cut method physical IR: %s",reason)}
    if s==nil||p==nil||b==nil||b.Program!=p||f==nil||budget==nil||!s.matchesGraph(b.Graph,s.root)||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.Functions)!=1||p.Functions[0]!=f||p.Function(f.Symbol)!=f||
        f.Decl!=s.root.decl||f.Body!=s.root.decl.Body||f.Receiver==0||f.InitOwner||f.Closure!=0||
        len(p.Types)>4097||len(p.Symbols)>8193||typedIRFocusedLocalExtent(f)!=nil{return fail("exact bounded verified private root")}
    goType:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go
    }
    same:=func(id IRTypeID,want types.Type)bool{actual:=goType(id);return actual!=nil&&want!=nil&&types.Identical(actual,want)}
    value:=func(id IRValueID)types.Type{
        if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return nil};return goType(f.Values[id].Type)
    }
    spanRow:=func(sp IRSpan)(typedIRArchiveLocalIRSpan,error){
        if sp.File==0{return typedIRArchiveLocalIRSpan{},nil}
        if sp.File!=f.File||sp.Start<s.root.row.Start||sp.End<sp.Start||sp.End>s.root.row.End{return typedIRArchiveLocalIRSpan{},fmt.Errorf("different actual root-cut IR source span")}
        return typedIRArchiveLocalIRSpan{Known:true,Start:sp.Start,End:sp.End},nil
    }
    var loopProof *typedIRArchiveRootCutLoopPhysical
    typeName:=func(id IRTypeID)(string,error){
        if loopProof!=nil&&loopProof.stateTypes[id]!=""{return loopProof.stateTypes[id],nil}
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id||goType(id)==nil{return "",fmt.Errorf("different checked root-cut IR Go type")}
        return budget.typeText(goType(id))
    }
    out:=&typedIRArchiveRootCutIRReport{Schema:"go2rust-archive-diagnostic-root-cut-local-ir/v1",Root:s.root.row.ID,Status:"local_ir_checked",Declaration:&s.root.row,
        TypeRows:len(p.Types)-1,Blocks:len(f.Blocks)-1,Values:len(f.Values)-1,Places:len(f.Places)-1,Operations:map[string]int{},
        Calls:[]typedIRArchiveRootCutIRCallRow{},Fields:[]typedIRArchiveRootCutFieldRow{},FormalRows:[]typedIRArchiveLocalIRFormal{},ValueRows:[]typedIRArchiveLocalIRValue{},
        PlaceRows:[]typedIRArchiveLocalIRPlace{},InstructionRows:[]typedIRArchiveLocalIRInstruction{},Returns:[]typedIRArchiveLocalIRReturn{}}
    producer:=map[IRValueID]IRInstr{}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
        for _,id:=range op.Results{
            if _,exists:=producer[id];exists{return fail("duplicate typed producer")}
            producer[id]=op;points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:at}
        }
    }}
    if len(s.loops)!=0{
        var loopErr error
        loopProof,loopErr=typedIRArchiveRootCutLoopsPhysical(p,b,f,s.root.owner.Info,s.loops,points,budget)
        if loopErr!=nil{return fail(loopErr.Error())};out.Loops=loopProof.rows
    }
    allowedScalars,scalarRows,e:=typedIRArchiveRootCutScalarReadPhysical(p,f,s.root.owner.Info,s.scalarReads,points,budget)
    if e!=nil{return fail(e.Error())};out.ScalarReads=scalarRows
    fields:=map[IRSpan]typedIRArchiveRootCutField{}
    for node,row:=range s.fields{
        sp:=p.SpanNode(node)
        if sp.File!=f.File||sp.End<=sp.Start||fields[sp].field!=nil{return fail("unique checked field source span")}
        fields[sp]=row
    }
    verifiedFields:=map[IRPlaceID]typedIRArchiveRootCutField{}
    seenFields:=map[IRSpan]bool{}
    usedDeref:=map[IRPlaceID]bool{}
    var aliasIndex IRPlaceID
    sourceIndexes:=map[IRSpan]*ast.IndexExpr{}
    sourceErrors:=map[IRSpan]typedIRArchiveRootCutErrorSource{}
    sourceSameOwnerErrors:=map[IRSpan]typedIRArchiveRootCutSameOwnerErrorSource{}
    for x,row:=range s.sameOwnerErrorReads{sp:=p.SpanNode(x);if sourceSameOwnerErrors[sp].object!=nil{return fail("duplicate actual same-owner error source")};sourceSameOwnerErrors[sp]=row}
    for x:=range s.readIndexes{sp:=p.SpanNode(x);if sourceIndexes[sp]!=nil{return fail("duplicate actual read index source")};sourceIndexes[sp]=x}
    for x,row:=range s.errorReads{sp:=p.SpanNode(x);if sourceErrors[sp].object!=nil{return fail("duplicate actual imported error source")};sourceErrors[sp]=row}
    readPlaces:=map[IRPlaceID]*ast.IndexExpr{}
    errorPlaces:=map[IRPlaceID]typedIRArchiveRootCutErrorSource{}
    sameOwnerErrorPlaces:=map[IRPlaceID]typedIRArchiveRootCutSameOwnerErrorSource{}
    seenReads:=map[IRSpan]bool{}
    seenErrors:=map[IRSpan]bool{}
    seenSameOwnerErrors:=map[IRSpan]bool{}
    for _,pl:=range f.Places[1:]{
        switch pl.Kind{
        case IRPlaceSymbol:
            if pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols){return fail("unproved root storage")}
            symbol:=p.Symbols[pl.Symbol]
            if read:=sourceSameOwnerErrors[pl.Span];read.object!=nil{
                if seenSameOwnerErrors[pl.Span]||!typedIRArchiveRootCutSameOwnerErrorPlace(p,f,read,pl){return fail("different exact canonical same-owner error place")}
                seenSameOwnerErrors[pl.Span]=true;sameOwnerErrorPlaces[pl.ID]=read
            }else if (symbol.Global||symbol.External)&&!allowedScalars[pl.ID]{
                read,ok:=sourceErrors[pl.Span]
                if !ok||seenErrors[pl.Span]||symbol.Object!=read.object||symbol.Kind!=IRSymbolVar||!symbol.Global||!symbol.External||symbol.Package!=0||
                    !same(pl.Type,read.object.Type())||pl.Type!=symbol.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail("unproved root nonlocal storage")}
                seenErrors[pl.Span]=true;errorPlaces[pl.ID]=read
            }
        case IRPlaceBlank,IRPlaceDeref:
        case IRPlaceField:
            fs,ok:=fields[pl.Span]
            if !ok||len(pl.Field)!=1||pl.Field[0]!=fs.ordinal||pl.Symbol!=0||pl.Index!=0||pl.Base!=0||
                pl.Parent==0||int(pl.Parent)>=len(f.Places)||!same(pl.Type,fs.field.Type()){return fail("different actual checked field place")}
            parent:=f.Places[pl.Parent]
            if !same(parent.Type,fs.base){return fail("different checked parent field storage type")}
            if fs.receiver!=nil{
                proof,e:=typedIRArchiveCheckedDirectReceiverFieldPhysical(p,f,fs.receiver,pl.ID,producer)
                if e!=nil{return fail(e.Error())};usedDeref[proof.Deref]=true
            }else{switch x:=ast.Unparen(fs.expr.X).(type){
            case *ast.SelectorExpr:
                prior,ok:=verifiedFields[parent.ID]
                if !ok||prior.expr!=x||parent.Span!=p.SpanNode(x){return fail("different verified nested field storage")}
            case *ast.Ident:
                if s.alias==nil||s.root.owner.Info.Uses[x]!=s.alias.local||parent.Kind!=IRPlaceDeref||parent.Span!=pl.Span||parent.Base==0||
                    !types.Identical(value(parent.Base),s.alias.local.Type()){return fail("different actual checked local slice-element alias receiver")}
                op,ok:=producer[parent.Base]
                if !ok||op.Op!=IRLoad||op.Span!=p.SpanNode(x)||len(op.Places)!=1||len(op.Results)!=1||op.Results[0]!=parent.Base||
                    op.Places[0]==0||int(op.Places[0])>=len(f.Places){return fail("different actual alias load")}
                slot:=f.Places[op.Places[0]]
                if slot.Kind!=IRPlaceSymbol||slot.Symbol==0||int(slot.Symbol)>=len(p.Symbols)||p.Symbols[slot.Symbol].Object!=s.alias.local||
                    slot.Span!=p.SpanNode(x)||!same(slot.Type,s.alias.local.Type()){return fail("different actual alias storage object")}
                usedDeref[parent.ID]=true
            default:return fail("unproved physical field receiver")
            }}
            verifiedFields[pl.ID]=fs;seenFields[pl.Span]=true
            span,e:=spanRow(pl.Span);if e!=nil{return fail(e.Error())}
            display,e:=typeName(pl.Type);if e!=nil{return fail(e.Error())}
            if e=budget.spendReceipt(0,fs.field.Name(),display);e!=nil{return fail(e.Error())}
            out.Fields=append(out.Fields,typedIRArchiveRootCutFieldRow{Span:span,Name:fs.field.Name(),Ordinal:fs.ordinal,Type:display,Place:pl.ID,Parent:pl.Parent,DirectReceiver:fs.receiver!=nil})
        case IRPlaceIndex:
            if read:=sourceIndexes[pl.Span];read!=nil{
                if seenReads[pl.Span]||pl.Parent!=0||pl.Symbol!=0||len(pl.Field)!=0||pl.Base==0||pl.Index==0||
                    !same(pl.Type,s.root.owner.Info.TypeOf(read))||!types.Identical(value(pl.Base),s.root.owner.Info.TypeOf(read.X))||
                    !types.Identical(value(pl.Index),s.root.owner.Info.TypeOf(read.Index)){return fail("different actual directly sampled slice read place")}
                seenReads[pl.Span]=true;readPlaces[pl.ID]=read;continue
            }
            if s.alias==nil||aliasIndex!=0||pl.Span!=p.SpanNode(s.alias.index)||pl.Parent!=0||pl.Symbol!=0||len(pl.Field)!=0||pl.Base==0||pl.Index==0||
                !same(pl.Type,s.root.owner.Info.TypeOf(s.alias.index))||!types.Identical(value(pl.Base),s.root.owner.Info.TypeOf(s.alias.index.X))||
                !types.Identical(value(pl.Index),s.root.owner.Info.TypeOf(s.alias.index.Index)){return fail("different actual root slice element place")}
            op,ok:=producer[pl.Base]
            if !ok||op.Op!=IRLoad||op.Span!=p.SpanNode(s.alias.index.X)||len(op.Places)!=1||len(op.Results)!=1||op.Results[0]!=pl.Base||
                verifiedFields[op.Places[0]].receiver==nil||f.Places[op.Places[0]].Span!=p.SpanNode(s.alias.index.X)||
                f.Values[pl.Index].Span!=p.SpanNode(s.alias.index.Index){return fail("different checked slice/index evaluation")}
            aliasIndex=pl.ID
        default:return fail("unproved root place kind")
        }
    }
    if len(seenFields)!=len(fields)||len(seenReads)!=len(sourceIndexes)||len(seenErrors)!=len(sourceErrors)||len(seenSameOwnerErrors)!=len(sourceSameOwnerErrors){return fail("missing actual checked field/read place coverage")}
    for _,pl:=range f.Places[1:]{if readPlaces[pl.Parent]!=nil||errorPlaces[pl.Parent].object!=nil||sameOwnerErrorPlaces[pl.Parent].object!=nil{return fail("unproved nested read-only place")}}
    for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceDeref&&!usedDeref[pl.ID]{return fail("unproved root pointer dereference place")}}
    if (s.alias==nil)!=(aliasIndex==0){return fail("different exact root alias index roster")}
    sourceCalls:=map[IRSpan]typedIRArchiveRootCutCall{}
    for call,row:=range s.calls{sp:=p.SpanNode(call);if sourceCalls[sp].call!=nil{return fail("duplicate actual root call span")};sourceCalls[sp]=row}
    cutSymbols:=map[*types.Func]IRSymbolID{}
    cutIDs:=map[*types.Func]IRInstanceID{}
    for fn:=range s.targets{
        id,ok:=b.Graph.concreteOrigin(fn,nil);if !ok{return fail("missing actual cut graph instance")}
        symbol,e:=b.FunctionSymbol(id);if e!=nil{return fail(e.Error())}
        if symbol==0||int(symbol)>=len(p.Symbols)||p.Function(symbol)!=nil||p.Symbols[symbol].Object!=fn||
            p.Symbols[symbol].Kind!=IRSymbolFunc||!same(p.Symbols[symbol].Type,fn.Type())||
            p.Symbols[symbol].External!=(p.packageIDs[fn.Pkg()]==0){return fail("different unexpanded actual cut symbol")}
        cutSymbols[fn]=symbol;cutIDs[fn]=id
    }
    usedCalls:=map[*ast.CallExpr]bool{}
    usedMethodValues:=map[IRValueID]bool{}
    usedAddresses:=map[IRValueID]bool{}
    var aliasAddress IRValueID
    aliasStores:=0
    var metadataCall *typedIRArchiveRootMetadataCallReceipt
    // First authenticate exact call-cut ABI and implicit receiver
    // address formations. Then ensure no other address/callable effect.
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
        if op.Op==IRAddress&&s.alias!=nil&&op.Span==p.SpanNode(s.alias.address){
            if aliasAddress!=0||len(op.Places)!=1||op.Places[0]!=aliasIndex||len(op.Results)!=1||
                !types.Identical(value(op.Results[0]),s.alias.local.Type()){return fail("different actual explicit stack-element address")}
            if e:=typedIRArchiveRootCutAliasIndex(p,f,s.root.owner.Info,s.alias.index,aliasIndex,points,verifiedFields,points[op.Results[0]]);e!=nil{return fail(e.Error())}
            aliasAddress=op.Results[0];usedAddresses[aliasAddress]=true
        }
        if op.Op!=IRCall{continue}
        row,ok:=sourceCalls[op.Span]
        if !ok{return fail("unproved physical root call")}
        if callback:=s.callbacks[row.call];callback!=nil{
            if usedCalls[row.call]{return fail("duplicate actual caller callback call")}
            proof,e:=typedIRArchiveRootCutCallbackPhysical(p,b,f,s.root.owner.Info,callback,block.ID,i,op,points,verifiedFields,loopProof);if e!=nil{return fail(e.Error())}
            display,e:=budget.typeText(callback.signature);if e!=nil{return fail(e.Error())}
            proof.Site=row.site.Site;proof.Signature=display
            if e=budget.spendReceipt(18,display,proof.Site.SHA256,proof.ResultUse);e!=nil{return fail(e.Error())}
            out.CallbackCalls=append(out.CallbackCalls,proof);usedCalls[row.call]=true;continue
        }
        if stock:=s.bytesEqual[row.call];stock!=nil{
            if usedCalls[row.call]{return fail("duplicate actual canonical bytes.Equal call")}
            proof,e:=typedIRArchiveRootCutBytesEqualPhysical(p,b,f,s.root.owner.Info,stock,block.ID,i,op,points,verifiedFields,cutSymbols[stock.fn],cutIDs[stock.fn],budget,s.structured)
            if e!=nil{return fail(e.Error())}
            out.BytesEqualCalls=append(out.BytesEqualCalls,proof);usedCalls[row.call]=true;continue
        }
        if row.target==nil&&s.metadata!=nil&&row.call==s.metadata.call{
            if metadataCall!=nil||usedCalls[row.call]{return fail("duplicate actual opaque metadata call")}
            proof,e:=s.metadata.callPhysical(p,b,f,block.ID,i,op,points,verifiedFields,cutSymbols[s.metadata.method],cutIDs[s.metadata.method]);if e!=nil{return fail(e.Error())}
            metadataCall=proof;usedCalls[row.call]=true;usedMethodValues[proof.MethodValue]=true;continue
        }
        if row.target==nil{
            if row.site.Site.Kind!="builtin"||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=types.Universe.Lookup(row.site.Site.Name)||op.Callee!=0{return fail("different root builtin call")}
            continue
        }
        if usedCalls[row.call]{return fail("duplicate actual cut call")}
        usedCalls[row.call]=true
        target:=row.target.origin
        ref,ok:=b.Graph.Resolve(f.Instance,row.call.Fun)
        if !ok||ref.Origin!=target||ref.Instance!=cutIDs[target]||ref.Signature==nil||ref.DynamicInterface||
            !types.Identical(ref.Signature,target.Type())||!same(op.Type,ref.Signature)||op.Ellipsis||op.Spread||
            len(op.Places)!=0||len(op.Inputs)!=ref.Signature.Params().Len()||len(op.Results)!=ref.Signature.Results().Len(){return fail("different actual cut call/signature")}
        for j,id:=range op.Inputs{if !types.Identical(value(id),ref.Signature.Params().At(j).Type()){return fail("different cut argument ABI")}}
        for j,id:=range op.Results{if !types.Identical(value(id),ref.Signature.Results().At(j).Type()){return fail("different cut result ABI")}}
        after:=-1
        receipt:=typedIRArchiveRootCutIRCallRow{Declaration:row.target.row,Site:row.site.Site,Instance:ref.Instance,Symbol:cutSymbols[target],Block:block.ID,Instruction:i,
            Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...)}
        if ref.Kind==typedIRDirectFunction{
            if op.Symbol!=cutSymbols[target]||op.Instance!=ref.Instance||op.Callee!=0{return fail("different direct cut function symbol")}
        }else if ref.Kind==typedIRBoundMethod{
            if op.Symbol!=0||op.Instance!=0||op.Callee==0||usedMethodValues[op.Callee]||ref.Selection==nil||!typedIRArchiveClosureSelectionMatches(ref.Selection,row.site.Site)||
                ref.ReceiverMode!=typedIRPointerReceiver||len(ref.ReceiverPath)!=0{return fail("different actual concrete method cut invocation")}
            method,ok:=producer[op.Callee]
            if !ok||method.Op!=IRMethodRef||method.Symbol!=cutSymbols[target]||method.Instance!=ref.Instance||
                method.Span!=p.SpanNode(row.call.Fun)||method.Receiver!=IRReceiverPointer||len(method.FieldPath)!=0||len(method.Inputs)!=1||
                len(method.Results)!=1||method.Results[0]!=op.Callee||!same(method.Type,ref.Signature){return fail("different actual sampled method cut callable")}
            recv:=method.Inputs[0]
            sig:=target.Type().(*types.Signature)
            if sig.Recv()==nil||!types.Identical(ref.DeclaredReceiver,sig.Recv().Type())||!types.Identical(value(recv),sig.Recv().Type()){
                return fail("different actual selected cut receiver ABI")
            }
            recvOp,ok:=producer[recv];if !ok{return fail("missing cut receiver producer")}
            if fs,ok:=ast.Unparen(ref.ReceiverBase).(*ast.SelectorExpr);ok{
                if recvOp.Op!=IRAddress||len(recvOp.Places)!=1||verifiedFields[recvOp.Places[0]].expr!=fs||
                    recvOp.Span!=p.SpanNode(row.call.Fun)||len(recvOp.Results)!=1||recvOp.Results[0]!=recv{return fail("different actual implicit cut receiver address")}
                usedAddresses[recv]=true
            }else{
                id,ok:=ast.Unparen(ref.ReceiverBase).(*ast.Ident)
                if !ok||s.root.owner.Info.Uses[id]!=s.root.origin.Type().(*types.Signature).Recv()||recvOp.Op!=IRLoad||len(recvOp.Places)!=1||
                    recvOp.Places[0]==0||int(recvOp.Places[0])>=len(f.Places)||f.Places[recvOp.Places[0]].Kind!=IRPlaceSymbol||
                    f.Places[recvOp.Places[0]].Symbol!=f.Receiver||f.Places[recvOp.Places[0]].Span!=p.SpanNode(id){return fail("different actual root pointer cut receiver")}
            }
            sample,ok:=points[op.Callee]
            sampledReceiver,recvOK:=points[recv]
            if !ok||!recvOK||sample.block!=block.ID||sampledReceiver.block!=block.ID||sampledReceiver.index>=sample.index||sample.index>=i{return fail("different sampled method receiver/call order")}
            after=sample.index
            usedMethodValues[op.Callee]=true;receipt.MethodValue=op.Callee;receipt.ReceiverValue=recv
        }else{return fail("unproved actual cut callable kind")}
        if len(row.call.Args)!=len(op.Inputs){return fail("different explicit cut input arity")}
        for j,arg:=range row.call.Args{
            prior:=after
            var e error
            if s.metadata!=nil&&ast.Unparen(arg)==s.metadata.call{
                if row.call!=s.metadata.outer||j!=s.metadata.operand||metadataCall==nil||op.Inputs[j]!=metadataCall.Result||metadataCall.Block!=block.ID{return fail("different exact nested metadata result argument")}
                first,ok:=points[metadataCall.ReceiverBase];if !ok||first.block!=block.ID||first.index<=after||metadataCall.Instruction>=i||first.index>=metadataCall.Instruction{return fail("different nested metadata caller argument chronology")}
                after=metadataCall.Instruction
            }else{after,e=typedIRArchiveRootCutArgument(p,f,s.root.owner.Info,arg,op.Inputs[j],points,verifiedFields,block.ID,after,i)}
            if e!=nil{
                // The failed proof has no verified physical-row authority.
                // Report only this existing checked source/candidate join
                // boundary, not a private frame or an executable program.
                as:=p.SpanNode(ast.Unparen(arg));id:=op.Inputs[j];at,found:=points[id]
                kind:="missing";if found{kind=typedIRArchiveLocalOpName(at.op.Op)}
                return fail(fmt.Sprintf("%s; refused_argument target=%s ordinal=%d source_kind=%T source=%d:%d:%d candidate=%d producer_found=%t producer=%s producer_coord=%d:%d producer_source=%d:%d:%d bound_mask=%d input_count=%d place_count=%d prior=%d consumer=%d:%d",
                    e.Error(),row.target.row.ID,j,ast.Unparen(arg),as.File,as.Start,as.End,id,found,kind,at.block,at.index,at.op.Span.File,at.op.Span.Start,at.op.Span.End,
                    at.op.BoundMask,len(at.op.Inputs),len(at.op.Places),prior,block.ID,i))
            }
        }
        if e:=budget.spendReceipt(len(op.Inputs)+len(op.Results),receipt.Declaration.ID,receipt.Site.SHA256);e!=nil{return fail(e.Error())}
        out.Calls=append(out.Calls,receipt)
    }}
    for call,row:=range s.calls{if (row.target!=nil||s.metadata!=nil&&call==s.metadata.call||s.callbacks[call]!=nil||s.bytesEqual[call]!=nil)&&!usedCalls[call]{return fail("missing physical checked cut or caller callback call")}}
    if len(out.CallbackCalls)!=len(s.callbacks){return fail("different complete caller callback call roster")}
    if len(out.BytesEqualCalls)!=len(s.bytesEqual){return fail("different complete canonical bytes.Equal call roster")}
    if len(s.callbacks)!=0{if e:=typedIRArchiveRootCutCallbackStorage(p,f,out.CallbackCalls,loopProof);e!=nil{return fail(e.Error())}}
    if len(out.Calls)==0&&s.descriptor==nil||len(out.Calls)!=0&&s.descriptor!=nil{return fail("different physical checked cut roster")}
    out.SliceArgumentViews=typedIRArchiveRootCutSliceArgumentCount(s)
    out.Entry=f.Entry
    usedReadPlaces:=map[IRPlaceID]bool{}
    usedErrorPlaces:=map[IRPlaceID]bool{}
    usedSameOwnerErrorPlaces:=map[IRPlaceID]bool{}
    readOnlyPlaces:=map[IRPlaceID]bool{}
    readOnlySymbols:=map[IRSymbolID]bool{f.Receiver:true}
    for id:=range readPlaces{readOnlyPlaces[id]=true}
    for id:=range errorPlaces{readOnlyPlaces[id]=true;symbol:=f.Places[id].Symbol;if symbol==0{return fail("missing actual imported read-only symbol")};readOnlySymbols[symbol]=true}
    for id:=range sameOwnerErrorPlaces{readOnlyPlaces[id]=true;symbol:=f.Places[id].Symbol;if symbol==0{return fail("missing actual same-owner read-only symbol")};readOnlySymbols[symbol]=true}
    for id:=range allowedScalars{readOnlyPlaces[id]=true;symbol:=f.Places[id].Symbol;if symbol==0{return fail("missing actual imported scalar read-only symbol")};readOnlySymbols[symbol]=true}
    var readValueUses map[IRValueID]int
    var errorReturnParents map[ast.Node]ast.Node
    if len(errorPlaces)!=0||len(readPlaces)!=0||len(sameOwnerErrorPlaces)!=0{readValueUses=typedIRArchiveRootCutValueUses(f);errorReturnParents=typedIRArchiveRootCutParents(s.root.decl.Body)}
    if len(sameOwnerErrorPlaces)!=0{for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,c:=range op.SelectCases{if c.Channel!=0{readValueUses[c.Channel]++};if c.Send!=0{readValueUses[c.Send]++}}}}}
    if s.alias!=nil{if e:=typedIRArchiveRootCutAliasStorage(p,f,s.alias,aliasAddress,points);e!=nil{return fail(e.Error())}}
    for _,block:=range f.Blocks[1:]{for at,op:=range block.Instrs{
        if e:=typedIRArchiveRootCutReadOnlyStorage(f,op,readOnlyPlaces,readOnlySymbols);e!=nil{return fail(e.Error())}
        if e:=typedIRArchiveRootCutProjectedStorage(f,op);e!=nil{return fail(e.Error())}
        for _,id:=range op.Places{
            if readPlaces[id]!=nil||errorPlaces[id].object!=nil||sameOwnerErrorPlaces[id].object!=nil{
                if op.Op!=IRLoad||len(op.Places)!=1||len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]==0||int(op.Results[0])>=len(f.Values){return fail("unproved read-only place use")}
            }
        }
        switch op.Op{
        case IRLoad:
            if len(op.Places)==1{
                id:=op.Places[0]
                if expr:=readPlaces[id];expr!=nil{
                    if usedReadPlaces[id]{return fail("duplicate actual slice read")}
                    pl:=f.Places[id]
                    if e:=typedIRArchiveRootCutReadIndexPhysical(p,f,s.root.owner.Info,expr,pl,op,block.ID,at,points,verifiedFields);e!=nil{return fail(e.Error())}
                    sig,ok:=s.root.origin.Type().(*types.Signature);if !ok{return fail("different actual checked root result signature")}
                    if s.structuredContinue{
                        if !typedIRRootStructuredByteIndexSource(s.root.owner.Info,expr,errorReturnParents)||readValueUses[op.Results[0]]!=1{return fail("exact structured byte comparison readonly occurrence and sole use")}
                        // The full independently checked structured cursor
                        // rebinds this read to its exact comparison operand
                        // before a local report can become positive.
                    }else if e:=typedIRArchiveRootCutReadIndexConsumer(p,f,s.root.owner.Info,sig,expr,block.ID,at,op.Results[0],readValueUses,errorReturnParents);e!=nil{return fail(e.Error())}
                    sp,e:=spanRow(pl.Span);if e!=nil{return fail(e.Error())}
                    if e=budget.spendReceipt(4);e!=nil{return fail(e.Error())}
                    out.ReadIndexes=append(out.ReadIndexes,typedIRArchiveRootCutReadIndexRow{Span:sp,Place:id,Base:pl.Base,Index:pl.Index,Value:op.Results[0],Block:block.ID,Instruction:at})
                    usedReadPlaces[id]=true
                }else if read:=errorPlaces[id];read.object!=nil{
                    pl:=f.Places[id]
                    v:=op.Results[0]
                    if usedErrorPlaces[id]||op.Span!=pl.Span||f.Values[v].Span!=pl.Span||f.Values[v].Type!=pl.Type{return fail("different actual direct imported error load")}
                    sig,ok:=s.root.origin.Type().(*types.Signature);if !ok{return fail("different actual checked root result signature")}
                    if e:=typedIRArchiveRootCutReturnedReadPhysical(p,f,sig,read.expr,block.ID,at,v,readValueUses,errorReturnParents);e!=nil{return fail(e.Error())}
                    sp,e:=spanRow(pl.Span);if e!=nil{return fail(e.Error())}
                    if e=budget.spendReceipt(4,read.declaration.Package,read.declaration.Name,read.declaration.GoFile,read.declaration.GoSHA256,read.declaration.DeclarationSHA256,read.declaration.Type);e!=nil{return fail(e.Error())}
                    out.ErrorReads=append(out.ErrorReads,typedIRArchiveRootCutErrorReadRow{Declaration:read.declaration,Span:sp,Place:id,Symbol:pl.Symbol,Value:v,Block:block.ID,Instruction:at})
                    usedErrorPlaces[id]=true
                }else if read:=sameOwnerErrorPlaces[id];read.object!=nil{
                    if usedSameOwnerErrorPlaces[id]{return fail("duplicate actual same-owner error read")}
                    sig,ok:=s.root.origin.Type().(*types.Signature);if !ok{return fail("different actual checked root result signature")}
                    place,v,e:=typedIRArchiveRootCutSameOwnerErrorLoad(p,f,sig,read,block.ID,at,readValueUses,errorReturnParents)
                    if e!=nil{return fail(e.Error())};if place!=id{return fail("different exact same-owner error place occurrence")}
                    sp,e:=spanRow(f.Places[id].Span);if e!=nil{return fail(e.Error())}
                    if e=budget.spendReceipt(4,read.declaration.Package,read.declaration.Name,read.declaration.GoFile,read.declaration.GoSHA256,read.declaration.DeclarationSHA256,read.declaration.Type);e!=nil{return fail(e.Error())}
                    out.SameOwnerErrorReads=append(out.SameOwnerErrorReads,typedIRArchiveRootCutErrorReadRow{Declaration:read.declaration,Span:sp,Place:id,Symbol:f.Places[id].Symbol,Value:v,Block:block.ID,Instruction:at})
                    usedSameOwnerErrorPlaces[id]=true
                }
            }
        case IRAddress:
            if len(op.Results)!=1||!usedAddresses[op.Results[0]]{return fail("unproved physical root address effect")}
        case IRMethodRef:
            if len(op.Results)!=1||!usedMethodValues[op.Results[0]]{return fail("unproved physical root method value")}
        case IRCallInterface,IRMakeClosure,IRFuncRef,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer,IRManualInvoke,IRManualLocalResourceInvoke:
            return fail("unproved physical root callable effect")
        case IRStore:
            for j,id:=range op.Places{
                pl:=f.Places[id]
                if pl.Kind==IRPlaceSymbol{
                    if pl.Symbol==f.Receiver{return fail("unproved root receiver reassignment")}
                    if s.alias!=nil&&p.Symbols[pl.Symbol].Object==s.alias.local{
                        if j>=len(op.Inputs)||aliasAddress==0||op.Inputs[j]!=aliasAddress{return fail("different source slice-element alias store")}
                        aliasStores++
                        out.Alias=&typedIRArchiveRootCutAliasRow{IndexPlace:aliasIndex,AddressValue:aliasAddress,Local:pl.Symbol}
                    }
                }else if pl.Kind==IRPlaceField{
                    if verifiedFields[id].field==nil{return fail("unproved checked field store")}
                }else if pl.Kind!=IRPlaceBlank{return fail("unproved root store target")}
            }
        }
    }}
    if s.alias!=nil&&aliasStores!=1{return fail("different exact source alias storage roster")}
    if len(usedReadPlaces)!=len(readPlaces)||len(usedErrorPlaces)!=len(errorPlaces)||len(usedSameOwnerErrorPlaces)!=len(sameOwnerErrorPlaces){return fail("missing exact physical direct read-only source roster")}
    if s.metadata!=nil{
        proof,e:=s.metadata.physical(p,f,points,verifiedFields,metadataCall,out.Calls);if e!=nil{return fail(e.Error())};out.Metadata=proof
    }
    if s.descriptor!=nil{
        proof,e:=s.descriptor.physical(p,f,points,verifiedFields,budget)
        if e!=nil{return fail(e.Error())};out.ReceiverDescriptor=proof
    }
    // Retain actual typed physical rows for the next source emitter;
    // the receipt is not an executable program or a normalized AST.
    for j,id:=range append([]IRSymbolID{f.Receiver},f.Params...){
        row:=p.Symbols[id];display,e:=typeName(row.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(row.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(0,row.Name,display);e!=nil{return fail(e.Error())}
        out.FormalRows=append(out.FormalRows,typedIRArchiveLocalIRFormal{Index:j-1,Symbol:id,Name:row.Name,Type:display,Span:span})
    }
    for _,v:=range f.Values[1:]{
        display,e:=typeName(v.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(v.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(0,display);e!=nil{return fail(e.Error())}
        out.ValueRows=append(out.ValueRows,typedIRArchiveLocalIRValue{ID:v.ID,Type:display,Span:span})
    }
    for _,pl:=range f.Places[1:]{
        display,e:=typeName(pl.Type);if e!=nil{return fail(e.Error())}
        span,e:=spanRow(pl.Span);if e!=nil{return fail(e.Error())}
        name:="";if pl.Symbol!=0{name=p.Symbols[pl.Symbol].Name}
        kind:=typedIRArchiveLocalPlaceName(pl.Kind)
        if e=budget.spendReceipt(0,kind,display,name);e!=nil{return fail(e.Error())}
        out.PlaceRows=append(out.PlaceRows,typedIRArchiveLocalIRPlace{ID:pl.ID,Kind:kind,Type:display,Symbol:pl.Symbol,Name:name,Parent:pl.Parent,Base:pl.Base,Index:pl.Index,Field:append([]int(nil),pl.Field...),Span:span})
    }
    for _,block:=range f.Blocks[1:]{
        for i,op:=range block.Instrs{
            out.Instructions++;kind:=typedIRArchiveLocalOpName(op.Op)
            switch op.Op{case IRAddress:kind="address";case IRMethodRef:kind="method_ref";case IRComposite:kind="composite";case IRRangeInit:kind="range_init";case IRRangeNext:kind="range_next";case IRMake:if s.descriptor!=nil{kind="make"}}
            out.Operations[kind]++
            display,name:="","";var e error
            if op.Type!=0{display,e=typeName(op.Type);if e!=nil{return fail(e.Error())}}
            if op.Symbol!=0{name=p.Symbols[op.Symbol].Name}
            span,e:=spanRow(op.Span);if e!=nil{return fail(e.Error())}
            tokenText,valueText:="","";if op.Token!=token.ILLEGAL{tokenText=op.Token.String()};if op.Constant!=nil{valueText=op.Constant.ExactString()}
            if e=budget.spendReceipt(len(op.Inputs)+len(op.Results)+len(op.Places)+len(op.FieldPath),kind,display,name,tokenText,valueText);e!=nil{return fail(e.Error())}
            out.InstructionRows=append(out.InstructionRows,typedIRArchiveLocalIRInstruction{Block:block.ID,Index:i,Op:kind,Type:display,Symbol:op.Symbol,Name:name,
                Inputs:append([]IRValueID{},op.Inputs...),Results:append([]IRValueID{},op.Results...),Places:append([]IRPlaceID{},op.Places...),BoundMask:op.BoundMask,
                Token:tokenText,ScalarConstant:valueText,Instance:op.Instance,Callee:op.Callee,Spread:op.Spread,FieldPath:append([]int(nil),op.FieldPath...),Span:span})
        }
        termKind:=""
        switch block.Term.Kind{case IRJump:termKind="jump";case IRBranch:termKind="branch";case IRReturn:termKind="return";case IRUnreachable:termKind="unreachable";default:return fail("different actual root terminator")}
        termSpan,e:=spanRow(block.Term.Span);if e!=nil{return fail(e.Error())}
        if e=budget.spendReceipt(len(block.Term.Inputs)+len(block.Term.Targets),termKind);e!=nil{return fail(e.Error())}
        out.TerminatorRows=append(out.TerminatorRows,typedIRArchiveRootCutTerminatorRow{Block:block.ID,Kind:termKind,
            Inputs:append([]IRValueID{},block.Term.Inputs...),Targets:append([]IRBlockID{},block.Term.Targets...),UseResultSlots:block.Term.UseResultSlots,Span:termSpan})
        if block.Term.Kind==IRReturn{
            span,e:=spanRow(block.Term.Span);if e!=nil{return fail(e.Error())}
            if e=budget.spendReceipt(len(block.Term.Inputs));e!=nil{return fail(e.Error())}
            out.Returns=append(out.Returns,typedIRArchiveLocalIRReturn{Block:block.ID,Inputs:append([]IRValueID{},block.Term.Inputs...),UseResultSlots:block.Term.UseResultSlots,Span:span})
        }
    }
    if s.structured{receipt,e:=typedIRRootStructuredPhysical(p,b,f,s,out,budget);if e!=nil{return fail(e.Error())};out.Structured=receipt}
    return out,nil
}

func typedIRArchiveDiagnosticRootCutLocalIR(l *typedIRLoader, entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,root *typedIRArchiveFocusDecl, idx *typedIRArchiveFocusIndex, focus *typedIRArchiveDiagnosticFocusedCalls,
    cutRefs map[string]*typedIRArchiveFocusDecl, budget *typedIRArchiveFocusBudget,fragment bool,selectedRows ...map[string]typedIRSelectedListPackage)(out *typedIRArchiveRootCutIRReport){
    out=&typedIRArchiveRootCutIRReport{Schema:"go2rust-archive-diagnostic-root-cut-local-ir/v1",Status:"refused"}
    if root!=nil{out.Root=root.row.ID}
    fail:=func(reason string)*typedIRArchiveRootCutIRReport{
        return &typedIRArchiveRootCutIRReport{Schema:out.Schema,Root:out.Root,Declaration:out.Declaration,Status:"refused",Failure:reason}
    }
    defer func(){if recover()!=nil{out=fail("independent root-cut typed IR diagnostic interrupted")}}()
    if l==nil||l.c==nil||l.sizes==nil||root==nil||idx==nil||budget==nil||idx.byID[root.row.ID]!=root||idx.byOrigin[root.origin]!=root{return fail("different checked root-cut root")}
    decl:=root.row;out.Declaration=&decl
    plan,err:=typedIRArchiveFocusRootCutSource(l,entries,physical,root,focus,cutRefs,budget,selectedRows...)
    if err!=nil{return fail(err.Error())}
    width:=l.sizes.Sizeof(types.Typ[types.Int])*8
    if width!=32&&width!=64{return fail("different local checker target width")}
    p:=&IRProgram{Compiler:l.c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
        Symbols:make([]IRSymbol,1),IntBits:int(width),GoSizes:l.sizes,StockPaths:map[string]bool{},
        packageIDs:map[*types.Package]IRPackageID{root.owner.Type:1},fileIDs:map[*ast.File]IRFileID{},
        symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
    if len(root.owner.Info.InitOrder)>4096{return fail("focused root-cut checked initializer metadata exceeds bound")}
    p.Packages[1]=IRPackage{ID:1,Path:root.owner.ImportPath,Name:root.owner.Name,Source:root.owner,
        InitOrder:append([]*types.Initializer(nil),root.owner.Info.InitOrder...)}
    file,ok:=idx.files[root.file]
    if !ok||root.file==nil||file.raw.logical!=root.raw.logical||file.sha!=root.fileSHA||
        len(file.raw.raw)>8<<20||!bytes.Equal(file.raw.raw,root.raw.raw){return fail("different actual focused root-cut checked source file")}
    p.fileIDs[root.file]=1
    p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:file.raw.logical,
        Physical:l.c.fs.PositionFor(root.file.Pos(),false).Filename,Source:bytes.Clone(file.raw.raw),AST:root.file})
    p.Packages[1].Files=[]IRFileID{1}
    scope:=&typedIRArchiveFocusLocalScope{program:p,root:root,rootCuts:plan}
    graph,err:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{root.owner},[]typedIRRoot{{Func:root.origin}},nil,nil,nil,nil,scope)
    if err!=nil{return fail("focused root-cut checked instance graph: "+err.Error())}
    if !plan.matchesGraph(graph,root){return fail("different actual root and cut instance graph")}
    bindings,err:=newTypedIRInstanceBindings(p,graph);if err!=nil{return fail(err.Error())}
    if err=bindings.AddConcreteBodies();err!=nil{return fail(err.Error())}
    if len(p.Functions)!=1||p.Functions[0].Decl!=root.decl||p.Functions[0].Body!=root.decl.Body||
        p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0{return fail("different actual one-body root-cut shell")}
    scratch:=&typedIRBodyDiagnosticScratch{p:p,b:bindings,focusedExtent:scope}
    result,err:=scratch.probeFocusedMethod(scope)
    if err!=nil{return fail(err.Error())}
    if result.failure!=nil{return fail(result.stage+": "+result.failure.Error())}
    frame:=result.function
    if result.stage!="local_ir_checked"||result.bindings!=bindings||len(result.frames)!=1||frame!=p.Functions[0]||
        result.frames[0]!=frame||frame.Decl!=root.decl||frame.Body!=root.decl.Body||frame.Receiver==0||frame.InitOwner||
        p.Entry!=0||len(p.InitPackages)!=0||p.Packages[1].InitFunction!=0{return fail("different actual locally verified root-cut body")}
    r,err:=plan.verifiedIR(p,bindings,frame,budget)
    if err!=nil{return fail(err.Error())}
    if fragment{
        if plan.descriptor!=nil{r.Fragment=typedIRObserveFocusedRootDescriptorFragment(l,entries,physical,p,bindings,frame,plan,r,budget)}else{
            r.Fragment=typedIRObserveFocusedRootCutFragment(l,entries,physical,p,bindings,frame,plan,r,budget,selectedRows...)
        }
    }
    return r
}
