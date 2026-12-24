package compiler

// Explicit selected external readonly CRC dependency implementation.
// This is not a default path-based stock/external provider. The
// enclosing concrete capsule plan checks actual selected source,
// all retained observers/effects, launch profile, and startup order.
// This leaf proves the real source aliases and actual supported
// scalar callable ABI, then supplies the existing portable kernel
// and the exact action/call emission to that same transaction.
import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/constant"
    "go/types"
    "reflect"
)

type typedIRSelectedCRC32AliasKind uint8
const(
    selectedCRC32IEEEAlias typedIRSelectedCRC32AliasKind=iota+1
    selectedCRC32CastagnoliAlias
)
type typedIRSelectedCRC32AliasAction struct{
    kind typedIRSelectedCRC32AliasKind
    variable *types.Var
    initializer *types.Initializer
    initIndex int
    file *typedIRDependencyCapsuleFile
    effect typedIRDependencyCapsuleEffectSpec
    offset int
    id,proofSHA string
}

type typedIRSelectedCRC32ExternalAliases struct{
    owner *typedIRDependencyCapsuleOwner
    roots *typedIRCRC32RootEffects
    ieee,castagnoli *types.Const
    ieeeTable,castagnoliTable *types.Var
    makeTable,checksum,update *types.Func
    actions []typedIRSelectedCRC32AliasAction
    // These are actual original source initializers not represented
    // by the two alias actions. The enclosing effect plan classifies
    // them independently; this helper never erases them.
    remainingInit []*types.Initializer
}

func typedIRSelectedCRC32Expr(info *types.Info,e ast.Expr,obj types.Object)bool{
    return info!=nil&&e!=nil&&obj!=nil&&typedIRStockRootExprObject(ast.Unparen(e),info)==obj
}
func typedIRSelectedCRC32Return(body []ast.Stmt)ast.Expr{
    if len(body)!=1{return nil}
    ret,_:=body[0].(*ast.ReturnStmt)
    if ret==nil||len(ret.Results)!=1{return nil}
    return ret.Results[0]
}
func typedIRSelectedCRC32Call(info *types.Info,e ast.Expr,fn types.Object,args ...types.Object)bool{
    if e==nil{return false}
    c,_:=ast.Unparen(e).(*ast.CallExpr)
    if c==nil||c.Ellipsis.IsValid()||len(c.Args)!=len(args)||!typedIRSelectedCRC32Expr(info,c.Fun,fn){return false}
    for j,a:=range args{if !typedIRSelectedCRC32Expr(info,c.Args[j],a){return false}}
    return true
}
func typedIRSelectedCRC32Decl(source *Package,fn *types.Func)*ast.FuncDecl{
    if source==nil||source.Info==nil||fn==nil{return nil}
    var out *ast.FuncDecl
    for _,file:=range source.Files{for _,decl:=range file.Decls{
        f,_:=decl.(*ast.FuncDecl)
        if f==nil||source.Info.Defs[f.Name]!=fn{continue}
        if out!=nil{return nil};out=f
    }}
    return out
}
func typedIRSelectedCRC32Switch(source *Package,fn *types.Func,arg *types.Var,keys [2]types.Object)([3]ast.Expr,error){
    var result [3]ast.Expr
    fail:=func()([3]ast.Expr,error){return result,fmt.Errorf("different selected CRC direct branch source")}
    decl:=typedIRSelectedCRC32Decl(source,fn)
    if decl==nil||decl.Recv!=nil||decl.Body==nil||len(decl.Body.List)!=1{return fail()}
    sw,_:=decl.Body.List[0].(*ast.SwitchStmt)
    if sw==nil||sw.Init!=nil||sw.Body==nil||len(sw.Body.List)!=3||!typedIRSelectedCRC32Expr(source.Info,sw.Tag,arg){return fail()}
    for j,stmt:=range sw.Body.List{
        c,_:=stmt.(*ast.CaseClause)
        if c==nil{return fail()}
        if j<2{
            if len(c.List)!=1||!typedIRSelectedCRC32Expr(source.Info,c.List[0],keys[j]){return fail()}
        }else if len(c.List)!=0{return fail()}
        result[j]=typedIRSelectedCRC32Return(c.Body)
        if result[j]==nil{return fail()}
    }
    return result,nil
}
func typedIRSelectedCRC32ConstantAlias(source *Package,variable,stock *types.Const)bool{
    if source==nil||source.Info==nil||variable==nil||stock==nil{return false}
    found:=false
    for _,file:=range source.Files{for _,decl:=range file.Decls{
        g,_:=decl.(*ast.GenDecl);if g==nil{continue}
        for _,spec:=range g.Specs{
            vs,_:=spec.(*ast.ValueSpec);if vs==nil||len(vs.Names)!=len(vs.Values){continue}
            for j,id:=range vs.Names{if source.Info.Defs[id]==variable{
                if found||!typedIRSelectedCRC32Expr(source.Info,vs.Values[j],stock){return false}
                found=true
            }}
        }
    }}
    return found
}

