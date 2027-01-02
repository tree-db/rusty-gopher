package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// This proof authorizes only ordinary byte reuse append on the true
// edge of a checked cap(dst)-len(dst)>=N or >=len(src) guard. It grants no allocator class
// or default Go growth profile. All reachable callers of the selected
// private ordinary command function must also supply an exact explicit
// make or nil descriptor, including a stable dominating local make.
// Spread also admits an exact constant-bounds view of that stable header.
type typedIRCheckedNoGrowthAppendProof struct {
    Status string
    Frame IRInstanceID
    GuardBlock,AppendBlock IRBlockID
    AppendInstruction int
    SliceSlot IRSymbolID
    Added int
    DynamicSpread bool `json:"DynamicSpread,omitempty"`
    SourceSliceSlot IRSymbolID `json:"SourceSliceSlot,omitempty"`
    CheckedDirectCallers int
    MapRange bool `json:"MapRange,omitempty"`
    RangeMapSlot IRSymbolID `json:"RangeMapSlot,omitempty"`
    RangeProjected bool `json:"RangeProjected,omitempty"`
    RangeFieldIndex int `json:"RangeFieldIndex,omitempty"`
    RangeInitBlock IRBlockID `json:"RangeInitBlock,omitempty"`
    RangeNextBlock IRBlockID `json:"RangeNextBlock,omitempty"`
    RangeSelectedValue bool `json:"RangeSelectedValue,omitempty"`
}
type typedIRNoGrowthPoint struct{
    block IRBlockID
    index int
    op IRInstr
}
func typedIRNoGrowthValueType(p *IRProgram,f *IRFunction,v IRValueID)types.Type{
    if p==nil||f==nil||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return nil}
    id:=f.Values[v].Type
    if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
    return p.Types[id].Go
}
func typedIRNoGrowthProducer(f *IRFunction,v IRValueID)(typedIRNoGrowthPoint,bool){
    if f==nil||v==0||int(v)>=len(f.Values){return typedIRNoGrowthPoint{},false}
    var row typedIRNoGrowthPoint
    n:=0
    for _,b:=range f.Blocks[1:]{for index,i:=range b.Instrs{
        for _,out:=range i.Results{if out==v{row=typedIRNoGrowthPoint{b.ID,index,i};n++}}
    }}
    return row,n==1
}
func typedIRNoGrowthBuiltin(info *types.Info,call *ast.CallExpr,name string)bool{
    if info==nil||call==nil||call.Ellipsis.IsValid(){return false}
    id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    return ok&&info.Uses[id]==types.Universe.Lookup(name)
}
func typedIRNoGrowthIRBuiltin(p *IRProgram,i IRInstr,name string)bool{
    return i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup(name)
}
func typedIRNoGrowthLiteral(info *types.Info,expr ast.Expr)(int64,bool){
    if info==nil||expr==nil{return 0,false}
    lit,ok:=ast.Unparen(expr).(*ast.BasicLit)
    if !ok||lit.Kind!=token.INT{return 0,false}
    actual:=info.Types[lit].Value
    if actual==nil||actual.Kind()!=constant.Int{return 0,false}
    value,ok:=constant.Int64Val(actual)
    return value,ok&&value>=0
}
func typedIRNoGrowthObject(info *types.Info,expr ast.Expr)*types.Var{
    id,ok:=ast.Unparen(expr).(*ast.Ident)
    if !ok||info==nil{return nil}
    obj,_:=info.Uses[id].(*types.Var)
    return obj
}
func typedIRNoGrowthPlainOp(i IRInstr)bool{
    return i.Callee==0&&i.Instance==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&
        i.DeclaringReceiver==0&&len(i.FieldPath)==0&&len(i.SelectCases)==0&&!i.SelectDefault&&
        !i.Spread&&!i.Ellipsis&&i.BoundMask==0&&len(i.CompositeKeys)==0&&i.Index==0
}
func typedIRNoGrowthDirectLoad(p *IRProgram,f *IRFunction,v IRValueID,source ast.Expr,obj *types.Var,slot IRSymbolID)(typedIRNoGrowthPoint,bool){
    row,ok:=typedIRNoGrowthProducer(f,v)
    i:=row.op
    if !ok||i.Op!=IRLoad||!typedIRNoGrowthPlainOp(i)||i.Symbol!=0||i.Constant!=nil||i.Token!=token.ILLEGAL||
        len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]!=v||len(i.Places)!=1||i.Span!=p.SpanNode(source)||
        !typedIRDefaultGlobalAppendPlace(p,f,i.Places[0],obj,p.SpanNode(source),false)||
        f.Places[i.Places[0]].Symbol!=slot||!types.Identical(typedIRNoGrowthValueType(p,f,v),obj.Type()){
        return row,false
    }
    return row,true
}
func typedIRNoGrowthConst(p *IRProgram,f *IRFunction,v IRValueID,source ast.Expr,expected int64)(typedIRNoGrowthPoint,bool){
    row,ok:=typedIRNoGrowthProducer(f,v);i:=row.op
    if !ok||i.Op!=IRConst||!typedIRNoGrowthPlainOp(i)||i.Symbol!=0||i.Token!=token.ILLEGAL||
        len(i.Inputs)!=0||len(i.Results)!=1||i.Results[0]!=v||len(i.Places)!=0||
        i.Span!=p.SpanNode(source)||i.Constant==nil||i.Constant.Kind()!=constant.Int{return row,false}
    value,ok:=constant.Int64Val(i.Constant)
    return row,ok&&value==expected
}
func typedIRNoGrowthSameFormal(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,sig *types.Signature,info *types.Info)bool{
    if sig==nil||sig.Recv()!=nil||sig.Variadic()||len(f.Params)!=sig.Params().Len()||f.Receiver!=0||
        len(f.Captures)!=0||len(f.CapturedCells)!=0||info==nil||f.Decl==nil||f.Decl.Type==nil||f.Decl.Type.Params==nil{return false}
    sourceFormals:=[]types.Object{}
    for _,field:=range f.Decl.Type.Params.List{
        if field==nil||len(field.Names)==0{return false}
        for _,id:=range field.Names{sourceFormals=append(sourceFormals,info.Defs[id])}
    }
    if len(sourceFormals)!=sig.Params().Len(){return false}
    seen:=map[IRSymbolID]bool{}
    for j,slot:=range f.Params{
        obj:=sig.Params().At(j)
        if obj==nil||obj.Name()==""||obj.Name()=="_"||sourceFormals[j]!=obj||slot==0||int(slot)>=len(p.Symbols)||
            seen[slot]||b.locals[f.Instance][obj]!=slot{return false}
        seen[slot]=true
        row:=p.Symbols[slot]
        if row.ID!=slot||row.Object!=obj||row.Kind!=IRSymbolVar||row.Global||row.External||
            row.Package!=f.Package||row.Type==0||int(row.Type)>=len(p.Types)||
            !types.Identical(p.Types[row.Type].Go,obj.Type()){return false}
    }
    return true
}
func typedIRNoGrowthMake(p *IRProgram,f *IRFunction,v IRValueID,expr ast.Expr,info *types.Info,slice types.Type)(typedIRNoGrowthPoint,bool){
    row,ok:=typedIRNoGrowthProducer(f,v)
    call,yes:=ast.Unparen(expr).(*ast.CallExpr)
    if !ok||!yes||!typedIRNoGrowthBuiltin(info,call,"make")||len(call.Args)!=3||
        !types.Identical(info.TypeOf(call),slice){return row,false}
    length,ok:=typedIRNoGrowthLiteral(info,call.Args[1]);capacity,yes:=typedIRNoGrowthLiteral(info,call.Args[2])
    if !ok||!yes||length>capacity{return row,false}
    i:=row.op
    if i.Op!=IRMake||!typedIRNoGrowthPlainOp(i)||!typedIRNoGrowthIRBuiltin(p,i,"make")||i.Constant!=nil||
        i.Token!=token.ILLEGAL||len(i.Inputs)!=2||len(i.Places)!=0||len(i.Results)!=1||
        i.Results[0]!=v||i.Span!=p.SpanNode(call)||!types.Identical(typedIRNoGrowthValueType(p,f,v),slice){return row,false}
    lp,ok:=typedIRNoGrowthConst(p,f,i.Inputs[0],call.Args[1],length)
    cp,yes:=typedIRNoGrowthConst(p,f,i.Inputs[1],call.Args[2],capacity)
    intType:=types.Typ[types.Int]
    return row,ok&&yes&&lp.block==row.block&&cp.block==row.block&&lp.index<cp.index&&cp.index<row.index&&
        types.Identical(typedIRNoGrowthValueType(p,f,i.Inputs[0]),intType)&&types.Identical(typedIRNoGrowthValueType(p,f,i.Inputs[1]),intType)
}
func typedIRNoGrowthCallerDescriptor(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,i IRInstr,at typedIRNoGrowthPoint,call *ast.CallExpr,info *types.Info,slice types.Type,spread bool,report func(string))bool{
    refuse:=func(reason string)bool{if report!=nil{report(reason)};return false}
    if f==nil||f.Decl==nil||f.Body!=f.Decl.Body||f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||
        len(call.Args)<2||len(i.Inputs)!=len(call.Args){return refuse("caller descriptor guard 1")}
    if spread{
        if len(call.Args)!=2||len(i.Inputs)!=2{return refuse("spread caller requires two exact slice operands")}
        return typedIRNoGrowthActualDescriptor(p,b,f,i.Inputs[0],call.Args[0],at,info,slice,true,report)&&
            typedIRNoGrowthActualDescriptor(p,b,f,i.Inputs[1],call.Args[1],at,info,slice,true,report)
    }
    // The other actual operands are pure checked scalar constants. No
    // unknown call may change an incoming descriptor while being formed.
    for j,arg:=range call.Args[1:]{
        value,ok:=typedIRNoGrowthLiteral(info,arg)
        row,yes:=typedIRNoGrowthConst(p,f,i.Inputs[j+1],arg,value)
        if !ok||!yes||row.block!=at.block||row.index>=at.index||!types.Identical(typedIRNoGrowthValueType(p,f,i.Inputs[j+1]),types.Typ[types.Uint8]){return refuse("caller descriptor guard 2")}
    }
    return typedIRNoGrowthActualDescriptor(p,b,f,i.Inputs[0],call.Args[0],at,info,slice,false,report)
}
func typedIRNoGrowthActualDescriptor(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,base IRValueID,source ast.Expr,at typedIRNoGrowthPoint,info *types.Info,slice types.Type,allowView bool,report func(string))bool{
    refuse:=func(reason string)bool{if report!=nil{report(reason)};return false}
    expr:=ast.Unparen(source)
    if view,ok:=expr.(*ast.SliceExpr);ok{
        return allowView&&typedIRNoGrowthExactView(p,b,f,base,view,at,info,slice,report)
    }
    if id,ok:=expr.(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("nil"){
        row,ok:=typedIRNoGrowthProducer(f,base)
        op:=row.op
        return ok&&row.block==at.block&&row.index<at.index&&op.Op==IRZero&&typedIRNoGrowthPlainOp(op)&&
            op.Symbol==0&&op.Constant==nil&&op.Token==token.ILLEGAL&&len(op.Inputs)==0&&len(op.Places)==0&&
            len(op.Results)==1&&op.Results[0]==base&&op.Span==p.SpanNode(id)&&types.Identical(typedIRNoGrowthValueType(p,f,base),slice)
    }
    if _,ok:=expr.(*ast.CallExpr);ok{
        row,ok:=typedIRNoGrowthMake(p,f,base,expr,info,slice)
        return ok&&row.block==at.block&&row.index<at.index
    }
    // Exact ordinary caller local with one top-level explicit make
    // initializer, no later header store/address/capture. Backing
    // element stores or slice views do not alias the local header.
    obj:=typedIRNoGrowthObject(info,expr)
    if obj==nil||!types.Identical(obj.Type(),slice){return refuse("caller descriptor guard 3")}
    slot:=b.locals[f.Instance][obj]
    if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=obj{return refuse("caller descriptor guard 4")}
    inLocal:=false
    for _,id:=range f.Locals{if id==slot{inLocal=true}}
    if !inLocal{return refuse("caller descriptor guard 5")}
    for _,id:=range append(append([]IRSymbolID(nil),f.Captures...),f.CapturedCells...){if id==slot{return refuse("caller descriptor guard 6")}}
    // No foreign actual frame may own, capture, or reference this header slot.
    // The backing bytes can be aliased independently; the header cannot.
    for _,other:=range p.Functions{
        if other==nil{return refuse("caller descriptor guard 7")}
        if other==f{continue}
        if other.Receiver==slot{return refuse("caller descriptor guard 8")}
        for _,ids:=range [][]IRSymbolID{other.Params,other.Locals,other.Results,other.Captures,other.CapturedCells}{
            for _,id:=range ids{if id==slot{return refuse("caller descriptor guard 9")}}
        }
        for _,place:=range other.Places{if place.Symbol==slot{return refuse("caller descriptor guard 10")}}
        for _,block:=range other.Blocks[1:]{for _,op:=range block.Instrs{if op.Symbol==slot{return refuse("caller descriptor guard 11")}}}
    }
    var initializer ast.Expr
    var assignment *ast.AssignStmt
    n:=0
    for _,stmt:=range f.Decl.Body.List{
        assign,ok:=stmt.(*ast.AssignStmt)
        if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1{continue}
        id,ok:=assign.Lhs[0].(*ast.Ident)
        if ok&&info.Defs[id]==obj{initializer=assign.Rhs[0];assignment=assign;n++}
    }
    if n!=1{return refuse("caller descriptor guard 12")}
    load,ok:=typedIRNoGrowthDirectLoad(p,f,base,expr,obj,slot)
    if !ok||load.block!=at.block||load.index>=at.index{return refuse("caller descriptor guard 13")}
    makeStores,declares:=0,0
    var makeStore,declared typedIRStaticCallablePosition
    for _,block:=range f.Blocks[1:]{for index,op:=range block.Instrs{
        if op.Symbol==slot{
            if op.Op!=IRDeclare||!typedIRNoGrowthPlainOp(op)||op.Token!=token.ILLEGAL||op.Constant!=nil||
                len(op.Inputs)!=0||len(op.Places)!=0||len(op.Results)!=0||
                op.Type!=p.Symbols[slot].Type||op.Span!=p.SpanNode(assignment){return refuse("caller descriptor guard 14")}
            declares++;declared=typedIRStaticCallablePosition{block.ID,index}
        }
        for _,place:=range op.Places{
            if place==0||int(place)>=len(f.Places){return refuse("caller descriptor guard 15")}
            pl:=f.Places[place]
            if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot{continue}
            if !typedIRNoGrowthPlainOp(op)||op.Symbol!=0||op.Token!=token.ILLEGAL||op.Constant!=nil||len(op.Places)!=1{return refuse("caller descriptor guard 16")}
            if op.Op==IRLoad{
                if len(op.Inputs)!=0||len(op.Results)!=1||!types.Identical(typedIRNoGrowthValueType(p,f,op.Results[0]),slice){return refuse("caller descriptor guard 17")}
                continue
            }
            if op.Op!=IRStore||len(op.Inputs)!=1||len(op.Results)!=0||op.Span!=p.SpanNode(assignment){return refuse("caller descriptor guard 18")}
            if !typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{block.ID,index},typedIRStaticCallablePosition{load.block,load.index}){return refuse("caller descriptor guard 19")}
            row,ok:=typedIRNoGrowthMake(p,f,op.Inputs[0],initializer,info,slice)
            if !ok||row.block!=block.ID||row.index>=index{return refuse("caller descriptor guard 20")}
            makeStores++;makeStore=typedIRStaticCallablePosition{block.ID,index}
        }
    }}
    // Actual ordinary short declaration lowers the sampled RHS, then
    // IRDeclare and exactly one IRStore. No zero store or extra header
    // store is needed or admitted for this narrow source shape.
    return declares==1&&makeStores==1&&typedIRStaticCallableDominates(f,declared,makeStore)
}
// A header is known only after the corresponding descriptor producer
// has separately passed the actual source/IR make/nil/local proof. This
// helper reads those exact checked literal dimensions for a view bound;
// it never infers capacity from observed Rust output.
func typedIRNoGrowthSourceHeader(f *IRFunction,source ast.Expr,info *types.Info)(int64,int64,bool){
    expr:=ast.Unparen(source)
    if id,ok:=expr.(*ast.Ident);ok&&info.Uses[id]==types.Universe.Lookup("nil"){return 0,0,true}
    if obj:=typedIRNoGrowthObject(info,expr);obj!=nil{
        var initializer ast.Expr
        count:=0
        for _,stmt:=range f.Decl.Body.List{
            assign,ok:=stmt.(*ast.AssignStmt)
            if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1{continue}
            id,ok:=assign.Lhs[0].(*ast.Ident)
            if ok&&info.Defs[id]==obj{initializer=assign.Rhs[0];count++}
        }
        if count!=1{return 0,0,false}
        expr=ast.Unparen(initializer)
    }
    call,ok:=expr.(*ast.CallExpr)
    if !ok||!typedIRNoGrowthBuiltin(info,call,"make")||len(call.Args)!=3{return 0,0,false}
    length,ok:=typedIRNoGrowthLiteral(info,call.Args[1]);capacity,yes:=typedIRNoGrowthLiteral(info,call.Args[2])
    return length,capacity,ok&&yes&&length<=capacity
}
func typedIRNoGrowthExactView(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,value IRValueID,view *ast.SliceExpr,at typedIRNoGrowthPoint,info *types.Info,slice types.Type,report func(string))bool{
    refuse:=func(reason string)bool{if report!=nil{report(reason)};return false}
    row,ok:=typedIRNoGrowthProducer(f,value)
    i:=row.op
    plain:=i;plain.BoundMask=0
    if !ok||i.Op!=IRSliceView||!typedIRNoGrowthPlainOp(plain)||i.Symbol!=0||i.Token!=token.ILLEGAL||i.Constant!=nil||
        len(i.Places)!=0||len(i.Inputs)<1||len(i.Results)!=1||i.Results[0]!=value||i.Span!=p.SpanNode(view)||
        row.block!=at.block||row.index>=at.index||!types.Identical(info.TypeOf(view),slice)||
        i.Type==0||int(i.Type)>=len(p.Types)||!types.Identical(p.Types[i.Type].Go,slice)||
        !types.Identical(typedIRNoGrowthValueType(p,f,value),slice){return refuse("spread caller actual exact slice view producer")}
    // Only a single view of an already proved nil/explicit make or
    // stable local make header. No recursively unknown header/alias.
    if !typedIRNoGrowthActualDescriptor(p,b,f,i.Inputs[0],view.X,row,info,slice,false,report){return refuse("spread caller view base header")}
    length,capacity,ok:=typedIRNoGrowthSourceHeader(f,view.X,info)
    if !ok{return refuse("spread caller source view base dimensions")}
    sample,ok:=typedIRNoGrowthProducer(f,i.Inputs[0])
    if !ok||sample.block!=row.block||sample.index>=row.index{return refuse("spread caller actual view base sample")}
    values:=[3]int64{0,length,capacity}
    mask:=uint8(0);next:=1;previous:=sample.index
    for j,bound:=range []ast.Expr{view.Low,view.High,view.Max}{
        if bound==nil{continue}
        if next>=len(i.Inputs){return refuse("spread caller actual view bounds arity")}
        number,ok:=typedIRNoGrowthLiteral(info,bound)
        operand,yes:=typedIRNoGrowthConst(p,f,i.Inputs[next],bound,number)
        actual:=typedIRNoGrowthValueType(p,f,i.Inputs[next]);sourceType:=info.TypeOf(bound)
        if !ok||!yes||sourceType==nil||actual==nil||
            !types.Identical(types.Default(sourceType),types.Typ[types.Int])||
            (!types.Identical(actual,sourceType)&&!types.Identical(actual,types.Default(sourceType)))||
            operand.block!=row.block||operand.index<=previous||operand.index>=row.index{
            return refuse("spread caller exact literal view bound")
        }
        values[j]=number;mask|=1<<uint(j);next++;previous=operand.index
    }
    if next!=len(i.Inputs)||i.BoundMask!=mask||view.Slice3!=(mask&4!=0)||
        view.Slice3&&mask&2==0||values[0]>values[1]||values[1]>values[2]||values[2]>capacity{
        return refuse("spread caller exact valid source view header bounds")
    }
    return true
}

