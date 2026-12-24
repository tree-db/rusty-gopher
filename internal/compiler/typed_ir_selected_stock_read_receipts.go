package compiler

// Source/call receipts for the existing canonical native errors.New
// and stateless direct LittleEndian readers. They do not emit a new
// implementation or select a dependency startup owner. In particular
// a New result owns fresh immutable error text/identity, but a Go
// package variable receiving it is ordinary mutable interface storage.
// The future explicitly selected dependency effect transaction must
// separately authorize these source/operation receipts, real actions
// and unrepresented observers. No change to default stock admission.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "path/filepath"
)

// Bind one actual final prepared typed graph and independently
// authenticated selected physical source owner. An unresolved private
// transitive startup dependency is NOT authorized by this operation
// source check. It remains in the enclosing capsule effect ledger.
func typedIRSelectedStockOperationSource(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,path string)(*typedIRCheckedStockStartupSource,error){
    if s==nil||s.program==nil||s.owner==nil||s.owner.program!=s.program||s.owner.inventoryPending||
        s.bindings==nil||s.bindings.Program!=s.program||s.bindings.Graph==nil||
        s.profile==nil||s.profile!=s.program.StockProfile||
        (s.owner.stock!=nil&&s.owner.stock!=s)||g==nil||g.program!=s.program||g.planner!=s.owner||g.profile!=s.profile{
        return nil,fmt.Errorf("different actual selected stock operation/source transaction")
    }
    owner:=g.owners[path]
    if owner==nil||owner.Path()!=path||!owner.Complete()||
        !s.program.StockPaths[path]||s.program.packageIDs[owner]!=0{
        return nil,fmt.Errorf("missing actual selected stock operation source owner")
    }
    actual,err:=s.owner.actualStockPackage(path);if err!=nil{return nil,err}
    if actual!=owner{return nil,fmt.Errorf("different actual canonical selected stock operation source")}
    if err=g.revalidateSource();err!=nil{return nil,err}
    return checkTypedIRStockStartupSource(g,owner)
}

func typedIRSelectedStockPhysicalImport(g *typedIRStockDependencyGraph,source *Package,file IRFileID,
    dep *types.Package,expression ast.Expr)(typedIRStockStartupRoot,error){
    var zero typedIRStockStartupRoot
    if g==nil||g.program==nil||source==nil||source.Type==nil||source.Info==nil||dep==nil||expression==nil||
        file==0||int(file)>=len(g.program.Files)||g.program.Files[file].Package!=g.program.packageIDs[source.Type]{
        return zero,fmt.Errorf("missing actual selected stock operation import edge")
    }
    var pkgName *types.PkgName
    dot:=false
    switch x:=ast.Unparen(expression).(type){
    case *ast.Ident:dot=true
    case *ast.SelectorExpr:
        qualifier,_:=ast.Unparen(x.X).(*ast.Ident)
        if qualifier==nil||source.Info.Selections[x]!=nil{return zero,fmt.Errorf("different selected stock source expression")}
        pkgName,_=source.Info.Uses[qualifier].(*types.PkgName)
        if pkgName==nil||pkgName.Imported()!=dep{return zero,fmt.Errorf("different selected stock source qualifier")}
    default:return zero,fmt.Errorf("different selected stock source import expression")
    }
    found:=false
    for _,edge:=range g.roots{
        if edge.source!=g.program.packageIDs[source.Type]||edge.file!=file||
            edge.owner!=source.Type||edge.dep!=dep||edge.syntax==nil{continue}
        actual:=source.Info.PkgNameOf(edge.syntax)
        if actual==nil||actual.Imported()!=dep||actual.Pkg()!=source.Type||
            (!dot&&actual!=pkgName)||(dot&&actual.Name()!="."){continue}
        if found||edge.span!=g.program.SpanNode(edge.syntax){return zero,fmt.Errorf("different actual physical stock import edge")}
        zero=edge;found=true
    }
    if !found{return zero,fmt.Errorf("missing actual selected stock source direct import edge")}
    return zero,nil
}

// A result use proof does not establish a nonnil referent, global
// immutability or arbitrary interprocedural escape permission. It
// only authenticates this original lowered single sample/consumer.
func typedIRSelectedStockOnlyValueUse(f *IRFunction,v IRValueID,block IRBlockID,index int,callee bool)bool{
    if f==nil||len(f.Places)==0||len(f.Blocks)==0||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return false}
    uses:=0
    for _,place:=range f.Places[1:]{if place.Base==v||place.Index==v{return false}}
    for _,b:=range f.Blocks[1:]{
        for j,op:=range b.Instrs{
            if op.Callee==v{
                if !callee||b.ID!=block||j!=index{return false};uses++
            }
            for _,input:=range op.Inputs{
                if input!=v{continue}
                if callee||b.ID!=block||j!=index{return false};uses++
            }
        }
        for _,input:=range b.Term.Inputs{if input==v{return false}}
    }
    return uses==1
}

