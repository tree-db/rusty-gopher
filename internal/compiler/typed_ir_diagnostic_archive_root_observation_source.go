package compiler

// Source/IR inspection only. Unlike the callable root-cut method credential,
// this plan admits a receiverless root with a checked mutable pointer formal
// for ordinary lowering and verification. The report observes typed physical
// CFG, places and effects; it is not an executable ABI or a cut implementation.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchiveRootObservationCall struct {
    source *ast.CallExpr
    edge typedIRArchiveDiagnosticFocusedCall
    origin *types.Func
    selection *types.Selection
    discardedResults bool // exact checked result-bearing call used as an expression statement
}
type typedIRArchiveRootObservationGlobal struct {
    object types.Object
    file *ast.File
    span [2]int
    hash string
    logical string
    kind string
}
type typedIRArchiveFocusRootObservationPlan struct {
    root *typedIRArchiveFocusDecl
    focus *typedIRArchiveDiagnosticFocusedCalls
    formal *types.Var
    formalIndex int
    readOnlyTuple *typedIRArchiveReadOnlyTupleSource
    readOnlyScalar *typedIRArchiveReadOnlyScalarSource
    readOnlyLexical *typedIRArchiveReadOnlyLexicalSource
    readOnlyScalarSwitch *typedIRFocusedScalarSwitchSource
    scalarReads map[*ast.SelectorExpr]typedIRRootCutImportedScalarRead
    targets map[*types.Func]*typedIRArchiveFocusDecl // nil only for exact checked opaque SDK target
    calls map[*ast.CallExpr]typedIRArchiveRootObservationCall
    globals map[types.Object]typedIRArchiveRootObservationGlobal
    locals map[types.Object]bool
    stockReceivers map[types.Object]bool
}

// The canonical imported checked objects are observed; this does not
// authenticate a runtime implementation or admit a stock provider.
func typedIRArchiveRootObservationSDK(info *types.Info,call *ast.CallExpr,fn *types.Func,sel *types.Selection,rows map[string]typedIRSelectedListPackage) bool {
    if fn==nil||fn.Pkg()==nil||fn.Origin()!=fn||len(call.Args)!=1||call.Ellipsis.IsValid(){return false}
    pkg:=fn.Pkg(); row,ok:=rows[pkg.Path()]
    if !ok||row.ImportPath!=pkg.Path()||!row.Standard||!row.Goroot{return false}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        sig.Params().Len()!=1||sig.Results().Len()!=1{return false}
    if pkg.Path()=="errors" {
        return fn.Name()=="New"&&sel==nil&&sig.Recv()==nil&&pkg.Scope().Lookup("New")==fn&&
            types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])&&types.Identical(sig.Results().At(0).Type(),types.Universe.Lookup("error").Type())
    }
    if pkg.Path()!="encoding/binary"||sel==nil||sel.Kind()!=types.MethodVal||sel.Obj()!=fn||sel.Indirect()||len(sel.Index())!=1||sig.Recv()==nil{return false}
    var width types.BasicKind
    switch fn.Name(){case "Uint16":width=types.Uint16;case "Uint32":width=types.Uint32;case "Uint64":width=types.Uint64;default:return false}
    if !types.Identical(sig.Params().At(0).Type(),types.NewSlice(types.Typ[types.Uint8]))||!types.Identical(sig.Results().At(0).Type(),types.Typ[width]){return false}
    method,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr);if !ok||info.Selections[method]!=sel{return false}
    receiver,ok:=ast.Unparen(method.X).(*ast.SelectorExpr);if !ok||info.Selections[receiver]!=nil{return false}
    variable,ok:=info.Uses[receiver.Sel].(*types.Var)
    if !ok||variable.Pkg()!=pkg||pkg.Scope().Lookup(variable.Name())!=variable||
        (variable.Name()!="LittleEndian"&&variable.Name()!="BigEndian")||
        !types.Identical(variable.Type(),sig.Recv().Type())||!types.Identical(sel.Recv(),sig.Recv().Type()){return false}
    importID,ok:=ast.Unparen(receiver.X).(*ast.Ident);if !ok{return false}
    imported,ok:=info.Uses[importID].(*types.PkgName)
    if !ok||imported.Imported()!=pkg{return false}
    found:=types.NewMethodSet(variable.Type()).Lookup(pkg,fn.Name())
    return found!=nil&&found.Obj()==fn&&found.Kind()==types.MethodVal&&len(found.Index())==1&&found.Index()[0]==sel.Index()[0]
}

