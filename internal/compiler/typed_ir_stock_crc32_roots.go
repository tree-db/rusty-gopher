package compiler

// Three actual selected crc32 source roots and the bounded closed
// callback effect proof. This is not a stock operation, sync/CPU
// startup, hardware replacement or dependency initialization grant.
import (
    _ "embed"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "path/filepath"
)

//go:embed runtime/go_crc32_roots.rs
var typedIRCRC32RootsRust []byte

type typedIRCRC32RootKind uint8
const(
    crc32RootCastagnoliOnce typedIRCRC32RootKind=iota+1
    crc32RootIEEETable
    crc32RootIEEEOnce
)
type typedIRCRC32RootAction struct{
    kind typedIRCRC32RootKind
    source,exported *types.Var
    site typedIRStockStartupLocalSite
    initIndex int
}
type typedIRCRC32RootEffects struct{
    source *typedIRCRC32Source
    actualTable *types.Named
    actualIEEE *types.Var
    actions []typedIRCRC32RootAction
    // Private zero locals and selected assembly/CPU/other dependency
    // obligations are not discharged by these three actual actions.
    remainingZero []typedIRStockStartupLocalSite
}

func typedIRCRC32TableType(pkg *types.Package)(*types.Named,error){
    name,_:=pkg.Scope().Lookup("Table").(*types.TypeName)
    if name==nil||name.Pkg()!=pkg{return nil,fmt.Errorf("missing actual CRC Table")}
    table,_:=types.Unalias(name.Type()).(*types.Named)
    if table==nil||table.Obj()!=name||typedIRParamLen(table.TypeParams())!=0||
        table.TypeArgs()!=nil&&table.TypeArgs().Len()!=0{return nil,fmt.Errorf("different actual CRC Table identity")}
    a,_:=table.Underlying().(*types.Array)
    if a==nil||a.Len()!=256||!types.Identical(a.Elem(),types.Typ[types.Uint32]){
        return nil,fmt.Errorf("different actual CRC Table array")
    }
    return table,nil
}

func typedIRCRC32Constant(pkg *types.Package,name string,n uint64)(*types.Const,error){
    c,_:=pkg.Scope().Lookup(name).(*types.Const)
    if c==nil||c.Pkg()!=pkg||c.Val()==nil||c.Val().Kind()!=constant.Int{return nil,fmt.Errorf("missing actual CRC constant %s",name)}
    actual,ok:=constant.Uint64Val(c.Val())
    if !ok||actual!=n{return nil,fmt.Errorf("different actual CRC polynomial")}
    return c,nil
}

func typedIRCRC32Function(pkg *types.Package,name string,args,results []types.Type)(*types.Func,*types.Signature,error){
    f,_:=pkg.Scope().Lookup(name).(*types.Func)
    if f==nil||f.Pkg()!=pkg||f.Origin()!=f{return nil,nil,fmt.Errorf("missing actual CRC function %s",name)}
    sig,_:=f.Type().(*types.Signature)
    if sig==nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        !irStdSignature(sig,false,args,results){return nil,nil,fmt.Errorf("different actual CRC function signature: %s",name)}
    return f,sig,nil
}
func typedIRCRC32Var(pkg *types.Package,name string,t types.Type)(*types.Var,error){
    v,_:=pkg.Scope().Lookup(name).(*types.Var)
    if v==nil||v.Pkg()!=pkg||!types.Identical(v.Type(),t){return nil,fmt.Errorf("different actual CRC source variable: %s",name)}
    return v,nil
}
func typedIRCRC32Obj(s *typedIRCRC32Source,e ast.Expr,obj types.Object)bool{
    return e!=nil&&obj!=nil&&typedIRStockRootExprObject(e,s.info)==obj
}
func typedIRCRC32Int(s *typedIRCRC32Source,e ast.Expr,want int64)bool{
    if e==nil{return false}
    tv:=s.info.Types[e]
    if tv.Value==nil||tv.Value.Kind()!=constant.Int{return false}
    v,ok:=constant.Int64Val(tv.Value);return ok&&v==want
}
func typedIRCRC32Call(s *typedIRCRC32Source,e ast.Expr,fn types.Object,args ...types.Object)bool{
    if e==nil{return false}
    c,_:=ast.Unparen(e).(*ast.CallExpr)
    if c==nil||c.Ellipsis.IsValid()||!typedIRCRC32Obj(s,c.Fun,fn)||len(c.Args)!=len(args){return false}
    for j,a:=range args{if !typedIRCRC32Obj(s,c.Args[j],a){return false}}
    return true
}
func typedIRCRC32Assign(s *typedIRCRC32Source,stmt ast.Stmt,dst types.Object)ast.Expr{
    a,_:=stmt.(*ast.AssignStmt)
    if a==nil||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1||!typedIRCRC32Obj(s,a.Lhs[0],dst){return nil}
    return a.Rhs[0]
}
func typedIRCRC32Def(s *typedIRCRC32Source,stmt ast.Stmt)(*types.Var,ast.Expr){
    a,_:=stmt.(*ast.AssignStmt)
    if a==nil||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{return nil,nil}
    id,_:=a.Lhs[0].(*ast.Ident);if id==nil{return nil,nil}
    v,_:=s.info.Defs[id].(*types.Var);return v,a.Rhs[0]
}
func typedIRCRC32Loop(s *typedIRCRC32Source,loop *ast.ForStmt,end int64)*types.Var{
    if loop==nil||loop.Body==nil{return nil}
    v,zero:=typedIRCRC32Def(s,loop.Init)
    c,_:=loop.Cond.(*ast.BinaryExpr);post,_:=loop.Post.(*ast.IncDecStmt)
    if v==nil||!types.Identical(v.Type(),types.Typ[types.Int])||!typedIRCRC32Int(s,zero,0)||
        c==nil||c.Op!=token.LSS||!typedIRCRC32Obj(s,c.X,v)||!typedIRCRC32Int(s,c.Y,end)||
        post==nil||post.Tok!=token.INC||!typedIRCRC32Obj(s,post.X,v){return nil}
    return v
}
func typedIRCRC32ShiftOne(s *typedIRCRC32Source,e ast.Expr,v *types.Var)bool{
    if e==nil{return false}
    shift,_:=ast.Unparen(e).(*ast.BinaryExpr)
    return shift!=nil&&shift.Op==token.SHR&&typedIRCRC32Obj(s,shift.X,v)&&typedIRCRC32Int(s,shift.Y,1)
}

