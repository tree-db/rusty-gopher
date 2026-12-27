package compiler

// Report-only focused source evidence for a bounded receiverless byte
// descriptor append / exact canonical endian put / append chain. Checked
// constant and stock object identities are never runtime/startup authority.
// Keep the original ordinary emitter and stock provider paths unchanged.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIRArchiveFocusEndianAppendSource struct {
    root *typedIRArchiveFocusDecl
    dst, trailer, buffer, endian *types.Var
    lengthConst *types.Const
    lengthUse *ast.Ident
    constSpec *ast.ValueSpec
    endianValue, methodSelector *ast.SelectorExpr
    method *types.Func
    selection *types.Selection
    bound *types.Signature
    width int64
    guard, firstAppend, call, scalar, finalAppend *ast.CallExpr
    bufferFirst, bufferFinal *ast.SliceExpr
    condition *ast.BinaryExpr
    emptyReturn, finalReturn *ast.ReturnStmt
    decl *ast.ValueSpec
    scalarLen *ast.CallExpr
    scalarKind types.BasicKind
    site [2]int
    constStart, constEnd int
    constSHA string
}

// Stable source/verified IR receipt only; no private fragment or provider
// capability is returned. Source constant declaration and array use are
// explicitly separate from the verified dynamic descriptor operations.
type typedIRArchiveLocalEndianAppendReceipt struct {
    ConstantName string `json:"constant_name"`
    ConstantValue int64 `json:"constant_value"`
    ConstantDeclarationStart int `json:"constant_declaration_start"`
    ConstantDeclarationEnd int `json:"constant_declaration_end"`
    ConstantDeclarationSHA256 string `json:"constant_declaration_sha256"`
    ConstantUse typedIRArchiveLocalIRSpan `json:"constant_use"`
    BufferSymbol IRSymbolID `json:"buffer_symbol"`
    DestinationSymbol IRSymbolID `json:"destination_symbol"`
    TrailerSymbol IRSymbolID `json:"trailer_symbol"`
    Width int64 `json:"width"`
    StockOwner string `json:"stock_owner"`
    StockMethod string `json:"stock_method"`
    StockSelection []int `json:"stock_selection"`
    StockReceiverPlace IRPlaceID `json:"stock_receiver_place"`
    StockReceiverValue IRValueID `json:"stock_receiver_value"`
    StockCallableValue IRValueID `json:"stock_callable_value"`
    StockInstance IRInstanceID `json:"stock_instance"`
    PutView IRValueID `json:"put_view"`
    PutScalar IRValueID `json:"put_scalar"`
    FinalView IRValueID `json:"final_view"`
    FirstAppendResult IRValueID `json:"first_append_result"`
    FinalAppendResult IRValueID `json:"final_append_result"`
    ReturnBlock IRBlockID `json:"return_block"`
    EmptyReturnBlock IRBlockID `json:"empty_return_block"`
    StartupAuthority bool `json:"startup_authority"`
    EmissionAuthority bool `json:"emission_authority"`
}

