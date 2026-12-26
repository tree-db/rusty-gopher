package compiler

import(
 "go/types"
 "strings"
 "testing"
)

// Actual checked ordinary source variants, not fixture-name admission.
// The byte owner proof shares the original nil/closed guard and owner
// constructor boundary; it separately verifies the exact missing filter.
func TestTypedIRProjectedOwnerBytesSource(t *testing.T){
 files,_:=typedIRProjectedHasNeutralFixture(t)
 const lookup=`
func (v *View) Get(key []byte) ([]byte,error) {
    if len(key)==0 {return nil,Missing}
    return key,nil
}
`
 const owner=`
func (o *Owner) Get(key []byte) ([]byte,error) {
    if o==nil || o.closed.Load() {
        return nil,Closed
    }
    val,err := o.view.Get(key)
    if err!=nil {
        if errors.Is(err,lookup.Missing) {
            return nil,nil
        }
        return nil,err
    }
    return val,nil
}
`
 for _,tc:=range []struct{name,old,new string;deny bool}{
  {"actual_bytes_owner_filter","","",false},
  {"wrong_missing_identity","lookup.Missing","lookup.Other",true},
  {"direct_equality_not_canonical","errors.Is(err,lookup.Missing)","err==lookup.Missing",true},
  {"wrong_other_error_return","return nil,err","return nil,nil",true},
  {"wrong_success_return","return val,nil","return val,Closed",true},
  {"reordered_nil_guard","o==nil || o.closed.Load()","o.closed.Load() || o==nil",true},
 }{
  t.Run(tc.name,func(t *testing.T){
   mutated:=map[string]string{}
   for k,v:=range files{mutated[k]=v}
   body:=owner
   if tc.deny{if strings.Count(body,tc.old)!=1{t.Fatal("different exact neutral bytes mutation anchor")};body=strings.Replace(body,tc.old,tc.new,1)}
   mutated["gate/gate.go"]+=body;mutated["lookup/lookup.go"]+=lookup
   const mainAnchor=`    println("open",err==nil)`
   if strings.Count(mutated["cmd/probe/main.go"],mainAnchor)!=1{t.Fatal("different exact neutral bytes caller anchor")}
   mutated["cmd/probe/main.go"]=strings.Replace(mutated["cmd/probe/main.go"],mainAnchor,mainAnchor+"\n    gotBytes,getErr:=o.Get([]byte(\"live\"))\n    println(len(gotBytes),getErr==nil)",1)
   p:=typedIRProjectedHasNeutralLoad(t,mutated)
   x:=typedIRProjectedHasNeutralObjects(t,p)
   getObj:=func(named *types.Named,pkg *types.Package,name string)*types.Func{
    sel:=types.NewMethodSet(types.NewPointer(named)).Lookup(pkg,name);if sel==nil{t.Fatalf("missing actual checked method %s",name)}
    fn,ok:=sel.Obj().(*types.Func);if !ok{t.Fatal("actual method object")};return fn
   }
   parent,child:=getObj(x.owner,x.gate.Type,"Get"),getObj(x.view,x.lookup.Type,"Get")
   contract,e:=typedIROwnedLifecycleContractFor(p,x.owner,parent,"generated_method",nil);if e!=nil{t.Fatal(e)}
   retire,e:=typedIROwnedLifecycleContractFor(p,x.owner,x.close,"retire_idempotent",nil);if e!=nil{t.Fatal(e)}
   closed:=x.gate.Type.Scope().Lookup("Closed").(*types.Var)
   missing:=x.lookup.Type.Scope().Lookup("Missing").(*types.Var)
   canonical,e:=p.Compiler.ext.Import("errors");if e!=nil{t.Fatal(e)}
   is:=canonical.Scope().Lookup("Is").(*types.Func)
   got,e:=typedIRArchivedGuardedOwnerBytesProjectionSourceFor(p,contract,retire,"closed","closeMu",closed,x.open,x.field,x.view,child,missing,is,true)
   if tc.deny{if e==nil||got!=nil{t.Fatal("actual adverse checked bytes source must refuse")};return}
   if e!=nil||got==nil||got.BytesDelegation==nil||got.bytesShape==nil||got.bytesShape.spec.missing!=missing||got.bytesShape.spec.canonicalIs!=is||
    got.BytesDelegation.ExecutionAuthority||got.OwnershipAuthority||!got.SequentialOnly{t.Fatal("actual exact bytes owner source-only proof",e)}
   factories:=[]*types.Func{x.lookup.Type.Scope().Lookup("New").(*types.Func),x.lookup.Type.Scope().Lookup("NewLimited").(*types.Func)}
   nonNil,e:=typedIRNeutralProjectedOwnerNonNilSourceFor(p,got,factories)
   if e!=nil||nonNil==nil||nonNil.OwnershipAuthority{t.Fatal("same checked actual owner nonnil source boundary",e)}
   t.Run("actual-ordinary-bytes-owner-ir",func(t *testing.T){
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal("actual ordinary bytes owner graph",e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual ordinary bytes owner lowering",e)}
    for _,f:=range p.Functions{if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("actual ordinary common verifier",e)}}
    proof,e:=typedIRArchivedGuardedOwnerProjectionIRCore(p,p,b,got,nonNil,true,true)
    if e!=nil||proof==nil||proof.Bytes==nil||proof.Bytes.MissingRoot==0||proof.Bytes.CanonicalTarget==0||proof.Bytes.ResultSlot==0||proof.Bytes.ErrorSlot==0||proof.RendererAuthority||proof.Bytes.RendererAuthority{t.Fatal("actual ordinary bytes owner guard and canonical missing CFG",e)}
   })
  })
 }
}