func typedIRArchiveRootObservationGlobalSource(l *typedIRLoader,root *typedIRArchiveFocusDecl,physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,
    rows map[string]typedIRSelectedListPackage,object types.Object,budget *typedIRArchiveFocusBudget)(typedIRArchiveRootObservationGlobal,error){
    fail:=func()(typedIRArchiveRootObservationGlobal,error){return typedIRArchiveRootObservationGlobal{},fmt.Errorf("unproved checked root observation package value")}
    if object==nil||object.Pkg()!=root.owner.Type||object.Parent()!=root.owner.Type.Scope()||root.owner.Type.Scope().Lookup(object.Name())!=object{return fail()}
    found:=typedIRArchiveRootObservationGlobal{}
    for _,file:=range root.owner.Files{
        for _,decl:=range file.Decls{
            g,ok:=decl.(*ast.GenDecl);if !ok||(g.Tok!=token.CONST&&g.Tok!=token.VAR){continue}
            for _,spec:=range g.Specs{
                v,ok:=spec.(*ast.ValueSpec);if !ok{continue}
                for j,id:=range v.Names{
                    if root.owner.Info.Defs[id]!=object{continue}
                    if found.object!=nil||len(v.Values)!=len(v.Names){return fail()}
                    expr:=v.Values[j]
                    kind:=""
                    switch o:=object.(type){
                    case *types.Const:
                        tv,ok:=root.owner.Info.Types[expr]
                        if g.Tok!=token.CONST||!ok||tv.Value==nil||o.Val()==nil||
                            tv.Value.Kind()!=o.Val().Kind()||tv.Value.ExactString()!=o.Val().ExactString(){return fail()}
                        kind="checked_constant"
                    case *types.Var:
                        if g.Tok!=token.VAR||!types.Identical(o.Type(),types.Universe.Lookup("error").Type()){return fail()}
                        call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok{return fail()}
                        fn,sel,generic,callKind:=typedIRArchiveDiagnosticCallObject(root.owner.Info,call.Fun)
                        origin,ok:=fn.(*types.Func)
                        if !ok||generic||callKind!="direct_function"||origin.Pkg()==nil||origin.Pkg().Path()!="errors"||
                            !typedIRArchiveRootObservationSDK(root.owner.Info,call,origin,sel,rows){return fail()}
                        tv,ok:=root.owner.Info.Types[call.Args[0]]
                        if !ok||tv.Value==nil||tv.Value.Kind()!=constant.String{return fail()}
                        kind="caller_owned_error_source_cut"
                    default:return fail()
                    }
                    raw,ok:=physical[root.owner.ImportPath][file];tf:=l.c.fs.File(file.Pos())
                    if !ok||tf==nil||tf.Size()!=len(raw.raw)||l.c.fs.File(v.Pos())!=tf||l.c.fs.File(v.End())!=tf{return fail()}
                    lo,hi:=tf.Offset(v.Pos()),tf.Offset(v.End())
                    if lo<0||hi<=lo||hi>len(raw.raw){return fail()}
                    if err:=budget.spendHash(hi-lo);err!=nil{return typedIRArchiveRootObservationGlobal{},err}
                    found=typedIRArchiveRootObservationGlobal{object:object,file:file,span:[2]int{lo,hi},hash:externalSHA(raw.raw[lo:hi]),logical:raw.logical,kind:kind}
                }
            }
        }
    }
    if found.object!=object{return fail()}
    return found,nil
}

