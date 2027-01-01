package compiler

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const typedIRImmediateSliceReadFixture = `package main
var current []byte
var trace int
func base() []byte { trace=trace*10+1; return current }
func index(old []byte) int { trace=trace*10+2; old[0]=9; current=[]byte{33}; return 0 }
func rhs() byte { trace=trace*10+3; current=[]byte{44}; return 55 }
func main(){
    a:=[]byte{7,8,9}
    current=a
    trace=0
    println(base()[index(a)],trace,current[0])
    current=a
    trace=0
    base()[index(a)]=rhs()
    println(a[0],current[0],trace)
    e:=&a[1]
    a[1]=66
    println(*e,a[1],e==&a[1])
    backing:=[4]byte{1,2,3,4}
    view:=backing[1:3]
    backing[1]=7
    println(view[0],len(view),cap(view))
    pointer:=(*[2]byte)(view)
    window:=pointer[:]
    view[1]=8
    println(window[1],view[1])
    var none []byte
    println(none==nil,len(none))
    n:=[]int{1,2}
    println(n[1])
}
`
const typedIRImmediateSliceReadExpected = `9 12 33
55 44 123
66 66 true
7 2 3
8 8
true 0
2
`

func TestTypedIRImmediateSliceReadSource(t *testing.T) {
	for _, row := range []struct {
		name, source string
		reads int
		legacy bool
	}{
		{"sample-order-alias-array", typedIRImmediateSliceReadFixture, 9, true},
		{"only-left-places", `package main
func main(){s:=[]byte{1,2};p:=&s[0];s[1]=4;println(*p,len(s))}
`, 0, true},
		{"ordinary-bounds-source-only", `package main
func sample(x []byte,i int)byte{return x[i]}
func main(){var x []byte;println(sample(x,1))}
`, 1, false},
		{"nominal-unchanged", `package main
type Named []byte
func at(s Named)byte{return s[0]}
func main(){println(at(Named{1}))}
`, 0, true},
	} {
		t.Run(row.name,func(t *testing.T){
			p := typedIRStringIndexTestProgram(t, row.source)
			q, _, err := typedIRErrorsJoinPrepareOrdinary(p)
			if err != nil || q == nil { t.Fatal("actual checked ordinary source",err) }
			// The new explicit SDK-source route can make a checked stock package
			// appear in the local package-ID census. A copied ownership marker
			// must veto this optimization, not be treated as ordinary authority.
			if row.reads != 0 {
				e := irRustEmitter{p:p,interfaces:q}
				if newTypedIRImmediateSliceReadPlan(e) == nil || p.pureSDKDiagnostic != nil {
					t.Fatal("missing genuine ordinary unselected read plan")
				}
				p.pureSDKDiagnostic = &typedIRPureSDKDiagnosticSource{}
				if newTypedIRImmediateSliceReadPlan(e) != nil {
					p.pureSDKDiagnostic = nil
					t.Fatal("explicit SDK source ownership not excluded")
				}
				p.pureSDKDiagnostic = nil
				if newTypedIRImmediateSliceReadPlan(e) == nil { t.Fatal("restored ordinary plan") }
			}
			if err = emitTypedIR(p,q); err != nil { t.Fatal("actual ordinary source emission",err) }
			body := string(p.Compiler.files["src/go/main.rs"])
			if body == "" || len(typedIRImmediateSliceReadRow.FindAllStringIndex(body,-1)) != row.reads {
				t.Fatalf("wrong actual immediate value read roster: want %d",row.reads)
			}
			if row.legacy && !strings.Contains(body, ".index_place(") {
				t.Fatal("actual address/store/nominal slice old place path disappeared")
			}
			wantRuntime := genericMemoryRuntime
			if row.reads != 0 {
				var ok bool
				wantRuntime,ok=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
				if !ok { t.Fatal("missing exact versioned ordinary read runtime") }
			}
			if string(p.Compiler.files["src/go_memory.rs"]) != wantRuntime {
				t.Fatal("wrong actual selected runtime for physical read roster")
			}
		})
	}
	if typedIRManualDigest([]byte(genericMemoryRuntime)) != typedIRImmediateSliceReadBaseSHA {
		t.Fatal("historical memory asset changed")
	}
	if _, ok := typedIRImmediateSliceReadRuntime(genericMemoryRuntime+"\n"); ok {
		t.Fatal("changed historical runtime accepted")
	}
}