// Same actual common source object for the external alias actions;
// unlike the stock case no separately checked declaration pointer
// correspondence is needed. Bind one physical source/effect row to
// the actual original typed InitOrder and checked declaration.
func typedIRSelectedCRC32ExternalAliasEvidence(owner *typedIRDependencyCapsuleOwner,
    action typedIRSelectedCRC32AliasAction,wants map[string]string)(typedIRSelectedCRC32AliasAction,error){
    fail:=func()(typedIRSelectedCRC32AliasAction,error){return typedIRSelectedCRC32AliasAction{},fmt.Errorf("different actual external CRC alias action evidence")}
    if owner==nil||owner.Source==nil||owner.Source!=owner.Package||owner.Source.Type==nil||
        owner.Source.Info==nil||owner.plan==nil||owner.plan.owner(owner.Source.Type.Path())!=owner||
        action.variable==nil||action.initializer==nil||
        action.variable.Pkg()!=owner.Source.Type||owner.Source.Type.Scope().Lookup(action.variable.Name())!=action.variable||
        action.initIndex<0||action.initIndex>=len(owner.Source.Info.InitOrder)||
        owner.Source.Info.InitOrder[action.initIndex]!=action.initializer||len(action.initializer.Lhs)!=1||
        action.initializer.Lhs[0]!=action.variable||action.initializer.Rhs==nil{return fail()}
    info:=owner.Source.Info
    var file *typedIRDependencyCapsuleFile
    var declaration *ast.Ident
    for _,candidate:=range owner.files{
        if candidate==nil{return fail()}
        if candidate.ast==nil{continue}
        for _,raw:=range candidate.ast.Decls{
            g,_:=raw.(*ast.GenDecl);if g==nil{continue}
            for _,spec:=range g.Specs{
                v,_:=spec.(*ast.ValueSpec);if v==nil{continue}
                for _,id:=range v.Names{
                    if info.Defs[id]!=action.variable{continue}
                    if file!=nil||len(v.Names)!=1||len(v.Values)!=1||v.Values[0]!=action.initializer.Rhs{return fail()}
                    file,declaration=candidate,id
                }
            }
        }
    }
    if file==nil||declaration==nil||file.role!="go"||wants[file.name]==""||file.sha256!=wants[file.name]||
        fmt.Sprintf("%x",sha256.Sum256(file.raw))!=file.sha256{return fail()}
    count:=0
    for _,actual:=range owner.Source.Files{if actual==file.ast{count++}}
    if count!=1{return fail()}
    offset,err:=typedIRSelectedCRC32PhysicalSourceOffset(owner,file,declaration);if err!=nil{return typedIRSelectedCRC32AliasAction{},err}
    rhsOffset,err:=typedIRSelectedCRC32PhysicalSourceOffset(owner,file,action.initializer.Rhs);if err!=nil{return typedIRSelectedCRC32AliasAction{},err}
    if declaration.Name!=action.variable.Name()||offset<0||offset+len(declaration.Name)>len(file.raw)||
        string(file.raw[offset:offset+len(declaration.Name)])!=declaration.Name{return fail()}
    var effect typedIRDependencyCapsuleEffectSpec
    count=0
    for _,row:=range owner.effects{
        if row.File==file.name&&row.Offset==offset&&row.Kind=="variable"&&row.Name==action.variable.Name(){
            count++;effect=row
        }
    }
    if count!=1||effect.Disposition!="represented"||effect.Phase!="task"{return fail()}
    id:=fmt.Sprintf("%s:%s:%d:init:%d",owner.Source.Type.Path(),file.name,offset,action.initIndex)
    proof:=fmt.Sprintf("%x",sha256.Sum256([]byte(fmt.Sprintf("typed-crc32-external-alias-action-v1\x00%s\x00%s\x00%d\x00%d\x00%s\x00%s\x00%s",
        id,file.sha256,action.kind,rhsOffset,effect.Disposition,effect.Phase,effect.Reason))))
    action.file,action.effect,action.offset,action.id,action.proofSHA=file,effect,offset,id,proof
    return action,nil
}

