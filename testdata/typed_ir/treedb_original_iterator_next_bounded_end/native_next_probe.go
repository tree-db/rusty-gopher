package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "treedb.dev/internal/tree"
 "treedb.dev/readonly"
)
func die(detail string) { fmt.Fprintln(os.Stderr, detail); os.Exit(1) }
func observe(it *tree.Iterator, step int, key string) {
 s:=it.RustyGopherObserveNext()
 wantValid:=step<4
 leafIndex:=step
 bound:=-1
 if !wantValid { leafIndex=3;bound=4 }
 if it.Valid()!=wantValid || it.Error()!=nil || string(s.CurrentKey)!=key || string(s.LeafKey)!=key ||
  s.Root!=9 || s.StackLen!=2 || s.StackCap!=16 || s.StackIndex!=step || s.LeafIndex!=uint16(leafIndex) ||
  s.LeafCount!=160 || !s.LeafValid || !s.LeafKeyValid || !s.PackedPtr || s.FixedScratch ||
  s.Valid!=wantValid || s.PrefetchArmed!=(step!=0) || s.Reverse || s.IncludeTombstones || s.EndNil || !s.ErrorNil ||
  !s.ValNil || s.ValOK || s.Mode!=0 || s.LeafEndBound != bound || s.LeafSamePageSteps!=step ||
  s.ValueOffset!=0 || s.ValueLength!=0 || s.ValueFileID!=0 { die("unsupported actual original bounded exclusive-end Next snapshot") }
 // Only this immutable byte copy escapes the private source observer; no
 // original borrowing/ownership contract is asserted for the full cursor.
 fmt.Fprintf(os.Stderr,"step %d key=%x leafkey=%x root=%d stack=%d/%d/%d ref=%d/%d/%d/%d/%d/%d data=%d/%x\n",
  step,s.CurrentKey,s.LeafKey,s.Root,s.StackLen,s.StackCap,s.StackIndex,s.RefKind,s.RefPage,s.LogFileID,s.LogOffset,s.LogHint,s.LogSubIndex,len(s.Data),sha256.Sum256(s.Data))
 fmt.Fprintf(os.Stderr,"leaf %d/%d layout=%d/%d/%d/%d/%d keyrange=%d/%d scratch=%d/%d state=%t/%t/%t/%t/%t flags=%d/%d\n",
  s.LeafIndex,s.LeafCount,s.ValDirStart,s.FlagsStart,s.PrefixStart,s.HeaderEnd,s.KeysBlobBase,s.KeyStart,s.KeyEnd,s.ScratchLen,s.ScratchCap,
  s.LeafValid,s.LeafKeyValid,s.PackedPtr,s.KeyInScratch,s.FixedScratch,s.CurrentFlags,s.LeafFlags)
 fmt.Fprintf(os.Stderr,"iterator %t/%t/%t/%t/%t/%t ptr=%t val=%t/%t mode=%d bound=%d/%d valueptr=%d/%d/%d\n",
  s.Valid,s.PrefetchArmed,s.Reverse,s.IncludeTombstones,s.EndNil,s.ErrorNil,s.PtrOK,s.ValOK,s.ValNil,s.Mode,s.LeafEndBound,s.LeafSamePageSteps,s.ValueOffset,s.ValueLength,s.ValueFileID)
}
func main() {
 if len(os.Args)!=2 { die("expected exact frozen synthetic database") }
 db,err:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
 if err!=nil || db==nil { die("unproved actual original readonly owner") }
 defer db.Close()
 result,err:=db.Iterator([]byte("alpha/0000"),[]byte("alpha/0004"))
 it,ok:=result.(*tree.Iterator)
 if err!=nil || !ok || it==nil { die(fmt.Sprintf("different actual selected concrete: %T",result)) }
 defer it.Close()
 saved:=make([][]byte,4)
 for step:=0;step<4;step++ {
  key:=fmt.Sprintf("alpha/%04d",step)
  observe(it,step,key)
  saved[step]=it.KeyCopy(nil)
  it.Next()
 }
 // No public key or Next call after invalidation. Inspect only the
 // original private read-only observation and public Valid/Error.
 observe(it,4,"alpha/0003")
 for i,key:=range saved { if string(key)!=fmt.Sprintf("alpha/%04d",i) { die("saved owned key copy changed") } }
 fmt.Fprintf(os.Stderr,"saved %x/%x/%x/%x\n",saved[0],saved[1],saved[2],saved[3])
}