type typedIRNoGrowthSourceCall struct{
    caller *IRFunction
    call *ast.CallExpr
    info *types.Info
}
// Independently inventory actual checked source calls and every use of
// the selected private declaration. This bounded ordinary closed-call
// proof refuses an unlowered/ambiguous owner, a function value, or any
// other unsupported source use, rather than treating its missing IR as
// evidence of absence.
func typedIRNoGrowthSourceCalls(p *IRProgram,b *typedIRInstanceBindings,target *IRFunction,report func(string))(map[IRSpan]typedIRNoGrowthSourceCall,bool){
    refuse:=func(reason string)(map[IRSpan]typedIRNoGrowthSourceCall,bool){if report!=nil{report(reason)};return nil,false}
    inst:=b.Graph.Instance(target.Instance)
    if inst==nil||inst.Origin==nil||inst.Package==nil||inst.Package.Info==nil||inst.Signature==nil{return refuse("source caller census missing checked target origin")}
    info:=inst.Package.Info
    sites:=map[IRSpan]typedIRNoGrowthSourceCall{}
    refs:=map[*ast.Ident]bool{}
    direct:=map[*ast.Ident]bool{}
    for fileID,file:=range p.Files{
        if fileID==0||file.Package!=target.Package{continue}
        if file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=IRFileID(fileID){return refuse("source caller census different exact checked physical file")}
        valid:=true
        ast.Inspect(file.AST,func(node ast.Node)bool{
            if !valid{return false}
            if id,ok:=node.(*ast.Ident);ok&&info.Uses[id]==inst.Origin{
                if refs[id]{valid=false;return false}
                refs[id]=true
            }
            call,ok:=node.(*ast.CallExpr)
            if !ok{return true}
            id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
            if !ok||info.Uses[id]!=inst.Origin{return true}
            span:=p.SpanNode(call)
            if call.Ellipsis.IsValid()||direct[id]||span.File!=IRFileID(fileID)||span.End<=span.Start{
                valid=false;return false
            }
            if _,exists:=sites[span];exists{valid=false;return false}
            var ownerFrame *IRFunction
            var ownerInfo *types.Info
            for _,candidate:=range p.Functions{
                if candidate==nil{valid=false;return false}
                if candidate.Package!=target.Package{continue}
                source,owner:=typedIRMethodSiteSourceOwner(b,candidate,call)
                if source==nil||owner==nil{continue}
                ref,ok:=b.Graph.Resolve(candidate.Instance,call.Fun)
                if ownerFrame!=nil||source.Info!=info||candidate.Decl==nil||candidate.Body!=candidate.Decl.Body||
                    candidate.InitOwner||candidate.Closure!=0||candidate.ManualAdapter!=0||
                    !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=inst.Origin||ref.Instance!=target.Instance||
                    ref.ReceiverMode!=typedIRNoReceiver||ref.Indirect||ref.DynamicInterface||ref.Signature==nil||
                    !types.Identical(ref.Signature,inst.Signature){
                    valid=false;return false
                }
                ownerFrame,ownerInfo=candidate,source.Info
            }
            if ownerFrame==nil||ownerInfo==nil{valid=false;return false}
            direct[id]=true
            sites[span]=typedIRNoGrowthSourceCall{ownerFrame,call,ownerInfo}
            return true
        })
        if !valid{return refuse("source caller census unlowered, ambiguous or unsupported caller")}
    }
    if len(sites)==0||len(refs)!=len(direct)||len(sites)!=len(direct){return refuse("source caller census non-call target reference")}
    for id:=range refs{if !direct[id]{return refuse("source caller census non-direct target use")}}
    return sites,true
}
func typedIRNoGrowthCheckedCallers(p *IRProgram,b *typedIRInstanceBindings,target *IRFunction,slice types.Type,spread bool,report func(string))(int,bool){
    refuse:=func(reason string)(int,bool){if report!=nil{report(reason)};return 0,false}
    sites,ok:=typedIRNoGrowthSourceCalls(p,b,target,report)
    if !ok{return refuse("closed callers independently checked source census")}
    matched:=map[IRSpan]bool{}
    verified:=map[*IRFunction]bool{}
    inst:=b.Graph.Instance(target.Instance)
    if inst==nil||inst.Signature==nil{return refuse("closed callers missing exact target signature")}
    for _,f:=range p.Functions{
        if f==nil{return refuse("closed callers guard 1")}
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            if i.Symbol!=target.Symbol&&i.Instance!=target.Instance{continue}
            if i.Op!=IRCall||i.Symbol!=target.Symbol||i.Instance!=target.Instance||i.Callee!=0||i.Closure!=0||
                i.Receiver!=IRReceiverNone||i.Ellipsis||i.Spread||len(i.Places)!=0||len(i.Inputs)!=len(target.Params)||
                i.Span.File==0||int(i.Span.File)>=len(p.Files){return refuse("closed callers guard 2")}
            file:=p.Files[i.Span.File]
            if file.Package!=f.Package||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=i.Span.File{return refuse("closed callers guard 3")}
            site,ok:=sites[i.Span]
            if !ok||matched[i.Span]||site.caller!=f||site.call==nil||site.info==nil{return refuse("closed callers duplicate/unmatched actual source site")}
            if !verified[f]{
                if verifyTypedIRFunction(p,f)!=nil{return refuse("closed callers actual function IR verification")}
                verified[f]=true
            }
            // Rejoin the same per-site actual graph resolution and the
            // previously established descriptor/operand proof.
            source,owner:=typedIRMethodSiteSourceOwner(b,f,site.call)
            if source==nil||source.Info!=site.info||owner==nil{return refuse("closed callers actual source owner")}
            ref,ok:=b.Graph.Resolve(f.Instance,site.call.Fun)
            if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=inst.Origin||ref.Instance!=target.Instance||
                ref.ReceiverMode!=typedIRNoReceiver||ref.Indirect||ref.DynamicInterface||ref.Signature==nil||
                !types.Identical(ref.Signature,inst.Signature)||i.Type==0||int(i.Type)>=len(p.Types)||!types.Identical(p.Types[i.Type].Go,inst.Signature){return refuse("closed callers guard 6")}
            if !typedIRNoGrowthCallerDescriptor(p,b,f,i,typedIRNoGrowthPoint{block.ID,index,i},site.call,site.info,slice,spread,report){return refuse("closed callers guard 7")}
            matched[i.Span]=true
        }}
    }
    if len(matched)!=len(sites){return refuse("closed callers source call missing actual IR site")}
    return len(matched),true
}