// The actual source owner, not a path lookup, is the selection input.
// The source/export and physical selected-file/foreign contract are
// retained and reauthenticated by the common concrete capsule plan.
func prepareTypedIRSelectedCRC32ExternalAliases(owner *typedIRDependencyCapsuleOwner,roots *typedIRCRC32RootEffects)(*typedIRSelectedCRC32ExternalAliases,error){
    fail:=func()(*typedIRSelectedCRC32ExternalAliases,error){return nil,fmt.Errorf("different actual selected external CRC alias source")}
    if owner==nil||owner.plan==nil||owner.Package==nil||owner.Source!=owner.Package||
        owner.Source.Type==nil||owner.Source.Info==nil||owner.Export==nil||
        owner.Export==owner.Source.Type||owner.Export.Path()!=owner.Source.Type.Path()||
        roots==nil||roots.source==nil||roots.actualTable==nil||roots.actualIEEE==nil{return fail()}
    pkg:=owner.Source.Type
    if owner.plan.owner(pkg.Path())!=owner||!pkg.Complete()||!owner.Export.Complete()||
        pkg==roots.source.owner{return fail()}
    if err:=owner.revalidate();err!=nil{return nil,err}
    if err:=roots.revalidateSourceOnly();err!=nil{return nil,err}
    // Authenticate the complete measured selected Go source set.
    // The version-selected clone source is part of this identity,
    // not a new admitted operation or initializer. The common owner
    // retains the actual foreign/ignored sources and explicitly
    // classifies their effects and all unsupported observations.
    wants:=map[string]string{
        "clone_go1.25.go":"9adc222e6a1f66f020b0c316dae27e7143a2ff633f53a72c4f7a3f25329844dc",
        "crc32.go":"4b3ff2ac34726c962dfb8d8c3daa6a7fb181ae36dc8b2dbfe824a5808814f90d",
        "crc32_amd64.go":"b5aaafe0faff5cb524c12700850224380ef5f02e4a13e6dcc16f8a3cf8586639",
    }
    if len(owner.Source.Files)!=len(wants){return fail()}
    found:=map[string]bool{}
    for _,file:=range owner.files{
        if file==nil{return fail()}
        want:=wants[file.name]
        if file.role!="go"{if want!=""{return fail()};continue}
        if want==""||found[file.name]||file.ast==nil||file.sha256!=want||
            fmt.Sprintf("%x",sha256.Sum256(file.raw))!=want{return fail()}
        count:=0
        for _,actual:=range owner.Source.Files{if actual==file.ast{count++}}
        if count!=1{return fail()};found[file.name]=true
    }
    if len(found)!=len(wants){return fail()}
    stock:=roots.source.owner
    edge:=0
    for _,dep:=range owner.imports{if dep==stock{edge++}}
    if edge!=1{return fail()}

    // Exact external alias and original constant alias objects.
    tableName,_:=pkg.Scope().Lookup("Table").(*types.TypeName)
    if tableName==nil||tableName.Pkg()!=pkg||!tableName.IsAlias()||
        types.Unalias(tableName.Type())!=roots.actualTable{return fail()}
    ptr:=types.NewPointer(roots.actualTable)
    ieee,err:=typedIRCRC32Constant(pkg,"IEEE",0xedb88320);if err!=nil{return nil,err}
    cast,err:=typedIRCRC32Constant(pkg,"Castagnoli",0x82f63b78);if err!=nil{return nil,err}
    stockIEEE,err:=typedIRCRC32Constant(stock,"IEEE",0xedb88320);if err!=nil{return nil,err}
    stockCast,err:=typedIRCRC32Constant(stock,"Castagnoli",0x82f63b78);if err!=nil{return nil,err}
    if !typedIRSelectedCRC32ConstantAlias(owner.Source,ieee,stockIEEE)||
        !typedIRSelectedCRC32ConstantAlias(owner.Source,cast,stockCast){return fail()}
    ieeeTable,err:=typedIRCRC32Var(pkg,"IEEETable",ptr);if err!=nil{return nil,err}
    castTable,err:=typedIRCRC32Var(pkg,"castagnoliTable",ptr);if err!=nil{return nil,err}
    u32:=types.Typ[types.Uint32];byts:=types.NewSlice(types.Typ[types.Uint8])
    makeFn,makeSig,err:=typedIRCRC32Function(pkg,"MakeTable",[]types.Type{u32},[]types.Type{ptr});if err!=nil{return nil,err}
    checkFn,checkSig,err:=typedIRCRC32Function(pkg,"Checksum",[]types.Type{byts,ptr},[]types.Type{u32});if err!=nil{return nil,err}
    updateFn,updateSig,err:=typedIRCRC32Function(pkg,"Update",[]types.Type{u32,ptr,byts},[]types.Type{u32});if err!=nil{return nil,err}
    stockMake,_,err:=typedIRCRC32Function(stock,"MakeTable",[]types.Type{u32},[]types.Type{ptr});if err!=nil{return nil,err}
    stockUpdate,_,err:=typedIRCRC32Function(stock,"Update",[]types.Type{u32,ptr,byts},[]types.Type{u32});if err!=nil{return nil,err}
    ieeeUpdate,_,err:=typedIRCRC32Function(pkg,"updateIEEE",[]types.Type{u32,byts},[]types.Type{u32});if err!=nil{return nil,err}
    castUpdate,_,err:=typedIRCRC32Function(pkg,"updateCastagnoli",[]types.Type{u32,byts},[]types.Type{u32});if err!=nil{return nil,err}
    for _,fn:=range []*types.Func{makeFn,checkFn,updateFn}{
        member:=owner.member(fn)
        if member==nil||member.Object!=fn||member.SourceObject!=fn||member.ExportObject==nil||
            member.ExportObject.Pkg()!=owner.Export{return fail()}
    }
    info:=owner.Source.Info
    branches,err:=typedIRSelectedCRC32Switch(owner.Source,makeFn,makeSig.Params().At(0),[2]types.Object{ieee,cast});if err!=nil{return nil,err}
    if !typedIRSelectedCRC32Expr(info,branches[0],ieeeTable)||
        !typedIRSelectedCRC32Expr(info,branches[1],castTable)||
        !typedIRSelectedCRC32Call(info,branches[2],stockMake,makeSig.Params().At(0)){return fail()}
    branches,err=typedIRSelectedCRC32Switch(owner.Source,updateFn,updateSig.Params().At(1),[2]types.Object{ieeeTable,castTable});if err!=nil{return nil,err}
    if !typedIRSelectedCRC32Call(info,branches[0],ieeeUpdate,updateSig.Params().At(0),updateSig.Params().At(2))||
        !typedIRSelectedCRC32Call(info,branches[1],castUpdate,updateSig.Params().At(0),updateSig.Params().At(2))||
        !typedIRSelectedCRC32Call(info,branches[2],stockUpdate,updateSig.Params().At(0),updateSig.Params().At(1),updateSig.Params().At(2)){return fail()}
    decl:=typedIRSelectedCRC32Decl(owner.Source,checkFn)
    if decl==nil||decl.Recv!=nil||decl.Body==nil{return fail()}
    ret:=typedIRSelectedCRC32Return(decl.Body.List)
    c,_:=ast.Unparen(ret).(*ast.CallExpr)
    if c==nil||c.Ellipsis.IsValid()||len(c.Args)!=3||!typedIRSelectedCRC32Expr(info,c.Fun,updateFn)||
        !typedIRSelectedCRC32Expr(info,c.Args[1],checkSig.Params().At(1))||
        !typedIRSelectedCRC32Expr(info,c.Args[2],checkSig.Params().At(0)){return fail()}
    zero:=info.Types[c.Args[0]].Value
    if zero==nil||zero.Kind()!=constant.Int||constant.Sign(zero)!=0||
        !(types.Identical(info.TypeOf(c.Args[0]),u32)||types.Identical(info.TypeOf(c.Args[0]),types.Typ[types.UntypedInt])){return fail()}

    out:=&typedIRSelectedCRC32ExternalAliases{owner:owner,roots:roots,ieee:ieee,castagnoli:cast,
        ieeeTable:ieeeTable,castagnoliTable:castTable,makeTable:makeFn,checksum:checkFn,update:updateFn}
    seen:=map[*types.Var]bool{}
    for index,in:=range info.InitOrder{
        if in==nil||len(in.Lhs)==0||in.Rhs==nil{return fail()}
        var kind typedIRSelectedCRC32AliasKind
        for _,v:=range in.Lhs{
            switch v{case ieeeTable:kind=selectedCRC32IEEEAlias;case castTable:kind=selectedCRC32CastagnoliAlias}
        }
        if kind==0{out.remainingInit=append(out.remainingInit,in);continue}
        if len(in.Lhs)!=1||seen[in.Lhs[0]]{return fail()}
        v:=in.Lhs[0];seen[v]=true
        if !types.Identical(info.TypeOf(in.Rhs),ptr){return fail()}
        if kind==selectedCRC32IEEEAlias{
            if !typedIRSelectedCRC32Expr(info,in.Rhs,roots.actualIEEE){return fail()}
        }else if !typedIRSelectedCRC32Call(info,in.Rhs,stockMake,cast){return fail()}
        action,err:=typedIRSelectedCRC32ExternalAliasEvidence(owner,typedIRSelectedCRC32AliasAction{kind:kind,variable:v,initializer:in,initIndex:index},wants)
        if err!=nil{return nil,err}
        out.actions=append(out.actions,action)
    }
    if len(out.actions)!=2||!seen[ieeeTable]||!seen[castTable]{return fail()}
    if typedIRStockRootHasWriteOrAddress(owner.Source.Files,info,map[types.Object]bool{ieeeTable:true,castTable:true}){
        return fail()
    }
    return out,nil
}

