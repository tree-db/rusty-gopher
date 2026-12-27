package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

// One original channel binding formed by its certified package
// initializer or by a unique pre-worker entry assignment, never
// subsequently reassigned or addressed. Only the synchronized channel
// header identity/queue is shared by generated workers.
type typedIRSharedChannelGlobal struct {
    symbol IRSymbolID
    initializer *IRFunction
    storePlace IRPlaceID
}

// Authenticate every actual startup root and transitive direct call.
// Until a genuine startup effect proof exists, no Go invocation,
// deferred/indirect/interface call, opaque native call or unknown
// operation can precede any certified one-time channel store.
func typedIRSharedChannelStartupNoWorkers(p *IRProgram)bool{return typedIRSharedChannelStartupNoWorkersMode(p,false)}
// This provisional no-worker fence admits the exact pure checked scalar
// complex operations only for the independently validated ordinary region.
func typedIRRegionStartupNoWorkers(p *IRProgram)bool{return typedIRSharedChannelStartupNoWorkersMode(p,true)}
func typedIRSharedChannelStartupNoWorkersMode(p *IRProgram,regionComplex bool)bool{
    return typedIRStartupNoWorkersWalk(p,regionComplex,nil,nil)
}

// Keep the old strict entry points unchanged. The separate ordinary
// region may supply an exact checked startup literal receipt, never a
// signature-derived target or general indirect-call permission.
func typedIRStartupNoWorkersWalk(p *IRProgram,regionComplex bool,literal typedIRStartupLiteralLookup,audit *typedIRRegionStartupWalkCensus)bool{
    if literal!=nil&&!regionComplex||audit!=nil&&literal==nil{return false}
    seen:=map[IRSymbolID]bool{}
    var visit func(*IRFunction)bool
    visit=func(f *IRFunction)bool{
        if f==nil||f.Symbol==0||p.Function(f.Symbol)!=f||len(f.Blocks)<2||
            f.ManualAdapter!=0||f.localResource!=nil{return false}
        if seen[f.Symbol]{return true};seen[f.Symbol]=true
        if audit!=nil&&!audit.recordFrame(f){return false}
        for _,block:=range f.Blocks[1:]{
            if audit!=nil&&!audit.recordBlock(f,block){return false}
            switch block.Term.Kind{
            case IRJump,IRBranch,IRReturn,IRUnreachable:
            default:return false
            }
            for j,op:=range block.Instrs{
                if op.Op==IRMakeClosure||op.Op==IRCall&&op.Callee!=0{
                    if literal==nil{return false}
                    target:=literal(f,block.ID,j,op)
                    if target==nil||p.Function(target.Symbol)!=target||target.Closure==0||target.Receiver!=0||target.InitOwner||
                        len(target.Captures)+len(target.CapturedCells)!=0||len(target.Results)==0{return false}
                    if op.Op==IRMakeClosure{
                        if op.Symbol!=target.Symbol||op.Closure!=target.Closure||len(op.Inputs)+len(op.Places)!=0||len(op.Results)!=1{return false}
                    }else if op.Symbol!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||len(op.Results)!=len(target.Results){return false}
                    if audit!=nil&&!audit.recordTarget(f,block.ID,j,target){return false}
                    if !visit(target){return false}
                    continue
                }
                switch op.Op{
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRUnary,IRBinary,IRConvert,
                    IRTuple,IRExtract,IRAddress,IRSliceView,IRAppend,IRCopy,IRLen,IRCap,
                    IRMake,IRNew,IRBox,IRTypeAssert,IRComposite,IRMapLookup,IRDelete,
                    IRClear,IRIsNil,IRRangeInit,IRRangeNext:
                    // Checked ordinary local/storage work has no invocation.
                case IRCall:
                    if op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||op.Callee!=0||op.Closure!=0||
                        op.Receiver!=IRReceiverNone{return false}
                    s:=p.Symbols[op.Symbol]
                    if s.Kind==IRSymbolBuiltin{
                        if s.Object!=types.Universe.Lookup(s.Name){return false}
                        switch s.Name{
                        case "print","println","panic","close","min","max":
                        case "complex","real","imag":
                            if !regionComplex{return false}
                            check:=irRustEmitter{p:p,fn:f,complexScalars:true}
                            if _,err:=check.complexBuiltin(op,s);err!=nil{return false}
                        default:return false
                        }
                    }else{
                        target:=p.Function(op.Symbol)
                        if s.Kind!=IRSymbolFunc||s.External||target==nil||target.Receiver!=0||target.Instance!=op.Instance{return false}
                        if audit!=nil&&!audit.recordTarget(f,block.ID,j,target){return false}
                        if !visit(target){return false}
                    }
                default:return false
                }
            }
        }
        return true
    }
    for _,pkg:=range p.Packages[1:]{
        if len(pkg.InitOrder)!=0&&pkg.InitFunction==0{return false}
        if pkg.InitFunction!=0{
            if audit!=nil{audit.roots=append(audit.roots,pkg.InitFunction)}
            if !visit(p.Function(pkg.InitFunction)){return false}
        }
        for _,id:=range pkg.InitFuncs{
            if audit!=nil{audit.roots=append(audit.roots,id)}
            if !visit(p.Function(id)){return false}
        }
    }
    return true
}

