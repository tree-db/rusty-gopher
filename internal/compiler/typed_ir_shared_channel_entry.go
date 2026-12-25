package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
)

// A separate one-time entry formation: the source variable is nil
// before entry; only its single checked entry store may install the
// synchronized channel identity. No shared mutable header is granted.
func typedIRSharedChannelEntryFormation(p *IRProgram,source *Package,symbol *types.Var,pk IRPackageID)(*IRFunction,*ast.AssignStmt,*ast.CallExpr,*ast.Ident,bool){
    bad:=func()(*IRFunction,*ast.AssignStmt,*ast.CallExpr,*ast.Ident,bool){return nil,nil,nil,nil,false}
    if p==nil||source==nil||source.Info==nil||source.Type==nil||symbol==nil{return bad()}
    entry:=p.Function(p.Entry)
    if entry==nil||entry.Symbol!=p.Entry||entry.Symbol==0||int(entry.Symbol)>=len(p.Symbols)||
        entry.Package!=pk||entry.Decl==nil||entry.Decl.Name==nil||entry.Decl.Recv!=nil||
        entry.Body==nil||entry.Body!=entry.Decl.Body||entry.InitOwner||entry.Closure!=0||
        entry.Receiver!=0||len(entry.Params)!=0||len(entry.Results)!=0||entry.ManualAdapter!=0||
        entry.localResource!=nil||entry.Entry==0||int(entry.Entry)>=len(entry.Blocks){return bad()}
    origin,ok:=source.Info.Defs[entry.Decl.Name].(*types.Func)
    if !ok||origin==nil||origin.Pkg()!=source.Type||origin.Origin()!=origin||
        p.Symbols[entry.Symbol].Object!=origin||p.Symbols[entry.Symbol].External{return bad()}
    sig,ok:=origin.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Params().Len()!=0||sig.Results().Len()!=0||sig.Variadic(){return bad()}
    for _,owner:=range p.Packages[1:]{
        if owner.Source==nil||owner.Source.Info==nil{return bad()}
        for _,obj:=range owner.Source.Info.Uses{if obj==origin{return bad()}}
    }
    // Source main is executed once by the generated process entry, not
    // callable/reentrant from any actual checked body. Rejoin the final
    // concrete operation graph as a separate fence.
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)<2{return bad()}
        for _,block:=range f.Blocks[1:]{
            for _,op:=range block.Instrs{if op.Symbol==entry.Symbol{return bad()}}
        }
    }
    var assignment *ast.AssignStmt
    var lhs *ast.Ident
    var makeCall *ast.CallExpr
    for _,stmt:=range entry.Body.List{
        a,ok:=stmt.(*ast.AssignStmt);if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{continue}
        id,ok:=ast.Unparen(a.Lhs[0]).(*ast.Ident);if !ok||source.Info.Uses[id]!=symbol{continue}
        if assignment!=nil{return bad()}
        call,ok:=ast.Unparen(a.Rhs[0]).(*ast.CallExpr);if !ok{return bad()}
        assignment,lhs,makeCall=a,id,call
    }
    if assignment==nil||lhs==nil||makeCall==nil{return bad()}
    return entry,assignment,makeCall,lhs,true
}

func typedIRSharedChannelEntryLocal(p *IRProgram,f *IRFunction,id IRSymbolID)bool{
    if p==nil||f==nil||id==0||int(id)>=len(p.Symbols){return false}
    s:=p.Symbols[id]
    if s.Global||s.External||s.Kind!=IRSymbolVar{return false}
    count:=0
    for _,local:=range f.Locals{if local==id{count++}}
    return count==1
}

func typedIRSharedChannelEntryRoot(p *IRProgram,f *IRFunction,place IRPlaceID)(IRSymbolID,bool){
    if p==nil||f==nil||place==0||int(place)>=len(f.Places){return 0,false}
    pl:=f.Places[place]
    if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(p.Symbols)||
        pl.Parent!=0||pl.Base!=0||pl.Index!=0||pl.Type!=p.Symbols[pl.Symbol].Type{return 0,false}
    return pl.Symbol,true
}

// The actual one-time store must be in the entry block before any
// possible worker, callback, deferred operation or user call. All
// earlier effects are limited to sampled pure values and local root
// formation/reads; no prior global write or second allocation. No
// predecessor may enter the entry block, so the store both dominates
// every later reachable effect and cannot execute a second time.
func typedIRSharedChannelEntryPrefix(p *IRProgram,f *IRFunction,block IRBlock,storeAt,makeAt int,id IRSymbolID,value IRValueID)bool{
    if p==nil||f==nil||f.Symbol!=p.Entry||f.Entry==0||block.ID!=f.Entry||
        storeAt<=makeAt||makeAt<0||storeAt>=len(block.Instrs)||value==0{return false}
    for _,b:=range f.Blocks[1:]{
        for _,target:=range b.Term.Targets{if target==f.Entry{return false}}
        for _,v:=range b.Term.Inputs{if v==value{return false}}
        for at,op:=range b.Instrs{
            for _,v:=range op.Inputs{
                if v==value&&(b.ID!=block.ID||at!=storeAt){return false}
            }
            if op.Callee==value{return false}
        }
    }
    for _,pl:=range f.Places[1:]{if pl.Base==value||pl.Index==value{return false}}
    for at,op:=range block.Instrs[:storeAt]{
        switch op.Op{
        case IRConst,IRZero,IRUnary,IRBinary,IRConvert,IRIsNil,IRTuple,IRExtract:
            // Existing verified pure value operations.
        case IRMake:
            if at!=makeAt{return false}
        case IRDeclare:
            if !typedIRSharedChannelEntryLocal(p,f,op.Symbol){return false}
        case IRLoad,IRStore:
            if len(op.Places)!=1{return false}
            root,ok:=typedIRSharedChannelEntryRoot(p,f,op.Places[0])
            if !ok{return false}
            if op.Op==IRLoad&&root==id{continue}
            if !typedIRSharedChannelEntryLocal(p,f,root){return false}
        default:return false
        }
    }
    return true
}
