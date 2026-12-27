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
 if !it.Valid() || it.Error()!=nil || string(s.CurrentKey)!=key || string(s.LeafKey)!=key ||
  s.Root!=9 || s.StackLen!=2 || s.StackCap!=16 || s.StackIndex!=step || s.LeafIndex!=uint16(step) ||
  s.LeafCount!=160 || !s.LeafValid || !s.LeafKeyValid || !s.PackedPtr || s.FixedScratch ||
  !s.Valid || s.PrefetchArmed!=(step!=0) || s.Reverse || s.IncludeTombstones || !s.EndNil || !s.ErrorNil ||
  !s.ValNil || s.ValOK || s.Mode!=0 || s.LeafEndBound != -1 || s.LeafSamePageSteps!=0 ||
  s.ValueOffset!=0 || s.ValueLength!=0 || s.ValueFileID!=0 { die("unsupported actual original first-leaf Next snapshot") }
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
 result,err:=db.Iterator([]byte("alpha/0000"),nil)
 it,ok:=result.(*tree.Iterator)
 if err!=nil || !ok || it==nil { die(fmt.Sprintf("different actual selected concrete: %T",result)) }
 defer it.Close()
 saved:=it.KeyCopy(nil)
 observe(it,0,"alpha/0000")
 it.Next()
 saved1:=it.KeyCopy(nil)
 observe(it,1,"alpha/0001")
 it.Next()
 observe(it,2,"alpha/0002")
 if string(saved)!="alpha/0000" || string(saved1)!="alpha/0001" { die("saved owned key copies changed") }
 fmt.Fprintf(os.Stderr,"saved %x/%x\n",saved,saved1)
}