func typedIRSelectedStockUniqueProducer(f *IRFunction,v IRValueID,block IRBlockID,index int)bool{
    if f==nil||len(f.Places)==0||len(f.Blocks)==0||v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return false}
    count:=0
    for _,b:=range f.Blocks[1:]{for j,i:=range b.Instrs{for _,id:=range i.Results{
        if id==v{
            if b.ID!=block||j!=index{return false}
            count++
        }
    }}}
    return count==1
}

type typedIRSelectedTextErrorInitStore struct{
    source *Package
    initializer *types.Initializer
    variable *types.Var
    ordinal int
    symbol IRSymbolID
    block IRBlockID
    storeIndex int
    place IRPlaceID
    value IRValueID
}

// When the actual error constructor is the complete one-result
// original package initializer, prove its ordinary immediate IRStore
// to the exact package variable. This is not a new native startup
// action, and does not assert the variable cannot change afterwards.
// Calls nested in another original initializer or ordinary body
// remain ordinary constructor sites, without this extra receipt.
func typedIRSelectedTextErrorInit(site *typedIRCheckedExternalFunctionSite)(*typedIRSelectedTextErrorInitStore,error){
    if site==nil||site.program==nil||site.caller==nil||site.source==nil||site.source.Info==nil||site.expression==nil{
        return nil,fmt.Errorf("missing actual selected text error constructor site")
    }
    p,f:=site.program,site.caller
    if !f.InitOwner{return nil,nil}
    var init *types.Initializer;ordinal:=-1
    for j,row:=range site.source.Info.InitOrder{
        if row==nil||row.Rhs==nil{return nil,fmt.Errorf("missing actual initializer source row")}
        if ast.Unparen(row.Rhs)==site.expression{
            if init!=nil{return nil,fmt.Errorf("duplicate actual text error initializer source row")}
            init,ordinal=row,j
        }
    }
    if init==nil{return nil,nil}
    // Do not manufacture a variable store for a discarded blank.
    if len(init.Lhs)!=1||init.Lhs[0]==nil{return nil,fmt.Errorf("different actual text error initializer arity")}
    variable:=init.Lhs[0]
    if variable.Name()=="_"{return nil,nil}
    errorType:=types.Universe.Lookup("error").Type()
    if variable.Pkg()!=site.source.Type||variable.Parent()!=site.source.Type.Scope()||
        !types.Identical(variable.Type(),errorType){return nil,nil}
    if f.Package==0||int(f.Package)>=len(p.Packages)||p.Packages[f.Package].InitFunction!=f.Symbol||
        len(site.instruction.Results)!=1||site.block==0||int(site.block)>=len(f.Blocks){
        return nil,fmt.Errorf("different actual text error package initializer function")
    }
    value:=site.instruction.Results[0]
    storeIndex:=site.index+1
    block:=f.Blocks[site.block]
    if storeIndex>=len(block.Instrs){return nil,fmt.Errorf("missing actual text error initializer store")}
    store:=block.Instrs[storeIndex]
    if store.Op!=IRStore||len(store.Places)!=1||len(store.Inputs)!=1||store.Inputs[0]!=value||
        len(store.Results)!=0||store.Span!=p.SpanNode(init.Rhs)||
        !typedIRSelectedStockOnlyValueUse(f,value,site.block,storeIndex,false){
        return nil,fmt.Errorf("different actual text error initializer value/store")
    }
    placeID:=store.Places[0]
    symbol:=p.symbolIDs[variable]
    if placeID==0||int(placeID)>=len(f.Places)||symbol==0||int(symbol)>=len(p.Symbols){
        return nil,fmt.Errorf("missing actual text error global place/symbol")
    }
    place,row:=f.Places[placeID],p.Symbols[symbol]
    if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=symbol||place.Parent!=0||place.Base!=0||
        place.Index!=0||len(place.Field)!=0||place.Type==0||int(place.Type)>=len(p.Types)||
        row.ID!=symbol||row.Object!=variable||row.Kind!=IRSymbolVar||!row.Global||row.External||
        row.Package!=f.Package||row.Type!=place.Type||!types.Identical(p.Types[place.Type].Go,errorType){
        return nil,fmt.Errorf("different actual text error global initialized place")
    }
    return &typedIRSelectedTextErrorInitStore{source:site.source,initializer:init,variable:variable,
        ordinal:ordinal,symbol:symbol,block:site.block,storeIndex:storeIndex,place:placeID,value:value},nil
}

