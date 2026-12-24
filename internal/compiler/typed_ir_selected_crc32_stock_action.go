package compiler

// Corroborate the independently checked stock CRC source initializer
// against the actual selected common capsule source owner. This
// does not authorize a source effect or a startup task. The common
// effect owner binds these exact original action rows to its own
// complete selected occurrence/task/observer receipt.
import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/types"
    "path/filepath"
)

type typedIRSelectedCRC32StockActionEvidence struct {
    owner *typedIRDependencyCapsuleOwner
    action typedIRCRC32RootAction
    variable *types.Var // actual COMMON selected source declaration
    initializer *types.Initializer
    file *typedIRDependencyCapsuleFile
    effect typedIRDependencyCapsuleEffectSpec
    offset int
    initIndex int
    id, proofSHA string
}

// Independently checked AST token.Pos ranges have different absolute
// positions. Compare physical byte offsets from the same checked
// original source file, not pointer equality across source checkers.
func typedIRSelectedCRC32PhysicalSourceOffset(owner *typedIRDependencyCapsuleOwner,file *typedIRDependencyCapsuleFile,n ast.Node)(int,error){
    fail:=func()(int,error){return 0,fmt.Errorf("different selected CRC physical AST byte offset")}
    if owner==nil||owner.plan==nil||owner.plan.fset==nil||file==nil||file.ast==nil||n==nil{return fail()}
    fs:=owner.plan.fset
    physical:=fs.File(file.ast.Pos())
    if physical==nil||physical.Name()!=file.path||physical.Size()!=len(file.raw)||
        fs.File(n.Pos())!=physical||fs.File(n.End())!=physical||n.End()<n.Pos(){return fail()}
    pos:=fs.PositionFor(n.Pos(),false)
    if pos.Filename!=file.path||pos.Offset<0||pos.Offset>=len(file.raw){return fail()}
    return pos.Offset,nil
}

