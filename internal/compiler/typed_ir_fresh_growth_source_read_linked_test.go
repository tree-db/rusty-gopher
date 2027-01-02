package compiler

import (
	"bytes"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// Distinct actual Go source contacts: an addressable array, a projected
// pointer-to-array window over a nonzero Vec offset, and an ordinary Vec
// offset. Each grows through the exact SAME int append owner and the
// spare path through the same second helper. Addressed observations keep
// this fixture on the raw memory predecessor, not an independently
// qualified immediate value-load asset.
const typedIRFreshGrowthSourceReadBackingSource = `package main
// All inspected entries are addressed and read through a separate
// pointer consumer. The test must select the RAW predecessor, rather
// than an independently qualified immediate slice value-read asset.
func peek(p *int) int { return *p }
func put(p *int, v int) { *p=v }
func two(a []int, x,y int) []int { return append(a,x,y) }
func touch(p *int, by,result int, trace *int) int { *trace=*trace*10+result; *p=*p+by; return result }
func grow(a, alias []int, trace *int) []int {
    return append(a,touch(&alias[0],10,1,trace),touch(&alias[1],20,2,trace))
}
func keep(a []int) []int { return append(a) }
func main(){
    arr:=[6]int{11,20,30,40,51,61}
    old:=arr[1:3:3]
    alias:=arr[1:4:6]
    trace:=0
    grown:=grow(old,alias,&trace)
    println("array-grow",trace,len(grown),cap(grown),peek(&grown[0]),peek(&grown[1]),peek(&grown[2]),peek(&grown[3]),peek(&arr[0]),peek(&arr[3]),peek(&arr[5]))
    put(&alias[0],71); put(&grown[1],81)
    println("array-alias",peek(&old[0]),peek(&grown[0]),peek(&alias[1]),peek(&grown[1]),&old[0]==&grown[0])
    spare:=arr[2:3:6]
    same:=two(spare,91,92)
    put(&arr[4],93)
    all:=same[:cap(same)]
    println("array-spare",len(same),cap(same),peek(&same[0]),peek(&same[1]),peek(&same[2]),peek(&all[3]),&spare[0]==&same[0])
    v:=[]int{100,110,120,130,140,150}
    source:=v[1:5]
    ptr:=(*[3]int)(source[1:4])
    projected:=ptr[:]
    trace=0
    pg:=grow(projected[:2:2],projected,&trace)
    println("projected-grow",trace,len(pg),cap(pg),peek(&pg[0]),peek(&pg[1]),peek(&pg[2]),peek(&pg[3]),peek(&v[0]),peek(&v[1]),peek(&v[4]),peek(&v[5]))
    put(&v[2],131); put(&pg[1],151)
    println("projected-alias",peek(&projected[0]),peek(&pg[0]),peek(&projected[1]),peek(&pg[1]),&projected[0]==&pg[0])
    pp:=two(projected[:1],5,6)
    println("projected-spare",len(pp),cap(pp),peek(&pp[0]),peek(&v[3]),peek(&v[4]),peek(&v[5]),&pp[0]==&projected[0])
    vb:=[]int{210,220,230,240,250}
    off:=vb[2:4:4]
    wide:=vb[2:4:5]
    trace=0
    vg:=grow(off,wide,&trace)
    println("vec-offset",trace,len(vg),cap(vg),peek(&vg[0]),peek(&vg[1]),peek(&vg[2]),peek(&vg[3]),peek(&vb[0]),peek(&vb[1]),peek(&vb[4]))
    put(&wide[0],241); put(&vg[0],900)
    vs:=two(wide[:1],7,8)
    println("vec-alias-spare",len(vs),cap(vs),peek(&off[0]),peek(&vg[0]),peek(&vb[3]),peek(&vb[4]),&off[0]==&vs[0],&off[0]==&vg[0])
    three:=[]int{1,2,3}
    five:=two(three,4,5)
    tail:=five[:cap(five)]
    println("tail-zero",len(five),cap(five),peek(&tail[5]),peek(&three[2]))
    var absent []int
    empty:=[]int{}
    z:=vb[1:1:1]
    ng,eg,zg:=two(absent,3,4),two(empty,5,6),two(z,7,8)
    println("nil-empty",keep(absent)==nil,keep(empty)==nil,keep(z)==nil,ng==nil,eg==nil,zg==nil,len(ng),cap(ng),len(eg),cap(eg),len(zg),cap(zg),peek(&ng[1]),peek(&eg[1]),peek(&zg[1]))
}
`
const typedIRFreshGrowthSourceReadBackingTape = `array-grow 12 4 4 30 50 1 2 11 40 61
array-alias 71 30 50 81 false
array-spare 3 4 50 91 93 61 true
projected-grow 12 4 4 130 150 1 2 100 110 140 150
projected-alias 131 130 150 151 false
projected-spare 3 3 131 5 6 150 true
vec-offset 12 4 4 240 260 1 2 210 220 250
vec-alias-spare 3 3 241 900 7 8 true false
tail-zero 5 6 0 3
nil-empty true false false false false false 2 2 2 2 2 2 4 6 8
`

func TestTypedIRFreshGrowthSourceReadBackingNativeParity(t *testing.T) {
	typedIRNumericProductionParityExactHeapSourceFirst(t, "example.invalid/fresh-growth-source-read-backing", func(*testing.T) string {
		return typedIRFreshGrowthSourceReadBackingSource
	}, "", typedIRFreshGrowthSourceReadBackingTape)
}

func TestTypedIRFreshGrowthSourceReadBackingPhysical(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := typedIRFreshGrowthTestProgram(t, typedIRFreshGrowthSourceReadBackingSource, true)
	e := irRustEmitter{p: p, interfaces: q}
	want := map[string]int{"two": 1, "grow": 1}
	if !typedIRFreshGrowthOrdinaryProfile(e) || !reflect.DeepEqual(typedIRFreshGrowthTestRows(t, e), want) {
		t.Fatal("different actual canonical int append selection")
	}

	// Require actual original array geometry: not merely a constructed
	// Slice with an assumed backing. The real lowerer must preserve the
	// original array place, pointer conversion and re-sliced pointer,
	// plus the independent nonzero Vec descriptor.
	main := readableStraightActualFunction(t, p, "main")
	counts := map[string]int{}
	exact := map[string]IROp{"arr[1:3:3]": IRSliceView, "(*[3]int)(source[1:4])": IRConvert, "ptr[:]": IRSliceView, "vb[2:4:4]": IRSliceView}
	for _, b := range main.Blocks[1:] {
		for j, i := range b.Instrs {
			span := i.Span
			if span.File == 0 || int(span.File) >= len(p.Files) || span.Start < 0 || span.End < span.Start || span.End > len(p.Files[span.File].Source) {
				continue
			}
			raw := string(p.Files[span.File].Source[span.Start:span.End])
			op, ok := exact[raw]
			if !ok || i.Op != op {
				continue
			}
			counts[raw]++
			local := e
			local.fn, local.block, local.instructionIndex = main, b.ID, j
			emitted, err := local.instruction(i)
			if err != nil {
				t.Fatal("different ordinary backing contact", raw, err)
			}
			switch raw {
			case "arr[1:3:3]":
				if len(i.Places) != 1 || !strings.Contains(emitted, "Slice::from_array(&(") {
					t.Fatal("missing actual addressable array slice", raw)
				}
			case "(*[3]int)(source[1:4])":
				if len(i.Inputs) != 1 || !strings.Contains(emitted, ".array_ptr::<3>()") {
					t.Fatal("missing actual live array-pointer conversion", raw)
				}
			case "ptr[:]":
				if len(i.Places) != 0 || !strings.Contains(emitted, "Slice::from_array(&(") || !strings.Contains(emitted, ".deref_place()") {
					t.Fatal("missing actual projected array backing", raw)
				}
			case "vb[2:4:4]":
				if len(i.Places) != 0 || i.BoundMask != 7 || !strings.Contains(emitted, ".view(") {
					t.Fatal("missing actual offset Vec view", raw)
				}
			}
		}
	}
	if len(counts) != len(exact) {
		t.Fatal("incomplete backing geometry", counts)
	}
	for raw := range exact {
		if counts[raw] != 1 {
			t.Fatal("ambiguous backing geometry", raw, counts[raw])
		}
	}

	grow := readableStraightActualFunction(t, p, "grow")
	appendRows := 0
	for _, b := range grow.Blocks[1:] {
		for j, i := range b.Instrs {
			if i.Op != IRAppend {
				continue
			}
			appendRows++
			if len(i.Inputs) != 3 {
				t.Fatal("different append samples")
			}
			base, bok := typedIRNoGrowthProducer(grow, i.Inputs[0])
			left, lok := typedIRNoGrowthProducer(grow, i.Inputs[1])
			right, rok := typedIRNoGrowthProducer(grow, i.Inputs[2])
			if !bok || !lok || !rok || base.op.Op != IRLoad || left.op.Op != IRCall || right.op.Op != IRCall ||
				base.block != b.ID || left.block != b.ID || right.block != b.ID ||
				base.index >= left.index || left.index >= right.index || right.index >= j ||
				left.op.Symbol == 0 || left.op.Symbol != right.op.Symbol || left.op.Instance != right.op.Instance {
				t.Fatal("different actual RHS/before backing-read chronology")
			}
		}
	}
	if appendRows != 1 {
		t.Fatal("different actual effectful append roster")
	}
	before := map[*IRFunction]IRFunction{}
	for _, f := range p.Functions {
		before[f] = typedIRInterfaceInventoryCloneBody(f)
	}
	// No authority to add source maps to this explicit heap profile.
	if m, err := newTypedIRRustSourceMapCapture(p, q.familyBindings); err == nil || m != nil {
		t.Fatal("explicit heap profile acquired source map")
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("different actual explicit heap source emission", err)
	}
	if len(before) != len(p.Functions) || verifyTypedIR(p) != nil || p.checkSourceSnapshot() != nil {
		t.Fatal("changed actual IR/source custody")
	}
	for _, f := range p.Functions {
		if old, ok := before[f]; !ok || !reflect.DeepEqual(old, typedIRInterfaceInventoryCloneBody(f)) {
			t.Fatal("changed actual physical frame")
		}
	}
	out := p.Compiler.files
	total := 0
	for path, body := range out {
		if path == "src/go_memory.rs" || !strings.HasSuffix(path, ".rs") {
			continue
		}
		contacts, err := typedIRFreshGrowthContacts(string(body))
		if err != nil {
			t.Fatal("different exact generated growth census", path, err)
		}
		total += len(contacts)
	}
	if total != 2 || out[typedIRRustSourceMapPath] != nil {
		t.Fatal("different actual append/source-map roster", total)
	}
	for name, n := range want {
		body := readableStraightFunctionText(t, p, readableStraightActualFunction(t, p, name))
		if strings.Count(body, typedIRFreshGrowthNewToken) != n || strings.Contains(body, typedIRFreshGrowthOldToken) {
			t.Fatal("wrong actual append owner", name)
		}
	}
	body := readableStraightFunctionText(t, p, main)
	if strings.Contains(body, typedIRFreshGrowthNewToken) || strings.Count(body, ".array_ptr::<3>()") != 1 || strings.Count(body, "Slice::from_array(&(") < 4 {
		t.Fatal("changed independent backing creation or acquired unrelated append")
	}
	actual := string(out["src/go_memory.rs"])
	derived, ok := typedIRFreshGrowthRuntime(genericMemoryRuntime)
	if !ok || actual != derived || len(actual) != 32177 || typedIRManualDigest([]byte(actual)) != typedIRFreshGrowthRawRuntimeSHA ||
		strings.Count(actual, "fn growth_source_value(&self, index: usize) -> T where T: Clone") != 3 ||
		strings.Count(actual, "let mut value = Some(self.growth_source_value(i));") != 1 ||
		strings.Count(actual, typedIRFreshGrowthOldMethod) != 1 || strings.Contains(actual, "fn read_element(&self, index: usize") {
		t.Fatal("not the exact raw independently qualified source-read runtime")
	}
	// Require the real default ArrayBacking path, not a newly granted
	// projection: only VecBacking supplies the direct override.
	const oldDefault = "fn growth_source_value(&self, index: usize) -> T where T: Clone {\n        self.element(index).load()\n    }"
	if strings.Count(actual, oldDefault) != 1 {
		t.Fatal("changed fallback source projection")
	}
	const arrBegin = "impl<T: 'static, const N: usize> SliceBacking<T> for ArrayBacking<T, N> {"
	a := strings.Index(actual, arrBegin)
	if a < 0 {
		t.Fatal("missing actual original ArrayBacking")
	}
	end := strings.Index(actual[a:], "\n/// Nil or a separately copied slice descriptor")
	if end < 0 || strings.Contains(actual[a:a+end], "growth_source_value") || !strings.Contains(actual[a:a+end], "Array::element(&self.slot, index)") {
		t.Fatal("array/projected backing acquired a direct override")
	}
}

// Separate native Go/Rust runtime guard, not a newly admitted explicit
// heap Go recover feature. Actual Go executes the intentionally
// faulting RHS first; only after that oracle may direct Rust compare the
// exact old generic method and new selected raw memory method in D/R.
const typedIRFreshGrowthSourceReadFaultGo = `package main
import "fmt"
func mark(alias []int,i,delta,digit int,trace *int) int {
    *trace=*trace*10+digit
    alias[i]+=delta
    return digit
}
func last(alias,bad []int,trace *int) int {
    mark(alias,1,20,2,trace)
    return bad[0]
}
func attempted(old,alias,bad []int,trace *int,target *[]int) (caught bool) {
    defer func(){caught=recover()!=nil}()
    *target=append(old,mark(alias,0,10,1,trace),last(alias,bad,trace))
    return false
}
func state()([]int,[]int,[]int) {
    whole:=[]int{5,7,8,9}
    return whole,whole[1:3:3],whole[1:3:4]
}
func main(){
    whole,old,alias:=state()
    var bad []int
    target:=[]int{99}
    trace:=0
    caught:=attempted(old,alias,bad,&trace,&target)
    fmt.Printf("fault %t %d %d %d %d %d %d %d %d\n",caught,trace,old[0],old[1],whole[0],whole[3],len(target),cap(target),target[0])
    whole,old,alias=state()
    target=[]int{99}
    trace=0
    caught=attempted(old,alias,[]int{5},&trace,&target)
    target[0]=901
    fmt.Printf("ok %t %d %d %d %d %d %d %d %d %d %d\n",caught,trace,old[0],old[1],whole[0],whole[3],len(target),cap(target),target[0],target[2],target[3])
}
`
const typedIRFreshGrowthSourceReadFaultRust = `#![allow(dead_code, unused_imports)]
#[path = "go_memory.rs"]
mod go_memory;
use go_memory::Slice;
use std::panic::{catch_unwind,AssertUnwindSafe};

fn mark(alias:&Slice<i64>, i:i64,delta:i64,digit:i64,trace:&mut i64)->i64 {
    *trace=*trace*10+digit;
    alias.set(i,alias.get(i)+delta);
    digit
}
fn last(alias:&Slice<i64>,bad:&Slice<i64>,trace:&mut i64)->i64 {
    mark(alias,1,20,2,trace);
    bad.get(0)
}
fn state()->(Slice<i64>,Slice<i64>,Slice<i64>){
    let whole=Slice::literal(vec![5,7,8,9]);
    let old=whole.view(Some(1),Some(3),Some(3));
    let alias=whole.view(Some(1),Some(3),Some(4));
    (whole,old,alias)
}
fn attempted(fresh:bool,old:&Slice<i64>,alias:&Slice<i64>,bad:&Slice<i64>,trace:&mut i64,target:&mut Slice<i64>,growth:&mut i64)->bool {
    catch_unwind(AssertUnwindSafe(||{
        // Preserve the actual emitter chronology: sampled receiver,
        // all original argument effects, then growth source reads.
        let sampled=old.clone();
        let values=vec![mark(alias,0,10,1,trace),last(alias,bad,trace)];
        let policy=|old_cap:usize,new_len:usize|{
            *growth+=1;
            assert_eq!((old_cap,new_len),(2,4));
            4
        };
        *target=if fresh { sampled.append_values_fresh_root(values,policy) }
            else { sampled.append_values(values,policy) };
    })).is_err()
}
fn rows(fresh:bool)->String {
    let (whole,old,alias)=state();
    let mut target=Slice::literal(vec![99]);
    let mut trace=0;
    let mut growth=0;
    let caught=attempted(fresh,&old,&alias,&Slice::default(),&mut trace,&mut target,&mut growth);
    assert!(caught);
    assert_eq!(growth,0);
    let first=format!("fault {} {} {} {} {} {} {} {} {}\n",caught,trace,old.get(0),old.get(1),whole.get(0),whole.get(3),target.len(),target.cap(),target.get(0));
    let (whole,old,alias)=state();
    let mut target=Slice::literal(vec![99]);
    let mut trace=0;
    let mut growth=0;
    let caught=attempted(fresh,&old,&alias,&Slice::literal(vec![5]),&mut trace,&mut target,&mut growth);
    assert!(!caught);
    assert_eq!(growth,1);
    assert_eq!(target.get(1),28);
    target.set(0,901);
    first+&format!("ok {} {} {} {} {} {} {} {} {} {} {}\n",caught,trace,old.get(0),old.get(1),whole.get(0),whole.get(3),target.len(),target.cap(),target.get(0),target.get(2),target.get(3))
}
fn main(){
    // Only this detached comparator catches the intentionally invalid
    // ordinary place access; no translated Go recover grant.
    std::panic::set_hook(Box::new(|_|{}));
    let old=rows(false);
    let fresh=rows(true);
    assert_eq!(fresh,old);
    print!("{}",fresh);
}
`
const typedIRFreshGrowthSourceReadFaultTape = "fault true 12 17 28 5 9 1 1 99\n" + "ok false 12 17 28 5 9 4 4 901 1 5\n"

func TestTypedIRFreshGrowthSourceReadRHSFaultRuntime(t *testing.T) {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("exact ordinary SDK profile unavailable")
	}
	q := typedIRPrepareNeutralFragmentRuntime(t, t.TempDir(), "fresh-growth-source-read-rhs-fault")
	if q == nil {
		if os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatal("missing actual pinned Rust compiler")
		}
		t.Skip("exact Rust compiler unavailable outside qualification CI")
	}
	const label = "rhs-fault-and-success"
	q.prepareNative(t, map[string][]byte{"go.mod": []byte("module example.invalid/growth-source-fault\n\ngo 1.26.3\n"), "cmd/neutral/main.go": []byte(typedIRFreshGrowthSourceReadFaultGo)}, nil, []string{label}, map[string]string{label: typedIRFreshGrowthSourceReadFaultTape})
	if !bytes.Equal(q.nativeRows[label], []byte(typedIRFreshGrowthSourceReadFaultTape)) {
		t.Fatal("missing actual native fault/success oracle")
	}
	asset, ok := typedIRFreshGrowthRuntime(genericMemoryRuntime)
	if !ok || len(asset) != 32177 || typedIRManualDigest([]byte(asset)) != typedIRFreshGrowthRawRuntimeSHA {
		t.Fatal("missing exact selected raw source-read runtime")
	}
	q.runFragment(t, label, map[string][]byte{"go_memory.rs": []byte(asset), "main.rs": []byte(typedIRFreshGrowthSourceReadFaultRust)})
}