type typedIRSelectedTextErrorCallReceipt struct{
    site *typedIRCheckedExternalFunctionSite
    initializer *typedIRSelectedTextErrorInitStore
}
type typedIRSelectedTextErrorCalls struct{
    stock *preparedTypedIRStock
    graph *typedIRStockDependencyGraph
    owner *types.Package
    constructor *types.Func
    errorMethod typedIRMethodID
    sites []typedIRSelectedTextErrorCallReceipt
}

func prepareTypedIRSelectedTextErrorCalls(s *preparedTypedIRStock,g *typedIRStockDependencyGraph)(*typedIRSelectedTextErrorCalls,error){
    source,err:=typedIRSelectedStockOperationSource(s,g,"errors");if err!=nil{return nil,err}
    p,q:=s.program,s.owner
    ctor,err:=proveTypedIRStockTextErrorConstructor(q,source);if err!=nil{return nil,err}
    out:=&typedIRSelectedTextErrorCalls{stock:s,graph:g,owner:source.owner,constructor:ctor.exportedNew,errorMethod:ctor.method}
    if ctor.exportedNew==nil||ctor.exportedNew.Pkg()!=source.owner||ctor.method==0{return nil,fmt.Errorf("missing canonical source text error constructor")}
    for _,f:=range p.Functions{if f==nil||len(f.Blocks)==0{return nil,fmt.Errorf("missing actual lowered text error caller")}
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=ctor.exportedNew{continue}
            site,err:=typedIRCheckedDirectDependencyFunctionCall(s.bindings,f,block.ID,index,ctor.exportedNew)
            if err!=nil{return nil,err}
            if _,err=typedIRSelectedStockPhysicalImport(g,site.source,i.Span.File,source.owner,site.expression.Fun);err!=nil{return nil,err}
            plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil{return nil,err}
            if plan==nil||plan.kind!=typedIRStdErrorNew||plan.errorMethod!=ctor.method||
                !q.standardUses[site.source.Type][source.owner]{
                return nil,irUnsupported(i.Span,"different actual standalone text error operation owner")
            }
            if err=s.checkExternalInstance(i);err!=nil{return nil,err}
            localInit,err:=typedIRSelectedTextErrorInit(site);if err!=nil{return nil,err}
            out.sites=append(out.sites,typedIRSelectedTextErrorCallReceipt{site:site,initializer:localInit})
        }}
    }
    // This particular operation receipt is meaningful only for
    // actual retained New sites, not an import-only pseudo operation.
    if len(out.sites)==0{return nil,fmt.Errorf("missing actual selected text error constructor calls")}
    return out,nil
}

func(r *typedIRSelectedTextErrorCalls) revalidate(s *preparedTypedIRStock)error{
    if r==nil||s==nil||r.stock!=s||!s.matches(s.program,s.owner){return fmt.Errorf("different final text error call transaction")}
    n,err:=prepareTypedIRSelectedTextErrorCalls(s,r.graph);if err!=nil{return err}
    if r.owner!=n.owner||r.constructor!=n.constructor||r.errorMethod!=n.errorMethod||len(r.sites)!=len(n.sites){
        return fmt.Errorf("different final selected text error operation census")
    }
    for j,a:=range r.sites{
        b:=n.sites[j]
        if !a.site.same(b.site)||(a.initializer==nil)!=(b.initializer==nil)||
            (a.initializer!=nil&&*a.initializer!=*b.initializer){
            return fmt.Errorf("different final actual text error source/initializer site")
        }
    }
    return nil
}

// Source proof for the real stateless, initially zero, selected
// LittleEndian value and its original fixed-width read declarations.
// Current generated bound-value receiver/read kernel is reused. This
// does not authorize writes, addresses, arbitrary ByteOrder dispatch,
// BigEndian/NativeEndian or other binary APIs for the proposed capsule.
type typedIRSelectedLittleEndianSource struct{
    source *typedIRCheckedStockStartupSource
    sourceVariable *types.Var
    actual *typedIREndianOwner
    methods map[*types.Func]int
    puts map[*types.Func]int
}