func(a *typedIRSelectedCRC32ExternalAliases) revalidate()error{
    if a==nil{return fmt.Errorf("missing actual selected CRC alias source")}
    n,err:=prepareTypedIRSelectedCRC32ExternalAliases(a.owner,a.roots);if err!=nil{return err}
    if a.ieee!=n.ieee||a.castagnoli!=n.castagnoli||a.ieeeTable!=n.ieeeTable||a.castagnoliTable!=n.castagnoliTable||
        a.makeTable!=n.makeTable||a.checksum!=n.checksum||a.update!=n.update||
        !reflect.DeepEqual(a.actions,n.actions)||!reflect.DeepEqual(a.remainingInit,n.remainingInit){
        return fmt.Errorf("different final selected external CRC alias effects")
    }
    return nil
}


type typedIRSelectedCRC32ExternalProvider struct{
    stock *preparedTypedIRStock
    owner *typedIRDependencyCapsuleOwner
    alias *typedIRReadOnlyArrayAliasCorroboration
    roots *typedIRCRC32RootEffects
    stockOwner *typedIRDependencyCapsuleOwner
    stockActions []typedIRSelectedCRC32StockActionEvidence
    aliases *typedIRSelectedCRC32ExternalAliases
    lazySites []typedIRSelectedCRC32StockLazyEvidence
    calls *typedIRSelectedCRC32ExternalCalls
}

