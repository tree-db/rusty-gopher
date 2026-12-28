package compiler

// Explicit report-only no-stock receiverless primitive read fragment.
// The existing focused local body verifier owns ordinary lowering;
// this deliberately narrow source/physical proof reauthenticates the
// discarded index access and the returned integer expression before
// the ordinary Rust function renderer. No startup, provider, panic
// identity or executable authority follows from it.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "strings"
)

type typedIRFocusedPrimitiveReadPlan struct{
    sig *types.Signature
    formals map[*types.Var]bool
    discarded []*ast.IndexExpr
    returned *ast.ReturnStmt
    conversions int
}
type typedIRFocusedPrimitiveReadRow struct{
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Place IRPlaceID `json:"place"`
    Base IRValueID `json:"base"`
    Index IRValueID `json:"index"`
    Value IRValueID `json:"value"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Discarded bool `json:"discarded"`
}
type typedIRFocusedPrimitiveReadProof struct{
    Rows []typedIRFocusedPrimitiveReadRow `json:"reads"`
    ReturnValue IRValueID `json:"return_value"`
    DiscardedReadCount int `json:"discarded_read_count"`
}
type typedIRFocusedLocalPrimitiveReadReceipt struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    Proof typedIRFocusedPrimitiveReadProof `json:"primitive_read_proof"`
    RuntimeMemorySHA256 string `json:"compiler_memory_runtime_sha256"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
    PanicIdentityAuthority bool `json:"panic_identity_authority"`
}

func typedIRFocusedPrimitiveReadInteger(t types.Type)bool{
    if t==nil{return false}
    b,ok:=types.Unalias(t).(*types.Basic)
    return ok&&b.Info()&types.IsInteger!=0
}
func typedIRFocusedPrimitiveReadSlice(t types.Type)bool{
    if t==nil{return false}
    s,ok:=types.Unalias(t).(*types.Slice)
    return ok&&typedIRFocusedPrimitiveReadInteger(s.Elem())&&!irIsUntyped(s.Elem())
}