func typedIRProveSharedChannelGlobal(p *IRProgram,id IRSymbolID)(typedIRSharedChannelGlobal,bool){
    var bad typedIRSharedChannelGlobal
    if p==nil||id==0||int(id)>=len(p.Symbols){return bad,false}
    s:=p.Symbols[id]
    if !s.Global||s.External||s.Kind!=IRSymbolVar||s.Package==0||int(s.Package)>=len(p.Packages)||
        s.Type==0||int(s.Type)>=len(p.Types)||p.Types[s.Type].Go==nil{return bad,false}
    symbol,ok:=s.Object.(*types.Var)
    channel,channelOK:=p.Types[s.Type].Go.Underlying().(*types.Chan)
    if !ok||symbol==nil||!channelOK||!types.Identical(symbol.Type(),p.Types[s.Type].Go)||
        !typedIRThreadValue(channel.Elem(),map[types.Type]bool{})||p.IntBits!=64||
        !typedIRConcurrentSelectScope(p)||!typedIRSharedChannelStartupNoWorkers(p){return bad,false}
    pkg:=p.Packages[s.Package]
    source:=pkg.Source
    if source==nil||source.Type==nil||source.Info==nil||symbol.Pkg()!=source.Type||
        symbol.Parent()!=source.Type.Scope()||source.Type.Scope().Lookup(symbol.Name())!=symbol{return bad,false}
    selected:=0
    for _,g:=range pkg.Globals{if g==id{selected++}}
    if selected!=1||len(pkg.InitOrder)!=len(source.Info.InitOrder){return bad,false}
    for j,entry:=range pkg.InitOrder{if entry!=source.Info.InitOrder[j]{return bad,false}}
    var call *ast.CallExpr
    var initialExpr ast.Expr
    zeroDeclaration:=false
    declarations:=0
    for _,fid:=range pkg.Files{
        if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST==nil||p.Files[fid].Package!=s.Package{return bad,false}
        for _,decl:=range p.Files[fid].AST.Decls{
            g,ok:=decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
            for _,spec:=range g.Specs{
                v,ok:=spec.(*ast.ValueSpec);if !ok{continue}
                for _,name:=range v.Names{
                    if source.Info.Defs[name]!=symbol{continue}
                    declarations++
                    if len(v.Names)!=1{return bad,false}
                    if len(v.Values)==0{
                        if v.Type==nil{return bad,false}
                        declared,known:=source.Info.Types[v.Type]
                        if !known||!declared.IsType()||declared.Type==nil||!types.Identical(declared.Type,symbol.Type()){return bad,false}
                        zeroDeclaration=true
                        continue
                    }
                    if len(v.Values)!=1{return bad,false}
                    initialExpr=v.Values[0]
                    call,_=ast.Unparen(initialExpr).(*ast.CallExpr)
                }
            }
        }
    }
    if declarations!=1{return bad,false}
    var initializer *IRFunction
    var storeNode ast.Node
    var entryLHS *ast.Ident
    if zeroDeclaration{
        if initialExpr!=nil||call!=nil{return bad,false}
        owner,assignment,maker,lhs,proved:=typedIRSharedChannelEntryFormation(p,source,symbol,s.Package)
        if !proved{return bad,false}
        initializer,storeNode,call,entryLHS=owner,assignment,maker,lhs
    }else{
        if pkg.InitFunction==0||initialExpr==nil{return bad,false}
        initializer=p.Function(pkg.InitFunction)
        if initializer==nil||!initializer.InitOwner||initializer.Package!=s.Package||initializer.Decl!=nil||
            initializer.ManualAdapter!=0||initializer.localResource!=nil{return bad,false}
        storeNode=initialExpr
    }
    if call==nil||call.Ellipsis.IsValid()||len(call.Args)<1||len(call.Args)>2{return bad,false}
    fun,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if !ok||source.Info.Uses[fun]!=types.Universe.Lookup("make"){return bad,false}
    result,known:=source.Info.Types[call]
    if !known||result.Type==nil||!types.Identical(result.Type,symbol.Type()){return bad,false}
    if len(call.Args)==2{
        capacity,known:=source.Info.Types[ast.Unparen(call.Args[1])]
        if !known||capacity.Value==nil||capacity.Value.Kind()!=constant.Int||constant.Sign(capacity.Value)<0{return bad,false}
    }
    makeSpan,storeSpan:=p.SpanNode(call),p.SpanNode(storeNode)
    if makeSpan.File==0||storeSpan.File!=makeSpan.File{return bad,false}
    initRows:=0
    for _,entry:=range pkg.InitOrder{
        if entry==nil||entry.Rhs==nil{return bad,false}
        for _,v:=range entry.Lhs{
            if v!=symbol{continue}
            if zeroDeclaration||len(entry.Lhs)!=1||entry.Rhs!=initialExpr{return bad,false}
            initRows++
        }
    }
    if (!zeroDeclaration&&initRows!=1)||(zeroDeclaration&&initRows!=0){return bad,false}
    // Complete checker-use census: one exact entry LHS if applicable,
    // otherwise no source writes at all; every other use is read-only.
    entryWrites:=0
    for _,owner:=range p.Packages[1:]{
        if owner.Source==nil||owner.Source.Info==nil{return bad,false}
        for use,obj:=range owner.Source.Info.Uses{
            if obj!=symbol{continue}
            if owner.Source!=source{return bad,false}
            if entryLHS!=nil&&use==entryLHS{entryWrites++;continue}
            var parents map[ast.Node]ast.Node
            for _,file:=range source.Files{
                if file.Pos()<=use.Pos()&&use.End()<=file.End(){
                    if parents!=nil{return bad,false}
                    parents=parentNodes(file)
                }
            }
            if parents==nil||!typedIRGoCaptureRead(source,parents,use){return bad,false}
        }
    }
    if (entryLHS==nil&&entryWrites!=0)||(entryLHS!=nil&&entryWrites!=1){return bad,false}
    // Independent final checked IR census. No root address, indirect
    // storage observation, unknown root operation or worker-side write.
    var storePlace IRPlaceID
    stores:=0
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)<2{return bad,false}
        for _,pl:=range f.Places[1:]{
            if pl.Symbol==id&&(pl.Kind!=IRPlaceSymbol||pl.Type!=s.Type||pl.Parent!=0||pl.Base!=0||pl.Index!=0){return bad,false}
        }
        for _,block:=range f.Blocks[1:]{
            for at,op:=range block.Instrs{
                if op.Symbol==id{return bad,false}
                for _,place:=range op.Places{
                    if !irGoCaptureRoot(f,place,id){continue}
                    if place==0||int(place)>=len(f.Places)||f.Places[place].Kind!=IRPlaceSymbol||
                        f.Places[place].Symbol!=id||f.Places[place].Type!=s.Type||len(op.Places)!=1{return bad,false}
                    switch op.Op{
                    case IRLoad:
                        if len(op.Inputs)!=0||len(op.Results)!=1||op.Results[0]==0||
                            int(op.Results[0])>=len(f.Values)||f.Values[op.Results[0]].Type!=s.Type{return bad,false}
                    case IRStore:
                        if f!=initializer||op.Span!=storeSpan||len(op.Inputs)!=1||len(op.Results)!=0||
                            op.Inputs[0]==0||int(op.Inputs[0])>=len(f.Values)||f.Values[op.Inputs[0]].Type!=s.Type{return bad,false}
                        defCount,makerAt:=0,-1
                        for k,maker:=range block.Instrs[:at]{
                            for _,v:=range maker.Results{
                                if v!=op.Inputs[0]{continue}
                                if maker.Op!=IRMake||maker.Span!=makeSpan||maker.Type!=s.Type||len(maker.Results)!=1||
                                    len(maker.Inputs)!=len(call.Args)-1||maker.Symbol==0||int(maker.Symbol)>=len(p.Symbols)||
                                    p.Symbols[maker.Symbol].Object!=types.Universe.Lookup("make"){return bad,false}
                                defCount++;makerAt=k
                            }
                        }
                        if defCount!=1{return bad,false}
                        if entryLHS!=nil&&!typedIRSharedChannelEntryPrefix(p,f,block,at,makerAt,id,op.Inputs[0]){return bad,false}
                        stores++;storePlace=place
                    default:return bad,false
                    }
                }
            }
        }
    }
    if stores!=1||storePlace==0{return bad,false}
    return typedIRSharedChannelGlobal{symbol:id,initializer:initializer,storePlace:storePlace},true
}

func typedIRSharedChannelGlobalPlace(p *IRProgram,f *IRFunction,id IRPlaceID)(typedIRSharedChannelGlobal,bool){
    if p==nil||f==nil||id==0||int(id)>=len(f.Places){return typedIRSharedChannelGlobal{},false}
    place:=f.Places[id]
    if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Type!=p.Symbols[place.Symbol].Type||place.Parent!=0||place.Base!=0||place.Index!=0{
        return typedIRSharedChannelGlobal{},false
    }
    return typedIRProveSharedChannelGlobal(p,place.Symbol)
}
