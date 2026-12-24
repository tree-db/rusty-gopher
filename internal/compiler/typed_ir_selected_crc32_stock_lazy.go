package compiler

// Only the two actual source-observable original stock Castagnoli
// lazy rows represented by the selected portable state. The original
// architecture-dependent private slicing/dispatch/hardware variables
// are not equivalent to the portable implementation's own caches.
// They stay explicitly unrepresented in the enclosing fixed effect
// and observer closure. No new startup action is created here.
import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/types"
    "path/filepath"
)

type typedIRSelectedCRC32StockLazyKind uint8
const(
    selectedCRC32LazyCastagnoliTable typedIRSelectedCRC32StockLazyKind=iota+1
    selectedCRC32LazyHaveCastagnoli
)
type typedIRSelectedCRC32StockLazyEvidence struct{
    owner *typedIRDependencyCapsuleOwner
    site typedIRStockStartupLocalSite // actual independently checked D original zero declaration
    variable *types.Var // actual B selected source declaration
    file *typedIRDependencyCapsuleFile
    effect typedIRDependencyCapsuleEffectSpec
    offset int
    kind typedIRSelectedCRC32StockLazyKind
    id,proofSHA string
    constructor typedIRSelectedCRC32StockActionEvidence
    trigger typedIRSelectedCRC32AliasAction
}