func prepareTypedIRSelectedCRC32StockActionEvidence(owner *typedIRDependencyCapsuleOwner,
    roots *typedIRCRC32RootEffects)([]typedIRSelectedCRC32StockActionEvidence,error){
    fail:=func()([]typedIRSelectedCRC32StockActionEvidence,error){return nil,fmt.Errorf("different selected CRC stock action source owner")}
    if owner==nil||owner.plan==nil||owner.Package==nil||owner.Package.Type==nil||
        owner.Source==nil||owner.Source.Type==nil||owner.Source.Info==nil||
        roots==nil||roots.source==nil||roots.actualTable==nil||roots.source.owner==nil||
        owner.Package.Type!=roots.source.owner||owner.plan.owner(roots.source.owner.Path())!=owner||
        owner.Source.Type==roots.source.owner||owner.Source.Type.Path()!=roots.source.owner.Path()||
        !owner.Source.Type.Complete(){return fail()}
    if err:=owner.revalidate();err!=nil{return nil,err}
    if err:=roots.revalidateSourceOnly();err!=nil{return nil,err}
    // Both independent source checkers bind direct imports to the
    // same actual canonical source package objects. The compiler
    // export-data graph alone is not a direct edge proof.
    expected:=map[*types.Package]bool{}
    for _,dep:=range roots.source.deps{
        if dep.owner==nil||expected[dep.owner]{return fail()}
        expected[dep.owner]=true
    }
    if len(owner.imports)!=len(expected){return fail()}
    for _,actual:=range owner.imports{
        if !expected[actual]{return fail()};delete(expected,actual)
    }
    if len(expected)!=0{return fail()}

    actualInfo:=owner.Source.Info
    if len(actualInfo.InitOrder)!=len(roots.source.info.InitOrder)||len(roots.actions)!=3{return fail()}
    table,err:=typedIRCRC32TableType(owner.Source.Type);if err!=nil{return nil,err}
    pins:=typedIRCRC32SourcePins()
    var out []typedIRSelectedCRC32StockActionEvidence
    seen:=map[int]bool{}
    for _,action:=range roots.actions{
        if action.source==nil||action.site.kind!="variable"||action.site.name!=action.source.Name()||
            action.initIndex<0||action.initIndex>=len(actualInfo.InitOrder)||seen[action.initIndex]{return fail()}
        seen[action.initIndex]=true
        original:=roots.source.info.InitOrder[action.initIndex]
        actual:=actualInfo.InitOrder[action.initIndex]
        if original==nil||actual==nil||len(original.Lhs)!=1||original.Lhs[0]!=action.source||
            len(actual.Lhs)!=1||actual.Rhs==nil||original.Rhs==nil{return fail()}
        variable:=actual.Lhs[0]
        if variable==nil||variable.Pkg()!=owner.Source.Type||variable.Name()!=action.site.name||
            owner.Source.Type.Scope().Lookup(variable.Name())!=variable{
            return fail()
        }
        switch action.kind{
        case crc32RootIEEETable:
            if !types.Identical(variable.Type(),types.NewPointer(table))||action.exported!=roots.actualIEEE{return fail()}
        case crc32RootIEEEOnce,crc32RootCastagnoliOnce:
            sig,_:=variable.Type().(*types.Signature)
            if sig==nil||!irStdSignature(sig,false,nil,nil)||action.exported!=nil{return fail()}
        default:return fail()
        }
        var file *typedIRDependencyCapsuleFile
        for _,candidate:=range owner.files{
            if candidate==nil{return fail()}
            if candidate.name!=action.site.file{continue}
            if file!=nil{return fail()};file=candidate
        }
        if file==nil||file.ast==nil||file.role!="go"||file.name!=filepath.Base(file.name)||
            file.path!=filepath.Join(roots.source.dir,file.name)||pins[file.name]==""||
            file.sha256!=pins[file.name]||fmt.Sprintf("%x",sha256.Sum256(file.raw))!=file.sha256{return fail()}
        fcount:=0
        for _,f:=range owner.Source.Files{if f==file.ast{fcount++}}
        if fcount!=1{return fail()}
        var declaration *ast.Ident
        for _,decl:=range file.ast.Decls{
            gen,_:=decl.(*ast.GenDecl);if gen==nil{continue}
            for _,spec:=range gen.Specs{
                v,_:=spec.(*ast.ValueSpec);if v==nil{continue}
                for _,id:=range v.Names{if actualInfo.Defs[id]==variable{
                    if declaration!=nil{return fail()};declaration=id
                }}
            }
        }
        if declaration==nil{return fail()}
        offset,err:=typedIRSelectedCRC32PhysicalSourceOffset(owner,file,declaration);if err!=nil{return nil,err}
        if offset!=action.site.offset||declaration.Name!=variable.Name()||
            offset<0||offset+len(declaration.Name)>len(file.raw)||
            string(file.raw[offset:offset+len(declaration.Name)])!=declaration.Name{return fail()}
        rhsOffset,err:=typedIRSelectedCRC32PhysicalSourceOffset(owner,file,actual.Rhs);if err!=nil{return nil,err}
        originalStart:=roots.source.fs.PositionFor(original.Rhs.Pos(),false)
        originalEnd:=roots.source.fs.PositionFor(original.Rhs.End(),false)
        if originalStart.Filename!=file.path||originalEnd.Filename!=file.path||
            rhsOffset!=originalStart.Offset||int(actual.Rhs.End()-actual.Rhs.Pos())!=originalEnd.Offset-originalStart.Offset{
            return fail()
        }
        var effect typedIRDependencyCapsuleEffectSpec
        count:=0
        for _,row:=range owner.effects{
            if row.File==file.name&&row.Offset==offset&&row.Kind=="variable"&&row.Name==variable.Name(){
                count++;effect=row
            }
        }
        // This action constructs the real original eager value or
        // private Once closure. Any later lazy invocation is a separate
        // scoped operation effect, not this original InitOrder action.
        if count!=1||effect.Disposition!="represented"||effect.Phase!="task"{return fail()}
        // This ID is a physical action-evidence identity, not a
        // common effect ID or permission. F/B bind it to the actual
        // complete owner census and actual native task occurrence.
        id:=fmt.Sprintf("%s:%s:%d:init:%d",roots.source.owner.Path(),file.name,offset,action.initIndex)
        proof:=fmt.Sprintf("%x",sha256.Sum256([]byte(fmt.Sprintf("typed-crc32-stock-source-action-v1\x00%s\x00%s\x00%d\x00%d\x00%s\x00%s\x00%s",id,file.sha256,action.kind,rhsOffset,effect.Disposition,effect.Phase,effect.Reason))))
        out=append(out,typedIRSelectedCRC32StockActionEvidence{owner:owner,action:action,variable:variable,
            initializer:actual,file:file,effect:effect,offset:offset,initIndex:action.initIndex,id:id,proofSHA:proof})
    }
    return out,nil
}

func typedIRSelectedCRC32RevalidateStockActionEvidence(rows []typedIRSelectedCRC32StockActionEvidence,
    owner *typedIRDependencyCapsuleOwner,roots *typedIRCRC32RootEffects)error{
    fresh,err:=prepareTypedIRSelectedCRC32StockActionEvidence(owner,roots);if err!=nil{return err}
    if len(rows)!=len(fresh){return fmt.Errorf("different final selected CRC stock action evidence census")}
    for j,row:=range rows{if row!=fresh[j]{return fmt.Errorf("different final selected CRC stock action evidence")}}
    return nil
}
