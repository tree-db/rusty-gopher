package compiler

import(
 "go/token"
 "go/types"
 "testing"
)

// An actual checked signature TypeID intentionally ignores receiver
// identity. A method's retained source receiver metadata cannot be
// treated as an operand of a real receiverless call, and normalizing
// a signature does not erase resource parameters/results.
func TestTypedIRCombinedCanonicalSignatureReceiverMetadata(t *testing.T){
 pkg:=types.NewPackage("example.invalid/combined","combined")
 owner:=types.NewNamed(types.NewTypeName(token.NoPos,pkg,"Owner",nil),types.NewStruct(nil,nil),nil)
 child:=types.NewNamed(types.NewTypeName(token.NoPos,pkg,"Child",nil),types.NewStruct(nil,nil),nil)
 target:=types.NewNamed(types.NewTypeName(token.NoPos,pkg,"Target",nil),types.NewInterfaceType(nil,nil).Complete(),nil)
 recv:=types.NewVar(token.NoPos,pkg,"self",types.NewPointer(child))
 bools:=types.NewTuple(types.NewVar(token.NoPos,nil,"",types.Typ[types.Bool]))
 method:=types.NewSignatureType(recv,nil,nil,types.NewTuple(),bools,false)
 plain:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),bools,false)
 p:=&IRProgram{Types:make([]IRType,1)}
 first:=p.TypeID(method);second:=p.TypeID(plain)
 if first==0||first!=second{t.Fatal("expected real checked signature interning to ignore receiver identity")}
 retained,_:=p.Types[second].Go.(*types.Signature)
 if retained!=method||retained.Recv()!=recv||!typedIRStockBoundSignatureMatches(retained,plain){t.Fatal("missing actual retained receiver metadata on canonical callable shape")}
 candidate:=&typedIROwnedArchivedCombinedStartupCandidate{dynamic:&typedIROwnedV12EntryDynamicRoots{owner:owner,roster:&typedIROwnedV11InterfaceRoster{child:child,target:target}}}
 if !typedIROwnedArchivedCombinedResourceType(candidate,retained){t.Fatal("source receiver check must remain strict")}
 canonical:=typedIRSignatureWithoutReceiver(retained)
 if canonical==nil||canonical.Recv()!=nil||typedIROwnedArchivedCombinedResourceType(candidate,canonical){t.Fatal("canonical receiverless shape must be resource-disjoint")}
 for _,sig:=range []*types.Signature{
  types.NewSignatureType(nil,nil,nil,types.NewTuple(types.NewVar(token.NoPos,nil,"",types.NewPointer(owner))),bools,false),
  types.NewSignatureType(nil,nil,nil,types.NewTuple(),types.NewTuple(types.NewVar(token.NoPos,nil,"",types.NewPointer(child))),false),
 }{
  if !typedIROwnedArchivedCombinedResourceType(candidate,typedIRSignatureWithoutReceiver(sig)){t.Fatal("actual resource parameter or result cannot be erased")}
 }
}
