package compiler

// Independently checked primitive slice read and imported error-value
// source observation for the disposable ordinary root-cut IR profile.
// Neither operation installs an ordinary provider, package startup or
// a runtime error identity.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchiveRootCutErrorDeclaration struct{
    Package string `json:"package"`
    Name string `json:"name"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    Start int `json:"go_start"`
    End int `json:"go_end"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    Type string `json:"go_type"`
}
type typedIRArchiveRootCutErrorSource struct{
    expr *ast.SelectorExpr
    object *types.Var
    declaration typedIRArchiveRootCutErrorDeclaration
}

type typedIRArchiveRootCutReadIndexRow struct{
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Place IRPlaceID `json:"place"`
    Base IRValueID `json:"base"`
    Index IRValueID `json:"index"`
    Value IRValueID `json:"value"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
}
type typedIRArchiveRootCutErrorReadRow struct{
    Declaration typedIRArchiveRootCutErrorDeclaration `json:"declaration"`
    Span typedIRArchiveLocalIRSpan `json:"span"`
    Place IRPlaceID `json:"place"`
    Symbol IRSymbolID `json:"symbol"`
    Value IRValueID `json:"value"`
    Block IRBlockID `json:"block"`
    Instruction int `json:"instruction"`
}

func typedIRArchiveRootCutParents(root ast.Node)map[ast.Node]ast.Node{
    parents:=map[ast.Node]ast.Node{}
    if root==nil{return parents}
    stack:=[]ast.Node{}
    ast.Inspect(root,func(n ast.Node)bool{
        if n==nil{stack=stack[:len(stack)-1];return true}
        if len(stack)>0{parents[n]=stack[len(stack)-1]}
        stack=append(stack,n)
        return true
    })
    return parents
}

// This is deliberately only a direct sampled RHS or direct return,
// not an index write, address, escape, arbitrary nested location or
// a package-global error load used in arbitrary control.
func typedIRArchiveRootCutDirectReadSource(expr ast.Expr,parents map[ast.Node]ast.Node,returnOnly bool)bool{
    if expr==nil{return false}
    node:=ast.Node(expr)
    for {
        parent,ok:=parents[node].(*ast.ParenExpr)
        if !ok{break};if parent.X!=node{return false};node=parent
    }
    switch p:=parents[node].(type){
    case *ast.ReturnStmt:
        for _,v:=range p.Results{if ast.Node(v)==node{return true}}
    case *ast.AssignStmt:
        if returnOnly||p.Tok!=token.ASSIGN&&p.Tok!=token.DEFINE{return false}
        for _,v:=range p.Rhs{if ast.Node(v)==node{return true}}
    }
    return false
}
func typedIRArchiveRootCutInteger(t types.Type)bool{
    if t==nil{return false}
    basic,ok:=types.Unalias(t).Underlying().(*types.Basic)
    return ok&&basic.Info()&types.IsInteger!=0
}
func typedIRArchiveRootCutReadIndexSource(info *types.Info,expr *ast.IndexExpr,parents map[ast.Node]ast.Node)bool{
    if info==nil||expr==nil||!typedIRArchiveRootCutDirectReadSource(expr,parents,false){return false}
    t:=info.TypeOf(expr.X);if t==nil{return false}
    slice,ok:=types.Unalias(t).Underlying().(*types.Slice)
    if !ok||!types.Identical(info.TypeOf(expr),slice.Elem())||!typedIRArchiveRootCutInteger(info.TypeOf(expr.Index)){return false}
    elem,ok:=types.Unalias(slice.Elem()).Underlying().(*types.Basic)
    return ok&&elem.Info()&(types.IsInteger|types.IsBoolean)!=0&&elem.Info()&types.IsUntyped==0
}

// Bind the exact selected imported package's checked error-typed
// variable to its actual original declaration bytes. The initializer
// is a checked direct standard errors.New literal, but no startup,
// immutability, error identity or factory implementation is asserted.
func typedIRArchiveRootCutErrorSourceFor(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,root *typedIRArchiveFocusDecl,
    expr *ast.SelectorExpr,parents map[ast.Node]ast.Node,budget *typedIRArchiveFocusBudget,cached map[*types.Var]typedIRArchiveRootCutErrorDeclaration)(typedIRArchiveRootCutErrorSource,error){
    fail:=func()(typedIRArchiveRootCutErrorSource,error){return typedIRArchiveRootCutErrorSource{},fmt.Errorf("unproved direct imported error read source")}
    if l==nil||l.c==nil||root==nil||root.owner==nil||root.owner.Info==nil||budget==nil||expr==nil||
        root.owner.Info.Selections[expr]!=nil||!typedIRArchiveRootCutDirectReadSource(expr,parents,true){return fail()}
    info:=root.owner.Info
    obj,ok:=info.Uses[expr.Sel].(*types.Var)
    pkgIdent,ok2:=ast.Unparen(expr.X).(*ast.Ident)
    if !ok||!ok2||obj==nil||obj.Pkg()==nil||obj.Pkg()==root.owner.Type||
        obj.Parent()!=obj.Pkg().Scope()||obj.Pkg().Scope().Lookup(obj.Name())!=obj||obj.IsField(){return fail()}
    pkgName,ok:=info.Uses[pkgIdent].(*types.PkgName)
    errorName:=types.Universe.Lookup("error")
    if !ok||pkgName==nil||pkgName.Imported()!=obj.Pkg()||errorName==nil||!types.Identical(obj.Type(),errorName.Type())||
        !types.Identical(info.TypeOf(expr),obj.Type()){return fail()}
    if prior,ok:=cached[obj];ok{return typedIRArchiveRootCutErrorSource{expr,obj,prior},nil}
    path:=obj.Pkg().Path();owner:=l.c.pkgs[path];entry:=entries[path]
    if owner==nil||owner.Type!=obj.Pkg()||owner.Info==nil||owner.State!=2||entry==nil||entry.Status!="source_typechecked"{return fail()}
    var chosen *ast.ValueSpec
    var chosenFile *ast.File
    for _,file:=range owner.Files{
        for _,decl:=range file.Decls{
            gen,ok:=decl.(*ast.GenDecl);if !ok||gen.Tok!=token.VAR{continue}
            for _,spec:=range gen.Specs{
                v,ok:=spec.(*ast.ValueSpec);if !ok{continue}
                for _,name:=range v.Names{if owner.Info.Defs[name]==obj{
                    if chosen!=nil||len(v.Names)!=1||len(v.Values)!=1{return fail()}
                    chosen,chosenFile=v,file
                }}
            }
        }
    }
    if chosen==nil||chosenFile==nil{return fail()}
    init,ok:=ast.Unparen(chosen.Values[0]).(*ast.CallExpr)
    if !ok||init.Ellipsis.IsValid()||len(init.Args)!=1{return fail()}
    sel,ok:=ast.Unparen(init.Fun).(*ast.SelectorExpr)
    if !ok||owner.Info.Selections[sel]!=nil{return fail()}
    fn,ok:=owner.Info.Uses[sel.Sel].(*types.Func)
    if !ok||fn==nil||fn.Origin()!=fn||fn.Pkg()==nil||fn.Pkg().Path()!="errors"||fn.Name()!="New"||
        fn.Parent()!=fn.Pkg().Scope()||fn.Pkg().Scope().Lookup(fn.Name())!=fn||!types.Identical(owner.Info.TypeOf(init),obj.Type()){return fail()}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||!types.Identical(sig.Results().At(0).Type(),obj.Type()){return fail()}
    lit,ok:=ast.Unparen(init.Args[0]).(*ast.BasicLit)
    if !ok||lit.Kind!=token.STRING{return fail()}
    tv,ok:=owner.Info.Types[lit]
    if !ok||tv.Value==nil||tv.Value.Kind()!=constant.String{return fail()}
    file,ok:=physical[path][chosenFile]
    tf:=l.c.fs.File(chosenFile.Pos())
    if !ok||tf==nil||tf.Size()!=len(file.raw)||l.c.fs.File(chosen.Pos())!=tf||l.c.fs.File(chosen.End())!=tf{return fail()}
    start,end:=tf.Offset(chosen.Pos()),tf.Offset(chosen.End())
    if start<0||end<=start||end>len(file.raw){return fail()}
    if e:=budget.spendHash(len(file.raw)+end-start);e!=nil{return typedIRArchiveRootCutErrorSource{},e}
    fileSHA:=externalSHA(file.raw);exact:=0
    for _,row:=range entry.Sources{if row.GoFile==file.logical&&row.SHA256==fileSHA&&row.Bytes==len(file.raw){exact++}}
    if exact!=1{return fail()}
    shown,e:=budget.typeText(obj.Type());if e!=nil{return typedIRArchiveRootCutErrorSource{},e}
    row:=typedIRArchiveRootCutErrorDeclaration{Package:path,Name:obj.Name(),GoFile:file.logical,GoSHA256:fileSHA,Start:start,End:end,
        DeclarationSHA256:externalSHA(file.raw[start:end]),Type:shown}
    if e=budget.spendReceipt(1,row.Package,row.Name,row.GoFile,row.GoSHA256,row.DeclarationSHA256,row.Type);e!=nil{return typedIRArchiveRootCutErrorSource{},e}
    cached[obj]=row
    return typedIRArchiveRootCutErrorSource{expr,obj,row},nil
}

// Exact ordinary slice index place: sampled local/field descriptor,
// original checked integer operand and one physical readonly load. No
// element storage write, address formation or whole runtime proof.
// The exact shared storage/load geometry has no operand grammar
// authority. Each scoped source proof rejoins its own checked argument
// producers and order after these unchanged conditions.
func typedIRArchiveRootCutReadIndexShape(p *IRProgram,f *IRFunction,info *types.Info,expr *ast.IndexExpr,
    pl IRPlace,op IRInstr)error{
    fail:=func()error{return fmt.Errorf("different actual checked read-only slice index producer")}
    if p==nil||f==nil||expr==nil||pl.Kind!=IRPlaceIndex||pl.Parent!=0||pl.Symbol!=0||len(pl.Field)!=0||
        pl.Base==0||pl.Index==0||pl.Span!=p.SpanNode(expr)||op.Op!=IRLoad||op.Span!=pl.Span||
        len(op.Places)!=1||op.Places[0]!=pl.ID||len(op.Inputs)!=0||len(op.Results)!=1||
        op.Results[0]==0||int(op.Results[0])>=len(f.Values)||f.Values[op.Results[0]].Span!=pl.Span||f.Values[op.Results[0]].Type!=pl.Type||
        pl.Type==0||int(pl.Type)>=len(p.Types)||!types.Identical(p.Types[pl.Type].Go,info.TypeOf(expr)){return fail()}
    return nil
}

func typedIRArchiveRootCutReadIndexPhysical(p *IRProgram,f *IRFunction,info *types.Info,expr *ast.IndexExpr,
    pl IRPlace,op IRInstr,block IRBlockID,at int,points map[IRValueID]typedIRArchiveRootCutProducer,
    fields map[IRPlaceID]typedIRArchiveRootCutField)error{
    if e:=typedIRArchiveRootCutReadIndexShape(p,f,info,expr,pl,op);e!=nil{return e}
    after,e:=typedIRArchiveRootCutArgument(p,f,info,expr.X,pl.Base,points,fields,block,-1,at)
    if e!=nil{return e}
    if _,e=typedIRArchiveRootCutArgument(p,f,info,expr.Index,pl.Index,points,fields,block,after,at);e!=nil{return e}
    return nil
}

// The direct source return role is independent from global/error
// identity. An authenticated load earns a structural returned-value
// receipt only when its unique physical use is that exact source
// result, not a verifier-compatible replacement or duplicate use.
func typedIRArchiveRootCutValueUses(f *IRFunction)map[IRValueID]int{
    uses:=map[IRValueID]int{}
    if f==nil{return uses}
    add:=func(v IRValueID){if v!=0{uses[v]++}}
    for _,pl:=range f.Places[1:]{add(pl.Base);add(pl.Index)}
    for _,block:=range f.Blocks[1:]{
        for _,v:=range block.Term.Inputs{add(v)}
        for _,op:=range block.Instrs{add(op.Callee);for _,v:=range op.Inputs{add(v)}}
    }
    return uses
}


 // Actual ordinary Rust storage-writing forms. A value-only zero has
 // no target; declaration/zero can address an existing storage place
 // or symbol, while store uses its exact physical place roster.
 // This is a target census, not a grant for a write or alias effect.
 type typedIRArchiveRootCutStorageTarget struct{
    Place IRPlaceID
    Symbol IRSymbolID
 }
 func typedIRArchiveRootCutStorageTargets(f *IRFunction,op IRInstr)([]typedIRArchiveRootCutStorageTarget,error){
    if f==nil{return nil,fmt.Errorf("missing actual typed storage owner")}
    switch op.Op{case IRStore,IRDeclare,IRZero:default:return nil,nil}
    out:=[]typedIRArchiveRootCutStorageTarget{}
    if op.Symbol!=0{out=append(out,typedIRArchiveRootCutStorageTarget{Symbol:op.Symbol})}
    for _,id:=range op.Places{
        if id==0||int(id)>=len(f.Places)||f.Places[id].ID!=id{return nil,fmt.Errorf("different actual typed storage target place")}
        pl:=f.Places[id];target:=typedIRArchiveRootCutStorageTarget{Place:id}
        if pl.Kind==IRPlaceSymbol{if pl.Symbol==0{return nil,fmt.Errorf("missing actual typed symbol storage target")};target.Symbol=pl.Symbol}
        out=append(out,target)
    }
    return out,nil
 }
 func typedIRArchiveRootCutReadOnlyStorage(f *IRFunction,op IRInstr,places map[IRPlaceID]bool,symbols map[IRSymbolID]bool)error{
    targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return e}
    for _,target:=range targets{if target.Place!=0&&places[target.Place]||target.Symbol!=0&&symbols[target.Symbol]{return fmt.Errorf("unproved read-only storage target write")}}
    return nil
 }

// A private projected record must not be replaced through an ancestor
// or alternate place (even if that place has a different physical ID).
// Ordinary source-bound field stores are separately authenticated.
func typedIRArchiveRootCutProjectedStorage(f *IRFunction,op IRInstr) error {
    targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return e}
    for _,target:=range targets{
        if target.Place==0{continue}
        switch f.Places[target.Place].Kind{
        case IRPlaceSymbol,IRPlaceBlank:
        case IRPlaceField:if op.Op!=IRStore{return fmt.Errorf("unproved projected field storage replacement")}
        default:return fmt.Errorf("unproved projected ancestor storage replacement")
        }
    }
    return nil
}

func typedIRArchiveRootCutReturnedReadPhysical(p *IRProgram,f *IRFunction,sig *types.Signature,expr ast.Expr,
    blockID IRBlockID,at int,value IRValueID,uses map[IRValueID]int,parents map[ast.Node]ast.Node)error{
    errorName:=types.Universe.Lookup("error");if errorName==nil{return fmt.Errorf("missing canonical imported error type")}
    return typedIRArchiveRootCutReturnedTypedReadPhysical(p,f,sig,expr,errorName.Type(),blockID,at,value,uses,parents)
}
func typedIRArchiveRootCutReturnedTypedReadPhysical(p *IRProgram,f *IRFunction,sig *types.Signature,expr ast.Expr,want types.Type,
    blockID IRBlockID,at int,value IRValueID,uses map[IRValueID]int,parents map[ast.Node]ast.Node)error{
    fail:=func()error{return fmt.Errorf("different actual direct imported read source return value")}
    if p==nil||f==nil||sig==nil||expr==nil||blockID==0||int(blockID)>=len(f.Blocks)||value==0||int(value)>=len(f.Values)||
        uses[value]!=1||sig.Results().Len()!=len(f.Results){return fail()}
    block:=f.Blocks[blockID]
    if block.ID!=blockID||at<0||at>=len(block.Instrs){return fail()}
    load:=block.Instrs[at]
    if load.Op!=IRLoad||len(load.Results)!=1||load.Results[0]!=value||load.Span!=p.SpanNode(expr){return fail()}
    node:=ast.Node(expr)
    for{
        paren,ok:=parents[node].(*ast.ParenExpr);if !ok{break}
        if paren.X!=node{return fail()};node=paren
    }
    ret,ok:=parents[node].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=sig.Results().Len()||block.Term.Kind!=IRReturn||block.Term.Span!=p.SpanNode(ret){return fail()}
    ordinal:=-1
    for j,e:=range ret.Results{if ast.Node(e)==node{if ordinal>=0{return fail()};ordinal=j}}
    if ordinal<0||want==nil||!types.Identical(sig.Results().At(ordinal).Type(),want)||
        f.Values[value].Type==0||int(f.Values[value].Type)>=len(p.Types)||
        !types.Identical(p.Types[f.Values[value].Type].Go,want){return fail()}
    named:=sig.Results().At(ordinal).Name()!=""
    for j:=0;j<sig.Results().Len();j++{if (sig.Results().At(j).Name()!="")!=named{return fail()}}
    if !named{
        if block.Term.UseResultSlots||len(block.Term.Inputs)!=sig.Results().Len()||block.Term.Inputs[ordinal]!=value{return fail()}
        return nil
    }
    if !block.Term.UseResultSlots||len(block.Term.Inputs)!=0||sig.Results().At(ordinal).Name()=="_"{return fail()}
    symbol:=f.Results[ordinal]
    if symbol==0||int(symbol)>=len(p.Symbols)||p.Symbols[symbol].Object!=sig.Results().At(ordinal)||p.Symbols[symbol].Global||p.Symbols[symbol].External||
        p.Symbols[symbol].Type!=f.Values[value].Type{return fail()}
    count:=0
    for j,op:=range block.Instrs{
        targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return fail()}
        for _,target:=range targets{
            if target.Symbol!=symbol{continue}
            // A prior initialization/assignment can precede evaluation
            // of the returned read. Every later write to this same
            // result slot must be the one exact return-source store.
            if j<=at{if op.Span==block.Term.Span{return fail()};continue}
            if op.Op!=IRStore||target.Place==0||op.Symbol!=0||len(op.Places)!=1||op.Places[0]!=target.Place{return fail()}
            slot:=f.Places[target.Place]
            if op.Span!=block.Term.Span||len(op.Inputs)!=1||op.Inputs[0]!=value||len(op.Results)!=0||
                slot.Span!=block.Term.Span||slot.Type!=f.Values[value].Type||slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0{return fail()}
            count++
        }
    }
    if count!=1{return fail()}
    return nil
}

 // Rejoin a direct primitive index load to the checked source's actual
 // destination. Only same-typed identifier stores and direct returns
 // are admitted; conversion, aliasing, and extra uses earn no receipt.
 func typedIRArchiveRootCutReadIndexConsumer(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,info *types.Info,sig *types.Signature,expr *ast.IndexExpr,
    blockID IRBlockID,at int,value IRValueID,uses map[IRValueID]int,parents map[ast.Node]ast.Node)error{
    fail:=func()error{return fmt.Errorf("different actual checked index read consumer")}
    if p==nil||f==nil||info==nil||sig==nil||expr==nil||blockID==0||int(blockID)>=len(f.Blocks)||
        value==0||int(value)>=len(f.Values)||uses[value]!=1{return fail()}
    node:=ast.Node(expr)
    for{
        paren,ok:=parents[node].(*ast.ParenExpr);if !ok{break}
        if paren.X!=node{return fail()};node=paren
    }
    if _,ok:=parents[node].(*ast.ReturnStmt);ok{
        return typedIRArchiveRootCutReturnedTypedReadPhysical(p,f,sig,expr,info.TypeOf(expr),blockID,at,value,uses,parents)
    }
    assign,ok:=parents[node].(*ast.AssignStmt)
    if !ok||(assign.Tok!=token.ASSIGN&&assign.Tok!=token.DEFINE)||len(assign.Rhs)!=len(assign.Lhs){return fail()}
    ordinal:=-1
    for j,rhs:=range assign.Rhs{if ast.Node(rhs)==node{if ordinal>=0{return fail()};ordinal=j}}
    if ordinal<0{return fail()}
    lhs,ok:=ast.Unparen(assign.Lhs[ordinal]).(*ast.Ident);if !ok||lhs.Name=="_"{return fail()}
    obj,newSlot:=info.Defs[lhs].(*types.Var)
    if !newSlot{obj,_=info.Uses[lhs].(*types.Var)}
    if obj==nil||!types.Identical(obj.Type(),info.TypeOf(expr))||f.Values[value].Type==0||
        int(f.Values[value].Type)>=len(p.Types)||!types.Identical(p.Types[f.Values[value].Type].Go,obj.Type()){return fail()}
    // Source object identity is not physical storage identity. A
    // copied verifier-valid second owned symbol can carry the same
    // checked Go object but must never replace the original slot.
    if b==nil||b.Program!=p||b.Graph==nil||f.Instance==0||b.functions[f.Instance]!=f.Symbol{return fail()}
    instance:=b.Graph.Instance(f.Instance)
    if instance==nil||instance.Package==nil||p.SourcePackage(f.Package)!=instance.Package||instance.Decl!=f.Decl{return fail()}
    canonical:=b.locals[f.Instance][obj]
    if canonical==0||int(canonical)>=len(p.Symbols){return fail()}
    checked:=p.Symbols[canonical]
    if checked.ID!=canonical||checked.Object!=obj||checked.Kind!=IRSymbolVar||
        checked.Package!=f.Package||checked.Global||checked.External||checked.Type!=f.Values[value].Type{return fail()}
    var owned [3]int
    for group,ids:=range [][]IRSymbolID{f.Locals,f.Params,f.Results}{
        for pos,id:=range ids{
            if id==0||int(id)>=len(p.Symbols){return fail()}
            row:=p.Symbols[id]
            if row.Object==obj{
                if id!=canonical||row.ID!=canonical{return fail()}
                if group==1&&(pos>=sig.Params().Len()||sig.Params().At(pos)!=obj){return fail()}
                if group==2&&(pos>=sig.Results().Len()||sig.Results().At(pos)!=obj||obj.Name()==""){return fail()}
                owned[group]++;if owned[group]>1{return fail()}
            }
        }
    }
    // Named result zero initialization uses the same canonical
    // result ID in Locals. It is one physical slot, not an alternate
    // variable: accept only that exact checked overlap.
    if f.Receiver==canonical{return fail()}
    if newSlot{
        if owned!=([3]int{1,0,0}){return fail()}
    }else if owned!=([3]int{1,0,0})&&owned!=([3]int{0,1,0})&&owned!=([3]int{1,0,1}){return fail()}
    for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{for _,id:=range group{
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Object==obj{return fail()}
    }}
    block:=f.Blocks[blockID];if block.ID!=blockID||at<0||at>=len(block.Instrs){return fail()}
    load:=block.Instrs[at]
    if load.Op!=IRLoad||len(load.Results)!=1||load.Results[0]!=value||load.Span!=p.SpanNode(expr){return fail()}
    stores,declares:=0,0
    for j,op:=range block.Instrs{
        if op.Span!=p.SpanNode(assign){continue}
        targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return fail()}
        for _,target:=range targets{
            symbol:=target.Symbol
            if symbol!=canonical{continue}
            if j<=at{return fail()}
            if op.Op==IRDeclare&&newSlot&&stores==0&&target.Place==0&&op.Symbol==symbol&&op.Type==f.Values[value].Type&&
                len(op.Places)==0&&len(op.Inputs)==0&&len(op.Results)==0{declares++;continue}
            if op.Op!=IRStore||target.Place==0||op.Symbol!=0||len(op.Places)!=1||len(op.Inputs)!=1||op.Inputs[0]!=value||
                len(op.Results)!=0{return fail()}
            slot:=f.Places[target.Place]
            if slot.ID!=target.Place||slot.Kind!=IRPlaceSymbol||slot.Symbol!=canonical||slot.Span!=p.SpanNode(lhs)||slot.Type!=f.Values[value].Type||
                slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0{return fail()}
            stores++
        }
    }
    if stores!=1||newSlot!=(declares==1)||declares>1{return fail()}
    return nil
 }

 // Retain only the actual one local pointer declaration and address
 // store. All physical writer forms (including direct symbol zero)
 // are examined, even if the same checked symbol has another place.
 func typedIRArchiveRootCutAliasStorage(p *IRProgram,f *IRFunction,alias *typedIRArchiveRootCutAlias,address IRValueID,
    points map[IRValueID]typedIRArchiveRootCutProducer)error{
    fail:=func()error{return fmt.Errorf("different actual root slice element alias storage authority")}
    if p==nil||f==nil||alias==nil||alias.local==nil||alias.assign==nil||address==0||
        len(alias.assign.Lhs)!=1||len(alias.assign.Rhs)!=1||alias.assign.Tok!=token.DEFINE{return fail()}
    point,ok:=points[address]
    if !ok||point.op.Op!=IRAddress||point.op.Span!=p.SpanNode(alias.address)||len(point.op.Results)!=1||point.op.Results[0]!=address{return fail()}
    symbol:=IRSymbolID(0)
    for id,row:=range p.Symbols{if row.Object==alias.local{
        if id==0||symbol!=0||row.Global||row.External{return fail()};symbol=IRSymbolID(id)
    }}
    if symbol==0{return fail()}
    typ:=p.Symbols[symbol].Type;src:=p.SpanNode(alias.assign)
    declares,stores:=0,0
    for _,block:=range f.Blocks[1:]{for j,op:=range block.Instrs{
        targets,e:=typedIRArchiveRootCutStorageTargets(f,op);if e!=nil{return fail()}
        for _,target:=range targets{
            if target.Symbol!=symbol{continue}
            if block.ID!=point.block||j<=point.index||op.Span!=src{return fail()}
            if op.Op==IRDeclare&&stores==0&&target.Place==0&&op.Symbol==symbol&&op.Type==typ&&
                len(op.Places)==0&&len(op.Inputs)==0&&len(op.Results)==0{declares++;continue}
            if op.Op!=IRStore||declares!=1||target.Place==0||op.Symbol!=0||len(op.Places)!=1||len(op.Inputs)!=1||
                op.Inputs[0]!=address||len(op.Results)!=0{return fail()}
            slot:=f.Places[target.Place]
            if slot.Kind!=IRPlaceSymbol||slot.Symbol!=symbol||slot.Type!=typ||slot.Span!=p.SpanNode(alias.assign.Lhs[0])||
                slot.Parent!=0||slot.Base!=0||slot.Index!=0||len(slot.Field)!=0{return fail()}
            stores++
        }
    }}
    if declares!=1||stores!=1{return fail()}
    return nil
 }