func prepareTypedIRSelectedLittleEndianSource(s *preparedTypedIRStock,g *typedIRStockDependencyGraph)(*typedIRSelectedLittleEndianSource,error){
    return prepareTypedIRSelectedLittleEndianOperationSource(s,g,false)
}
func prepareTypedIRSelectedLittleEndianReadWriteSource(s *preparedTypedIRStock,g *typedIRStockDependencyGraph)(*typedIRSelectedLittleEndianSource,error){
    return prepareTypedIRSelectedLittleEndianOperationSource(s,g,true)
}
func prepareTypedIRSelectedLittleEndianOperationSource(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,readWrite bool)(*typedIRSelectedLittleEndianSource,error){
    source,err:=typedIRSelectedStockOperationSource(s,g,"encoding/binary");if err!=nil{return nil,err}
    fail:=func()(*typedIRSelectedLittleEndianSource,error){return nil,fmt.Errorf("different actual selected canonical little-endian source")}
    // Reuse the existing physical source pins. The actual graph
    // independently checks selected metadata, compiled/ignored source
    // sets and the same canonical source root; no second pin table or
    // activation of the unrelated NativeEndian/Append/Decode providers.
    if s.profile.GoOS!="linux"||s.profile.GoArch!="amd64"||source.node==nil||
        source.node.inventory==nil||source.node.spec.path!="encoding/binary"||
        source.node.spec.name!="binary"||len(source.node.spec.sources)!=4||
        !typedIRStockInventorySameSet(source.node.spec.selected,[]string{"binary.go","native_endian_little.go","varint.go"}){
        return fail()
    }
    for _,name:=range []string{"binary.go","native_endian_little.go","native_endian_big.go","varint.go"}{
        if source.node.spec.sources[name]==""{return fail()}
    }
    root,err:=filepath.EvalSymlinks(s.profile.GoRoot);if err!=nil{return nil,err}
    if source.node.inventory.root!=root||source.node.inventory.dir!=filepath.Join(root,"src","encoding","binary"){return fail()}
    if err=typedIREndianStockProfile(s.profile);err!=nil{return nil,err}
    canonical,_:=source.owner.Scope().Lookup("LittleEndian").(*types.Var)
    actual,err:=typedIREndianVariable(s.program,canonical);if err!=nil{return nil,err}
    variable,_:=source.checked.Scope().Lookup("LittleEndian").(*types.Var)
    if actual==nil||!actual.little||variable==nil||variable.Pkg()!=source.checked||variable.Parent()!=source.checked.Scope(){
        return fail()
    }
    named,_:=types.Unalias(variable.Type()).(*types.Named)
    if named==nil||named.Obj()==nil||named.Obj().Pkg()!=source.checked||named.Obj().Name()!="littleEndian"||
        typedIRParamLen(named.TypeParams())!=0{return fail()}
    shape,_:=named.Underlying().(*types.Struct)
    if shape==nil||shape.NumFields()!=0{return fail()}
    declarations:=0
    for _,file:=range source.files{for _,raw:=range file.Decls{
        gen,_:=raw.(*ast.GenDecl);if gen==nil||gen.Tok!=token.VAR{continue}
        for _,spec:=range gen.Specs{
            row,_:=spec.(*ast.ValueSpec);if row==nil{continue}
            for _,id:=range row.Names{if source.info.Defs[id]==variable{
                if len(row.Names)!=1||len(row.Values)!=0||row.Type==nil||
                    !types.Identical(source.info.TypeOf(row.Type),named){return fail()}
                declarations++
            }}
        }
    }}
    if declarations!=1{return fail()}
    for _,init:=range source.info.InitOrder{
        if init==nil{return fail()};for _,lhs:=range init.Lhs{if lhs==variable{return fail()}}
    }
    if typedIRStockRootHasWriteOrAddress(source.files,source.info,map[types.Object]bool{variable:true}){return fail()}
    out:=&typedIRSelectedLittleEndianSource{source:source,sourceVariable:variable,actual:actual,methods:map[*types.Func]int{},puts:map[*types.Func]int{}}
    for _,width:=range []int{2,4,8}{
        name:=fmt.Sprintf("Uint%d",8*width)
        originalSel:=types.NewMethodSet(named).Lookup(source.checked,name)
        actualSel:=types.NewMethodSet(actual.receiver).Lookup(source.owner,name)
        if originalSel==nil||actualSel==nil{return fail()}
        original,_:=originalSel.Obj().(*types.Func);method,_:=actualSel.Obj().(*types.Func)
        if original==nil||method==nil||original.Pkg()!=source.checked||method.Pkg()!=source.owner{return fail()}
        sourceSig,_:=original.Type().(*types.Signature)
        methodSig,_:=method.Type().(*types.Signature)
        if sourceSig==nil||methodSig==nil||sourceSig.Recv()==nil||methodSig.Recv()==nil||
            !types.Identical(sourceSig.Recv().Type(),named)||!types.Identical(methodSig.Recv().Type(),actual.receiver){return fail()}
        sourceNorm,actualNorm:=typedIRSignatureWithoutReceiver(sourceSig),typedIRSignatureWithoutReceiver(methodSig)
        if sourceNorm==nil||actualNorm==nil||!types.Identical(sourceNorm,actualNorm){return fail()}
        plan,err:=typedIREndianMethodPlan(s.program,method);if err!=nil{return nil,err}
        if plan==nil||plan.owner.variable!=canonical||plan.method.Origin()!=method.Origin()||plan.width!=width||plan.put{return fail()}
        d:=source.declaration(original)
        if d==nil||d.Body==nil||len(d.Body.List)!=2||sourceSig.Params().Len()!=1||sourceSig.Results().Len()!=1{return fail()}
        guard,_:=d.Body.List[0].(*ast.AssignStmt);ret,_:=d.Body.List[1].(*ast.ReturnStmt)
        if guard==nil||guard.Tok!=token.ASSIGN||len(guard.Lhs)!=1||len(guard.Rhs)!=1||
            ret==nil||len(ret.Results)!=1||!types.Identical(source.info.TypeOf(ret.Results[0]),sourceSig.Results().At(0).Type()){return fail()}
        blank,_:=guard.Lhs[0].(*ast.Ident);read,_:=ast.Unparen(guard.Rhs[0]).(*ast.IndexExpr)
        if blank==nil||blank.Name!="_"||read==nil||
            typedIRStockRootExprObject(read.X,source.info)!=sourceSig.Params().At(0)||
            !types.Identical(source.info.TypeOf(read),types.Typ[types.Uint8]){return fail()}
        tv:=source.info.Types[read.Index];if tv.Value==nil||tv.Value.Kind()!=constant.Int{return fail()}
        last,ok:=constant.Int64Val(tv.Value);if !ok||last!=int64(width-1){return fail()}
        // Complete source body remains pinned; existing native renderer
        // retains the actual last-byte guard before any word reads.
        out.methods[method.Origin()]=width
    }
    if readWrite{
        // A separate explicit selected read/write scope. The ordinary
        // provider already implements these exact fixed-width kernels.
        // Authenticate their actual original source/receiver/typed value
        // assignments here; no new ByteOrder/Append/Decode/address grant.
        for _,width:=range []int{2,8}{
            name:=fmt.Sprintf("PutUint%d",8*width)
            originalSel:=types.NewMethodSet(named).Lookup(source.checked,name)
            actualSel:=types.NewMethodSet(actual.receiver).Lookup(source.owner,name)
            if originalSel==nil||actualSel==nil{return fail()}
            original,_:=originalSel.Obj().(*types.Func);method,_:=actualSel.Obj().(*types.Func)
            if original==nil||method==nil||original.Pkg()!=source.checked||method.Pkg()!=source.owner{return fail()}
            ss,_:=original.Type().(*types.Signature);ms,_:=method.Type().(*types.Signature)
            if ss==nil||ms==nil||ss.Recv()==nil||ms.Recv()==nil||
                !types.Identical(ss.Recv().Type(),named)||!types.Identical(ms.Recv().Type(),actual.receiver){return fail()}
            a,b:=typedIRSignatureWithoutReceiver(ss),typedIRSignatureWithoutReceiver(ms)
            if a==nil||b==nil||!types.Identical(a,b){return fail()}
            plan,err:=typedIREndianMethodPlan(s.program,method);if err!=nil{return nil,err}
            if plan==nil||plan.owner.variable!=canonical||plan.method.Origin()!=method.Origin()||
                plan.width!=width||!plan.put||!typedIRSelectedLittleEndianPutSource(source,source.declaration(original),ss,width){return fail()}
            out.puts[method.Origin()]=width
        }
    }
    return out,nil
}