// Exact checked direct table allocator and bounded source recurrence.
func proveTypedIRCRC32TableAllocator(s *typedIRCRC32Source,table *types.Named)(*types.Func,error){
    fail:=func()(*types.Func,error){return nil,fmt.Errorf("different actual selected CRC table allocation recurrence")}
    u32:=types.Typ[types.Uint32];ptr:=types.NewPointer(table)
    makeTable,makeSig,err:=typedIRCRC32Function(s.checked,"simpleMakeTable",[]types.Type{u32},[]types.Type{ptr});if err!=nil{return nil,err}
    populate,populateSig,err:=typedIRCRC32Function(s.checked,"simplePopulateTable",[]types.Type{u32,ptr},nil);if err!=nil{return nil,err}
    d:=s.declaration(makeTable)
    if d==nil||d.Body==nil||len(d.Body.List)!=3{return fail()}
    t,created:=typedIRCRC32Def(s,d.Body.List[0])
    if t==nil||!types.Identical(t.Type(),ptr)||created==nil||!types.Identical(s.info.TypeOf(created),ptr){return fail()}
    newCall,_:=ast.Unparen(created).(*ast.CallExpr)
    if newCall==nil||newCall.Ellipsis.IsValid()||len(newCall.Args)!=1||
        !typedIRCRC32Obj(s,newCall.Fun,types.Universe.Lookup("new"))||!typedIRCRC32Obj(s,newCall.Args[0],table.Obj()){return fail()}
    fill,_:=d.Body.List[1].(*ast.ExprStmt);ret,_:=d.Body.List[2].(*ast.ReturnStmt)
    if fill==nil||!typedIRCRC32Call(s,fill.X,populate,makeSig.Params().At(0),t)||
        ret==nil||len(ret.Results)!=1||!typedIRCRC32Obj(s,ret.Results[0],t){return fail()}

    d=s.declaration(populate)
    if d==nil||d.Body==nil||len(d.Body.List)!=1{return fail()}
    outer,_:=d.Body.List[0].(*ast.ForStmt);i:=typedIRCRC32Loop(s,outer,256)
    if i==nil||len(outer.Body.List)!=3{return fail()}
    word,rhs:=typedIRCRC32Def(s,outer.Body.List[0])
    if word==nil||!types.Identical(word.Type(),u32)||rhs==nil{return fail()}
    convert,_:=ast.Unparen(rhs).(*ast.CallExpr)
    if convert==nil||convert.Ellipsis.IsValid()||len(convert.Args)!=1||!typedIRCRC32Obj(s,convert.Args[0],i){return fail()}
    tv:=s.info.Types[ast.Unparen(convert.Fun)]
    if !tv.IsType()||!types.Identical(tv.Type,u32){return fail()}
    inner,_:=outer.Body.List[1].(*ast.ForStmt);j:=typedIRCRC32Loop(s,inner,8)
    if j==nil||len(inner.Body.List)!=1{return fail()}
    branch,_:=inner.Body.List[0].(*ast.IfStmt)
    if branch==nil||branch.Init!=nil||branch.Body==nil||len(branch.Body.List)!=1{return fail()}
    cond,_:=branch.Cond.(*ast.BinaryExpr)
    if cond==nil||cond.Op!=token.EQL||!typedIRCRC32Int(s,cond.Y,1){return fail()}
    and,_:=ast.Unparen(cond.X).(*ast.BinaryExpr)
    if and==nil||and.Op!=token.AND||!typedIRCRC32Obj(s,and.X,word)||!typedIRCRC32Int(s,and.Y,1){return fail()}
    next:=typedIRCRC32Assign(s,branch.Body.List[0],word)
    if next==nil{return fail()}
    xor,_:=ast.Unparen(next).(*ast.BinaryExpr)
    if xor==nil||xor.Op!=token.XOR||!typedIRCRC32ShiftOne(s,xor.X,word)||!typedIRCRC32Obj(s,xor.Y,populateSig.Params().At(0)){return fail()}
    other,_:=branch.Else.(*ast.BlockStmt)
    if other==nil||len(other.List)!=1{return fail()}
    step,_:=other.List[0].(*ast.AssignStmt)
    if step==nil||step.Tok!=token.SHR_ASSIGN||len(step.Lhs)!=1||len(step.Rhs)!=1||
        !typedIRCRC32Obj(s,step.Lhs[0],word)||!typedIRCRC32Int(s,step.Rhs[0],1){return fail()}
    store,_:=outer.Body.List[2].(*ast.AssignStmt)
    if store==nil||store.Tok!=token.ASSIGN||len(store.Lhs)!=1||len(store.Rhs)!=1||
        !typedIRCRC32Obj(s,store.Rhs[0],word){return fail()}
    index,_:=ast.Unparen(store.Lhs[0]).(*ast.IndexExpr)
    if index==nil||!typedIRCRC32Obj(s,index.X,populateSig.Params().At(1))||!typedIRCRC32Obj(s,index.Index,i){return fail()}
    return makeTable,nil
}

