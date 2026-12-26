package compiler

import "testing"

// Structural controls for exact original place/symbol identity, not
// proof of a real archived initializer or runtime error identity.
func TestTypedIRArchivedSingletonOriginalPlaceIdentity(t *testing.T){
    f:=&IRFunction{Places:[]IRPlace{{}}}
    root:=IRSymbolID(7)
    other:=IRSymbolID(8)
    direct:=f.NewPlace(IRPlace{Kind:IRPlaceSymbol,Symbol:root})
    distinct:=f.NewPlace(IRPlace{Kind:IRPlaceSymbol,Symbol:other})
    derived:=f.NewPlace(IRPlace{Kind:IRPlaceField,Parent:direct,Field:[]int{0}})
    otherDerived:=f.NewPlace(IRPlace{Kind:IRPlaceField,Parent:distinct,Field:[]int{0}})
    for _,tc:=range []struct{p IRPlaceID;reaches,direct bool}{
        {direct,true,true},{distinct,false,false},{derived,true,false},{otherDerived,false,false},
    }{
        reached,valid:=typedIRArchivedSingletonPlaceReaches(f,tc.p,root)
        if !valid||reached!=tc.reaches||typedIRArchivedSingletonDirectSymbolPlace(f,tc.p,root)!=tc.direct{
            t.Fatal("actual direct versus derived or distinct original symbol place mismatch",tc.p)
        }
    }
    badParent:=f.NewPlace(IRPlace{Kind:IRPlaceField,Parent:IRPlaceID(len(f.Places)+2)})
    badSymbol:=f.NewPlace(IRPlace{Kind:IRPlaceField,Symbol:root,Parent:direct})
    badRoot:=f.NewPlace(IRPlace{Kind:IRPlaceSymbol,Symbol:root,Parent:direct})
    for _,p:=range []IRPlaceID{0,IRPlaceID(len(f.Places)),badParent,badSymbol,badRoot}{
        if _,valid:=typedIRArchivedSingletonPlaceReaches(f,p,root);valid||typedIRArchivedSingletonDirectSymbolPlace(f,p,root){
            t.Fatal("malformed original place accepted",p)
        }
    }
}