// The genuine existing frozen-array owner is distinct from shared pointers.
// A real checked sibling ordinary slice read must not activate the serial
// variant in that concurrent command, even though its own value is local.
func TestTypedIRImmediateSliceReadSharedOwnerKeepsOldAsset(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t,false)
	const source = `package main
type N int
var values [3]N
func worker(out chan<- N){out<-values[1]}
func main(){
 s:=[]byte{1};println(s[0])
 for i:=0;i<len(values);i++{values[i]=N(13+i*9)}
 out:=make(chan N);go worker(out);println(<-out,values[2])
}
`
	p := frozenArrayCheckedPhysicalCommand(t,source)
	p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
	q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
	if err!=nil||q==nil {t.Fatal("actual ordinary frozen sibling source",err)}
	shared,err:=prepareTypedIRSharedPointers(p,q)
	if err!=nil||shared!=nil {t.Fatal("unexpected shared-pointer ownership",err)}
	frozen:=prepareTypedIRFrozenArrays(p,q,shared)
	if frozen==nil {t.Fatal("missing actual existing frozen-array owner")}
	if newTypedIRImmediateSliceReadPlan(irRustEmitter{p:p,interfaces:q,frozenArrays:frozen})!=nil {
		t.Fatal("actual frozen-array owner acquired serial slice-read variant")
	}
	if err=emitTypedIR(p,q);err!=nil {t.Fatal("actual old frozen-array emission",err)}
	body:=string(p.Compiler.files["src/go/program.rs"])
	if !strings.Contains(body,".index_place(")||len(typedIRImmediateSliceReadRow.FindAllStringIndex(body,-1))!=0||
		string(p.Compiler.files["src/go_memory.rs"])!=genericMemoryRuntime {
		t.Fatal("actual concurrent sibling slice read did not keep old memory asset")
	}
}

func TestTypedIRImmediateSliceReadNativeParity(t *testing.T) {
	typedIRNumericProductionParityExactSourceFirst(t, "example.invalid/immediate-slice-value-read",
		func(*testing.T) string { return typedIRImmediateSliceReadFixture }, "", typedIRImmediateSliceReadExpected)
}

