package compiler

// Bounded receiverless scalar switch with caller-owned direct integer cuts.
// Source and ordinary physical proofs are independent of the renderer: the
// existing checked root-observation ABI and ordinary function dispatcher
// remain the only renderer, with no provider or cut implementation grant.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
    "regexp"
    "sort"
    "strings"
)

type typedIRFocusedScalarSwitchClause struct{
    node *ast.CaseClause
    candidate ast.Expr
    returned *ast.ReturnStmt
}
type typedIRFocusedScalarSwitchSource struct{
    signature *types.Signature
    body *ast.BlockStmt
    switchNode *ast.SwitchStmt
    tag *ast.Ident
    formals map[*types.Var]bool
    calls map[*ast.CallExpr]*types.Func
    clauses []typedIRFocusedScalarSwitchClause
}
type typedIRFocusedScalarSwitchCaseReceipt struct{
    Constant string `json:"constant,omitempty"`
    Probe IRBlockID `json:"probe,omitempty"`
    Equal IRValueID `json:"equal,omitempty"`
    Body IRBlockID `json:"body"`
    Return IRValueID `json:"return_value"`
}
type typedIRFocusedScalarSwitchCutReceipt struct{
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Symbol IRSymbolID `json:"symbol"`
    Instance IRInstanceID `json:"instance"`
    Inputs []IRValueID `json:"inputs"`
    Result IRValueID `json:"result"`
}
type typedIRFocusedScalarSwitchProof struct{
    Tag IRValueID `json:"tag"`
    DefaultProbe IRBlockID `json:"default_probe"`
    UnreachableJoin IRBlockID `json:"unreachable_join"`
    Cases []typedIRFocusedScalarSwitchCaseReceipt `json:"cases"`
    Cuts []typedIRFocusedScalarSwitchCutReceipt `json:"cuts"`
    Reads []typedIRFocusedScalarSwitchReadReceipt `json:"reads"`
}
type typedIRFocusedScalarSwitchReadReceipt struct{
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Place IRPlaceID `json:"place"`
    Base IRValueID `json:"base"`
    Index IRValueID `json:"index"`
    Value IRValueID `json:"value"`
}

