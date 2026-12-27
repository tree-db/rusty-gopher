package main

import (
    "fmt"
    "os"
    "treedb.dev/engine/iterator"
    "treedb.dev/internal/tree"
    "treedb.dev/readonly"
)

func observe_public(it iterator.Iterator) (bool, []byte, bool, []byte, bool, bool) {
    first := it.Valid()
    firstKey := it.KeyCopy(nil)
    it.Next()
    second := it.Valid()
    secondKey := it.KeyCopy(nil)
    it.Next()
    return first, firstKey, second, secondKey, it.Valid(), it.Error() == nil
}

func die(detail string) { fmt.Fprintln(os.Stderr, detail); os.Exit(1) }
func main() {
    if len(os.Args) != 2 { die("expected exact frozen synthetic database") }
    db, err := readonly.Open(readonly.Options{Dir:os.Args[1], VerifyChecksums:true})
    if err != nil || db == nil { die("unproved actual original readonly owner") }
    defer db.Close()
    forward,err := db.Iterator([]byte("alpha/0001"),[]byte("alpha/0003"))
    f,ok := forward.(*tree.Iterator)
    if err != nil || !ok || f == nil { die(fmt.Sprintf("different selected forward concrete: %T",forward)) }
    defer f.Close()
    reverse,err := db.ReverseIterator([]byte("alpha/0001"),[]byte("alpha/0003"))
    r,ok := reverse.(*tree.Iterator)
    if err != nil || !ok || r == nil || f == r { die(fmt.Sprintf("different selected/distinct reverse concrete: %T",reverse)) }
    defer r.Close()
    print := func(label, expectedFirst, expectedSecond string, first bool, firstKey []byte, second bool, secondKey []byte, after, errorNil bool) {
        if !first || !second || firstKey == nil || secondKey == nil || string(firstKey) != expectedFirst || string(secondKey) != expectedSecond ||
            len(firstKey) != 10 || len(secondKey) != 10 || cap(firstKey) != 16 || cap(secondKey) != 16 || after || !errorNil {
            die("different checked public caller direction/copy/exhaustion "+label)
        }
        // Both saved copies are observed after the second advance.
        if &firstKey[0] == &secondKey[0] {die("same saved public copy allocation")}
        firstKey[0]='!'
        independent:=firstKey[0]=='!' && string(secondKey)==expectedSecond
        firstKey[0]='a'
        if !independent || string(firstKey)!=expectedFirst || string(secondKey)!=expectedSecond {die("different saved-copy write independence")}
        fmt.Fprintln(os.Stderr,label,first,string(firstKey),len(firstKey),cap(firstKey),second,string(secondKey),len(secondKey),cap(secondKey),after,errorNil,independent)
    }
    fmt.Fprintln(os.Stderr,"distinct",f != r)
    a,k,b,l,c,e := observe_public(forward)
    print("forward","alpha/0001","alpha/0002",a,k,b,l,c,e)
    a,k,b,l,c,e = observe_public(reverse)
    print("reverse","alpha/0002","alpha/0001",a,k,b,l,c,e)
    // No observations after cleanup, no unsupported source error identity,
    // no escaped borrowed view or general public interface carrier claim.
}
