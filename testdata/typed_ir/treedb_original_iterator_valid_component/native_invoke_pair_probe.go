package main

import (
    "fmt"
    "os"
    "treedb.dev/internal/tree"
    "treedb.dev/readonly"
)

func die(detail string) { fmt.Fprintln(os.Stderr,detail); os.Exit(1) }

func cursor(db *readonly.DB,start,end []byte)*tree.Iterator {
    selected,err:=db.Iterator(start,end)
    if err!=nil{die("unproved original readonly Iterator: "+fmt.Sprint(err))}
    actual,ok:=selected.(*tree.Iterator)
    if !ok||actual==nil{die(fmt.Sprintf("unproved original concrete Iterator class: %T",selected))}
    return actual
}

func main(){
    if len(os.Args)!=2{die("expected exact frozen synthetic database path")}
    db,err:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
    if err!=nil||db==nil{die("unproved original readonly Open: "+fmt.Sprint(err))}
    defer db.Close()
    start,end:=[]byte("alpha/0000"),[]byte("alpha/0001")
    left,right:=cursor(db,start,end),cursor(db,start,end)
    if left==right{die("different actual live iterator identities required")}
    defer left.Close()
    defer right.Close()
    observe:=func(label string,wantLeft,wantRight bool){
        lv,lc:=left.Valid(),left.Error()==nil
        rv,rc:=right.Valid(),right.Error()==nil
        if lv!=wantLeft||rv!=wantRight||!lc||!rc{die(fmt.Sprintf("different original pair state %s %t %t %t %t",label,lv,lc,rv,rc))}
        fmt.Fprintln(os.Stderr,label,lv,lc,rv,rc)
    }
    observe("initial",true,true)
    left.Next()
    observe("next-left",false,true)
    left.Seek(start)
    observe("seek-left",true,true)
    right.Next()
    observe("next-right",true,false)
    // No observation after either owned iterator is closed.
}