func typedIRFocusedScalarSwitchInteger(t types.Type,untyped bool)bool{
    if t==nil{return false}
    b,ok:=types.Unalias(t).(*types.Basic)
    return ok&&b.Kind()!=types.Uintptr&&b.Info()&types.IsInteger!=0&&(untyped||b.Info()&types.IsUntyped==0)
}
func typedIRFocusedScalarSwitchByteSlice(t types.Type)bool{
    return t!=nil&&types.Identical(t,types.NewSlice(types.Typ[types.Uint8]))
}
func typedIRFocusedScalarSwitchSignature(sig *types.Signature)bool{
    if sig==nil||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        sig.Params().Len()==0||sig.Params().Len()>8||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
        !typedIRFocusedScalarSwitchInteger(sig.Results().At(0).Type(),false){return false}
    for i:=0;i<sig.Params().Len();i++{v:=sig.Params().At(i);if v.Name()==""||v.Name()=="_"||
        (!typedIRFocusedScalarSwitchInteger(v.Type(),false)&&!typedIRFocusedScalarSwitchByteSlice(v.Type())){return false}}
    return true
}
func typedIRFocusedScalarSwitchAST(info *types.Info,sig *types.Signature,body *ast.BlockStmt)*typedIRFocusedScalarSwitchSource{
    if info==nil||!typedIRFocusedScalarSwitchSignature(sig)||body==nil||len(body.List)!=1{return nil}
    sw,ok:=body.List[0].(*ast.SwitchStmt)
    if !ok||sw.Init!=nil||sw.Tag==nil||sw.Body==nil||len(sw.Body.List)<2||len(sw.Body.List)>16{return nil}
    tag,ok:=sw.Tag.(*ast.Ident)
    if !ok{return nil}
    plan:=&typedIRFocusedScalarSwitchSource{signature:sig,body:body,switchNode:sw,tag:tag,formals:map[*types.Var]bool{},calls:map[*ast.CallExpr]*types.Func{}}
    pkg:=sig.Params().At(0).Pkg()
    if pkg==nil{return nil}
    for i:=0;i<sig.Params().Len();i++{v:=sig.Params().At(i);if v.Pkg()!=pkg||plan.formals[v]{return nil};plan.formals[v]=true}
    ident,ok:=info.Uses[tag].(*types.Var)
    // A single ordinary int tag, evaluated exactly once. Other tag
    // representations are deliberately not admitted by this profile.
    if !ok||!plan.formals[ident]||!types.Identical(ident.Type(),types.Typ[types.Int])||!types.Identical(info.TypeOf(tag),ident.Type()){return nil}
    visited,reads:=0,0
    var expr func(ast.Expr,bool)bool
    expr=func(raw ast.Expr,allowCut bool)bool{
        if raw==nil||visited>=1024{return false};visited++
        x:=ast.Unparen(raw);typ:=info.TypeOf(x)
        integer:=typedIRFocusedScalarSwitchInteger(typ,true)
        switch n:=x.(type){
        case *ast.Ident:
            v,ok:=info.Uses[n].(*types.Var)
            return ok&&plan.formals[v]&&types.Identical(typ,v.Type())&&(integer||typedIRFocusedScalarSwitchByteSlice(typ))
        case *ast.BasicLit:
            tv,ok:=info.Types[n]
            return n.Kind==token.INT&&ok&&tv.Value!=nil&&tv.Value.Kind()==constant.Int&&integer
        case *ast.IndexExpr:
            base,ok:=ast.Unparen(n.X).(*ast.Ident)
            if !ok||!types.Identical(typ,types.Typ[types.Uint8])||!typedIRFocusedScalarSwitchByteSlice(info.TypeOf(base))||
                !typedIRFocusedScalarSwitchInteger(info.TypeOf(n.Index),true)||!expr(base,false)||!expr(n.Index,false){return false}
            reads++;return true
        case *ast.CallExpr:
            if n.Ellipsis.IsValid()||!integer{return false}
            if tv,ok:=info.Types[n.Fun];ok&&tv.IsType(){
                return len(n.Args)==1&&typedIRFocusedScalarSwitchInteger(info.TypeOf(n.Args[0]),true)&&expr(n.Args[0],allowCut)
            }
            if !allowCut||len(plan.calls)>=32{return false}
            name,ok:=n.Fun.(*ast.Ident)
            if !ok{return false}
            fn,ok:=info.Uses[name].(*types.Func)
            if !ok||fn.Pkg()!=pkg||fn.Parent()!=pkg.Scope()||pkg.Scope().Lookup(fn.Name())!=fn||fn.Origin()!=fn||fn.Type()==sig{return false}
            cut,ok:=fn.Type().(*types.Signature)
            if !ok||!typedIRFocusedScalarSwitchSignature(cut)||!types.Identical(info.TypeOf(n.Fun),cut)||
                len(n.Args)!=cut.Params().Len()||!types.Identical(typ,cut.Results().At(0).Type())||plan.calls[n]!=nil{return false}
            for i,a:=range n.Args{if !types.AssignableTo(info.TypeOf(a),cut.Params().At(i).Type())||!expr(a,false){return false}}
            plan.calls[n]=fn;return true
        case *ast.BinaryExpr:
            if !integer||!typedIRFocusedScalarSwitchInteger(info.TypeOf(n.X),true)||!typedIRFocusedScalarSwitchInteger(info.TypeOf(n.Y),true){return false}
            switch n.Op{
            case token.ADD,token.SUB,token.MUL,token.AND,token.AND_NOT,token.OR,token.XOR:
            case token.SHL,token.SHR:
                tv,ok:=info.Types[ast.Unparen(n.Y)];if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int{return false}
                count,ok:=constant.Uint64Val(tv.Value);if !ok||count>64{return false}
            default:return false
            }
            return expr(n.X,allowCut)&&expr(n.Y,allowCut)
        default:return false
        }
    }
    seen:=map[string]bool{}
    for j,raw:=range sw.Body.List{
        c,ok:=raw.(*ast.CaseClause);if !ok||len(c.Body)!=1{return nil}
        ret,ok:=c.Body[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1||!types.AssignableTo(info.TypeOf(ret.Results[0]),sig.Results().At(0).Type())||!expr(ret.Results[0],true){return nil}
        row:=typedIRFocusedScalarSwitchClause{node:c,returned:ret}
        if j==len(sw.Body.List)-1{if len(c.List)!=0{return nil}}else{
            if len(c.List)!=1{return nil}
            lit,ok:=c.List[0].(*ast.BasicLit)
            if !ok||lit.Kind!=token.INT{return nil}
            tv,ok:=info.Types[lit]
            if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int||!types.AssignableTo(tv.Type,ident.Type())||seen[tv.Value.ExactString()]{return nil}
            seen[tv.Value.ExactString()]=true;row.candidate=lit
        }
        plan.clauses=append(plan.clauses,row)
    }
    if reads==0||len(plan.calls)==0{return nil}
    return plan
}

// Independent ordinary verified physical frame. Every actual value and
// place is claimed exactly once (except the saved SSA tag reused by each
// equality probe), with source operand order and all CFG edges accounted.
func typedIRFocusedScalarSwitchPhysical(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,source *typedIRFocusedScalarSwitchSource)(*typedIRFocusedScalarSwitchProof,error){
    fail:=func(reason string)(*typedIRFocusedScalarSwitchProof,error){return nil,fmt.Errorf("unproved private scalar switch physical: %s",reason)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||info==nil||source==nil||source.signature==nil||
        f.Decl==nil||f.Body!=source.body||f.Receiver!=0||f.Entry!=1||f.InitOwner||f.Closure!=0||len(f.Locals)!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Params)!=source.signature.Params().Len()||len(f.Results)!=1||
        len(f.Values)>1025||len(f.Places)>1025||len(source.clauses)<2||len(source.clauses)>16||len(f.Blocks)!=2*len(source.clauses)+2{return fail("exact bounded ordinary receiverless switch frame")}
    owner:=p.SourcePackage(f.Package)
    if owner==nil||owner.Info!=info||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||info.Defs[f.Decl.Name]!=p.Symbols[f.Symbol].Object||
        p.Symbols[f.Symbol].Object==nil||p.Symbols[f.Symbol].Object.Type()!=source.signature{return fail("exact actual checked source and physical root declaration")}
    goType:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    same:=func(id IRTypeID,want types.Type)bool{actual:=goType(id);return actual!=nil&&want!=nil&&types.Identical(actual,want)}
    canonical:=map[*types.Var]IRSymbolID{};owned:=map[IRSymbolID]bool{}
    slot:=func(id IRSymbolID,v *types.Var)bool{
        if v==nil||id==0||int(id)>=len(p.Symbols)||owned[id]||canonical[v]!=0||b.locals[f.Instance][v]!=id{return false}
        row:=p.Symbols[id]
        if row.ID!=id||row.Object!=v||row.Kind!=IRSymbolVar||row.Global||row.External||row.Package!=f.Package||!same(row.Type,v.Type()){return false}
        canonical[v]=id;owned[id]=true;return true
    }
    for j,id:=range f.Params{if !slot(id,source.signature.Params().At(j)){return fail("exact canonical checked formal slot")}}
    if !slot(f.Results[0],source.signature.Results().At(0)){return fail("exact canonical unnamed result slot")}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for j:=1;j<len(f.Blocks);j++{block:=f.Blocks[j];if block.ID!=IRBlockID(j){return fail("exact physical block identity")}
        for at,op:=range block.Instrs{
            if len(op.Results)!=1||op.Results[0]==0||int(op.Results[0])>=len(f.Values)||points[op.Results[0]].block!=0||len(points)>=1024{return fail("exact unique physical producer roster")}
            points[op.Results[0]]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:at}
        }
    }
    used:=map[IRValueID]bool{};places:=map[IRPlaceID]bool{};blocks:=map[IRBlockID]bool{};called:=map[*ast.CallExpr]bool{}
    proof:=&typedIRFocusedScalarSwitchProof{}
    common:=func(op IRInstr)bool{return op.Callee==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&op.DeclaringReceiver==0&&
        len(op.FieldPath)==0&&!op.Spread&&!op.Ellipsis&&op.BoundMask==0&&len(op.CompositeKeys)==0&&op.Index==0&&len(op.SelectCases)==0&&!op.SelectDefault}
    take:=func(id IRValueID,block IRBlockID,after,before int,span IRSpan)(typedIRArchiveRootCutProducer,bool){
        pt,ok:=points[id]
        if !ok||id==0||int(id)>=len(f.Values)||used[id]||pt.block!=block||pt.index<=after||pt.index>=before||pt.op.Span!=span||
            f.Values[id].ID!=id||f.Values[id].Span!=span||!common(pt.op)||goType(f.Values[id].Type)==nil{return pt,false}
        return pt,true
    }
    claim:=func(id IRPlaceID,span IRSpan,typ IRTypeID)(IRPlace,bool){
        if id==0||int(id)>=len(f.Places)||places[id]{return IRPlace{},false}
        row:=f.Places[id]
        if row.ID!=id||row.Span!=span||row.Type!=typ||row.Parent!=0||len(row.Field)!=0{return IRPlace{},false}
        places[id]=true;return row,true
    }
    rejected:=func()(int,error){return -1,fmt.Errorf("different exact sampled scalar switch operand or order")}
    var walk func(ast.Expr,IRValueID,IRBlockID,int,int)(int,error)
    walk=func(raw ast.Expr,id IRValueID,block IRBlockID,after,before int)(int,error){
        if raw==nil{return rejected()}
        expr:=ast.Unparen(raw);sp:=p.SpanNode(expr);pt,ok:=take(id,block,after,before,sp)
        if !ok{return rejected()}
        op:=pt.op;row:=f.Values[id];actual,want:=goType(row.Type),info.TypeOf(expr)
        if actual==nil||want==nil{return rejected()}
        constMatches:=func()bool{
            tv,ok:=info.Types[expr]
            return ok&&tv.Value!=nil&&op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==tv.Value.Kind()&&
                op.Constant.ExactString()==tv.Value.ExactString()&&len(op.Places)==0&&len(op.Inputs)==0&&op.Symbol==0&&op.Instance==0&&op.Type==row.Type&&op.Token==token.ILLEGAL
        }
        if !types.Identical(actual,want){
            tv,ok:=info.Types[expr]
            if !ok||tv.Value==nil||!irIsUntyped(want)||!types.AssignableTo(want,actual)||!typedIRFocusedScalarSwitchInteger(actual,false){return rejected()}
            if op.Op==IRConvert&&len(op.Inputs)==1&&len(op.Places)==0&&op.Symbol==0&&op.Instance==0&&
                op.Type==row.Type&&op.Token==token.ILLEGAL&&op.Constant==nil{
                if _,e:=walk(expr,op.Inputs[0],block,after,pt.index);e!=nil{return -1,e}
            }else if !constMatches(){return rejected()}
            used[id]=true;return pt.index,nil
        }
        direct:=op.Op==IRCall
        if !direct&&(op.Type!=row.Type||op.Symbol!=0||op.Instance!=0){return rejected()}
        if op.Op!=IRConst&&op.Constant!=nil{return rejected()}
        if op.Op!=IRBinary&&op.Token!=token.ILLEGAL{return rejected()}
        switch n:=expr.(type){
        case *ast.Ident:
            v,ok:=info.Uses[n].(*types.Var)
            if !ok||!source.formals[v]||op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1{return rejected()}
            pl,ok:=claim(op.Places[0],sp,row.Type)
            if !ok||pl.Kind!=IRPlaceSymbol||pl.Symbol!=canonical[v]||pl.Base!=0||pl.Index!=0{return rejected()}
        case *ast.BasicLit:if !constMatches(){return rejected()}
        case *ast.IndexExpr:
            if op.Op!=IRLoad||len(op.Inputs)!=0||len(op.Places)!=1{return rejected()}
            pl,ok:=claim(op.Places[0],sp,row.Type)
            if !ok||pl.Kind!=IRPlaceIndex||pl.Symbol!=0||pl.Base==0||pl.Index==0{return rejected()}
            left,e:=walk(n.X,pl.Base,block,after,pt.index);if e!=nil{return -1,e}
            if _,e=walk(n.Index,pl.Index,block,left,pt.index);e!=nil{return -1,e}
            proof.Reads=append(proof.Reads,typedIRFocusedScalarSwitchReadReceipt{Block:block,Instruction:pt.index,
                Span:typedIRArchiveLocalIRSpan{Known:true,Start:sp.Start,End:sp.End},Place:pl.ID,Base:pl.Base,Index:pl.Index,Value:id})
        case *ast.CallExpr:
            if tv,ok:=info.Types[n.Fun];ok&&tv.IsType(){
                if op.Op!=IRConvert||len(op.Inputs)!=1||len(op.Places)!=0||len(n.Args)!=1{return rejected()}
                if _,e:=walk(n.Args[0],op.Inputs[0],block,after,pt.index);e!=nil{return -1,e}
            }else{
                target:=source.calls[n];ref,resolved:=b.Graph.Resolve(f.Instance,n.Fun)
                if target==nil||called[n]||!resolved||ref.Kind!=typedIRDirectFunction||ref.Origin!=target||ref.Instance==0||ref.Signature==nil||
                    !types.Identical(ref.Signature,target.Type())||ref.DynamicInterface||op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||
                    op.Instance!=ref.Instance||b.functions[ref.Instance]!=op.Symbol||!same(op.Type,ref.Signature)||len(op.Inputs)!=len(n.Args)||len(op.Places)!=0{return rejected()}
                sym:=p.Symbols[op.Symbol]
                if sym.ID!=op.Symbol||sym.Object!=target||sym.Kind!=IRSymbolFunc||sym.Package!=f.Package||!same(sym.Type,ref.Signature){return rejected()}
                order:=after
                for j,arg:=range n.Args{
                    input:=op.Inputs[j];if input==0||int(input)>=len(f.Values)||!same(f.Values[input].Type,ref.Signature.Params().At(j).Type()){return rejected()}
                    next,e:=walk(arg,op.Inputs[j],block,order,pt.index);if e!=nil{return -1,e};order=next
                }
                if !same(row.Type,ref.Signature.Results().At(0).Type()){return rejected()}
                called[n]=true
                proof.Cuts=append(proof.Cuts,typedIRFocusedScalarSwitchCutReceipt{Block:block,Instruction:pt.index,
                    Span:typedIRArchiveLocalIRSpan{Known:true,Start:sp.Start,End:sp.End},Symbol:op.Symbol,Instance:op.Instance,Inputs:append([]IRValueID{},op.Inputs...),Result:id})
            }
        case *ast.BinaryExpr:
            if op.Op!=IRBinary||op.Token!=n.Op||len(op.Inputs)!=2||len(op.Places)!=0{return rejected()}
            left,e:=walk(n.X,op.Inputs[0],block,after,pt.index);if e!=nil{return -1,e}
            if _,e=walk(n.Y,op.Inputs[1],block,left,pt.index);e!=nil{return -1,e}
        default:return rejected()
        }
        used[id]=true;return pt.index,nil
    }
    blockAt:=func(id IRBlockID)(*IRBlock,bool){
        if id==0||int(id)>=len(f.Blocks)||blocks[id]{return nil,false}
        blocks[id]=true;return &f.Blocks[id],true
    }
    termEmpty:=func(t IRTerminator)bool{return !t.UseResultSlots&&len(t.Inputs)==0}
    first,ok:=blockAt(f.Entry);if !ok||len(first.Instrs)==0||len(first.Instrs[0].Results)!=1{return fail("exact one saved tag")}
    proof.Tag=first.Instrs[0].Results[0]
    if j,e:=walk(source.tag,proof.Tag,first.ID,-1,len(first.Instrs));e!=nil||j!=0||!same(f.Values[proof.Tag].Type,types.Typ[types.Int]){return fail("exact one saved tag")}
    probe:=first;after:=0
    for _,clause:=range source.clauses{
        row:=typedIRFocusedScalarSwitchCaseReceipt{}
        if clause.candidate!=nil{
            t:=probe.Term;span:=p.SpanNode(clause.candidate)
            if t.Kind!=IRBranch||t.UseResultSlots||len(t.Inputs)!=1||len(t.Targets)!=2||t.Targets[0]==t.Targets[1]||t.Span!=span{return fail("exact ordered equality probe branch")}
            eq,ok:=take(t.Inputs[0],probe.ID,after,len(probe.Instrs),span)
            if !ok||eq.op.Op!=IRBinary||eq.op.Token!=token.EQL||eq.op.Symbol!=0||eq.op.Instance!=0||eq.op.Constant!=nil||len(eq.op.Inputs)!=2||
                eq.op.Inputs[0]!=proof.Tag||len(eq.op.Places)!=0||!same(eq.op.Type,types.Typ[types.Bool])||eq.op.Type!=f.Values[t.Inputs[0]].Type{return fail("exact captured tag equality")}
            if _,e:=walk(clause.candidate,eq.op.Inputs[1],probe.ID,after,eq.index);e!=nil||!same(f.Values[eq.op.Inputs[1]].Type,types.Typ[types.Int]){return fail("exact checked case constant")}
            used[t.Inputs[0]]=true
            row.Constant=info.Types[clause.candidate].Value.ExactString();row.Probe=probe.ID;row.Equal=t.Inputs[0];row.Body=t.Targets[0]
            var okNext bool;probe,okNext=blockAt(t.Targets[1]);if !okNext{return fail("exact unique false continuation")};after=-1
        }else{
            t:=probe.Term
            if len(probe.Instrs)!=0||t.Kind!=IRJump||!termEmpty(t)||len(t.Targets)!=1||t.Span!=p.SpanNode(source.switchNode){return fail("exact exhausted case default jump")}
            proof.DefaultProbe=probe.ID;row.Body=t.Targets[0]
        }
        body,ok:=blockAt(row.Body)
        if !ok||body.Term.Kind!=IRReturn||body.Term.UseResultSlots||len(body.Term.Inputs)!=1||len(body.Term.Targets)!=0||body.Term.Span!=p.SpanNode(clause.returned){return fail("exact source clause return block")}
        row.Return=body.Term.Inputs[0]
        if _,e:=walk(clause.returned.Results[0],row.Return,body.ID,-1,len(body.Instrs));e!=nil||!same(f.Values[row.Return].Type,source.signature.Results().At(0).Type()){return fail("exact source clause return value")}
        proof.Cases=append(proof.Cases,row)
    }
    for j:=1;j<len(f.Blocks);j++{id:=IRBlockID(j);if blocks[id]{continue}
        row:=f.Blocks[j];t:=row.Term
        if proof.UnreachableJoin!=0||len(row.Instrs)!=0||t.Kind!=IRUnreachable||!termEmpty(t)||len(t.Targets)!=0||t.Span!=p.SpanNode(f.Decl){return fail("sole ordinary unreachable switch join")}
        proof.UnreachableJoin=id;blocks[id]=true
    }
    if proof.UnreachableJoin==0||len(blocks)!=len(f.Blocks)-1||len(points)!=len(f.Values)-1||len(used)!=len(points)||len(places)!=len(f.Places)-1||
        len(called)!=len(source.calls)||len(proof.Reads)==0{return fail("complete exact source, CFG, value, place and cut coverage")}
    return proof,nil
}

