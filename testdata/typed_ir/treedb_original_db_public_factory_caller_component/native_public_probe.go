package main

import (
    "fmt"
    "os"
    "treedb.dev/engine/iterator"
    "treedb.dev/internal/tree"
    "treedb.dev/readonly"
)

func observe_public(it iterator.Iterator) (bool, []byte, bool, bool) {
    initial := it.Valid()
    key := it.KeyCopy(nil)
    it.Next()
    return initial, key, it.Valid(), it.Error() == nil
}

func die(detail string) { fmt.Fprintln(os.Stderr, detail); os.Exit(1) }
func main() {
    if len(os.Args) != 2 { die("expected exact frozen synthetic database") }
    db, err := readonly.Open(readonly.Options{Dir:os.Args[1], VerifyChecksums:true})
    if err != nil || db == nil { die("unproved actual original readonly owner") }
    defer db.Close()
    forward,err := db.Iterator([]byte("alpha/0001"),[]byte("alpha/0002"))
    f,ok := forward.(*tree.Iterator)
    if err != nil || !ok || f == nil { die(fmt.Sprintf("different selected forward concrete: %T",forward)) }
    defer f.Close()
    reverse,err := db.ReverseIterator([]byte("alpha/0001"),[]byte("alpha/0002"))
    r,ok := reverse.(*tree.Iterator)
    if err != nil || !ok || r == nil || f == r { die(fmt.Sprintf("different selected/distinct reverse concrete: %T",reverse)) }
    defer r.Close()
    print := func(label string, initial bool, key []byte, after, errorNil bool) {
        if !initial || key == nil || string(key) != "alpha/0001" || len(key) != 10 || cap(key) != 16 || after || !errorNil {
            die("different checked public caller bounds/copy/exhaustion "+label)
        }
        fmt.Fprintln(os.Stderr,label,initial,string(key),len(key),cap(key),after,errorNil)
    }
    fmt.Fprintln(os.Stderr,"distinct",f != r)
    a,k,b,e := observe_public(forward)
    print("forward",a,k,b,e)
    a,k,b,e = observe_public(reverse)
    print("reverse",a,k,b,e)
    // No observations after cleanup, no unsupported source error identity,
    // no escaped borrowed view or general public interface carrier claim.
}
