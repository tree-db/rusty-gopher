package compiler

import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
    "sort"
)

// Private prospective source/effect owner only. The selected fmt import
// is NOT removed and this receipt does not install a formatter or a
// standard-use edge. The separate dormant source witness and scheduler
// remain mandatory. No Go allocator/pool/GC parity is claimed.
type typedIRFlagDormantFmtSourceFacts struct {
    inventory *typedIRStockInventoryReceipt
    stock *types.Package
    imports,initializers []string
}
func (a *typedIRFlagDormantFmtSourceFacts) same(b *typedIRFlagDormantFmtSourceFacts) bool {
    return a!=nil&&b!=nil&&a.stock==b.stock&&a.inventory.same(b.inventory)&&
        reflect.DeepEqual(a.imports,b.imports)&&reflect.DeepEqual(a.initializers,b.initializers)
}
func typedIRFlagDormantFmtImports(pkg, dep *types.Package) bool {
    if pkg==nil||dep==nil{return false}
    n:=0
    for _,x:=range pkg.Imports(){if x==dep{n++}else if x==nil||x.Path()==dep.Path(){return false}}
    return n==1
}
func typedIRFlagDormantFmtKeys(m map[string]bool) []string {
    out:=[]string{}
    for k,v:=range m{if v{out=append(out,k)}}
    sort.Strings(out)
    return out
}

