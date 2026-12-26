//go:build go1.25 && !js

package compiler

import (
    "crypto/rand"
    "fmt"
    "os"
    "path/filepath"
)

func typedIRInitializedLibraryDiagnosticWriteReport(parent,destination string,raw []byte)error{
    root,stable,err:=typedIRInitializedLibraryDiagnosticReportRoot(parent)
    if err!=nil{return err}
    defer root.Close()
    return typedIRInitializedLibraryDiagnosticPublish(root,stable,destination,raw)
}

// Bind all report publication and cleanup to the same actual validated
// directory. Rechecking the pathname is not used as a substitute for
// directory-relative operations.
func typedIRInitializedLibraryDiagnosticReportRoot(parent string)(*os.Root,func()bool,error){
    if !filepath.IsAbs(parent)||filepath.Clean(parent)!=parent{return nil,nil,fmt.Errorf("diagnostic report parent is not canonical")}
    physical,err:=filepath.EvalSymlinks(parent)
    if err!=nil||physical!=parent{return nil,nil,fmt.Errorf("diagnostic report parent changed")}
    expected,err:=os.Lstat(parent)
    if err!=nil||!expected.IsDir(){return nil,nil,fmt.Errorf("diagnostic report parent is not a directory")}
    root,err:=os.OpenRoot(parent)
    if err!=nil{return nil,nil,err}
    stable:=func()bool{
        opened,e:=root.Stat(".")
        if e!=nil||!opened.IsDir()||!os.SameFile(expected,opened){return false}
        resolved,e:=filepath.EvalSymlinks(parent)
        if e!=nil||resolved!=parent{return false}
        current,e:=os.Lstat(parent)
        return e==nil&&current.IsDir()&&os.SameFile(expected,current)
    }
    if !stable(){root.Close();return nil,nil,fmt.Errorf("diagnostic report parent identity changed")}
    return root,stable,nil
}

func typedIRInitializedLibraryDiagnosticPublish(root *os.Root,stable func()bool,destination string,raw []byte)error{
    if root==nil||stable==nil||destination=="."||destination==".."||destination==""||filepath.Base(destination)!=destination||!stable(){
        return fmt.Errorf("diagnostic report parent identity changed")
    }
    name:=".go2rust-library-diagnostics-"+rand.Text()
    tmp,err:=root.OpenFile(name,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
    if err!=nil{return err}
    original,statErr:=tmp.Stat()
    if statErr!=nil||!original.Mode().IsRegular(){
        tmp.Close()
        return fmt.Errorf("could not establish initialized library diagnostic temporary report identity")
    }
    defer func(){
        current,e:=root.Lstat(name)
        if e==nil&&current.Mode().IsRegular()&&os.SameFile(original,current){_ = root.Remove(name)}
    }()
    n,err:=tmp.Write(raw)
    closeErr:=tmp.Close()
    if err!=nil{return err};if closeErr!=nil{return closeErr};if n!=len(raw){return fmt.Errorf("short initialized library diagnostic report write")}
    current,err:=root.Lstat(name)
    if err!=nil||!current.Mode().IsRegular()||!os.SameFile(original,current)||current.Size()!=int64(len(raw))||!stable(){
        return fmt.Errorf("diagnostic report directory or temporary identity changed")
    }
    return root.Link(name,destination)
}