func typedIRArchiveFocusEndianAppendSourceFor(l *typedIRLoader, root *typedIRArchiveFocusDecl,
    focus *typedIRArchiveDiagnosticFocusedCalls, sig *types.Signature, checkStock func(*types.Package)bool,
    budget *typedIRArchiveFocusBudget)(*typedIRArchiveFocusEndianAppendSource,error){
    fail:=func(reason string)(*typedIRArchiveFocusEndianAppendSource,error){return nil,fmt.Errorf("focused endian append source: %s",reason)}
    if l==nil||l.c==nil||l.c.fs==nil||root==nil||root.owner==nil||root.owner.Info==nil||root.file==nil||
        focus==nil||!focus.Complete||len(focus.Bodies)!=1||focus.Bodies[0]!=root.row||focus.Root!=root.row.ID||
        len(focus.Sites)!=6||sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=2||sig.Results().Len()!=1||
        sig.Results().At(0).Name()!=""||checkStock==nil{return fail("different bounded receiverless byte append shape")}
    byteSlice:=types.NewSlice(types.Typ[types.Uint8])
    dst,trailer:=sig.Params().At(0),sig.Params().At(1)
    if !types.Identical(dst.Type(),byteSlice)||!types.Identical(trailer.Type(),byteSlice)||
        !types.Identical(sig.Results().At(0).Type(),byteSlice)||root.decl==nil||root.decl.Body==nil||
        len(root.decl.Body.List)!=5{return fail("different exact byte descriptor signature or statements")}
    info:=root.owner.Info
    tf:=l.c.fs.File(root.file.Pos())
    if tf==nil||tf.Size()!=len(root.raw.raw){return fail("different actual checked source file")}
    uses:=func(e ast.Expr,obj types.Object)bool{
        id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&obj!=nil&&info.Uses[id]==obj
    }
    callBuiltin:=func(expr ast.Expr,name string,n int,spread bool)(*ast.CallExpr,bool){
        call,ok:=ast.Unparen(expr).(*ast.CallExpr);if !ok||len(call.Args)!=n||call.Ellipsis.IsValid()!=spread{return nil,false}
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident);return call,ok&&info.Uses[id]==types.Universe.Lookup(name)
    }
    fullView:=func(expr ast.Expr,v *types.Var)(*ast.SliceExpr,bool){
        sl,ok:=ast.Unparen(expr).(*ast.SliceExpr)
        return sl,ok&&sl.Low==nil&&sl.High==nil&&sl.Max==nil&&!sl.Slice3&&uses(sl.X,v)&&
            info.Types[sl.X].Addressable()&&types.Identical(info.TypeOf(sl),byteSlice)
    }
    body:=root.decl.Body.List
    guard,ok:=body[0].(*ast.IfStmt)
    if !ok||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1{return fail("different exact empty guard")}
    cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
    if !ok||cond.Op!=token.EQL{return fail("different exact empty comparison")}
    length,ok:=callBuiltin(cond.X,"len",1,false)
    zero:=info.Types[cond.Y].Value
    if !ok||!uses(length.Args[0],trailer)||zero==nil||zero.Kind()!=constant.Int||constant.Sign(zero)!=0||
        !types.Identical(info.TypeOf(length),types.Typ[types.Int]){return fail("different actual trailer length guard")}
    emptyRet,ok:=guard.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(emptyRet.Results)!=1||!uses(emptyRet.Results[0],dst){return fail("empty trailer does not return actual original destination")}
    assign,ok:=body[1].(*ast.AssignStmt)
    if !ok||assign.Tok!=token.ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1||!uses(assign.Lhs[0],dst){
        return fail("different exact first descriptor assignment")
    }
    first,ok:=callBuiltin(assign.Rhs[0],"append",2,true)
    if !ok||!uses(first.Args[0],dst)||!uses(first.Args[1],trailer)||!types.Identical(info.TypeOf(first),byteSlice){
        return fail("different exact first variadic byte append")
    }
    decl,ok:=body[2].(*ast.DeclStmt)
    if !ok{return fail("missing checked private fixed byte array declaration")}
    vd,ok:=decl.Decl.(*ast.GenDecl)
    if !ok||vd.Tok!=token.VAR||len(vd.Specs)!=1{return fail("different checked local array declaration")}
    spec,ok:=vd.Specs[0].(*ast.ValueSpec)
    if !ok||len(spec.Names)!=1||len(spec.Values)!=0||spec.Type==nil{return fail("local byte array must be no-init")}
    buffer,ok:=info.Defs[spec.Names[0]].(*types.Var)
    arrSyntax,arrOK:=spec.Type.(*ast.ArrayType)
    if !ok||buffer==nil||buffer.Pkg()!=root.owner.Type||buffer.Parent()==root.owner.Type.Scope()||
        !arrOK||arrSyntax.Len==nil{return fail("different actual checked private fixed array")}
    array,ok:=buffer.Type().(*types.Array)
    lenUse,identOK:=ast.Unparen(arrSyntax.Len).(*ast.Ident)
    if !ok||!types.Identical(array.Elem(),types.Typ[types.Uint8])||!identOK||!types.Identical(info.TypeOf(spec.Type),array){
        return fail("different checked package constant array length")
    }
    cv,ok:=info.Uses[lenUse].(*types.Const)
    if !ok||cv==nil||cv.Pkg()!=root.owner.Type||cv.Parent()!=root.owner.Type.Scope()||root.owner.Type.Scope().Lookup(cv.Name())!=cv||
        cv.Val()==nil||cv.Val().Kind()!=constant.Int{return fail("array extent is not exact checked immutable package constant")}
    n,exact:=constant.Int64Val(cv.Val())
    use:=info.Types[arrSyntax.Len].Value
    if !exact||n!=array.Len()||(n!=2&&n!=4&&n!=8)||use==nil||use.Kind()!=constant.Int||!constant.Compare(use,token.EQL,cv.Val()){
        return fail("different exact checked fixed-width array constant value")
    }
    // Initially admit only an explicit same-file package constant row,
    // no omitted/iota/inherited declaration or unrelated file indexing.
    if len(root.file.Decls)>4096{return fail("checked same-file constant census exceeds bound")}
    var constSpec *ast.ValueSpec
    count:=0
    for _,node:=range root.file.Decls{
        gd,ok:=node.(*ast.GenDecl);if !ok||gd.Tok!=token.CONST{continue}
        if len(gd.Specs)>4096-count{return fail("checked same-file constant census exceeds bound")}
        count+=len(gd.Specs)
        for _,raw:=range gd.Specs{
            vs,ok:=raw.(*ast.ValueSpec);if !ok{return fail("different checked package constant declaration")}
            if len(vs.Names)>4096-count{return fail("checked same-file constant names exceed bound")}
            count+=len(vs.Names)
            for j,id:=range vs.Names{
                if info.Defs[id]!=cv{continue}
                if constSpec!=nil||id.Pos()!=cv.Pos()||id.Name!=cv.Name()||len(vs.Values)!=len(vs.Names){
                    return fail("different exact checked package constant declaration")
                }
                lit,ok:=ast.Unparen(vs.Values[j]).(*ast.BasicLit)
                value:=info.Types[vs.Values[j]].Value
                if !ok||lit.Kind!=token.INT||value==nil||value.Kind()!=constant.Int||!constant.Compare(value,token.EQL,cv.Val()){
                    return fail("checked array extent needs explicit literal package constant")
                }
                constSpec=vs
            }
        }
    }
    if constSpec==nil||l.c.fs.File(constSpec.Pos())!=tf||l.c.fs.File(constSpec.End())!=tf{return fail("missing exact same-file package constant source")}
    constStart,constEnd:=tf.Offset(constSpec.Pos()),tf.Offset(constSpec.End())
    if constStart<0||constEnd<=constStart||constEnd>len(root.raw.raw)||constEnd-constStart>1024{return fail("different bounded package constant source extent")}
    if err:=budget.spendHash(constEnd-constStart);err!=nil{return fail(err.Error())}
    constSHA:=externalSHA(root.raw.raw[constStart:constEnd])
    stmt,ok:=body[3].(*ast.ExprStmt)
    if !ok{return fail("missing exact fixed-width stock put")}
    call,ok:=ast.Unparen(stmt.X).(*ast.CallExpr)
    if !ok||len(call.Args)!=2||call.Ellipsis.IsValid(){return fail("different exact canonical fixed-width put call")}
    methodSelector,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
    if !ok{return fail("different exact checked stock method selector")}
    valueSelector,ok:=ast.Unparen(methodSelector.X).(*ast.SelectorExpr)
    if !ok||info.Selections[valueSelector]!=nil{return fail("stock value is not a canonical qualified owner")}
    pkgIdent,ok:=ast.Unparen(valueSelector.X).(*ast.Ident)
    if !ok{return fail("different exact stock owner package selector")}
    pn,ok:=info.Uses[pkgIdent].(*types.PkgName)
    owner,ownerOK:=info.Uses[valueSelector.Sel].(*types.Var)
    if !ok||!ownerOK||pn.Imported()==nil||owner.Pkg()!=pn.Imported()||pn.Imported().Path()!="encoding/binary"||
        !checkStock(pn.Imported())||owner.Pkg().Scope().Lookup(owner.Name())!=owner||
        (owner.Name()!="LittleEndian"&&owner.Name()!="BigEndian"){return fail("different canonical checked binary owner variable")}
    recv,ok:=types.Unalias(owner.Type()).(*types.Named)
    if !ok||recv.Obj()==nil||recv.Obj().Pkg()!=owner.Pkg()||
        !types.Identical(info.TypeOf(valueSelector),recv){return fail("different checked binary stateless owner type")}
    expectedName:="littleEndian";if owner.Name()=="BigEndian"{expectedName="bigEndian"}
    shape,ok:=recv.Underlying().(*types.Struct)
    if !ok||shape.NumFields()!=0||recv.Obj().Name()!=expectedName{return fail("different canonical stateless binary owner")}
    selection:=info.Selections[methodSelector]
    method,ok:=info.Uses[methodSelector.Sel].(*types.Func)
    if selection==nil||selection.Kind()!=types.MethodVal||selection.Indirect()||len(selection.Index())!=1||!ok||
        method==nil||method.Origin()!=method||selection.Obj()!=method||method.Pkg()!=owner.Pkg()||
        !types.Identical(selection.Recv(),recv){return fail("different actual canonical direct value method selection")}
    actual:=types.NewMethodSet(recv).Lookup(method.Pkg(),method.Name())
    if actual==nil||actual.Obj()!=method||len(actual.Index())!=1||actual.Index()[0]!=selection.Index()[0]{return fail("different canonical checked method-set identity")}
    var scalarKind types.BasicKind
    switch n{case 2:scalarKind=types.Uint16;case 4:scalarKind=types.Uint32;case 8:scalarKind=types.Uint64}
    expectedMethod:=map[int64]string{2:"PutUint16",4:"PutUint32",8:"PutUint64"}[n]
    full,fullOK:=method.Type().(*types.Signature)
    bound,boundOK:=info.TypeOf(call.Fun).(*types.Signature)
    if method.Name()!=expectedMethod||!fullOK||!boundOK||full.Recv()==nil||
        !types.Identical(full.Recv().Type(),recv)||full.Params().Len()!=2||full.Results().Len()!=0||
        !types.Identical(full.Params().At(0).Type(),byteSlice)||!types.Identical(full.Params().At(1).Type(),types.Typ[scalarKind])||
        !typedIRStockBoundSignatureMatches(bound,full){return fail("different canonical fixed-width put signature")}
    view,ok:=fullView(call.Args[0],buffer)
    if !ok{return fail("stock put needs exact full local array slice")}
    scalar,ok:=ast.Unparen(call.Args[1]).(*ast.CallExpr)
    if !ok||len(scalar.Args)!=1||scalar.Ellipsis.IsValid()||!info.Types[scalar.Fun].IsType()||
        !types.Identical(info.TypeOf(scalar),types.Typ[scalarKind]){return fail("different exact trailer length scalar conversion")}
    scalarLen,ok:=callBuiltin(scalar.Args[0],"len",1,false)
    if !ok||!uses(scalarLen.Args[0],trailer)||!types.Identical(info.TypeOf(scalarLen),types.Typ[types.Int]){
        return fail("stock scalar is not exact original trailer length conversion")
    }
    finalRet,ok:=body[4].(*ast.ReturnStmt)
    if !ok||len(finalRet.Results)!=1{return fail("different final return")}
    final,ok:=callBuiltin(finalRet.Results[0],"append",2,true)
    if !ok||!uses(final.Args[0],dst)||!types.Identical(info.TypeOf(final),byteSlice){return fail("different final variadic append")}
    finalView,ok:=fullView(final.Args[1],buffer)
    if !ok{return fail("final append does not use exact same local array slice")}
    if l.c.fs.File(call.Pos())!=tf||l.c.fs.File(call.End())!=tf{return fail("different exact stock call source extent")}
    site:=[2]int{tf.Offset(call.Pos()),tf.Offset(call.End())}
    if site[0]<root.row.Start||site[1]<=site[0]||site[1]>root.row.End||site[1]>len(root.raw.raw){return fail("different bounded stock call source")}
    if e:=budget.spendHash(site[1]-site[0]);e!=nil{return fail(e.Error())}
    callSHA:=externalSHA(root.raw.raw[site[0]:site[1]])
    recvText,e:=budget.typeText(recv);if e!=nil{return fail(e.Error())}
    matches:=0
    for _,edge:=range focus.Sites{
        if edge.Site.Start==site[0]&&edge.Site.End==site[1]{
            row:=edge.Site
            if row.Owner!=root.row.ID||row.Package!=owner.Pkg().Path()||row.Name!=method.Name()||
                row.Kind!="opaque_callable"||edge.Boundary!="opaque_package"||len(row.Selection)!=1||row.Selection[0]!=selection.Index()[0]||
                row.Indirect||row.Generic||row.Target!=""||row.Receiver!=recvText||row.GoFile!=root.raw.logical||
                row.GoSHA256!=root.fileSHA||row.SHA256!=callSHA||row.Invocation!="call"||row.ClosureDepth!=0{
                return fail("different actual checked source stock selection receipt")
            }
            matches++
        }
    }
    if matches!=1{return fail("missing exact focused source stock method receipt")}
    return &typedIRArchiveFocusEndianAppendSource{root:root,dst:dst,trailer:trailer,buffer:buffer,endian:owner,lengthConst:cv,
        lengthUse:lenUse,constSpec:constSpec,endianValue:valueSelector,methodSelector:methodSelector,method:method,selection:selection,
        bound:bound,width:n,guard:length,condition:cond,firstAppend:first,call:call,scalar:scalar,scalarLen:scalarLen,
        finalAppend:final,bufferFirst:view,bufferFinal:finalView,emptyReturn:emptyRet,finalReturn:finalRet,decl:spec,
        scalarKind:scalarKind,site:site,constStart:constStart,constEnd:constEnd,constSHA:constSHA},nil
}