// Classify all five actual selected fmt initializers, including private
// scanner state and the two errors.New sites. These are source facts, NOT
// a declaration that fmt initialization is absent or has no effect.
func authenticateTypedIRFlagDormantFmtSource(p *IRProgram, canonical *types.Package) (*typedIRFlagDormantFmtSourceFacts,error) {
    fail:=func(s string)(*typedIRFlagDormantFmtSourceFacts,error){return nil,fmt.Errorf("unproved retained fmt source effects: %s",s)}
    if p==nil||p.StockProfile==nil||p.Compiler==nil||p.Compiler.ext==nil{return fail("ordinary selected stock transaction")}
    actual,err:=typedIRFlagBoundaryCanonicalStock(p,"fmt");if err!=nil||actual!=canonical||canonical==nil{return fail("canonical actual fmt import")}
    spec,ok:=typedIRErrorWrappingInventory("fmt");if !ok{return fail("actual selected fmt inventory")}
    inv,err:=authenticateTypedIRStockInventory(p.StockProfile,spec);if err!=nil{return nil,err}
    fs,files,err:=typedIRPrivateInitParseSelected(p.StockProfile,spec,inv);if err!=nil{return nil,err}
    info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
    conf:=types.Config{Importer:p.Compiler.ext,GoVersion:p.StockProfile.GoVersion,Sizes:p.GoSizes}
    checked,err:=conf.Check("fmt",fs,files,info);if err!=nil{return nil,err}
    if checked==nil||checked==canonical||!checked.Complete()||len(info.InitOrder)!=5{return fail("complete independent selected fmt initialization census")}
    syncPkg,err:=typedIRFlagBoundaryCanonicalStock(p,"sync");if err!=nil{return nil,err}
    errorsPkg,err:=typedIRFlagBoundaryCanonicalStock(p,"errors");if err!=nil{return nil,err}
    slicesPkg,err:=typedIRFlagBoundaryCanonicalStock(p,"slices");if err!=nil{return nil,err}
    if !typedIRFlagDormantFmtImports(checked,syncPkg)||!typedIRFlagDormantFmtImports(checked,errorsPkg)||
       !typedIRFlagDormantFmtImports(checked,slicesPkg){return fail("canonical actual fmt initializer and iter predecessor imports")}
    imports:=[]string{}
    for _,dep:=range checked.Imports(){if dep==nil{return fail("checked fmt import")};imports=append(imports,dep.Path())}
    if !typedIRStockInventorySameSet(imports,p.StockProfile.packages["fmt"].Imports){return fail("complete selected fmt import metadata")}
    sort.Strings(imports)
    for _,f:=range files{for _,decl:=range f.Decls{
        if fn,ok:=decl.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name.Name=="init"{return fail("unexpected explicit fmt initializer")}
    }}
    pool,ok:=syncPkg.Scope().Lookup("Pool").(*types.TypeName);if !ok{return fail("canonical sync Pool")}
    poolRecord,ok:=pool.Type().Underlying().(*types.Struct);if !ok{return fail("canonical sync Pool record")}
    var newField *types.Var
    for j:=0;j<poolRecord.NumFields();j++{f:=poolRecord.Field(j);if f.Name()=="New"{if newField!=nil{return fail("duplicate Pool New")};newField=f}}
    if newField==nil{return fail("canonical Pool New field")}
    errNew,ok:=errorsPkg.Scope().Lookup("New").(*types.Func)
    if !ok||errNew.Origin()!=errNew||!irStdSignature(typedIRStockCallableSignature(errNew.Type()),false,[]types.Type{types.Typ[types.String]},[]types.Type{types.Universe.Lookup("error").Type()}){return fail("canonical scanner errors.New")}
    checkPool:=func(v *types.Var,rhs ast.Expr,recordName string)bool{
        lit,ok:=rhs.(*ast.CompositeLit);if !ok||!types.Identical(v.Type(),pool.Type())||!types.Identical(info.TypeOf(lit),v.Type())||len(lit.Elts)!=1{return false}
        kv,ok:=lit.Elts[0].(*ast.KeyValueExpr);if !ok{return false}
        key,ok:=kv.Key.(*ast.Ident);if !ok||info.Uses[key]!=newField{return false}
        f,ok:=kv.Value.(*ast.FuncLit);if !ok||!types.Identical(info.TypeOf(f),newField.Type())||f.Body==nil||len(f.Body.List)!=1{return false}
        ret,ok:=f.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return false}
        call,ok:=ret.Results[0].(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
        id,ok:=call.Fun.(*ast.Ident);if !ok||info.Uses[id]!=types.Universe.Lookup("new"){return false}
        typ,ok:=call.Args[0].(*ast.Ident);if !ok{return false}
        record,ok:=checked.Scope().Lookup(recordName).(*types.TypeName)
        return ok&&info.Uses[typ]==record&&types.Identical(info.TypeOf(call),types.NewPointer(record.Type()))
    }
    checkSpace:=func(v *types.Var,rhs ast.Expr)bool{
        lit,ok:=rhs.(*ast.CompositeLit);if !ok||len(lit.Elts)!=10||!types.Identical(info.TypeOf(lit),v.Type()){return false}
        seq,ok:=v.Type().Underlying().(*types.Slice);if !ok{return false}
        pair,ok:=seq.Elem().Underlying().(*types.Array);if !ok||pair.Len()!=2||!types.Identical(pair.Elem(),types.Typ[types.Uint16]){return false}
        for _,elt:=range lit.Elts{if !typedIRMathPureConstantInit(info,elt){return false}}
        return true
    }
    checkError:=func(v *types.Var,rhs ast.Expr,want string)bool{
        if !types.Identical(v.Type(),types.Universe.Lookup("error").Type()){return false}
        call,ok:=rhs.(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
        sel,ok:=call.Fun.(*ast.SelectorExpr);if !ok||info.Selections[sel]!=nil||info.Uses[sel.Sel]!=errNew||!types.Identical(info.TypeOf(sel),errNew.Type()){return false}
        qual,ok:=sel.X.(*ast.Ident);if !ok{return false}
        pkg,ok:=info.Uses[qual].(*types.PkgName);if !ok||pkg.Pkg()!=checked||pkg.Imported()!=errorsPkg{return false}
        value:=info.Types[call.Args[0]].Value
        return value!=nil&&value.Kind()==constant.String&&constant.StringVal(value)==want&&types.Identical(info.TypeOf(call),v.Type())
    }
    names:=[]string{"ppFree","space","ssFree","errComplex","errBool"}
    seen:=map[*types.Var]bool{}
    for j,init:=range info.InitOrder{
        if init==nil||len(init.Lhs)!=1{return fail("actual single variable initializer")}
        v:=init.Lhs[0];name:=names[j]
        if v==nil||v.Name()!=name||v.Exported()||checked.Scope().Lookup(name)!=v||seen[v]{return fail("actual private fmt variable order")}
        seen[v]=true
        good:=false
        switch name{
        case "ppFree":good=checkPool(v,init.Rhs,"pp")
        case "space":good=checkSpace(v,init.Rhs)
        case "ssFree":good=checkPool(v,init.Rhs,"ss")
        case "errComplex":good=checkError(v,init.Rhs,"syntax error scanning complex number")
        case "errBool":good=checkError(v,init.Rhs,"syntax error scanning boolean")
        }
        if !good{return fail("different actual initializer shape: "+name)}
    }
    for _,name:=range checked.Scope().Names(){if v,ok:=checked.Scope().Lookup(name).(*types.Var);ok&&!seen[v]{return fail("additional stock fmt variable")}}
    for _,name:=range canonical.Scope().Names(){if v,ok:=canonical.Scope().Lookup(name).(*types.Var);ok&&v.Exported(){return fail("exported fmt state")}}
    return &typedIRFlagDormantFmtSourceFacts{inventory:inv,stock:canonical,imports:imports,initializers:names},nil
}

type typedIRFlagDormantFmtPrintSite struct {
    fn *IRFunction
    canonical *types.Func
    sourceCall *ast.CallExpr
    call,pack,box,argument typedIRNumErrorTupleSite
}
// Existing ordinary Println supports a verified pack. In this new
// composite startup receipt additionally require the one literal string
// source, actual private pack/box/sample, discarded result and no escape.
func typedIRFlagDormantFmtPrintln(q *typedIRInterfacePlanner,f *IRFunction,op IRInstr,canonical *types.Func)(typedIRFlagDormantFmtPrintSite,error){
    var out typedIRFlagDormantFmtPrintSite
    bad:=func()(typedIRFlagDormantFmtPrintSite,error){return out,fmt.Errorf("different actual ordinary literal Println effect")}
    p,b:=q.program,q.familyBindings
    packType:=types.NewSlice(types.Universe.Lookup("any").Type())
    if f==nil||f.Symbol!=p.Entry||canonical==nil||canonical.Pkg()==nil||canonical.Pkg().Scope().Lookup("Println")!=canonical||
      canonical.Origin()!=canonical||!typedIRNumErrorTupleDirectCall(op)||len(op.Inputs)!=1||len(op.Results)!=0||
      op.Token!=0||op.BoundMask!=0||op.Index!=0||op.Constant!=nil||len(op.CompositeKeys)!=0||
      int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].Object!=canonical||
      checkTypedIRStockExternalInstance(p,b,op)!=nil||!irStdSignature(typedIRStockCallableSignature(canonical.Type()),true,[]types.Type{packType},[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()})||
      op.Type==0||int(op.Type)>=len(p.Types)||!types.Identical(p.Types[op.Type].Go,canonical.Type()){return bad()}
    src:=p.SourcePackage(f.Package);if src==nil||src.Info==nil||f.Body==nil{return bad()}
    var call *ast.CallExpr
    matches:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if _,ok:=n.(*ast.FuncLit);ok{return false}
        st,ok:=n.(*ast.ExprStmt);if !ok{return true}
        c,ok:=ast.Unparen(st.X).(*ast.CallExpr)
        if !ok||p.SpanNode(c)!=op.Span||len(c.Args)!=1||!typedIRNumErrorTupleSourceSelector(src,c,canonical){return true}
        ref,ok:=b.Graph.Resolve(f.Instance,c.Fun)
        if !ok||ref.Kind!=typedIRDirectFunction||ref.Instance!=op.Instance||ref.Origin!=canonical||ref.Signature==nil||!types.Identical(ref.Signature,canonical.Type()){return true}
        call=c;matches++;return true
    })
    if matches!=1||call==nil{return bad()}
    literal,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit)
    if !ok||literal.Kind!=token.STRING{return bad()}
    cv:=src.Info.Types[literal].Value
    if cv==nil||cv.Kind()!=constant.String{return bad()}
    actual,yes:=typedIRNumErrorPrintfSite(f,op);if !yes{return bad()}
    pack,yes:=typedIRNumErrorTupleResult(f,op.Inputs[0])
    if !yes||pack.op.Op!=IRComposite||!typedIRNumErrorPrintfPlain(pack.op)||pack.op.Constant!=nil||len(pack.op.Places)!=0||
      pack.op.Index!=1||len(pack.op.Results)!=1||len(pack.op.Inputs)!=1||len(pack.op.CompositeKeys)!=1||len(pack.op.CompositeKeys[0])!=1||pack.op.CompositeKeys[0][0]!=0||
      pack.op.Span!=op.Span||!typedIRNumErrorTupleType(p,f,op.Inputs[0],packType)||typedIRNumErrorPrintfUses(f,op.Inputs[0])!=1{return bad()}
    bid:=pack.op.Inputs[0];box,yes:=typedIRNumErrorTupleResult(f,bid)
    if !yes||box.op.Op!=IRBox||!typedIRNumErrorPrintfPlain(box.op)||box.op.Constant!=nil||len(box.op.Places)!=0||box.op.Index!=0||
      len(box.op.CompositeKeys)!=0||len(box.op.Results)!=1||len(box.op.Inputs)!=1||box.op.Span!=op.Span||!typedIRNumErrorTupleType(p,f,bid,types.Universe.Lookup("any").Type())||typedIRNumErrorPrintfUses(f,bid)!=1{return bad()}
    v:=box.op.Inputs[0];sample,yes:=typedIRNumErrorTupleResult(f,v)
    if !yes||sample.op.Op!=IRConst||!typedIRNumErrorPrintfPlain(sample.op)||len(sample.op.Inputs)!=0||len(sample.op.Places)!=0||
      sample.op.Index!=0||len(sample.op.CompositeKeys)!=0||len(sample.op.Results)!=1||sample.op.Span!=p.SpanNode(literal)||
      sample.op.Constant==nil||sample.op.Constant.Kind()!=constant.String||constant.StringVal(sample.op.Constant)!=constant.StringVal(cv)||
      !typedIRNumErrorTupleType(p,f,v,types.Typ[types.String])||typedIRNumErrorPrintfUses(f,v)!=1||sample.block!=actual.block||box.block!=actual.block||pack.block!=actual.block||
      sample.row+1!=box.row||box.row+1!=pack.row||pack.row+1!=actual.row{return bad()}
    key:=typedIRFmtSite{fn:f,format:0,pack:op.Inputs[0],symbol:op.Symbol}
    pieces,ok:=q.fmtPieces[key];if !ok||pieces!=nil{return bad()}
    out=typedIRFlagDormantFmtPrintSite{f,canonical,call,actual,pack,box,sample}
    return out,nil
}