func typedIRCRC32Site(s *typedIRCRC32Source,v *types.Var)(typedIRStockStartupLocalSite,error){
    var site typedIRStockStartupLocalSite;found:=false
    for _,f:=range s.files{for _,d:=range f.Decls{
        gen,_:=d.(*ast.GenDecl);if gen==nil||gen.Tok!=token.VAR{continue}
        for _,spec:=range gen.Specs{
            vs,_:=spec.(*ast.ValueSpec);if vs==nil{continue}
            for _,id:=range vs.Names{if s.info.Defs[id]==v{
                if found{return site,fmt.Errorf("duplicate actual CRC root source declaration")}
                pos:=s.fs.PositionFor(id.Pos(),false)
                site=typedIRStockStartupLocalSite{file:filepath.Base(pos.Filename),offset:pos.Offset,kind:"variable",name:id.Name}
                found=true
            }}
        }
    }}
    if !found{return site,fmt.Errorf("missing actual CRC root source declaration")}
    return site,nil
}

// Exact checked two closed OnceFunc initializer bodies. The selected
// source arch branch and software branch are both retained as proof
// obligations. The isolated runtime uses the actual portable private
// slicing-table state; selecting it requires the separate complete
// CPU/provider observer equivalence proof, not a fake no-op callback.
func proveTypedIRCRC32OnceCallback(s *typedIRCRC32Source,lit *ast.FuncLit,cast bool,
    makeTable,sliceMake,sliceUpdate *types.Func,poly *types.Const,table,table8,update,have *types.Var)error{
    fail:=func()error{return fmt.Errorf("different actual CRC private OnceFunc callback")}
    if lit==nil||lit.Body==nil{return fail()}
    sig,_:=s.info.TypeOf(lit).(*types.Signature)
    if sig==nil||!irStdSignature(sig,false,nil,nil){return fail()}
    u32:=types.Typ[types.Uint32];byts:=types.NewSlice(types.Typ[types.Uint8])
    suffix:="IEEE";branchAt:=0
    if cast{
        suffix="Castagnoli";branchAt=1
        if len(lit.Body.List)!=3||!typedIRCRC32Call(s,typedIRCRC32Assign(s,lit.Body.List[0],table),makeTable,poly){return fail()}
    }else if len(lit.Body.List)!=1{return fail()}
    available,_,err:=typedIRCRC32Function(s.checked,"archAvailable"+suffix,nil,[]types.Type{types.Typ[types.Bool]});if err!=nil{return err}
    archInit,_,err:=typedIRCRC32Function(s.checked,"archInit"+suffix,nil,nil);if err!=nil{return err}
    archUpdate,_,err:=typedIRCRC32Function(s.checked,"archUpdate"+suffix,[]types.Type{u32,byts},[]types.Type{u32});if err!=nil{return err}
    branch,_:=lit.Body.List[branchAt].(*ast.IfStmt)
    if branch==nil||branch.Init!=nil||branch.Body==nil||len(branch.Body.List)!=2||!typedIRCRC32Call(s,branch.Cond,available){return fail()}
    invoke,_:=branch.Body.List[0].(*ast.ExprStmt)
    if invoke==nil||!typedIRCRC32Call(s,invoke.X,archInit)||!typedIRCRC32Obj(s,typedIRCRC32Assign(s,branch.Body.List[1],update),archUpdate){return fail()}
    fallback,_:=branch.Else.(*ast.BlockStmt)
    if fallback==nil||len(fallback.List)!=2||
        !typedIRCRC32Call(s,typedIRCRC32Assign(s,fallback.List[0],table8),sliceMake,poly){return fail()}
    fn,_:=typedIRCRC32Assign(s,fallback.List[1],update).(*ast.FuncLit)
    if fn==nil||fn.Body==nil||len(fn.Body.List)!=1{return fail()}
    fSig,_:=s.info.TypeOf(fn).(*types.Signature)
    ret,_:=fn.Body.List[0].(*ast.ReturnStmt)
    if fSig==nil||!irStdSignature(fSig,false,[]types.Type{u32,byts},[]types.Type{u32})||
        ret==nil||len(ret.Results)!=1||
        !typedIRCRC32Call(s,ret.Results[0],sliceUpdate,fSig.Params().At(0),table8,fSig.Params().At(1)){return fail()}
    if cast{
        mark,_:=lit.Body.List[2].(*ast.ExprStmt)
        if mark==nil{return fail()}
        call,_:=mark.X.(*ast.CallExpr)
        if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1{return fail()}
        sel,_:=call.Fun.(*ast.SelectorExpr)
        if sel==nil||!typedIRCRC32Obj(s,sel.X,have){return fail()}
        actual:=s.info.Selections[sel];expected:=types.NewMethodSet(types.NewPointer(have.Type())).Lookup(nil,"Store")
        if actual==nil||expected==nil||actual.Kind()!=types.MethodVal{return fail()}
        af,_:=actual.Obj().(*types.Func);ef,_:=expected.Obj().(*types.Func)
        if af==nil||ef==nil||af.Origin()!=ef.Origin()||af.Pkg()!=s.dep("sync/atomic")||
            !irStdSignature(typedIRSignatureWithoutReceiver(actual.Type()),false,[]types.Type{types.Typ[types.Bool]},nil){return fail()}
        tv:=s.info.Types[call.Args[0]]
        if tv.Value==nil||tv.Value.Kind()!=constant.Bool||!constant.BoolVal(tv.Value){return fail()}
    }
    return nil
}

