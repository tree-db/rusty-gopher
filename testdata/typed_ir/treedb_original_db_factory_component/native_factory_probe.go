package main

import (
    "fmt"
    "os"
    "treedb.dev/internal/tree"
    "treedb.dev/readonly"
)

func die(detail string){fmt.Fprintln(os.Stderr,detail);os.Exit(1)}
func main(){
    if len(os.Args)!=2{die("expected exact frozen synthetic database")}
    db,err:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
    if err!=nil||db==nil{die("unproved actual original readonly owner")}
    defer db.Close()
    forwardResult,err:=db.Iterator([]byte("alpha/0000"),[]byte("alpha/0003"))
    forward,ok:=forwardResult.(*tree.Iterator)
    if err!=nil||!ok||forward==nil{die(fmt.Sprintf("different actual selected forward concrete: %T",forwardResult))}
    defer forward.Close()
    reverseResult,err:=db.ReverseIterator([]byte("alpha/0000"),[]byte("alpha/0003"))
    reverse,ok:=reverseResult.(*tree.Iterator)
    if err!=nil||!ok||reverse==nil{die(fmt.Sprintf("different actual selected reverse concrete: %T",reverseResult))}
    defer reverse.Close()
    observe:=func(it *tree.Iterator,key string) string{
        if !it.Valid()||it.Error()!=nil||string(it.Key())!=key{die("different actual live factory cursor "+key)}
        return string(it.Key())
    }
    fmt.Fprintln(os.Stderr,"forward",observe(forward,"alpha/0000"),true)
    fmt.Fprintln(os.Stderr,"reverse",observe(reverse,"alpha/0002"),true)
    if forward==reverse{die("distinct original live child identity not established")}
    fmt.Fprintln(os.Stderr,"distinct",forward!=reverse)
    forward.Next()
    fmt.Fprintln(os.Stderr,"forward-step",observe(forward,"alpha/0001"),observe(reverse,"alpha/0002"))
    reverse.Next()
    fmt.Fprintln(os.Stderr,"reverse-step",observe(forward,"alpha/0001"),observe(reverse,"alpha/0001"))
    unboundedResult,err:=db.Iterator(nil,nil)
    unbounded,ok:=unboundedResult.(*tree.Iterator)
    if err!=nil||!ok||unbounded==nil{die("different actual nil bounds concrete")}
    defer unbounded.Close()
    fmt.Fprintln(os.Stderr,"nil-bounds",observe(unbounded,"alpha/0000"),true)
    emptyResult,err:=db.Iterator(nil,[]byte{})
    empty,ok:=emptyResult.(*tree.Iterator)
    if err!=nil||!ok||empty==nil{die("different actual empty upper concrete")}
    defer empty.Close()
    if empty.Valid()||empty.Error()!=nil{die("different actual nonnil empty upper domain")}
    fmt.Fprintln(os.Stderr,"empty-upper",empty.Valid(),empty.Error()==nil)
    // No observations after cleanup, no operation on invalid cursor beyond
    // initial Valid/Error, no arbitrary borrowed view or source error claim.
}
