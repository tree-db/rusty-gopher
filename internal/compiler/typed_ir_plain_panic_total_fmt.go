package compiler

import(
    "go/ast"
    "go/constant"
    "go/types"
    "reflect"
)

// This is a distinct whole-import receipt for independently total
// per-site formatting. A direct numeric formatter, a closed native
// error family and a separately sealed nested total value method are
// not a general fmt callback or unwind permission.
func typedIRPlainPanicTotalFmtLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    return typedIRPlainPanicTotalFmtLeafMode(p,q,source,imported,false)||
        typedIRPlainPanicTotalFmtLeafMode(p,q,source,imported,true)
}

// A mode is a complete import receipt. Never accept a partial mix of
// unrelated leaf proofs that individually omit different source sites.
func typedIRPlainPanicTotalFmtLeafMode(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package,terminalMixed bool)bool{
    if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||
        imported.Path()!="fmt"||!imported.Complete()||!q.ownsStandardImport(source,imported)||
        q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil{return false}
    actual,err:=q.actualStockPackage("fmt")
    if err!=nil||actual!=imported{return false}
    origin,ok:=imported.Scope().Lookup("Sprintf").(*types.Func)
    if !ok||origin==nil||origin.Origin()!=origin||origin.Pkg()!=imported{return false}
    sig,_:=origin.Type().(*types.Signature)
    if !irStdSignature(sig,true,[]types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())},[]types.Type{types.Typ[types.String]}){return false}
    b:=q.familyBindings
    active:=false
    var families *typedIRDirectFamilies
    for _,f:=range p.Functions{
        src,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
        if src==nil||src.Type==nil||src.Info==nil||inst==nil{return false}
        calls:=map[*ast.CallExpr]*ast.Ident{}
        uses:=map[*ast.Ident]bool{}
        for _,root:=range roots{
            if root==nil{continue}
            ast.Inspect(root,func(n ast.Node)bool{
                switch x:=n.(type){
                case *ast.CallExpr:
                    var id *ast.Ident
                    switch callee:=ast.Unparen(x.Fun).(type){case *ast.Ident:id=callee;case *ast.SelectorExpr:id=callee.Sel}
                    if id==nil||src.Info.Uses[id]!=origin{return true}
                    owner,_:=typedIRMethodSiteSourceOwner(b,f,x)
                    if owner==src{calls[x]=id}
                case *ast.Ident:
                    obj:=src.Info.Uses[x]
                    if obj==nil||obj.Pkg()!=imported{return true}
                    owner,_:=typedIRMethodSiteSourceOwner(b,f,x)
                    if owner==src{uses[x]=true}
                }
                return true
            })
        }
        if len(calls)!=len(uses){return false}
        for call,id:=range calls{if !uses[id]||call.Ellipsis.IsValid()||len(call.Args)<1||!terminalMixed&&len(call.Args)<2{return false}}
        for _,place:=range f.Places[1:]{
            if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols){
                obj:=p.Symbols[place.Symbol].Object
                if obj!=nil&&obj.Pkg()==imported{return false}
            }
        }
        seen:=map[*ast.CallExpr]bool{}
        var d *typedIRFmtDomain
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if obj==nil||obj.Pkg()!=imported{continue}
            if obj!=origin||i.Op!=IRCall||len(i.Inputs)!=2||len(i.Results)!=1||
                q.stock.checkExternalInstance(i)!=nil{return false}
            var call *ast.CallExpr
            for candidate:=range calls{
                if p.SpanNode(candidate)==i.Span{if call!=nil{return false};call=candidate}
            }
            if call==nil||seen[call]||!q.ownsStandardImport(src.Type,imported){return false}
            ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
            if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=origin||ref.Instance==0||ref.Instance!=i.Instance||
                ref.Signature==nil||!types.Identical(ref.Signature,sig)||b.functions[ref.Instance]!=i.Symbol{return false}
            callee:=b.Graph.Instance(ref.Instance)
            sym:=p.Symbols[i.Symbol]
            if callee==nil||callee.Origin!=origin||!callee.External||callee.InitOwner||callee.Decl!=nil||
                callee.Package!=nil||callee.Manual!=nil||callee.LocalResource!=nil||len(callee.Args)!=0||
                callee.Signature==nil||!types.Identical(callee.Signature,sig)||sym.ID!=i.Symbol||sym.Object!=origin||
                sym.Kind!=IRSymbolFunc||!sym.External||!sym.Global||sym.Package!=0||
                p.symbolIDs[origin]!=i.Symbol||p.Function(i.Symbol)!=nil||sym.Type!=i.Type||
                i.Type==0||int(i.Type)>=len(p.Types)||!types.Identical(p.Types[i.Type].Go,sig)||
                !reflect.DeepEqual(i,IRInstr{Op:IRCall,Symbol:i.Symbol,Instance:i.Instance,Type:i.Type,
                    Span:p.SpanNode(call),Inputs:i.Inputs,Results:i.Results}){return false}
            plan,err:=q.standardInterfaceCall(i.Symbol)
            if err!=nil||plan==nil||plan.kind!=typedIRStdSprintf{return false}
            if d==nil{d,err=q.nativeFmtDomainCensus(f);if err!=nil||d==nil{return false}}
            d.plan=plan
            if terminalMixed{
                if !typedIRPlainPanicTerminalMixedFmtSite(p,q,d,src,f,block,j,i,call){return false}
            }else if !typedIRPlainPanicTotalFmtSite(p,q,d,src,f,block,j,i,call,&families){return false}
            seen[call]=true
            if src.Type==source{active=true}
        }}
        if len(seen)!=len(calls){return false}
    }
    return active
}

