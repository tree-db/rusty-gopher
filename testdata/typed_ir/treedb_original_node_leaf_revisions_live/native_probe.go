package main

import (
    "fmt"
    "os"
    "treedb.dev/internal/node"
    "treedb.dev/internal/tree"
    "treedb.dev/readonly"
)
func die(detail string){fmt.Fprintln(os.Stderr,detail);os.Exit(1)}
func exclusive(path string,raw []byte){
    f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0o600)
    if e!=nil{die("cannot create private fixture output")}
    n,e:=f.Write(raw);closeErr:=f.Close()
    if n!=len(raw)||e!=nil||closeErr!=nil{die("cannot retain exact private fixture bytes")}
}
func main(){
    if len(os.Args)==3&&os.Args[1]=="--targeted"{
        exclusive(os.Args[2],node.RustyGopherOriginalNodeLeafRevisionsTargetedWitness());return
    }
    if len(os.Args)!=4{die("expected frozen DB and two private fixture outputs")}
    db,e:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
    if e!=nil||db==nil{die("different actual readonly owner")}
    defer db.Close()
    result,e:=db.Iterator([]byte("alpha/0043"),nil)
    it,ok:=result.(*tree.Iterator)
    if e!=nil||!ok||it==nil{die("different actual original iterator type")}
    defer it.Close()
    state:=it.RustyGopherObserveNext()
    if !it.Valid()||it.Error()!=nil||state.Root!=9||state.StackLen!=2||state.StackIndex!=42||
        state.LeafIndex!=42||state.LeafCount!=160||string(state.CurrentKey)!="alpha/0043"||string(state.LeafKey)!="alpha/0043"||
        len(state.Data)!=4096||fmt.Sprintf("%d/%d/%d/%d/%d/%d",state.RefKind,state.RefPage,state.LogFileID,state.LogOffset,state.LogHint,state.LogSubIndex)!="1/0/2139095041/4/1073745410/0"{
        die("different exact authenticated selected first-leaf fixture")
    }
    exclusive(os.Args[2],state.Data)
    observations:=node.RustyGopherOriginalNodeLeafRevisionsWitness(state.Data)
    exclusive(os.Args[3],observations)
}
