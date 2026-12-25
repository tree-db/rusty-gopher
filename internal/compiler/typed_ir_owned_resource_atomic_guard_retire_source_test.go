package compiler

import (
 "go/types"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// Actual selected unrelated Go source, not an atomic or mutex runtime
// exercise. No native application is run, and cleanup stays unresolved.
func TestTypedIROwnedAtomicGuardRetireSource(t *testing.T){
 module:="module example.com/atomicroster\n\ngo 1.26\n"
 source:=`package owner
import ("errors";"sync";"sync/atomic")
var ErrClosed=errors.New("closed")
var ErrOther=errors.New("closed")
var hook func()
type State struct{}
func (s *State) Close() error {return nil}
type Owner struct {
 mu sync.Mutex
 otherMu sync.Mutex
 closed atomic.Bool
 otherClosed atomic.Bool
 state *State
}
func Open() (*Owner,error){return &Owner{},nil}
func (r *Owner) Read() (bool,error){
 if r == nil || r.closed.Load(){return false,ErrClosed}
 return true,nil
}
func (r *Owner) Close() error {
 if r == nil {return nil}
 r.mu.Lock()
 defer r.mu.Unlock()
 if r.closed.Swap(true){return nil}
 var errs []error
 if r.state != nil {if err:=r.state.Close();err!=nil{errs=append(errs,err)}}
 return errors.Join(errs...)
}
`
 main:=`package main
import "example.com/atomicroster/owner"
func main(){o,e:=owner.Open();if e==nil{_,_=o.Read();_=o.Close()}}
`
 check:=func(t *testing.T,body,wantGuard,wantRetire string,unknown bool){
  t.Helper();root:=t.TempDir()
  for path,body:=range map[string]string{"go.mod":module,"owner/owner.go":body,"cmd/probe/main.go":main}{
   dst:=filepath.Join(root,filepath.FromSlash(path))
   if err:=os.MkdirAll(filepath.Dir(dst),0700);err!=nil{t.Fatal(err)}
   if err:=os.WriteFile(dst,[]byte(body),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(root,"./cmd/probe","omit");if err!=nil{t.Fatalf("actual selected source typecheck: %v",err)}
  pkg:=p.Compiler.pkgs["example.com/atomicroster/owner"];if pkg==nil||pkg.Type==nil{t.Fatal("missing actual checker owner")}
  scope:=pkg.Type.Scope();owner:=scope.Lookup("Owner").Type().(*types.Named);rootErr:=scope.Lookup("ErrClosed").(*types.Var)
  contract:=func(name,mode string)*typedIROwnedLifecycleContract{
   sel:=types.NewMethodSet(types.NewPointer(owner)).Lookup(owner.Obj().Pkg(),name);if sel==nil{t.Fatal("missing actual checked method")}
   c,e:=typedIROwnedLifecycleContractFor(p,owner,sel.Obj().(*types.Func),mode,nil);if e!=nil{t.Fatal(e)};return c
  }
  read:=contract("Read","read_owned");close:=contract("Close","retire_idempotent")
  guard,e:=typedIROwnedLifecycleAtomicGuardFor(p,read,"closed",rootErr)
  if wantGuard!=""{
   if guard!=nil||e==nil||!strings.Contains(e.Error(),wantGuard){t.Fatalf("different checked atomic guard refusal: %v",e)}
  }else if guard==nil||e!=nil||guard.SourceError!="example.com/atomicroster/owner#ErrClosed"||
   guard.Closed.Nominal!="sync/atomic#Bool"||guard.Closed.Index!=2||guard.Load.Method!="sync/atomic#Bool.Load"||!guard.RequiresSequentialCaller||
   !typedIRManualCanonicalDigest(guard.ABISHA256){t.Fatalf("different actual checked atomic guard: %+v %v",guard,e)}
  retire,e:=typedIROwnedLifecycleAtomicRetirePrefixFor(p,close,"closed","mu")
  if wantRetire!=""{
   if retire!=nil||e==nil||!strings.Contains(e.Error(),wantRetire){t.Fatalf("different checked retirement refusal: %v",e)}
   return
  }
  if retire==nil||e!=nil||retire.Closed.Nominal!="sync/atomic#Bool"||retire.Closed.Index!=2||
   retire.Mutex.Nominal!="sync#Mutex"||retire.Mutex.Index!=0||retire.Lock.Method!="sync#Mutex.Lock"||
   retire.Unlock.Method!="sync#Mutex.Unlock"||retire.Swap.Method!="sync/atomic#Bool.Swap"||
   len(retire.Prefix)!=4||len(retire.Cleanup)==0||!retire.RequiresSequentialCaller||retire.CleanupAuthority||
   !typedIRManualCanonicalDigest(retire.ABISHA256){t.Fatalf("different actual checked retirement prefix: %+v %v",retire,e)}
  if guard!=nil&&guard.Closed.variable!=retire.Closed.variable{t.Fatal("guard/retirement field identity does not rejoin")}
  kinds:=map[string]bool{};hasOpaque:=false
  for _,effect:=range retire.Cleanup{
   if !effect.Unresolved||!typedIRManualCanonicalDigest(effect.SHA256){t.Fatal("cleanup was implicitly granted or lacks source custody")}
   kinds[effect.Kind]=true;if effect.Kind=="opaque_callable"{hasOpaque=true}
  }
  if !kinds["checked_method"]||!kinds["checked_builtin"]||!kinds["checked_function"]||hasOpaque!=unknown{t.Fatalf("different actual cleanup effect inventory: %v",kinds)}
 }
 t.Run("actual-atomic-guard-and-retirement-prefix",func(t *testing.T){check(t,source,"","",false)})
 for _,tc:=range []struct{name,old,new,guard,retire string}{
  {"wrong-short-circuit-order","r == nil || r.closed.Load()","r.closed.Load() || r == nil","left nil check",""},
  {"wrong-root-same-message","return false,ErrClosed","return false,ErrOther","different actual source error identity",""},
  {"wrong-atomic-field","r == nil || r.closed.Load()","r == nil || r.otherClosed.Load()","canonical private atomic/mutex field",""},
  {"guard-mutating-swap","r == nil || r.closed.Load()","r == nil || r.closed.Swap(false)","canonical stock lifecycle method",""},
  {"wrong-mutex-unlock","defer r.mu.Unlock()","defer r.otherMu.Unlock()","","canonical private atomic/mutex field"},
  {"not-deferred-unlock","defer r.mu.Unlock()","r.mu.Unlock()","","actual deferred mutex Unlock"},
  {"swap-false","r.closed.Swap(true)","r.closed.Swap(false)","","exact Swap(true) argument"},
  {"swap-constant-conversion","r.closed.Swap(true)","r.closed.Swap(bool(true))","","exact Swap(true) argument"},
  {"tail-touches-atomic","var errs []error","r.closed.Store(false)\n var errs []error","","cleanup touches selected atomic/mutex field"},
  {"tail-replaces-owner","var errs []error","*r = Owner{}\n var errs []error","","cleanup replaces entire resource receiver"},
  {"tail-range-rebind","var errs []error","for _, r = range []*Owner{r} {}\n var errs []error","","cleanup rebinds resource receiver"},
  {"tail-range-replace","var errs []error","for _, *r = range []Owner{*r} {}\n var errs []error","","cleanup replaces entire resource receiver"},
 }{t.Run(tc.name,func(t *testing.T){
  if strings.Count(source,tc.old)!=1{t.Fatal("different exact atomic source control anchor")}
  check(t,strings.Replace(source,tc.old,tc.new,1),tc.guard,tc.retire,false)
 })}
 t.Run("fake-same-shaped-atomic",func(t *testing.T){
  body:=strings.Replace(source,"type Owner struct {","type FakeBool struct{}\nfunc (f *FakeBool) Load() bool{return false}\nfunc (f *FakeBool) Swap(v bool) bool{return v}\ntype Owner struct {",1)
  body=strings.Replace(body,"closed atomic.Bool","closed FakeBool",1)
  check(t,body,"canonical private atomic/mutex field","canonical private atomic/mutex field",false)
 })
 t.Run("opaque-cleanup-only-inventory",func(t *testing.T){
  body:=strings.Replace(source,"var errs []error","hook()\n var errs []error",1)
  check(t,body,"","",true)
 })
}