// This source-only receipt is not a native operation or startup grant.
// Its explicit capsule consumer must supply independently checked selected
// owner, caller/root readonly evidence, and a complete effect projection.
func prepareTypedIRCRC32RootSourceEffects(q *typedIRInterfacePlanner)(*typedIRCRC32RootEffects,error){
    s,err:=prepareTypedIRCRC32Source(q);if err!=nil{return nil,err}
    fail:=func()(*typedIRCRC32RootEffects,error){return nil,fmt.Errorf("different actual selected CRC eager/lazy initialization")}
    table,err:=typedIRCRC32TableType(s.checked);if err!=nil{return nil,err}
    actualTable,err:=typedIRCRC32TableType(s.owner);if err!=nil{return nil,err}
    ieee,err:=typedIRCRC32Constant(s.checked,"IEEE",0xedb88320);if err!=nil{return nil,err}
    cast,err:=typedIRCRC32Constant(s.checked,"Castagnoli",0x82f63b78);if err!=nil{return nil,err}
    if _,err=typedIRCRC32Constant(s.owner,"IEEE",0xedb88320);err!=nil{return nil,err}
    if _,err=typedIRCRC32Constant(s.owner,"Castagnoli",0x82f63b78);err!=nil{return nil,err}
    public,err:=typedIRCRC32Var(s.checked,"IEEETable",types.NewPointer(table));if err!=nil{return nil,err}
    exported,err:=typedIRCRC32Var(s.owner,"IEEETable",types.NewPointer(actualTable));if err!=nil{return nil,err}
    makeTable,err:=proveTypedIRCRC32TableAllocator(s,table);if err!=nil{return nil,err}
    slicingName,_:=s.checked.Scope().Lookup("slicing8Table").(*types.TypeName)
    if slicingName==nil||slicingName.Pkg()!=s.checked{return fail()}
    slicing,_:=types.Unalias(slicingName.Type()).(*types.Named)
    if slicing==nil||slicing.Obj()!=slicingName{return fail()}
    array,_:=slicing.Underlying().(*types.Array)
    if array==nil||array.Len()!=8||!types.Identical(array.Elem(),table){return fail()}
    u32:=types.Typ[types.Uint32];byts:=types.NewSlice(types.Typ[types.Uint8]);slicePtr:=types.NewPointer(slicing)
    sliceMake,_,err:=typedIRCRC32Function(s.checked,"slicingMakeTable",[]types.Type{u32},[]types.Type{slicePtr});if err!=nil{return nil,err}
    sliceUpdate,_,err:=typedIRCRC32Function(s.checked,"slicingUpdate",[]types.Type{u32,slicePtr,byts},[]types.Type{u32});if err!=nil{return nil,err}
    // Actual checked source update helpers, plus pinned full defining
    // source and its observed portable recurrence. No uncovered
    // arbitrary *Table or hardware behavior is admitted here.
    if _,_,err=typedIRCRC32Function(s.checked,"simpleUpdate",[]types.Type{u32,types.NewPointer(table),byts},[]types.Type{u32});err!=nil{return nil,err}
    castTable,err:=typedIRCRC32Var(s.checked,"castagnoliTable",types.NewPointer(table));if err!=nil{return nil,err}
    cast8,err:=typedIRCRC32Var(s.checked,"castagnoliTable8",slicePtr);if err!=nil{return nil,err}
    ieee8,err:=typedIRCRC32Var(s.checked,"ieeeTable8",slicePtr);if err!=nil{return nil,err}
    updateSig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(types.NewVar(0,nil,"",u32),types.NewVar(0,nil,"",byts)),
        types.NewTuple(types.NewVar(0,nil,"",u32)),false)
    castUpdate,err:=typedIRCRC32Var(s.checked,"updateCastagnoli",updateSig);if err!=nil{return nil,err}
    ieeeUpdate,err:=typedIRCRC32Var(s.checked,"updateIEEE",updateSig);if err!=nil{return nil,err}
    atom:=s.dep("sync/atomic")
    if atom==nil{return fail()}
    boolName,_:=atom.Scope().Lookup("Bool").(*types.TypeName)
    if boolName==nil||boolName.Pkg()!=atom{return fail()}
    have,err:=typedIRCRC32Var(s.checked,"haveCastagnoli",boolName.Type());if err!=nil{return nil,err}
    emptySig:=types.NewSignatureType(nil,nil,nil,nil,nil,false)
    castOnce,err:=typedIRCRC32Var(s.checked,"castagnoliInitOnce",emptySig);if err!=nil{return nil,err}
    ieeeOnce,err:=typedIRCRC32Var(s.checked,"ieeeInitOnce",emptySig);if err!=nil{return nil,err}
    syncPkg:=s.dep("sync");if syncPkg==nil{return fail()}
    onceFunc,_,err:=typedIRCRC32Function(syncPkg,"OnceFunc",[]types.Type{emptySig},[]types.Type{emptySig});if err!=nil{return nil,err}
    out:=&typedIRCRC32RootEffects{source:s,actualTable:actualTable,actualIEEE:exported}
    actualRoots:=map[*types.Var]typedIRCRC32RootKind{public:crc32RootIEEETable,castOnce:crc32RootCastagnoliOnce,ieeeOnce:crc32RootIEEEOnce}
    seen:=map[*types.Var]bool{}
    for index,init:=range s.info.InitOrder{
        if init==nil||len(init.Lhs)!=1{return fail()}
        variable:=init.Lhs[0];kind:=actualRoots[variable]
        if kind==0||seen[variable]{return fail()};seen[variable]=true
        action:=typedIRCRC32RootAction{kind:kind,source:variable,initIndex:index}
        action.site,err=typedIRCRC32Site(s,variable);if err!=nil{return nil,err}
        if kind==crc32RootIEEETable{
            if !typedIRCRC32Call(s,init.Rhs,makeTable,ieee){return fail()}
            action.exported=exported
        }else{
            call,_:=ast.Unparen(init.Rhs).(*ast.CallExpr)
            if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1||!typedIRCRC32Obj(s,call.Fun,onceFunc){return fail()}
            lit,_:=ast.Unparen(call.Args[0]).(*ast.FuncLit)
            if kind==crc32RootCastagnoliOnce{
                err=proveTypedIRCRC32OnceCallback(s,lit,true,makeTable,sliceMake,sliceUpdate,cast,castTable,cast8,castUpdate,have)
            }else{
                err=proveTypedIRCRC32OnceCallback(s,lit,false,makeTable,sliceMake,sliceUpdate,ieee,public,ieee8,ieeeUpdate,have)
            }
            if err!=nil{return nil,err}
        }
        out.actions=append(out.actions,action)
    }
    if len(seen)!=len(actualRoots){return fail()}
    // Keep every remaining source zero declaration explicit. This
    // portable private state does not claim an assembly/CPU source
    // startup or reflection-based translation of other variables.
    for _,f:=range s.files{for _,decl:=range f.Decls{
        if fn,ok:=decl.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name.Name=="init"{return fail()}
        gen,_:=decl.(*ast.GenDecl);if gen==nil||gen.Tok!=token.VAR{continue}
        for _,raw:=range gen.Specs{
            vs,_:=raw.(*ast.ValueSpec);if vs==nil{return fail()}
            for _,id:=range vs.Names{
                v,_:=s.info.Defs[id].(*types.Var);if v==nil{return fail()}
                if seen[v]{continue}
                if len(vs.Values)!=0{return fail()}
                site,err:=typedIRCRC32Site(s,v);if err!=nil{return nil,err}
                out.remainingZero=append(out.remainingZero,site)
            }
        }
    }}
    // Actual canonical free callable API, independent of the fresh
    // source checker named objects and still without any site grant.
    ap:=types.NewPointer(actualTable)
    for _,f:=range []struct{name string;params,results []types.Type}{
        {"MakeTable",[]types.Type{u32},[]types.Type{ap}},
        {"Update",[]types.Type{u32,ap,byts},[]types.Type{u32}},
        {"Checksum",[]types.Type{byts,ap},[]types.Type{u32}},
        {"ChecksumIEEE",[]types.Type{byts},[]types.Type{u32}},
    }{if _,_,err=typedIRCRC32Function(s.owner,f.name,f.params,f.results);err!=nil{return nil,err}}
    if typedIRStockRootHasWriteOrAddress(s.files,s.info,map[types.Object]bool{public:true,exported:true}){
        return nil,fmt.Errorf("actual CRC public table root is mutated or addressed")
    }
    return out,nil
}