// This source selection does not affect ordinary admission or lower
// any IR. It selects only the explicit private source fragment mode.
func typedIRFocusedPrimitiveReadAST(info *types.Info,sig *types.Signature,body *ast.BlockStmt)*typedIRFocusedPrimitiveReadPlan{
    if info==nil||sig==nil||body==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||
        sig.Params().Len()==0||sig.Params().Len()>8||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
        !typedIRFocusedPrimitiveReadInteger(sig.Results().At(0).Type())||len(body.List)<2||len(body.List)>8{return nil}
    plan:=&typedIRFocusedPrimitiveReadPlan{sig:sig,formals:map[*types.Var]bool{}}
    haveSlice:=false
    for j:=0;j<sig.Params().Len();j++{
        v:=sig.Params().At(j)
        slice:=typedIRFocusedPrimitiveReadSlice(v.Type())
        if v.Name()==""||v.Name()=="_"||(!slice&&!typedIRFocusedPrimitiveReadInteger(v.Type())){return nil}
        haveSlice=haveSlice||slice;plan.formals[v]=true
    }
    if !haveSlice{return nil}
    nodes:=0
    reads:=0
    var expression func(ast.Expr)bool
    expression=func(raw ast.Expr)bool{
        if raw==nil||nodes>=256{return false};nodes++
        x:=ast.Unparen(raw);typ:=info.TypeOf(x)
        switch n:=x.(type){
        case *ast.Ident:
            v,ok:=info.Uses[n].(*types.Var);return ok&&plan.formals[v]&&(typedIRFocusedPrimitiveReadSlice(typ)||typedIRFocusedPrimitiveReadInteger(typ))
        case *ast.BasicLit:
            tv,ok:=info.Types[n];return n.Kind==token.INT&&ok&&tv.Value!=nil&&tv.Value.Kind()==constant.Int&&typedIRFocusedPrimitiveReadInteger(typ)
        case *ast.IndexExpr:
            base,ok:=ast.Unparen(n.X).(*ast.Ident)
            if !ok||!typedIRFocusedPrimitiveReadSlice(info.TypeOf(base))||!typedIRFocusedPrimitiveReadInteger(info.TypeOf(n.Index))||
                !typedIRFocusedPrimitiveReadInteger(typ)||!expression(base)||!expression(n.Index){return false}
            reads++;return true
        case *ast.CallExpr:
            tv,ok:=info.Types[n.Fun]
            if !ok||!tv.IsType()||n.Ellipsis.IsValid()||len(n.Args)!=1||!typedIRFocusedPrimitiveReadInteger(typ)||
                !typedIRFocusedPrimitiveReadInteger(info.TypeOf(n.Args[0]))||!expression(n.Args[0]){return false}
            plan.conversions++;return true
        case *ast.BinaryExpr:
            if !typedIRFocusedPrimitiveReadInteger(typ)||!typedIRFocusedPrimitiveReadInteger(info.TypeOf(n.X))||!typedIRFocusedPrimitiveReadInteger(info.TypeOf(n.Y)){return false}
            switch n.Op{
            case token.ADD,token.SUB,token.MUL,token.OR,token.XOR,token.AND,token.AND_NOT:
            case token.SHL,token.SHR:
                tv,ok:=info.Types[ast.Unparen(n.Y)]
                if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int{return false}
                count,ok:=constant.Uint64Val(tv.Value);if !ok||count>64{return false}
            default:return false
            }
            return expression(n.X)&&expression(n.Y)
        default:return false
        }
    }
    for _,statement:=range body.List[:len(body.List)-1]{
        a,ok:=statement.(*ast.AssignStmt)
        if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return nil}
        lhs,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident)
        index,ok2:=ast.Unparen(a.Rhs[0]).(*ast.IndexExpr)
        if !ok||lhs.Name!="_"||!ok2||!expression(index){return nil}
        plan.discarded=append(plan.discarded,index)
    }
    before:=reads
    ret,ok:=body.List[len(body.List)-1].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1||!typedIRFocusedPrimitiveReadInteger(info.TypeOf(ret.Results[0]))||!expression(ret.Results[0])||reads<=before{return nil}
    plan.returned=ret
    return plan
}
func typedIRFocusedPrimitiveReadSource(root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls)*typedIRFocusedPrimitiveReadPlan{
    if root==nil||focus==nil||!focus.Complete||focus.Status!="complete_static_census"||focus.Root!=root.row.ID||
        len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||root.owner==nil||root.owner.Info==nil||root.decl==nil||root.origin==nil{return nil}
    sig,method,e:=typedIRArchiveFocusLocalSignature(root)
    if e!=nil||method!=nil{return nil}
    plan:=typedIRFocusedPrimitiveReadAST(root.owner.Info,sig,root.decl.Body)
    if plan==nil||len(focus.Sites)!=plan.conversions{return nil}
    for _,edge:=range focus.Sites{if edge.Site.Owner!=root.row.ID||edge.Site.Kind!="conversion"||edge.Site.Invocation!="call"||
        edge.Site.Target!=""||edge.Boundary!=""||edge.Site.Generic{return nil}}
    return plan
}