func(c *typedIRFocusedRootObservationFragment)matchesScalarSwitch(e irRustEmitter)bool{
 return c!=nil&&c.p!=nil&&c.f!=nil&&c.b!=nil&&c.b.Program==c.p&&c.b.Graph!=nil&&e.p==c.p&&e.fn==c.f&&
  e.focusedRootObservation==c&&e.focusedRootCutFragment==nil&&e.interfaces==nil&&
  c.source!=nil&&c.source.readOnlyScalarSwitch!=nil&&c.source.readOnlyScalar==nil&&c.source.readOnlyLexical==nil&&c.source.readOnlyTuple==nil&&c.source.formal==nil&&
  c.source.matchesRoot(c.source.root)&&c.source.matchesGraph(c.b.Graph,c.source.root)&&c.errorObject==nil&&
  c.proof!=nil&&c.proof.Status=="local_ir_observed"&&c.proof.ReadOnlyScalarSwitch!=nil&&c.proof.ReadOnlyTuple==nil&&c.proof.ReadOnlyScalar==nil&&c.proof.ReadOnlyLexical==nil&&
  c.proof.MutableFormal==0&&len(c.proof.Calls)>0&&len(c.source.scalarReads)==0&&len(c.sites)==len(c.proof.Calls)&&
  !c.proof.StartupExpanded&&!c.proof.EmissionAuthority&&!c.proof.ProviderAuthority&&!c.proof.CutImplementationAuthority&&!c.proof.ExecutionAuthority&&
  c.p.Entry==0&&len(c.p.InitPackages)==0&&len(c.p.TestRoots)==0&&len(c.p.Functions)==1&&c.p.Functions[0]==c.f&&
  c.f.Decl==c.source.root.decl&&c.f.Body==c.source.root.decl.Body&&c.f.Receiver==0&&!c.f.InitOwner&&
  c.p.StockProfile==nil&&len(c.p.StockPaths)==0
}
func typedIREmitFocusedReadOnlyScalarSwitchFragment(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
 physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
 source *typedIRArchiveFocusRootObservationPlan,focus *typedIRArchiveDiagnosticFocusedCalls,cutRefs map[string]*typedIRArchiveFocusDecl,
 proof *typedIRArchiveRootObservationIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootObservationFragmentReceipt,error){
 fail:=func(reason string)(*typedIRFocusedRootObservationFragmentReceipt,error){return nil,fmt.Errorf("unproved private read-only scalar switch fragment: %s",reason)}
 if l==nil||p==nil||p.Compiler==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||source.root==nil||source.readOnlyScalarSwitch==nil||
  proof==nil||proof.ReadOnlyScalarSwitch==nil||proof.Status!="local_ir_observed"||proof.Fragment!=nil||proof.StartupExpanded||proof.EmissionAuthority||
  proof.ProviderAuthority||proof.CutImplementationAuthority||proof.ExecutionAuthority||budget==nil||focus==nil||!focus.RootObservationRequested||
  !focus.RootObservationFragmentRequested||focus.RootCutLocalIRRequested||focus.RootCutFragmentRequested||len(cutRefs)==0||len(proof.Calls)==0||
  source.readOnlyTuple!=nil||source.readOnlyScalar!=nil||source.readOnlyLexical!=nil||proof.ReadOnlyTuple!=nil||proof.ReadOnlyScalar!=nil||proof.ReadOnlyLexical!=nil||proof.MutableFormal!=0||p.Entry!=0||len(p.TestRoots)!=0||len(p.InitPackages)!=0||
  len(p.Packages)!=2||len(p.Files)!=2||len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||f.Receiver!=0||f.InitOwner||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||p.IntBits!=64||
  len(p.StockPaths)!=0||p.StockProfile!=nil||p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||len(p.Packages[1].Globals)!=0||
  p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline||
  !source.matchesRoot(source.root)||!source.matchesGraph(b.Graph,source.root){return fail("different verified receiverless scalar switch mode")}
 root:=source.root
 if root.owner==nil||root.owner.Info==nil||root.decl==nil||root.file==nil||root.origin==nil||
  p.SourcePackage(f.Package)!=root.owner||p.fileIDs[root.file]!=f.File||p.Files[f.File].AST!=root.file||p.Files[f.File].Path!=root.raw.logical||
  len(root.raw.raw)>8<<20||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fail("different exact original scalar switch source file")}
 if e:=budget.spendHash(len(root.raw.raw));e!=nil{return nil,e}
 if externalSHA(root.raw.raw)!=root.fileSHA{return fail("different exact original scalar switch source hash")}
 rejoinCuts:=func()error{
  targets:=make([]*typedIRArchiveFocusDecl,0,len(source.targets))
  for _,target:=range source.targets{if target==nil||target.owner!=root.owner{return fmt.Errorf("different actual scalar switch cut owner")};targets=append(targets,target)}
  sort.Slice(targets,func(i,j int)bool{return targets[i].row.ID<targets[j].row.ID})
  for _,target:=range targets{if e:=typedIRFocusedRootCutFinalDeclaration(l,target,budget);e!=nil{return e}}
  return nil
 }
 if e:=rejoinCuts();e!=nil{return nil,e}
 instance:=b.Graph.Instance(f.Instance)
 if instance==nil||instance.External||instance.Origin!=root.origin||instance.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol{return fail("different actual scalar switch root instance")}
 if e:=typedIRFocusedLocalExtent(f);e!=nil{return nil,e}
 if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
 fresh,e:=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cutRefs,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(fresh,source){return fail("different reauthenticated checked scalar switch source")}
 actual,e:=fresh.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(actual,proof){return fail("different reauthenticated complete physical scalar switch proof")}
 source,proof=fresh,actual
 cap:=&typedIRFocusedRootObservationFragment{p:p,b:b,f:f,source:source,proof:proof,sites:map[typedIRFocusedRootCutSite]typedIRFocusedRootObservationSite{},seen:map[typedIRFocusedRootCutSite]bool{}}
 emitter:=irRustEmitter{p:p,fn:f,focusedRootObservation:cap}
 abi:=func(t types.Type)(typedIRFocusedMethodFragmentABI,error){
  if !typedIRFocusedScalarSwitchInteger(t,false)&&!typedIRFocusedScalarSwitchByteSlice(t){return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different scalar switch concrete ABI type")}
  for j:=1;j<len(p.Types);j++{if p.Types[j].Go!=nil&&types.Identical(p.Types[j].Go,t){
   goText,e:=budget.typeText(t);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
   rust,e:=emitter.rustType(IRTypeID(j));if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
   return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rust},nil
  }}
  return typedIRFocusedMethodFragmentABI{},fmt.Errorf("missing actual scalar switch concrete ABI type")
 }
 switchCuts:=map[typedIRFocusedRootCutSite]typedIRFocusedScalarSwitchCutReceipt{}
 for _,row:=range proof.ReadOnlyScalarSwitch.Cuts{
  key:=typedIRFocusedRootCutSite{row.Block,row.Instruction}
  if _,ok:=switchCuts[key];ok{return fail("duplicate actual independently proved switch cut")}
  switchCuts[key]=row
 }
 sourceCalls:=map[IRSpan]typedIRArchiveRootObservationCall{}
 for call,row:=range source.calls{if row.origin!=nil{sp:=p.SpanNode(call);if _,ok:=sourceCalls[sp];ok{return fail("different unique scalar switch source call")};sourceCalls[sp]=row}}
 cuts:=map[*types.Func]*typedIRFocusedRootObservationCut{}
 for _,call:=range proof.Calls{
  if call.Block==0||int(call.Block)>=len(f.Blocks)||call.Instruction<0||call.Instruction>=len(f.Blocks[call.Block].Instrs)||call.DiscardedResults||call.CrossBlockMethod||call.MethodValue!=0||call.ReceiverValue!=0{return fail("different exact direct scalar switch cut coordinate")}
  op:=f.Blocks[call.Block].Instrs[call.Instruction]
  check,exists:=switchCuts[typedIRFocusedRootCutSite{call.Block,call.Instruction}]
  if !exists||check.Symbol!=op.Symbol||check.Instance!=op.Instance||len(op.Results)!=1||check.Result!=op.Results[0]||!reflect.DeepEqual(check.Inputs,op.Inputs)||!check.Span.Known||check.Span.Start!=op.Span.Start||check.Span.End!=op.Span.End{return fail("different independently rejoined scalar switch cut")}
  row,ok:=sourceCalls[op.Span];if !ok||row.origin==nil||!reflect.DeepEqual(row.edge.Site,call.Source)||op.Op!=IRCall||op.Callee!=0||op.Symbol!=call.Symbol||len(op.Results)!=1{return fail("different actual direct scalar switch cut")}
  fn:=row.origin
  sig,ok:=fn.Type().(*types.Signature);if !ok||!typedIRFocusedScalarSwitchSignature(sig){return fail("different exact scalar switch cut signature")}
  cut:=cuts[fn]
  if cut==nil{
   key:="";var declaration *typedIRArchiveDiagnosticSourceDeclaration
   target:=source.targets[fn]
   if target==nil||call.Source.Kind!="direct_function"||target.origin!=fn{return fail("different checked scalar switch caller cut")}
   d:=target.row;declaration=&d;key=d.ID
   cut=&typedIRFocusedRootObservationCut{Key:key,Source:row.edge.Site,Declaration:declaration,RustName:"cut_"+name(fn.Name())+"_"+externalSHA([]byte(key))[:16],
    Instance:call.Instance,Symbol:call.Symbol,Params:[]typedIRFocusedMethodFragmentABI{},Results:[]typedIRFocusedMethodFragmentABI{},NeedsIndependentImplementation:true}
   for j:=0;j<sig.Params().Len();j++{x,e:=abi(sig.Params().At(j).Type());if e!=nil{return nil,e};cut.Params=append(cut.Params,x)}
   for j:=0;j<sig.Results().Len();j++{x,e:=abi(sig.Results().At(j).Type());if e!=nil{return nil,e};cut.Results=append(cut.Results,x)}
   cut.ABI=typedIRFocusedRootCutABI{Instance:cut.Instance,Symbol:cut.Symbol,RustName:cut.RustName,Params:cut.Params,Results:cut.Results,NeedsIndependentImplementation:true}
   if declaration!=nil{cut.ABI.Declaration=*declaration}
   cuts[fn]=cut
  }
  if cut.Instance!=call.Instance||cut.Symbol!=call.Symbol{return fail("different repeated checked scalar switch cut")}
  cut.Calls++;cut.ABI.Calls=cut.Calls
  key:=typedIRFocusedRootCutSite{call.Block,call.Instruction}
  if _,ok:=cap.sites[key];ok{return fail("duplicate physical scalar switch cut")}
  cap.sites[key]=typedIRFocusedRootObservationSite{kind:5,instruction:typedIRRecoverCopiedInstruction(op),cut:cut}
 }
 if !cap.matchesScalarSwitch(emitter)||len(cuts)==0||len(cap.sites)!=len(proof.ReadOnlyScalarSwitch.Cuts){return fail("different exact scalar switch cut roster")}
 params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
 for _,v:=range f.Params{x,e:=abi(p.Types[p.Symbols[v].Type].Go);if e!=nil{return nil,e};params=append(params,x)}
 for _,v:=range f.Results{x,e:=abi(p.Types[p.Symbols[v].Type].Go);if e!=nil{return nil,e};results=append(results,x)}
 if len(results)!=1||!typedIRFocusedScalarSwitchInteger(source.readOnlyScalarSwitch.signature.Results().At(0).Type(),false){return fail("different exact scalar switch result ABI")}
 methods:=[]typedIRFocusedRootObservationCut{}
 for _,cut:=range cuts{methods=append(methods,*cut)}
 sort.Slice(methods,func(i,j int)bool{return methods[i].Key<methods[j].Key})
 var trait strings.Builder;trait.WriteString("pub trait RootCuts: 'static {\n")
 for _,item:=range methods{
  arg,ret:=[]string{},[]string{}
  for j,v:=range item.Params{arg=append(arg,fmt.Sprintf("arg%d: %s",j,v.RustType))}
  for _,v:=range item.Results{ret=append(ret,v.RustType)}
  fmt.Fprintf(&trait,"    fn %s(%s) -> %s;\n",item.RustName,strings.Join(arg,", "),irResultType(ret))
 }
 trait.WriteString("}\n")
 typeCount:=len(p.Types);symbol:=emitter.unqualified(f.Symbol)
 raw,e:=emitter.function(f);if e!=nil{return nil,e}
 code,e:=typedIRRustCodeOnly(raw);if e!=nil{return nil,e}
 traitCode,e:=typedIRRustCodeOnly(trait.String());if e!=nil{return nil,e}
 if !cap.parameterAdded||len(cap.seen)!=len(cap.sites)||len(p.Types)!=typeCount||len(raw)==0||len(raw)>128<<10||trait.Len()>16<<10||
  !strings.HasPrefix(raw,"pub fn "+symbol+"<Cut: crate::go_root_observation_abi::RootCuts>(")||
  strings.Contains(code,typedIRRootObservationCallerError)||strings.Count(code,"Cut::")!=len(cap.sites){return fail("different complete ordinary scalar switch renderer/per-site census")}
 for _,item:=range methods{if strings.Count(code,"Cut::"+item.RustName+"(")!=item.Calls||strings.Count(traitCode,"fn "+item.RustName+"(")!=1{return fail("different repeated caller scalar switch ABI occurrence roster")}}
 required:=map[string]bool{}
 for _,m:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(code+traitCode,-1){
  switch m[1]{case "go_memory","go_root_observation_abi","typed_ir_runtime":required[m[1]]=true
   default:return fail("unexpected ordinary scalar switch runtime module "+m[1])}
 }
 if !required["go_memory"]||!required["go_root_observation_abi"]{return fail("missing actual scalar switch caller ABI")}
 runtime:=[]typedIRFocusedRootObservationRuntimeSource{}
 for _,item:=range []struct{module,path string;raw []byte}{{"go_memory","go_memory.rs",[]byte(genericMemoryRuntime)},{"typed_ir_runtime","typed_ir_runtime.rs",[]byte(typedIRRustRuntime)}}{
  if !required[item.module]{continue}
  hash:=externalSHA(item.raw);if e=budget.spendReceipt(1,item.path,hash,string(item.raw));e!=nil{return nil,e}
  runtime=append(runtime,typedIRFocusedRootObservationRuntimeSource{Path:item.path,SHA256:hash,Source:string(item.raw)})
 }
 if e=typedIRFocusedLocalExtent(f);e!=nil{return nil,e}
 if e=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
 if e=budget.spendHash(len(root.raw.raw));e!=nil{return nil,e}
 if externalSHA(root.raw.raw)!=root.fileSHA||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fail("different final original checked scalar switch source")}
 finalSource,e:=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cutRefs,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(finalSource,source){return fail("different final authenticated scalar switch source")}
 finalProof,e:=finalSource.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
 if !reflect.DeepEqual(finalProof,proof){return fail("different final complete scalar switch physical proof")}
 if e=rejoinCuts();e!=nil{return nil,e}
 if e=budget.spendReceipt(0,raw,trait.String(),symbol);e!=nil{return nil,e}
 return &typedIRFocusedRootObservationFragmentReceipt{Schema:"go2rust-focused-root-observation-fragment/v1",Declaration:root.row,
  RustSymbol:symbol,Rust:raw,RustSHA256:externalSHA([]byte(raw)),TypesRust:"",TypesRustSHA256:externalSHA(nil),
  CutTraitRust:trait.String(),CutTraitSHA256:externalSHA([]byte(trait.String())),Params:params,Results:results,MutableFormalIndex:-1,
  ReadOnlyScalarSwitch:proof.ReadOnlyScalarSwitch,Cuts:methods,EndianSites:[]typedIRFocusedRootObservationEndianSite{},
  Records:[]typedIRFocusedMethodFragmentRecord{},Metadata:[]typedIRFocusedRootObservationBuiltinMetadata{},StockSourceSHA256:map[string]string{},
  StockSelectedGoFiles:[]string{},StockCompiledGoFiles:[]string{},RuntimeSources:runtime},nil
}
