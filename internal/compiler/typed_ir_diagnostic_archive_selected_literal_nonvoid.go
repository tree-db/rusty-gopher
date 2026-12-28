package compiler

// Selected lexical unnamed results are verified ordinary IR observations
// only. The source literal, actual signature and every explicit return
// expression must rejoin the ordered typed SSA operands in its real
// closure frame. This does not admit nonvoid fragment emission or
// materialize any caller-owned capture environment.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

type typedIRSelectedLiteralResultRow struct{
    Index int `json:"index"`
    Slot IRSymbolID `json:"slot"`
    Type string `json:"type"`
    Source typedIRArchiveLocalIRSpan `json:"source"`
}
type typedIRSelectedLiteralReturnRow struct{
    Block IRBlockID `json:"block"`
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Operands []typedIRArchiveLocalIRSpan `json:"operands"`
    Inputs []IRValueID `json:"inputs"`
}

// fillParams allocates ordinary signature descriptors for unnamed results.
 // They are not live storage: direct unnamed SSA returns must not access
 // these symbols as locals, capture places or named-result slots.
func typedIRSelectedLiteralResultSlots(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,sig *types.Signature)(map[IRSymbolID]bool,error){
    fail:=func(reason string)(map[IRSymbolID]bool,error){return nil,fmt.Errorf("selected literal result slots: %s",reason)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||sig==nil||f.Instance==0||f.Package==0||int(f.Package)>=len(p.Packages)||
        sig.Recv()!=nil||sig.Variadic()||sig.Results().Len()>2||len(f.Results)!=sig.Results().Len(){return fail("different actual unnamed result slot count")}
    owner:=b.Graph.Instance(f.Instance)
    if owner==nil||owner.Package==nil||p.SourcePackage(f.Package)!=owner.Package{return fail("different actual result slot instance owner")}
    occupied:=map[IRSymbolID]bool{}
    for _,rows:=range [][]IRSymbolID{f.Params,f.Captures,f.CapturedCells}{for _,id:=range rows{occupied[id]=true}}
    admitted:=map[IRSymbolID]bool{}
    for i,id:=range f.Results{
        v:=sig.Results().At(i)
        if v==nil||v.Name()!=""||v.Pkg()!=owner.Package.Type||id==0||int(id)>=len(p.Symbols)||admitted[id]||occupied[id]||b.locals[f.Instance][v]!=id{return fail("different canonical unnamed result symbol identity")}
        row:=p.Symbols[id]
        if row.ID!=id||row.Kind!=IRSymbolVar||row.Name!=""||row.Object!=v||row.Package!=f.Package||row.Global||row.External||
            row.Type==0||int(row.Type)>=len(p.Types)||p.Types[row.Type].ID!=row.Type||p.Types[row.Type].Go==nil||!types.Identical(p.Types[row.Type].Go,v.Type()){return fail("different actual typed unnamed result symbol")}
        admitted[id]=true
    }
    return admitted,nil
}

func typedIRSelectedLiteralResultSlotsUnused(f *IRFunction,slots map[IRSymbolID]bool)error{
    if len(slots)==0{return nil}
    for _,id:=range f.Locals{if slots[id]{return fmt.Errorf("selected literal result slots: unproved anonymous result local storage")}}
    for _,pl:=range f.Places[1:]{if slots[pl.Symbol]{return fmt.Errorf("selected literal result slots: unproved anonymous result place")}}
    for _,block:=range f.Blocks[1:]{
        if block.Term.UseResultSlots{return fmt.Errorf("selected literal result slots: unproved named-slot return")}
        for _,op:=range block.Instrs{if slots[op.Symbol]{return fmt.Errorf("selected literal result slots: unproved anonymous result operation")}}
    }
    return nil
}

func typedIRSelectedLiteralResultSource(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,lit *ast.FuncLit,sig *types.Signature,budget *typedIRArchiveFocusBudget)([]typedIRSelectedLiteralResultRow,error){
    fail:=func(reason string)([]typedIRSelectedLiteralResultRow,error){return nil,fmt.Errorf("selected literal result source: %s",reason)}
    if p==nil||root==nil||root.owner==nil||root.owner.Info==nil||lit==nil||lit.Type==nil||sig==nil||budget==nil||sig.Recv()!=nil||sig.Variadic()||sig.Results().Len()>2{return fail("different bounded checked unnamed signature")}
    actual,ok:=root.owner.Info.TypeOf(lit).(*types.Signature)
    if !ok||!types.Identical(sig,actual){return fail("different actual checked result signature")}
    n:=sig.Results().Len()
    if _,e:=typedIRSelectedLiteralResultSlots(p,b,f,sig);e!=nil{return nil,e}
    if n==0{
        if lit.Type.Results!=nil&&len(lit.Type.Results.List)!=0{return fail("different checked void source result roster")}
        return nil,nil
    }
    fields:=lit.Type.Results
    if fields==nil||len(fields.List)!=n{return fail("different exact checked unnamed source result fields")}
    rows:=[]typedIRSelectedLiteralResultRow{}
    leaf:=p.SpanNode(lit)
    for i,field:=range fields.List{
        v:=sig.Results().At(i)
        if v==nil||v.Name()!=""||field==nil||len(field.Names)!=0||field.Type==nil||!types.Identical(root.owner.Info.TypeOf(field.Type),v.Type()){return fail("different actual unnamed result source type")}
        s:=p.SpanNode(field.Type)
        if s.File==0||s.File!=leaf.File||s.Start<leaf.Start||s.End>leaf.End||s.End<=s.Start{return fail("different exact positive result type source extent")}
        typ,e:=budget.typeText(v.Type());if e!=nil{return nil,e}
        if e=budget.spendReceipt(0,typ);e!=nil{return nil,e}
        rows=append(rows,typedIRSelectedLiteralResultRow{i,f.Results[i],typ,typedIRArchiveLocalIRSpan{Known:true,Start:s.Start,End:s.End}})
    }
    return rows,nil
}

func typedIRSelectedLiteralReturnProof(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,root *typedIRArchiveFocusDecl,frame *typedIRSelectedLiteralFrameReceipt,budget *typedIRArchiveFocusBudget)([]typedIRSelectedLiteralReturnRow,error){
    fail:=func(reason string)([]typedIRSelectedLiteralReturnRow,error){return nil,fmt.Errorf("selected literal checked unnamed return: %s",reason)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||root==nil||root.owner==nil||root.owner.Info==nil||frame==nil||budget==nil||
        p.Function(f.Symbol)!=f||f.Closure==0||f.Closure!=frame.SelectedClosure||f.Symbol!=frame.Symbol||f.Receiver!=0||
        f.Signature==0||int(f.Signature)>=len(p.Types)||p.Types[f.Signature].ID!=f.Signature{return fail("different ordinary selected closure result frame")}
    c:=b.Graph.Closure(f.Closure)
    if c==nil||c.Literal==nil||c.Literal.Body!=f.Body||c.Package!=root.owner||c.Instance!=f.Instance||c.Signature==nil{return fail("different checked selected literal result owner")}
    sig,ok:=root.owner.Info.TypeOf(c.Literal).(*types.Signature)
    if !ok||sig==nil||p.Types[f.Signature].Go==nil||!types.Identical(sig,c.Signature)||!types.Identical(p.Types[f.Signature].Go,sig){return fail("different actual selected source/ordinary signature")}
    n:=sig.Results().Len()
    rows,e:=typedIRSelectedLiteralResultSource(p,b,f,root,c.Literal,sig,budget);if e!=nil{return nil,e}
    slots,e:=typedIRSelectedLiteralResultSlots(p,b,f,sig);if e!=nil{return nil,e}
    if e=typedIRSelectedLiteralResultSlotsUnused(f,slots);e!=nil{return nil,e}
    if !reflect.DeepEqual(rows,frame.ResultRows){return fail("different sealed checked source result type roster")}
    if n==0{return nil,nil}
    // This initial result receipt admits explicit separate expressions
    // of the checked result types, including contextual canonical nil.
    // Tuple forwarding and implicit non-nil assignment conversions are
    // distinct diagnostic profiles; do not infer their source operands.
    info:=root.owner.Info
    leaf:=p.SpanNode(c.Literal)
    sources:=map[IRSpan]*ast.ReturnStmt{}
    nodes:=0;bad:=""
    ast.Inspect(f.Body,func(node ast.Node)bool{
        if node==nil||bad!=""{return false}
        nodes++;if nodes>typedIRArchiveFocusMaxNodes{bad="bounded selected explicit return source nodes";return false}
        if _,ok:=node.(*ast.FuncLit);ok{bad="unproved nested return source";return false}
        ret,ok:=node.(*ast.ReturnStmt);if !ok{return true}
        s:=p.SpanNode(ret)
        if s.File!=f.File||s.Start<leaf.Start||s.End>leaf.End||s.End<=s.Start||sources[s]!=nil||len(sources)>=128||len(ret.Results)!=n{bad="different bounded explicit unnamed return source arity/roster";return false}
        for i,raw:=range ret.Results{
            x:=ast.Unparen(raw);t:=info.TypeOf(x);want:=sig.Results().At(i).Type()
            id,ok:=x.(*ast.Ident);nilLiteral:=ok&&id.Name=="nil"&&info.Uses[id]==types.Universe.Lookup("nil")
            if nilLiteral{
                if t==nil||(!types.Identical(t,types.Typ[types.UntypedNil])&&!types.Identical(t,want))||!types.AssignableTo(types.Typ[types.UntypedNil],want){bad="different actual contextual nil return source";return false}
            }else if t==nil||!types.Identical(t,want){bad="unproved selected explicit return expression conversion or tuple";return false}
        }
        sources[s]=ret
        return true
    })
    if bad!=""{return fail(bad)}
    if len(sources)==0{return fail("missing actual explicit source returns")}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    uses:=map[IRValueID]int{}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        for _,v:=range op.Results{if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||points[v].block!=0{return fail("different unique return SSA producer")};points[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}}
        for _,v:=range op.Inputs{uses[v]++}
        if op.Callee!=0{uses[op.Callee]++}
    };for _,v:=range block.Term.Inputs{uses[v]++}}
    for _,pl:=range f.Places[1:]{if pl.Base!=0{uses[pl.Base]++};if pl.Index!=0{uses[pl.Index]++}}
    gt:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    used:=map[IRSpan]bool{}
    out:=[]typedIRSelectedLiteralReturnRow{}
    for _,block:=range f.Blocks[1:]{
        term:=block.Term;if term.Kind!=IRReturn{continue}
        ret:=sources[term.Span]
        if ret==nil||used[term.Span]||term.UseResultSlots||len(term.Targets)!=0||len(term.Inputs)!=n{return fail("different exact explicit ordinary return term")}
        row:=typedIRSelectedLiteralReturnRow{Block:block.ID,Source:typedIRArchiveLocalIRSpan{Known:true,Start:term.Span.Start,End:term.Span.End},Operands:[]typedIRArchiveLocalIRSpan{},Inputs:append([]IRValueID{},term.Inputs...)}
        last:=-1
        for i,v:=range term.Inputs{
            node:=ast.Unparen(ret.Results[i]);span:=p.SpanNode(node)
            q,ok:=points[v]
            if !ok||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||uses[v]!=1||q.block!=block.ID||q.index<=last||len(q.op.Results)!=1||q.op.Results[0]!=v||q.op.Span!=span||f.Values[v].Span!=span||
                span.File!=f.File||span.Start<term.Span.Start||span.End>term.Span.End||span.End<=span.Start||gt(f.Values[v].Type)==nil||!types.Identical(gt(f.Values[v].Type),sig.Results().At(i).Type()){return fail("different actual ordered typed returned SSA/source operand")}
            id,isID:=node.(*ast.Ident)
            if isID&&id.Name=="nil"&&info.Uses[id]==types.Universe.Lookup("nil"){
                if q.op.Op!=IRZero||len(q.op.Inputs)!=0||len(q.op.Places)!=0||q.op.Constant!=nil{return fail("different contextual typed nil return operand")}
            }
            if unary,ok:=node.(*ast.UnaryExpr);ok&&unary.Op==token.AND&&q.op.Op!=IRAddress{return fail("different actual returned address producer")}
            if q.op.Op==IRCall{
                call,ok:=node.(*ast.CallExpr)
                if !ok||q.op.Symbol==0||int(q.op.Symbol)>=len(p.Symbols)||q.op.Instance==0||q.op.Callee!=0{return fail("different actual returned direct typed call producer")}
                obj,selection,generic,kind:=typedIRArchiveDiagnosticCallObject(info,call.Fun)
                fn,ok:=obj.(*types.Func)
                sig,signatureOK:=info.TypeOf(call.Fun).(*types.Signature)
                target:=b.Graph.Instance(q.op.Instance);sym:=p.Symbols[q.op.Symbol]
                if !ok||fn==nil||fn.Origin()!=fn||selection!=nil||generic||kind!="direct_function"||!signatureOK||sig==nil||sig.Recv()!=nil||sig.Results().Len()!=1||
                    !types.Identical(sig.Results().At(0).Type(),gt(f.Values[v].Type))||gt(q.op.Type)==nil||!types.Identical(gt(q.op.Type),sig)||
                    sym.Object!=fn||gt(sym.Type)==nil||!types.Identical(gt(sym.Type),sig)||target==nil||!target.External||target.Origin!=fn{return fail("different actual returned callable signature/result identity")}
            }else{
                if q.op.Type!=f.Values[v].Type{return fail("different actual returned producer value type")}
                if call,ok:=node.(*ast.CallExpr);ok{if tv,ok:=info.Types[call.Fun];ok&&!tv.IsType(){return fail("different actual returned typed call producer")}}
            }
            last=q.index
            row.Operands=append(row.Operands,typedIRArchiveLocalIRSpan{Known:true,Start:span.Start,End:span.End})
        }
        used[term.Span]=true
        if e:=budget.spendReceipt(8,"selected explicit unnamed return");e!=nil{return nil,e}
        out=append(out,row)
    }
    if len(used)!=len(sources){return fail("different complete source/physical explicit return roster")}
    return out,nil
}