// The original standalone stock route retains its stricter full source
// census. A selected external capsule must not call this wrapper in lieu
// of its own actual whole retained caller and transitive effect proof.
func prepareTypedIRCRC32RootEffects(q *typedIRInterfacePlanner)(*typedIRCRC32RootEffects,error){
    r,err:=prepareTypedIRCRC32RootSourceEffects(q);if err!=nil{return nil,err}
    if err:=typedIRCRC32ReadonlyTableUses(r.source.program,r.source.owner,types.NewPointer(r.actualTable),r.actualIEEE);err!=nil{return nil,err}
    return r,nil
}
func(r *typedIRCRC32RootEffects) revalidateSourceOnly()error{
    if r==nil||r.source==nil{return fmt.Errorf("missing actual selected CRC source effects")}
    n,err:=prepareTypedIRCRC32RootSourceEffects(r.source.planner);if err!=nil{return err}
    if !r.source.same(n.source)||r.actualTable!=n.actualTable||r.actualIEEE!=n.actualIEEE||
        len(r.actions)!=len(n.actions)||len(r.remainingZero)!=len(n.remainingZero){return fmt.Errorf("different final actual CRC source effects")}
    for j,a:=range r.actions{
        b:=n.actions[j]
        if a.kind!=b.kind||a.exported!=b.exported||a.source.Name()!=b.source.Name()||a.site!=b.site||a.initIndex!=b.initIndex{
            return fmt.Errorf("different final actual CRC initializer effect")
        }
    }
    for j,a:=range r.remainingZero{if a!=n.remainingZero[j]{return fmt.Errorf("different final CRC zero source state")}}
    return nil
}

