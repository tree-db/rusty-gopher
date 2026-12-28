package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "slices"
)

type typedIRArchiveScalarStockPhysicalRow struct{
    Source typedIRArchiveLocalIRSpan `json:"source"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
    Instance IRInstanceID `json:"instance"`
    Symbol IRSymbolID `json:"symbol"`
    ReceiverPlace IRPlaceID `json:"receiver_place,omitempty"`
    ReceiverValue IRValueID `json:"receiver_value,omitempty"`
    Callable IRValueID `json:"callable,omitempty"`
    Inputs []IRValueID `json:"inputs"`
    Result IRValueID `json:"result"`
    Width int `json:"guarded_width,omitempty"`
    GuardBranch IRBlockID `json:"guard_branch,omitempty"`
    GuardTrue IRBlockID `json:"guard_true,omitempty"`
}
type typedIRArchiveLocalScalarStockReceipt struct{
    Calls []typedIRArchiveScalarStockPhysicalRow `json:"calls"`
    ReadOnly bool `json:"read_only"`
    StartupAuthority bool `json:"startup_authority"`
    EmissionAuthority bool `json:"emission_authority"`
    Affine *typedIRArchiveScalarStockAffineReceipt `json:"affine,omitempty"`
    Counted *typedIRArchiveScalarStockCountedReceipt `json:"counted,omitempty"`
}
type typedIRFocusedScalarStockSite struct{block IRBlockID;index int}
type typedIRArchiveScalarStockPhysical struct{
    receipt *typedIRArchiveLocalScalarStockReceipt
    calls map[[2]int]typedIRArchiveScalarStockPhysicalRow
    globals map[IRPlaceID]bool
    endian map[typedIRFocusedScalarStockSite]IRInstr
    lexical map[typedIRFocusedScalarStockSite]IRInstr
    views map[typedIRFocusedScalarStockSite]IRInstr
    indexes map[typedIRFocusedScalarStockSite]IRInstr
}
func(s *typedIRArchiveFocusScalarStockSource) checkedIR(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,budget *typedIRArchiveFocusBudget)(*typedIRArchiveScalarStockPhysical,error){
    fail:=func(reason string)(*typedIRArchiveScalarStockPhysical,error){return nil,fmt.Errorf("focused scalar stock verified IR: %s",reason)}
    if s==nil||p==nil||b==nil||b.Program!=p||f==nil||budget==nil||s.root==nil||s.root.owner==nil||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.Functions)!=1||p.Functions[0]!=f||f.Receiver!=0||f.Decl!=s.root.decl||
        f.Body!=s.root.decl.Body||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||len(p.StockPaths)!=2||
        !p.StockPaths["encoding/binary"]||!p.StockPaths["bytes"]{return fail("different disposable checked root")}
    if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
    if e:=typedIRArchiveScalarStockControlCensus(f);e!=nil{return nil,e}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    uses:=map[IRValueID]int{}
    for _,pl:=range f.Places[1:]{
        if pl.Kind==IRPlaceIndex&&s.counted!=nil{continue}
        if pl.Kind!=IRPlaceSymbol||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||
        pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols){return fail("unproved scalar storage place")}}
    for _,block:=range f.Blocks[1:]{
        for _,id:=range block.Term.Inputs{uses[id]++}
        for j,op:=range block.Instrs{
            switch op.Op{
            case IRDeclare,IRZero,IRConst,IRLoad,IRStore,IRLen,IRBinary,IRUnary,IRConvert,IRMethodRef,IRCall:
            case IRSliceView:
                if s.affine==nil{return fail("unproved scalar byte view")}
            default:return fail("unproved non-read-only scalar operation")
            }
            if op.Closure!=0||len(op.CompositeKeys)!=0||len(op.SelectCases)!=0||op.SelectDefault||op.Spread||op.Ellipsis||
                op.Index!=0||len(op.FieldPath)!=0||op.DeclaringReceiver!=0||op.Op!=IRSliceView&&op.BoundMask!=0||op.Op==IRSliceView&&op.BoundMask&^3!=0||
                op.Op!=IRMethodRef&&op.Receiver!=IRReceiverNone||op.Op!=IRCall&&op.Callee!=0||len(op.Results)>1{return fail("unproved stock scalar metadata")}
            if op.Op!=IRBinary&&op.Op!=IRUnary&&op.Token!=token.ILLEGAL{return fail("unproved scalar token")}
            if op.Op==IRBinary{
                switch op.Token{case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR,token.AND_NOT,token.LAND,token.LOR:
                default:return fail("unproved physical scalar binary operator")}
            }
            if op.Op==IRUnary{
                switch op.Token{case token.ADD,token.SUB,token.NOT,token.XOR:default:return fail("unproved physical scalar unary operator")}
            }
            if op.Op==IRConvert{
                if len(op.Inputs)!=1||len(op.Results)!=1||op.Inputs[0]==0||int(op.Inputs[0])>=len(f.Values)||op.Results[0]==0||int(op.Results[0])>=len(f.Values){return fail("different actual scalar conversion")}
                for _,v:=range append(append([]IRValueID{},op.Inputs...),op.Results...){id:=f.Values[v].Type;if id==0||int(id)>=len(p.Types)||!typedIRArchiveScalarStockType(p.Types[id].Go){return fail("unproved nonprimitive physical conversion")}}
            }
            if op.Callee!=0{uses[op.Callee]++}
            for _,v:=range op.Inputs{uses[v]++}
            for _,v:=range op.Results{
                if _,ok:=points[v];ok||v==0||int(v)>=len(f.Values){return fail("different actual scalar producer census")}
                points[v]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:j}
            }
        }
    }
    if len(points)!=len(f.Values)-1{return fail("incomplete actual scalar producer census")}
    out:=&typedIRArchiveScalarStockPhysical{receipt:&typedIRArchiveLocalScalarStockReceipt{ReadOnly:true},
        calls:map[[2]int]typedIRArchiveScalarStockPhysicalRow{},globals:map[IRPlaceID]bool{},endian:map[typedIRFocusedScalarStockSite]IRInstr{},
        lexical:map[typedIRFocusedScalarStockSite]IRInstr{}}
    info:=s.root.owner.Info
    var affine *typedIRScalarStockAffinePhysical
    var countedEdge *typedIRScalarStockCountedEdge
    if s.counted!=nil{
        if s.affine==nil{return fail("missing checked counted minimum")}
        var e error;countedEdge,e=typedIRScalarStockCountedEdgeFor(p,f,s.counted);if e!=nil{return nil,e}
    }
    if s.affine!=nil{
        var e error
        affine,e=newTypedIRScalarStockAffinePhysical(p,b,f,info,s.affine,points,uses,countedEdge);if e!=nil{return nil,e}
        out.views=map[typedIRFocusedScalarStockSite]IRInstr{};out.receipt.Affine=affine.receipt
    }
    if s.counted!=nil{
        var e error;out.receipt.Counted,out.indexes,e=typedIRScalarStockCountedPhysical(affine,s.counted,countedEdge);if e!=nil{return nil,e}
        if e=budget.spendReceipt(8+6*len(out.receipt.Counted.Reads));e!=nil{return nil,e}
    }
    typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types){return nil};return p.Types[id].Go}
    valueType:=func(id IRValueID)types.Type{if id==0||int(id)>=len(f.Values){return nil};return typ(f.Values[id].Type)}
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if op.Op!=IRCall{continue}
        key:=[2]int{op.Span.Start,op.Span.End}
        source,ok:=s.sites[key]
        if !ok||out.calls[key].Result!=0||op.Span!=p.SpanNode(source.call)||len(op.Results)!=1||len(op.Places)!=0||
            len(op.Inputs)!=len(source.call.Args)||!types.Identical(typ(op.Type),source.signature)||
            !types.Identical(valueType(op.Results[0]),source.signature.Results().At(0).Type()){return fail("different exact actual scalar stock call")}
        row:=typedIRArchiveScalarStockPhysicalRow{Source:typedIRArchiveLocalIRSpan{Known:true,Start:key[0],End:key[1]},Block:block.ID,Instruction:j,
            Inputs:append([]IRValueID(nil),op.Inputs...),Result:op.Results[0],Width:source.width}
        after:=-1
        if source.width!=0{
            if op.Callee==0||op.Symbol!=0||op.Instance!=0{return fail("different actual bound endian call")}
            ref,ok:=points[op.Callee]
            if !ok||ref.block!=block.ID||ref.index>=j||ref.op.Op!=IRMethodRef||ref.op.Receiver!=IRReceiverCopy||
                ref.op.Span!=p.SpanNode(source.methodSelector)||len(ref.op.Inputs)!=1||len(ref.op.Results)!=1||uses[op.Callee]!=1||
                ref.op.Symbol==0||int(ref.op.Symbol)>=len(p.Symbols)||p.Symbols[ref.op.Symbol].Object!=source.fn||
                !types.Identical(valueType(op.Callee),source.signature){return fail("different exact sampled endian callable")}
            checked,e:=typedIREndianPlanSite(p,b,f,ref.op)
            if e!=nil||checked==nil||checked.method==nil||checked.method.method!=source.fn||checked.method.put||checked.method.width!=source.width{
                return fail("different canonical checked endian method")
            }
            id:=ref.op.Inputs[0];recv,ok:=points[id]
            if !ok||recv.block!=block.ID||recv.index>=ref.index||recv.op.Op!=IRLoad||recv.op.Span!=p.SpanNode(source.methodSelector)||
                len(recv.op.Inputs)!=0||len(recv.op.Results)!=1||len(recv.op.Places)!=1||uses[id]!=1||!types.Identical(valueType(id),source.variable.Type()){return fail("different actual sampled endian value")}
            place:=f.Places[recv.op.Places[0]]
            if place.Span!=p.SpanNode(source.receiver)||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Object!=source.variable||
                place.Type!=p.Symbols[place.Symbol].Type||
                !p.Symbols[place.Symbol].Global||!p.Symbols[place.Symbol].External||out.globals[place.ID]{return fail("different canonical checked endian storage")}
            checked,e=typedIREndianPlanSite(p,b,f,recv.op)
            if e!=nil||checked==nil||checked.global==nil||checked.global.variable!=source.variable{return fail("different canonical checked endian value")}
            // A source lower bound is not itself a physical grant: select
            // the nearest independently proved true edge, not merely
            // the nearest syntactically eligible condition.
            if source.views[0]==nil{
                for _,candidate:=range source.guards{
                    guard,yes,err:=typedIRScalarStockGuardPhysical(p,f,info,candidate,block.ID,points)
                    if err==nil{row.GuardBranch,row.GuardTrue=guard,yes;break}
                }
                if row.GuardBranch==0||row.GuardTrue==0{return fail("different actual checked scalar stock width guard or true-edge dominance")}
            }else if affine==nil{return fail("missing actual checked affine stock view")}
            row.Symbol,row.Instance,row.ReceiverPlace,row.ReceiverValue,row.Callable=ref.op.Symbol,ref.op.Instance,place.ID,id,op.Callee
            out.globals[place.ID]=true
            out.endian[typedIRFocusedScalarStockSite{recv.block,recv.index}]=typedIRScalarStockCopyOpExact(recv.op)
            out.endian[typedIRFocusedScalarStockSite{ref.block,ref.index}]=typedIRScalarStockCopyOpExact(ref.op)
            after=ref.index
        }else{
            if op.Callee!=0||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=source.fn||
                !p.Symbols[op.Symbol].External||op.Instance==0{return fail("different canonical checked direct lexical call")}
            if e:=checkTypedIRStockExternalInstance(p,b,op);e!=nil{return nil,e}
            row.Symbol,row.Instance=op.Symbol,op.Instance
            out.lexical[typedIRFocusedScalarStockSite{block.ID,j}]=typedIRScalarStockCopyOpExact(op)
        }
        for i,arg:=range source.call.Args{
            var e error
            if view:=source.views[i];view!=nil{
                if affine==nil{return fail("missing actual affine source and physical plan")}
                var checked typedIRArchiveScalarStockAffineViewRow
                checked,after,e=affine.view(view,op.Inputs[i],block.ID,after,j)
                if e!=nil{return nil,e}
                key:=typedIRFocusedScalarStockSite{checked.Block,checked.Instruction}
                if _,ok:=out.views[key];ok{return fail("duplicate actual affine view consumer")}
                out.views[key]=typedIRScalarStockCopyOpExact(f.Blocks[key.block].Instrs[key.index])
                out.receipt.Affine.Views=append(out.receipt.Affine.Views,checked)
                if e=budget.spendReceipt(3+len(checked.Inputs));e!=nil{return nil,e}
            }else{
                if affine!=nil{after,e=affine.sample(arg,op.Inputs[i],block.ID,after,j)
                }else{after,e=typedIRArchiveRootCutArgument(p,f,info,arg,op.Inputs[i],points,nil,block.ID,after,j)}
                if e!=nil{return nil,e}
            }
        }
        if e:=budget.spendReceipt(3+len(row.Inputs));e!=nil{return nil,e}
        out.calls[key]=row;out.receipt.Calls=append(out.receipt.Calls,row)
    }}
    if len(out.calls)!=len(s.calls)||len(out.endian)!=2*(len(s.calls)-len(out.lexical)){return fail("incomplete exact actual stock call roster")}
    // Every global or method preparation is exactly one of the
    // authenticated source occurrences, and no descriptor formal or
    // global can be written using any accepted scalar writer form.
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        if op.Op==IRMethodRef{if _,ok:=out.endian[typedIRFocusedScalarStockSite{block.ID,j}];!ok{return fail("unproved method preparation")}}
        if op.Op==IRSliceView{if _,ok:=out.views[typedIRFocusedScalarStockSite{block.ID,j}];!ok{return fail("unproved actual affine stock view census")}}
        if op.Symbol!=0&&(op.Op==IRDeclare||op.Op==IRZero||op.Op==IRStore){
            if int(op.Symbol)>=len(p.Symbols){return fail("different actual scalar symbol")}
            sym:=p.Symbols[op.Symbol];v,_:=sym.Object.(*types.Var)
            if sym.Global||sym.External||s.formals[v]||!typedIRArchiveScalarStockType(typ(sym.Type)){return fail("unproved scalar symbol mutation")}
        }
        for _,id:=range op.Places{
            if id==0||int(id)>=len(f.Places){return fail("different physical storage place")}
            pl:=f.Places[id]
            if pl.Kind==IRPlaceIndex{
                checked,ok:=out.indexes[typedIRFocusedScalarStockSite{block.ID,j}]
                if !ok||op.Op!=IRLoad||len(checked.Places)!=1||checked.Places[0]!=id{return fail("unproved counted index use")};continue
            }
            sym:=p.Symbols[pl.Symbol]
            if sym.Global||sym.External{
                if op.Op!=IRLoad||!out.globals[id]{return fail("unproved external value use")}
                point,ok:=out.endian[typedIRFocusedScalarStockSite{block.ID,j}]
                if !ok||point.Op!=IRLoad{return fail("unproved exact external load census")}
            }else if op.Op==IRDeclare||op.Op==IRStore||op.Op==IRZero{
                v,_:=sym.Object.(*types.Var)
                if s.formals[v]||!typedIRArchiveScalarStockType(typ(sym.Type)){return fail("unproved descriptor or nonscalar storage mutation")}
            }
        }
    }}
    for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceIndex{continue};if p.Symbols[pl.Symbol].Global&&!out.globals[pl.ID]{return fail("unproved external physical place")}}
    return out,nil
}



// A source-proven width is authority only when the actual physical
// guard is the original checked expression and its true edge dominates
// the stock call. Short circuit AND is verified against the actual
// ordinary SSA temporary's unique two stores and merge, not assumed.
func typedIRScalarStockGuardPhysical(p *IRProgram,f *IRFunction,info *types.Info,guard *ast.IfStmt,
    callBlock IRBlockID,points map[IRValueID]typedIRArchiveRootCutProducer)(IRBlockID,IRBlockID,error){
    fail:=func()(IRBlockID,IRBlockID,error){return 0,0,fmt.Errorf("different actual checked scalar stock width guard or true-edge dominance")}
    if p==nil||f==nil||info==nil||guard==nil||callBlock==0||int(callBlock)>=len(f.Blocks)||f.Entry==0||len(f.Blocks)>257{return fail()}
    valid:=func(id IRBlockID)bool{return id>0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    if !valid(f.Entry)||!valid(callBlock){return fail()}
    reach:=func(start,target,avoid IRBlockID,omit IRBlockID,edge int)bool{
        seen:=map[IRBlockID]bool{};todo:=[]IRBlockID{start}
        for len(todo)>0{
            id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
            if !valid(id)||id==avoid||seen[id]{continue}
            if id==target{return true};seen[id]=true
            for j,next:=range f.Blocks[id].Term.Targets{if id!=omit||j!=edge{todo=append(todo,next)}}
        }
        return false
    }
    dominatedEdge:=func(from IRBlockID,edge int,target IRBlockID)bool{
        if !valid(from)||!valid(target)||edge<0||edge>=len(f.Blocks[from].Term.Targets){return false}
        next:=f.Blocks[from].Term.Targets[edge]
        return valid(next)&&reach(f.Entry,from,0,0,-1)&&reach(next,target,0,0,-1)&&!reach(f.Entry,target,0,from,edge)
    }
    branchBySpan:=func(span IRSpan)(IRBlockID,bool){
        found:=IRBlockID(0)
        for _,b:=range f.Blocks[1:]{if b.Term.Kind==IRBranch&&b.Term.Span==span{
            if found!=0||len(b.Term.Inputs)!=1||len(b.Term.Targets)!=2||b.Term.Targets[0]==b.Term.Targets[1]||
                !valid(b.Term.Targets[0])||!valid(b.Term.Targets[1]){return 0,false};found=b.ID
        }}
        return found,found!=0
    }
    var prove func(ast.Expr,IRValueID,IRBlockID,int,int)bool
    prove=func(expr ast.Expr,id IRValueID,block IRBlockID,before,depth int)bool{
        if expr==nil||depth>16||id==0||int(id)>=len(f.Values)||!valid(block){return false}
        expr=ast.Unparen(expr);pt,ok:=points[id];span:=p.SpanNode(expr)
        if !ok||pt.block!=block||pt.index>=before||pt.op.Span!=span||f.Values[id].Span!=span||
            len(pt.op.Results)!=1||pt.op.Results[0]!=id{return false}
        x,ok:=expr.(*ast.BinaryExpr);if !ok{return false}
        if x.Op==token.LAND{
            if pt.op.Op!=IRLoad||len(pt.op.Places)!=1||len(pt.op.Inputs)!=0||pt.op.Places[0]==0||int(pt.op.Places[0])>=len(f.Places){return false}
            place:=f.Places[pt.op.Places[0]]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Parent!=0||place.Base!=0||place.Index!=0||
                place.Span!=span||p.Symbols[place.Symbol].Global||p.Symbols[place.Symbol].External{return false}
            sourceBranch,ok:=branchBySpan(span);if !ok||sourceBranch==block{return false}
            term:=f.Blocks[sourceBranch].Term
            left:=term.Inputs[0]
            if !prove(x.X,left,sourceBranch,len(f.Blocks[sourceBranch].Instrs),depth+1){return false}
            rhs,skip:=term.Targets[0],term.Targets[1]
            var right IRValueID;var rightBlock IRBlockID;rightAt:=-1
            declares,stores,skips,inits:=0,0,0,0
            declareAt:=-1
            for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
                direct:=op.Symbol==place.Symbol
                via:=false
                for _,pid:=range op.Places{if pid!=0&&int(pid)<len(f.Places)&&f.Places[pid].Symbol==place.Symbol{via=true}}
                if !direct&&!via{continue}
                switch op.Op{
                case IRDeclare:
                    if !direct||via||b.ID!=sourceBranch||op.Span!=span||op.Type!=place.Type||len(op.Places)!=0||len(op.Inputs)!=0||len(op.Results)!=0||declares!=0{return false}
                    declares++;declareAt=j
                case IRStore:
                    if direct||len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0||op.Span!=span{return false}
                    if b.ID==sourceBranch{
                        // temporary() uses declare(), which creates an
                        // independent same-symbol place and writes the
                        // actual zero before returning the branch place.
                        pid:=op.Places[0];if pid==0||int(pid)>=len(f.Places)||pid==place.ID||declares!=1||j!=declareAt+2||inits!=0{return false}
                        initial:=f.Places[pid];z:=op.Inputs[0];zero,ok:=points[z]
                        if initial.Kind!=IRPlaceSymbol||initial.Symbol!=place.Symbol||initial.Type!=place.Type||initial.Span!=span||
                            initial.Parent!=0||initial.Base!=0||initial.Index!=0||len(initial.Field)!=0||!ok||zero.block!=b.ID||zero.index!=declareAt+1||
                            zero.op.Op!=IRZero||zero.op.Span!=span||zero.op.Symbol!=0||len(zero.op.Places)!=0||len(zero.op.Inputs)!=0||
                            len(zero.op.Results)!=1||zero.op.Results[0]!=z||z==0||int(z)>=len(f.Values)||f.Values[z].Type!=place.Type{return false}
                        count:=0
                        for _,bb:=range f.Blocks[1:]{for _,value:=range bb.Term.Inputs{if value==z{count++}};for _,ii:=range bb.Instrs{for _,value:=range ii.Inputs{if value==z{count++}};if ii.Callee==z{count++}}}
                        if count!=1{return false};inits++;continue
                    }
                    if op.Places[0]!=place.ID{return false}
                    stores++
                    if b.ID==skip{
                        if op.Inputs[0]!=left{return false};skips++
                    }else{
                        if right!=0{return false};right=op.Inputs[0];rightBlock=b.ID;rightAt=j
                    }
                case IRLoad:
                    if b.ID!=block||j!=pt.index||!via||direct||len(op.Places)!=1||op.Places[0]!=place.ID{return false}
                case IRZero,IRAddress:return false
                }
            }}
            if declares!=1||inits!=1||stores!=2||skips!=1||right==0||rightBlock==skip||!valid(rightBlock)||rightAt<0||
                !dominatedEdge(sourceBranch,0,rightBlock)||reach(rhs,skip,0,0,-1)||reach(rhs,block,rightBlock,0,-1)||
                !prove(x.Y,right,rightBlock,rightAt,depth+1){return false}
            jumpTo:=func(id IRBlockID)bool{t:=f.Blocks[id].Term;return t.Kind==IRJump&&t.Span==span&&len(t.Inputs)==0&&len(t.Targets)==1&&t.Targets[0]==block}
            return jumpTo(skip)&&jumpTo(rightBlock)
        }
        if x.Op!=token.EQL&&x.Op!=token.GEQ&&x.Op!=token.GTR||pt.op.Op!=IRBinary||pt.op.Token!=x.Op||
            len(pt.op.Inputs)!=2||len(pt.op.Places)!=0{return false}
        call,ok:=ast.Unparen(x.X).(*ast.CallExpr)
        if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return false}
        callID,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||info.Uses[callID]!=types.Universe.Lookup("len"){return false}
        left,right:=pt.op.Inputs[0],pt.op.Inputs[1]
        a,ok:=points[left];b,ok2:=points[right]
        if !ok||!ok2||a.block!=block||b.block!=block||a.index>=b.index||b.index>=pt.index||
            a.op.Op!=IRLen||a.op.Span!=p.SpanNode(call)||len(a.op.Inputs)!=1||len(a.op.Results)!=1||a.op.Results[0]!=left||
            a.op.Symbol==0||int(a.op.Symbol)>=len(p.Symbols)||p.Symbols[a.op.Symbol].Object!=types.Universe.Lookup("len")||
            b.op.Op!=IRConst||b.op.Span!=p.SpanNode(ast.Unparen(x.Y))||len(b.op.Inputs)!=0||len(b.op.Results)!=1||b.op.Results[0]!=right{return false}
        tv:=info.Types[x.Y]
        if tv.Value==nil||tv.Value.Kind()!=constant.Int||b.op.Constant==nil||b.op.Constant.Kind()!=constant.Int||
            b.op.Constant.ExactString()!=tv.Value.ExactString(){return false}
        _,e:=typedIRArchiveRootCutArgument(p,f,info,call.Args[0],a.op.Inputs[0],points,nil,block,-1,a.index)
        return e==nil
    }
    id,ok:=branchBySpan(p.SpanNode(guard));if !ok{return fail()}
    block:=f.Blocks[id];condition:=block.Term.Inputs[0]
    if !prove(guard.Cond,condition,id,len(block.Instrs),0)||!dominatedEdge(id,0,callBlock){return fail()}
    return id,block.Term.Targets[0],nil
}

// Retain exact nil/empty/ordered operand vectors independently of
// the mutable verified frame. This profile already refuses all
// aggregate and select metadata before any instruction is copied.
func typedIRScalarStockCopyOpExact(i IRInstr)IRInstr{
    i.Inputs=slices.Clone(i.Inputs)
    i.Results=slices.Clone(i.Results)
    i.Places=slices.Clone(i.Places)
    i.FieldPath=slices.Clone(i.FieldPath)
    return i
}

 // Ordinary lowering can retain the empty join after all arms return.
 // Admit only that graph property; a reachable unreachable terminator,
 // any instructions in such a dead block, or an unproved terminator
 // remains outside the checked scalar stock source profile.
 func typedIRArchiveScalarStockControlCensus(f *IRFunction)error{
    fail:=func()error{return fmt.Errorf("focused scalar stock verified IR: unproved scalar control terminator")}
    if f==nil||f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Blocks)>257{return fail()}
    valid:=func(id IRBlockID)bool{return id!=0&&int(id)<len(f.Blocks)&&f.Blocks[id].ID==id}
    for i,b:=range f.Blocks[1:]{if b.ID!=IRBlockID(i+1){return fail()};for _,target:=range b.Term.Targets{if !valid(target){return fail()}}}
    reachable:=map[IRBlockID]bool{}
    todo:=[]IRBlockID{f.Entry}
    for len(todo)!=0{
        id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
        if !valid(id){return fail()};if reachable[id]{continue};reachable[id]=true
        todo=append(todo,f.Blocks[id].Term.Targets...)
    }
    for _,b:=range f.Blocks[1:]{switch b.Term.Kind{
    case IRReturn,IRBranch,IRJump:
    case IRUnreachable:
        if reachable[b.ID]||len(b.Instrs)!=0||len(b.Term.Inputs)!=0||len(b.Term.Targets)!=0||b.Term.UseResultSlots{return fail()}
    default:return fail()
    }}
    return nil
 }
