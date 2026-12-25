package compiler

// Explicit source-owned target-endian initializer safety receipt.
// This is not admission of general unsafe expressions or arbitrary hand
// Rust. It proves the narrow original uint16/first-byte endian test and
// the exact safe target-endian hand result for an already bound manual
// local initializer. The same actual Go/Rust target and startup/effect
// owner remain obligations of the enclosing selected source transaction.
import (
    "bytes"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

const typedIRManualTargetEndianRust = "use super::Result0;\n\npub(super) fn invoke() -> Result0 {\n    cfg!(target_endian = \"little\")\n}\n"

type typedIRManualTargetEndianInitializerReceipt struct{
    decl *typedIRManualInitializerDecl
    pkg *Package
    variable,local *types.Var
    initializer *types.Initializer
    valueSpec *ast.ValueSpec
    wordType,byteType,unsafePointer *types.TypeName
    unsafeOwner *types.Package
    file IRFileID
    ordinal int
    identity,goFile,goSHA,rustSHA,declSHA,rhsSHA,proofSHA string
    declaration,rhs IRSpan
}

func proveTypedIRManualTargetEndianInitializer(d *typedIRManualInitializerDecl)(*typedIRManualTargetEndianInitializerReceipt,error){
    fail:=func()(*typedIRManualTargetEndianInitializerReceipt,error){return nil,fmt.Errorf("different actual manual target-endian initializer source/ABI")}
    if d==nil||d.program==nil||d.program.manualPlan==nil||d.pkg==nil||d.pkg.Type==nil||
        d.pkg.Info==nil||d.variable==nil||d.init==nil||d.literal==nil||d.literal.Body==nil||
        d.rhs==nil||d.file==0||int(d.file)>=len(d.program.Files)||d.ordinal<0{return fail()}
    p,m:=d.program,d.program.manualPlan
    if err:=m.recheckInitializer(d);err!=nil{return nil,err}
    file:=p.Files[d.file]
    if file.ID!=d.file||file.Source==nil||file.AST==nil||file.Path!=d.spec.GoFile||
        d.variable.Pkg()!=d.pkg.Type||d.variable.Parent()!=d.pkg.Type.Scope()||
        d.pkg.Type.Scope().Lookup(d.variable.Name())!=d.variable||
        d.pkg.Type.Path()!=d.spec.Package||d.variable.Name()!=d.spec.Variable||
        d.ordinal>=len(d.pkg.Info.InitOrder)||d.pkg.Info.InitOrder[d.ordinal]!=d.init||
        len(d.init.Lhs)!=1||d.init.Lhs[0]!=d.variable||ast.Unparen(d.init.Rhs)!=d.rhs||
        !typedIRMethodSiteIdentical(d.variable.Type(),types.Typ[types.Bool])||
        !typedIRMethodSiteIdentical(d.result,types.Typ[types.Bool])||
        !bytes.Equal(d.rust,[]byte(typedIRManualTargetEndianRust))||
        typedIRManualDigest(d.rust)!=d.spec.RustSHA256||
        typedIRManualDigest(file.Source)!=d.spec.GoSHA256||p.GoSizes==nil||
        p.GoSizes.Sizeof(types.Typ[types.Uint16])!=2||p.GoSizes.Sizeof(types.Typ[types.Uint8])!=1{
        return fail()
    }
    info:=d.pkg.Info
    if len(d.rhs.Args)!=0||d.rhs.Ellipsis.IsValid()||ast.Unparen(d.rhs.Fun)!=d.literal||
        !typedIRMethodSiteIdentical(info.TypeOf(d.init.Rhs),types.Typ[types.Bool])||
        len(d.literal.Body.List)!=2||!typedIRManualInitializerLocalUses(d.pkg,d.literal){return fail()}
    sig,_:=info.TypeOf(d.literal).(*types.Signature)
    if sig==nil||!irStdSignature(sig,false,nil,[]types.Type{types.Typ[types.Bool]})||
        typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return fail()}
    wordType,_:=types.Universe.Lookup("uint16").(*types.TypeName)
    byteType,_:=types.Universe.Lookup("byte").(*types.TypeName)
    pointerName,_:=types.Unsafe.Scope().Lookup("Pointer").(*types.TypeName)
    if wordType==nil||byteType==nil||pointerName==nil{return fail()}

    // One actual local uint16 word with constant numeric value one.
    declaration,_:=d.literal.Body.List[0].(*ast.DeclStmt)
    if declaration==nil{return fail()}
    gen,_:=declaration.Decl.(*ast.GenDecl)
    if gen==nil||gen.Tok!=token.VAR||len(gen.Specs)!=1{return fail()}
    vs,_:=gen.Specs[0].(*ast.ValueSpec)
    if vs==nil||len(vs.Names)!=1||len(vs.Values)!=1||vs.Type==nil{return fail()}
    local,_:=info.Defs[vs.Names[0]].(*types.Var)
    wordExpr,_:=ast.Unparen(vs.Type).(*ast.Ident)
    one:=func(expr ast.Expr,want types.Type)bool{
        expr=ast.Unparen(expr)
        tv:=info.Types[expr]
        if tv.Value==nil||tv.Value.Kind()!=constant.Int||tv.Type==nil||!types.AssignableTo(tv.Type,want){return false}
        n,ok:=constant.Int64Val(tv.Value);return ok&&n==1
    }
    if local==nil||local.IsField()||local.Pkg()!=d.pkg.Type||local.Parent()==nil||
        local.Parent()==d.pkg.Type.Scope()||wordExpr==nil||info.Uses[wordExpr]!=wordType||
        !typedIRMethodSiteIdentical(info.TypeOf(vs.Type),types.Typ[types.Uint16])||
        !typedIRMethodSiteIdentical(local.Type(),types.Typ[types.Uint16])||
        !one(vs.Values[0],types.Typ[types.Uint16]){return fail()}

    // Exactly one returned boolean compares the first addressable byte
    // of that same local word against one. Both conversions are actual
    // checked type conversions, not function calls with matching names.
    ret,_:=d.literal.Body.List[1].(*ast.ReturnStmt)
    if ret==nil||len(ret.Results)!=1{return fail()}
    eq,_:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
    if eq==nil||eq.Op!=token.EQL||
        !typedIRMethodSiteIdentical(info.TypeOf(eq),types.Typ[types.Bool])||
        !one(eq.Y,types.Typ[types.Uint8]){return fail()}
    deref,_:=ast.Unparen(eq.X).(*ast.StarExpr)
    if deref==nil||!typedIRMethodSiteIdentical(info.TypeOf(deref),types.Typ[types.Uint8]){return fail()}
    byteConvert,_:=ast.Unparen(deref.X).(*ast.CallExpr)
    if byteConvert==nil||len(byteConvert.Args)!=1||byteConvert.Ellipsis.IsValid(){return fail()}
    ptrSyntax,_:=ast.Unparen(byteConvert.Fun).(*ast.StarExpr)
    if ptrSyntax==nil||!info.Types[ptrSyntax].IsType()||
        !typedIRMethodSiteIdentical(info.TypeOf(ptrSyntax),types.NewPointer(types.Typ[types.Uint8]))||
        !typedIRMethodSiteIdentical(info.TypeOf(byteConvert),types.NewPointer(types.Typ[types.Uint8])){return fail()}
    byteSyntax,_:=ast.Unparen(ptrSyntax.X).(*ast.Ident)
    if byteSyntax==nil||info.Uses[byteSyntax]!=byteType{return fail()}
    unsafeConvert,_:=ast.Unparen(byteConvert.Args[0]).(*ast.CallExpr)
    if unsafeConvert==nil||len(unsafeConvert.Args)!=1||unsafeConvert.Ellipsis.IsValid(){return fail()}
    sel,_:=ast.Unparen(unsafeConvert.Fun).(*ast.SelectorExpr)
    if sel==nil||info.Selections[sel]!=nil||info.Uses[sel.Sel]!=pointerName||
        !info.Types[sel].IsType()||
        !typedIRMethodSiteIdentical(info.TypeOf(sel),types.Typ[types.UnsafePointer])||
        !typedIRMethodSiteIdentical(info.TypeOf(unsafeConvert),types.Typ[types.UnsafePointer]){return fail()}
    qualifier,_:=ast.Unparen(sel.X).(*ast.Ident)
    if qualifier==nil{return fail()}
    pn,_:=info.Uses[qualifier].(*types.PkgName)
    if pn==nil||pn.Pkg()!=d.pkg.Type||pn.Imported()!=types.Unsafe{return fail()}
    address,_:=ast.Unparen(unsafeConvert.Args[0]).(*ast.UnaryExpr)
    if address==nil||address.Op!=token.AND||
        !typedIRMethodSiteIdentical(info.TypeOf(address),types.NewPointer(types.Typ[types.Uint16])){return fail()}
    actualLocal,_:=ast.Unparen(address.X).(*ast.Ident)
    if actualLocal==nil||info.Uses[actualLocal]!=local{return fail()}
    uses:=0
    ast.Inspect(d.literal.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==local{
            if id==actualLocal{uses++}else{uses+=2}
        }
        return true
    })
    if uses!=1{return fail()}

    // Rejoin the exact original package ValueSpec and RHS spans. The
    // source/hand identity is distinct from its transient compiler ID.
    var original *ast.ValueSpec
    for _,node:=range file.AST.Decls{
        g,ok:=node.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
        for _,item:=range g.Specs{
            x,ok:=item.(*ast.ValueSpec);if !ok{continue}
            for _,id:=range x.Names{if info.Defs[id]==d.variable{
                if original!=nil||len(x.Names)!=1||len(x.Values)!=1||x.Values[0]!=d.init.Rhs{return fail()}
                original=x
            }}
        }
    }
    if original==nil{return fail()}
    declSpan,rhsSpan:=p.SpanNode(original),p.SpanNode(d.init.Rhs)
    valid:=func(span IRSpan)bool{return span.File==d.file&&span.Start>=0&&span.End>span.Start&&span.End<=len(file.Source)}
    if !valid(declSpan)||!valid(rhsSpan)||rhsSpan.Start<declSpan.Start||rhsSpan.End>declSpan.End{return fail()}
    r:=&typedIRManualTargetEndianInitializerReceipt{decl:d,pkg:d.pkg,variable:d.variable,local:local,initializer:d.init,
        valueSpec:original,wordType:wordType,byteType:byteType,unsafePointer:pointerName,unsafeOwner:types.Unsafe,
        file:d.file,ordinal:d.ordinal,identity:"go.init-value/v1:"+d.pkg.Type.Path()+"#"+d.variable.Name(),
        goFile:file.Path,goSHA:d.spec.GoSHA256,rustSHA:d.spec.RustSHA256,
        declSHA:typedIRManualDigest(file.Source[declSpan.Start:declSpan.End]),
        rhsSHA:typedIRManualDigest(file.Source[rhsSpan.Start:rhsSpan.End]),declaration:declSpan,rhs:rhsSpan}
    proof,err:=json.Marshal(struct{
        Scope,Identity,GoFile,GoSHA,RustSHA,DeclarationSHA,RHSSHA string
        Ordinal,DeclarationStart,DeclarationEnd,RHSStart,RHSEnd int
    }{"checked uint16 first byte native endian test; safe Rust target_endian cfg; same native target required",
        r.identity,r.goFile,r.goSHA,r.rustSHA,r.declSHA,r.rhsSHA,r.ordinal,
        declSpan.Start,declSpan.End,rhsSpan.Start,rhsSpan.End})
    if err!=nil{return nil,err}
    r.proofSHA=typedIRManualDigest(proof)
    return r,nil
}

func(r *typedIRManualTargetEndianInitializerReceipt) revalidate()error{
    if r==nil||r.decl==nil{return fmt.Errorf("missing actual target-endian initializer receipt")}
    now,err:=proveTypedIRManualTargetEndianInitializer(r.decl);if err!=nil{return err}
    if *now!=*r{return fmt.Errorf("different final actual target-endian initializer receipt")}
    return nil
}
