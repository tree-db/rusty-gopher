package compiler

import (
    "fmt"
    "go/build/constraint"
    "path"
    "path/filepath"
    "slices"
    "strings"
)

// The pinned actual Go driver, not a partially reconstructed build
// context, selects source files. Bind the exact selected production
// file order against its actual CompiledGoFiles and the authenticated
// original archive. With tests omitted, test metadata is custody only;
// it can include build-ignored _test.go files, never a source owner.
func typedIRArchiveVisibleGoMember(name string)bool{
    return name!=""&&name==filepath.Base(name)&&!filepath.IsAbs(name)&&
        strings.HasSuffix(name,".go")&&!strings.HasPrefix(name,".")&&!strings.HasPrefix(name,"_")&&
        !strings.ContainsAny(name,"/\\\r\n\x00")
}
func typedIRArchiveSelectedGoInventory(dir string,row typedIRSelectedListPackage,archive *typedIRArchivedModuleSnapshot,prefix string)(map[string][]byte,error){
    return typedIRArchiveSelectedGoInventoryWithIgnoredAssembly(dir,row,archive,prefix,nil)
}
func typedIRArchiveSelectedGoInventoryWithIgnoredAssembly(dir string,row typedIRSelectedListPackage,archive *typedIRArchivedModuleSnapshot,prefix string,ordinary *typedIRGoEnvironment)(map[string][]byte,error){
    if archive==nil{return nil,fmt.Errorf("missing authenticated selected archive source inventory")}
    // This preflight scans every authenticated member, including those
    // outside this selected package. Charge before any traversal so a
    // continuing diagnostic cannot rescan after exhausting shared work.
    cost:=int64(len(archive.members))
    if ordinary!=nil{
        if len(row.IgnoredOtherFiles)>len(archive.members){return nil,fmt.Errorf("invalid selected archived package metadata: %s: excessive ignored other roster",row.ImportPath)}
        cost+=int64(len(row.IgnoredOtherFiles))
    }
    if err:=archive.work.spend("extracted path work",cost);err!=nil{return nil,err}
    var ignored map[string]bool
    if ordinary!=nil{
        var err error
        ignored,err=typedIRArchiveIgnoredAssemblyRoster(ordinary,row,archive,prefix)
        if err!=nil{return nil,err}
    }
    selected,err:=typedIRStockInventoryNames(dir,row.GoFiles,false)
    compiled,compileErr:=typedIRStockInventoryNames(dir,row.CompiledGoFiles,true)
    if err!=nil||compileErr!=nil||len(selected)==0||!slices.Equal(selected,compiled){
        return nil,fmt.Errorf("archived selected and compiled source order differs: %s",row.ImportPath)
    }
    classified:=map[string]bool{}
    files:=map[string][]byte{}
    for _,name:=range selected{
        m,ok:=archive.members[prefix+name]
        if !typedIRArchiveVisibleGoMember(name)||strings.HasSuffix(name,"_test.go")||!ok||!m.captured||classified[name]{
            return nil,fmt.Errorf("invalid actual selected archived production source: %s",name)
        }
        classified[name]=true
        files[name]=m.source
    }
    for _,list:=range []struct{names []string; testsOnly bool}{
        {row.IgnoredGoFiles,false},{row.TestGoFiles,true},{row.XTestGoFiles,true},
    }{
        for _,name:=range list.names{
            member,ok:=archive.members[prefix+name]
            test:=strings.HasSuffix(name,"_test.go")
            if !typedIRArchiveVisibleGoMember(name)||!ok||classified[name]||list.testsOnly&&!test||test&&member.captured||!test&&!member.captured{
                return nil,fmt.Errorf("different actual ignored/test archive source metadata: %s",name)
            }
            // Test files and ignored source inputs are not returned to
            // the Go parser, checker, IR graph or emitted file mapping.
            classified[name]=true
        }
    }
    firstUnrepresentedAssembly:=""
    for key:=range archive.members{
        name,ok:=strings.CutPrefix(key,prefix)
        if !ok||path.Base(name)!=name{continue}
        if ordinary!=nil&&typedIRArchiveVisibleAssemblyMember(name)&&!ignored[name]&&
            (firstUnrepresentedAssembly==""||name<firstUnrepresentedAssembly){firstUnrepresentedAssembly=name}
        if !typedIRArchiveVisibleGoMember(name)||strings.HasSuffix(name,"_test.go"){continue}
        if !classified[name]{return nil,fmt.Errorf("unrepresented archived production Go source member: %s",name)}
    }
    if firstUnrepresentedAssembly!=""{
        return nil,fmt.Errorf("invalid selected archived package metadata: %s: unrepresented archived assembly member %q",row.ImportPath,firstUnrepresentedAssembly)
    }
    return files,nil
}

// Build constraint comments are source-selection metadata as observed
// through the actual pinned driver. Parse their syntax; leave actual
// file-language selection to the checked Go AST/FileVersions. The
// compiler never executes go generate, including in archived source.
// Other pragmas/line remapping remain distinct unproved effects.
func typedIRArchiveSourceComment(text string)error{
    if constraint.IsGoBuild(text)||constraint.IsPlusBuild(text){
        if _,err:=constraint.Parse(text);err!=nil{return fmt.Errorf("unproved selected source build constraint")}
        return nil
    }
    if strings.HasPrefix(text,"//go:generate ")||strings.HasPrefix(text,"//go:generate\t"){return nil}
    if strings.HasPrefix(text,"//go:")||strings.HasPrefix(text,"//line ")||strings.HasPrefix(text,"/*line "){
        return fmt.Errorf("unproved selected source directive")
    }
    return nil
}