type typedIRArchiveFocusEndianAppendOp struct {
    block IRBlockID
    index int
    op *IRInstr
}

// Rejoin the actual locally verified body to the exact source credential.
// Every physical write and append consumes only the proved private slots;
// the existing append language operation is not redefined here.
func (source *typedIRArchiveFocusEndianAppendSource) checkedIR(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    budget *typedIRArchiveFocusBudget)(*typedIRArchiveLocalEndianAppendReceipt,error){
    fail:=func(reason string)(*typedIRArchiveLocalEndianAppendReceipt,error){return nil,fmt.Errorf("focused endian append IR: %s",reason)}
    if source==nil||p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||source.root==nil||source.root.owner==nil||source.buffer==nil||source.lengthUse==nil||
        source.lengthConst==nil||source.endianValue==nil||source.methodSelector==nil||source.selection==nil||f.Decl!=source.root.decl||
        f.Body!=source.root.decl.Body||f.Receiver!=0||f.InitOwner||f.Instance==0||len(f.Params)!=2||len(f.Results)!=1||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.Functions)!=1||p.Functions[0]!=f||len(p.Packages)!=2||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].Globals)!=0{return fail("different actual private one-body verified frame")}
    info:=source.root.owner.Info
    if info==nil||info.Uses[source.lengthUse]!=source.lengthConst||source.lengthConst==nil||source.lengthConst.Val()==nil||
        info.Uses[source.endianValue.Sel]!=source.endian||info.Uses[source.methodSelector.Sel]!=source.method||
        info.Selections[source.methodSelector]!=source.selection||source.selection.Indirect(){
        return fail("different rejoined original checked constant and stock source identities")
    }
    n,exact:=constant.Int64Val(source.lengthConst.Val())
    array,ok:=source.buffer.Type().(*types.Array)
    if !exact||n!=source.width||!ok||array.Len()!=n||!types.Identical(array.Elem(),types.Typ[types.Uint8]){
        return fail("different rejoined immutable checked array length")
    }
    owner,err:=typedIREndianVariable(p,source.endian)
    if err!=nil||owner==nil||owner.variable!=source.endian{return fail("different actual canonical binary owner")}
    method,err:=typedIREndianMethodPlan(p,source.method)
    if err!=nil||method==nil||method.method!=source.method||method.owner.variable!=source.endian||!method.put||
        int64(method.width)!=source.width||!typedIRStockBoundSignatureMatches(source.bound,method.signature){
        return fail("different actual canonical fixed-width method contract")
    }
    localSlot:=func(v *types.Var)(IRSymbolID,bool){
        id:=b.locals[f.Instance][v]
        if id==0||int(id)>=len(p.Symbols){return 0,false}
        symbol:=p.Symbols[id]
        if symbol.Object!=v||symbol.External||symbol.Global||symbol.Kind!=IRSymbolVar||symbol.Type==0||int(symbol.Type)>=len(p.Types)||
            !types.Identical(p.Types[symbol.Type].Go,v.Type()){return 0,false}
        for _,actual:=range append(append([]IRSymbolID(nil),f.Params...),f.Locals...){if actual==id{return id,true}}
        return 0,false
    }
    dst,ok:=localSlot(source.dst);if !ok||dst!=f.Params[0]{return fail("different exact destination formal slot")}
    trailer,ok:=localSlot(source.trailer);if !ok||trailer!=f.Params[1]||trailer==dst{return fail("different exact trailer formal slot")}
    buffer,ok:=localSlot(source.buffer)
    if !ok||buffer==dst||buffer==trailer{return fail("different exact fixed local array slot")}
    matchesSpan:=func(row *IRInstr,node ast.Node)bool{return row!=nil&&node!=nil&&row.Span==p.SpanNode(node)}
    placeSlot:=func(id IRPlaceID,symbol IRSymbolID)bool{
        if id==0||int(id)>=len(f.Places){return false}
        place:=f.Places[id]
        return place.Kind==IRPlaceSymbol&&place.Symbol==symbol&&place.Type==p.Symbols[symbol].Type&&
            place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
    }
    valueType:=func(id IRValueID,t types.Type)bool{
        if id==0||int(id)>=len(f.Values){return false}
        typ:=f.Values[id].Type
        return typ!=0&&int(typ)<len(p.Types)&&p.Types[typ].Go!=nil&&types.Identical(p.Types[typ].Go,t)
    }
    byteSlice:=types.NewSlice(types.Typ[types.Uint8])
    all:=[]typedIRArchiveFocusEndianAppendOp{}
    producers:=map[IRValueID]typedIRArchiveFocusEndianAppendOp{}
    byKind:=map[IROp][]typedIRArchiveFocusEndianAppendOp{}
    for bi:=1;bi<len(f.Blocks);bi++{
        block:=&f.Blocks[bi]
        if block.ID!=IRBlockID(bi){return fail("different verified block identity")}
        for i:=range block.Instrs{
            op:=&block.Instrs[i]
            switch op.Op{
            case IRDeclare,IRZero,IRLoad,IRStore,IRLen,IRConst,IRBinary,IRConvert,IRAppend,IRSliceView,IRMethodRef,IRCall:
            default:return fail("unexpected actual opcode outside fixed-width byte append shape")
            }
            point:=typedIRArchiveFocusEndianAppendOp{block.ID,i,op}
            all=append(all,point);byKind[op.Op]=append(byKind[op.Op],point)
            for _,id:=range op.Results{if id==0||int(id)>=len(f.Values)||producers[id].op!=nil{return fail("different unique actual SSA producer")};producers[id]=point}
        }
    }
    get:=func(kind IROp,node ast.Node)(typedIRArchiveFocusEndianAppendOp,bool){
        var result typedIRArchiveFocusEndianAppendOp
        count:=0
        for _,x:=range byKind[kind]{if matchesSpan(x.op,node){result=x;count++}}
        return result,count==1
    }
    result:=func(x typedIRArchiveFocusEndianAppendOp)IRValueID{
        if x.op==nil||len(x.op.Results)!=1{return 0}
        return x.op.Results[0]
    }
    before:=func(a,b typedIRArchiveFocusEndianAppendOp)bool{return a.op!=nil&&b.op!=nil&&a.block==b.block&&a.index<b.index}
    load:=func(id IRValueID,symbol IRSymbolID,node ast.Expr,consumer typedIRArchiveFocusEndianAppendOp)bool{
        v:=producers[id]
        return v.op!=nil&&v.op.Op==IRLoad&&len(v.op.Inputs)==0&&len(v.op.Results)==1&&v.op.Results[0]==id&&
            len(v.op.Places)==1&&placeSlot(v.op.Places[0],symbol)&&matchesSpan(v.op,ast.Unparen(node))&&before(v,consumer)
    }
    first,ok:=get(IRAppend,source.firstAppend)
    final,finalOK:=get(IRAppend,source.finalAppend)
    if !ok||!finalOK||len(byKind[IRAppend])!=2||!first.op.Spread||!final.op.Spread||
        first.op.Symbol==0||int(first.op.Symbol)>=len(p.Symbols)||p.Symbols[first.op.Symbol].Object!=types.Universe.Lookup("append")||
        final.op.Symbol!=first.op.Symbol||len(first.op.Inputs)!=2||len(final.op.Inputs)!=2||
        !valueType(result(first),byteSlice)||!valueType(result(final),byteSlice)||
        !load(first.op.Inputs[0],dst,source.firstAppend.Args[0],first)||!load(first.op.Inputs[1],trailer,source.firstAppend.Args[1],first)||
        !load(final.op.Inputs[0],dst,source.finalAppend.Args[0],final){
        return fail("different exact two ordinary variadic byte append operations")
    }
    if len(byKind[IRStore])!=2||len(byKind[IRDeclare])!=1||len(byKind[IRZero])!=1{return fail("different complete destination/array write census")}
    var dstStore,bufferStore typedIRArchiveFocusEndianAppendOp
    for _,point:=range byKind[IRStore]{
        op:=point.op
        if len(op.Places)!=1||len(op.Inputs)!=1||len(op.Results)!=0{return fail("different actual private store")}
        if placeSlot(op.Places[0],dst)&&dstStore.op==nil{dstStore=point
        }else if placeSlot(op.Places[0],buffer)&&bufferStore.op==nil{bufferStore=point
        }else{return fail("unexpected write outside exact local descriptor/array slots")}
    }
    declaration,zero:=byKind[IRDeclare][0],byKind[IRZero][0]
    if dstStore.op==nil||bufferStore.op==nil||dstStore.op.Inputs[0]!=result(first)||!before(first,dstStore)||
        declaration.op.Symbol!=buffer||!matchesSpan(declaration.op,source.decl)||!matchesSpan(zero.op,source.decl)||
        !matchesSpan(bufferStore.op,source.decl)||bufferStore.op.Inputs[0]!=result(zero)||
        !valueType(result(zero),source.buffer.Type())||!before(dstStore,declaration)||!before(declaration,zero)||!before(zero,bufferStore){
        return fail("different exact local array declaration/zero/store sequence")
    }
    view,ok:=get(IRSliceView,source.bufferFirst)
    finalView,viewOK:=get(IRSliceView,source.bufferFinal)
    if !ok||!viewOK||len(byKind[IRSliceView])!=2||view.op.BoundMask!=0||finalView.op.BoundMask!=0||
        len(view.op.Inputs)!=0||len(finalView.op.Inputs)!=0||len(view.op.Places)!=1||len(finalView.op.Places)!=1||
        !placeSlot(view.op.Places[0],buffer)||!placeSlot(finalView.op.Places[0],buffer)||
        !valueType(result(view),byteSlice)||!valueType(result(finalView),byteSlice)||!before(bufferStore,view)||
        final.op.Inputs[1]!=result(finalView)||!before(finalView,final){return fail("different exact two views of one live local fixed byte array")}
    var global,methodRef typedIRArchiveFocusEndianAppendOp
    for _,point:=range all{
        site,e:=typedIREndianPlanSite(p,b,f,*point.op)
        if e!=nil{return fail(e.Error())}
        if site==nil{continue}
        if site.global!=nil&&site.global.variable==source.endian&&global.op==nil{global=point
        }else if site.method!=nil&&site.method.method==source.method&&methodRef.op==nil{methodRef=point
        }else{return fail("different actual canonical stock load/method inventory")}
    }
    call,ok:=get(IRCall,source.call)
    if !ok||len(byKind[IRCall])!=1||len(byKind[IRMethodRef])!=1||global.op==nil||methodRef.op==nil||
        methodRef.op.Receiver!=IRReceiverCopy||methodRef.op.DeclaringReceiver!=0||len(methodRef.op.FieldPath)!=0||
        methodRef.op.Instance==0||len(methodRef.op.Inputs)!=1||methodRef.op.Inputs[0]!=result(global)||
        !valueType(result(global),source.endian.Type())||!valueType(result(methodRef),source.bound)||
        !matchesSpan(methodRef.op,source.call.Fun)||!before(global,methodRef)||!before(methodRef,view)||
        call.op.Symbol!=0||call.op.Instance!=0||call.op.Receiver!=IRReceiverNone||call.op.Callee!=result(methodRef)||
        len(call.op.Results)!=0||len(call.op.Inputs)!=2||call.op.Inputs[0]!=result(view)||call.op.Ellipsis||
        !before(view,call)||!before(call,finalView){return fail("different actual sampled canonical stock method invocation")}
    instance:=b.Graph.Instance(methodRef.op.Instance)
    if instance==nil||instance.Origin!=source.method||!instance.External||len(instance.Args)!=0||
        b.functions[methodRef.op.Instance]!=methodRef.op.Symbol||
        !types.Identical(instance.Signature,method.signature){return fail("different exact opaque stock method instance")}
    // The lowerer may place the sampled global load at the method
    // selection span; the actual external Place still owns the exact
    // checked qualified value source, not a copied local variable.
    if len(global.op.Places)!=1||global.op.Places[0]==0||int(global.op.Places[0])>=len(f.Places)||
        f.Places[global.op.Places[0]].Span!=p.SpanNode(source.endianValue)||
        global.op.Span!=p.SpanNode(source.call.Fun){return fail("different exact checked stock receiver source")}
    scalar,ok:=get(IRConvert,source.scalar)
    scalarLen,lenOK:=get(IRLen,source.scalarLen)
    guardLen,guardOK:=get(IRLen,source.guard)
    cond,condOK:=get(IRBinary,source.condition)
    if !ok||!lenOK||!guardOK||!condOK||len(byKind[IRLen])!=2||len(byKind[IRBinary])!=1||
        scalarLen.op.Symbol==0||int(scalarLen.op.Symbol)>=len(p.Symbols)||p.Symbols[scalarLen.op.Symbol].Object!=types.Universe.Lookup("len")||
        guardLen.op.Symbol!=scalarLen.op.Symbol||len(scalarLen.op.Inputs)!=1||len(guardLen.op.Inputs)!=1||
        !load(scalarLen.op.Inputs[0],trailer,source.scalarLen.Args[0],scalarLen)||
        !load(guardLen.op.Inputs[0],trailer,source.guard.Args[0],guardLen)||
        !valueType(result(scalarLen),types.Typ[types.Int])||!valueType(result(guardLen),types.Typ[types.Int])||
        !before(view,scalarLen)||!before(call,producers[final.op.Inputs[0]])||!before(producers[final.op.Inputs[0]],finalView)||
        len(scalar.op.Inputs)!=1||scalar.op.Inputs[0]!=result(scalarLen)||!before(scalarLen,scalar)||!before(scalar,call)||
        call.op.Inputs[1]!=result(scalar)||!valueType(result(scalar),types.Typ[source.scalarKind])||
        cond.op.Token!=token.EQL||len(cond.op.Inputs)!=2||cond.op.Inputs[0]!=result(guardLen)||!before(guardLen,cond){
        return fail("different exact original trailer length guard and scalar conversion")
    }
    zeroInput:=producers[cond.op.Inputs[1]]
    zeroConst:=zeroInput
    if zeroConst.op!=nil&&zeroConst.op.Op==IRConvert&&len(zeroConst.op.Inputs)==1{zeroConst=producers[zeroConst.op.Inputs[0]]}
    if zeroConst.op==nil||zeroConst.op.Op!=IRConst||zeroConst.op.Constant==nil||zeroConst.op.Constant.Kind()!=constant.Int||
        constant.Sign(zeroConst.op.Constant)!=0||!before(zeroConst,cond){return fail("different actual empty guard zero")}
    // Only the exact source two return paths: early original descriptor
    // and final second append. No arbitrary additional CFG admission.
    var earlyReturn,finalReturn IRBlockID
    var earlyLoad typedIRArchiveFocusEndianAppendOp
    jumps:=map[IRBlockID]IRBlockID{}
    branchCount,returnCount:=0,0
    for bi:=1;bi<len(f.Blocks);bi++{
        block:=&f.Blocks[bi]
        t:=block.Term
        switch t.Kind{
        case IRBranch:
            branchCount++
            if block.ID!=cond.block||len(t.Inputs)!=1||t.Inputs[0]!=result(cond)||len(t.Targets)!=2{return fail("different actual empty guard terminator")}
        case IRJump:
            if len(t.Inputs)!=0||len(t.Targets)!=1{return fail("different verified jump")};jumps[block.ID]=t.Targets[0]
        case IRReturn:
            returnCount++
            if t.UseResultSlots||len(t.Inputs)!=1{return fail("different actual direct descriptor return")}
            if t.Span==p.SpanNode(source.emptyReturn)&&earlyReturn==0{
                v:=producers[t.Inputs[0]]
                if v.op==nil||v.op.Op!=IRLoad||len(v.op.Places)!=1||!placeSlot(v.op.Places[0],dst)||
                    v.block!=block.ID||!matchesSpan(v.op,ast.Unparen(source.emptyReturn.Results[0]))||!valueType(t.Inputs[0],byteSlice){
                    return fail("early return is not actual original destination descriptor")
                };earlyLoad=v;earlyReturn=block.ID
            }else if t.Span==p.SpanNode(source.finalReturn)&&finalReturn==0&&block.ID==final.block&&t.Inputs[0]==result(final){
                finalReturn=block.ID
            }else{return fail("different actual exact two descriptor returns")}
        default:return fail("unexpected verified terminator outside bounded two-return shape")
        }
    }
    if branchCount!=1||returnCount!=2||earlyReturn==0||finalReturn==0||cond.block!=f.Entry||cond.block==first.block{return fail("different exact two-path append CFG")}
    path:=func(start,target IRBlockID)bool{
        seen:=map[IRBlockID]bool{}
        for start!=0&&!seen[start]{
            if start==target{return true}
            seen[start]=true
            if int(start)>=len(f.Blocks)||len(f.Blocks[start].Instrs)!=0{return false}
            start=jumps[start]
        };return false
    }
    targets:=f.Blocks[cond.block].Term.Targets
    if !path(targets[0],earlyReturn)||!path(targets[1],first.block)||first.block!=finalReturn{
        return fail("different exact ordered empty/append branches")
    }
    // No unaccounted physical instruction or additional use of the
    // canonical sampled callable/new views: all rows are from the exact
    // checked source shape, including the optional constant conversion.
    accounted:=map[*IRInstr]bool{}
    for _,point:=range []typedIRArchiveFocusEndianAppendOp{guardLen,cond,zeroInput,zeroConst,
        producers[guardLen.op.Inputs[0]],earlyLoad,
        first,producers[first.op.Inputs[0]],producers[first.op.Inputs[1]],dstStore,
        declaration,zero,bufferStore,global,methodRef,view,scalarLen,producers[scalarLen.op.Inputs[0]],scalar,call,
        final,producers[final.op.Inputs[0]],finalView}{
        if point.op==nil{return fail("missing complete actual source-derived instruction")};accounted[point.op]=true
    }
    if len(accounted)!=len(all){return fail("unaccounted verified instruction outside exact byte append chain")}
    for _,point:=range all{if !accounted[point.op]{return fail("different complete verified physical instruction census")}}
    expectedUses:=map[IRValueID]int{result(global):1,result(methodRef):1,result(view):1,result(finalView):1,
        result(first):1,result(final):1,result(scalar):1}
    uses:=map[IRValueID]int{}
    for _,point:=range all{
        op:=point.op
        if _,ok:=expectedUses[op.Callee];ok{uses[op.Callee]++}
        for _,id:=range op.Inputs{if _,ok:=expectedUses[id];ok{uses[id]++}}
    }
    for _,place:=range f.Places[1:]{
        if expectedUses[place.Base]!=0||expectedUses[place.Index]!=0{return fail("protected sampled operand acquired projected use")}
    }
    for _,block:=range f.Blocks[1:]{for _,id:=range block.Term.Inputs{if _,ok:=expectedUses[id];ok{uses[id]++}}}
    if len(expectedUses)!=7{return fail("different unique physical result identities")}
    for id,n:=range expectedUses{if id==0||uses[id]!=n{return fail("different exact protected sampled operand use count")}}
    if e:=budget.spendReceipt(len(source.selection.Index()),source.lengthConst.Name(),source.constSHA,
        source.endian.Name(),source.method.Name());e!=nil{return fail(e.Error())}
    constUse:=p.SpanNode(source.lengthUse)
    if constUse.File==0{return fail("missing actual checked array extent use source")}
    return &typedIRArchiveLocalEndianAppendReceipt{ConstantName:source.lengthConst.Name(),ConstantValue:source.width,
        ConstantDeclarationStart:source.constStart,ConstantDeclarationEnd:source.constEnd,ConstantDeclarationSHA256:source.constSHA,
        ConstantUse:typedIRArchiveLocalIRSpan{Known:true,Start:constUse.Start,End:constUse.End},
        BufferSymbol:buffer,DestinationSymbol:dst,TrailerSymbol:trailer,Width:source.width,
        StockOwner:source.endian.Name(),StockMethod:source.method.Name(),StockSelection:append([]int(nil),source.selection.Index()...),
        StockReceiverPlace:global.op.Places[0],StockReceiverValue:result(global),StockCallableValue:result(methodRef),StockInstance:methodRef.op.Instance,
        PutView:result(view),PutScalar:result(scalar),FinalView:result(finalView),FirstAppendResult:result(first),
        FinalAppendResult:result(final),ReturnBlock:finalReturn,EmptyReturnBlock:earlyReturn},nil
}