func typedIRArchiveFocusRootObservationSource(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,
    cutRefs map[string]*typedIRArchiveFocusDecl,budget *typedIRArchiveFocusBudget)(*typedIRArchiveFocusRootObservationPlan,error){
    fail:=func(reason string)(*typedIRArchiveFocusRootObservationPlan,error){return nil,fmt.Errorf("focused root observation source: %s",reason)}
    if l==nil||l.c==nil||l.c.fs==nil||root==nil||budget==nil||focus==nil||
        !focus.RootCutsOnly||!focus.CompleteRootCutCensus||focus.Complete||focus.Status!="complete_root_cut_census"||
        focus.Root!=root.row.ID||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||len(focus.CutDeclarations)!=len(cutRefs)||
        len(cutRefs)>32||len(focus.Sites)>128||focus.VisitedNodes<=0||focus.VisitedNodes>4096||
        root.row.End-root.row.Start>64<<10{return fail("exact bounded checked root and cut receipt")}
    sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
    scalarOnly:=len(cutRefs)==0&&e==nil&&owner==nil&&typedIRArchiveReadOnlyScalarSignature(sig)
    lexicalOnly:=e==nil&&owner==nil&&typedIRArchiveReadOnlyLexicalSignature(sig)
    var switchSource *typedIRFocusedScalarSwitchSource
    if e==nil&&owner==nil&&sig!=nil{switchSource=typedIRFocusedScalarSwitchAST(root.owner.Info,sig,root.decl.Body)}
    switchOnly:=switchSource!=nil
    if switchOnly&&(len(cutRefs)==0||scalarOnly||lexicalOnly){return fail("exclusive bounded scalar switch cut mode")}
    if len(cutRefs)==0&&!scalarOnly&&!lexicalOnly{return fail("exact bounded checked root and cut receipt")}
    if e!=nil||sig==nil||owner!=nil||sig.Recv()!=nil||sig.Variadic(){return fail("ordinary checked receiverless root")}
    if scalarOnly||lexicalOnly||switchOnly{
        if len(root.owner.Files)>256{return fail("bounded scalar owner source files")};work:=0
        for _,file:=range root.owner.Files{for _,decl:=range file.Decls{work++;if g,ok:=decl.(*ast.GenDecl);ok{for _,spec:=range g.Specs{work++;if v,ok:=spec.(*ast.ValueSpec);ok{work+=len(v.Names)}}};if work>16384{return fail("bounded scalar owner declaration work")}}}
    }
    plan:=&typedIRArchiveFocusRootObservationPlan{root:root,focus:focus,formalIndex:-1,targets:map[*types.Func]*typedIRArchiveFocusDecl{},
        calls:map[*ast.CallExpr]typedIRArchiveRootObservationCall{},globals:map[types.Object]typedIRArchiveRootObservationGlobal{},locals:map[types.Object]bool{},stockReceivers:map[types.Object]bool{},scalarReads:map[*ast.SelectorExpr]typedIRRootCutImportedScalarRead{}}
    info:=root.owner.Info
    paramNames:=map[*types.Var]bool{}
    for _,field:=range root.decl.Type.Params.List{for _,name:=range field.Names{
        v,ok:=info.Defs[name].(*types.Var);if !ok||name.Name=="_"||paramNames[v]||!types.Identical(info.TypeOf(field.Type),v.Type()){return fail("exact checked named root formal")}
        paramNames[v]=true
    }}
    if len(paramNames)!=sig.Params().Len(){return fail("complete checked formal source roster")}
    for i:=0;i<sig.Params().Len();i++{
        v:=sig.Params().At(i)
        if !paramNames[v]{return fail("different actual signature parameter object")}
        plan.locals[v]=true
        ptr,ok:=types.Unalias(v.Type()).(*types.Pointer);if !ok{continue}
        named,ok:=types.Unalias(ptr.Elem()).(*types.Named)
        if !ok||named.Obj()==nil||named.Obj().Pkg()==nil||named.Obj().Pkg().Scope().Lookup(named.Obj().Name())!=named.Obj()||
            typedIRParamLen(named.TypeParams())!=0||(named.TypeArgs()!=nil&&named.TypeArgs().Len()!=0)||plan.formal!=nil{return fail("one checked nominal pointer formal")}
        if _,ok:=named.Underlying().(*types.Struct);!ok{return fail("one checked nominal record pointer formal")}
        plan.formal=v;plan.formalIndex=i
    }
    if plan.formal==nil&&!scalarOnly&&!lexicalOnly&&!switchOnly&&!typedIRArchiveReadOnlyTupleSignature(sig){return fail("one checked nominal record pointer formal")}
    for i:=0;i<sig.Results().Len();i++{v:=sig.Results().At(i);plan.locals[v]=true}
    checkedTypes:=[]types.Type{sig}
    for _,row:=range focus.CutDeclarations{
        d:=cutRefs[row.ID]
        if d==nil||d.row!=row||d.origin==nil||d.origin.Origin()!=d.origin||d.origin==root.origin||d.owner==nil||d.owner.Type==nil||
            d.owner.Info==nil||d.decl==nil||d.owner.Info.Defs[d.decl.Name]!=d.origin||d.origin.Pkg()!=d.owner.Type||
            row.Generic||row.Status!="source_checked_unprobed"||d.decl.Body==nil||plan.targets[d.origin]!=nil{return fail("exact checked unexpanded source cut")}
        cs,ok:=d.origin.Type().(*types.Signature)
        if lexicalOnly&&(!ok||!typedIRArchiveLexicalCallableSignature(cs)){return fail("bounded receiverless primitive lexical cut signature")}
        if switchOnly&&(!ok||d.owner!=root.owner||!typedIRFocusedScalarSwitchSignature(cs)){return fail("bounded same-owner scalar switch direct cut signature")}
        if !ok||cs.Variadic()||typedIRParamLen(cs.TypeParams())!=0||typedIRParamLen(cs.RecvTypeParams())!=0{return fail("exact nongeneric cut signature")}
        shown,e:=budget.typeText(cs);if e!=nil||shown!=row.Signature{return fail("different actual checked cut signature")}
        checkedTypes=append(checkedTypes,cs);plan.targets[d.origin]=d
    }
    tf:=l.c.fs.File(root.file.Pos());if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different actual root physical file")}
    sites:=map[[2]int]typedIRArchiveDiagnosticFocusedCall{}
    for _,edge:=range focus.Sites{
        s:=edge.Site;key:=[2]int{s.Start,s.End}
        if s.Owner!=root.row.ID||s.GoFile!=root.row.GoFile||s.GoSHA256!=root.fileSHA||s.Invocation!="call"||
            s.Generic||s.ClosureDepth!=0||s.Start<root.row.Start||s.End<=s.Start||s.End>root.row.End||sites[key].Site.Owner!=""{return fail("exact ordinary root source site")}
        if scalarOnly&&s.Kind!="conversion"{return fail("zero-cut scalar source permits checked conversions only")}
        if switchOnly&&s.Kind!="conversion"&&s.Kind!="direct_function"{return fail("scalar switch permits exact checked conversions and direct function cuts only")}
        switch s.Kind{
        case "direct_method","direct_function":if edge.Boundary!="explicit_root_cut"||cutRefs[s.Target]==nil{return fail("exact checked direct source cut")}
        case "opaque_callable":if edge.Boundary!="opaque_package"||s.Target!=""||entries[s.Package]!=nil{return fail("exact checked opaque package source")}
        case "builtin","conversion":if edge.Boundary!=""||s.Target!=""{return fail("ordinary builtin or conversion source")}
        default:return fail("dynamic or unproved root source effect")
        }
        sites[key]=edge
    }
    callNames:=map[*ast.Ident]types.Object{}
    discardedCalls:=map[*ast.CallExpr]bool{}
    stockReceivers:=map[*ast.Ident]types.Object{}
    matched:=map[[2]int]bool{}
    usedTargets:=map[*types.Func]bool{}
    problem:=""
    scalarNames:=map[*ast.Ident]*types.Var{}
    scalarDecls:=map[*types.Var]typedIRRootCutImportedScalarDecl{}
    var parents map[ast.Node]ast.Node;if scalarOnly||lexicalOnly{parents=typedIRArchiveRootCutParents(root.decl.Body)}
    lexicalSDK:=map[string][]byte{}
    ast.Inspect(root.decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        if expr,ok:=n.(ast.Expr);ok{if tv,exists:=info.Types[expr];exists&&tv.Type!=nil{
            if b,ok:=tv.Type.(*types.Basic);!ok||b.Kind()!=types.Invalid{checkedTypes=append(checkedTypes,tv.Type)}
        }}
        switch x:=n.(type){
        case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt,*ast.RangeStmt,*ast.TypeSwitchStmt:
            problem="unproved root observation callback or control";return false
        case *ast.SwitchStmt:
            if !switchOnly||x!=switchSource.switchNode{problem="unproved root observation callback or control";return false}
        case *ast.UnaryExpr:
            if x.Op==token.AND||x.Op==token.ARROW{problem="unproved root observation address or channel";return false}
        case *ast.SelectorExpr:
            if scalarOnly&&info.Selections[x]==nil{
                if obj,ok:=info.Uses[x.Sel].(*types.Var);ok&&obj.Pkg()!=nil&&obj.Pkg()!=root.owner.Type{
                    read,e:=typedIRArchiveRootCutScalarReadSource(l,entries,physical,root,x,parents,scalarDecls,budget)
                    if e!=nil{problem=e.Error();return false}
                    if len(plan.scalarReads)>=32||plan.scalarReads[x].expr!=nil{problem="bounded unique imported scalar source occurrences";return false}
                    plan.scalarReads[x]=read;scalarNames[x.Sel]=obj
                }
            }
        case *ast.Ident:
            if v,ok:=info.Defs[x].(*types.Var);ok&&x.Name!="_"{
                if v.IsField()||v.Pkg()!=root.owner.Type||v.Parent()==root.owner.Type.Scope(){problem="different checked local source object";return false}
                plan.locals[v]=true
            }
        case *ast.ExprStmt:
            // The directly sampled expression-statement call, not any
            // result-producing argument nested within it, is discarded.
            if call,ok:=ast.Unparen(x.X).(*ast.CallExpr);ok{discardedCalls[call]=true}
        case *ast.CallExpr:
            if l.c.fs.File(x.Pos())!=tf||l.c.fs.File(x.End())!=tf{problem="different physical root call file";return false}
            lo,hi:=tf.Offset(x.Pos()),tf.Offset(x.End());key:=[2]int{lo,hi}
            edge,ok:=sites[key]
            if !ok||matched[key]||externalSHA(root.raw.raw[lo:hi])!=edge.Site.SHA256||x.Ellipsis.IsValid(){problem="different exact source call occurrence";return false}
            matched[key]=true
            object,sel,generic,kind:=typedIRArchiveDiagnosticCallObject(info,x.Fun)
            if generic||(kind!=edge.Site.Kind&&edge.Site.Kind!="opaque_callable"){problem="different checked root call shape";return false}
            row:=typedIRArchiveRootObservationCall{source:x,edge:edge,selection:sel}
            plan.calls[x]=row
            if kind=="conversion"{return true}
            var ident *ast.Ident
            switch f:=ast.Unparen(x.Fun).(type){case *ast.Ident:ident=f;case *ast.SelectorExpr:ident=f.Sel}
            if ident==nil||object==nil||info.Uses[ident]!=object||callNames[ident]!=nil{problem="different actual root callable identity";return false}
            callNames[ident]=object
            if kind=="builtin"{
                if object.Parent()!=types.Universe||types.Universe.Lookup(object.Name())!=object||edge.Site.Name!=object.Name()||
                    (object.Name()!="len"&&object.Name()!="cap"&&object.Name()!="make"){problem="unproved actual root builtin";return false}
                return true
            }
            fn,ok:=object.(*types.Func)
            if !ok||fn.Origin()!=fn||fn.Pkg()==nil||fn.Pkg().Path()!=edge.Site.Package||fn.Name()!=edge.Site.Name||
                (kind!="direct_method"&&kind!="direct_function"){problem="different checked root callable origin";return false}
            if kind=="direct_method"{
                if sel==nil||sel.Obj()!=fn||!typedIRArchiveClosureSelectionMatches(sel,edge.Site){problem="different actual root method selection";return false}
            }else if sel!=nil{problem="different actual root function selection";return false}
            if edge.Site.Kind=="opaque_callable"{
                if lexicalOnly{
                    if !typedIRArchiveLexicalSDK(info,x,fn,sel,rows,budget,lexicalSDK){problem="unproved checked opaque lexical SDK callable";return false}
                }else if !typedIRArchiveRootObservationSDK(info,x,fn,sel,rows){problem="unproved checked opaque SDK callable";return false}
                if sel!=nil{meth:=ast.Unparen(x.Fun).(*ast.SelectorExpr);rec:=ast.Unparen(meth.X).(*ast.SelectorExpr);stockReceivers[rec.Sel]=info.Uses[rec.Sel];plan.stockReceivers[info.Uses[rec.Sel]]=true}
                plan.targets[fn]=nil
            }else if d:=plan.targets[fn];d==nil||d.row.ID!=edge.Site.Target{problem="different exact checked direct cut";return false}
            signature,ok:=fn.Type().(*types.Signature)
            if !ok{problem="different checked root callable signature";return false}
            row.origin=fn;row.discardedResults=discardedCalls[x]&&signature.Results().Len()>0
            plan.calls[x]=row;usedTargets[fn]=true;checkedTypes=append(checkedTypes,fn.Type())
        }
        return true
    })
    if problem!=""{return fail(problem)}
    if len(matched)!=len(sites)||len(usedTargets)!=len(plan.targets)||len(plan.targets)>40{return fail("complete exact source call and target census")}
    ast.Inspect(root.decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        id,ok:=n.(*ast.Ident);if !ok{return true}
        if id.Name=="_"{return true}
        if info.Defs[id]!=nil{return true}
        obj:=info.Uses[id]
        if obj==nil{problem="unproved source identifier";return false}
        if plan.locals[obj]||callNames[id]==obj||stockReceivers[id]==obj||scalarNames[id]==obj{return true}
        switch o:=obj.(type){
        case *types.TypeName,*types.PkgName:return true
        case *types.Nil:if o==types.Universe.Lookup("nil"){return true}
        case *types.Const:
            if o.Parent()==types.Universe&&types.Universe.Lookup(o.Name())==o{return true}
            if plan.globals[obj].object==obj{return true}
            if (scalarOnly||lexicalOnly)&&len(plan.globals)>=32{problem="bounded scalar constant source roster";return false}
            if lexicalOnly&&o.Pkg()!=root.owner.Type{
                sel,ok:=parents[id].(*ast.SelectorExpr)
                g,e:=typedIRArchiveLexicalImportedConstant(info,sel,o,rows,budget,lexicalSDK)
                if !ok||e!=nil{problem="unproved canonical lexical imported constant";return false}
                plan.globals[obj]=g;return true
            }
            g,e:=typedIRArchiveRootObservationGlobalSource(l,root,physical,rows,obj,budget)
            if e==nil{plan.globals[obj]=g;return true}
        case *types.Var:
            if lexicalOnly{problem="unproved lexical nonlocal variable or field";return false}
            if o.IsField(){return true}
            if plan.globals[obj].object==obj{return true}
            g,e:=typedIRArchiveRootObservationGlobalSource(l,root,physical,rows,obj,budget)
            if e==nil{plan.globals[obj]=g;return true}
        }
        problem="unproved root source identifier object";return false
    })
    if problem!=""{return fail(problem)}
    if e:=typedIRArchiveRootCutTypeExtent(checkedTypes);e!=nil{return fail(e.Error())}
    if scalarOnly{
        scalar,err:=typedIRArchiveCheckReadOnlyScalarSource(plan,sig);if err!=nil{return fail(err.Error())};plan.readOnlyScalar=scalar
    }else if lexicalOnly{
        lexical,err:=typedIRArchiveCheckReadOnlyLexicalSource(plan,sig,lexicalSDK);if err!=nil{return fail(err.Error())};plan.readOnlyLexical=lexical
    }else if switchOnly{
        if plan.formal!=nil||plan.formalIndex!=-1||len(plan.globals)!=0||len(plan.scalarReads)!=0||len(plan.stockReceivers)!=0||len(switchSource.calls)==0{return fail("exact read-only scalar switch storage and cut mode")}
        direct:=0
        for expr,row:=range plan.calls{if row.origin!=nil{
            target:=switchSource.calls[expr]
            if target==nil||row.origin!=target||row.selection!=nil||row.discardedResults||row.edge.Site.Kind!="direct_function"||plan.targets[target]==nil{return fail("exact same-owner checked scalar switch call census")};direct++
        }}
        if direct!=len(switchSource.calls){return fail("complete checked scalar switch direct calls")}
        plan.readOnlyScalarSwitch=switchSource
    }else if plan.formal==nil{
        tuple,err:=typedIRArchiveCheckReadOnlyTupleSource(plan,sig);if err!=nil{return fail(err.Error())};plan.readOnlyTuple=tuple
    }
    return plan,nil
}