// Direct actual derived runtime fault tests, independent of ordinary
// compiler source emission. Old panic path is the comparator. Do not run
// unsupported Go recovery domains or claim they gained admission.
func TestTypedIRImmediateSliceReadRuntimeUnit(t *testing.T) {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("exact ordinary SDK profile unavailable")
	}
	rustupRustc, err := exec.LookPath("rustc")
	if err != nil {
		if os.Getenv("CI") == "true" { t.Fatal("missing Rust compiler on qualification CI") }
		t.Skip("Rust compiler unavailable outside qualification CI")
	}
	work := t.TempDir()
	run := func(label,cwd string, env []string,limit time.Duration,bin string,args ...string) ([]byte,[]byte) {
		t.Helper()
		ctx,cancel:=context.WithTimeout(context.Background(),limit);defer cancel()
		cmd:=exec.CommandContext(ctx,bin,args...);cmd.Dir=cwd;cmd.Env=env
		var out,stderr bytes.Buffer;cmd.Stdout=&out;cmd.Stderr=&stderr
		if err:=cmd.Run();err!=nil||ctx.Err()!=nil { t.Fatalf("%s: %v\n%s\n%s",label,err,out.Bytes(),stderr.Bytes()) }
		return out.Bytes(),stderr.Bytes()
	}
	sysroot,_:=run("rust-sysroot",work,os.Environ(),15*time.Second,rustupRustc,"--print","sysroot")
	rustc,err:=filepath.EvalSymlinks(filepath.Join(strings.TrimSpace(string(sysroot)),"bin","rustc"))
	if err!=nil||!filepath.IsAbs(rustc){t.Fatal("missing actual rustc",err)}
	tools,home,empty:=filepath.Join(work,"tools"),filepath.Join(work,"home"),filepath.Join(work,"empty")
	for _,dir:=range []string{tools,home,empty}{if err=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}}
	for _,name:=range []string{"cc","gcc","ld","as","ar"}{
		bin,err:=exec.LookPath(name);if err!=nil{t.Fatal(err)}
		bin,err=filepath.EvalSymlinks(bin);if err!=nil||!filepath.IsAbs(bin){t.Fatal("missing physical link tool",name,err)}
		if err=os.Symlink(bin,filepath.Join(tools,name));err!=nil{t.Fatal(err)}
	}
	env:=[]string{"PATH="+tools,"HOME="+home,"LC_ALL=C"}
	version,_:=run("rust-version",work,env,15*time.Second,rustc,"-vV")
	if !bytes.Contains(version,[]byte("release: 1.93.1\n"))||!bytes.Contains(version,[]byte("host: x86_64-unknown-linux-gnu\n")){
		if os.Getenv("CI")=="true"{t.Fatal("different Rust compiler on qualification CI")}
		t.Skip("exact Rust compiler unavailable outside qualification CI")
	}
	derived,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
	if !ok {t.Fatal("missing exact derived runtime source")}
	source:=filepath.Join(work,"read.rs")
	for path,body:=range map[string]string{source:typedIRImmediateSliceReadRustUnit,filepath.Join(work,"go_memory.rs"):derived}{
		if err=os.WriteFile(path,[]byte(body),0600);err!=nil{t.Fatal(err)}
	}
	for _,opt:=range []string{"0","3"}{
		bin:=filepath.Join(work,"read-"+opt)
		_,_=run("actual derived runtime build",work,env,60*time.Second,rustc,"--edition=2021","--test","-C","panic=unwind","-C","opt-level="+opt,source,"-o",bin)
		out,stderr:=run("actual derived runtime unit",empty,[]string{"PATH=","HOME="+empty,"LC_ALL=C"},10*time.Second,bin,"--exact","immediate_slice_read_preserves_current_backing_and_invalid_path","--test-threads=1")
		if len(stderr)!=0||!bytes.Contains(out,[]byte("1 passed; 0 failed; 0 ignored")){t.Fatal("different actual derived runtime result",string(out),string(stderr))}
	}
}

const typedIRImmediateSliceReadRustUnit = `#[path = "go_memory.rs"]
mod go_memory;
use go_memory::{Array, Place, Slice};
use std::panic::{catch_unwind, AssertUnwindSafe};

// Compare the actual old invalid-place payload type and text, not a
// new Rust panic oracle or a claim about Go's rejected recover domains.
fn trap(f: impl FnOnce() -> u8) -> (bool, String) {
    let e = catch_unwind(AssertUnwindSafe(f)).expect_err("missing bounds fault");
    if let Some(s) = e.downcast_ref::<String>() { return (true, s.clone()); }
    if let Some(s) = e.downcast_ref::<&str>() { return (false, (*s).to_owned()); }
    panic!("unexpected bounds fault payload type");
}

#[test]
fn immediate_slice_read_preserves_current_backing_and_invalid_path() {
    std::panic::set_hook(Box::new(|_| {}));
    let b = Slice::literal(vec![1u8, 2, 3]);
    let v = b.view(Some(1), Some(3), None);
    assert_eq!(v.read_value(0), b.get(1));
    b.set(1, 7);
    assert_eq!(v.read_value(0), 7);
    let array = Place::new(Array([4u8, 5, 6]));
    let a = Slice::from_array(&array, Some(1), None, None);
    Array::index_place(&array, 1).store(8);
    assert_eq!(a.read_value(0), 8);
    let ptr = a.array_ptr::<2>();
    let window = Slice::from_array(&ptr.deref_place(), None, None, None);
    a.set(1, 9);
    assert_eq!(window.read_value(1), 9);
    let nil: Slice<u8> = Slice::default();
    let empty: Slice<u8> = Slice::make(0, 1);
    for (source, index) in [(&nil, 0), (&empty, 0), (&v, -1), (&v, 2), (&v, i64::MAX)] {
        assert_eq!(trap(|| source.read_value(index)), trap(|| source.get(index)));
    }
}
`
