package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "go/token"
    "reflect"
    "sort"
    "strings"
)

// A bounded nominal closure of actual direct recursive function signatures.
// The existing Func runtime owns callable storage and invocation.
type typedIRRecursiveCallableMember struct {
    id, signature IRTypeID
    named *types.Named
}
type typedIRRecursiveCallablePlan struct {
    program *IRProgram
    bindings *typedIRInstanceBindings
    members map[IRTypeID]typedIRRecursiveCallableMember
    related map[IRTypeID]bool
}

func typedIRRecursiveCallableType(p *IRProgram,id IRTypeID) types.Type{
    if p==nil||id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
    return p.Types[id].Go
}
func typedIRRecursiveCallableLeaf(t types.Type)bool{
    if t==nil{return false}
    x,ok:=types.Unalias(t).Underlying().(*types.Basic);if !ok{return false}
    switch x.Kind(){case types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr,types.Float32,types.Float64:return true}
    return false
}
func typedIRRecursiveCallableSource(p *IRProgram,n *types.Named)bool{
    if n==nil||n.Obj()==nil||n.Obj().Pkg()==nil{return false}
    owner:=n.Obj().Pkg();count:=0
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type!=owner||pkg.Source.Info==nil{continue}
        for _,id:=range pkg.Files{
            if id==0||int(id)>=len(p.Files){return false}
            row:=p.Files[id];if row.ID!=id||row.Package!=pkg.ID||row.AST==nil{return false}
            ast.Inspect(row.AST,func(node ast.Node)bool{
                if spec,ok:=node.(*ast.TypeSpec);ok&&spec.Name!=nil&&pkg.Source.Info.Defs[spec.Name]==n.Obj(){count++}
                return true
            })
        }
    }
    return count==1
}
func typedIRRecursiveCallableCandidates(p *IRProgram)(map[IRTypeID]typedIRRecursiveCallableMember,map[IRTypeID][]IRTypeID,error){
    members:=map[IRTypeID]typedIRRecursiveCallableMember{}
    edges:=map[IRTypeID][]IRTypeID{}
    if p==nil{return members,edges,nil}
    if len(p.Types)==0{return members,edges,nil}
rows:
    for j,row:=range p.Types[1:]{
        if row.Kind!=IRTypeNamed||row.Go==nil{continue}
        n,ok:=types.Unalias(row.Go).(*types.Named);if !ok{continue}
        sig,ok:=n.Underlying().(*types.Signature);if !ok{continue}
        if row.ID!=IRTypeID(j+1)||row.Underlying==0||int(row.Underlying)>=len(p.Types){continue}
        u:=p.Types[row.Underlying]
        if u.ID!=row.Underlying||u.Kind!=IRTypeSignature||u.Go==nil||!types.Identical(sig,u.Go)||u.Receiver!=0||
            len(u.Params)!=sig.Params().Len()||len(u.Results)!=sig.Results().Len()||u.Variadic!=sig.Variadic(){continue}
        var direct []IRTypeID
        for k,group:=range [][]IRTypeID{u.Params,u.Results}{
            tuple:=sig.Params();if k==1{tuple=sig.Results()}
            for i,id:=range group{
                actual:=typedIRRecursiveCallableType(p,id)
                if actual==nil||!types.Identical(actual,tuple.At(i).Type()){continue rows}
                if p.Types[id].Kind==IRTypeNamed{direct=append(direct,id)}
            }
        }
        members[row.ID]=typedIRRecursiveCallableMember{row.ID,u.ID,n};edges[row.ID]=direct
    }
    return members,edges,nil
}
func typedIRRecursiveCallableMembers(p *IRProgram)(map[IRTypeID]typedIRRecursiveCallableMember,error){
    candidates,edges,err:=typedIRRecursiveCallableCandidates(p);if err!=nil{return nil,err}
    // Only closed direct named-signature cycles; bounded by actual known
    // type rows, with deterministic finite searches. Nonrecursive names
    // remain the existing structural callable representation.
    out:=map[IRTypeID]typedIRRecursiveCallableMember{}
    for start,row:=range candidates{
        seen:=map[IRTypeID]bool{}
        queue:=append([]IRTypeID(nil),edges[start]...)
        for len(queue)!=0{
            at:=queue[0];queue=queue[1:]
            if at==start{out[start]=row;break}
            if seen[at]{continue};seen[at]=true
            if _,ok:=candidates[at];ok{queue=append(queue,edges[at]...)}
        }
    }
    return out,nil
}
func(r *typedIRRecursiveCallablePlan)relatedGo(t types.Type,seen map[types.Type]bool)bool{
    if t==nil{return false};t=types.Unalias(t);if seen[t]{return false};seen[t]=true
    for _,m:=range r.members{if types.Identical(t,m.named){return true}}
    has:=func(x types.Type)bool{return r.relatedGo(x,seen)}
    switch v:=t.Underlying().(type){
    case *types.Array:return has(v.Elem())
    case *types.Slice:return has(v.Elem())
    case *types.Pointer:return has(v.Elem())
    case *types.Map:return has(v.Key())||has(v.Elem())
    case *types.Chan:return has(v.Elem())
    case *types.Struct:for j:=0;j<v.NumFields();j++{if has(v.Field(j).Type()){return true}}
    case *types.Tuple:for j:=0;j<v.Len();j++{if has(v.At(j).Type()){return true}}
    case *types.Signature:return v.Recv()!=nil&&has(v.Recv().Type())||has(v.Params())||has(v.Results())
    case *types.Interface:
        for j:=0;j<v.NumMethods();j++{if has(v.Method(j).Type()){return true}}
        for j:=0;j<v.NumEmbeddeds();j++{if has(v.EmbeddedType(j)){return true}}
    case *types.Union:for j:=0;j<v.Len();j++{if has(v.Term(j).Type()){return true}}
    }
    return false
}
func(r *typedIRRecursiveCallablePlan)leaf(id IRTypeID)bool{
    if _,ok:=r.members[id];ok{return true}
    return typedIRRecursiveCallableLeaf(typedIRRecursiveCallableType(r.program,id))
}
func(r *typedIRRecursiveCallablePlan)signature(id IRTypeID)bool{
    p:=r.program;goType:=typedIRRecursiveCallableType(p,id);if goType==nil{return false}
    row:=p.Types[id]
    sig,ok:=types.Unalias(goType).Underlying().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return false}
    if row.Kind==IRTypeNamed{
        m,ok:=r.members[id];if !ok||m.signature!=row.Underlying||row.Underlying==0||int(row.Underlying)>=len(p.Types){return false}
        row=p.Types[row.Underlying]
        if row.ID!=m.signature||!types.Identical(m.named,goType){return false}
    }
    if row.Kind!=IRTypeSignature||row.Variadic||row.Receiver!=0||row.Go==nil||!types.Identical(row.Go,sig)||
        len(row.Params)!=sig.Params().Len()||len(row.Results)!=sig.Results().Len(){return false}
    // Independently rejoin every named or anonymous IR signature row to
    // the exact checker parameter/result count, order and type identity.
    for k,group:=range [][]IRTypeID{row.Params,row.Results}{
        tuple:=sig.Params();if k==1{tuple=sig.Results()}
        for j,v:=range group{
            actual:=typedIRRecursiveCallableType(p,v)
            if actual==nil||!types.Identical(actual,tuple.At(j).Type())||!r.leaf(v){return false}
        }
    }
    return true
}
func(r *typedIRRecursiveCallablePlan)call(f *IRFunction,i IRInstr)bool{
    p,b:=r.program,r.bindings
    expr,source,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
    if !ok{return false};c:=expr.(*ast.CallExpr)
    if c.Ellipsis.IsValid()||len(c.Args)!=len(i.Inputs)||!r.signature(i.Type){return false}
    ref,ok:=b.Graph.Resolve(f.Instance,c.Fun);if !ok||ref.Signature==nil||ref.DynamicInterface{return false}
    if !types.Identical(ref.Signature,typedIRRecursiveCallableType(p,i.Type)){return false}
    val:=func(id IRValueID)(IRValue,bool){if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return IRValue{},false};return f.Values[id],true}
    sameSpan:=func(id IRValueID,e ast.Expr)bool{v,ok:=val(id);return ok&&v.Span==p.SpanNode(e)}
    for j,v:=range i.Inputs{
        if !sameSpan(v,c.Args[j]){return false}
        value,_:=val(v)
        if r.related[value.Type]&&!r.sampledCallableOperand(f,v,source,c.Args[j]){return false}
    }
    if i.Callee!=0{
        if ref.Kind!=typedIRIndirectFunction||!sameSpan(i.Callee,c.Fun){return false}
        if ident,ok:=c.Fun.(*ast.Ident);ok&&!r.localCallableSample(f,i.Callee,source,ident){return false}
        _,err:=typedIRWorkerLocalIndirect(b,f,i);return err==nil
    }
    if ref.Kind!=typedIRDirectFunction||ref.Instance!=i.Instance||ref.Origin==nil{return false}
    fn,_,valid:=typedIRWorkerLocalGeneratedTarget(b,i,ref.Origin)
    return valid&&fn.Receiver==0&&len(fn.Captures)==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&len(i.Places)==0
}
// A checked local callable operand is a sampled local variable, not an
// arbitrary value with its signature and source span. Join its exact
// checker object, instance slot, place and unique producing load.
func(r *typedIRRecursiveCallablePlan)localCallableSample(f *IRFunction,id IRValueID,source *Package,ident *ast.Ident)bool{
    p:=r.program
    if f==nil||source==nil||source.Info==nil||ident==nil||id==0||int(id)>=len(f.Values){return false}
    v:=f.Values[id]
    obj,ok:=source.Info.Uses[ident].(*types.Var)
    if !ok||obj==nil||v.ID!=id||v.Span!=p.SpanNode(ident){return false}
    slot,ok:=r.localCallableSlot(f,source,obj)
    if !ok||p.Symbols[slot].Type!=v.Type{return false}
    var producer IRInstr
    producers:=0
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,result:=range op.Results{
        if result==id{producer=op;producers++}
    }}}
    if producers!=1||producer.Op!=IRLoad||len(producer.Places)!=1||producer.Places[0]==0||int(producer.Places[0])>=len(f.Places){return false}
    pl:=f.Places[producer.Places[0]]
    return reflect.DeepEqual(pl,IRPlace{ID:producer.Places[0],Kind:IRPlaceSymbol,Symbol:slot,Type:v.Type,Span:v.Span})&&
        reflect.DeepEqual(producer,IRInstr{Op:IRLoad,Type:v.Type,Span:v.Span,Places:[]IRPlaceID{pl.ID},Results:[]IRValueID{id}})
}
// Keep the same source shape admission. A directly formed function
// reference or nil retains its existing proof; a checked local
// callable identifier must always use the exact local-load proof.
func(r *typedIRRecursiveCallablePlan)sampledCallableOperand(f *IRFunction,id IRValueID,source *Package,expr ast.Expr)bool{
    ident,ok:=expr.(*ast.Ident);if !ok{return true}
    if source==nil||source.Info==nil{return false}
    switch source.Info.Uses[ident].(type){
    case *types.Var:return r.localCallableSample(f,id,source,ident)
    case *types.Func,*types.Nil:return true
    default:return false
    }
}
// A local ValueSpec anchors all implicit argument coercions and stores
// to the declaration, not an ast.Expr. Rejoin the actual lexical source
// declaration and one-to-one initializer ordinal to its unique physical
// producer, conversion, declaration, destination Place and store.
// Multi-result tuple expansion and non-ValueSpec contexts remain refused.
func(r *typedIRRecursiveCallablePlan)valueSpecConvert(f *IRFunction,i IRInstr,a,z types.Type)bool{
    p,b:=r.program,r.bindings
    if p==nil||b==nil||f==nil||f.Body==nil||f.Closure!=0||i.Span.File==0||int(i.Span.File)>=len(p.Files)||
        !types.AssignableTo(a,z)||len(i.Inputs)!=1||len(i.Results)!=1{return false}
    file:=p.Files[i.Span.File]
    if file.ID!=i.Span.File||file.AST==nil||file.Source==nil||file.Package!=f.Package||p.fileIDs[file.AST]!=file.ID{return false}
    var spec *ast.ValueSpec
    found:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if _,ok:=n.(*ast.FuncLit);ok{return false}
        g,ok:=n.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{return true}
        for _,raw:=range g.Specs{
            v,ok:=raw.(*ast.ValueSpec);if ok&&p.SpanNode(v)==i.Span{spec=v;found++}
        }
        return true
    })
    if found!=1||spec==nil||spec.Type==nil||len(spec.Names)==0||len(spec.Names)!=len(spec.Values){return false}
    from,to:=f.Values[i.Inputs[0]],f.Values[i.Results[0]]
    if from.ID!=i.Inputs[0]||to.ID!=i.Results[0]||to.Span!=i.Span||
        !reflect.DeepEqual(i,IRInstr{Op:IRConvert,Type:to.Type,Span:i.Span,Inputs:[]IRValueID{from.ID},Results:[]IRValueID{to.ID}}){return false}
    ordinal:=-1
    for j,rhs:=range spec.Values{
        if p.SpanNode(rhs)!=from.Span{continue}
        if ordinal!=-1{return false};ordinal=j
    }
    if ordinal<0{return false}
    rhs:=spec.Values[ordinal];id:=spec.Names[ordinal]
    if id==nil||id.Name=="_"{return false}
    expr,source,_,ok:=typedIRWorkerLocalSource(b,f,p.SpanNode(rhs),func(e ast.Expr)bool{return e==rhs})
    if !ok||expr!=rhs||source==nil||source.Info==nil||!types.Identical(source.Info.TypeOf(rhs),a)||
        !types.Identical(source.Info.TypeOf(spec.Type),z){return false}
    varObj,ok:=source.Info.Defs[id].(*types.Var)
    if !ok||varObj==nil||!types.Identical(varObj.Type(),z){return false}
    slot:=b.locals[f.Instance][varObj]
    if slot==0||int(slot)>=len(p.Symbols){return false}
    sym:=p.Symbols[slot]
    if sym.ID!=slot||sym.Object!=varObj||sym.Type!=to.Type||sym.Kind!=IRSymbolVar||sym.Global||sym.External||
        sym.Package!=f.Package{return false}
    localCount:=0;for _,v:=range f.Locals{if v==slot{localCount++}}
    if localCount!=1{return false}
    var producer IRInstr
    var producerBlock,convertBlock,declBlock,storeBlock IRBlockID
    pi,ci,di,si:=-1,-1,-1,-1
    prodCount,convertCount,declCount,storeCount:=0,0,0,0
    for _,block:=range f.Blocks[1:]{
        for j,op:=range block.Instrs{
            for _,v:=range op.Results{
                if v==from.ID{producer=op;producerBlock=block.ID;pi=j;prodCount++}
                if v==to.ID{
                    if !reflect.DeepEqual(op,i){return false}
                    convertBlock=block.ID;ci=j;convertCount++
                }
            }
            if op.Op==IRDeclare&&op.Symbol==slot{
                if !reflect.DeepEqual(op,IRInstr{Op:IRDeclare,Symbol:slot,Type:to.Type,Span:i.Span}){return false}
                declBlock=block.ID;di=j;declCount++
            }
            for _,v:=range op.Inputs{
                if v!=to.ID{continue}
                if op.Op!=IRStore||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places){return false}
                pl:=f.Places[op.Places[0]]
                if !reflect.DeepEqual(pl,IRPlace{ID:op.Places[0],Kind:IRPlaceSymbol,Symbol:slot,Type:to.Type,Span:p.SpanNode(id)})||
                    !reflect.DeepEqual(op,IRInstr{Op:IRStore,Span:i.Span,Inputs:[]IRValueID{to.ID},Places:[]IRPlaceID{pl.ID}}){return false}
                storeBlock=block.ID;si=j;storeCount++
            }
        }
        for _,v:=range block.Term.Inputs{if v==to.ID{return false}}
    }
    if prodCount!=1||convertCount!=1||declCount!=1||storeCount!=1||producerBlock!=convertBlock||
        convertBlock!=declBlock||declBlock!=storeBlock||pi>=ci||ci>=di||di>=si||producer.Span!=from.Span{return false}
    // For the initially supported plain local read, independently join
    // the sampled source identifier through checker object to its Place.
    // Other admitted direct/indirect call and ref producers have the
    // existing source-bound operation proofs. Never re-evaluate the RHS.
    switch producer.Op{
    case IRLoad:
        ident,ok:=rhs.(*ast.Ident);return ok&&r.localCallableSample(f,from.ID,source,ident)
    case IRFuncRef:
        _,_,err:=typedIRWorkerLocalFuncRef(b,f,producer);return err==nil
    case IRCall:return r.call(f,producer)
    }
    return false
}
// A single unnamed return is an assignment context, not a conversion
// expression. Join the exact checked ReturnStmt, original direct function
// sample, actual specialized result type and sole physical return consumer.
// Existing explicit conversions and ValueSpec receipts remain independent.
func(r *typedIRRecursiveCallablePlan)returnConvert(f *IRFunction,i IRInstr,a,z types.Type)bool{
    p,b:=r.program,r.bindings
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||
        f.Closure!=0||f.Receiver!=0||f.InitOwner||len(f.Captures)!=0||f.RangeDeferOwner!=0||
        f.Instance==0||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f||b.functions[f.Instance]!=f.Symbol||
        i.Span.File==0||int(i.Span.File)>=len(p.Files)||len(i.Inputs)!=1||len(i.Results)!=1||a==nil||z==nil||
        types.Identical(a,z)||!types.AssignableTo(a,z)||!types.Identical(a.Underlying(),z.Underlying()){return false}
    from,to:=i.Inputs[0],i.Results[0]
    if from==0||to==0||from==to||int(from)>=len(f.Values)||int(to)>=len(f.Values){return false}
    v,result:=f.Values[from],f.Values[to]
    if v.ID!=from||result.ID!=to||result.Span!=i.Span||
        !r.signature(v.Type)||!r.signature(result.Type)||!types.Identical(typedIRRecursiveCallableType(p,v.Type),a)||
        !types.Identical(typedIRRecursiveCallableType(p,result.Type),z)||
        !reflect.DeepEqual(i,IRInstr{Op:IRConvert,Type:result.Type,Span:i.Span,Inputs:[]IRValueID{from},Results:[]IRValueID{to}}){return false}
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.InitOwner||inst.Origin==nil||inst.Decl!=f.Decl||inst.Signature==nil||inst.Package==nil||
        inst.Package.Info==nil||inst.Package.Type==nil||p.SourcePackage(f.Package)!=inst.Package||
        inst.Package.Info.Defs[f.Decl.Name]!=inst.Origin||f.Signature==0||int(f.Signature)>=len(p.Types){return false}
    row,sym:=p.Types[f.Signature],p.Symbols[f.Symbol]
    if row.ID!=f.Signature||row.Kind!=IRTypeSignature||row.Go==nil||!types.Identical(row.Go,inst.Signature)||
        !r.signature(f.Signature)||len(row.Results)!=1||row.Results[0]!=result.Type||
        sym.ID!=f.Symbol||sym.Object!=inst.Origin||sym.Kind!=IRSymbolFunc||sym.External||sym.Package!=f.Package||sym.Type!=f.Signature{return false}
    rawSig,ok:=inst.Origin.Type().(*types.Signature)
    if !ok||rawSig.Results().Len()!=1||rawSig.Results().At(0).Name()!=""||inst.Signature.Results().Len()!=1||
        inst.Signature.Results().At(0).Name()!=""||!types.Identical(inst.Signature.Results().At(0).Type(),z){return false}
    target,err:=b.Graph.ActualType(f.Instance,rawSig.Results().At(0).Type())
    if err!=nil||!types.Identical(target,z){return false}
    var ret *ast.ReturnStmt
    count:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if _,ok:=n.(*ast.FuncLit);ok{return false}
        if x,ok:=n.(*ast.ReturnStmt);ok&&p.SpanNode(x)==i.Span{ret=x;count++}
        return true
    })
    if count!=1||ret==nil||len(ret.Results)!=1{return false}
    // Expression lowering samples the unparenthesized operand. The
    // ReturnStmt still owns the contextual conversion's full span.
    rhs:=ast.Unparen(ret.Results[0])
    if rhs==nil||p.SpanNode(rhs)!=v.Span{return false}
    var ident *ast.Ident
    var explicit []ast.Expr
    switch x:=rhs.(type){
    case *ast.Ident:ident=x
    case *ast.IndexExpr:ident,_=ast.Unparen(x.X).(*ast.Ident);explicit=[]ast.Expr{x.Index}
    case *ast.IndexListExpr:ident,_=ast.Unparen(x.X).(*ast.Ident);explicit=x.Indices
    default:return false
    }
    if ident==nil{return false}
    expr,source,parent,ok:=typedIRWorkerLocalSource(b,f,v.Span,func(e ast.Expr)bool{return e==rhs})
    if !ok||expr!=rhs||source!=inst.Package||parent!=inst{return false}
    file:=p.Files[i.Span.File]
    if file.ID!=i.Span.File||file.Package!=f.Package||file.AST==nil||len(file.Source)==0||p.fileIDs[file.AST]!=file.ID{return false}
    obj,ok:=source.Info.Uses[ident].(*types.Func)
    raw:=source.Info.TypeOf(rhs)
    if !ok||obj==nil||obj.Origin()!=obj||raw==nil{return false}
    actual,e:=b.Graph.ActualType(f.Instance,raw)
    if e!=nil||!types.Identical(actual,a){return false}
    ref,ok:=b.Graph.Resolve(f.Instance,rhs)
    if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=obj||ref.Signature==nil||!types.Identical(ref.Signature,a){return false}
    originSig,valid:=obj.Type().(*types.Signature)
    if !valid{return false}
    _,plain:=rhs.(*ast.Ident)
    arity:=typedIRParamLen(originSig.TypeParams())
    if arity==0&&!plain{return false}
    if arity!=0{
        // All actual checker function instantiations, including a bare
        // context-inferred identifier, must rejoin the full current
        // checker argument tuple and the exact specialized graph target.
        // Indexed syntax additionally authenticates explicit operands.
        checked,has:=source.Info.Instances[ident]
        target:=b.Graph.Instance(ref.Instance)
        if !has||originSig.Recv()!=nil||checked.Type==nil||checked.TypeArgs==nil||
            checked.TypeArgs.Len()!=arity||
            !plain&&len(explicit)==0||len(explicit)>arity||
            target==nil||target.Origin!=obj||target.External||target.InitOwner||target.Signature==nil||
            len(target.Args)!=arity{return false}
        args:=make([]types.Type,checked.TypeArgs.Len())
        for j:=range args{
            args[j],e=b.Graph.ActualType(f.Instance,checked.TypeArgs.At(j))
            if e!=nil||args[j]==nil||!types.Identical(args[j],target.Args[j]){return false}
            if j<len(explicit){
                tv,found:=source.Info.Types[explicit[j]]
                if !found||!tv.IsType()||tv.Type==nil{return false}
                operand,err:=b.Graph.ActualType(f.Instance,tv.Type)
                if err!=nil||!types.Identical(operand,args[j]){return false}
            }
        }
        checkerSig,err:=b.Graph.ActualType(f.Instance,checked.Type)
        if err!=nil||!types.Identical(checkerSig,a){return false}
        instantiated,err:=types.Instantiate(types.NewContext(),originSig,args,true)
        if err!=nil||!types.Identical(instantiated,a)||!types.Identical(instantiated,target.Signature){return false}
    }
    var producer IRInstr
    var producerBlock,convertBlock,returnBlock IRBlockID
    pi,ci:=-1,-1
    producerCount,convertCount,fromUses,toUses:=0,0,0,0
    for _,pl:=range f.Places[1:]{if pl.Base==from||pl.Base==to||pl.Index==from||pl.Index==to{return false}}
    for _,block:=range f.Blocks[1:]{
        for j,op:=range block.Instrs{
            for _,x:=range op.Results{
                if x==from{producer=op;producerBlock=block.ID;pi=j;producerCount++}
                if x==to{
                    if !reflect.DeepEqual(op,i){return false};convertBlock=block.ID;ci=j;convertCount++
                }
            }
            if op.Callee==from||op.Callee==to{return false}
            for _,c:=range op.SelectCases{if c.Channel==from||c.Channel==to||c.Send==from||c.Send==to{return false}}
            for _,x:=range op.Inputs{
                if x==to{return false}
                if x==from{if !reflect.DeepEqual(op,i){return false};fromUses++}
            }
        }
        for _,x:=range block.Term.Inputs{
            if x==from{return false}
            if x==to{
                if !reflect.DeepEqual(block.Term,IRTerminator{Kind:IRReturn,Span:i.Span,Inputs:[]IRValueID{to}}){return false}
                returnBlock=block.ID;toUses++
            }
        }
    }
    if producerCount!=1||convertCount!=1||fromUses!=1||toUses!=1||producerBlock==0||
        producerBlock!=convertBlock||convertBlock!=returnBlock||int(returnBlock)>=len(f.Blocks)||
        f.Blocks[returnBlock].ID!=returnBlock||pi<0||ci!=pi+1||ci!=len(f.Blocks[returnBlock].Instrs)-1||
        producer.Op!=IRFuncRef||producer.Span!=v.Span||producer.Type!=v.Type||len(producer.Results)!=1||producer.Results[0]!=from{return false}
    targetFn,sig,err:=typedIRWorkerLocalFuncRef(b,f,producer)
    return err==nil&&targetFn!=nil&&sig!=nil&&types.Identical(sig,a)&&
        ref.Instance==producer.Instance&&targetFn.Instance==producer.Instance&&targetFn.Symbol==producer.Symbol
}
func(r *typedIRRecursiveCallablePlan)convert(f *IRFunction,i IRInstr)bool{
    p:=r.program
    if f==nil||len(i.Inputs)!=1||len(i.Results)!=1||i.Inputs[0]==0||i.Results[0]==0||
       int(i.Inputs[0])>=len(f.Values)||int(i.Results[0])>=len(f.Values){return false}
    from,to:=f.Values[i.Inputs[0]].Type,f.Values[i.Results[0]].Type
    if !r.signature(from)||!r.signature(to){return false}
    a,z:=typedIRRecursiveCallableType(p,from),typedIRRecursiveCallableType(p,to)
    if a==nil||z==nil||!types.Identical(a.Underlying(),z.Underlying()){return false}
    if !types.AssignableTo(a,z)&&!types.ConvertibleTo(a,z){return false}
    expr,source,_,ok:=typedIRWorkerLocalSource(r.bindings,f,i.Span,func(e ast.Expr)bool{return true})
    if !ok||source==nil||source.Info==nil{return r.valueSpecConvert(f,i,a,z)||r.returnConvert(f,i,a,z)||r.assignmentConvert(f,i,a,z)}
    if call,yes:=expr.(*ast.CallExpr);yes&&source.Info.Types[call.Fun].IsType(){
        return len(call.Args)==1&&types.Identical(source.Info.TypeOf(call),z)&&
            types.Identical(source.Info.TypeOf(call.Args[0]),a)&&f.Values[i.Inputs[0]].Span==p.SpanNode(call.Args[0])&&
            r.sampledCallableOperand(f,i.Inputs[0],source,call.Args[0])
    }
    return types.AssignableTo(a,z)&&types.Identical(source.Info.TypeOf(expr),a)&&f.Values[i.Inputs[0]].Span==p.SpanNode(expr)&&
        r.sampledCallableOperand(f,i.Inputs[0],source,expr)
}
// Only types reached by actual emitted function, storage and instruction
// roots can activate this nominal representation. The checked type
// registry also interns local type declarations with no runtime value.
// Keep both physical IR and checker type reachability: inconsistent
// or unknown root geometry must not suppress a candidate.
// A nil-Go row is ordinarily unknown, except for an independently
// authenticated closed ordinary range cursor. Retain the shared slice-only
// receipt unchanged. The projection-specific fallback handles the same
// canonical state envelope for declared and actual literal frames.
func typedIRRecursiveCallableClosedRangeState(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,state IRValue)bool{
 return typedIRRecursiveCallableRangeStateReceipt(p,b,f,state,false)
}
// Projection authenticates a synthetic descriptor and its type-use geometry,
// not the value semantics of every ordinary source producer. The strict
// receipt remains available independently to source-semantic consumers.
func typedIRRecursiveCallableRangeStateReceipt(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,state IRValue,projection bool)bool{
 if projection&&!typedIRRecursiveCallableRangeTypeFrameValid(p,f){return false}
 return typedIRRecursiveCallableRangeStateVerifiedReceipt(p,b,f,state,projection)
}
// Projection trusts fresh ordinary physical validity, not a separate
// value-semantic proof for each producer. The complete owning frame is
// verified once for its synthetic descriptor census; the strict
// source-value receipt retains its independent prior checks.
func typedIRRecursiveCallableRangeTypeFrameValid(p *IRProgram,f *IRFunction)bool{
 if p==nil||f==nil||p.Function(f.Symbol)!=f||verifyTypedIRFunction(p,f)!=nil{return false}
 for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRInvalid||op.Op>IRGoIndirect||(op.Op==IRBinary||op.Op==IRUnary)&&op.Token==token.ILLEGAL{return false}
 }}
 return true
}
func typedIRRecursiveCallableRangeStateVerifiedReceipt(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,state IRValue,projection bool)bool{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||p.Function(f.Symbol)!=f||
  f.InitOwner||f.ManualAdapter!=0||f.Body==nil||
  state.ID==0||int(state.ID)>=len(f.Values)||f.Values[state.ID]!=state||
  state.Type==0||int(state.Type)>=len(p.Types)||state.Span.File==0||
  int(state.Span.File)>=len(p.Files)||f.File!=state.Span.File{return false}
 row:=p.Types[state.Type]
 if row.ID!=state.Type||row.Kind!=IRTypeRangeState||!reflect.DeepEqual(row,IRType{
  ID:state.Type,Kind:IRTypeRangeState,RangeSource:row.RangeSource,RangeKey:row.RangeKey,RangeValue:row.RangeValue,
 }){return false}
 for i,other:=range p.Types[1:]{
  if other.Kind==IRTypeRangeState&&other.RangeSource==row.RangeSource&&other.RangeKey==row.RangeKey&&
   other.RangeValue==row.RangeValue&&IRTypeID(i+1)!=row.ID{return false}
 }
 goType:=func(id IRTypeID)types.Type{
  if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
  return p.Types[id].Go
 }
 sourceType,keyType,elementType:=goType(row.RangeSource),goType(row.RangeKey),goType(row.RangeValue)
 if sourceType==nil||keyType==nil||elementType==nil{return false}
 var wantKey,wantElement types.Type
 minArity:=0
 switch source:=types.Unalias(sourceType).Underlying().(type){
 case *types.Basic:
  if source.Info()&types.IsString==0||source.Info()&types.IsUntyped!=0{return false}
  wantKey,wantElement=types.Typ[types.Int],types.Typ[types.Rune]
 case *types.Map:
  wantKey,wantElement=source.Key(),source.Elem()
 case *types.Slice:
  minArity=2;wantKey,wantElement=types.Typ[types.Int],source.Elem()
 case *types.Array:
  minArity=2;wantKey,wantElement=types.Typ[types.Int],source.Elem()
 case *types.Pointer:
  array,ok:=types.Unalias(source.Elem()).Underlying().(*types.Array)
  if !ok{return false}
  minArity=2;wantKey,wantElement=types.Typ[types.Int],array.Elem()
 default:return false
 }
 if !types.Identical(keyType,wantKey)||!types.Identical(elementType,wantElement){return false}
 // The state is never named Go storage, even if a copied IR attempts
 // to manufacture a slot or Place for the synthetic type.
 for _,symbol:=range p.Symbols[1:]{if symbol.Type==state.Type{return false}}
 for _,place:=range f.Places[1:]{
  if place.Type==state.Type||place.Base==state.ID||place.Index==state.ID{return false}
 }
 // Authenticate the exact source owner before constructing a physical
 // producer index. A literal is its actual bound Graph closure and
 // lexical body, never an ordinary declaration substituted for it.
 owner,parent,roots:=typedIRMethodSiteSourceRoots(b,f)
 if owner==nil||parent==nil{return false}
 var closure *typedIRClosure
 if f.Closure!=0{closure=b.Graph.Closure(f.Closure);if closure==nil{return false}}
 if closure!=nil&&closure.Range!=nil{
  if !projection||!typedIRRecursiveCallableProjectionRangeFrame(p,b,f,closure,owner,parent,roots,state.Span.File){return false}
 }else if len(roots)!=1||roots[0]!=f.Body{return false}
 file:=p.Files[state.Span.File]
 if file.ID!=state.Span.File||file.Package!=f.Package||file.AST==nil||file.Source==nil||
    p.fileIDs[file.AST]!=state.Span.File{return false}
 files:=newTypedIRRecursiveMethodFileIndex(p)
 var ix *typedIRStaticCallableIndex
 if f.Closure==0{
  ix=newTypedIRStaticCallableIndex(b,f,files)
 }else{
  if closure.Range==nil{
   if closure.Literal==nil||closure.Literal.Body!=f.Body||b.sourceFile(owner,closure.Literal)!=state.Span.File{return false}
  }
  base:=newTypedIRCheckedMethodExpressionIndex(b,p,f,owner,parent,files.expressions(p,state.Span.File),roots,state.Span.File)
  ix=newTypedIRStaticCallableIndexFromCheckedBase(b,f,base)
 }
 if ix==nil||ix.base==nil||ix.base.source!=owner||ix.base.source.Info==nil||
    owner!=p.SourcePackage(f.Package){return false}
 var source *ast.RangeStmt
 occurrences:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,nested:=n.(*ast.FuncLit);nested{return false}
  if r,ok:=n.(*ast.RangeStmt);ok&&p.SpanNode(r)==state.Span{source=r;occurrences++}
  return true
 })
 if occurrences!=1||source==nil{return false}
 sourceOwner,sourceParent:=typedIRMethodSiteSourceOwner(b,f,source.X)
 if sourceOwner!=owner||sourceParent!=parent{return false}
 arity:=irRangeArity(source)
 if arity<minArity||arity>2{return false}
 // The actual checker owns iteration destination types. Blank destinations
 // have no storage; ordinary lowering separately owns assignment coercion.
 for i,dst:=range []ast.Expr{source.Key,source.Value}{
  if !irRangeVar(dst){continue}
  if i>=arity{return false}
  want:=wantKey;if i==1{want=wantElement}
  dstOwner,dstInstance:=typedIRMethodSiteSourceOwner(b,f,dst)
  if dstOwner!=owner||dstInstance!=parent{return false}
  raw:=ix.base.source.Info.TypeOf(dst)
  if raw==nil{return false}
  // Source syntax remains in the original generic declaration. Check
  // assignability in the same authenticated instance as the source
  // operand; the physical Next result ordinal is checked below.
  actual,err:=b.Graph.ActualType(f.Instance,raw)
  if err!=nil||actual==nil||!types.AssignableTo(want,actual){return false}
 }

 var init,next IRInstr
 var initAt,nextAt typedIRStaticCallablePosition
 definitions,uses:=0,0
 for bi,block:=range f.Blocks{
  if bi==0{continue}
  if block.ID!=IRBlockID(bi){return false}
  for j,op:=range block.Instrs{
   at:=typedIRStaticCallablePosition{block.ID,j}
   if op.Callee==state.ID{return false}
   for _,c:=range op.SelectCases{if c.Channel==state.ID||c.Send==state.ID{return false}}
   for _,v:=range op.Results{if v==state.ID{definitions++;init,initAt=op,at}}
   for _,v:=range op.Inputs{if v==state.ID{uses++;next,nextAt=op,at}}
  }
  for _,v:=range block.Term.Inputs{if v==state.ID{return false}}
 }
 if definitions!=1||uses!=1||initAt.block==0||nextAt.block==0||
  len(init.Inputs)!=1||len(next.Results)!=arity+1{return false}
 if !reflect.DeepEqual(init,IRInstr{Op:IRRangeInit,Inputs:[]IRValueID{init.Inputs[0]},
  Results:[]IRValueID{state.ID},Type:state.Type,Index:arity,Span:state.Span})||
  !reflect.DeepEqual(next,IRInstr{Op:IRRangeNext,Inputs:[]IRValueID{state.ID},
  Results:next.Results,Type:state.Type,Index:arity,Span:state.Span}){return false}
 storage:=&typedIRExplicitReceiverStorage{b:b,p:p,f:f,index:ix,source:ix.base.source,
  activeValues:map[IRValueID]bool{},activePlaces:map[IRPlaceID]bool{}}
 sample:=init.Inputs[0]
 if sample==0||int(sample)>=len(f.Values)||f.Values[sample].ID!=sample||f.Values[sample].Type!=row.RangeSource||
  !typedIRRecursiveCallableRangeSampleOnlyUse(f,sample,initAt,init){return false}
 if projection{
  // The complete physical root census independently includes every
  // value, operand, place, callable and result type, even in blocks
  // unreachable from entry. The synthetic cursor imports only the
  // actual checked range source/key/element types. Source expression
  // semantics and ordinary CFG dominance are not dependencies of
  // this type-only receipt.
  expr:=ast.Unparen(source.X)
  actual:=storage.actual(expr)
  if !typedIRMethodSiteIdentical(actual,sourceType){
   tv,ok:=ix.base.source.Info.Types[expr]
   if !ok||actual==nil||tv.Value==nil||tv.Value.Kind()!=constant.String||
      !types.Identical(actual,types.Typ[types.UntypedString])||
      !types.Identical(types.Default(actual),sourceType)||!types.AssignableTo(actual,sourceType){return false}
  }
 }else if !typedIRRecursiveCallableRangeSample(storage,source,sample,sourceType,initAt){return false}
 seen:=map[IRValueID]bool{state.ID:true}
 for i,id:=range next.Results{
  if id==0||int(id)>=len(f.Values)||seen[id]||f.Values[id].ID!=id||f.Values[id].Span!=state.Span{return false}
  seen[id]=true
  t:=goType(f.Values[id].Type)
  if t==nil{return false}
  if i==0&&!types.Identical(t,types.Typ[types.Bool])||i==1&&f.Values[id].Type!=row.RangeKey||
   i==2&&f.Values[id].Type!=row.RangeValue{return false}
  producer,ok:=ix.producer(id)
  if !ok||ix.positions[id]!=nextAt||!reflect.DeepEqual(producer,next){return false}
 }
 first,last:=f.Blocks[initAt.block],f.Blocks[nextAt.block]
 // Ordinary range lowering allocates next, body, done consecutively
 // before emitting the branch. Do not derive semantic branch order
 // from the very target list being authenticated.
 body,done:=nextAt.block+1,nextAt.block+2
 if body<=nextAt.block||done<=body||int(done)>=len(f.Blocks)||f.Blocks[body].ID!=body||f.Blocks[done].ID!=done{return false}
 if initAt.block==nextAt.block||initAt.index!=len(first.Instrs)-1||nextAt.index!=0||len(last.Instrs)!=1||
  !reflect.DeepEqual(first.Term,IRTerminator{Kind:IRJump,Targets:[]IRBlockID{nextAt.block},Span:state.Span})||
  !reflect.DeepEqual(last.Term,IRTerminator{Kind:IRBranch,Inputs:[]IRValueID{next.Results[0]},Targets:[]IRBlockID{body,done},Span:state.Span})||
  !projection&&!ix.dominates(initAt,nextAt){return false}
 return true
}
// The common checked frame model already knows which Key, Value and Body
// belong to a generated range-over-func callback. Reuse its authentic
// lexical chain in projection only, not as an ordinary renderer grant.
func typedIRRecursiveCallableProjectionRangeFrame(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,c *typedIRClosure,owner *Package,inst *typedIRInstance,roots []ast.Node,file IRFileID)bool{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||c==nil||owner==nil||inst==nil||
    c.Range==nil||c.Literal!=nil||c.ID!=f.Closure||c.Instance!=inst.ID||c.Package!=owner||
    b.actualRangeReturnShell(c)!=f||c.Range.Body!=f.Body||
    len(roots)!=3||roots[0]!=c.Range.Key||roots[1]!=c.Range.Value||roots[2]!=f.Body||
    b.sourceFile(owner,c.Range)!=file||b.sourceFile(owner,c.Range.Body)!=file{return false}
 lexical,actual,chain,err:=b.rangeReturnChain(c)
 if err!=nil||lexical==nil||actual!=inst||len(chain)==0||chain[0]!=c{return false}
 enclosing:=lexical
 if c.Parent!=0{
  enclosing=b.actualRangeReturnShell(b.Graph.Closure(c.Parent))
  if enclosing==nil||enclosing.Closure!=c.Parent{return false}
 }
 if enclosing==f||enclosing.Instance!=f.Instance||enclosing.Package!=f.Package||
    enclosing.File!=file{return false}
 source,parent:=typedIRMethodSiteSourceOwner(b,enclosing,c.Range.X)
 if source!=owner||parent!=inst{return false}
 yield,ok,err:=typedIRRangeYield(inst,c.Range)
 registered:=typedIRRecursiveCallableType(p,f.Signature)
 if err!=nil||!ok||yield==nil||c.Signature==nil||registered==nil||
    !types.Identical(yield,c.Signature)||
    !types.Identical(registered,c.Signature){return false}
 // Physical callback argument/result slots remain independent roots,
 // and must agree with that actual checked yield signature.
 for j,ids:=range [][]IRSymbolID{f.Params,f.Results}{
  tuple:=c.Signature.Params();if j==1{tuple=c.Signature.Results()}
  if len(ids)!=tuple.Len(){return false}
  for i,id:=range ids{
   if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id||
      !typedIRMethodSiteIdentical(typedIRRecursiveCallableType(p,p.Symbols[id].Type),tuple.At(i).Type()){return false}
  }
 }
 return true
}
// A fresh source sample (or an internal producer within that sample)
// has exactly its original physical consumer, never an unproved
// additional call, storage/address observation, or terminator use.
func typedIRRecursiveCallableRangeSampleOnlyUse(f *IRFunction,id IRValueID,at typedIRStaticCallablePosition,consumer IRInstr)bool{
 if f==nil||id==0{return false}
 uses:=0
 for _,place:=range f.Places[1:]{if place.Base==id||place.Index==id{return false}}
 for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
  if op.Callee==id{return false}
  for _,choice:=range op.SelectCases{if choice.Channel==id||choice.Send==id{return false}}
  for _,input:=range op.Inputs{if input==id{
   if (typedIRStaticCallablePosition{block.ID,j})!=at||!reflect.DeepEqual(op,consumer){return false}
   uses++
  }}
 };for _,input:=range block.Term.Inputs{if input==id{return false}}}
 return uses==1
}
// Rejoin a source sample to its actual checked evaluation. Ordinary typed
// operands and direct generated calls retain the existing storage proof.
// A range over an untyped string constant deliberately evaluates its
// original constant, then defaults it at the actual range statement.
func typedIRRecursiveCallableRangeSample(x *typedIRExplicitReceiverStorage,source *ast.RangeStmt,id IRValueID,want types.Type,before typedIRStaticCallablePosition)bool{
 if x==nil||x.p==nil||x.f==nil||x.index==nil||x.source==nil||x.source.Info==nil||source==nil||want==nil||
  id==0||int(id)>=len(x.f.Values){return false}
 expr:=ast.Unparen(source.X);actual:=x.actual(expr)
 if typedIRMethodSiteIdentical(actual,want){
  return typedIRRecursiveCallableRangeTypedSample(x,expr,id,want,before,0)
 }
 // Authenticate the exact checker constant/defaulting pair, not a
 // general conversion to a matching runtime type or a literal spelling.
 tv,ok:=x.source.Info.Types[expr]
 if !ok||actual==nil||tv.Value==nil||tv.Value.Kind()!=constant.String||
    !types.Identical(actual,types.Typ[types.UntypedString])||
    !types.Identical(types.Default(actual),want)||!types.AssignableTo(actual,want){return false}
 op,ok:=x.index.producer(id);at:=x.index.positions[id]
 if !ok||len(op.Inputs)!=1||len(op.Results)!=1||op.Results[0]!=id||
    !x.index.dominates(at,before)||
    !reflect.DeepEqual(op,IRInstr{Op:IRConvert,Type:x.f.Values[id].Type,Span:x.p.SpanNode(source),Inputs:op.Inputs,Results:[]IRValueID{id}}){return false}
 inner:=op.Inputs[0]
 if inner==0||inner==id||int(inner)>=len(x.f.Values)||x.f.Values[inner].ID!=inner||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(x.p,x.f,inner),actual){return false}
 origin,ok:=x.index.producer(inner)
 if !ok||origin.Constant==nil||origin.Constant.Kind()!=constant.String||
    !constant.Compare(origin.Constant,token.EQL,tv.Value){return false}
 plain:=origin;plain.Constant=nil
 if !reflect.DeepEqual(plain,IRInstr{Op:IRConst,Type:x.f.Values[inner].Type,Span:x.p.SpanNode(expr),Results:[]IRValueID{inner}})||
    !x.value(expr,inner,actual,at,0,false)||
    !typedIRRecursiveCallableRangeSampleOnlyUse(x.f,inner,at,op){return false}
 return true
}
// The checked string addition uses one ordered physical binary result.
// Each original typed source operand is independently sampled; recursively
// prove the same string tree under a bounded depth and an ordered producer
// corridor. No contextual conversion or unrelated expression grant.
func typedIRRecursiveCallableRangeTypedSample(x *typedIRExplicitReceiverStorage,expr ast.Expr,id IRValueID,want types.Type,before typedIRStaticCallablePosition,depth int)bool{
 if x==nil||expr==nil||want==nil||depth>32||id==0||int(id)>=len(x.f.Values)||x.f.Values[id].ID!=id||
    !typedIRMethodSiteIdentical(x.actual(expr),want)||
    !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(x.p,x.f,id),want){return false}
 expr=ast.Unparen(expr)
 producer,ok:=x.index.producer(id);at:=x.index.positions[id]
 if !ok||!x.index.dominates(at,before)||x.after.block!=0&&!x.index.dominates(x.after,at){return false}
 if binary,ok:=expr.(*ast.BinaryExpr);ok&&x.source.Info.Types[expr].Value==nil{
  basic,stringType:=types.Unalias(want).Underlying().(*types.Basic)
  if stringType&&basic.Info()&types.IsString!=0{
   if binary.Op!=token.ADD||len(producer.Inputs)!=2||producer.Inputs[0]==producer.Inputs[1]||
      !reflect.DeepEqual(producer,IRInstr{Op:IRBinary,Token:token.ADD,Type:x.f.Values[id].Type,Span:x.p.SpanNode(binary),Inputs:producer.Inputs,Results:[]IRValueID{id}}){return false}
   left,right:=producer.Inputs[0],producer.Inputs[1]
   previous:=x.after;defer func(){x.after=previous}()
   if !typedIRRecursiveCallableRangeTypedSample(x,binary.X,left,want,at,depth+1){return false}
   x.after=x.index.positions[left]
   if !typedIRRecursiveCallableRangeTypedSample(x,binary.Y,right,want,at,depth+1){return false}
   return typedIRRecursiveCallableRangeSampleOnlyUse(x.f,left,at,producer)&&typedIRRecursiveCallableRangeSampleOnlyUse(x.f,right,at,producer)
  }
 }
 // The actual direct checked generated helper proof retains its
 // independently authenticated target and evaluated arguments.
 computed:=producer.Op==IRCall
 if computed{
  call,ok:=expr.(*ast.CallExpr)
  if !ok||call.Ellipsis.IsValid()||producer.Callee!=0{return false}
  target,ok:=typedIRRegionDirectTarget(x.b,x.f,producer)
  if !ok||target==nil{return false}
 }
 return x.value(expr,id,want,before,0,computed)
}
// Preserve the narrower non-slice receipt used by the earlier independent
// source tests; the general projection now also recognizes slice frames
// and direct computed whole sources without changing the shared proof.
func typedIRRecursiveCallableClosedNonSliceRangeState(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,state IRValue)bool{
 if p==nil||state.Type==0||int(state.Type)>=len(p.Types){return false}
 source:=typedIRRecursiveCallableType(p,p.Types[state.Type].RangeSource)
 if source==nil{return false}
 if _,slice:=types.Unalias(source).Underlying().(*types.Slice);slice{return false}
 return typedIRRecursiveCallableClosedRangeState(p,b,f,state)
}
// Require every physical state sharing this exact row to have its complete
// source/use receipt, and disallow any additional synthetic-type reference.
func typedIRRecursiveCallableSyntheticRange(p *IRProgram,b *typedIRInstanceBindings,id IRTypeID)bool{
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||id==0||int(id)>=len(p.Types){return false}
    row:=p.Types[id]
    if row.ID!=id||row.Go!=nil||row.Kind!=IRTypeRangeState{return false}
    // A synthetic cursor type cannot occur as a child of Go storage,
    // a callable signature, or another synthetic cursor.
    for _,t:=range p.Types[1:]{
        for _,child:=range []IRTypeID{t.Underlying,t.Elem,t.Key,t.Receiver,t.RangeSource,t.RangeKey,t.RangeValue}{
            if child==id{return false}
        }
        for _,group:=range [][]IRTypeID{t.Params,t.Results}{for _,child:=range group{if child==id{return false}}}
        for _,field:=range t.Fields{if field.Type==id{return false}}
    }
    for _,symbol:=range p.Symbols[1:]{if symbol.Type==id{return false}}
    count:=0
    for _,fn:=range p.Functions{
        if fn==nil||fn.Signature==id{return false}
        states:=map[IRValueID]bool{}
        for _,v:=range fn.Values[1:]{
            if v.Type!=id{continue}
            if len(states)==0&&!typedIRRecursiveCallableRangeTypeFrameValid(p,fn){return false}
            if states[v.ID]||(!typedIRRecursiveCallableRangeStateVerifiedReceipt(p,b,fn,v,true)&&
                !typedIRClosedOrdinaryRangeState(p,b,fn,v)){return false}
            states[v.ID]=true;count++
        }
        for _,pl:=range fn.Places[1:]{if pl.Type==id{return false}}
        for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{
            if op.DeclaringReceiver==id{return false}
            for _,choice:=range op.SelectCases{if choice.ChannelType==id{return false}}
            if op.Type!=id{continue}
            // The closed receipt independently authenticates the complete
            // exact instruction; here also reject unaccounted Type references.
            switch op.Op{
            case IRRangeInit:if len(op.Results)!=1||!states[op.Results[0]]{return false}
            case IRRangeNext:if len(op.Inputs)!=1||!states[op.Inputs[0]]{return false}
            default:return false
            }
        }}
    }
    return count!=0
}
func typedIRRecursiveCallableRootProjection(p *IRProgram,b *typedIRInstanceBindings,members map[IRTypeID]typedIRRecursiveCallableMember)(map[IRTypeID]typedIRRecursiveCallableMember,map[IRTypeID]bool){
    if len(members)==0{return members,nil}
    var roots []IRTypeID
    symbol:=func(id IRSymbolID)bool{
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return false}
        roots=append(roots,p.Symbols[id].Type);return true
    }
    for _,fn:=range p.Functions{
        if fn==nil||!symbol(fn.Symbol){return members,nil}
        roots=append(roots,fn.Signature)
        for _,group:=range [][]IRSymbolID{fn.Params,fn.Results,fn.Locals,fn.Captures,fn.CapturedCells}{
            for _,id:=range group{if !symbol(id){return members,nil}}
        }
        if fn.Receiver!=0&&!symbol(fn.Receiver){return members,nil}
        value:=func(id IRValueID)bool{return id!=0&&int(id)<len(fn.Values)&&fn.Values[id].ID==id}
        place:=func(id IRPlaceID)bool{return id!=0&&int(id)<len(fn.Places)&&fn.Places[id].ID==id}
        for i,v:=range fn.Values[1:]{if v.ID!=IRValueID(i+1)||v.Type==0{return members,nil};roots=append(roots,v.Type)}
        for i,pl:=range fn.Places[1:]{
            if pl.ID!=IRPlaceID(i+1)||pl.Type==0||pl.Parent!=0&&!place(pl.Parent)||
                pl.Base!=0&&!value(pl.Base)||pl.Index!=0&&!value(pl.Index)||
                pl.Symbol!=0&&!symbol(pl.Symbol){return members,nil}
            roots=append(roots,pl.Type)
        }
        for i,block:=range fn.Blocks[1:]{
            if block.ID!=IRBlockID(i+1){return members,nil}
            for _,op:=range block.Instrs{
                if op.Op==IRInvalid||op.Op>IRGoIndirect||(op.Op==IRBinary||op.Op==IRUnary)&&op.Token==token.ILLEGAL{return members,nil}
                roots=append(roots,op.Type,op.DeclaringReceiver)
                if op.Symbol!=0&&!symbol(op.Symbol)||op.Callee!=0&&!value(op.Callee){return members,nil}
                for _,group:=range [][]IRValueID{op.Inputs,op.Results}{for _,id:=range group{if !value(id){return members,nil}}}
                for _,id:=range op.Places{if !place(id){return members,nil}}
                for _,choice:=range op.SelectCases{
                    if !value(choice.Channel)||choice.ChannelType==0||choice.Send!=0&&!value(choice.Send){return members,nil}
                    roots=append(roots,choice.ChannelType)
                }
            }
            for _,id:=range block.Term.Inputs{if !value(id){return members,nil}}
        }
    }
    for _,pkg:=range p.Packages[1:]{for _,id:=range pkg.Globals{if !symbol(id){return members,nil}}}
    active:=map[IRTypeID]typedIRRecursiveCallableMember{}
    seen:=map[IRTypeID]bool{}
    // Iterative physical type closure reaches a finite set of actual
    // rows, even when a signature points back to its nominal type.
    for len(roots)!=0{
        id:=roots[len(roots)-1];roots=roots[:len(roots)-1]
        if id==0||seen[id]{continue};seen[id]=true
        if int(id)>=len(p.Types)||p.Types[id].ID!=id||p.Types[id].Kind==IRTypeInvalid{return members,nil}
        row:=p.Types[id]
        if m,ok:=members[id];ok{active[id]=m}
        if row.Go==nil&&!typedIRRecursiveCallableSyntheticRange(p,b,id){return members,nil}
        for k,m:=range members{
            if _,ok:=active[k];ok{continue}
            one:=typedIRRecursiveCallablePlan{members:map[IRTypeID]typedIRRecursiveCallableMember{k:m}}
            if one.relatedGo(row.Go,map[types.Type]bool{}){active[k]=m;roots=append(roots,k)}
        }
        roots=append(roots,row.Underlying,row.Elem,row.Key,row.Receiver,row.RangeSource,row.RangeKey,row.RangeValue)
        roots=append(roots,row.Params...);roots=append(roots,row.Results...)
        for _,field:=range row.Fields{roots=append(roots,field.Type)}
    }
    return active,seen
}
func typedIRRecursiveCallableActiveMembers(p *IRProgram,b *typedIRInstanceBindings,members map[IRTypeID]typedIRRecursiveCallableMember)map[IRTypeID]typedIRRecursiveCallableMember{
    active,_:=typedIRRecursiveCallableRootProjection(p,b,members);return active
}
// Concrete generic nominal members use the same finite carrier as ordinary
// recursive callable members. This first specialization profile is only
// package-scope direct self edges with checked predeclared scalar arguments
// and an actual ordinary function signature witness. Never infer a named
// instance from the Rust ABI, a printed type name, or a raw generic origin.
func(r *typedIRRecursiveCallablePlan)concreteGenericMember(id IRTypeID,m typedIRRecursiveCallableMember)bool{
    p,b:=r.program,r.bindings
    n:=m.named
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||n==nil||m.id!=id||id==0||int(id)>=len(p.Types){return false}
    origin:=n.Origin()
    if origin==nil||origin==n||origin.Obj()==nil||origin.Obj().Pkg()==nil||n.Obj()!=origin.Obj()||
        origin.Obj().Parent()!=origin.Obj().Pkg().Scope()||origin.Obj().Pkg().Scope().Lookup(origin.Obj().Name())!=origin.Obj()||
        origin.Obj().Type()!=origin||n.NumMethods()!=0||origin.NumMethods()!=0{return false}
    params,args:=origin.TypeParams(),typedIRCopyTypeArgs(n.TypeArgs())
    if len(args)==0||len(args)>16||typedIRParamLen(params)!=len(args)||typedIRParamLen(n.TypeParams())!=len(args){return false}
    for j,a:=range args{
        if a==nil{return false}
        scalar,ok:=types.Unalias(a).(*types.Basic)
        if !ok||!typedIRRecursiveCallableLeaf(scalar)||!types.Identical(scalar,types.Typ[scalar.Kind()])||
            params.At(j)!=n.TypeParams().At(j){return false}
    }
    // The exact checker TypeSpec, not a matching type spelling, owns
    // the generic origin and every declared type parameter object.
    declarations:=0
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type!=origin.Obj().Pkg(){continue}
        if pkg.Source.Info==nil||p.packageIDs[pkg.Source.Type]!=pkg.ID{return false}
        for _,file:=range pkg.Files{
            if file==0||int(file)>=len(p.Files){return false}
            fr:=p.Files[file]
            if fr.ID!=file||fr.Package!=pkg.ID||fr.AST==nil||len(fr.Source)==0||p.fileIDs[fr.AST]!=file{return false}
            checkedFiles:=0
            for _,checked:=range pkg.Source.Files{if checked==fr.AST{checkedFiles++}}
            if checkedFiles!=1{return false}
            for _,decl:=range fr.AST.Decls{
                gd,ok:=decl.(*ast.GenDecl);if !ok||gd.Tok!=token.TYPE{continue}
                for _,raw:=range gd.Specs{
                    spec,ok:=raw.(*ast.TypeSpec);if !ok||spec.Name==nil||pkg.Source.Info.Defs[spec.Name]!=origin.Obj(){continue}
                    if spec.Assign.IsValid()||spec.TypeParams==nil{return false}
                    if _,ok:=ast.Unparen(spec.Type).(*ast.FuncType);!ok{return false}
                    j:=0
                    for _,field:=range spec.TypeParams.List{for _,name:=range field.Names{
                        if j>=len(args)||pkg.Source.Info.Defs[name]!=params.At(j).Obj(){return false};j++
                    }}
                    if j!=len(args){return false};declarations++
                }
            }
        }
    }
    if declarations!=1{return false}
    concrete,err:=types.Instantiate(types.NewContext(),origin,args,true)
    if err!=nil||!types.Identical(concrete,n)||!types.Identical(concrete.Underlying(),n.Underlying()){return false}
    row:=p.Types[id]
    if row.ID!=id||row.Kind!=IRTypeNamed||row.Go!=n||row.Underlying!=m.signature||!r.signature(id){return false}
    count:=0
    for _,actual:=range p.Types[1:]{if actual.Go!=nil&&types.Identical(actual.Go,n){if actual.ID!=id{return false};count++}}
    if count!=1{return false}
    sigRow:=p.Types[m.signature]
    self:=false
    for _,group:=range [][]IRTypeID{sigRow.Params,sigRow.Results}{for _,child:=range group{if child==id{self=true}}}
    if !self{return false}
    // A concrete registered type must also occur in an actual emitted
    // frame's checked specialized signature. Raw template type arguments
    // are related to the concrete physical row through that same frame,
    // not by matching another instance with an equal callable ABI.
    for _,f:=range p.Functions{
        if f==nil||f.Closure!=0||f.Receiver!=0||f.Decl==nil||f.Instance==0||f.Symbol==0||
            int(f.Symbol)>=len(p.Symbols)||f.Signature==0||int(f.Signature)>=len(p.Types){continue}
        inst:=b.Graph.Instance(f.Instance);if inst==nil||inst.External||inst.InitOwner||inst.Origin==nil||inst.Signature==nil||
            inst.Package==nil||inst.Package.Type==nil||inst.Package.Info==nil||inst.Decl!=f.Decl||f.Body==nil||f.Body!=inst.Decl.Body||
            p.SourcePackage(f.Package)!=inst.Package||b.functions[f.Instance]!=f.Symbol||
            inst.Package.Info.Defs[inst.Decl.Name]!=inst.Origin{continue}
        sym:=p.Symbols[f.Symbol];physical:=p.Types[f.Signature]
        if sym.ID!=f.Symbol||sym.Object!=inst.Origin||sym.Kind!=IRSymbolFunc||sym.External||sym.Package!=f.Package||sym.Type!=f.Signature||
            physical.ID!=f.Signature||physical.Kind!=IRTypeSignature||physical.Go==nil||!types.Identical(physical.Go,inst.Signature)||
            !r.signature(f.Signature){continue}
        rawSig,ok:=inst.Origin.Type().(*types.Signature);if !ok{continue}
        valid,witness:=true,false
        for k,group:=range [][]IRTypeID{physical.Params,physical.Results}{
            raw,actual:=rawSig.Params(),inst.Signature.Params();if k==1{raw,actual=rawSig.Results(),inst.Signature.Results()}
            if len(group)!=raw.Len()||len(group)!=actual.Len(){valid=false;break}
            for j,child:=range group{
                checked,e:=b.Graph.ActualType(f.Instance,raw.At(j).Type())
                goType:=typedIRRecursiveCallableType(p,child)
                if e!=nil||goType==nil||!types.Identical(checked,actual.At(j).Type())||!types.Identical(checked,goType){valid=false;break}
                if child==id&&types.Identical(goType,n){witness=true}
            }
        }
        if valid&&witness{return true}
    }
    return false
}
func prepareTypedIRRecursiveCallables(p *IRProgram,b *typedIRInstanceBindings)(*typedIRRecursiveCallablePlan,error){
    members,err:=typedIRRecursiveCallableMembers(p);if err!=nil{return nil,err}
    members,reachable:=typedIRRecursiveCallableRootProjection(p,b,members);if len(members)==0{return nil,nil}
    fail:=func()(*typedIRRecursiveCallablePlan,error){return nil,fmt.Errorf("recursive named callable requires exact ordinary direct nominal SCC profile")}
    if b==nil||b.Program!=p||b.Graph==nil||p.Entry==0||len(p.TestRoots)!=0||p.archiveSource!=nil||p.manualPlan!=nil||
        p.ownedV7!=nil||p.IntBits!=64||p.GoSizes==nil||!typedIRChannelOrdinaryOwnership(p)||p.Compiler==nil{return fail()}
    if len(members)>32{return fail()}
    for _,pkg:=range p.Packages[1:]{if pkg.Source==nil||pkg.Source.Type==nil||len(pkg.Source.Type.Imports())!=0{return fail()}}
    r:=&typedIRRecursiveCallablePlan{p,b,members,map[IRTypeID]bool{}}
    for id,m:=range members{
        if m.named.TypeParams().Len()==0&&m.named.TypeArgs().Len()==0{
            if !typedIRRecursiveCallableSource(p,m.named)||!r.signature(id){return fail()}
        }else if !r.concreteGenericMember(id,m){return fail()}
    }
    for _,row:=range p.Types[1:]{
        // nil means inconsistent/unknown root geometry: retain the
        // previous conservative complete related-row validation.
        if reachable!=nil&&!reachable[row.ID]{continue}
        if r.relatedGo(row.Go,map[types.Type]bool{}){r.related[row.ID]=true}
    }
    for id:=range r.related{
        row:=p.Types[id];if r.leaf(id)||r.signature(id){continue}
        if row.Kind!=IRTypeTuple{return fail()}
        for _,field:=range row.Fields{if !r.leaf(field.Type){return fail()}}
    }
    for _,sym:=range p.Symbols[1:]{if r.related[sym.Type]&&sym.Kind==IRSymbolVar&&(sym.Global||sym.External){return fail()}}
    needFormation,formed:=map[IRClosureID]bool{},map[IRClosureID]int{}
    for _,f:=range p.Functions{
        if f==nil||f.ManualAdapter!=0||f.localResource!=nil{return fail()}
        if r.related[f.Signature]&&(f.Receiver!=0||f.InitOwner||f.RangeDeferOwner!=0||f.Closure==0&&len(f.Captures)!=0){return fail()}
        if !r.relatedCaptureFrame(f){return fail()}
        relatedClosure:=r.related[f.Signature]
        for _,id:=range f.Captures{if id==0||int(id)>=len(p.Symbols){return fail()};relatedClosure=relatedClosure||r.related[p.Symbols[id].Type]}
        if f.Closure!=0&&relatedClosure{
            if !r.literalFrame(f)||!r.signature(f.Signature)||needFormation[f.Closure]{return fail()}
            for _,id:=range f.Captures{if !r.leaf(p.Symbols[id].Type){return fail()}}
            needFormation[f.Closure]=true
        }
        for _,pl:=range f.Places[1:]{if r.related[pl.Type]&&pl.Kind!=IRPlaceSymbol&&pl.Kind!=IRPlaceBlank{return fail()}}
        for _,block:=range f.Blocks[1:]{
            for _,i:=range block.Instrs{
                switch i.Op{case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer:return fail()}
                related:=r.related[i.Type]||r.related[i.DeclaringReceiver]
                for _,v:=range append(append(append([]IRValueID(nil),i.Inputs...),i.Results...),i.Callee){
                    if v==0{continue};if int(v)>=len(f.Values)||f.Values[v].ID!=v{return fail()};related=related||r.related[f.Values[v].Type]
                }
                for _,pl:=range i.Places{if pl==0||int(pl)>=len(f.Places){return fail()};related=related||r.related[f.Places[pl].Type]}
                if i.Symbol!=0{if int(i.Symbol)>=len(p.Symbols){return fail()};related=related||r.related[p.Symbols[i.Symbol].Type]}
                if !related{continue}
                switch i.Op{
                case IRDeclare,IRZero,IRStore,IRTuple,IRExtract,IRIsNil:
                case IRLoad:if !r.relatedCapturedLoad(f,i){return fail()}
                case IRMakeClosure:
                    target,_,err:=typedIRWorkerLocalClosure(b,f,i)
                    if err!=nil||target==nil||!r.literalFrame(target)||!r.signature(i.Type)||!typedIRWorkerLocalCells(b,f){return fail()}
                    if r.directSelfRetainingCapture(f,i,target){return nil,fmt.Errorf("recursive named callable directly retains its own shared capture cell; cyclic reclamation is unsupported")}
                    formed[i.Closure]++
                case IRFuncRef:if _,_,err:=typedIRWorkerLocalFuncRef(b,f,i);err!=nil{return fail()}
                case IRConvert:if !r.convert(f,i){return fail()}
                case IRCall:if !r.call(f,i){return fail()}
                default:return fail()
                }
            }
        }
    }
    if len(formed)!=len(needFormation){return fail()}
    if !r.relatedSharedCallableWrites(){return nil,fmt.Errorf("recursive named callable shared capture writes require a proved capture-free source; cyclic reclamation is unsupported")}
    for id:=range needFormation{if formed[id]!=1{return fail()}}
    if (p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules)&&!r.readableLayoutOwnership(){return fail()}
    return r,nil
}
func(e irRustEmitter) recursiveCallableMember(id IRTypeID)bool{
    r:=e.recursiveCallables;if r==nil||r.program!=e.p{return false};_,ok:=r.members[id];return ok
}
func(e irRustEmitter) recursiveCallableCarrier(id IRTypeID)string{return fmt.Sprintf("crate::go_memory_types::RecursiveCallable_%d",id)}
func(e irRustEmitter) recursiveCallableModule()(string,error){
    r:=e.recursiveCallables;if r==nil{return "",nil}
    if r.program!=e.p{return "",fmt.Errorf("different recursive callable program")}
    fresh,err:=prepareTypedIRRecursiveCallables(e.p,r.bindings)
    if err!=nil||fresh==nil||len(fresh.members)!=len(r.members){return "",fmt.Errorf("different recursive callable proof")}
    ids:=make([]IRTypeID,0,len(r.members))
    for id,m:=range r.members{if fresh.members[id]!=m{return "",fmt.Errorf("different recursive callable member")};ids=append(ids,id)}
    sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
    var out strings.Builder
    for _,id:=range ids{
        m:=r.members[id];args,result,err:=e.callableABI(e.p.Types[m.signature]);if err!=nil{return "",err}
        name:=fmt.Sprintf("RecursiveCallable_%d",id);inner:="crate::go_callable::Func<"+args+", "+result+">"
        fmt.Fprintf(&out,"pub struct %s(%s);\n",name,inner)
        fmt.Fprintf(&out,"impl Clone for %s { fn clone(&self)->Self { Self(self.0.clone()) } }\n",name)
        fmt.Fprintf(&out,"impl Default for %s { fn default()->Self { Self(Default::default()) } }\n",name)
        fmt.Fprintf(&out,"impl std::ops::Deref for %s { type Target=%s; fn deref(&self)->&Self::Target { &self.0 } }\n",name,inner)
        fmt.Fprintf(&out,"impl %s { pub fn from_target(x:%s)->Self { Self(x) } pub fn target_clone(&self)->%s { self.0.clone() } }\n",name,inner,inner)
    }
    return out.String(),nil
}
func(e irRustEmitter) recursiveCallableConvert(i IRInstr)(string,bool,error){
    r:=e.recursiveCallables;if r==nil||e.fn==nil||len(i.Inputs)!=1||len(i.Results)!=1{return "",false,nil}
    from,err:=e.valueType(i.Inputs[0]);if err!=nil{return "",true,err};to,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
    left,right:=e.recursiveCallableMember(from),e.recursiveCallableMember(to)
    if !left&&!right{return "",false,nil}
    if !r.convert(e.fn,i){return "",true,fmt.Errorf("different checked recursive callable conversion")}
    x:=e.value(i.Inputs[0]);if from==to{x+=".clone()"}else{
        if left{x+=".target_clone()"}else{x+=".clone()"}
        if right{x=e.recursiveCallableCarrier(to)+"::from_target("+x+")"}
    }
    code,err:=e.callableAssign(i,x);return code,true,err
}
