package compiler

import "fmt"

// Compatibility wrapper for the original canonical private root-cut
// source receipt. The shared ordinary renderer proof owns the exact
// complete dispatch prelude, blocks and actual sealed capability census.
func typedIRFocusedRootCutRenderedWholeDispatch(raw,sha string,e irRustEmitter,f *IRFunction)error{
    r:=e.focusedRootCutFragment
    if r==nil{return fmt.Errorf("different exact rendered private root dispatch")}
    expected:=len(r.cutCalls)+len(r.methodRefs)+len(r.panicSites)+len(r.errorNilSites)+len(r.errorReadSites)
    return typedIRFocusedRootCutRenderedOrdinaryDispatch(raw,sha,e,f,expected)
}