// Only the enclosing concrete capsule transaction obtains this
// provider. Its separately complete effect and observer receipt must
// authorize the source actions, supported members and fixed profile
// before it installs any dispatch/startup/asset authority. No q
// uses/imports or native ownership is recorded by this preparation.
func prepareTypedIRSelectedCRC32ExternalProvider(s *preparedTypedIRStock,owner *typedIRDependencyCapsuleOwner,
    alias *typedIRReadOnlyArrayAliasCorroboration)(*typedIRSelectedCRC32ExternalProvider,error){
    if s==nil||s.program==nil||s.owner==nil||s.owner.program!=s.program||s.owner.inventoryPending||
        s.bindings==nil||s.bindings.Program!=s.program||s.bindings.Graph==nil||
        s.profile==nil||s.profile!=s.program.StockProfile||
        (s.owner.stock!=nil&&s.owner.stock!=s)||owner==nil||owner.plan==nil||alias==nil{
        return nil,fmt.Errorf("different actual selected external CRC transaction")
    }
    roots,err:=prepareTypedIRCRC32RootSourceEffects(s.owner);if err!=nil{return nil,err}
    stockOwner:=owner.plan.owner(roots.source.owner.Path())
    stockActions,err:=prepareTypedIRSelectedCRC32StockActionEvidence(stockOwner,roots);if err!=nil{return nil,err}
    aliases,err:=prepareTypedIRSelectedCRC32ExternalAliases(owner,roots);if err!=nil{return nil,err}
    lazySites,err:=prepareTypedIRSelectedCRC32StockLazyEvidence(stockOwner,roots,stockActions,aliases);if err!=nil{return nil,err}
    calls,err:=prepareTypedIRSelectedCRC32ExternalCalls(s.bindings,owner.Source,owner.Export,roots,alias);if err!=nil{return nil,err}
    if calls==nil{return nil,fmt.Errorf("missing actual selected external CRC retained caller proof")}
    return &typedIRSelectedCRC32ExternalProvider{stock:s,owner:owner,alias:alias,
        roots:roots,stockOwner:stockOwner,stockActions:stockActions,aliases:aliases,lazySites:lazySites,calls:calls},nil
}
func(r *typedIRSelectedCRC32ExternalProvider) revalidate(s *preparedTypedIRStock)error{
    if r==nil||s==nil||r.stock!=s||s.owner==nil||s.owner.inventoryPending||
        !s.matches(s.program,s.owner)||r.owner==nil||r.alias==nil||r.roots==nil||r.aliases==nil||r.calls==nil||
        r.roots.source==nil||r.roots.source.program!=s.program||r.roots.source.planner!=s.owner||
        r.aliases.owner!=r.owner||r.aliases.roots!=r.roots{
        return fmt.Errorf("different final selected external CRC transaction")
    }
    if err:=r.owner.revalidate();err!=nil{return err}
    if err:=r.roots.revalidateSourceOnly();err!=nil{return err}
    if r.stockOwner==nil||r.owner.plan.owner(r.roots.source.owner.Path())!=r.stockOwner{return fmt.Errorf("different final selected CRC stock effect owner")}
    if err:=typedIRSelectedCRC32RevalidateStockActionEvidence(r.stockActions,r.stockOwner,r.roots);err!=nil{return err}
    if err:=r.aliases.revalidate();err!=nil{return err}
    if err:=typedIRSelectedCRC32RevalidateStockLazyEvidence(r.lazySites,r.stockOwner,r.roots,r.stockActions,r.aliases);err!=nil{return err}
    return r.calls.revalidate()
}

