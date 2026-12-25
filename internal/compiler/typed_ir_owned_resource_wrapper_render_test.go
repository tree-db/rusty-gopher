package compiler

import (
	"go/types"
	"strings"
	"testing"
)

const ownedLifecycleWrapperSource=`package main
type closedError string
func(e closedError) Error()string{return string(e)}
var ErrClosed error=closedError("closed")
var ErrDisabled error=closedError("disabled")
type Options struct{ Seed byte; Enabled bool }
type Roster struct{ closed bool }
type Cursor interface{ View()([]byte,error); Copy([]byte)([]byte,error); Next()error; Seek(int)error; Close()error }
type cursor struct{ parent *Roster; closed bool; index int }
func Open(o Options)(*Roster,error){if !o.Enabled{return nil,ErrDisabled};return &Roster{},nil}
func(r *Roster) Close()error{if r==nil||r.closed{return nil};r.closed=true;return nil}
func(r *Roster) Read(index int)([]byte,error){if r==nil||r.closed{return nil,ErrClosed};return []byte{9},nil}
func(r *Roster) Has(index int)(bool,error){if r==nil||r.closed{return false,ErrClosed};return true,nil}
func(r *Roster) Walk()(Cursor,error){if r==nil||r.closed{return nil,ErrClosed};return &cursor{parent:r},nil}
func(c *cursor) View()([]byte,error){if c==nil||c.closed||c.parent==nil||c.parent.closed{return nil,ErrClosed};return []byte{7},nil}
func(c *cursor) Copy(dst []byte)([]byte,error){v,err:=c.View();if err!=nil{return nil,err};return append(dst[:0],v...),nil}
func(c *cursor) Next()error{if c==nil||c.closed||c.parent==nil||c.parent.closed{return ErrClosed};c.index++;return nil}
func(c *cursor) Seek(index int)error{if c==nil||c.closed||c.parent==nil||c.parent.closed{return ErrClosed};c.index=index;return nil}
func(c *cursor) Close()error{if c==nil||c.closed{return nil};c.closed=true;return nil}
func main(){}
`

func ownedLifecycleWrapperCandidateInput(t *testing.T,source string)(*IRProgram,typedIROwnedLifecycleWrapperInput,*typedIROwnedLifecycleContract){
	t.Helper()
	p:=diagnosticCheckedCommand(t,source)
	scope:=p.SourcePackage(1).Type.Scope()
	owner:=scope.Lookup("Roster").Type().(*types.Named)
	child:=scope.Lookup("cursor").Type().(*types.Named)
	opts:=scope.Lookup("Options").Type().(*types.Named)
	input:=typedIROwnedLifecycleWrapperInput{Owner:owner,Child:child,HandModule:"crate::hand_operations",
		OwnerState:"crate::hand_operations::Roster",ChildState:"crate::hand_operations::Cursor",
		RecordCarriers:map[*types.Named]string{opts:"crate::hand_operations::Options"}}
	var readonly *typedIROwnedLifecycleContract
	for _,r:=range []struct{owner *types.Named; name,mode,role,hand string;derived *types.Named}{
		{owner,"Open","construct_owned","open","open",nil},
		{owner,"Read","read_owned","read","read",nil},
		{owner,"Has","read_owned","has","has",nil},
		{owner,"Walk","derive_owned_interface","cursor","derive",child},
		{owner,"Close","retire_idempotent","close","close",nil},
		{child,"View","read_view","","",nil},
		{child,"Copy","generated_method","","",nil},
		{child,"Next","write_error","next","next",nil},
		{child,"Seek","write_error","seek","seek",nil},
		{child,"Close","retire_idempotent","close_cursor","close_cursor",nil},
	}{
		var fn *types.Func
		if r.mode=="construct_owned"{fn=scope.Lookup(r.name).(*types.Func)}else{
			sel:=types.NewMethodSet(types.NewPointer(r.owner)).Lookup(r.owner.Obj().Pkg(),r.name)
			if sel==nil{t.Fatal("missing checked fixture method")};fn=sel.Obj().(*types.Func)
		}
		c,err:=typedIROwnedLifecycleContractFor(p,r.owner,fn,r.mode,r.derived)
		if err!=nil{t.Fatal(err)}
		input.Contracts=append(input.Contracts,c)
		if r.role!=""{input.Wrappers=append(input.Wrappers,typedIROwnedLifecycleWrapperSpec{c,r.role,r.hand})}
		if r.mode=="read_view"{readonly=c}
	}
	return p,input,readonly
}

