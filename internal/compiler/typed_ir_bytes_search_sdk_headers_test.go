package compiler

import (
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestTypedIRBytesSearchSDKHeaderCustody(t *testing.T){
    p,_:=typedIRBytesBoundarySourceProgram(t,`package main
import "bytes"
func main(){a:=[]byte{0xd1,0x14};println(bytes.Index(a,a))}
`)
    // The actual ordinary bytes-only route positively requires the
    // installed canonical headers.
    source,err:=authenticateTypedIRBytesSource(p.StockProfile)
    if err!=nil{t.Fatal(err)}
    if _,err=prepareTypedIRBytesProvider(p,source);err!=nil{t.Fatal("actual bytes SDK header source receipt",err)}
    if err=authenticateTypedIRBytesSearchSDKHeaders(source.root);err!=nil{t.Fatal(err)}

    // A source-only copy fixture for the two static SDK includes.
    // Do not edit the installed SDK or compile any changed material.
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    dir:=filepath.Join(root,"pkg","include")
    if err=os.MkdirAll(dir,0700);err!=nil{t.Fatal(err)}
    copies:=map[string][]byte{}
    for _,name:=range []string{"textflag.h","asm_amd64.h"}{
        raw,err:=os.ReadFile(filepath.Join(source.root,"pkg","include",name));if err!=nil{t.Fatal(err)}
        copies[name]=raw
        if err=os.WriteFile(filepath.Join(dir,name),raw,0600);err!=nil{t.Fatal(err)}
    }
    if err=authenticateTypedIRBytesSearchSDKHeaders(root);err!=nil{t.Fatal("exact copied static SDK headers rejected",err)}
    for _,name:=range []string{"textflag.h","asm_amd64.h"}{
        path:=filepath.Join(dir,name)
        changed:=append(append([]byte(nil),copies[name]...),byte('\n'))
        if err=os.WriteFile(path,changed,0600);err!=nil{t.Fatal(err)}
        if err=authenticateTypedIRBytesSearchSDKHeaders(root);err==nil||!strings.Contains(err.Error(),"digest mismatch: "+name){
            t.Fatal("changed copied static SDK header admitted",name,err)
        }
        if err=os.WriteFile(path,copies[name],0600);err!=nil{t.Fatal(err)}
    }
    name:="textflag.h"
    path:=filepath.Join(dir,name)
    if err=os.Remove(path);err!=nil{t.Fatal(err)}
    if err=os.Symlink(filepath.Join(source.root,"pkg","include",name),path);err!=nil{t.Fatal(err)}
    if err=authenticateTypedIRBytesSearchSDKHeaders(root);err==nil||!strings.Contains(err.Error(),"noncanonical byte search SDK header: "+name){
        t.Fatal("symlinked header with unchanged bytes admitted",err)
    }
}
