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
    dir,stable,err:=typedIRInitializedLibraryDiagnosticReportRoot(parent)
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
    published,err:=typedIRInitializedLibraryDiagnosticPublishedIdentity(dir,"checked.json")
    if err!=nil||!published.Mode().IsRegular()||!os.SameFile(original,published){t.Fatal("different actual published report inode",err)}
    raw,err:=os.ReadFile(filepath.Join(parent,"checked.json"))
    if err!=nil||string(raw)!="checked report\n"{t.Fatal("different actual published report bytes",err)}
    after,err:=os.ReadDir(parent)
    if err!=nil||len(after)!=1||after[0].Name()!="checked.json"{t.Fatal("unexpected anonymous report directory contents",err)}
}

func TestTypedIRInitializedLibraryDiagnosticWriteSearchOnlyDirectory(t *testing.T){
    work,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(work){t.Fatal("could not establish private physical report root",err)}
    available:=typedIRInitializedLibraryDiagnosticTestCapability(t,work)
    parent:=filepath.Join(work,"write-search")
    if err=os.Mkdir(parent,0700);err!=nil{t.Fatal(err)}
    if err=os.Chmod(parent,0300);err!=nil{t.Fatal(err)}
    t.Cleanup(func(){if e:=os.Chmod(parent,0700);e!=nil{t.Error(e)}})
    info,err:=os.Stat(parent)
    if err!=nil||info.Mode().Perm()!=0300{t.Fatal("different private write/search-only report directory",err)}
    if os.Geteuid()!=0{
        if _,e:=os.ReadDir(parent);!os.IsPermission(e){t.Fatal("ordinary directory enumeration was not denied",e)}
    }
    const name="report.json"
    const content="ordinary own-directory report\n"
    err=typedIRInitializedLibraryDiagnosticWriteReport(parent,name,[]byte(content))
    if available{
        if err!=nil{t.Fatal("write/search-only ordinary report refused",err)}
        if err=typedIRInitializedLibraryDiagnosticWriteReport(parent,name,[]byte("no overwrite"));err==nil||errors.Is(err,errTypedIRInitializedLibraryDiagnosticReportCapability){
            t.Fatal("ordinary write/search report overwrite or unexpected capability change",err)
        }
        raw,e:=os.ReadFile(filepath.Join(parent,name))
        if e!=nil||string(raw)!=content{t.Fatal("different write/search-only ordinary report bytes",e)}
    }else{
        if !errors.Is(err,errTypedIRInitializedLibraryDiagnosticReportCapability){t.Fatal("unavailable report facility did not explicitly refuse",err)}
        if _,e:=os.Lstat(filepath.Join(parent,name));!os.IsNotExist(e){t.Fatal("unavailable ordinary report created a path",e)}
    }
}

func TestTypedIRInitializedLibraryDiagnosticCommittedUnverifiedStatus(t *testing.T){
    work,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(work){t.Fatal("could not establish private physical report root",err)}
    available:=typedIRInitializedLibraryDiagnosticTestCapability(t,work)
    parent:=filepath.Join(work,"report")
    if err=os.Mkdir(parent,0700);err!=nil{t.Fatal(err)}
    dir,stable,err:=typedIRInitializedLibraryDiagnosticReportRoot(parent)
    if err!=nil{t.Fatal(err)}
    defer dir.Close()
    checks:=0
    // This is an ordinary positive own-directory publication with
    // deliberately unavailable final verification, not a mutation or
    // race against a report path. The successful link must not be
    // misreported as a prepublication failure or removed.
    uncertainAfterCommit:=func()bool{
        checks++
        return checks<=2&&stable()
    }
    const name="report.json"
    const content="ordinary committed report\n"
    err=typedIRInitializedLibraryDiagnosticPublish(dir,uncertainAfterCommit,name,[]byte(content))
    if available{
        if !errors.Is(err,errTypedIRInitializedLibraryDiagnosticReportCommittedUnverified)||checks!=3{
            t.Fatal("missing distinct committed-but-unverified status",err,checks)
        }
        raw,e:=os.ReadFile(filepath.Join(parent,name))
        if e!=nil||string(raw)!=content{t.Fatal("committed own report was not retained",e)}
    }else{
        if !errors.Is(err,errTypedIRInitializedLibraryDiagnosticReportCapability){t.Fatal("unavailable report was mislabeled committed",err)}
        if _,e:=os.Lstat(filepath.Join(parent,name));!os.IsNotExist(e){t.Fatal("unavailable report unexpectedly published",e)}
    }
}
