package main

import (
	"fmt"
	"os"
	"treedb.dev/internal/tree"
	"treedb.dev/readonly"
)

func die(detail string) {
	fmt.Fprintln(os.Stderr, detail)
	os.Exit(1)
}

func main() {
	if len(os.Args)!=2 { die("expected exact frozen database path") }
	db,err:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
	if err!=nil||db==nil { die("unproved original readonly Open: "+fmt.Sprint(err)) }
	defer db.Close()
	start,end:=[]byte("alpha/0000"),[]byte("alpha/0001")
	selected,err:=db.Iterator(start,end)
	if err!=nil { die("unproved original readonly Iterator: "+fmt.Sprint(err)) }
	it,ok:=selected.(*tree.Iterator)
	if !ok||it==nil { die(fmt.Sprintf("unproved original concrete Iterator class: %T",selected)) }
	defer it.Close()
	observe:=func(label string,want bool){
		got,clean:=it.Valid(),it.Error()==nil
		if got!=want||!clean { die(fmt.Sprintf("different original live cursor state: %s %t %t",label,got,clean)) }
		fmt.Fprintln(os.Stderr,label,got,clean)
	}
	observe("initial",true)
	it.Seek(end)
	observe("upper",false)
	it.Seek(start)
	observe("reseek",true)
}