const typedIRSelectedCRC32ExternalRust = `// Actual selected Go external alias roots are retained headers, not
// duplicate public tables. The original private hardware acceleration
// is outside the explicit bounded readonly observer/effect contract.
// The backend is the existing actual portable CRC recurrence/state;
// it may construct private IEEE software state on an update where an
// original accelerated branch did not invoke stock's lazy callback.
// No claim of equivalent private CPU state, timing or threading.
use crate::go_memory::{Ptr, Slice};
use crate::go_crc32_roots::Table;
use crate::go_stock_crc32_roots as stock;
use std::cell::RefCell;
const IEEE: u32 = 0xedb88320;
const CASTAGNOLI: u32 = 0x82f63b78;
thread_local! {
    static IEEETABLE: RefCell<Option<Ptr<Table>>> = RefCell::new(None);
    static CASTAGNOLITABLE: RefCell<Option<Ptr<Table>>> = RefCell::new(None);
}
pub(crate) fn initialize_ieee_alias() {
    let value = stock::ieee_table();
    IEEETABLE.with(|slot| {
        assert!(slot.borrow().is_none(), "duplicate selected CRC IEEE alias");
        *slot.borrow_mut() = Some(value);
    });
}
pub(crate) fn initialize_castagnoli_alias() {
    // The actual original external initializer invokes stock
    // MakeTable(Castagnoli), triggering the real lazy stock root.
    let value = stock::make_table(CASTAGNOLI);
    CASTAGNOLITABLE.with(|slot| {
        assert!(slot.borrow().is_none(), "duplicate selected CRC Castagnoli alias");
        *slot.borrow_mut() = Some(value);
    });
}
fn ieee_alias() -> Ptr<Table> {
    IEEETABLE.with(|slot| slot.borrow().as_ref().expect("selected CRC IEEE alias not initialized").clone())
}
fn castagnoli_alias() -> Ptr<Table> {
    CASTAGNOLITABLE.with(|slot| slot.borrow().as_ref().expect("selected CRC Castagnoli alias not initialized").clone())
}
pub(crate) fn make_table(poly: u32) -> Ptr<Table> {
    // In the original external MakeTable, the IEEE branch is a direct
    // alias read, not a call to stock MakeTable(IEEE). The actual
    // retained caller proof admits only the two canonical roots.
    match poly {
        IEEE => ieee_alias(),
        CASTAGNOLI => castagnoli_alias(),
        _ => unreachable!("unproved selected CRC polynomial"),
    }
}
pub(crate) fn update(crc: u32, table: Ptr<Table>, data: Slice<u8>) -> u32 {
    // Identity is the actual sampled Ptr, never polynomial inference
    // or equality of table words. Root proof excludes other pointers.
    assert!(table.same(&ieee_alias()) || table.same(&castagnoli_alias()),
        "unproved selected CRC table root");
    stock::update(crc, table, data)
}
pub(crate) fn checksum(data: Slice<u8>, table: Ptr<Table>) -> u32 {
    update(0, table, data)
}
`

