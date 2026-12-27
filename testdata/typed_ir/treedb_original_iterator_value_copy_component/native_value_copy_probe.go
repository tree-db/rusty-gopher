package main

import (
    "bytes"
    "crypto/sha256"
    "fmt"
    "os"
    "treedb.dev/internal/tree"
    "treedb.dev/readonly"
)

func die(detail string){fmt.Fprintln(os.Stderr,detail);os.Exit(1)}
func digest(v []byte) string{return fmt.Sprintf("%x",sha256.Sum256(v))}
func main(){
    if len(os.Args)!=2{die("expected exact frozen synthetic database")}
    db,err:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
    if err!=nil||db==nil{die("unproved original readonly Open")}
    defer db.Close()
    selected,err:=db.Iterator([]byte("alpha/0000"),[]byte("alpha/0004"))
    if err!=nil{die("unproved original readonly Iterator")}
    it,ok:=selected.(*tree.Iterator)
    if !ok||it==nil{die(fmt.Sprintf("unproved original concrete Iterator: %T",selected))}
    defer it.Close()
    observe:=func(key string){if !it.Valid()||it.Error()!=nil||string(it.Key())!=key{die("different actual live value cursor "+key)}}
    inline:=[]byte("inline-0-0")
    compressed:=bytes.Repeat([]byte("compressible-alpha/-0001|"),20)
    random:=make([]byte,512)
    for j:=range random{random[j]=byte((2*31+j*17)&0xff)}
    observe("alpha/0000")
    first:=it.ValueCopy(nil)
    if first==nil||!bytes.Equal(first,inline)||len(first)!=10||cap(first)!=16{die("different actual inline nil copy")}
    observe("alpha/0000")
    fmt.Fprintln(os.Stderr,"inline",len(first),cap(first),digest(first))
    it.Next();observe("alpha/0001")
    second:=it.ValueCopy(nil)
    if second==nil||!bytes.Equal(second,compressed)||len(second)!=500||cap(second)!=512||!bytes.Equal(first,inline){die("different actual compressed nil copy")}
    observe("alpha/0001")
    fmt.Fprintln(os.Stderr,"compressed",len(second),cap(second),digest(second))
    it.Next();observe("alpha/0002")
    dst:=make([]byte,3,1024)
    full:=dst[:cap(dst)]
    for i:=range full{full[i]=0xa5}
    reused:=it.ValueCopy(dst)
    if reused==nil||!bytes.Equal(reused,random)||len(reused)!=512||cap(reused)!=1024||len(dst)!=3||cap(dst)!=1024||
        &reused[0]!=&dst[0]||!bytes.Equal(full[512:],bytes.Repeat([]byte{0xa5},512)){die("different actual pointer adequate destination")}
    observe("alpha/0002")
    fmt.Fprintln(os.Stderr,"pointer",len(reused),cap(reused),len(dst),cap(dst),digest(reused),full[1023])
    reused[0]=0xab
    altered:=append([]byte(nil),random...);altered[0]=0xab
    if dst[0]!=0xab||!bytes.Equal(reused,altered)||!bytes.Equal(first,inline)||!bytes.Equal(second,compressed)||full[1023]!=0xa5{
        die("different actual destination alias")
    }
    // A second fresh owned copy of the same live value must still match
    // the original independently expected bytes, not caller mutation.
    independent:=it.ValueCopy(nil)
    if independent==nil||!bytes.Equal(independent,random)||len(independent)!=512||cap(independent)!=512{die("caller copy aliases actual source value")}
    observe("alpha/0002")
    fmt.Fprintln(os.Stderr,"alias",dst[0],full[1023],digest(reused),digest(independent))
    it.Next();observe("alpha/0003")
    nilEmpty:=it.ValueCopy(nil)
    if nilEmpty!=nil||len(nilEmpty)!=0||cap(nilEmpty)!=0{die("different empty copy to nil destination")}
    // Use a separate nonnil buffer: never overwrite the previous saved
    // pointer copy while checking the source nil-vs-empty branch.
    emptyDst:=make([]byte,3,1024)
    emptyFull:=emptyDst[:cap(emptyDst)]
    for i:=range emptyFull{emptyFull[i]=0x5a}
    empty:=it.ValueCopy(emptyDst)
    alias:=false
    if empty!=nil{
        if len(empty)!=0||cap(empty)!=1024{die("different nonnil empty copy descriptor")}
        alias=&empty[:cap(empty)][0]==&emptyDst[0]
        if !alias{die("different empty reused backing")}
    }else if len(empty)!=0||cap(empty)!=0{die("different nil empty copy descriptor")}
    observe("alpha/0003")
    if !bytes.Equal(emptyFull,bytes.Repeat([]byte{0x5a},1024))||!bytes.Equal(first,inline)||!bytes.Equal(second,compressed)||
        !bytes.Equal(reused,altered)||!bytes.Equal(independent,random)||dst[0]!=0xab||full[1023]!=0xa5{
        die("different saved copies or empty destination after movement")
    }
    fmt.Fprintln(os.Stderr,"empty",nilEmpty==nil,empty==nil,len(empty),cap(empty),alias,emptyFull[0],emptyFull[1023])
    fmt.Fprintln(os.Stderr,"saved",digest(first),digest(second),digest(reused),digest(independent),dst[0],full[1023])
    // No invalid cursor, escaping view or observation after Close.
}
