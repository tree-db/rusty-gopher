//go:build go1.25 && linux && amd64

package compiler

import (
    "errors"
    "os"
    "path/filepath"
    "testing"
)

func TestTypedIRInitializedLibraryDiagnosticSameDirectoryPublication(t *testing.T){
    work,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(work){t.Fatal("could not establish physical private report root",err)}
    parent:=filepath.Join(work,"reports")
    if err=os.Mkdir(parent,0700);err!=nil{t.Fatal(err)}
    const name="report.json"
    available:=typedIRInitializedLibraryDiagnosticTestCapability(t,work)
    expectedEntries:=0
    err=typedIRInitializedLibraryDiagnosticWriteReport(parent,name,[]byte("original\n"))
    if available{
        if err!=nil{t.Fatal(err)}
        if err=typedIRInitializedLibraryDiagnosticWriteReport(parent,name,[]byte("replacement\n"));err==nil||errors.Is(err,errTypedIRInitializedLibraryDiagnosticReportCapability){
            t.Fatal("existing diagnostic report was overwritten or capability changed",err)
        }
        actual,e:=os.ReadFile(filepath.Join(parent,name))
        if e!=nil||string(actual)!="original\n"{t.Fatal("existing report changed",e)}
        expectedEntries=1
    }else if !errors.Is(err,errTypedIRInitializedLibraryDiagnosticReportCapability){t.Fatal("unavailable publication did not explicitly refuse",err)}
    rows,err:=os.ReadDir(parent)
    if err!=nil||len(rows)!=expectedEntries||available&&rows[0].Name()!=name{t.Fatal("unexpected diagnostic report directory contents",err)}
    root,stable,err:=typedIRInitializedLibraryDiagnosticReportRoot(parent)
    if err!=nil{t.Fatal(err)}
    defer root.Close()
    if !stable(){t.Fatal("fresh physical report directory not authenticated")}

    // A changed pathname is not permission to write elsewhere. The
    // already opened validated directory is distinct from the new path.
    retired:=filepath.Join(work,"retired")
    if err=os.Rename(parent,retired);err!=nil{t.Fatal(err)}
    if err=os.Mkdir(parent,0700);err!=nil{t.Fatal(err)}
    if stable(){t.Fatal("changed report directory identity accepted")}
    if err=typedIRInitializedLibraryDiagnosticPublish(root,stable,"not-published.json",[]byte("no\n"));err==nil{
        t.Fatal("publication accepted changed report directory identity")
    }
    for _,path:=range []string{parent,retired}{
        if _,e:=os.Lstat(filepath.Join(path,"not-published.json"));!os.IsNotExist(e){t.Fatal("unexpected report after directory identity change",e)}
    }
    if available{
        actual,e:=os.ReadFile(filepath.Join(retired,name))
        if e!=nil||string(actual)!="original\n"{t.Fatal("validated retired directory changed",e)}
    }
    rows,err=os.ReadDir(parent);if err!=nil||len(rows)!=0{t.Fatal("replacement directory modified",err)}
    rows,err=os.ReadDir(retired);if err!=nil||len(rows)!=expectedEntries||available&&rows[0].Name()!=name{t.Fatal("validated directory acquired unexpected file",err)}
}

func TestTypedIRInitializedLibraryDiagnosticAnonymousInodePublication(t *testing.T){
    parent,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(parent){t.Fatal("could not establish physical private report root",err)}
    available:=typedIRInitializedLibraryDiagnosticTestCapability(t,parent)
    // The probe deliberately uses its own child directory. Remove only
    // that test helper's evidence from the anonymous-entry comparison by
    // testing publication in a separate same-filesystem directory.
    actualParent:=filepath.Join(parent,"actual-report")
    if err=os.Mkdir(actualParent,0700);err!=nil{t.Fatal(err)}
    parent=actualParent
    if !available{
        err=typedIRInitializedLibraryDiagnosticWriteReport(parent,"checked.json",[]byte("no publication\n"))
        if !errors.Is(err,errTypedIRInitializedLibraryDiagnosticReportCapability){t.Fatal("unavailable anonymous inode did not explicitly refuse",err)}
        rows,e:=os.ReadDir(parent)
        if e!=nil||len(rows)!=0{t.Fatal("unavailable anonymous report created an entry",e)}
        return
    }
    root,stable,err:=typedIRInitializedLibraryDiagnosticReportRoot(parent)
    if err!=nil{t.Fatal(err)}
    defer root.Close()
    dir,err:=root.Open(".")
    if err!=nil{t.Fatal(err)}
    defer dir.Close()
    file,err:=typedIRInitializedLibraryDiagnosticAnonymousReport(dir)
    if err!=nil{t.Fatal("ordinary anonymous report inode unavailable",err)}
    defer file.Close()
    original,err:=typedIRInitializedLibraryDiagnosticAnonymousIdentity(file)
    if err!=nil{t.Fatal(err)}
    if _,err=file.Write([]byte("checked report\n"));err!=nil{t.Fatal(err)}
    before,err:=os.ReadDir(parent)
    if err!=nil||len(before)!=0||!stable(){t.Fatal("anonymous report created a mutable temporary directory entry",err)}
    if err=typedIRInitializedLibraryDiagnosticLinkReport(dir,file,"checked.json");err!=nil{t.Fatal(err)}
    published,err:=root.Lstat("checked.json")
    if err!=nil||!published.Mode().IsRegular()||!os.SameFile(original,published){t.Fatal("different actual published report inode",err)}
    raw,err:=root.ReadFile("checked.json")
    if err!=nil||string(raw)!="checked report\n"{t.Fatal("different actual published report bytes",err)}
    after,err:=os.ReadDir(parent)
    if err!=nil||len(after)!=1||after[0].Name()!="checked.json"{t.Fatal("unexpected anonymous report directory contents",err)}
}