// Common final writer adds the exact modules once, applies ordinary
// existing shared-Go and external source/license custody and not
// duplicate provider modules. These methods emit only after the
// concrete enclosing transaction has checked and selected its
// complete effect/observer/launch contract.
func(r *typedIRSelectedCRC32ExternalProvider) assets(e irRustEmitter)(map[string][]byte,error){
    if err:=r.revalidate(r.stock);err!=nil{return nil,err}
    if e.p!=r.stock.program||e.interfaces!=r.stock.owner{return nil,fmt.Errorf("different final CRC asset emitter")}
    a,err:=r.roots.partialAssetsAfterCheckedScope(e);if err!=nil{return nil,err}
    if len(a.runtime)==0||len(a.module)==0||len(typedIRSelectedCRC32ExternalRust)==0{
        return nil,fmt.Errorf("empty selected CRC assets")
    }
    return map[string][]byte{"go_crc32_roots.rs":a.runtime,"go_stock_crc32_roots.rs":a.module,
        "go_selected_crc32_external.rs":[]byte(typedIRSelectedCRC32ExternalRust)},nil
}
func(r *typedIRSelectedCRC32ExternalProvider) stockActionCode(e irRustEmitter,action typedIRCRC32RootAction)(string,error){
    if err:=r.revalidate(r.stock);err!=nil{return "",err}
    n:=0
    for _,evidence:=range r.stockActions{if evidence.action==action{n++}}
    if n!=1{return "",fmt.Errorf("different selected CRC stock action evidence")}
    return r.roots.partialActionCodeAfterCheckedScope(e,action)
}
func(r *typedIRSelectedCRC32ExternalProvider) externalActionCode(e irRustEmitter,action typedIRSelectedCRC32AliasAction)(string,error){
    if err:=r.revalidate(r.stock);err!=nil{return "",err}
    if e.p!=r.stock.program||e.interfaces!=r.stock.owner{return "",fmt.Errorf("different final CRC alias emitter")}
    n:=0
    for _,a:=range r.aliases.actions{if a==action{n++}}
    if n!=1{return "",fmt.Errorf("different selected CRC alias action")}
    switch action.kind{
    case selectedCRC32IEEEAlias:return "crate::go_selected_crc32_external::initialize_ieee_alias();\n",nil
    case selectedCRC32CastagnoliAlias:return "crate::go_selected_crc32_external::initialize_castagnoli_alias();\n",nil
    }
    return "",fmt.Errorf("unknown selected CRC alias action")
}

