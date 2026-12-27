package main

import (
    "bytes"
    "fmt"
    "os"
    "treedb.dev/internal/tree"
    "treedb.dev/readonly"
)

func die(detail string){fmt.Fprintln(os.Stderr,detail);os.Exit(1)}
func main(){
    if len(os.Args)!=2{die("expected exact frozen synthetic database")}
    db,err:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
    if err!=nil||db==nil{die("unproved original readonly Open")}
    defer db.Close()
    selected,err:=db.Iterator([]byte("alpha/0000"),[]byte("alpha/0002"))
    if err!=nil{die("unproved original readonly Iterator")}
    it,ok:=selected.(*tree.Iterator)
    if !ok||it==nil||!it.Valid()||it.Error()!=nil{die(fmt.Sprintf("unproved original live concrete Iterator: %T",selected))}
    defer it.Close()
    first:=it.KeyCopy(nil)
    if first==nil||string(first)!="alpha/0000"||len(first)!=10||cap(first)!=16{die("different nil destination actual copy")}
    fmt.Fprintln(os.Stderr,"nil",string(first),len(first),cap(first))
    dst:=make([]byte,3,24)
    full:=dst[:cap(dst)]
    for i:=range full{full[i]=0xa5}
    reused:=it.KeyCopy(dst)
    if reused==nil||len(dst)!=3||cap(dst)!=24||len(reused)!=10||cap(reused)!=24||
        &reused[0]!=&dst[0]||string(reused)!="alpha/0000"||!bytes.Equal(full[10:],bytes.Repeat([]byte{0xa5},14)){die("different adequate destination reuse")}
    fmt.Fprintln(os.Stderr,"reuse",string(reused),len(reused),cap(reused),len(dst),cap(dst),full[23])
    reused[0]='X'
    if dst[0]!='X'||first[0]!='a'||full[23]!=0xa5{die("different actual caller backing alias")}
    fmt.Fprintln(os.Stderr,"alias",string(reused),string(first),dst[0],full[23])
    it.Next()
    if !it.Valid()||it.Error()!=nil{die("unproved moved live original cursor")}
    next:=it.KeyCopy(nil)
    if next==nil||string(next)!="alpha/0001"||len(next)!=10||cap(next)!=16||string(first)!="alpha/0000"||
        string(reused)!="Xlpha/0000"||dst[0]!='X'||full[23]!=0xa5{die("different saved copies after moving cursor")}
    fmt.Fprintln(os.Stderr,"move",string(next),len(next),cap(next),string(first),string(reused),dst[0],full[23])
    // No invalid cursor, escaping UnsafeKey, or observation after Close.
}