// Complete ordinary straight-line physical expression proof. The
// existing checked index/formal helpers are reused at the exact leaf
// boundary; independent recursion accounts for every operation/place
// and source-ordered sampled operand of the root itself.
func typedIRFocusedPrimitiveReadPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,plan *typedIRFocusedPrimitiveReadPlan)(*typedIRFocusedPrimitiveReadProof,error){
    fail:=func(reason string)(*typedIRFocusedPrimitiveReadProof,error){return nil,fmt.Errorf("unproved private primitive read physical source: %s",reason)}
    if p==nil||b==nil||b.Program!=p||f==nil||info==nil||plan==nil||plan.sig==nil||plan.returned==nil||f.Receiver!=0||f.Entry!=1||len(f.Blocks)!=2||
        len(f.Locals)!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||f.InitOwner||f.Closure!=0||
        len(f.Params)!=plan.sig.Params().Len()||len(f.Results)!=1||len(f.Values)>129||len(f.Places)>129{return fail("exact single-block receiverless frame")}
    block:=f.Blocks[1]
    if len(block.Instrs)==0||len(block.Instrs)>128||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||
        len(block.Term.Inputs)!=1||block.Term.Span!=p.SpanNode(plan.returned){return fail("exact explicit returned source value")}
    formalSymbols:=map[*types.Var]IRSymbolID{}
    for j,id:=range f.Params{
        v:=plan.sig.Params().At(j)
        if id==0||int(id)>=len(p.Symbols)||b.locals[f.Instance][v]!=id||formalSymbols[v]!=0{return fail("exact checked formal identity")}
        sym:=p.Symbols[id]
        if sym.ID!=id||sym.Object!=v||sym.Global||sym.External||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||sym.Type==0||int(sym.Type)>=len(p.Types)||
            !types.Identical(p.Types[sym.Type].Go,v.Type()){return fail("exact checked formal identity")}
        formalSymbols[v]=id
    }
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for j,op:=range block.Instrs{
        if len(op.Results)!=1||op.Results[0]==0||int(op.Results[0])>=len(f.Values)||op.Callee!=0||
            points[op.Results[0]].block!=0{return fail("exact sole physical expression producer")}
        points[op.Results[0]]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}
    }
    proof:=&typedIRFocusedPrimitiveReadProof{}
    usedOps:=map[int]bool{}
    usedPlaces:=map[IRPlaceID]bool{}
    claimPlace:=func(id IRPlaceID)bool{
        if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id||usedPlaces[id]{return false};usedPlaces[id]=true;return true
    }
    var walk func(ast.Expr,IRValueID,int,int,bool)(int,error)
    rejected:=func()(int,error){return -1,fmt.Errorf("different checked primitive read sampled source operand/order")}
    walk=func(raw ast.Expr,id IRValueID,after,before int,discarded bool)(int,error){
        if raw==nil||id==0||int(id)>=len(f.Values){return rejected()}
        expr:=ast.Unparen(raw);sp:=p.SpanNode(expr)
        point,ok:=points[id];value:=f.Values[id]
        if !ok||point.block!=block.ID||point.index<=after||point.index>=before||usedOps[point.index]||
            point.op.Span!=sp||value.Span!=sp||value.ID!=id||value.Type==0||int(value.Type)>=len(p.Types){return rejected()}
        op:=point.op;actual,want:=p.Types[value.Type].Go,info.TypeOf(expr)
        if actual==nil||want==nil{return rejected()}
        constMatches:=func()bool{
            tv,ok:=info.Types[expr];return ok&&tv.Value!=nil&&op.Op==IRConst&&op.Constant!=nil&&
                op.Constant.Kind()==tv.Value.Kind()&&op.Constant.ExactString()==tv.Value.ExactString()&&
                len(op.Inputs)==0&&len(op.Places)==0&&op.Symbol==0&&op.Type==value.Type&&op.Instance==0&&op.Closure==0&&
                op.DeclaringReceiver==0&&op.Receiver==IRReceiverNone&&len(op.FieldPath)==0&&op.Token==token.ILLEGAL&&!op.Spread&&!op.Ellipsis&&
                op.BoundMask==0&&len(op.CompositeKeys)==0&&op.Index==0&&len(op.SelectCases)==0&&!op.SelectDefault
        }
        if !types.Identical(actual,want){
            tv,ok:=info.Types[expr]
            if !ok||tv.Value==nil||!irIsUntyped(want)||!types.AssignableTo(want,actual)||!typedIRFocusedPrimitiveReadInteger(actual){return rejected()}
            if op.Op==IRConvert&&len(op.Inputs)==1&&len(op.Places)==0{
                if _,e:=walk(expr,op.Inputs[0],after,point.index,false);e!=nil{return -1,e}
            }else if !types.Identical(types.Default(want),actual)||!constMatches(){return rejected()}
            usedOps[point.index]=true;return point.index,nil
        }
        // The ordinary lowerer folds a checker-constant expression before
        // dispatching on AST shape. The admitted source grammar still
        // owns which expressions may arrive; no runtime operand is lost.
        if tv,ok:=info.Types[expr];ok&&tv.Value!=nil&&tv.Value.Kind()==constant.Int{
            if !typedIRFocusedPrimitiveReadInteger(actual)||!constMatches(){return rejected()}
            usedOps[point.index]=true;return point.index,nil
        }
        switch n:=expr.(type){
        case *ast.Ident:
            v,ok:=info.Uses[n].(*types.Var)
            if !ok||!plan.formals[v]||op.Op!=IRLoad||len(op.Places)!=1||!claimPlace(op.Places[0]){return rejected()}
            if formalSymbols[v]==0||f.Places[op.Places[0]].Symbol!=formalSymbols[v]{return rejected()}
            if _,e:=typedIRArchiveRootCutArgument(p,f,info,n,id,points,nil,block.ID,after,before);e!=nil{return -1,e}
        case *ast.BasicLit:
            if !constMatches(){return rejected()}
        case *ast.IndexExpr:
            if op.Op!=IRLoad||len(op.Places)!=1||!claimPlace(op.Places[0]){return rejected()}
            pl:=f.Places[op.Places[0]]
            if e:=typedIRArchiveRootCutReadIndexShape(p,f,info,n,pl,op);e!=nil{return -1,e}
            left,e:=walk(n.X,pl.Base,after,point.index,false);if e!=nil{return -1,e}
            if _,e=walk(n.Index,pl.Index,left,point.index,false);e!=nil{return -1,e}
            proof.Rows=append(proof.Rows,typedIRFocusedPrimitiveReadRow{Span:typedIRArchiveLocalIRSpan{Known:true,Start:sp.Start,End:sp.End},
                Place:pl.ID,Base:pl.Base,Index:pl.Index,Value:id,Block:block.ID,Instruction:point.index,Discarded:discarded})
            if discarded{proof.DiscardedReadCount++}
        case *ast.CallExpr:
            tv,ok:=info.Types[n.Fun]
            if !ok||!tv.IsType()||len(n.Args)!=1||n.Ellipsis.IsValid()||op.Op!=IRConvert||len(op.Inputs)!=1||len(op.Places)!=0{return rejected()}
            if _,e:=walk(n.Args[0],op.Inputs[0],after,point.index,false);e!=nil{return -1,e}
        case *ast.BinaryExpr:
            if op.Op!=IRBinary||op.Token!=n.Op||len(op.Inputs)!=2||len(op.Places)!=0{return rejected()}
            left,e:=walk(n.X,op.Inputs[0],after,point.index,false);if e!=nil{return -1,e}
            if _,e=walk(n.Y,op.Inputs[1],left,point.index,false);e!=nil{return -1,e}
        default:return rejected()
        }
        usedOps[point.index]=true
        return point.index,nil
    }
    after:=-1
    for _,expr:=range plan.discarded{
        sp:=p.SpanNode(expr);var id IRValueID
        for _,op:=range block.Instrs{
            if op.Op==IRLoad&&op.Span==sp&&len(op.Places)==1&&f.Places[op.Places[0]].Kind==IRPlaceIndex{
                if id!=0{return fail("unique discarded source bounds read")};id=op.Results[0]
            }
        }
        next,e:=walk(expr,id,after,len(block.Instrs),true);if e!=nil{return nil,e};after=next
    }
    id:=block.Term.Inputs[0]
    if _,e:=walk(plan.returned.Results[0],id,after,len(block.Instrs),false);e!=nil{return nil,e}
    if len(usedOps)!=len(block.Instrs)||len(points)!=len(f.Values)-1||len(usedPlaces)!=len(f.Places)-1||proof.DiscardedReadCount!=len(plan.discarded)||
        len(proof.Rows)<=proof.DiscardedReadCount{return fail("complete checked source and physical operation/place/read coverage")}
    proof.ReturnValue=id
    return proof,nil
}