func TestTypedIROwnedLifecycleGeneratedWrapperCandidate(t *testing.T){
	p,input,readonly:=ownedLifecycleWrapperCandidateInput(t,ownedLifecycleWrapperSource)
	first,err:=typedIROwnedLifecycleRenderCandidate(p,input)
	if err!=nil{t.Fatal(err)}
	second,err:=typedIROwnedLifecycleRenderCandidate(p,input)
	if err!=nil||string(first.Rust)!=string(second.Rust)||len(first.DeclarationIDs)!=8||len(first.Roots)!=2||
		first.Roots[0]!="arbitrary/diagnostics#ErrClosed"||first.Roots[1]!="arbitrary/diagnostics#ErrDisabled"{
		t.Fatalf("different deterministic checked wrapper candidate: %+v %v",first,err)
	}
	for _,want:=range []string{
		"pub(crate) fn open(a0: crate::hand_operations::Options) -> Outcome<Owner,RootRole>",
		"checked_resource_read(receiver, ReceiverErrorPolicy { nil: Some(RootRole::ErrClosed), retired: Some(RootRole::ErrClosed) }",
		"construct_derived_resource(receiver,",
		"checked_derived_write(receiver,",
		"checked_idempotent_retire(receiver, RetirePolicy { nil: RetireAction::Success, retired: RetireAction::Success }",
		"checked_derived_retire(receiver,",
		"materialize_owned_bytes(value)",
		"Outcome::SourceError(role @ RootRole::ErrDisabled)",
		"// go.method/v1:arbitrary/diagnostics#cursor.Next",
	}{
		if !strings.Contains(string(first.Rust),want){t.Fatalf("missing checked Rust bridge %q",want)}
	}
	for _,forbidden:=range []string{"pub(crate) fn view(","pub(crate) fn copy(","crate::hand_operations::copy("}{
		if strings.Contains(string(first.Rust),forbidden){t.Fatalf("unproved borrowing/generated method acquired hand wrapper %q",forbidden)}
	}
	input.Wrappers=append(input.Wrappers,typedIROwnedLifecycleWrapperSpec{readonly,"view","view"})
	if _,err:=typedIROwnedLifecycleRenderCandidate(p,input);err==nil{t.Fatal("borrowed view without actual consumer proof accepted")}
}

