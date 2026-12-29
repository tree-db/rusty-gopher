package compiler

// Canonical bytes.Equal source and ordinary physical observation only.
// Reuse the existing stock identity and call-shape verifier; this
// does not install a provider or give a private fragment authority.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

const typedIRRootBytesEqualFileSHA="2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c"
const typedIRRootBytesEqualDeclSHA="0c931a579a1fe01c38f46aaca9eebe552e26cfb8805ac844afa680147455bee5"

type typedIRArchiveRootCutBytesEqualSource struct{
    root *typedIRArchiveFocusDecl
    fn *types.Func
    call *ast.CallExpr
    qualifier *ast.Ident
    site typedIRArchiveDiagnosticFocusedCall
    ret *ast.ReturnStmt
    guard *ast.IfStmt
    logical *ast.BinaryExpr
    next ast.Stmt
}
type typedIRArchiveRootCutBytesEqualRow struct{
    Site typedIRArchiveDiagnosticSourceCall `json:"site"`
    Signature string `json:"signature"`
    SDKFile string `json:"sdk_file"`
    SDKFileSHA256 string `json:"sdk_file_sha256"`
    SDKDeclarationSHA256 string `json:"sdk_declaration_sha256"`
    Instance IRInstanceID `json:"instance"`
    Symbol IRSymbolID `json:"symbol"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Inputs []IRValueID `json:"inputs"`
    Result IRValueID `json:"result"`
    ResultUse string `json:"result_use"`
    LogicalHead IRBlockID `json:"logical_head,omitempty"`
    LogicalSkip IRBlockID `json:"logical_skip,omitempty"`
    LogicalJoin IRBlockID `json:"logical_join,omitempty"`
    LogicalSlot IRSymbolID `json:"logical_slot,omitempty"`
    CompoundGuard *typedIRRootBooleanGuardRow `json:"compound_guard,omitempty"`
    ProviderAuthority bool `json:"provider_authority"`
    ExecutionAuthority bool `json:"execution_authority"`
}
func typedIRArchiveRootCutBytesEqualSourceFor(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,
    entries map[string]*typedIRArchiveDiagnosticSourcePackage,root *typedIRArchiveFocusDecl,focus *typedIRArchiveDiagnosticFocusedCalls,
    sig *types.Signature,budget *typedIRArchiveFocusBudget)(map[*ast.CallExpr]*typedIRArchiveRootCutBytesEqualSource,error){
    fail:=func(why string)(map[*ast.CallExpr]*typedIRArchiveRootCutBytesEqualSource,error){return nil,fmt.Errorf("unproved canonical bytes.Equal source: %s",why)}
    if l==nil||l.c==nil||l.c.fs==nil||root==nil||root.owner==nil||root.owner.Info==nil||root.decl==nil||root.decl.Body==nil||focus==nil||sig==nil||budget==nil{
        return fail("exact bounded checked root")
    }
    actual,e:=l.check("bytes")
    if e!=nil||actual==nil||!actual.Complete()||entries["bytes"]!=nil{return fail("actual canonical selected opaque SDK owner")}
    fn,ok:=actual.Scope().Lookup("Equal").(*types.Func)
    operation,canonical,e:=typedIRBytesSignature(fn)
    if !ok||!canonical||e!=nil||operation.name!="Equal"||!operation.equal{return fail("exact canonical bytes.Equal signature")}
    raw:=typedIRArchiveLexicalSDKSource("bytes","bytes.go",typedIRRootBytesEqualFileSHA,rows,budget,map[string][]byte{})
    if len(raw)!=36356{return fail("exact selected SDK Equal declaration bytes")}
    if e=budget.spendHash(685-548);e!=nil{return nil,e}
    if externalSHA(raw[548:685])!=typedIRRootBytesEqualDeclSHA{return fail("exact selected SDK Equal declaration bytes")}
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw){return fail("actual root source file")}
    bySpan:=map[[2]int]typedIRArchiveDiagnosticFocusedCall{}
    for _,edge:=range focus.Sites{
        if edge.Site.Kind!="opaque_callable"{continue}
        s:=edge.Site;k:=[2]int{s.Start,s.End}
        if len(bySpan)>=8||bySpan[k].Site.Owner!=""||edge.Boundary!="opaque_package"||s.Package!="bytes"||s.Name!="Equal"||
            s.Owner!=root.row.ID||s.Receiver!=""||s.Target!=""||s.Generic||s.Indirect||len(s.Selection)!=0||s.Invocation!="call"||
            s.Start<root.row.Start||s.End<=s.Start||s.End>root.row.End{return fail("only exact opaque bytes.Equal source calls")}
        bySpan[k]=edge
    }
    if len(bySpan)==0{return fail("missing canonical opaque call roster")}
    info:=root.owner.Info;parents:=typedIRArchiveRootCutParents(root.decl.Body)
    out:=map[*ast.CallExpr]*typedIRArchiveRootCutBytesEqualSource{}
    byts:=types.NewSlice(types.Typ[types.Uint8]);problem:=""
    var boundSource func(ast.Expr,int)bool
    boundSource=func(expr ast.Expr,depth int)bool{
        if depth>16||expr==nil||!typedIRArchiveRootCutInteger(info.TypeOf(expr)){return false}
        switch x:=ast.Unparen(expr).(type){
        case *ast.Ident,*ast.BasicLit:return true
        case *ast.SelectorExpr:
            _,ok:=info.Uses[x.Sel].(*types.Const);return info.Selections[x]==nil&&ok
        case *ast.BinaryExpr:
            return (x.Op==token.ADD||x.Op==token.SUB||x.Op==token.MUL)&&boundSource(x.X,depth+1)&&boundSource(x.Y,depth+1)
        case *ast.CallExpr:
            tv,ok:=info.Types[x.Fun];return ok&&tv.IsType()&&!x.Ellipsis.IsValid()&&len(x.Args)==1&&boundSource(x.Args[0],depth+1)
        };return false
    }
    descriptor:=func(expr ast.Expr)bool{
        if expr==nil||!types.Identical(info.TypeOf(expr),byts){return false}
        switch v:=ast.Unparen(expr).(type){
        case *ast.Ident:return true
        case *ast.SliceExpr:
            if v.Slice3||v.Max!=nil{return false}
            if _,ok:=ast.Unparen(v.X).(*ast.Ident);!ok||!types.Identical(info.TypeOf(v.X),byts){return false}
            for _,bound:=range []ast.Expr{v.Low,v.High}{if bound!=nil&&!boundSource(bound,0){return false}}
            return true
        };return false
    }
    ast.Inspect(root.decl.Body,func(n ast.Node)bool{
        if n==nil||problem!=""{return problem==""}
        call,ok:=n.(*ast.CallExpr);if !ok{return true}
        if l.c.fs.File(call.Pos())!=tf||l.c.fs.File(call.End())!=tf{problem="actual source call file";return false}
        span:=[2]int{tf.Offset(call.Pos()),tf.Offset(call.End())};edge,selected:=bySpan[span];if !selected{return true}
        delete(bySpan,span)
        if e:=budget.spendHash(span[1]-span[0]);e!=nil{problem=e.Error();return false}
        if edge.Site.SHA256!=externalSHA(root.raw.raw[span[0]:span[1]])||edge.Site.GoSHA256!=root.fileSHA||call.Ellipsis.IsValid()||len(call.Args)!=2||
            !types.Identical(info.TypeOf(call),types.Typ[types.Bool])||!descriptor(call.Args[0])||!descriptor(call.Args[1]){
            problem="exact two checked byte descriptor operands and source span";return false
        }
        selector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
        if !ok||info.Selections[selector]!=nil||info.Uses[selector.Sel]!=fn{problem="exact canonical checked function selector";return false}
        qualifier,ok:=ast.Unparen(selector.X).(*ast.Ident)
        imp,ok2:=info.Uses[qualifier].(*types.PkgName)
        if !ok||!ok2||imp.Imported()!=actual{problem="exact canonical checked package qualifier";return false}
        checked,selection,generic,kind:=typedIRArchiveDiagnosticCallObject(info,call.Fun)
        if checked!=fn||selection!=nil||generic||kind!="direct_function"{problem="exact direct canonical stock function";return false}
        row:=&typedIRArchiveRootCutBytesEqualSource{root:root,fn:fn,call:call,qualifier:qualifier,site:edge}
        var node ast.Node=call
        for{par,ok:=parents[node].(*ast.ParenExpr);if !ok{break};if par.X!=node{problem="exact source call parent";return false};node=par}
        switch parent:=parents[node].(type){
        case *ast.ReturnStmt:
            if sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool])||len(parent.Results)!=1||parent.Results[0]!=node{problem="exact direct boolean stock return";return false}
            row.ret=parent
        case *ast.IfStmt:
            if parent.Init!=nil||parent.Cond!=node{problem="exact direct stock boolean guard";return false}
            row.guard=parent
        case *ast.BinaryExpr:
            guard,ok:=parents[parent].(*ast.IfStmt)
            if !ok||guard.Init!=nil||guard.Cond!=parent||parent.Op!=token.LAND||parent.Y!=node||
                !types.Identical(info.TypeOf(parent),types.Typ[types.Bool]){problem="exact source conditional right stock operand";return false}
            row.guard,row.logical=guard,parent
        default:problem="unproved stock result source use";return false
        }
        if row.guard!=nil{
            block,ok:=parents[row.guard].(*ast.BlockStmt)
            if !ok||row.guard.Else!=nil||row.guard.Body==nil||len(row.guard.Body.List)==0{problem="exact source stock guard arm";return false}
            for i,stmt:=range block.List{if stmt==row.guard&&i+1<len(block.List){row.next=block.List[i+1]}}
            if row.next==nil{problem="exact source stock guard continuation";return false}
        }
        out[call]=row;return true
    })
    if problem!=""{return fail(problem)}
    if len(bySpan)!=0||len(out)==0{return fail("complete exact canonical stock source roster")}
    return out,nil
}

func typedIRArchiveRootCutBytesEqualPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,
    src *typedIRArchiveRootCutBytesEqualSource,block IRBlockID,index int,op IRInstr,
    points map[IRValueID]typedIRArchiveRootCutProducer,fields map[IRPlaceID]typedIRArchiveRootCutField,canonicalSymbol IRSymbolID,canonicalInstance IRInstanceID,
    budget *typedIRArchiveFocusBudget,structuredProfile ...bool)(typedIRArchiveRootCutBytesEqualRow,error){
    fail:=func(why string)(typedIRArchiveRootCutBytesEqualRow,error){return typedIRArchiveRootCutBytesEqualRow{},fmt.Errorf("unproved physical canonical bytes.Equal: %s",why)}
    structured:=len(structuredProfile)==1&&structuredProfile[0]
    if len(structuredProfile)>1{return fail("exact isolated structured stock profile")}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||info==nil||src==nil||src.fn==nil||src.call==nil||budget==nil||
        block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs)||canonicalSymbol==0||int(canonicalSymbol)>=len(p.Symbols)||
        canonicalInstance==0||p.Function(canonicalSymbol)!=nil{return fail("actual bounded canonical call")}
    sig,ok:=src.fn.Type().(*types.Signature)
    ref,found:=b.Graph.Resolve(f.Instance,src.call.Fun)
    sym:=p.Symbols[canonicalSymbol]
    if !ok||!found||ref.Kind!=typedIRDirectFunction||ref.Origin!=src.fn||ref.Instance!=canonicalInstance||ref.Signature==nil||!types.Identical(ref.Signature,sig)||
        ref.Selection!=nil||ref.DynamicInterface||ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||
        ref.Closure!=0||len(ref.ReceiverPath)!=0||ref.Indirect||sym.ID!=canonicalSymbol||sym.Object!=src.fn||sym.Kind!=IRSymbolFunc||!sym.External||
        sym.Type==0||int(sym.Type)>=len(p.Types)||!types.Identical(p.Types[sym.Type].Go,sig)||
        op.Op!=IRCall||op.Symbol!=canonicalSymbol||op.Instance!=canonicalInstance||op.Type!=sym.Type||op.Span!=p.SpanNode(src.call)||op.Callee!=0||
        op.Receiver!=IRReceiverNone||op.Closure!=0||op.DeclaringReceiver!=0||op.Index!=0||op.Token!=token.ILLEGAL||op.Constant!=nil||op.BoundMask!=0||
        len(op.CompositeKeys)!=0||len(op.SelectCases)!=0||op.SelectDefault||len(op.Results)!=1||len(op.Inputs)!=2||len(op.Places)!=0||len(op.FieldPath)!=0||op.Spread||op.Ellipsis{return fail("exact direct checked stock symbol/signature/operation")}
    // Query the existing canonical ordinary call-shape checker without
    // installing the stock provider or any runtime capability.
    q:=&typedIRBytesProvider{program:p,stock:src.fn.Pkg()}
    checked,e:=q.checkCall(f,op)
    if e!=nil||checked.name!="Equal"||!checked.equal{return fail("existing canonical bytes.Equal call ABI")}
    uses:=typedIRArchiveRootCutValueUses(f)
    for _,bb:=range f.Blocks[1:]{for _,in:=range bb.Instrs{for _,c:=range in.SelectCases{if c.Channel!=0{uses[c.Channel]++};if c.Send!=0{uses[c.Send]++}}}}
    same:=func(id IRTypeID,t types.Type)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id&&types.Identical(p.Types[id].Go,t)}
    value:=func(id IRValueID,t types.Type,span IRSpan)bool{return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Span==span&&same(f.Values[id].Type,t)}
    plain:=func(in IRInstr)bool{return in.Symbol==0&&in.Instance==0&&in.Callee==0&&in.Receiver==0&&in.Closure==0&&in.DeclaringReceiver==0&&in.Index==0&&!in.Ellipsis&&!in.Spread&&len(in.FieldPath)==0&&len(in.CompositeKeys)==0&&len(in.SelectCases)==0&&!in.SelectDefault}
    // In addition to the existing ordinary source argument proof,
    // rejoin every lexical sampled object to its exact instance-bound
    // slot. Each evaluation has an independent producer and sole use.
    var operand func(ast.Expr,IRValueID,int)bool
    operand=func(expr ast.Expr,id IRValueID,depth int)bool{
        if depth>16||expr==nil||id==0||int(id)>=len(f.Values)||uses[id]!=1{return false}
        point,ok:=points[id];if !ok||point.block!=block||len(point.op.Results)!=1||point.op.Results[0]!=id||!plain(point.op)||point.op.Type!=f.Values[id].Type{return false}
        x:=ast.Unparen(expr);in:=point.op;ty:=f.Values[id].Type
        if ty==0||int(ty)>=len(p.Types)||p.Types[ty].ID!=ty||p.Types[ty].Go==nil{return false}
        want:=info.TypeOf(x);if want==nil{return false}
        if !types.Identical(p.Types[ty].Go,want){
            tv:=info.Types[x]
            return tv.Value!=nil&&irIsUntyped(want)&&types.AssignableTo(want,p.Types[ty].Go)&&in.Op==IRConvert&&in.Token==token.ILLEGAL&&in.Constant==nil&&in.BoundMask==0&&len(in.Places)==0&&len(in.Inputs)==1&&operand(expr,in.Inputs[0],depth+1)
        }
        if in.Op!=IRSliceView&&in.BoundMask!=0||in.Op!=IRBinary&&in.Token!=token.ILLEGAL||in.Op!=IRConst&&in.Constant!=nil{return false}
        switch e:=x.(type){
        case *ast.Ident:
            switch obj:=info.Uses[e].(type){
            case *types.Var:
                if in.Op!=IRLoad||len(in.Places)!=1||len(in.Inputs)!=0||in.Places[0]==0||int(in.Places[0])>=len(f.Places){return false}
                pl:=f.Places[in.Places[0]];sid:=b.locals[f.Instance][obj]
                if sid==0||int(sid)>=len(p.Symbols)||pl.Symbol!=sid{return false};symbol:=p.Symbols[sid]
                return symbol.ID==sid&&symbol.Object==obj&&symbol.Kind==IRSymbolVar&&symbol.Package==f.Package&&!symbol.Global&&!symbol.External&&symbol.Type==pl.Type
            case *types.Const:return in.Op==IRConst
            };return false
        case *ast.SelectorExpr:
            // Only checked package constants are admitted as bound
            // operands; field samples are deliberately not granted by
            // this lexical descriptor profile.
            _,ok:=info.Uses[e.Sel].(*types.Const);return info.Selections[e]==nil&&ok&&in.Op==IRConst
        case *ast.SliceExpr:
            if in.Op!=IRSliceView{return false}
            exprs:=[]ast.Expr{e.X};for _,bound:=range []ast.Expr{e.Low,e.High}{if bound!=nil{exprs=append(exprs,bound)}}
            if len(exprs)!=len(in.Inputs){return false};for i,x:=range exprs{if !operand(x,in.Inputs[i],depth+1){return false}};return true
        case *ast.CallExpr:
            return in.Op==IRConvert&&len(in.Inputs)==1&&len(e.Args)==1&&operand(e.Args[0],in.Inputs[0],depth+1)
        case *ast.BasicLit:return in.Op==IRConst
        case *ast.BinaryExpr:
            return in.Op==IRBinary&&len(in.Inputs)==2&&operand(e.X,in.Inputs[0],depth+1)&&operand(e.Y,in.Inputs[1],depth+1)
        };return false
    }
    floor:=-1
    for i,arg:=range src.call.Args{
        last,e:=typedIRArchiveRootCutArgument(p,f,info,arg,op.Inputs[i],points,fields,block,floor,index)
        if e!=nil||!operand(arg,op.Inputs[i],0){return fail("exact ordered canonical sampled byte descriptor operands")}
        floor=last
    }
    result:=op.Results[0]
    if !value(result,types.Typ[types.Bool],p.SpanNode(src.call))||uses[result]!=1{return fail("sole actual stock boolean result")}
    display,e:=budget.typeText(sig);if e!=nil{return typedIRArchiveRootCutBytesEqualRow{},e}
    if e=budget.spendReceipt(12,display,src.site.Site.SHA256,typedIRRootBytesEqualFileSHA,typedIRRootBytesEqualDeclSHA);e!=nil{return typedIRArchiveRootCutBytesEqualRow{},e}
    row:=typedIRArchiveRootCutBytesEqualRow{Site:src.site.Site,Signature:display,SDKFile:"bytes/bytes.go",
        SDKFileSHA256:typedIRRootBytesEqualFileSHA,SDKDeclarationSHA256:typedIRRootBytesEqualDeclSHA,Instance:canonicalInstance,Symbol:canonicalSymbol,
        Block:block,Instruction:index,Inputs:append([]IRValueID{},op.Inputs...),Result:result}
    bb:=f.Blocks[block];term:=bb.Term
    if src.ret!=nil{
        if src.guard!=nil||src.logical!=nil||index+1!=len(bb.Instrs)||term.Kind!=IRReturn||term.UseResultSlots||
            term.Span!=p.SpanNode(src.ret)||len(term.Inputs)!=1||term.Inputs[0]!=result||len(term.Targets)!=0{return fail("exact direct stock boolean return")}
        row.ResultUse="direct_return";return row,nil
    }
    validBlock:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    branch:=func(t IRTerminator,span IRSpan,cond IRValueID)bool{
        return t.Kind==IRBranch&&!t.UseResultSlots&&t.Span==span&&len(t.Inputs)==1&&t.Inputs[0]==cond&&len(t.Targets)==2&&t.Targets[0]!=t.Targets[1]&&validBlock(t.Targets[0])&&validBlock(t.Targets[1])
    }
    jump:=func(t IRTerminator,span IRSpan)bool{return t.Kind==IRJump&&!t.UseResultSlots&&t.Span==span&&len(t.Inputs)==0&&len(t.Targets)==1&&validBlock(t.Targets[0])}
    pred:=func(target IRBlockID,want ...IRBlockID)bool{
        seen:=map[IRBlockID]bool{};for _,x:=range want{if seen[x]{return false};seen[x]=true}
        count:=0;for _,x:=range f.Blocks[1:]{for _,to:=range x.Term.Targets{if to==target{if !seen[x.ID]{return false};delete(seen,x.ID);count++}}}
        return len(seen)==0&&count==len(want)
    }
    guardBranch:=func(from IRBlockID,t IRTerminator,cond IRValueID)bool{
        if src.guard==nil||src.next==nil||src.guard.Else!=nil||len(src.guard.Body.List)==0||!branch(t,p.SpanNode(src.guard),cond){return false}
        yes,no:=t.Targets[0],t.Targets[1]
        if yes==from||no==from||!pred(yes,from)||!pred(no,from){return false}
        y,failure:=f.Blocks[yes],f.Blocks[no]
        if len(src.guard.Body.List)!=1{return false}
        returned,ok:=src.guard.Body.List[0].(*ast.ReturnStmt)
        if !ok||len(returned.Results)!=1||len(y.Instrs)!=1||y.Term.Kind!=IRReturn||y.Term.UseResultSlots||len(y.Term.Targets)!=0||len(y.Term.Inputs)!=1||y.Term.Span!=p.SpanNode(returned){return false}
        expr:=ast.Unparen(returned.Results[0]);tv:=info.Types[expr];c:=y.Instrs[0]
        if tv.Value==nil||tv.Value.Kind()!=constant.Bool||!types.Identical(tv.Type,types.Typ[types.Bool])||c.Op!=IRConst||!plain(c)||c.Constant==nil||c.Constant.Kind()!=constant.Bool||constant.BoolVal(c.Constant)!=constant.BoolVal(tv.Value)||
            c.Span!=p.SpanNode(expr)||c.Token!=token.ILLEGAL||c.BoundMask!=0||len(c.Inputs)+len(c.Places)!=0||len(c.Results)!=1||c.Results[0]!=y.Term.Inputs[0]||
            !value(c.Results[0],types.Typ[types.Bool],c.Span)||!same(c.Type,types.Typ[types.Bool])||uses[c.Results[0]]!=1{return false}
        first:=y.Term.Span;if len(y.Instrs)!=0{first=y.Instrs[0].Span}
        in:=func(x,extent IRSpan)bool{return x.File!=0&&x.File==extent.File&&x.Start>=extent.Start&&x.End<=extent.End}
        if !in(first,p.SpanNode(src.guard.Body.List[0]))||len(failure.Instrs)!=0||!jump(failure.Term,p.SpanNode(src.guard)){return false}
        done:=failure.Term.Targets[0]
        // Only the independently joined early terminal true arm is
        // physically admitted in this first guard profile.
        if done==from||done==yes||done==no||!pred(done,no){return false}
        next:=f.Blocks[done].Term.Span;if len(f.Blocks[done].Instrs)!=0{next=f.Blocks[done].Instrs[0].Span}
        return in(next,p.SpanNode(src.next))
    }
    // A compound-left nonterminal source guard uses the generic
    // ordinary boolean/short-circuit proof, with only this already
    // authenticated Equal leaf. Existing direct/terminal modes remain
    // unchanged; no other opaque calls acquire a grant.
    if src.guard!=nil&&src.logical!=nil{
        _,compound:=ast.Unparen(src.logical.X).(*ast.BinaryExpr)
        _,terminal:=src.guard.Body.List[len(src.guard.Body.List)-1].(*ast.ReturnStmt)
        if compound&&!terminal{
            var proof *typedIRRootBooleanProof
            leaf:=func(expr ast.Expr,id IRValueID)(typedIRRootBooleanExtent,bool){
                if ast.Unparen(expr)!=src.call||id!=result{return typedIRRootBooleanExtent{},false}
                return proof.precheckedLeafInputs(id)
            }
            proof,e=typedIRNewRootBooleanProof(p,b,f,info,points,leaf)
            if e!=nil{return fail("bounded ordinary compound boolean frame")}
            var guard typedIRRootBooleanGuardRow
            if structured{
                guard,_,e=proof.conditionGuard(src.guard)
            }else{guard,e=proof.nonterminalGuard(src.guard,src.next)}
            if e!=nil{return fail(e.Error())}
            if len(guard.Logical)<2||!proof.seen[result]{return fail("complete exact compound stock condition receipt")}
            row.ResultUse="compound_nonterminal_guard";if structured{row.ResultUse="compound_structured_guard"};row.CompoundGuard=&guard
            if e=budget.spendReceipt(len(guard.Logical)*9,"compound_nonterminal_guard");e!=nil{return typedIRArchiveRootCutBytesEqualRow{},e}
            return row,nil
        }
    }
    if src.guard==nil{return fail("exact source stock result guard")}
    if src.logical==nil{
        if index+1!=len(bb.Instrs)||!guardBranch(block,term,result){return fail("exact direct stock boolean branch and source arms")}
        row.ResultUse="direct_guard";return row,nil
    }
    span:=p.SpanNode(src.logical)
    if src.logical.Op!=token.LAND||!types.Identical(info.TypeOf(src.logical),types.Typ[types.Bool])||!jump(term,span)||index+2!=len(bb.Instrs){return fail("exact stock logical right operand and continuation")}
    join:=term.Targets[0]
    var head IRBlockID
    for _,candidate:=range f.Blocks[1:]{t:=candidate.Term
        if t.Kind==IRBranch&&t.Span==span&&len(t.Targets)==2&&t.Targets[0]==block{
            if head!=0{return fail("unique exact logical branch owner")};head=candidate.ID
        }
    }
    if head==0||head==block||head==join||!validBlock(head){return fail("exact logical right branch owner")}
    h:=f.Blocks[head];n:=len(h.Instrs)
    if n<4||len(h.Term.Inputs)!=1||!branch(h.Term,span,h.Term.Inputs[0]){return fail("exact logical branch and initial temporary")}
    left:=h.Term.Inputs[0];skip:=h.Term.Targets[1]
    if skip==block||skip==join||skip==head||join==head||join==block{return fail("distinct logical right/skip/join")}

    if !pred(block,head)||!pred(skip,head)||!pred(join,block,skip){return fail("exact logical arm/join predecessor roster")}
    leftPoint,ok:=points[left];leftSpan:=p.SpanNode(ast.Unparen(src.logical.X));leftType:=info.TypeOf(ast.Unparen(src.logical.X))
    if !ok||leftPoint.block!=head||leftPoint.index!=n-4||len(leftPoint.op.Results)!=1||leftPoint.op.Results[0]!=left||
        leftPoint.op.Span!=leftSpan||!value(left,leftType,leftSpan)||leftPoint.op.Type!=f.Values[left].Type||uses[left]!=2||
        !(types.Identical(leftType,types.Typ[types.Bool])||types.Identical(leftType,types.Typ[types.UntypedBool])){
        return fail("exact sampled checked left boolean before logical temporary")
    }
    // The initial narrow physical profile allows a canonical lexical
    // boolean sample or an ordinary direct checked cut result. A more
    // complicated checked left expression is not yet a proved stock
    // effect ordering, even if the source site itself is classified.
    switch expr:=ast.Unparen(src.logical.X).(type){
    case *ast.Ident:
        obj,ok:=info.Uses[expr].(*types.Var);if !ok||leftPoint.op.Op!=IRLoad||len(leftPoint.op.Places)!=1||len(leftPoint.op.Inputs)!=0||!plain(leftPoint.op)||
            leftPoint.op.Token!=token.ILLEGAL||leftPoint.op.Constant!=nil||leftPoint.op.BoundMask!=0||leftPoint.op.Places[0]==0||int(leftPoint.op.Places[0])>=len(f.Places){return fail("exact lexical left boolean sample")}
        place:=leftPoint.op.Places[0];pl:=f.Places[place];sid:=b.locals[f.Instance][obj]
        if sid==0||int(sid)>=len(p.Symbols)||pl.ID!=place||pl.Symbol!=sid||pl.Kind!=IRPlaceSymbol||pl.Span!=leftSpan||pl.Type!=f.Values[left].Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return fail("exact canonical left boolean slot")}
        symbol:=p.Symbols[sid]
        if symbol.ID!=sid||symbol.Object!=obj||symbol.Kind!=IRSymbolVar||symbol.Package!=f.Package||symbol.Global||symbol.External||symbol.Type!=pl.Type{return fail("exact canonical left boolean slot")}
    case *ast.CallExpr:
        source,ok:=b.Graph.Resolve(f.Instance,expr.Fun)
        if !ok||source.Origin==nil||source.Instance==0||source.DynamicInterface||leftPoint.op.Op!=IRCall||
            (source.Kind!=typedIRDirectFunction&&source.Kind!=typedIRBoundMethod){return fail("exact checked direct left boolean cut")}
    default:return fail("unproved exact stock left boolean expression")
    }
    d,z,initial:=h.Instrs[n-3],h.Instrs[n-2],h.Instrs[n-1];sid:=d.Symbol
    if sid==0||int(sid)>=len(p.Symbols){return fail("actual logical temporary symbol")}
    temp:=p.Symbols[sid];owned:=0
    for _,id:=range f.Locals{if id==sid{owned++}}
    if temp.ID!=sid||temp.Object!=nil||temp.Kind!=IRSymbolVar||temp.Package!=f.Package||temp.Global||temp.External||temp.Span!=span||
        owned!=1||!same(temp.Type,types.Typ[types.Bool])||d.Op!=IRDeclare||d.Type!=temp.Type||d.Span!=span||len(d.Inputs)+len(d.Results)+len(d.Places)!=0{return fail("exact owned synthetic logical boolean slot")}
    dc:=d;dc.Symbol=0
    if !plain(dc)||dc.Token!=token.ILLEGAL||dc.Constant!=nil||dc.BoundMask!=0||z.Op!=IRZero||!plain(z)||z.Token!=token.ILLEGAL||z.Constant!=nil||z.BoundMask!=0||z.Type!=temp.Type||z.Span!=span||
        len(z.Inputs)+len(z.Places)!=0||len(z.Results)!=1||!value(z.Results[0],types.Typ[types.Bool],span)||uses[z.Results[0]]!=1{return fail("exact logical temporary zero initialization")}
    slot:=func(id IRPlaceID)bool{
        if id==0||int(id)>=len(f.Places){return false};pl:=f.Places[id]
        return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==sid&&pl.Type==temp.Type&&pl.Span==span&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0
    }
    store:=func(in IRInstr,v IRValueID)bool{return in.Op==IRStore&&plain(in)&&in.Token==token.ILLEGAL&&in.Constant==nil&&in.BoundMask==0&&in.Type==0&&in.Span==span&&len(in.Results)==0&&len(in.Inputs)==1&&in.Inputs[0]==v&&len(in.Places)==1&&slot(in.Places[0])}
    if !store(initial,z.Results[0])||!store(bb.Instrs[index+1],result){return fail("exact logical initialization and stock right-result store")}
    sn:=f.Blocks[skip]
    leftValue:=left;storeAt:=0
    if !types.Identical(leftType,types.Typ[types.Bool]){
        if len(sn.Instrs)!=2{return fail("exact contextual logical left conversion")}
        conv:=sn.Instrs[0]
        if conv.Op!=IRConvert||!plain(conv)||conv.Token!=token.ILLEGAL||conv.Constant!=nil||conv.BoundMask!=0||conv.Span!=span||conv.Type!=temp.Type||
            len(conv.Inputs)!=1||conv.Inputs[0]!=left||len(conv.Places)!=0||len(conv.Results)!=1||!value(conv.Results[0],types.Typ[types.Bool],span)||uses[conv.Results[0]]!=1{return fail("exact contextual logical left conversion")}
        leftValue=conv.Results[0];storeAt=1
    }
    if len(sn.Instrs)!=storeAt+1||!store(sn.Instrs[storeAt],leftValue)||!jump(sn.Term,span)||sn.Term.Targets[0]!=join{return fail("exact logical left skip store and join")}
    j:=f.Blocks[join]
    if len(j.Instrs)!=1{return fail("exact joined logical boolean sample")}
    load:=j.Instrs[0]
    if load.Op!=IRLoad||!plain(load)||load.Token!=token.ILLEGAL||load.Constant!=nil||load.BoundMask!=0||load.Type!=temp.Type||load.Span!=span||
        len(load.Inputs)!=0||len(load.Places)!=1||!slot(load.Places[0])||len(load.Results)!=1||!value(load.Results[0],types.Typ[types.Bool],span)||uses[load.Results[0]]!=1||
        !guardBranch(join,j.Term,load.Results[0]){return fail("exact joined logical predicate and checked guard branch")}
    type point struct{block IRBlockID;index int}
    expected:=map[point]bool{{head,n-3}:true,{head,n-1}:true,{block,index+1}:true,{skip,storeAt}:true,{join,0}:true}
    for _,x:=range f.Blocks[1:]{for i,in:=range x.Instrs{
        reaches:=in.Symbol==sid
        for _,pl:=range in.Places{if pl==0||int(pl)>=len(f.Places){return fail("actual logical place")};reaches=reaches||f.Places[pl].Symbol==sid}
        if reaches&&!expected[point{x.ID,i}]{return fail("complete exact logical temporary storage census")}
    }}
    for _,pl:=range f.Places[1:]{if pl.Symbol==sid&&!slot(pl.ID){return fail("complete logical temporary place roster")}}
    row.ResultUse="right_short_circuit_guard";row.LogicalHead=head;row.LogicalSkip=skip;row.LogicalJoin=join;row.LogicalSlot=sid
    return row,nil
}