// Match the two real original deferred Castagnoli state rows to the
// actual B selected source and actual source-checked callback proof,
// and the actual external alias initializer that reaches it. Source
// role and physical evidence do not establish a linked task; F/C
// still prove actual complete task coverage/order for the trigger.
func prepareTypedIRSelectedCRC32StockLazyEvidence(owner *typedIRDependencyCapsuleOwner,
    roots *typedIRCRC32RootEffects,stockActions []typedIRSelectedCRC32StockActionEvidence,
    aliases *typedIRSelectedCRC32ExternalAliases)([]typedIRSelectedCRC32StockLazyEvidence,error){
    fail:=func()([]typedIRSelectedCRC32StockLazyEvidence,error){return nil,fmt.Errorf("different actual selected Castagnoli lazy source state")}
    if owner==nil||owner.plan==nil||owner.Package==nil||owner.Source==nil||owner.Source.Info==nil||
        owner.Source.Type==nil||roots==nil||roots.source==nil||roots.source.owner!=owner.Package.Type||
        owner.plan.owner(roots.source.owner.Path())!=owner||owner.Source.Type==roots.source.checked||
        aliases==nil||aliases.owner==nil||aliases.owner.plan!=owner.plan||aliases.roots!=roots{return fail()}
    if err:=typedIRSelectedCRC32RevalidateStockActionEvidence(stockActions,owner,roots);err!=nil{return nil,err}
    if err:=aliases.revalidate();err!=nil{return nil,err}
    var constructor typedIRSelectedCRC32StockActionEvidence
    count:=0
    for _,e:=range stockActions{if e.action.kind==crc32RootCastagnoliOnce{
        count++;constructor=e
    }}
    if count!=1||constructor.owner!=owner||constructor.id==""||constructor.proofSHA==""{return fail()}
    var trigger typedIRSelectedCRC32AliasAction
    count=0
    for _,action:=range aliases.actions{if action.kind==selectedCRC32CastagnoliAlias{
        count++;trigger=action
    }}
    if count!=1||trigger.id==""||trigger.proofSHA==""{return fail()}

    pins:=typedIRCRC32SourcePins()
    info:=owner.Source.Info
    oldTable,err:=typedIRCRC32TableType(roots.source.checked);if err!=nil{return nil,err}
    actualTable,err:=typedIRCRC32TableType(owner.Source.Type);if err!=nil{return nil,err}
    atomic:=roots.source.dep("sync/atomic")
    if atomic==nil{return fail()}
    boolName,_:=atomic.Scope().Lookup("Bool").(*types.TypeName)
    if boolName==nil||boolName.Pkg()!=atomic{return fail()}

    var out []typedIRSelectedCRC32StockLazyEvidence
    for _,want:=range []struct{name string;kind typedIRSelectedCRC32StockLazyKind;oldType,actualType types.Type}{
        {"castagnoliTable",selectedCRC32LazyCastagnoliTable,types.NewPointer(oldTable),types.NewPointer(actualTable)},
        {"haveCastagnoli",selectedCRC32LazyHaveCastagnoli,boolName.Type(),boolName.Type()},
    }{
        old,err:=typedIRCRC32Var(roots.source.checked,want.name,want.oldType);if err!=nil{return nil,err}
        variable,err:=typedIRCRC32Var(owner.Source.Type,want.name,want.actualType);if err!=nil{return nil,err}
        if old.Parent()!=roots.source.checked.Scope()||variable.Parent()!=owner.Source.Type.Scope()||
            variable.Exported(){return fail()}
        // The actual D root source proof already proved the exact
        // closed Castagnoli callback allocate and final Bool.Store(true);
        // require the same original zero declaration source row, not
        // an arbitrary private zero variable or a synthesized field.
        var site typedIRStockStartupLocalSite
        count=0
        for _,s:=range roots.remainingZero{if s.name==want.name{
            count++;site=s
        }}
        if count!=1||site.kind!="variable"||site.file!="crc32.go"{return fail()}
        actualOldSite,err:=typedIRCRC32Site(roots.source,old);if err!=nil{return nil,err}
        if actualOldSite!=site{return fail()}
        for _,init:=range info.InitOrder{
            if init==nil{return fail()}
            for _,v:=range init.Lhs{if v==variable{return fail()}}
        }

        var file *typedIRDependencyCapsuleFile
        var declaration *ast.Ident
        for _,candidate:=range owner.files{
            if candidate==nil{return fail()}
            if candidate.name!=site.file{continue}
            if file!=nil{return fail()}
            file=candidate
        }
        if file==nil||file.ast==nil||file.role!="go"||file.path!=filepath.Join(roots.source.dir,file.name)||
            pins[file.name]==""||file.sha256!=pins[file.name]||
            fmt.Sprintf("%x",sha256.Sum256(file.raw))!=file.sha256{return fail()}
        count=0
        for _,f:=range owner.Source.Files{if f==file.ast{count++}}
        if count!=1{return fail()}
        for _,raw:=range file.ast.Decls{
            gen,_:=raw.(*ast.GenDecl);if gen==nil{continue}
            for _,spec:=range gen.Specs{
                vs,_:=spec.(*ast.ValueSpec);if vs==nil{continue}
                for _,id:=range vs.Names{if info.Defs[id]==variable{
                    if declaration!=nil||len(vs.Names)!=1||len(vs.Values)!=0||vs.Type==nil||
                        !types.Identical(info.TypeOf(vs.Type),variable.Type()){return fail()}
                    declaration=id
                }}
            }
        }
        if declaration==nil{return fail()}
        offset,err:=typedIRSelectedCRC32PhysicalSourceOffset(owner,file,declaration);if err!=nil{return nil,err}
        if offset!=site.offset||declaration.Name!=want.name||offset+len(want.name)>len(file.raw)||
            string(file.raw[offset:offset+len(want.name)])!=want.name{return fail()}
        var effect typedIRDependencyCapsuleEffectSpec
        count=0
        for _,row:=range owner.effects{
            if row.File==file.name&&row.Offset==offset&&row.Kind=="variable"&&row.Name==want.name{
                count++;effect=row
            }
        }
        if count!=1||effect.Disposition!="lazy"||effect.Phase!="lazy"{return fail()}
        id:=fmt.Sprintf("%s:%s:%d:lazy",roots.source.owner.Path(),file.name,offset)
        proof:=fmt.Sprintf("%x",sha256.Sum256([]byte(fmt.Sprintf("typed-crc32-stock-source-lazy-v1\x00%s\x00%s\x00%d\x00%s\x00%s\x00%s\x00%s\x00%s",
            id,file.sha256,want.kind,effect.Disposition,effect.Phase,effect.Reason,constructor.proofSHA,trigger.proofSHA))))
        out=append(out,typedIRSelectedCRC32StockLazyEvidence{owner:owner,site:site,variable:variable,file:file,
            effect:effect,offset:offset,kind:want.kind,id:id,proofSHA:proof,constructor:constructor,trigger:trigger})
    }
    return out,nil
}
func typedIRSelectedCRC32RevalidateStockLazyEvidence(rows []typedIRSelectedCRC32StockLazyEvidence,
    owner *typedIRDependencyCapsuleOwner,roots *typedIRCRC32RootEffects,
    stockActions []typedIRSelectedCRC32StockActionEvidence,aliases *typedIRSelectedCRC32ExternalAliases)error{
    fresh,err:=prepareTypedIRSelectedCRC32StockLazyEvidence(owner,roots,stockActions,aliases);if err!=nil{return err}
    if len(rows)!=len(fresh){return fmt.Errorf("different final selected CRC lazy source census")}
    for j,row:=range rows{if row!=fresh[j]{return fmt.Errorf("different final selected CRC lazy source evidence")}}
    return nil
}
