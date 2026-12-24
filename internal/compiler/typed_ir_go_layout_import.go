package compiler

import (
    "go/ast"
    "go/types"
    "strconv"
    "strings"
)

// The canonical unsafe checker pseudo-package has no runtime startup.
// Admit its actual local source import only when the entire selected
// package uses unsafe for checked layout-query call sites. Layout
// operands are not executed, but the source-use census intentionally
// does not prune them: raw unsafe members do not receive permission
// merely by occurring in another unevaluated expression.
func typedIRLayoutOnlyUnsafeImport(p *IRProgram,source,dep *types.Package)bool{
    if p==nil||source==nil||dep!=types.Unsafe||p.GoSizes==nil||p.StockProfile==nil||
        p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
        p.packageIDs[source]==0||p.packageIDs[dep]!=0||!p.StockPaths["unsafe"]||
        p.GoSizes.Sizeof(types.Typ[types.Int])*8!=int64(p.IntBits)||
        p.GoSizes.Sizeof(types.Typ[types.Uintptr])*8!=int64(p.IntBits){
        return false
    }
    meta,ok:=p.StockProfile.packages["unsafe"]
    if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!="unsafe"||meta.ForTest!=""{
        return false
    }
    direct:=false
    for _,actual:=range source.Imports(){if actual==dep{direct=true}}
    if !direct{return false}
    ownerID:=p.packageIDs[source]
    pkg:=p.SourcePackage(ownerID)
    if pkg==nil||pkg.Type!=source||pkg.Info==nil{return false}
    allowed:=map[*ast.Ident]bool{}
    imports:=0
    for _,file:=range pkg.Files{
        if file==nil{return false}
        fid:=p.fileIDs[file]
        if fid==0||int(fid)>=len(p.Files)||p.Files[fid].AST!=file||p.Files[fid].Package!=ownerID{return false}
        // Unsafe imports must not authorize foreign linkage or compiler
        // runtime directives. Ordinary build selection and source-only
        // generation comments do not change this runtime boundary.
        for _,group:=range file.Comments{for _,comment:=range group.List{
            if comment==nil{return false}
            fields:=strings.Fields(comment.Text)
            if len(fields)!=0&&strings.HasPrefix(fields[0],"//go:")&&
                fields[0]!="//go:build"&&fields[0]!="//go:generate"{
                return false
            }
        }}
        hasUnsafe:=false
        for _,spec:=range file.Imports{
            if spec==nil||spec.Path==nil{return false}
            path,err:=strconv.Unquote(spec.Path.Value)
            if err!=nil{return false}
            if path!="unsafe"{continue}
            hasUnsafe=true
            imports++
            var object types.Object
            if spec.Name==nil{
                object=pkg.Info.Implicits[spec]
            }else{
                if spec.Name.Name=="_"{return false}
                object=pkg.Info.Defs[spec.Name]
            }
            imported,_:=object.(*types.PkgName)
            if imported==nil||imported.Imported()!=dep||imported.Pkg()!=source{return false}
        }
        if !hasUnsafe{continue}
        calls:=0
        valid:=true
        ast.Inspect(file,func(n ast.Node)bool{
            if !valid{return false}
            call,ok:=n.(*ast.CallExpr)
            if !ok{return true}
            if _,owned:=typedIRGoLayoutCall(pkg,call);!owned{return true}
            if len(call.Args)!=1||call.Ellipsis.IsValid(){valid=false;return false}
            switch fun:=ast.Unparen(call.Fun).(type){
            case *ast.Ident:
                allowed[fun]=true
            case *ast.SelectorExpr:
                qualifier,_:=ast.Unparen(fun.X).(*ast.Ident)
                if qualifier==nil{valid=false;return false}
                imported,_:=pkg.Info.Uses[qualifier].(*types.PkgName)
                if imported==nil||imported.Imported()!=dep||imported.Pkg()!=source{
                    valid=false;return false
                }
                allowed[qualifier]=true
                allowed[fun.Sel]=true
            default:valid=false;return false
            }
            calls++
            return true
        })
        if !valid||calls==0{return false}
    }
    if imports==0{return false}
    for id,object:=range pkg.Info.Uses{
        if object==nil{continue}
        unsafeMember:=object.Pkg()==dep||
            object==types.Unsafe.Scope().Lookup("Sizeof")||
            object==types.Unsafe.Scope().Lookup("Alignof")||
            object==types.Unsafe.Scope().Lookup("Offsetof")
        qualifier,_:=object.(*types.PkgName)
        if (unsafeMember||qualifier!=nil&&qualifier.Imported()==dep)&&!allowed[id]{
            return false
        }
    }
    return true
}