func typedIRObserveFocusedLocalPrimitiveReadFragment(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,
    focus *typedIRArchiveDiagnosticFocusedCalls,local *typedIRArchiveDiagnosticLocalBodyReport,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("private primitive read renderer interrupted")}}()
    plan:=typedIRFocusedPrimitiveReadSource(root,focus)
    if plan==nil||p==nil||p.Compiler==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||local==nil||budget==nil||
        local.Status!="local_ir_checked"||local.Root!=root.row.ID||local.Declaration==nil||*local.Declaration!=root.row||
        local.StartupExpanded||local.EmissionAuthority||len(local.Calls)!=0||p.Entry!=0||len(p.InitPackages)!=0||len(p.TestRoots)!=0||
        len(p.Packages)!=2||len(p.Files)!=2||len(p.Functions)!=1||p.Functions[0]!=f||p.SourcePackage(1)!=root.owner||
        p.fileIDs[root.file]!=1||p.Files[1].AST!=root.file||p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||
        p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||p.StockProfile!=nil||len(p.StockPaths)!=0||p.IntBits!=64||
        f.Decl!=root.decl||f.Body!=root.decl.Body||f.Package!=1||f.File!=1||len(b.Graph.Instances())!=1||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0{
        return refuse("different exact verified nonstartup receiverless primitive read frame")
    }
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.Origin!=root.origin||inst.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol||
        len(root.raw.raw)>8<<20||p.Files[1].Path!=root.raw.logical||!bytes.Equal(p.Files[1].Source,root.raw.raw){return refuse("different actual checked original primitive read source")}
    if e:=budget.spendHash(len(root.raw.raw));e!=nil{return refuse(e.Error())}
    hash:=externalSHA(root.raw.raw)
    if hash!=root.fileSHA{return refuse("different actual original primitive read file")}
    exact,e:=typedIRArchiveDiagnosticSourceDeclarationWithReceipt(&typedIRLoader{c:p.Compiler},root.owner,root.file,root.raw,root.decl,root.owner.ImportPath,hash,budget.spendHash,budget.typeText)
    if e!=nil{return refuse(e.Error())};if exact!=root.row{return refuse("different exact actual checked primitive read declaration")}
    if e=verifyTypedIRFunction(p,f);e!=nil{return refuse(e.Error())}
    if local.Blocks!=len(f.Blocks)-1||local.Values!=len(f.Values)-1||local.Places!=len(f.Places)-1||local.Instructions!=len(f.Blocks[1].Instrs){return refuse("different actual verified local IR extent")}
    proof,e:=typedIRFocusedPrimitiveReadPhysical(p,b,f,root.owner.Info,plan);if e!=nil{return refuse(e.Error())}
    emitter:=irRustEmitter{p:p,fn:f}
    abi:=func(id IRSymbolID)(typedIRFocusedMethodFragmentABI,error){
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Type==0||int(p.Symbols[id].Type)>=len(p.Types){return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different checked primitive read ABI")}
        typ:=p.Symbols[id].Type
        goText,e:=budget.typeText(p.Types[typ].Go);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        rust,e:=emitter.rustType(typ);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        if e=budget.spendReceipt(0,goText,rust);e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rust},nil
    }
    params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
    for _,id:=range f.Params{row,e:=abi(id);if e!=nil{return refuse(e.Error())};params=append(params,row)}
    for _,id:=range f.Results{row,e:=abi(id);if e!=nil{return refuse(e.Error())};results=append(results,row)}
    raw,e:=emitter.function(f);if e!=nil{return refuse(e.Error())}
    if len(raw)==0||len(raw)>64<<10||!strings.HasPrefix(raw,"pub fn "+emitter.unqualified(f.Symbol)+"("){return refuse("different bounded actual ordinary primitive read renderer")}
    for at:=0;;{
        j:=strings.Index(raw[at:],"crate::");if j<0{break}
        at+=j+len("crate::");tail:=raw[at:];end:=strings.Index(tail,"::")
        if end<0||tail[:end]!="go_memory"{return refuse("unproved private primitive read runtime module")}
        at+=end+2
    }
    if e=budget.spendReceipt(len(proof.Rows)*4,raw);e!=nil{return refuse(e.Error())}
    receipt:=&typedIRFocusedLocalPrimitiveReadReceipt{Declaration:exact,RustSymbol:emitter.unqualified(f.Symbol),Rust:raw,RustSHA256:externalSHA([]byte(raw)),
        Params:params,Results:results,Proof:*proof,RuntimeMemorySHA256:externalSHA([]byte(genericMemoryRuntime))}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",PrimitiveReadReceipt:receipt}
}