func TestTypedIROwnedLifecycleStableBridgeFields(t *testing.T){
 // The actual checked source remains valid Go in every row. The
 // existing initial guard is left intact, so these are precisely
 // post-guard lifecycle mutations that the old fence skipped.
 for _,row:=range []struct{before,after string}{
  {"c.index=index;return nil","c.parent=&Roster{};c.index=index;return nil"},
  {"c.index=index;return nil","c.parent=nil;c.index=index;return nil"},
  {"c.index=index;return nil","c.closed=true;c.index=index;return nil"},
  {"c.index=index;return nil","for c.closed=range map[bool]bool{true:true}{};c.index=index;return nil"},
  {"c.index=index;return nil","c.parent.closed=true;c.index=index;return nil"},
  {"c.index=index;return nil","alias:=c.parent;alias.closed=true;c.index=index;return nil"},
  {"c.index=index;return nil","alias:=c;alias.parent=&Roster{};c.index=index;return nil"},
  {"c.index=index;return nil","slot:=&c.parent;*slot=&Roster{};c.index=index;return nil"},
  {"c.index=index;return nil","*c=cursor{parent:&Roster{}};c.index=index;return nil"},
  {"c.index=index;return nil","fn:=c.parent.Read;_,_=fn(index);c.index=index;return nil"},
  {"return []byte{9},nil","r.closed=true;return []byte{9},nil"},
  {"return &Roster{},nil","return &Roster{closed:true},nil"},
  {"return &cursor{parent:r},nil","return &cursor{parent:r,closed:true},nil"},
 }{
  src:=strings.Replace(ownedLifecycleWrapperSource,row.before,row.after,1)
  if src==ownedLifecycleWrapperSource{t.Fatal("missing actual adverse fixture anchor")}
  p,input,_:=ownedLifecycleWrapperCandidateInput(t,src)
  if _,err:=typedIROwnedLifecycleRenderCandidate(p,input);err==nil||!strings.Contains(err.Error(),"stable bridge-owned resource lifecycle fields"){
   t.Fatalf("accepted or misclassified altered original lifecycle state %q: %v",row.after,err)
  }
 }
 // Unrelated data writes and direct reads through the actual checked
 // captured parent remain admissible; no blanket field-write ban.
 src:=strings.Replace(ownedLifecycleWrapperSource,"c.index=index;return nil","c.index=index+1;return nil",1)
 src=strings.Replace(src,"return []byte{7},nil","return c.parent.Read(c.index)",1)
 p,input,_:=ownedLifecycleWrapperCandidateInput(t,src)
 if _,err:=typedIROwnedLifecycleRenderCandidate(p,input);err!=nil{t.Fatalf("unrelated data or direct parent read rejected: %v",err)}
}
func TestTypedIROwnedLifecycleWrapperRuntimeHelperCollision(t *testing.T){
 p,input,_:=ownedLifecycleWrapperCandidateInput(t,ownedLifecycleWrapperSource)
 first,err:=typedIROwnedLifecycleRenderCandidate(p,input)
 if err!=nil{t.Fatal(err)}
 for _,role:=range []string{"new_local_resource","checked_resource_read","checked_resource_write","checked_idempotent_retire",
  "construct_derived_resource","checked_derived_read","checked_derived_write","checked_derived_retire","materialize_owned_bytes"}{
  bad:=input;bad.Wrappers=append([]typedIROwnedLifecycleWrapperSpec(nil),input.Wrappers...);bad.Wrappers[0].Role=role
  if _,err:=typedIROwnedLifecycleRenderCandidate(p,bad);err==nil{t.Fatalf("accepted runtime helper role collision %s",role)}
 }
 good:=input;good.Wrappers=append([]typedIROwnedLifecycleWrapperSpec(nil),input.Wrappers...);good.Wrappers[0].Hand="new_local_resource"
 if _,err:=typedIROwnedLifecycleRenderCandidate(p,good);err!=nil{t.Fatalf("qualified separate hand function should not collide: %v",err)}
 again,err:=typedIROwnedLifecycleRenderCandidate(p,input)
 if err!=nil||string(again.Rust)!=string(first.Rust){t.Fatal("valid wrapper role bytes changed")}
}

func TestTypedIROwnedLifecycleActualFreshByteCapacity(t *testing.T){
	for _,row:=range []struct{replacement string;want bool}{
		{"return []byte{9},nil",true},
		{"return nil,nil",true},
		{"v:=[]byte{9};out:=make([]byte,len(v));copy(out,v);return out,nil",true},
		{"v:=[]byte{9};out:=make([]byte,len(v),8);copy(out,v);return out,nil",false},
		{"return append([]byte(nil),9),nil",false},
		{"v:=[]byte{9};out:=make([]byte,len(v));copy(out,v);alias:=out;return alias,nil",false},
	}{
		src:=strings.Replace(ownedLifecycleWrapperSource,"return []byte{9},nil",row.replacement,1)
		p:=diagnosticCheckedCommand(t,src)
		scope:=p.SourcePackage(1).Type.Scope()
		owner:=scope.Lookup("Roster").Type().(*types.Named)
		fn:=types.NewMethodSet(types.NewPointer(owner)).Lookup(owner.Obj().Pkg(),"Read").Obj().(*types.Func)
		c,err:=typedIROwnedLifecycleContractFor(p,owner,fn,"read_owned",nil)
		if err!=nil{t.Fatal(err)}
		if err=typedIROwnedLifecycleFreshByteReturns(p,c);(err==nil)!=row.want{
			t.Fatalf("different fresh backing/capacity %q: %v",row.replacement,err)
		}
	}
	if typedIROwnedLifecycleRustIdent("match")||typedIROwnedLifecycleRustIdent("Self")||
		typedIROwnedLifecycleRustPath("crate::mod::Type")||!typedIROwnedLifecycleRustPath("crate::hand_operations::Options"){
		t.Fatal("Rust reserved path spelling must fail before candidate output")
	}
}
