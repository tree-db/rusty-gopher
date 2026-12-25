package compiler

// Selected pure-Go dependency with compile-only directives or unentered
// bodyless declarations but genuinely no local source startup roots.
// This is an exact no-local-action proof, not a callable/linkname
// provider or a waiver of any actual entered external effect.
import(
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "path/filepath"
    "strings"
)
func typedIROwnedArchivedStockNoLocalKnownDirectiveSource(checked *typedIRCheckedStockStartupSource,node *typedIRStockStartupSourceNode)error{
    fail:=func(reason string)error{return fmt.Errorf("unproved selected stock compile-only-directive no-local startup: %s",reason)}
    if checked==nil||node==nil||checked.node!=node||checked.owner!=node.owner||checked.checked==nil||checked.info==nil||checked.fs==nil||
        len(node.local)!=0||len(node.blockers)==0||len(checked.info.InitOrder)!=0{return fail("exact checked source and zero local InitOrder")}
    expected:=map[typedIRStockStartupLocalSite]bool{}
    for _,site:=range node.blockers{
        if expected[site]{return fail("unique actual physical directive/bodyless site")};expected[site]=true
    }
    funcs:=map[string]*ast.FuncDecl{}
    attached:=map[*ast.Comment]*ast.FuncDecl{}
    for _,file:=range checked.files{
        for _,decl:=range file.Decls{
            switch d:=decl.(type){
            case *ast.GenDecl:
                if d.Tok==token.VAR{return fail("actual local variable declaration")}
            case *ast.FuncDecl:
                if d.Name==nil||d.Recv==nil&&d.Name.Name=="init"{return fail("actual local explicit init")}
                fn,ok:=checked.info.Defs[d.Name].(*types.Func)
                if !ok||fn.Pkg()!=checked.checked{return fail("actual checked function declaration")}
                if d.Recv==nil{
                    if funcs[d.Name.Name]!=nil{return fail("unique actual package-scope function declaration")}
                    funcs[d.Name.Name]=d
                }
                if d.Doc!=nil{for _,comment:=range d.Doc.List{attached[comment]=d}}
                if d.Body==nil{
                    tf:=checked.fs.File(d.Name.Pos())
                    if tf==nil{return fail("actual physical bodyless declaration")}
                    site:=typedIRStockStartupLocalSite{filepath.Base(tf.Name()),tf.Offset(d.Name.Pos()),"bodyless",d.Name.Name}
                    if !expected[site]{return fail("exact original bodyless declaration receipt")}
                    delete(expected,site)
                }
            default:return fail("unmodeled source declaration")
            }
        }
    }
    for _,file:=range checked.files{for _,group:=range file.Comments{for _,comment:=range group.List{
        raw:=comment.Text
        if !strings.HasPrefix(raw,"//go:")||strings.HasPrefix(raw,"//go:build "){continue}
        tf:=checked.fs.File(comment.Pos());if tf==nil{return fail("actual physical source compiler directive")}
        site:=typedIRStockStartupLocalSite{filepath.Base(tf.Name()),tf.Offset(comment.Pos()),"directive",raw}
        if !expected[site]{return fail("exact original compiler directive receipt")}
        fields:=strings.Fields(raw);if len(fields)==0{return fail("actual directive syntax")}
        switch fields[0]{
        case "//go:generate":
            // Ordinary selected source build does not execute go
            // generate. Physical generated source is already pinned.
            if len(fields)<2{return fail("actual compile-only generate directive")}
        case "//go:linkname":
            // Function-only alias/linkage metadata. Zero local
            // variables/init, no body or provider resolution from it.
            if len(fields)<2||len(fields)>3||!token.IsIdentifier(fields[1])||funcs[fields[1]]==nil{return fail("actual checked function-only linkname directive")}
        case "//go:noescape","//go:nosplit","//go:noinline","//go:nocheckptr","//go:systemstack","//go:uintptrkeepalive","//go:registerparams","//go:nointerface","//go:nowritebarrier","//go:nowritebarrierrec","//go:yeswritebarrierrec":
            if len(fields)!=1||attached[comment]==nil{return fail("actual checked function-only compiler directive")}
        default:return fail("unmodeled compiler or linker directive "+fields[0])
        }
        delete(expected,site)
    }}}
    if len(expected)!=0{return fail("complete actual selected compiler directive/bodyless roster")}
    return nil
}