func typedIRPlainPanicTotalFmtBareVerbs(format string,count int)[]byte{
    if count<1||count>16||len(format)>4096{return nil}
    var verbs []byte
    for i:=0;i<len(format);i++{
        if format[i]!='%'{continue}
        i++;if i>=len(format){return nil}
        if format[i]=='%'{continue}
        if format[i]!='d'&&format[i]!='v'{return nil}
        verbs=append(verbs,format[i])
    }
    if len(verbs)!=count{return nil}
    return verbs
}

func typedIRPlainPanicTotalFmtSite(p *IRProgram,q *typedIRInterfacePlanner,d *typedIRFmtDomain,src *Package,
    f *IRFunction,block IRBlock,at int,call IRInstr,node *ast.CallExpr,families **typedIRDirectFamilies)bool{
    if p==nil||q==nil||d==nil||src==nil||src.Info==nil||f==nil||node==nil||families==nil||
        len(node.Args)<2||len(node.Args)>17||len(call.Inputs)!=2||len(call.Results)!=1{return false}
    formatLiteral,ok:=ast.Unparen(node.Args[0]).(*ast.BasicLit)
    if !ok{return false}
    tv:=src.Info.Types[formatLiteral]
    if tv.Type==nil||tv.Value==nil||tv.Value.Kind()!=constant.String||
        !types.AssignableTo(tv.Type,types.Typ[types.String]){return false}
    format:=constant.StringVal(tv.Value)
    n:=len(node.Args)-1
    verbs:=typedIRPlainPanicTotalFmtBareVerbs(format,n)
    if len(verbs)!=n{return false}
    parsed,err:=parseTypedIRFmtMode(format,n,false)
    saved,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:call.Inputs[0],pack:call.Inputs[1],symbol:call.Symbol}]
    if err!=nil||!ok||!reflect.DeepEqual(parsed,saved){return false}
    specs:=make([]typedIRFmtSpec,n);next:=0
    for _,piece:=range parsed{
        if piece.index<0{continue}
        if next>=n||piece.index!=next||piece.spec.verb!=verbs[next]||piece.spec.flags!=0||
            piece.spec.width!=-1||piece.spec.precision!=-1{return false}
        specs[next]=piece.spec;next++
    }
    if next!=n{return false}
    actualFormat,err:=d.formatLiteral(call.Inputs[0],map[IRValueID]bool{})
    if err!=nil||actualFormat!=format{return false}
    packed,err:=d.packedValues(call.Inputs[1])
    if err!=nil||len(packed)!=n{return false}

    // The actual callArguments lowerer samples the original format and
    // all identifier operands before creating only required contextual
    // boxes and the one fresh variadic slice. A value already identical
    // to any enters the pack without a box; another runtime interface
    // uses an ordinary IRBox which explicitly reuses dynamic identity.
    // Count the boxes from checked source types, not mutable IR shape.
    anyType:=types.Universe.Lookup("any").Type()
    type operand struct{ident *ast.Ident;variable *types.Var;actual types.Type;boxed bool}
    operands:=make([]operand,n)
    boxes:=0
    for k:=range operands{
        ident,ok:=ast.Unparen(node.Args[k+1]).(*ast.Ident)
        if !ok{return false}
        variable,ok:=src.Info.Uses[ident].(*types.Var)
        if !ok||variable.Pkg()!=src.Type||variable.Parent()==src.Type.Scope()||variable.IsField(){return false}
        checked:=src.Info.TypeOf(ident)
        if checked==nil{return false}
        actual,err:=q.familyBindings.Graph.ActualType(f.Instance,checked)
        if err!=nil||actual==nil{return false}
        vt,err:=q.familyBindings.Graph.ActualType(f.Instance,variable.Type())
        if err!=nil||vt==nil||!types.Identical(vt,actual){return false}
        boxed:=!types.Identical(actual,anyType)
        if boxed{boxes++}
        operands[k]=operand{ident,variable,actual,boxed}
    }
    first:=at-n-boxes-2
    if first<0||at>=len(block.Instrs)||!reflect.DeepEqual(block.Instrs[at],call){return false}
    nextBox:=first+1+n
    formatID,packID:=call.Inputs[0],call.Inputs[1]
    result:=call.Results[0]
    validValue:=func(id IRValueID,want types.Type,span IRSpan)bool{
        if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||f.Values[id].Span!=span{return false}
        actual,err:=irInterfaceValueType(p,f,id)
        return err==nil&&actual!=nil&&types.Identical(actual,want)
    }
    stringType:=types.Typ[types.String]
    if !validValue(formatID,stringType,p.SpanNode(formatLiteral))||d.uses[formatID]!=1||
        !validValue(packID,types.NewSlice(anyType),call.Span)||d.uses[packID]!=1||
        !validValue(result,stringType,call.Span){return false}
    formatOp:=block.Instrs[first]
    if formatOp.Constant==nil||formatOp.Constant.Kind()!=constant.String||
        constant.StringVal(formatOp.Constant)!=format{return false}
    formatOp.Constant=nil
    if !reflect.DeepEqual(formatOp,IRInstr{Op:IRConst,Type:f.Values[formatID].Type,Span:p.SpanNode(formatLiteral),Results:[]IRValueID{formatID}}){return false}
    keys:=make([][]int,n)
    for k:=range keys{keys[k]=[]int{k}}
    if !reflect.DeepEqual(block.Instrs[at-1],IRInstr{Op:IRComposite,Type:f.Values[packID].Type,Span:call.Span,
        Inputs:packed,Results:[]IRValueID{packID},CompositeKeys:keys,Index:n}){return false}

    slots:=map[IRSymbolID]bool{}
    for k,boxID:=range packed{
        operand:=operands[k]
        ident,variable,actual:=operand.ident,operand.variable,operand.actual
        load:=block.Instrs[first+1+k]
        if len(load.Results)!=1||len(load.Places)!=1{return false}
        sample,pid:=load.Results[0],load.Places[0]
        if !validValue(sample,actual,p.SpanNode(ident))||d.uses[sample]!=1||
            !reflect.DeepEqual(load,IRInstr{Op:IRLoad,Type:f.Values[sample].Type,Span:p.SpanNode(ident),
                Results:[]IRValueID{sample},Places:[]IRPlaceID{pid}})||
            pid==0||int(pid)>=len(f.Places){return false}
        if operand.boxed{
            if nextBox>=at-1||!validValue(boxID,anyType,call.Span)||d.uses[boxID]!=1||
                !reflect.DeepEqual(block.Instrs[nextBox],IRInstr{Op:IRBox,Type:f.Values[boxID].Type,Span:call.Span,
                    Results:[]IRValueID{boxID},Inputs:[]IRValueID{sample}}){return false}
            nextBox++
        }else if boxID!=sample||!types.Identical(actual,anyType){return false}
        slot:=q.familyBindings.locals[f.Instance][variable]
        if slot==0||int(slot)>=len(p.Symbols){return false}
        sym,pl:=p.Symbols[slot],f.Places[pid]
        if sym.ID!=slot||sym.Object!=variable||sym.Kind!=IRSymbolVar||sym.Package!=f.Package||
            sym.Global||sym.External||sym.Type!=f.Values[sample].Type||
            pl.ID!=pid||pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Type!=sym.Type||
            pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0||pl.Span!=p.SpanNode(ident){return false}
        formal:=slot==f.Receiver
        for _,id:=range f.Params{if id==slot{formal=true}}
        if !d.locals[slot]&&!formal||d.escaped[slot]&&!formal{return false}
        for _,id:=range f.Captures{if id==slot{return false}}
        for _,id:=range f.CapturedCells{if id==slot{return false}}
        slots[slot]=true
        proof,err:=q.Box(actual,anyType)
        if err!=nil||proof==nil||proof.Nil{return false}
        spec:=specs[k];d.spec=&spec
        switch spec.verb{
        case 'd':
            if iface,isInterface:=typedIRRuntimeInterface(actual);isInterface{
                // A flow-insensitive family of a cross-block Load still
                // includes its initial nil. Rejoin the exact checked
                // short-declaration result only after every actual load
                // visit is proved assigned and the private source/storage
                // census succeeds. The ordinary formatter d.value below
                // independently authenticates its actual dynamic family.
                if iface.NumMethods()!=0||formal||!proof.ReuseDynamic||proof.Dynamic!=nil||
                    !d.checkedInterfaceLocalAssignment(sample,slot)||len(d.writes[slot])!=1{return false}
                if *families==nil{*families=prepareTypedIRDirectFamilies(q)}
                familyOwner:=(*families).functions[f]
                if familyOwner==nil{return false}
                facts:=(*families).value(familyOwner,d.writes[slot][0])
                if len(facts)==0{return false}
                for atom:=range facts{
                    if atom!=(typedIRDirectAtom{kind:directFamilyConcrete,typ:atom.typ})||
                        atom.typ==0||int(atom.typ)>=len(p.Types)||
                        !typedIRPlainPanicClosedDecimalConcrete(p.Types[atom.typ].Go){return false}
                }
            }else{
                if proof.ReuseDynamic||proof.Dynamic==nil||!types.Identical(proof.Dynamic.Go,actual){return false}
                if !typedIRFmtSignedDecimalIntSliceSpec(&spec,actual){
                    basic,ok:=types.Unalias(actual).Underlying().(*types.Basic)
                    if !ok||basic.Kind()==types.Uintptr||basic.Info()&types.IsInteger==0||
                        basic.Info()&types.IsUntyped!=0||d.methodTextFmt(){return false}
                }
            }
        case 'v':
            if types.Identical(actual,types.Universe.Lookup("error").Type()){
                if !proof.ReuseDynamic||proof.Dynamic!=nil{return false}
                if *families==nil{*families=prepareTypedIRDirectFamilies(q)}
                familyOwner:=(*families).functions[f]
                if familyOwner==nil{return false}
                facts:=(*families).value(familyOwner,boxID)
                if len(facts)==0{return false}
                for atom:=range facts{
                    if atom!=(typedIRDirectAtom{kind:directFamilyNil})&&atom!=(typedIRDirectAtom{kind:directFamilyNativeError}){return false}
                }
            }else{
                if proof.ReuseDynamic||proof.Dynamic==nil||!types.Identical(proof.Dynamic.Go,actual)||
                    !typedIRPlainPanicNestedTotalAggregate(p,q,proof.Dynamic){return false}
            }
        default:return false
        }
        if err:=d.value(boxID);err!=nil{return false}
    }
    if nextBox!=at-1{return false}
    d.spec=nil
    // Canonical local loads are not an arbitrary escaped or same-block
    // mutable slot grant. Parameters/receiver have a separate actual
    // address/capture exclusion because the fmt census marks them
    // escaped conservatively even when copied and never addressed.
    for _,body:=range f.Blocks[1:]{for _,op:=range body.Instrs{
        switch op.Op{
        case IRAddress,IRMakeClosure,IRDefer:
        case IRStore,IRDeclare,IRZero:if body.ID!=block.ID{continue}
        default:continue
        }
        if slots[op.Symbol]{return false}
        for _,id:=range op.Places{
            seen:=map[IRPlaceID]bool{}
            for id!=0{
                if int(id)>=len(f.Places)||seen[id]{return false}
                seen[id]=true
                pl:=f.Places[id]
                if slots[pl.Symbol]{return false}
                id=pl.Parent
            }
        }
    }}
    return true
}