// The checked Go source uses the last-byte bounds guard before any
// store, then one ordinary byte conversion/store per offset. The
// actual original declaring signature and entire file are separately
// pinned above; this proves the width, word slot and shift order.
func typedIRSelectedLittleEndianPutSource(source *typedIRCheckedStockStartupSource,d *ast.FuncDecl,sig *types.Signature,width int)bool{
    if source==nil||source.info==nil||d==nil||d.Body==nil||sig==nil||
        (width!=2&&width!=8)||sig.Params().Len()!=2||sig.Results().Len()!=0||len(d.Body.List)!=width+1{return false}
    byts,word:=sig.Params().At(0),sig.Params().At(1)
    info:=source.info
    at:=func(e ast.Expr,index int)bool{
        x,_:=ast.Unparen(e).(*ast.IndexExpr)
        if x==nil||typedIRStockRootExprObject(x.X,info)!=byts||
            !types.Identical(info.TypeOf(x),types.Typ[types.Uint8]){return false}
        tv:=info.Types[x.Index]
        if tv.Value==nil||tv.Value.Kind()!=constant.Int{return false}
        n,ok:=constant.Int64Val(tv.Value);return ok&&n==int64(index)
    }
    guard,_:=d.Body.List[0].(*ast.AssignStmt)
    if guard==nil||guard.Tok!=token.ASSIGN||len(guard.Lhs)!=1||len(guard.Rhs)!=1{return false}
    blank,_:=guard.Lhs[0].(*ast.Ident)
    if blank==nil||blank.Name!="_"||!at(guard.Rhs[0],width-1){return false}
    for j:=0;j<width;j++{
        stmt,_:=d.Body.List[j+1].(*ast.AssignStmt)
        if stmt==nil||stmt.Tok!=token.ASSIGN||len(stmt.Lhs)!=1||len(stmt.Rhs)!=1||!at(stmt.Lhs[0],j){return false}
        call,_:=ast.Unparen(stmt.Rhs[0]).(*ast.CallExpr)
        if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1||
            !info.Types[call.Fun].IsType()||!types.Identical(info.TypeOf(call.Fun),types.Typ[types.Uint8])||
            !types.Identical(info.TypeOf(call),types.Typ[types.Uint8]){return false}
        expr:=ast.Unparen(call.Args[0])
        if !types.Identical(info.TypeOf(expr),word.Type()){return false}
        if j==0{
            if typedIRStockRootExprObject(expr,info)!=word{return false}
        }else{
            shift,_:=expr.(*ast.BinaryExpr)
            if shift==nil||shift.Op!=token.SHR||typedIRStockRootExprObject(shift.X,info)!=word{return false}
            tv:=info.Types[shift.Y];if tv.Value==nil||tv.Value.Kind()!=constant.Int{return false}
            value,ok:=constant.Int64Val(tv.Value);if !ok||value!=int64(8*j){return false}
        }
    }
    return true
}

