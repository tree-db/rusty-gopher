package main

import (
    "fmt"
    "os"
    "treedb.dev/internal/node"
    "treedb.dev/internal/tree"
    "treedb.dev/readonly"
)
func die(detail string){fmt.Fprintln(os.Stderr,detail);os.Exit(1)}
func main(){
    if len(os.Args)!=2{die("expected exact frozen original database")}
    db,err:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
    if err!=nil||db==nil{die("different actual readonly owner")}
    defer db.Close()
    result,err:=db.Iterator([]byte("alpha/0043"),nil)
    it,ok:=result.(*tree.Iterator)
    if err!=nil||!ok||it==nil{die("different actual original iterator type")}
    defer it.Close()
    state:=it.RustyGopherObserveNext()
    if !it.Valid()||it.Error()!=nil||state.Root!=9||state.StackLen!=2||state.StackIndex!=42||
        state.LeafIndex!=42||state.LeafCount!=160||string(state.CurrentKey)!="alpha/0043"||string(state.LeafKey)!="alpha/0043"||len(state.Data)==0{
        die("different actual independently selected first leaf")
    }
    fmt.Fprintf(os.Stderr,"ref=%d/%d/%d/%d/%d/%d\n",
        state.RefKind,state.RefPage,state.LogFileID,state.LogOffset,state.LogHint,state.LogSubIndex)
    node.RustyGopherLowerSearchDiagnostic(state.Data,func(line string){if _,err:=os.Stderr.WriteString(line);err!=nil{die("cannot write exact native lower diagnostic")}})
}