func(r *typedIRCRC32RootEffects) revalidateSource()error{
    if err:=r.revalidateSourceOnly();err!=nil{return err}
    return typedIRCRC32ReadonlyTableUses(r.source.program,r.source.owner,types.NewPointer(r.actualTable),r.actualIEEE)
}

// Prove a deliberately small whole ordinary-source use fence for the
// exact canonical *crc32.Table pointer. Headers may move through
// direct actual local variable slots and pointer comparisons. The
// only consumers are the original canonical scalar APIs. No table
// address/element/slice/deref, interface box, conversion, unknown
// callback, aggregate escape, return or arbitrary pointer producer
// is inferred from a matching Rust representation.
//
// This is a source readonly/escape fence, not a nonnil/return-flow,
// actual IR site, native operation or complete observer grant. The
// future provider must additionally prove actual typed call inputs,
// full startup and any effects outside selected local source.
func typedIRCRC32ReadonlyTableUses(p *IRProgram,owner *types.Package,ptr types.Type,global *types.Var)error{
    if p==nil||owner==nil||ptr==nil||global==nil{return fmt.Errorf("missing actual CRC readonly table source owner")}
    makeFn,_:=owner.Scope().Lookup("MakeTable").(*types.Func)
    checksumFn,_:=owner.Scope().Lookup("Checksum").(*types.Func)
    updateFn,_:=owner.Scope().Lookup("Update").(*types.Func)
    if makeFn==nil||checksumFn==nil||updateFn==nil{return fmt.Errorf("missing actual CRC readonly canonical callable")}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil{return fmt.Errorf("missing actual CRC readonly source census")}
        source:=pkg.Source
        info:=source.Info
        localVar:=func(e ast.Expr)*types.Var{
            if e==nil{return nil}
            e=ast.Unparen(e)
            obj:=typedIRStockRootExprObject(e,info)
            if id,ok:=e.(*ast.Ident);ok&&obj==nil{obj=info.Defs[id]}
            v,_:=obj.(*types.Var)
            if v==nil||v.IsField()||v.Pkg()==nil||p.packageIDs[v.Pkg()]==0||!types.Identical(v.Type(),ptr){return nil}
            return v
        }
        if typedIRStockRootHasWriteOrAddress(source.Files,info,map[types.Object]bool{global:true}){
            return fmt.Errorf("actual CRC exported table root is written/addressed")
        }
        for _,file:=range source.Files{
            parents:=map[ast.Node]ast.Node{}
            var stack []ast.Node
            ast.Inspect(file,func(n ast.Node)bool{
                if n==nil{if len(stack)>0{stack=stack[:len(stack)-1]};return false}
                if len(stack)>0{parents[n]=stack[len(stack)-1]}
                stack=append(stack,n);return true
            })
            allowed:=func(expr ast.Expr)bool{
                core:=ast.Unparen(expr)
                makeCall:=false
                switch value:=core.(type){
                case *ast.Ident,*ast.SelectorExpr:
                    obj:=typedIRStockRootExprObject(core,info)
                    if localVar(core)==nil&&obj!=global&&obj!=types.Universe.Lookup("nil"){return false}
                case *ast.CallExpr:
                    if value.Ellipsis.IsValid()||len(value.Args)!=1||typedIRStockRootExprObject(value.Fun,info)!=makeFn{return false}
                    makeCall=true
                default:return false
                }
                switch parent:=parents[expr].(type){
                case *ast.ValueSpec:
                    if len(parent.Names)!=len(parent.Values){return false}
                    for j,v:=range parent.Values{if v==expr{return localVar(parent.Names[j])!=nil}}
                    for _,id:=range parent.Names{if id==expr{return localVar(id)!=nil}}
                case *ast.AssignStmt:
                    if parent.Tok!=token.ASSIGN&&parent.Tok!=token.DEFINE||len(parent.Lhs)!=len(parent.Rhs){return false}
                    for _,v:=range parent.Lhs{if v==expr{return localVar(v)!=nil}}
                    for j,v:=range parent.Rhs{if v==expr{return localVar(parent.Lhs[j])!=nil}}
                case *ast.BinaryExpr:
                    if parent.Op!=token.EQL&&parent.Op!=token.NEQ{return false}
                    other:=parent.X
                    if parent.X==expr{other=parent.Y}else if parent.Y!=expr{return false}
                    return types.Identical(info.TypeOf(other),ptr)||typedIRStockRootExprObject(other,info)==types.Universe.Lookup("nil")
                case *ast.CallExpr:
                    callee:=typedIRStockRootExprObject(parent.Fun,info)
                    if parent.Ellipsis.IsValid()||len(parent.Args)<2||parent.Args[1]!=expr{return false}
                    return callee==checksumFn&&len(parent.Args)==2||callee==updateFn&&len(parent.Args)==3
                case *ast.ExprStmt:return makeCall&&parent.X==expr
                }
                return false
            }
            var refused ast.Expr
            ast.Inspect(file,func(n ast.Node)bool{
                if refused!=nil{return false}
                e,ok:=n.(ast.Expr);if !ok{return true}
                tv,ok:=info.Types[e]
                if !ok||tv.IsType()||tv.Type==nil||!types.Identical(tv.Type,ptr){return true}
                // Check the outer actual use even if the checker did
                // not retain every transparent parenthesis as a
                // distinct typed expression.
                top:=e
                for {par,ok:=parents[top].(*ast.ParenExpr);if !ok||par.X!=top{break};top=par}
                if !allowed(top){refused=e;return false}
                return true
            })
            if refused!=nil{return irUnsupported(p.SpanNode(refused),"CRC table pointer escapes ordinary readonly source value domain")}
        }
    }
    return nil
}

