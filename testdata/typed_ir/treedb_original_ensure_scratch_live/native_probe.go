package main

import (
    "fmt"
    "os"
    "treedb.dev/internal/tree"
)
func main(){for _,row:=range tree.RGObserveEnsureScratch(){fmt.Fprintln(os.Stderr,row)}}