type typedIRSelectedLittleEndianCall struct{
    site *typedIRCheckedMethodSite
    loadIndex,invokeIndex int
    width int
    put bool
    sample,callable,input,word,result IRValueID
    call *ast.CallExpr
}
type typedIRSelectedLittleEndianCalls struct{
    stock *preparedTypedIRStock
    graph *typedIRStockDependencyGraph
    owner *types.Package
    variable *types.Var
    sites []typedIRSelectedLittleEndianCall
    readWrite bool
}
type typedIRSelectedEndianPosition struct{
    function *IRFunction
    block IRBlockID
    index int
}

// Direct native source shape used by this first explicit readonly
// dependency boundary: the actual stock value is sampled from the
// canonical original global by an ordinary IRLoad, the existing
// checked MethodVal captures it, and the sole actual direct syntax
// invocation consumes that same Func value. Existing general saved
// methods, generic constraint methods and BigEndian/NativeEndian
// providers are not changed or implicitly admitted by this receipt.
func prepareTypedIRSelectedLittleEndianCalls(s *preparedTypedIRStock,g *typedIRStockDependencyGraph)(*typedIRSelectedLittleEndianCalls,error){
    return prepareTypedIRSelectedLittleEndianOperationCalls(s,g,false)
}
func prepareTypedIRSelectedLittleEndianReadWriteCalls(s *preparedTypedIRStock,g *typedIRStockDependencyGraph)(*typedIRSelectedLittleEndianCalls,error){
    return prepareTypedIRSelectedLittleEndianOperationCalls(s,g,true)
}
func prepareTypedIRSelectedLittleEndianOperationCalls(s *preparedTypedIRStock,g *typedIRStockDependencyGraph,readWrite bool)(*typedIRSelectedLittleEndianCalls,error){
    source,err:=prepareTypedIRSelectedLittleEndianOperationSource(s,g,readWrite);if err!=nil{return nil,err}
    p,q:=s.program,s.owner
    owner,variable:=source.source.owner,source.actual.variable
    out:=&typedIRSelectedLittleEndianCalls{stock:s,graph:g,owner:owner,variable:variable,readWrite:readWrite}
    loads:=map[typedIRSelectedEndianPosition]bool{}
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)==0||len(f.Places)==0{return nil,fmt.Errorf("missing actual selected endian caller")}
        rootPlaces:=map[IRPlaceID]bool{}
        for _,place:=range f.Places[1:]{
            if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols)&&p.Symbols[place.Symbol].Object==variable{
                if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0{
                    return nil,fmt.Errorf("unrepresented selected little-endian root place")
                }
                rootPlaces[place.ID]=true
            }
        }
        for _,place:=range f.Places[1:]{if rootPlaces[place.Parent]{return nil,fmt.Errorf("unrepresented selected endian root projection")}}
        for _,symbol:=range append(append([]IRSymbolID(nil),f.Captures...),f.CapturedCells...){
            if symbol!=0&&int(symbol)<len(p.Symbols)&&p.Symbols[symbol].Object==variable{
                return nil,fmt.Errorf("unrepresented selected endian root capture")
            }
        }
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            plan,err:=typedIREndianPlanSite(p,s.bindings,f,i);if err!=nil{return nil,err}
            for _,place:=range i.Places{
                if rootPlaces[place]&&(plan==nil||plan.global==nil||i.Op!=IRLoad){
                    return nil,irUnsupported(i.Span,"unrepresented selected little-endian root use")
                }
            }
            if plan==nil{
                // No operation on another canonical binary object
                // gains permission from the selected endian source.
                if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
                    obj:=p.Symbols[i.Symbol].Object
                    if obj!=nil&&obj.Pkg()==owner{return nil,irUnsupported(i.Span,"unrepresented selected binary operation")}
                }
                continue
            }
            fail:=func()(*typedIRSelectedLittleEndianCalls,error){
                return nil,irUnsupported(i.Span,"unproved selected direct canonical little-endian read")
            }
            pos:=typedIRSelectedEndianPosition{f,block.ID,index}
            if plan.global!=nil{
                if plan.global.variable!=variable||!plan.global.little{return fail()}
                loads[pos]=false
                continue
            }
            if plan.method==nil||plan.method.owner.variable!=variable||
                i.Receiver!=IRReceiverCopy||len(i.FieldPath)!=0||len(i.Inputs)!=1||len(i.Results)!=1||index==0{return fail()}
            put:=plan.method.put
            argc:=1
            if put{
                if !readWrite||source.puts[plan.method.method.Origin()]!=plan.method.width{return fail()}
                argc=2
            }else if source.methods[plan.method.method.Origin()]!=plan.method.width{return fail()}
            site,err:=s.bindings.checkedBoundMethodSite(f,i);if err!=nil{return nil,err}
            if site==nil||site.ref.Origin!=plan.method.method.Origin()||site.selector==nil||site.source==nil||
                site.ref.ReceiverBase==nil||!q.standardUses[site.source.Type][owner]{return fail()}
            receiver:=ast.Unparen(site.ref.ReceiverBase)
            if receiver!=ast.Unparen(site.selector.X)||
                typedIRStockRootExprObject(receiver,site.source.Info)!=variable{return fail()}
            if _,err=typedIRSelectedStockPhysicalImport(g,site.source,i.Span.File,owner,receiver);err!=nil{return nil,err}
            if err=s.checkExternalInstance(i);err!=nil{return nil,err}
            // Ordinary selectedReceiver loads using the whole method
            // selector span; its direct symbol Place uses the original
            // receiver expression span. Do not confuse the latter
            // with the distinct constraint-mode sampling contract.
            loadPos:=typedIRSelectedEndianPosition{f,block.ID,index-1}
            used,ok:=loads[loadPos];if !ok||used{return fail()}
            load:=block.Instrs[index-1]
            sample:=i.Inputs[0]
            if load.Op!=IRLoad||len(load.Results)!=1||load.Results[0]!=sample||len(load.Places)!=1||
                load.Span!=i.Span||!typedIRSelectedStockUniqueProducer(f,sample,block.ID,index-1)||
                !typedIRSelectedStockOnlyValueUse(f,sample,block.ID,index,false){return fail()}
            placeID:=load.Places[0]
            if placeID==0||int(placeID)>=len(f.Places){return fail()}
            place:=f.Places[placeID]
            if place.ID!=placeID||place.Kind!=IRPlaceSymbol||
                place.Span!=p.SpanNode(receiver)||f.Values[sample].Span!=load.Span||place.Symbol==0||
                int(place.Symbol)>=len(p.Symbols)||p.Symbols[place.Symbol].Object!=variable{return fail()}
            loads[loadPos]=true
            // Direct source invocation only for this selected capsule.
            // The ordinary method reference's generic callable result
            // remains exactly the existing evaluated native Func ABI.
            file:=p.Files[i.Span.File]
            var callExpr *ast.CallExpr;count:=0
            ast.Inspect(file.AST,func(n ast.Node)bool{
                c,ok:=n.(*ast.CallExpr)
                if ok&&ast.Unparen(c.Fun)==site.selector{callExpr=c;count++}
                return true
            })
            if count!=1||callExpr==nil||callExpr.Ellipsis.IsValid()||len(callExpr.Args)!=argc{return fail()}
            caller,_:=typedIRMethodSiteSourceOwner(s.bindings,f,callExpr)
            if caller!=site.source{return fail()}
            callable:=i.Results[0]
            invokeIndex:=-1;var invoke IRInstr
            for j:=index+1;j<len(block.Instrs);j++{
                op:=block.Instrs[j]
                if op.Callee==callable{
                    if invokeIndex!=-1{return fail()}
                    invokeIndex=j;invoke=op
                }
            }
            if invokeIndex<0||invoke.Op!=IRCall||invoke.Symbol!=0||invoke.Instance!=0||invoke.Closure!=0||
                invoke.Receiver!=IRReceiverNone||invoke.DeclaringReceiver!=0||len(invoke.FieldPath)!=0||
                len(invoke.Places)!=0||invoke.Spread||invoke.Ellipsis||len(invoke.Inputs)!=argc||
                (put&&len(invoke.Results)!=0)||(!put&&len(invoke.Results)>1)||
                invoke.Span!=p.SpanNode(callExpr)||invoke.Type==0||int(invoke.Type)>=len(p.Types)||
                !typedIRStockBoundSignatureMatches(p.Types[invoke.Type].Go,plan.method.signature)||
                !typedIRSelectedStockUniqueProducer(f,callable,block.ID,index)||
                !typedIRSelectedStockOnlyValueUse(f,callable,block.ID,invokeIndex,true){return fail()}
            input:=invoke.Inputs[0]
            actual,err:=irInterfaceValueType(p,f,input);if err!=nil{return nil,err}
            if !types.Identical(actual,plan.method.signature.Params().At(0).Type()){return fail()}
            argumentIndex:=-1
            for j:=index+1;j<invokeIndex;j++{
                for _,id:=range block.Instrs[j].Results{if id==input{
                    if argumentIndex!=-1{return fail()};argumentIndex=j
                }}
            }
            if argumentIndex<0||!typedIRSelectedStockUniqueProducer(f,input,block.ID,argumentIndex){return fail()}
            var word,result IRValueID
            if put{
                word=invoke.Inputs[1]
                actual,err=irInterfaceValueType(p,f,word);if err!=nil{return nil,err}
                if !types.Identical(actual,plan.method.signature.Params().At(1).Type()){return fail()}
                wordIndex:=-1
                for j:=argumentIndex+1;j<invokeIndex;j++{
                    for _,id:=range block.Instrs[j].Results{if id==word{
                        if wordIndex!=-1{return fail()};wordIndex=j
                    }}
                }
                if wordIndex<0||!typedIRSelectedStockUniqueProducer(f,word,block.ID,wordIndex){return fail()}
            }
            if len(invoke.Results)==1{
                result=invoke.Results[0]
                actual,err=irInterfaceValueType(p,f,result);if err!=nil{return nil,err}
                if !types.Identical(actual,plan.method.signature.Results().At(0).Type())||
                    !typedIRSelectedStockUniqueProducer(f,result,block.ID,invokeIndex){return fail()}
            }
            out.sites=append(out.sites,typedIRSelectedLittleEndianCall{site:site,loadIndex:index-1,
                invokeIndex:invokeIndex,width:plan.method.width,put:put,sample:sample,callable:callable,input:input,word:word,result:result,call:callExpr})
        }}
    }
    if len(out.sites)==0{return nil,fmt.Errorf("missing actual selected direct little-endian reads")}
    for _,used:=range loads{if !used{return nil,fmt.Errorf("unrepresented selected little-endian global value load")}}
    return out,nil
}

func(r *typedIRSelectedLittleEndianCalls) revalidate(s *preparedTypedIRStock)error{
    if r==nil||s==nil||r.stock!=s||!s.matches(s.program,s.owner){return fmt.Errorf("different final little-endian call transaction")}
    n,err:=prepareTypedIRSelectedLittleEndianOperationCalls(s,r.graph,r.readWrite);if err!=nil{return err}
    if r.owner!=n.owner||r.variable!=n.variable||r.readWrite!=n.readWrite||len(r.sites)!=len(n.sites){
        return fmt.Errorf("different final selected little-endian call census")
    }
    for j,a:=range r.sites{
        b:=n.sites[j]
        if !a.site.same(b.site)||a.loadIndex!=b.loadIndex||
            a.invokeIndex!=b.invokeIndex||a.width!=b.width||a.put!=b.put||a.sample!=b.sample||a.callable!=b.callable||
            a.input!=b.input||a.word!=b.word||a.result!=b.result||a.call!=b.call{
            return fmt.Errorf("different final selected direct little-endian source/call site")
        }
    }
    return nil
}