func(r *typedIRSelectedCRC32ExternalProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if r==nil||e.p==nil||e.fn==nil||i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols){return "",false,nil}
    obj,_:=e.p.Symbols[i.Symbol].Object.(*types.Func)
    if r.owner==nil||r.owner.Package==nil||obj==nil||obj.Pkg()!=r.owner.Package.Type{return "",false,nil}
    fail:=func()(string,bool,error){return "",true,irUnsupported(i.Span,"unproved selected external CRC call/typed carrier")}
    if e.p!=r.stock.program||e.interfaces!=r.stock.owner||i.Op!=IRCall{return fail()}
    if err:=r.revalidate(r.stock);err!=nil{return "",true,err}
    var found *typedIRSelectedCRC32ExternalCall
    for j:=range r.calls.sites{
        c:=&r.calls.sites[j]
        if c.site!=nil&&c.site.caller==e.fn&&reflect.DeepEqual(c.site.instruction,i){
            if found!=nil{return fail()};found=c
        }
    }
    if found==nil||found.site.origin!=obj||found.root==nil{return fail()}
    const ptr="crate::go_memory::Ptr<crate::go_memory::Array<u32, 256>>"
    const bytes="crate::go_memory::Slice<u8>"
    check:=func(id IRValueID,want string)bool{
        t,err:=e.valueType(id);if err!=nil{return false}
        rust,err:=e.rustType(t);return err==nil&&rust==want
    }
    var expression,result string
    switch found.site.origin{
    case r.aliases.makeTable:
        if found.readonly!=nil||len(i.Inputs)!=1||len(i.Results)!=1||
            !check(i.Inputs[0],"u32")||!check(i.Results[0],ptr){return fail()}
        expression=fmt.Sprintf("crate::go_selected_crc32_external::make_table(%s)",e.value(i.Inputs[0]))
        result=ptr
    case r.aliases.checksum:
        if len(i.Inputs)!=2||found.readonly==nil||!check(i.Inputs[0],bytes)||!check(i.Inputs[1],ptr){return fail()}
        borrow,err:=found.readonly.rustBorrow(e);if err!=nil{return "",true,err}
        expression=fmt.Sprintf("crate::go_selected_crc32_external::checksum((%s).clone(), (*(%s)).clone())",e.value(i.Inputs[0]),borrow)
        result="u32"
    case r.aliases.update:
        if len(i.Inputs)!=3||found.readonly==nil||!check(i.Inputs[0],"u32")||!check(i.Inputs[1],ptr)||!check(i.Inputs[2],bytes){return fail()}
        borrow,err:=found.readonly.rustBorrow(e);if err!=nil{return "",true,err}
        expression=fmt.Sprintf("crate::go_selected_crc32_external::update(%s, (*(%s)).clone(), (%s).clone())",e.value(i.Inputs[0]),borrow,e.value(i.Inputs[2]))
        result="u32"
    default:return fail()
    }
    if len(i.Results)==0{return "let _ = "+expression+";\n",true,nil}
    if len(i.Results)!=1||!check(i.Results[0],result){return fail()}
    return e.value(i.Results[0])+" = "+expression+";\n",true,nil
}