type typedIRFlagDormantFmtEffects struct {
    edge typedIRFlagBoundaryEdge
    stock *preparedTypedIRStock
    canonical,active,numberPkg *types.Package
    facts *typedIRFlagDormantFmtSourceFacts
    number *typedIRNumErrorOwner
    native *typedIRNumErrorReturnFamily
    printf []*typedIRNumErrorPrintfReceipt
    println []typedIRFlagDormantFmtPrintSite
    earlierClosure,fmtClosure,entryClosure []string
    iter *typedIRIterStartup
    due []IRPackageID
    order []IRPackageID
}
func (a *typedIRFlagDormantFmtEffects) same(b *typedIRFlagDormantFmtEffects)bool{
    return a!=nil&&b!=nil&&a.edge==b.edge&&a.stock==b.stock&&a.canonical==b.canonical&&a.active==b.active&&a.numberPkg==b.numberPkg&&a.facts.same(b.facts)&&
      a.number==b.number&&a.native==b.native&&reflect.DeepEqual(a.printf,b.printf)&&reflect.DeepEqual(a.println,b.println)&&
      reflect.DeepEqual(a.earlierClosure,b.earlierClosure)&&reflect.DeepEqual(a.fmtClosure,b.fmtClosure)&&reflect.DeepEqual(a.entryClosure,b.entryClosure)&&
      a.iter==b.iter&&reflect.DeepEqual(a.due,b.due)&&reflect.DeepEqual(a.order,b.order)
}

