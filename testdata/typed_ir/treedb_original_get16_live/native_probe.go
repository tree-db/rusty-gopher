package main

import (
    "fmt"
    "os"
    "treedb.dev/internal/tree"
)

func main() {
    raw:=[]byte{0xaa,0x12,0x34,0xff,0x80,0x01}
    cases:=[]struct{name string;b []byte;off int}{
        {"whole-first",raw,0},{"whole-middle",raw,1},{"whole-high",raw,3},{"whole-last-pair",raw,4},
        {"shifted-view",raw[1:5:6],1},{"zero-word",[]byte{0,0},0},{"max-word",[]byte{255,255},0},
        {"nil",nil,0},{"allocated-empty",[]byte{},0},{"short",[]byte{7},0},
        {"cap-tail",raw[:1],0},{"negative",raw,-1},{"last-only",raw,5},{"equal-length",raw,6},
        {"max-int",raw,int(^uint(0)>>1)},{"min-int",raw,-int(^uint(0)>>1)-1},
        {"after-panics",raw,1},
    }
    for _,c:=range cases {
        v,bad:=tree.RGObserveGet16(c.b,c.off)
        fmt.Fprintf(os.Stderr,"%s\t%d\t%t\t%d\t%d\t%t\t%04x\n",c.name,c.off,c.b==nil,len(c.b),cap(c.b),bad,v)
    }
}