func (e irRustEmitter) checkedOrdinaryNoGrowthAppend(i IRInstr)*typedIRCheckedNoGrowthAppendProof{
    if proof:=e.checkedOrdinaryNoGrowthAppendDiagnostic(i,nil);proof!=nil{return proof}
    if proof:=e.checkedOrdinaryMapRangeNoGrowthAppend(i);proof!=nil{return proof}
    if proof:=e.checkedOrdinaryMinBoundMergeAppend(i);proof!=nil{return proof}
    if proof:=e.checkedOrdinarySampledSliceAppend(i);proof!=nil{
        return &typedIRCheckedNoGrowthAppendProof{Status:"checked_actual_sampled_slice_no_growth_no_allocator_authority",
            Frame:e.fn.Instance,AppendBlock:e.block,AppendInstruction:e.instructionIndex,
            SliceSlot:proof.base.slot,Added:int(proof.count),DynamicSpread:i.Spread}
    }
    return nil
}
func (e irRustEmitter) checkedOrdinaryNoGrowthAppendDiagnostic(i IRInstr,report func(string))*typedIRCheckedNoGrowthAppendProof{
    refuse:=func(reason string)*typedIRCheckedNoGrowthAppendProof{if report!=nil{report(reason)};return nil}
    p,f:=e.p,e.fn
    spread:=i.Spread
    plainAppend:=i;plainAppend.Spread=false
    if p==nil||f==nil||p.Compiler==nil||p.IntBits!=64||p.Entry==0||len(p.TestRoots)!=0||
        p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||
        e.sharedPointers!=nil||e.interfaces==nil||e.interfaces.familyBindings==nil||
        f.InitOwner||f.Closure!=0||f.ManualAdapter!=0||f.Decl==nil||f.Body!=f.Decl.Body||
        e.block==0||int(e.block)>=len(f.Blocks)||e.instructionIndex<0||
        e.instructionIndex>=len(f.Blocks[e.block].Instrs)||!reflect.DeepEqual(f.Blocks[e.block].Instrs[e.instructionIndex],i)||
        i.Op!=IRAppend||!typedIRNoGrowthPlainOp(plainAppend)||!typedIRNoGrowthIRBuiltin(p,i,"append")||
        i.Token!=token.ILLEGAL||i.Constant!=nil||len(i.Places)!=0||len(i.Inputs)<2||len(i.Results)!=1{return refuse("selected append guard 1")}
    b:=e.interfaces.familyBindings
    if b.Program!=p||b.Graph==nil||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return refuse("selected append guard 2")}
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.Origin==nil||inst.Origin.Exported()||inst.Decl!=f.Decl||inst.Package==nil||
        inst.Package!=p.SourcePackage(f.Package)||inst.Package.Type==nil||inst.Package.Type.Name()!="main"||inst.Package.Info==nil{return refuse("selected append guard 3")}
    sig,ok:=inst.Origin.Type().(*types.Signature)
    if !ok||sig==nil||inst.Signature==nil||!types.Identical(sig,inst.Signature)||typedIRParamLen(sig.TypeParams())!=0||
        typedIRParamLen(sig.RecvTypeParams())!=0||sig.Results().Len()!=1||sig.Results().At(0).Name()!=""||
        sig.Params().Len()!=len(i.Inputs)||!typedIRNoGrowthSameFormal(p,b,f,sig,inst.Package.Info){return refuse("selected append guard 4")}
    slice:=types.NewSlice(types.Typ[types.Uint8])
    if !types.Identical(sig.Params().At(0).Type(),slice)||!types.Identical(sig.Results().At(0).Type(),slice)||
        i.Type==0||int(i.Type)>=len(p.Types)||!types.Identical(p.Types[i.Type].Go,slice)||
        !types.Identical(typedIRNoGrowthValueType(p,f,i.Results[0]),slice){return refuse("selected append guard 5")}
    if spread{
        if sig.Params().Len()!=2||len(i.Inputs)!=2||!types.Identical(sig.Params().At(1).Type(),slice){return refuse("selected spread exactly two actual slice formals")}
    }else{
        for j:=1;j<sig.Params().Len();j++{if !types.Identical(sig.Params().At(j).Type(),types.Typ[types.Uint8]){return refuse("selected append guard 6")}}
    }
    info:=inst.Package.Info
    if len(f.Decl.Body.List)!=2{return refuse("selected append guard 7")}
    conditional,ok:=f.Decl.Body.List[0].(*ast.IfStmt)
    fallback,yes:=f.Decl.Body.List[1].(*ast.ReturnStmt)
    if !ok||!yes||conditional.Init!=nil||conditional.Else!=nil||len(conditional.Body.List)!=1||
        len(fallback.Results)!=1||typedIRNoGrowthObject(info,fallback.Results[0])!=sig.Params().At(0){return refuse("selected append guard 8")}
    success,ok:=conditional.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(success.Results)!=1{return refuse("selected append guard 9")}
    appendCall,ok:=ast.Unparen(success.Results[0]).(*ast.CallExpr)
    if !ok||appendCall.Ellipsis.IsValid()!=spread||p.SpanNode(appendCall)!=i.Span||
        len(appendCall.Args)!=len(i.Inputs)||typedIRNoGrowthObject(info,appendCall.Args[0])!=sig.Params().At(0){return refuse("selected append guard 10")}
    appendID,ok:=ast.Unparen(appendCall.Fun).(*ast.Ident)
    if !ok||info.Uses[appendID]!=types.Universe.Lookup("append"){return refuse("selected actual canonical append source builtin")}
    for j:=1;j<len(appendCall.Args);j++{
        if typedIRNoGrowthObject(info,appendCall.Args[j])!=sig.Params().At(j){return refuse("selected append guard 11")}
    }
    ge,ok:=ast.Unparen(conditional.Cond).(*ast.BinaryExpr)
    if !ok||ge.Op!=token.GEQ{return refuse("selected append guard 12")}
    sub,ok:=ast.Unparen(ge.X).(*ast.BinaryExpr)
    if !ok||sub.Op!=token.SUB{return refuse("selected append guard 13")}
    capCall,ok:=ast.Unparen(sub.X).(*ast.CallExpr)
    lenCall,yes:=ast.Unparen(sub.Y).(*ast.CallExpr)
    if !ok||!yes||!typedIRNoGrowthBuiltin(info,capCall,"cap")||!typedIRNoGrowthBuiltin(info,lenCall,"len")||
        len(capCall.Args)!=1||len(lenCall.Args)!=1||typedIRNoGrowthObject(info,capCall.Args[0])!=sig.Params().At(0)||
        typedIRNoGrowthObject(info,lenCall.Args[0])!=sig.Params().At(0){return refuse("selected append guard 14")}
    count:=int64(0)
    var spreadLen *ast.CallExpr
    // cap and len are nonnegative Go ints, len <= cap. Subtraction
    // does not overflow, unlike a len+N guard with unchecked addition.
    if spread{
        spreadLen,ok=ast.Unparen(ge.Y).(*ast.CallExpr)
        if !ok||!typedIRNoGrowthBuiltin(info,spreadLen,"len")||len(spreadLen.Args)!=1||
            typedIRNoGrowthObject(info,spreadLen.Args[0])!=sig.Params().At(1){
            return refuse("selected spread guard length of exact second formal")
        }
    }else{
        count,ok=typedIRNoGrowthLiteral(info,ge.Y)
        if !ok||count<=0||count!=int64(len(i.Inputs)-1){return refuse("selected append guard 15")}
    }

    if e:=verifyTypedIRFunction(p,f);e!=nil{return refuse("selected append guard 16")}
    // Exact lowered control flow for the checked if-return; the true
    // edge has one unique predecessor, append/return, and no other
    // effects or header writes. The false edge returns the same
    // source formal unchanged by way of at most the actual empty jump.
    if len(f.Blocks)!=5||f.Entry==0||int(f.Entry)>=len(f.Blocks){return refuse("selected append guard 17")}
    guard:=f.Blocks[f.Entry]
    if guard.Term.Kind!=IRBranch||guard.Term.Span!=p.SpanNode(conditional)||len(guard.Term.Inputs)!=1||
        len(guard.Term.Targets)!=2||guard.Term.Targets[0]!=e.block||guard.Term.Targets[1]==e.block{return refuse("selected append guard 18")}
    falseID:=guard.Term.Targets[1]
    if falseID==0||int(falseID)>=len(f.Blocks)||falseID==f.Entry||e.block==f.Entry{return refuse("selected append guard 19")}
    pass:=f.Blocks[e.block]
    otherwise:=f.Blocks[falseID]
    if pass.Term.Kind!=IRReturn||pass.Term.Span!=p.SpanNode(success)||pass.Term.UseResultSlots||
        len(pass.Term.Inputs)!=1||pass.Term.Inputs[0]!=i.Results[0]||len(pass.Term.Targets)!=0||
        len(otherwise.Instrs)!=0||otherwise.Term.Kind!=IRJump||otherwise.Term.Span!=p.SpanNode(conditional)||len(otherwise.Term.Inputs)!=0||
        len(otherwise.Term.Targets)!=1{return refuse("selected append guard 20")}
    doneID:=otherwise.Term.Targets[0]
    if doneID==0||int(doneID)>=len(f.Blocks)||doneID==falseID||doneID==f.Entry||doneID==e.block{return refuse("selected append guard 21")}
    done:=f.Blocks[doneID]
    if done.Term.Kind!=IRReturn||done.Term.Span!=p.SpanNode(fallback)||done.Term.UseResultSlots||
        len(done.Term.Inputs)!=1||len(done.Term.Targets)!=0{return refuse("selected append guard 22")}
    seen:=map[typedIRStaticCallablePosition]bool{}
    use:=func(row typedIRNoGrowthPoint,ok bool,block IRBlockID,before int)bool{
        pos:=typedIRStaticCallablePosition{row.block,row.index}
        if !ok||row.block!=block||row.index<0||row.index>=before||seen[pos]{return false}
        seen[pos]=true
        return true
    }
    comparison,ok:=typedIRNoGrowthProducer(f,guard.Term.Inputs[0])
    c:=comparison.op
    if !use(comparison,ok,f.Entry,len(guard.Instrs))||c.Op!=IRBinary||!typedIRNoGrowthPlainOp(c)||
        c.Symbol!=0||c.Token!=token.GEQ||c.Constant!=nil||c.Span!=p.SpanNode(ge)||len(c.Inputs)!=2||
        len(c.Results)!=1||len(c.Places)!=0||c.Type==0||int(c.Type)>=len(p.Types){return refuse("selected append guard 23")}
    // Go comparisons can have the checked canonical untyped bool type.
    // Preserve the actual source type and accept only its exact
    // normalized boolean value, never a named or arbitrary type.
    sourceBool:=info.TypeOf(ge)
    actualBool:=typedIRNoGrowthValueType(p,f,c.Results[0])
    if sourceBool==nil||actualBool==nil||
        (!types.Identical(sourceBool,types.Typ[types.Bool])&&!types.Identical(sourceBool,types.Typ[types.UntypedBool]))||
        (!types.Identical(actualBool,sourceBool)&&!types.Identical(actualBool,types.Default(sourceBool)))||
        !types.Identical(types.Default(actualBool),types.Typ[types.Bool])||
        !types.Identical(p.Types[c.Type].Go,actualBool){return refuse("selected append guard 23 actual canonical comparison type")}
    difference,ok:=typedIRNoGrowthProducer(f,c.Inputs[0])
    d:=difference.op
    if !use(difference,ok,f.Entry,comparison.index)||d.Op!=IRBinary||!typedIRNoGrowthPlainOp(d)||
        d.Symbol!=0||d.Token!=token.SUB||d.Constant!=nil||d.Span!=p.SpanNode(sub)||len(d.Inputs)!=2||
        len(d.Results)!=1||len(d.Places)!=0||!types.Identical(typedIRNoGrowthValueType(p,f,d.Results[0]),types.Typ[types.Int]){return refuse("selected append guard 24")}
    if spread{
        bound,ok:=typedIRNoGrowthProducer(f,c.Inputs[1]);op:=bound.op
        if !use(bound,ok,f.Entry,comparison.index)||bound.index<=difference.index||op.Op!=IRLen||
            !typedIRNoGrowthPlainOp(op)||!typedIRNoGrowthIRBuiltin(p,op,"len")||op.Constant!=nil||
            op.Token!=token.ILLEGAL||len(op.Inputs)!=1||len(op.Results)!=1||len(op.Places)!=0||
            op.Span!=p.SpanNode(spreadLen)||!types.Identical(typedIRNoGrowthValueType(p,f,op.Results[0]),types.Typ[types.Int]){
            return refuse("selected spread actual right dynamic length producer")
        }
        load,ok:=typedIRNoGrowthDirectLoad(p,f,op.Inputs[0],spreadLen.Args[0],sig.Params().At(1),f.Params[1])
        if !use(load,ok,f.Entry,bound.index)||load.index<=difference.index{return refuse("selected spread actual stable exact source header load")}
    }else{
        bound,ok:=typedIRNoGrowthConst(p,f,c.Inputs[1],ge.Y,count)
        if !use(bound,ok,f.Entry,comparison.index)||!types.Identical(typedIRNoGrowthValueType(p,f,c.Inputs[1]),types.Typ[types.Int]){return refuse("selected append guard 25")}
    }
    for j,call:=range []*ast.CallExpr{capCall,lenCall}{
        row,ok:=typedIRNoGrowthProducer(f,d.Inputs[j]);op:=row.op
        wantOp,wantName:=IRCap,"cap"
        if j==1{wantOp,wantName=IRLen,"len"}
        if !use(row,ok,f.Entry,difference.index)||op.Op!=wantOp||!typedIRNoGrowthPlainOp(op)||
            !typedIRNoGrowthIRBuiltin(p,op,wantName)||op.Constant!=nil||op.Token!=token.ILLEGAL||
            len(op.Inputs)!=1||len(op.Results)!=1||len(op.Places)!=0||op.Span!=p.SpanNode(call)||
            !types.Identical(typedIRNoGrowthValueType(p,f,op.Results[0]),types.Typ[types.Int]){return refuse("selected append guard 26")}
        load,ok:=typedIRNoGrowthDirectLoad(p,f,op.Inputs[0],call.Args[0],sig.Params().At(0),f.Params[0])
        if !use(load,ok,f.Entry,row.index){return refuse("selected append guard 27")}
    }
    appendPosition:=typedIRStaticCallablePosition{e.block,e.instructionIndex}
    if seen[appendPosition]||!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{comparison.block,comparison.index},appendPosition){return refuse("selected append guard 28")}
    seen[appendPosition]=true
    previous:=-1
    for j,arg:=range appendCall.Args{
        row,ok:=typedIRNoGrowthDirectLoad(p,f,i.Inputs[j],arg,sig.Params().At(j),f.Params[j])
        if !use(row,ok,e.block,e.instructionIndex)||row.index<=previous{return refuse("selected append guard 29")}
        previous=row.index
    }
    fallbackLoad,ok:=typedIRNoGrowthDirectLoad(p,f,done.Term.Inputs[0],fallback.Results[0],sig.Params().At(0),f.Params[0])
    if !use(fallbackLoad,ok,doneID,len(done.Instrs)){return refuse("selected append guard 30")}
    // No unseen IR instructions can hide a changed header, aliases,
    // opaque calls, extra writes or an alternative source evaluation.
    total:=0
    for _,bb:=range f.Blocks[1:]{total+=len(bb.Instrs)}
    if len(seen)!=total{return refuse("selected append guard 31")}
    callers,ok:=typedIRNoGrowthCheckedCallers(p,b,f,slice,spread,report)
    if !ok{return refuse("selected append guard 32")}
    sourceSlot:=IRSymbolID(0)
    if spread{sourceSlot=f.Params[1]}
    return &typedIRCheckedNoGrowthAppendProof{Status:"checked_actual_ordinary_no_growth_append_no_allocator_authority",Frame:f.Instance,
        GuardBlock:f.Entry,AppendBlock:e.block,AppendInstruction:e.instructionIndex,SliceSlot:f.Params[0],Added:int(count),
        DynamicSpread:spread,SourceSliceSlot:sourceSlot,CheckedDirectCallers:callers}
}
