//go:build go1.25 && linux && amd64

package compiler

import (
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
    if err=typedIRInitializedLibraryDiagnosticWriteReport(parent,name,[]byte("original\n"));err!=nil{t.Fatal(err)}
    if err=typedIRInitializedLibraryDiagnosticWriteReport(parent,name,[]byte("replacement\n"));err==nil{t.Fatal("existing diagnostic report was overwritten")}
    actual,err:=os.ReadFile(filepath.Join(parent,name))
    if err!=nil||string(actual)!="original\n"{t.Fatal("existing report changed",err)}
    rows,err:=os.ReadDir(parent)
    if err!=nil||len(rows)!=1||rows[0].Name()!=name{t.Fatal("temporary diagnostic report retained",err)}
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
    actual,err=os.ReadFile(filepath.Join(retired,name))
    if err!=nil||string(actual)!="original\n"{t.Fatal("validated retired directory changed",err)}
    rows,err=os.ReadDir(parent);if err!=nil||len(rows)!=0{t.Fatal("replacement directory modified",err)}
    rows,err=os.ReadDir(retired);if err!=nil||len(rows)!=1||rows[0].Name()!=name{t.Fatal("validated directory acquired unexpected file",err)}
}

func TestTypedIRInitializedLibraryDiagnosticAnonymousInodePublication(t *testing.T){
    parent,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(parent){t.Fatal("could not establish physical private report root",err)}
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
