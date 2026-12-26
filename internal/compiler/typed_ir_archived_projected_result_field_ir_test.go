package compiler

import "testing"

// Structural edge-dominance controls only. These do not stand in for
// the final actual checked source/q/p transaction or a provider.
func TestTypedIRArchivedProjectedResultNilEdge(t *testing.T){
    for _,name:=range []string{"actual-order","two-prior-return-guards","unguarded-bypass","wrong-branch","nonnil-not-returned","before-guard","unreachable-use","aliased-successors","repeated-guard","malformed-target"}{
        t.Run(name,func(t *testing.T){
            f:=&IRFunction{Blocks:[]IRBlock{{}}}
            start,guard,nonnil,nilNext,use:=f.NewBlock(),f.NewBlock(),f.NewBlock(),f.NewBlock(),f.NewBlock()
            f.Entry=start
            ret:=func(b IRBlockID){f.Terminate(b,IRTerminator{Kind:IRReturn})}
            jump:=func(b,to IRBlockID){f.Terminate(b,IRTerminator{Kind:IRJump,Targets:[]IRBlockID{to}})}
            branch:=func(b,yes,no IRBlockID){f.Terminate(b,IRTerminator{Kind:IRBranch,Targets:[]IRBlockID{yes,no}})}
            observe:=use
            switch name{
            case "actual-order":
                jump(start,guard);branch(guard,nonnil,nilNext);ret(nonnil);jump(nilNext,use);ret(use)
            case "two-prior-return-guards":
                prior:=f.NewBlock();branch(start,prior,guard);ret(prior);branch(guard,nonnil,nilNext);ret(nonnil);jump(nilNext,use);ret(use)
            case "unguarded-bypass":
                branch(start,guard,use);branch(guard,nonnil,nilNext);ret(nonnil);jump(nilNext,use);ret(use)
            case "wrong-branch":
                jump(start,guard);branch(guard,nilNext,nonnil);ret(nonnil);jump(nilNext,use);ret(use)
            case "nonnil-not-returned":
                jump(start,guard);branch(guard,nonnil,nilNext);jump(nonnil,use);jump(nilNext,use);ret(use)
            case "before-guard":
                jump(start,guard);branch(guard,nonnil,nilNext);ret(nonnil);jump(nilNext,use);ret(use);observe=guard
            case "unreachable-use":
                jump(start,guard);branch(guard,nonnil,nilNext);ret(nonnil);ret(nilNext);ret(use)
            case "aliased-successors":
                jump(start,guard);branch(guard,nilNext,nilNext);ret(nonnil);jump(nilNext,use);ret(use)
            case "repeated-guard":
                jump(start,guard);branch(guard,nonnil,nilNext);ret(nonnil);branch(nilNext,guard,use);ret(use)
            case "malformed-target":
                jump(start,guard);branch(guard,nonnil,nilNext);ret(nonnil);jump(nilNext,IRBlockID(len(f.Blocks)));ret(use)
            }
            want:=name=="actual-order"||name=="two-prior-return-guards"
            if got:=typedIRArchivedProjectedResultNilEdge(f,guard,nonnil,nilNext,observe);got!=want{t.Fatalf("actual projected nil-edge classification %v, expected %v",got,want)}
        })
    }
}
