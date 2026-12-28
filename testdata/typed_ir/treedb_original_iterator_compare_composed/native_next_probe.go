package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "treedb.dev/internal/tree"
 "treedb.dev/readonly"
)
func die(detail string) { fmt.Fprintln(os.Stderr, detail); os.Exit(1) }
func observe(it *tree.Iterator, index, step int, key string) {
 s:=it.RustyGopherObserveNext()
 valid:=step<5
 leafIndex:=index
 bound:=-1
 same:=step
 if step>=4{bound=82;same=4}
 if !valid{leafIndex=81}
 if it.Valid()!=valid || it.Error()!=nil || string(s.CurrentKey)!=key || string(s.LeafKey)!=key ||
  s.Root!=9 || s.StackLen!=2 || s.StackCap!=16 || s.StackIndex!=index || s.LeafIndex!=uint16(leafIndex) ||
  s.LeafCount!=160 || !s.LeafValid || !s.LeafKeyValid || !s.PackedPtr || s.FixedScratch ||
  s.Valid!=valid || s.PrefetchArmed != (step!=0) || s.Reverse || s.IncludeTombstones || s.EndNil || !s.ErrorNil ||
  !s.ValNil || s.ValOK || s.Mode!=0 || s.LeafEndBound != bound || s.LeafSamePageSteps!=same ||
  s.ValueOffset!=0 || s.ValueLength!=0 || s.ValueFileID!=0 { die("unsupported actual original bounded restart crossing snapshot") }
 // Only this immutable byte copy escapes the private source observer; no
 // original borrowing/ownership contract is asserted for the full cursor.
 fmt.Fprintf(os.Stderr,"index %d key=%x leafkey=%x root=%d stack=%d/%d/%d ref=%d/%d/%d/%d/%d/%d data=%d/%x\n",
  index,s.CurrentKey,s.LeafKey,s.Root,s.StackLen,s.StackCap,s.StackIndex,s.RefKind,s.RefPage,s.LogFileID,s.LogOffset,s.LogHint,s.LogSubIndex,len(s.Data),sha256.Sum256(s.Data))
 fmt.Fprintf(os.Stderr,"leaf %d/%d layout=%d/%d/%d/%d/%d keyrange=%d/%d scratch=%d/%d state=%t/%t/%t/%t/%t flags=%d/%d\n",
  s.LeafIndex,s.LeafCount,s.ValDirStart,s.FlagsStart,s.PrefixStart,s.HeaderEnd,s.KeysBlobBase,s.KeyStart,s.KeyEnd,s.ScratchLen,s.ScratchCap,
  s.LeafValid,s.LeafKeyValid,s.PackedPtr,s.KeyInScratch,s.FixedScratch,s.CurrentFlags,s.LeafFlags)
 fmt.Fprintf(os.Stderr,"iterator %t/%t/%t/%t/%t/%t ptr=%t val=%t/%t mode=%d bound=%d/%d valueptr=%d/%d/%d\n",
  s.Valid,s.PrefetchArmed,s.Reverse,s.IncludeTombstones,s.EndNil,s.ErrorNil,s.PtrOK,s.ValOK,s.ValNil,s.Mode,s.LeafEndBound,s.LeafSamePageSteps,s.ValueOffset,s.ValueLength,s.ValueFileID)
 if !valid{return} // No alias observer or public key after invalidation.
 alias,current,capacity,keyLength,leafCap,currentCap,backingCap:=it.RustyGopherObserveSetKeyAlias()
 if !alias||!current||!capacity||keyLength!=10||(index==80&&s.KeyInScratch)||(index==81&&!s.KeyInScratch){die("different actual live setKey alias/restart scope")}
 fmt.Fprintf(os.Stderr,"alias %t/%t/%t len=%d caps=%d/%d/%d\n",alias,current,capacity,keyLength,leafCap,currentCap,backingCap)
}
func main() {
 if len(os.Args)!=2 { die("expected exact frozen synthetic database") }
 db,err:=readonly.Open(readonly.Options{Dir:os.Args[1],VerifyChecksums:true})
 if err!=nil || db==nil { die("unproved actual original readonly owner") }
 defer db.Close()
 result,err:=db.Iterator([]byte("alpha/0078"),[]byte("alpha/0083"))
 it,ok:=result.(*tree.Iterator)
 if err!=nil || !ok || it==nil { die(fmt.Sprintf("different actual selected concrete: %T",result)) }
 defer it.Close()
 start:=it.RustyGopherObserveNext().StackIndex
 if start!=77 {die("different independently observed initial restart corridor")}
 saved:=make([][]byte,0,8)
 keys:=make([]string,0,8)
 var prior string
 for index:=start;index<=81;index++ {
  if !it.Valid(){die("premature actual original restart exhaustion")}
  key:=string(it.KeyCopy(nil))
  if key!=fmt.Sprintf("alpha/%04d",index+1)||(index>start&&key<=prior){die("different actual selected ordered key")}
  observe(it,index,index-start,key)
  saved=append(saved,it.KeyCopy(nil));keys=append(keys,key);prior=key
  it.Next()
 }
 // Generated/native invalidation occurs before advancing leaf state.
 observe(it,82,5,prior)
 fmt.Fprint(os.Stderr,"saved")
 for i,key:=range saved{if len(key)!=10||string(key)!=keys[i]{die("different saved owned key")};fmt.Fprintf(os.Stderr," %x",key)}
 fmt.Fprintln(os.Stderr)
}