// The new closed dynamic decimal family admits only predeclared
// integral values or the separately proved exact unnamed []int
// aggregate. No named callback, nil, formal, pointer, nested or
// unknown family atom becomes a no-unwind leaf.
func typedIRPlainPanicClosedDecimalConcrete(t types.Type)bool{
    if typedIRFmtSignedDecimalIntSlice(t){return true}
    if t==nil{return false}
    basic,ok:=types.Unalias(t).(*types.Basic)
    return ok&&basic.Kind()!=types.Uintptr&&basic.Info()&types.IsInteger!=0&&basic.Info()&types.IsUntyped==0
}

// Only the already admitted concrete aggregate whose visible child
// has the exact live nested-total lookup receipt. No arbitrary
// implicit formatter callback receives no-unwind authority.
func typedIRPlainPanicNestedTotalAggregate(p *IRProgram,q *typedIRInterfacePlanner,root *typedIRDynamicType)bool{
    if p==nil||q==nil||root==nil||!q.fmtNestedRoots[root.ID]{return false}
    var elem types.Type
    switch t:=root.Go.Underlying().(type){
    case *types.Array:elem=t.Elem()
    case *types.Slice:elem=t.Elem()
    default:return false
    }
    child:=q.fmtConcreteAlready(elem)
    if child==nil{return false}
    key:=q.fmtNestedMethods[child.ID]
    if key==0{return false}
    count:=0
    for j:=range child.Methods{
        method:=&child.Methods[j]
        if method.ID!=key{continue}
        f:=p.Function(q.methodSymbols[method.Selection])
        if f==nil||!typedIRFmtNestedLookupPhysical(p,q,child,method,f){return false}
        count++
    }
    return count==1
}