type typedIRCRC32RootAssets struct{
    runtime,module []byte
    actions []typedIRCRC32RootAction
}

// Source preview of the exact real original actions, not a complete
// stock startup or native call authority. The future common provider
// must compose these with every actual selected dependency/zero/
// private CPU implementation observer effect and exact IR site proof.
func(r *typedIRCRC32RootEffects) partialAssets(e irRustEmitter)(*typedIRCRC32RootAssets,error){
    if err:=r.revalidateSource();err!=nil{return nil,err}
    return r.partialAssetsAfterCheckedScope(e)
}

// Private source asset assembly only. A concrete capsule binder must
// complete its own final observer/source/effect checks before calling.
func(r *typedIRCRC32RootEffects) partialAssetsAfterCheckedScope(e irRustEmitter)(*typedIRCRC32RootAssets,error){
    if err:=r.revalidateSourceOnly();err!=nil{return nil,err}
    if e.p!=r.source.program||e.interfaces!=r.source.planner||len(typedIRCRC32RootsRust)==0{return nil,fmt.Errorf("different selected CRC root asset owner")}
    code:=`use crate::go_crc32_roots::{Crc32Roots, Table};
use crate::go_memory::{Ptr, Slice};
thread_local! { static ROOTS: Crc32Roots = Crc32Roots::empty(); }
pub(crate) fn initialize_ieee_table() { ROOTS.with(|r| r.initialize_ieee_table()); }
pub(crate) fn initialize_ieee_once() { ROOTS.with(|r| r.initialize_ieee_once()); }
pub(crate) fn initialize_castagnoli_once() { ROOTS.with(|r| r.initialize_castagnoli_once()); }
pub(crate) fn ieee_table() -> Ptr<Table> { ROOTS.with(|r| r.ieee_table()) }
pub(crate) fn make_table(poly: u32) -> Ptr<Table> { ROOTS.with(|r| r.make_table(poly)) }
pub(crate) fn update(crc: u32, table: Ptr<Table>, data: Slice<u8>) -> u32 { ROOTS.with(|r| r.update(crc, table, data)) }
pub(crate) fn checksum(data: Slice<u8>, table: Ptr<Table>) -> u32 { ROOTS.with(|r| r.checksum(data, table)) }
pub(crate) fn checksum_ieee(data: Slice<u8>) -> u32 { ROOTS.with(|r| r.checksum_ieee(data)) }
`
    return &typedIRCRC32RootAssets{runtime:append([]byte(nil),typedIRCRC32RootsRust...),module:[]byte(code),actions:append([]typedIRCRC32RootAction(nil),r.actions...)},nil
}
func(r *typedIRCRC32RootEffects) partialActionCode(e irRustEmitter,action typedIRCRC32RootAction)(string,error){
    if err:=r.revalidateSource();err!=nil{return "",err}
    return r.partialActionCodeAfterCheckedScope(e,action)
}
func(r *typedIRCRC32RootEffects) partialActionCodeAfterCheckedScope(e irRustEmitter,action typedIRCRC32RootAction)(string,error){
    if err:=r.revalidateSourceOnly();err!=nil{return "",err}
    if e.p!=r.source.program||e.interfaces!=r.source.planner{return "",fmt.Errorf("different selected CRC action emitter")}
    found:=false
    for _,a:=range r.actions{if a==action{if found{return "",fmt.Errorf("duplicate selected CRC root action")};found=true}}
    if !found{return "",fmt.Errorf("unknown actual CRC root source action")}
    switch action.kind{
    case crc32RootIEEETable:return "crate::go_stock_crc32_roots::initialize_ieee_table();\n",nil
    case crc32RootIEEEOnce:return "crate::go_stock_crc32_roots::initialize_ieee_once();\n",nil
    case crc32RootCastagnoliOnce:return "crate::go_stock_crc32_roots::initialize_castagnoli_once();\n",nil
    }
    return "",fmt.Errorf("unknown actual CRC root initializer")
}