func(p *typedIRArchiveFocusRootObservationPlan) matchesRoot(root *typedIRArchiveFocusDecl)bool{
    if p==nil||root==nil||p.root!=root||p.focus==nil{return false}
    if p.readOnlyScalar==nil&&(len(p.targets)==0||len(p.calls)==0){return false}
    sig,owner,e:=typedIRArchiveFocusLocalSignature(root)
    if e!=nil||owner!=nil||sig==nil||sig.Recv()!=nil{return false}
    if p.readOnlyScalarSwitch!=nil{return p.readOnlyScalar==nil&&p.readOnlyLexical==nil&&p.readOnlyTuple==nil&&p.formal==nil&&p.formalIndex==-1&&p.readOnlyScalarSwitch.signature==sig&&typedIRFocusedScalarSwitchSignature(sig)&&len(p.targets)>0&&len(p.globals)==0&&len(p.scalarReads)==0&&len(p.stockReceivers)==0}
    if p.readOnlyScalar!=nil{return p.readOnlyTuple==nil&&len(p.targets)==0&&p.formal==nil&&p.formalIndex==-1&&p.readOnlyScalar.signature==sig&&typedIRArchiveReadOnlyScalarSignature(sig)&&len(p.scalarReads)>0}
    if p.readOnlyLexical!=nil{return p.readOnlyScalar==nil&&p.readOnlyTuple==nil&&p.formal==nil&&p.formalIndex==-1&&p.readOnlyLexical.signature==sig&&typedIRArchiveReadOnlyLexicalSignature(sig)}
    if p.readOnlyTuple!=nil{return p.formal==nil&&p.formalIndex==-1&&p.readOnlyTuple.signature==sig&&typedIRArchiveReadOnlyTupleSignature(sig)}
    return p.formal!=nil&&p.formalIndex>=0&&p.formalIndex<sig.Params().Len()&&sig.Params().At(p.formalIndex)==p.formal
}
func(p *typedIRArchiveFocusRootObservationPlan) matchesGraph(q *typedIRInstanceGraph,root *typedIRArchiveFocusDecl)bool{
    if !p.matchesRoot(root)||q==nil||len(q.decls)!=1||len(q.initOwners)!=0||len(q.closures)!=0||
        len(q.instances)!=len(p.targets)+1||q.expanded!=len(q.instances){return false}
    seen:=map[*types.Func]bool{}
    for _,x:=range q.Instances(){
        if x==nil||x.Origin==nil||seen[x.Origin]||len(x.Args)!=0||x.InitOwner||x.Manual!=nil||x.LocalResource!=nil{return false}
        seen[x.Origin]=true
        original,ok:=x.Origin.Type().(*types.Signature)
        if !ok||!typedIRRootCutSignatureEqual(x.Signature,original){return false}
        if x.Origin==root.origin{
            if x.External||x.Decl!=root.decl||x.Package!=root.owner{return false}
        }else{
            if _,ok:=p.targets[x.Origin];!ok||!x.External||x.Decl!=nil||x.Package!=q.packages[x.Origin.Pkg()]{return false}
        }
    }
    return seen[root.origin]&&len(seen)==len(p.targets)+1
}