func prepareTypedIRFlagDormantFmtEffects(r *typedIRFlagStartupBoundary,s *preparedTypedIRStock,edge typedIRFlagBoundaryEdge)(*typedIRFlagDormantFmtEffects,error){
    fail:=func(s string)(*typedIRFlagDormantFmtEffects,error){return nil,fmt.Errorf("unproved dormant earlier fmt effect owner: %s",s)}
    if r==nil||s==nil||r.p==nil||r.b==nil||r.nomination==nil||s.program!=r.p||s.bindings!=r.b||s.owner==nil||
      s.owner.stock!=s||!s.matches(r.p,s.owner)||s.flagBool==nil||s.flagBool.boundary!=r||s.flagBool.plan!=r.nomination||
      !typedIRFlagBoolProfile(r.p,r.b)||len(r.order)!=2||len(r.prior)!=1||edge.id!=r.prior[0]||r.order[0]!=edge.id||r.order[1]!=r.owner||
      edge.source==nil||edge.dep==nil||edge.dep.Path()!="fmt"{return fail("same bounded earlier/entry flag transaction")}
    p,b,q:=r.p,r.b,s.owner
    g:=b.Graph
    earlier,active:=p.SourcePackage(edge.id),p.SourcePackage(r.owner)
    entry:=p.Function(p.Entry)
    if earlier==nil||earlier.Type!=edge.source||earlier.Info==nil||active==nil||active.Info==nil||active.Type==nil||
      active.Type==earlier.Type||entry==nil||entry!=r.nomination.entry||entry.Package!=r.owner||
      len(p.Packages)!=3||g.expanded!=len(g.instances)||len(g.order)!=2||g.order[0]!=earlier||g.order[1]!=active||
      len(p.Packages[edge.id].Globals)!=0||len(p.Packages[edge.id].InitOrder)!=0||len(p.Packages[edge.id].InitFuncs)!=0||
      p.Packages[edge.id].InitFunction!=0||len(earlier.Info.InitOrder)!=0||g.initOwners[earlier.Type]!=0{return fail("complete actual earlier source has no local initializer or state")}
    console,err:=typedIRFlagBoundaryCanonicalStock(p,"fmt")
    if err!=nil||console!=edge.dep||console!=r.nomination.console{return fail("same canonical selected fmt object")}
    number,err:=typedIRFlagBoundaryCanonicalStock(p,"strconv");if err!=nil{return nil,err}
    if len(earlier.Type.Imports())!=2||!typedIRFlagDormantFmtImports(earlier.Type,console)||!typedIRFlagDormantFmtImports(earlier.Type,number)||
      !typedIRFlagDormantFmtImports(active.Type,earlier.Type)||!typedIRFlagDormantFmtImports(active.Type,console)||
      !typedIRStockInventorySameSet(earlier.Imports,[]string{"fmt","strconv"})||
      q.standardUses[earlier.Type][console]||!q.standardUses[earlier.Type][number]||!q.ownsStandardImport(earlier.Type,number)||
      !q.standardUses[active.Type][console]||!q.ownsStandardImport(active.Type,console){return fail("actual canonical earlier strconv and active entry fmt owner")}
    // All stock reverse direct fmt importers must be the already-owned
    // flag provider; do not inherit a new opaque selected observer.
    for path,row:=range p.StockProfile.packages{
        n:=0;for _,dep:=range row.Imports{if dep=="fmt"{n++}}
        if (path=="flag"&&n!=1)||(path!="flag"&&n!=0){return fail("different selected opaque fmt importer")}
    }
    if s.flagBool.effects==nil||s.flagBool.effects.fmtPkg!=console{return fail("actual flag writable fmt effects")}
    if err:=s.flagBool.effects.revalidateFinal(s,r.nomination);err!=nil{return nil,err}
    facts,err:=authenticateTypedIRFlagDormantFmtSource(p,console);if err!=nil{return nil,err}
    o,proof:=q.nativeNumError,q.nativeReturned
    if o==nil||o.stockTxn!=s||o.stock!=number||len(o.owners)!=1||!o.owners[earlier.Type]||o.owners[active.Type]||
      o.parse==nil||proof==nil||len(proof.contracts)!=1||proof.contracts[0]==nil||o.revalidatePrepared(s)!=nil{return fail("independent actual earlier ParseUint owner")}
    native,ok:=proof.contracts[0].provider.(*typedIRNumErrorReturnFamily)
    if !ok||native==nil||native.printf==nil||native.origin!=o.parse{return fail("same sole retained actual ParseUint Printf effects")}
    if err:=typedIRRevalidateNativeReturnedClosedEffects(proof,s);err!=nil{return nil,err}
    result:=&typedIRFlagDormantFmtEffects{edge:edge,stock:s,canonical:console,active:active.Type,numberPkg:number,facts:facts,number:o,native:native}
    for _,x:=range native.printf.producers{if x.source!=earlier.Type{return fail("actual earlier native producer source")}}
    for _,x:=range native.printf.printf{
        if x==nil||x.f!=entry||x.source!=active||x.canonical==nil||x.canonical.Pkg()!=console||
          x.verb=='v'&&(x.tuple==nil||x.tuple.calleeSource!=earlier){return fail("actual entry Printf effects")}
        result.printf=append(result.printf,x)
    }
    if len(result.printf)==0{return fail("missing actual entry formatter")}
    // Physical selected local fmt calls and prepared fmtPieces must
    // coincide. Also require every actual entry source lexical fmt use
    // to belong to a checked call, not a dormant second observer.
    printfFn,_:=console.Scope().Lookup("Printf").(*types.Func)
    printlnFn,_:=console.Scope().Lookup("Println").(*types.Func)
    if printfFn==nil||printlnFn==nil{return fail("missing actual canonical entry fmt declarations")}
    observed:=map[*typedIRNumErrorPrintfReceipt]bool{}
    callRows:=map[typedIRFmtSite]bool{}
    sourceIDs:=map[*ast.Ident]bool{}
    remember:=func(c *ast.CallExpr)bool{
        sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok{return false}
        qual,ok:=ast.Unparen(sel.X).(*ast.Ident);if !ok||sourceIDs[qual]||sourceIDs[sel.Sel]{return false}
        sourceIDs[qual]=true;sourceIDs[sel.Sel]=true;return true
    }
    for _,f:=range p.Functions{for _,block:=range f.Blocks{for _,op:=range block.Instrs{
        if op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
        fn,_:=p.Symbols[op.Symbol].Object.(*types.Func)
        if fn==nil||fn.Pkg()!=console{continue}
        if f!=entry||op.Op!=IRCall||!p.Symbols[op.Symbol].External{return fail("foreign selected physical fmt operation")}
        var key typedIRFmtSite
        switch fn{
        case printfFn:
            var got *typedIRNumErrorPrintfReceipt
            for _,x:=range result.printf{if reflect.DeepEqual(x.call.op,op){if got!=nil{return fail("duplicate physical Printf")};got=x}}
            if got==nil||observed[got]||!remember(got.sourceCall){return fail("missing unique actual retained Printf source effect")}
            observed[got]=true;key=typedIRFmtSite{fn:f,format:op.Inputs[0],pack:op.Inputs[1],symbol:op.Symbol}
        case printlnFn:
            x,err:=typedIRFlagDormantFmtPrintln(q,f,op,fn);if err!=nil{return nil,err}
            if !remember(x.sourceCall){return fail("duplicate actual Println source")}
            result.println=append(result.println,x);key=typedIRFmtSite{fn:f,format:0,pack:op.Inputs[0],symbol:op.Symbol}
        default:return fail("unexpected actual local fmt operation")
        }
        if callRows[key]{return fail("duplicate physical formatter site")};callRows[key]=true
    }}}
    if len(observed)!=len(result.printf){return fail("missing actual selected Printf effect")}
    for key:=range q.fmtPieces{
        if key.symbol==0||int(key.symbol)>=len(p.Symbols){return fail("invalid prepared formatter site")}
        fn,_:=p.Symbols[key.symbol].Object.(*types.Func)
        if fn!=nil&&fn.Pkg()==console&&!callRows[key]{return fail("foreign prepared fmt piece")}
    }
    seenIDs:=map[*ast.Ident]bool{}
    for _,file:=range active.Files{
        if file==nil{return fail("missing actual entry fmt source file")}
        ast.Inspect(file,func(n ast.Node)bool{
            id,ok:=n.(*ast.Ident);if !ok{return true}
            obj:=active.Info.Uses[id]
            match:=obj!=nil&&obj.Pkg()==console
            if pn,ok:=obj.(*types.PkgName);ok&&pn.Imported()==console{match=true}
            if match{seenIDs[id]=true}
            return true
        })
    }
    if !reflect.DeepEqual(seenIDs,sourceIDs){return fail("unaccounted actual entry fmt source use")}
    // Preserve the original direct edge and actual full graph. A cut is
    // used only as a NEGATIVE check proving this is not the old redundant
    // strconv case. No production graph or metadata mutation occurs.
    full,err:=typedIRFlagBoundaryStockClosure(p,[]string{"fmt","strconv"});if err!=nil{return nil,err}
    cut,err:=typedIRFlagBoundaryStockClosure(p,[]string{"strconv"});if err!=nil{return nil,err}
    fmtClosure,err:=typedIRFlagBoundaryStockClosure(p,[]string{"fmt"});if err!=nil{return nil,err}
    entryClosure,err:=typedIRFlagBoundaryStockClosure(p,[]string{"flag","fmt","os","strconv"});if err!=nil{return nil,err}
    if !full["fmt"]||!full["iter"]||cut["fmt"]||cut["iter"]||len(cut)>=len(full)||!fmtClosure["iter"]{return fail("actual nonredundant earlier fmt dependency and existing iter predecessor")}
    for name:=range full{if !entryClosure[name]{return fail("actual complete entry stock closure")}}
    if len(entryClosure)!=len(p.StockProfile.packages){return fail("unexpected selected stock closure")}
    result.earlierClosure=typedIRFlagDormantFmtKeys(full)
    result.fmtClosure=typedIRFlagDormantFmtKeys(fmtClosure)
    result.entryClosure=typedIRFlagDormantFmtKeys(entryClosure)
    iter:=s.iterStartup;actions:=s.initializationActions()
    if iter==nil||iter.stock!=s||!iter.dueFor(edge.id)||!iter.dueFor(r.owner)||s.flagBool.dueFor(edge.id)||
      len(actions)==0||actions[0]!=iter||
      (!s.flagBool.ready&&len(actions)!=1)||(s.flagBool.ready&&(len(actions)!=2||actions[1]!=s.flagBool||!s.flagBool.dueFor(r.owner))){return fail("actual earlier iter then entry flag action order")}
    if err:=iter.revalidate();err!=nil{return nil,err}
    due,err:=typedIRIterDuePackages(p);if err!=nil{return nil,err}
    if !reflect.DeepEqual(due,r.order)||!reflect.DeepEqual(due,iter.due){return fail("actual iter due at original earlier fmt import and entry")}
    result.iter=iter;result.due=append([]IRPackageID(nil),due...);result.order=append([]IRPackageID(nil),r.order...)
    return result,nil
}
