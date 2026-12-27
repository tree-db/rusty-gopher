package main

import (
    "fmt"
    "os"
    "treedb.dev/engine/iterator"
    "treedb.dev/internal/tree"
    "treedb.dev/readonly"
)

func observe_bounds(it *tree.Iterator) (bool, int, int, string, bool, int, int, string) {
    start,end := it.Domain()
    return start==nil,len(start),cap(start),string(start),end==nil,len(end),cap(end),string(end)
}

func die(detail string) {fmt.Fprintln(os.Stderr,detail);os.Exit(1)}
func fresh(s string) []byte {b:=make([]byte,len(s));copy(b,s);return b}
type bound struct{nilValue bool;length,capacity int;raw string}
func expected(b []byte) bound {return bound{b==nil,len(b),cap(b),string(b)}}
func selected(it iterator.Iterator,err error)*tree.Iterator{
    c,ok:=it.(*tree.Iterator)
    if err!=nil||!ok||c==nil{die(fmt.Sprintf("different live selected original concrete: %T",it))}
    return c
}
func print(label string,it *tree.Iterator,wantStart,wantEnd bound){
    sn,sl,sc,s,en,el,ec,e:=observe_bounds(it)
    if (bound{sn,sl,sc,s})!=wantStart||(bound{en,el,ec,e})!=wantEnd{die("different actual original retained bounds "+label)}
    fmt.Fprintf(os.Stderr,"%s %t %d %d %q %t %d %d %q\n",label,sn,sl,sc,s,en,el,ec,e)
}
func main(){
    if len(os.Args)!=2{die("expected exact frozen synthetic database")}
    db,err:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
    if err!=nil||db==nil{die("unproved actual original readonly owner")}
    defer db.Close()
    check:=func(label string,start,end []byte,reverse bool,expectValid bool){
        var public iterator.Iterator
        var err error
        if reverse{public,err=db.ReverseIterator(start,end)}else{public,err=db.Iterator(start,end)}
        it:=selected(public,err)
        defer it.Close()
        if it.Valid()!=expectValid{die("different actual selected original cursor validity "+label)}
        ws,we:=expected(start),expected(end)
        print(label+"-before",it,ws,we)
        if expectValid{it.Next();print(label+"-after",it,ws,we)}
        // No original slice escapes observe_bounds, no mutation or observation after close.
    }
    check("nil",nil,nil,false,true)
    check("empty-start",fresh(""),fresh("alpha/0002"),false,true)
    check("reverse",fresh("alpha/0001"),fresh("alpha/0003"),true,true)
    check("empty-end",nil,fresh(""),false,false)
}
