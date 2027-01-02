package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// A provisional direct fmt method candidate is not emission authority.
// It is recorded only when the existing ordinary formatter proof selects
// the exact Error/String method. Once the actual concrete body is bound,
// the independent effect and whole-command use census seals the marker.
type typedIRFmtRecoveryKey struct{
    dynamic IRTypeID
    method typedIRMethodID
}
type typedIRFmtRecoveryCandidate struct{
    dynamic *typedIRDynamicType
    method *typedIRMethodBinding
    decl *ast.FuncDecl
    total bool // exact local total effect closure, never catcher authority
    genericRecord bool // independent scalar generic value record receipt
}
type typedIRFmtRecoveryPlan struct{
    program *IRProgram
    planner *typedIRInterfacePlanner
    methods map[typedIRFmtRecoveryKey]IRSymbolID
    totals map[typedIRFmtRecoveryKey]IRSymbolID
    traps map[typedIRRecoverSite]IRInstr
    consumed map[typedIRRecoverSite]bool
    registered map[typedIRFmtRecoveryKey]int
    pointerTraps map[typedIRRecoverSite]typedIRFmtPointerTrap
    pointerMethods map[typedIRFmtRecoveryKey]bool
}
func typedIRFmtRecoveryScalar(t types.Type)bool{
    return typedIRRecoverScalar(t)
}
func typedIRFmtRecoveryKind(plan *typedIRStdCallPlan)bool{
    if plan==nil{return false}
    switch plan.kind{
    case typedIRStdPrint,typedIRStdPrintln,typedIRStdPrintf,typedIRStdSprint,typedIRStdSprintf,typedIRStdSprintln:return true
    }
    return false
}
func typedIRFmtRecoveryDecl(p *IRProgram,d *typedIRDynamicType,m *typedIRMethodBinding,totalRecord ...bool)(*ast.FuncDecl,*Package,bool){
    if p==nil||d==nil||m==nil||m.Method==nil||m.Selection==nil||m.Method.Origin()!=m.Method||
        m.Selection.Obj()!=m.Method||len(m.Index)!=1||len(m.Selection.Index())!=1||
        !types.Identical(m.Receiver,d.Go)||m.Method.Pkg()==nil{return nil,nil,false}
    // Direct non-generic scalar value receivers stay unchanged. A
    // pointer is eligible only for the separate direct scalar/record
    // receiver source and physical sampling proof below.
    named,ok:=types.Unalias(d.Go).(*types.Named)
    if !ok||named.TypeParams().Len()!=0||named.TypeArgs().Len()!=0||!typedIRFmtRecoveryScalar(named){
        if _,_,pointer:=typedIRFmtPointerReceiver(d.Go);!pointer&&
            !(len(totalRecord)==1&&totalRecord[0]&&typedIRFmtTotalRecord(d.Go)!=nil){return nil,nil,false}
    }
    sig,ok:=m.Method.Type().(*types.Signature)
    if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),d.Go)||
        sig.Params().Len()!=0||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
        !types.Identical(sig.Results().At(0).Type(),types.Typ[types.String]){return nil,nil,false}
    id:=p.packageIDs[m.Method.Pkg()]
    if id==0||int(id)>=len(p.Packages){return nil,nil,false}
    pkg:=p.SourcePackage(id)
    if pkg==nil||pkg.Type!=m.Method.Pkg()||pkg.Info==nil{return nil,nil,false}
    var decl *ast.FuncDecl
    for _,file:=range pkg.Files{for _,node:=range file.Decls{
        if f,ok:=node.(*ast.FuncDecl);ok&&pkg.Info.Defs[f.Name]==m.Method{
            if decl!=nil{return nil,nil,false};decl=f
        }
    }}
    if decl==nil||decl.Body==nil{return nil,nil,false}
    return decl,pkg,true
}
func typedIRFmtRecoverySafeBinary(t token.Token)bool{
    switch t{
    case token.ADD,token.SUB,token.MUL,token.QUO,token.REM,token.AND,token.OR,token.XOR,token.AND_NOT,
        token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.LAND,token.LOR:return true
    }
    return false
}
func typedIRFmtRecoverySafeUnary(t token.Token)bool{
    return t==token.ADD||t==token.SUB||t==token.XOR||t==token.NOT
}
func typedIRFmtRecoverySource(decl *ast.FuncDecl,pkg *Package)bool{
    if decl==nil||pkg==nil||pkg.Info==nil{return false}
    var pointer *typedIRFmtPointerSourcePlan
    if obj,_:=pkg.Info.Defs[decl.Name].(*types.Func);obj!=nil{
        if sig,_:=obj.Type().(*types.Signature);sig!=nil&&sig.Recv()!=nil{
            if _,_,isPointer:=typedIRFmtPointerReceiver(sig.Recv().Type());isPointer{
                var valid bool;pointer,valid=typedIRFmtPointerSource(decl,pkg);if !valid{return false}
            }
        }
    }
    ok:=true;nodes:=0
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if n==nil||!ok{return false};nodes++;if nodes>256{ok=false;return false}
        switch x:=n.(type){
        case *ast.BlockStmt,*ast.ParenExpr,*ast.BasicLit:
        case *ast.ReturnStmt:ok=len(x.Results)==1
        case *ast.IfStmt:ok=x.Init==nil
        case *ast.AssignStmt:
            ok=x.Tok==token.DEFINE&&len(x.Lhs)==1&&len(x.Rhs)==1
            if ok{_,ok=x.Lhs[0].(*ast.Ident)}
        case *ast.ExprStmt:
            c,yes:=x.X.(*ast.CallExpr);if !yes{ok=false;break}
            id,yes:=ast.Unparen(c.Fun).(*ast.Ident)
            ok=yes&&pkg.Info.Uses[id]==types.Universe.Lookup("panic")
        case *ast.BinaryExpr:ok=typedIRFmtRecoverySafeBinary(x.Op)
        case *ast.UnaryExpr:ok=typedIRFmtRecoverySafeUnary(x.Op)
        case *ast.StarExpr:ok=pointer!=nil&&pointer.access[x]!=nil
        case *ast.SelectorExpr:ok=pointer!=nil&&pointer.access[x]!=nil
        case *ast.CallExpr:
            if x.Ellipsis.IsValid()||len(x.Args)!=1{ok=false;break}
            if tv:=pkg.Info.Types[x.Fun];tv.IsType(){
                // Ordinary scalar conversions only. No dynamic assertion,
                // allocation, or implicit callback is authorized here.
                ok=typedIRFmtRecoveryScalar(tv.Type)&&typedIRFmtRecoveryScalar(pkg.Info.TypeOf(x.Args[0]))
            }else{
                id,yes:=ast.Unparen(x.Fun).(*ast.Ident)
                t:=pkg.Info.TypeOf(x.Args[0])
                ok=yes&&pkg.Info.Uses[id]==types.Universe.Lookup("panic")&&
                    t!=nil&&(types.Identical(t,types.Typ[types.String])||types.Identical(t,types.Typ[types.UntypedString]))
            }
        case *ast.Ident:
            obj:=pkg.Info.Uses[x];if obj==nil{obj=pkg.Info.Defs[x]}
            switch o:=obj.(type){
            case *types.Var:
                ok=typedIRFmtRecoveryScalar(o.Type())&&!o.IsField()&&o.Parent()!=pkg.Type.Scope()
                if pointer!=nil&&(o==pointer.receiver||o.IsField()){
                    ok=pointer.samples[x]||pointer.fields[x]
                }
            case *types.Nil:ok=pointer!=nil&&pointer.nils[x]
            case *types.Const:ok=typedIRFmtRecoveryScalar(o.Type())
            case *types.TypeName:ok=typedIRFmtRecoveryScalar(o.Type())
            case *types.Builtin:ok=o==types.Universe.Lookup("panic")
            default:ok=false
            }
        default:ok=false
        }
        return ok
    })
    return ok
}
func(d *typedIRFmtDomain) recordFormatterRecovery(actual *typedIRDynamicType,selected *typedIRMethodBinding)bool{
    return d.recordFormatterCandidate(actual,selected,false)
}
func(d *typedIRFmtDomain) recordFormatterTotal(actual *typedIRDynamicType,selected *typedIRMethodBinding)bool{
    return d.recordFormatterCandidate(actual,selected,true)
}
func(d *typedIRFmtDomain) recordFormatterCandidate(actual *typedIRDynamicType,selected *typedIRMethodBinding,total bool)bool{
    if d==nil||d.q==nil||!typedIRFmtRecoveryKind(d.plan)||
        !typedIRFmtRecoveryOrdinaryCommand(d.q.program){return false}
    decl,pkg,ok:=typedIRFmtRecoveryDecl(d.q.program,actual,selected,total)
    genericRecord:=false
    if !ok&&total{
        if source:=typedIRFmtGenericRecordNomination(d.q.program,actual,selected);source!=nil{
            decl,pkg,ok=source.decl,source.pkg,true
            genericRecord=true
        }
    }
    if !ok{return false}
    if total{if !genericRecord&&typedIRFmtTotalSource(decl,pkg)==nil{return false}}else if !typedIRFmtRecoverySource(decl,pkg){return false}
    key:=typedIRFmtRecoveryKey{actual.ID,selected.ID}
    if old,exists:=d.q.fmtRecoveryCandidates[key];exists{
        return old.dynamic==actual&&old.method==selected&&old.decl==decl&&old.total==total&&old.genericRecord==genericRecord
    }
    if d.q.fmtRecoverySealed{return false}
    if d.q.fmtRecoveryCandidates==nil{d.q.fmtRecoveryCandidates=map[typedIRFmtRecoveryKey]typedIRFmtRecoveryCandidate{}}
    if len(d.q.fmtRecoveryCandidates)>=32{return false}
    d.q.fmtRecoveryCandidates[key]=typedIRFmtRecoveryCandidate{dynamic:actual,method:selected,decl:decl,total:total,genericRecord:genericRecord}
    return true
}
func(s *typedIRFmtRecoveryPlan) sealBody(f *IRFunction,c typedIRFmtRecoveryCandidate)bool{
    if c.total{return false}
    p:=s.program
    decl,pkg,ok:=typedIRFmtRecoveryDecl(p,c.dynamic,c.method)
    if !ok||decl!=c.decl||!typedIRFmtRecoverySource(decl,pkg)||f==nil||f.Decl!=decl||f.Body!=decl.Body||
        f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.RangeDeferOwner!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Params)!=0||len(f.Results)!=1||
        f.Receiver==0||f.Entry==0||len(f.Blocks)>64||len(f.Values)>256||len(f.Places)>256||
        p.Function(f.Symbol)!=f||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=c.method.Method||
        s.planner==nil||s.planner.familyBindings==nil{return false}
    sig:=c.method.Method.Type().(*types.Signature)
    var pointer *typedIRFmtPointerFrame
    if _,_,isPointer:=typedIRFmtPointerReceiver(sig.Recv().Type());isPointer{
        source,yes:=typedIRFmtPointerSource(decl,pkg)
        if !yes{return false}
        pointer,yes=typedIRFmtPointerFrameProof(p,f,source,pkg,s.planner.familyBindings)
        if !yes{return false}
    }
    if !typedIRFmtRecoveryControlProof(p,f,pkg,s.planner.familyBindings,pointer){return false}
    scalarType:=func(id IRTypeID)bool{return id!=0&&int(id)<len(p.Types)&&typedIRFmtRecoveryScalar(p.Types[id].Go)}
    valueType:=func(id IRValueID)types.Type{
        if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||!scalarType(f.Values[id].Type){return nil}
        return p.Types[f.Values[id].Type].Go
    }
    owned:=map[IRSymbolID]bool{}
    add:=func(id IRSymbolID)bool{
        if id==0||int(id)>=len(p.Symbols)||owned[id]{return false}
        sym:=p.Symbols[id]
        if sym.ID!=id||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||sym.Global||sym.External{return false}
        if !scalarType(sym.Type){
            if pointer==nil||id!=f.Receiver||sym.Type==0||int(sym.Type)>=len(p.Types)||
                !types.Identical(p.Types[sym.Type].Go,sig.Recv().Type()){return false}
        }
        if sym.Object!=nil{
            object,ok:=sym.Object.(*types.Var)
            if !ok||object==nil||s.planner.familyBindings.locals[f.Instance][object]!=id{return false}
        }
        owned[id]=true;return true
    }
    if !add(f.Receiver)||p.Symbols[f.Receiver].Object!=sig.Recv(){return false}
    for _,id:=range f.Locals{if !add(id){return false}}
    for _,id:=range f.Results{if !add(id)||p.Symbols[id].Object!=sig.Results().At(0){return false}}
    for _,place:=range f.Places[1:]{
        if pointer!=nil&&pointer.places[place.ID]{continue}
        if place.ID==0||place.Kind!=IRPlaceSymbol||!owned[place.Symbol]||place.Symbol==f.Results[0]||
            place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
            place.Type!=p.Symbols[place.Symbol].Type{return false}
    }
    for _,v:=range f.Values[1:]{if pointer!=nil&&pointer.values[v.ID]{continue};if valueType(v.ID)==nil{return false}}
    // Source is bounded/acyclic; verify every actual reachable edge too.
    colors:=map[IRBlockID]uint8{}
    var visit func(IRBlockID)bool
    visit=func(id IRBlockID)bool{
        if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id||colors[id]==1{return false}
        if colors[id]==2{return true};colors[id]=1
        for _,to:=range f.Blocks[id].Term.Targets{if !visit(to){return false}}
        colors[id]=2;return true
    }
    if !visit(f.Entry){return false}
    count,reachableTraps:=0,0
    for _,b:=range f.Blocks[1:]{
        for j,i:=range b.Instrs{
            count++;if count>512{return false}
            k:=typedIRRecoverSite{owner:f,block:b.ID,index:j}
            switch i.Op{
            case IRConst,IRZero:
            case IRDeclare:
                if !owned[i.Symbol]||i.Symbol==f.Receiver||i.Symbol==f.Results[0]{return false}
            case IRLoad,IRStore:
                if len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(f.Places){return false}
                if i.Op==IRStore&&(f.Places[i.Places[0]].Symbol==f.Receiver||pointer!=nil&&pointer.places[i.Places[0]]){return false}
                if pointer!=nil&&i.Op==IRLoad{
                    if trap,ok:=pointer.traps[k];ok{
                        if s.pointerTraps==nil{s.pointerTraps=map[typedIRRecoverSite]typedIRFmtPointerTrap{}}
                        s.pointerTraps[k]=trap;s.traps[k]=typedIRRecoverCopiedInstruction(i);if colors[b.ID]==2{reachableTraps++}
                    }
                }
            case IRIsNil:if pointer==nil||!pointer.nilChecks[k]{return false}
            case IRUnary:if !typedIRFmtRecoverySafeUnary(i.Token){return false}
            case IRBinary:
                if !typedIRFmtRecoverySafeBinary(i.Token){return false}
                if i.Token==token.QUO||i.Token==token.REM{
                    if !typedIRRecoverIntegerDivision(p,k,i)&&(pointer==nil||!typedIRFmtPointerIntegerDivision(p,k,i,pointer.traps)){return false}
                    s.traps[k]=typedIRRecoverCopiedInstruction(i);if colors[b.ID]==2{reachableTraps++}
                }
            case IRConvert:
                if len(i.Inputs)!=1||len(i.Results)!=1||valueType(i.Inputs[0])==nil||valueType(i.Results[0])==nil{return false}
            case IRCall:
                if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Callee!=0||len(i.Inputs)!=1||len(i.Results)!=0||
                    len(i.Places)!=0||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("panic")||
                    !typedIRRecoverBuiltinSource(p,f,i,types.Universe.Lookup("panic")){return false}
                var receiverLoads map[typedIRRecoverSite]typedIRFmtPointerTrap
                if pointer!=nil{receiverLoads=pointer.traps}
                if valueType(i.Inputs[0])==nil||!typedIRFmtRecoveryStringPanicSample(p,k,i,receiverLoads){return false}
                s.traps[k]=typedIRRecoverCopiedInstruction(i);if colors[b.ID]==2{reachableTraps++}
            default:return false
            }
        }
        switch b.Term.Kind{
        case IRJump,IRBranch,IRUnreachable:
        case IRReturn:
            if b.Term.UseResultSlots||len(b.Term.Inputs)!=1||valueType(b.Term.Inputs[0])==nil||
                !types.Identical(valueType(b.Term.Inputs[0]),types.Typ[types.String]){return false}
        default:return false
        }
    }
    // The first-stage catcher is not a broader total-method proof.
    // Each sealed callback must contribute a reachable verified marker.
    return reachableTraps>0
}
func prepareTypedIRFmtRecovery(p *IRProgram,q *typedIRInterfacePlanner)(*typedIRFmtRecoveryPlan,error){
    if q==nil||len(q.fmtRecoveryCandidates)==0{return nil,nil}
    bad:=func()(*typedIRFmtRecoveryPlan,error){return nil,fmt.Errorf("typed-ir implicit fmt recovery requires its closed ordinary scalar method and call-use proof")}
    if p==nil||q.program!=p||!typedIRFmtRecoveryOrdinaryCommand(p)||
        q.stock==nil||!q.stock.matches(p,q)||q.familyBindings==nil||q.familyBindings.Program!=p||
        verifyTypedIR(p)!=nil{return bad()}
    if p.archiveSource!=nil{
        if p.archiveSource.verify(p)!=nil||p.archiveSource.verifyPreparedStartupScope(p,q)!=nil{return bad()}
        if _,err:=p.archiveSource.compatibilityReceipt(p);err!=nil{return bad()}
    }
    s:=&typedIRFmtRecoveryPlan{program:p,planner:q,methods:map[typedIRFmtRecoveryKey]IRSymbolID{},totals:map[typedIRFmtRecoveryKey]IRSymbolID{},traps:map[typedIRRecoverSite]IRInstr{},consumed:map[typedIRRecoverSite]bool{},registered:map[typedIRFmtRecoveryKey]int{},
        pointerTraps:map[typedIRRecoverSite]typedIRFmtPointerTrap{},pointerMethods:map[typedIRFmtRecoveryKey]bool{}}
    owners:=map[IRSymbolID]bool{}
    instances:=map[IRInstanceID]bool{}
    for key,candidate:=range q.fmtRecoveryCandidates{
        if candidate.dynamic==nil||candidate.method==nil||candidate.dynamic.ID!=key.dynamic||candidate.method.ID!=key.method||
            !q.boxed[key.dynamic]||!q.demanded[key.method]{return bad()}
        sym:=q.methodSymbols[candidate.method.Selection]
        f:=p.Function(sym)
        if sym==0||f==nil||f.Instance==0{return bad()}
        if candidate.total{
            if candidate.genericRecord{
                source:=typedIRFmtGenericRecordNomination(p,candidate.dynamic,candidate.method)
                if source==nil||source.decl!=candidate.decl||!typedIRFmtGenericRecordPhysical(p,q,f,source)||!typedIRFmtGenericRecordCallers(p,q,source){return bad()}
                s.totals[key]=sym
                continue
            }
            decl,pkg,ok:=typedIRFmtRecoveryDecl(p,candidate.dynamic,candidate.method,true)
            if !ok||decl!=candidate.decl{return bad()}
            source:=typedIRFmtTotalSource(decl,pkg)
            if source==nil||!typedIRFmtTotalPhysical(p,q,f,source){return bad()}
            s.totals[key]=sym
            continue
        }
        if owners[sym]||instances[f.Instance]||!s.sealBody(f,candidate){return bad()}
        s.methods[key]=sym;owners[sym]=true;instances[f.Instance]=true
        if _,_,pointer:=typedIRFmtPointerReceiver(candidate.dynamic.Go);pointer{s.pointerMethods[key]=true}
    }
    // A complete independently checked total-only roster has no marker
    // to contain. Do not subject it to marker-specific call-use, stock
    // import or nested aggregate exclusion; other ordinary providers
    // and their existing proofs remain independently required.
    if len(s.methods)==0{
        if len(s.totals)!=len(q.fmtRecoveryCandidates)||len(s.traps)!=0{return bad()}
        q.fmtRecoverySealed=true
        return nil,nil
    }
    if len(q.fmtNestedMethods)!=0||len(q.fmtNestedRoots)!=0{return bad()}
    // Exact direct normal command/stock boundary. This initial scope has
    // no explicit invocation, escaping callable, worker, defer/recover,
    // other native provider, or mixed nested aggregate formatting path
    // that could call the marker-emitting method outside implicit fmt.
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return bad()}
        for _,dep:=range pkg.Source.Type.Imports(){
            if p.packageIDs[dep]==0&&p.StockPaths[dep.Path()]&&dep.Path()!="fmt"{return bad()}
        }
    }
    for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
        if owners[i.Symbol]||i.Instance!=0&&instances[i.Instance]{return bad()}
        switch i.Op{
        case IRCallInterface,IRMethodRef,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer,IRRangeFuncCall,IRManualInvoke,IRManualLocalResourceInvoke:
            return bad()
        case IRCall:
            if i.Callee!=0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return bad()}
            sym:=p.Symbols[i.Symbol]
            if sym.Object==types.Universe.Lookup("recover"){return bad()}
            obj,externalFunc:=sym.Object.(*types.Func)
            if sym.External||externalFunc&&obj.Pkg()!=nil&&p.packageIDs[obj.Pkg()]==0{
                plan,err:=q.standardInterfaceCall(i.Symbol)
                if err!=nil||!typedIRFmtRecoveryKind(plan)||i.Ellipsis{return bad()}
                format:=IRValueID(0);pack:=IRValueID(0)
                if plan.kind==typedIRStdPrintf||plan.kind==typedIRStdSprintf{
                    if len(i.Inputs)!=2{return bad()};format,pack=i.Inputs[0],i.Inputs[1]
                }else{
                    if len(i.Inputs)!=1{return bad()};pack=i.Inputs[0]
                }
                if _,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:format,pack:pack,symbol:i.Symbol}];!ok{return bad()}
            }
        }
    }}}
    q.fmtRecoverySealed=true
    return s,nil
}
func(s *typedIRFmtRecoveryPlan) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if s==nil{return "",false,nil}
    k:=typedIRRecoverSite{owner:e.fn,block:e.block,index:e.instructionIndex}
    old,ok:=s.traps[k];if !ok{return "",false,nil}
    bad:=func()(string,bool,error){return "",true,fmt.Errorf("different sealed implicit fmt recovery trap site")}
    if s.program!=e.p||s.planner!=e.interfaces||s.consumed[k]||!reflect.DeepEqual(old,i)||!typedIRRecoverExactInstruction(e.p,k,i){return bad()}
    s.consumed[k]=true
    if trap,ok:=s.pointerTraps[k];ok{
        if i.Op!=IRLoad||len(i.Results)!=1||!trap.current(e.p,e.fn,k,i){return bad()}
        expr,handled,err:=e.memoryPlaceLoad(i.Places[0])
        if err!=nil{return "",true,err};if !handled{return bad()}
        return e.value(i.Results[0])+" = if ("+e.value(trap.pointer)+").is_nil() { crate::go_recover::recover_nil_pointer_dereference() } else { "+expr+" };\n",true,nil
    }
    if i.Op==IRCall{
        if !typedIRFmtRecoveryStringPanicSample(e.p,k,i,s.pointerTraps){return bad()}
        return "crate::go_recover::recover_string_panic("+e.value(i.Inputs[0])+".clone());\n",true,nil
    }
    if !typedIRRecoverIntegerDivision(e.p,k,i)&&!typedIRFmtPointerIntegerDivision(e.p,k,i,s.pointerTraps){return bad()}
    expr,err:=e.binary(i.Token,i.Inputs[0],i.Inputs[1]);if err!=nil{return "",true,err}
    return e.value(i.Results[0])+" = if "+e.value(i.Inputs[1])+" == 0 { crate::go_recover::recover_integer_divide_by_zero() } else { "+expr+" };\n",true,nil
}
func(s *typedIRFmtRecoveryPlan) finish()error{
    if s==nil{return nil}
    if s.program==nil||s.planner==nil||!s.planner.fmtRecoverySealed||
        len(s.methods)+len(s.totals)!=len(s.planner.fmtRecoveryCandidates)||len(s.consumed)!=len(s.traps){
        return fmt.Errorf("incomplete sealed implicit fmt recovery marker emission")
    }
    for key:=range s.methods{if s.registered[key]==0{return fmt.Errorf("missing sealed implicit fmt recovery adapter emission")}}
    return nil
}
