package compiler

import (
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypedIRUnitStringJoin(t *testing.T) {
	const body = `package offset
import "strings"
func JoinParts(parts []string, sep string) string { return strings.Join(parts, sep) }
func dormant(parts []string) string { return strings.Join(parts, "\n") }
`
	const mixed = `package offset
import (. "strings"; t "testing")
func TestMixed(test *t.T) {
    x := Repeat(" A:B:", 2)
    x = Replace(x, "A", "Z", 1)
    x = ToLower(x)
    x = TrimSpace(x)
    if Index(x, ":") != 1 { test.Fatal("index") }
    parts := Split(x, ":")
    prefix := SplitN(x, ":", 2)
    if Join(parts, "|") != "z|b| a|b|" || JoinParts(prefix, ":") != x { test.Fatal("join") }
}
func TestSameBacking(test *t.T) {
    parts := []string{"hidden", "x", "\xff", "outside"}
    alias := parts[1:3:4]
    parts[1] = "before"
    got := Join(alias, "\x00")
    parts[1] = "after"
    if got != "before\x00\xff" || JoinParts(alias, "") != "after\xff" { test.Fatal("backing") }
}
`
	checkTypedIRStringUnits(t, false, []stringUnitCase{
		{"mixed", body, mixed, ""},
		{"join-only", body, `package offset
import (. "strings"; "testing")
func TestOnly(t *testing.T) {
    if Join(nil, "!") != "" || Join([]string{}, "!") != "" ||
        Join([]string{"only"}, "!") != "only" ||
        JoinParts([]string{"a", ""}, "!") != "a!" { t.Fatal("join") }
}
`, ""},
		{"first-class", body, `package offset
import ("strings"; "testing")
func TestRetain(t *testing.T) { f := strings.Join; if f(nil, "") != "" { t.Fatal("join") } }
`, "unproved actual selected strings function reference"},
		{"dormant-first-class", body + "func retain() { f := strings.Join; _ = f }\n", mixed, "unproved checked source strings use"},
		{"builder", body, `package offset
import ("strings"; "testing")
func TestBuilder(t *testing.T) { var b strings.Builder; b.WriteString("x"); if JoinParts(nil, b.String()) != "" { t.Fatal("join") } }
`, "unproved strings stock named storage"},
	})
}

func TestTypedIRStockStringIndexJoinReceipts(t *testing.T) {
	p := typedIRStringIndexTestProgram(t, `package main
import s "strings"
func JoinParts(parts []string, sep string) string { return s.Join(parts, sep) }
func main(){ println(JoinParts([]string{"a", "b"}, "-")) }
`)
	_, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || stock == nil || stock.stringIndex == nil {
		t.Fatal("missing canonical strings.Join provider", err)
	}
	s := stock.stringIndex
	if !typedIRStringJoinSignature(s.join) || len(s.sites) != 1 || s.source.join.origin != s.join || s.revalidate() != nil {
		t.Fatal("missing canonical strings.Join site and receipt")
	}
	site := s.sites[0]
	op := site.caller.Blocks[site.block].Instrs[site.index]
	frame := typedIRStockScalarProducerFrame(p, site.caller, nil)
	at := typedIRFormatFloatPoint{block: site.block, row: site.index}
	input, producerAt, ok := frame.producer(site.caller, op.Inputs[0], at)
	if !ok || input.Op != IRLoad {
		t.Fatal("missing sampled descriptor")
	}
	for _, tc := range []struct {
		name   string
		mutate func() func()
	}{
		{"changed-source", func() func() {
			old := s.source.join.asset
			s.source.join.asset = [32]byte{}
			return func() { s.source.join.asset = old }
		}},
		{"missing-owner", func() func() {
			owner := s.join
			s.join = nil
			return func() { s.join = owner }
		}},
		{"replacement-owner", func() func() {
			old := s.join
			pkg := types.NewPackage("strings", "strings")
			fn := types.NewFunc(old.Pos(), pkg, old.Name(), old.Type().(*types.Signature))
			pkg.Scope().Insert(fn)
			s.join = fn
			return func() { s.join = old }
		}},
		{"missing-site", func() func() {
			old := s.sites
			s.sites = nil
			return func() { s.sites = old }
		}},
		{"nil-site", func() func() {
			old := s.sites
			s.sites = []*typedIRCheckedExternalFunctionSite{nil}
			return func() { s.sites = old }
		}},
		{"duplicate-site", func() func() {
			old := s.sites
			s.sites = append(s.sites, site)
			return func() { s.sites = old }
		}},
		{"physical-call", func() func() {
			inst := &site.caller.Blocks[site.block].Instrs[site.index]
			inst.Spread = true
			return func() { *inst = op }
		}},
		{"duplicate-physical", func() func() {
			b := &site.caller.Blocks[site.block]
			old := b.Instrs
			b.Instrs = append(b.Instrs, op)
			return func() { b.Instrs = old }
		}},
		{"missing-selected-builder-dependency", func() func() {
			old := p.StockProfile.compiledGoFiles["runtime"]
			p.StockProfile.compiledGoFiles["runtime"] = nil
			return func() { p.StockProfile.compiledGoFiles["runtime"] = old }
		}},
		{"wrong-checked-use", func() func() {
			id := ast.Unparen(site.expression.Fun).(*ast.SelectorExpr).Sel
			old := site.source.Info.Uses[id]
			site.source.Info.Uses[id] = s.origin
			return func() { site.source.Info.Uses[id] = old }
		}},
		{"swapped-arguments", func() func() {
			old := site.expression.Args
			site.expression.Args = []ast.Expr{old[1], old[0]}
			return func() { site.expression.Args = old }
		}},
		{"changed-sampled-place", func() func() {
			location := &site.caller.Places[input.Places[0]]
			old := location.Symbol
			location.Symbol = site.caller.Params[1]
			return func() { location.Symbol = old }
		}},
		{"stale-argument-row", func() func() {
			inst := &site.caller.Blocks[producerAt.block].Instrs[producerAt.row]
			inst.Op = IRZero
			return func() { *inst = input }
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			restore := tc.mutate()
			bad := s.revalidate()
			restore()
			if bad == nil || s.revalidate() != nil {
				t.Fatal("invalid or stale Join receipt retained authority", bad)
			}
		})
	}
}

func TestTypedIRStockStringIndexJoinBytesAndEvaluation(t *testing.T) {
	const source = `package main
import s "strings"
var data = []string{"outside", "old", "\xff\x00", "tail"}
var order int
func low() int { order=order*10+1; return 1 }
func separator() string {
    order=order*10+2
    data[1]="changed"
    data=[]string{"replacement"}
    return "\xfe"
}
func local(items ...string) string { return s.Join(items, ",") }
func main() {
    var nothing []string
    println("empty", s.Join(nothing, ":"), s.Join([]string{}, ":"))
    println("elements", s.Join([]string{"", ""}, "\x00"), s.Join([]string{"", "x", ""}, ""))
    println("singleton", s.Join([]string{"\x00\xff"}, "!"))
    original := data
    result := s.Join(data[low():3:4], separator())
    original[1]="later"
    println("order", order, result, original[1], data[0])
    parts := s.Split("a:b", ":")
    println("split", s.Join(parts, ":"), local("a","b"), local(parts...))
    println("shadow", func(s struct{ Join func() string }) string { return s.Join() }(struct{ Join func() string }{func() string {return "local"}}))
}
`
	typedIRNumericProductionParityExactSourceFirst(t, "example.org/checked-string-join", func(*testing.T) string {
		return source
	}, "", "empty  \nelements \x00 x\nsingleton \x00\xff\norder 12 changed\xfe\xff\x00 later replacement\nsplit a:b a,b a,b\nshadow local\n")
}

func TestTypedIRStockStringIndexJoinDoesNotOwnPanic(t *testing.T) {
	p := typedIRStringIndexTestProgram(t, `package main
import "strings"
func main() {
    println(strings.ToLower("A"), strings.Join([]string{"b", "c"}, "|"))
    panic("other owner")
}
`)
	q, _, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := emitTypedIR(p, q); err == nil || !strings.Contains(err.Error(),
		"builtin panic with opaque imported package strings requires the unwind owner") {
		t.Fatal("Join silently acquired direct panic ownership", err)
	}
}

func TestTypedIRStockStringIndexJoinTargetArithmeticAndAllocations(t *testing.T) {
	typedIRMathPureTestProfile(t)
	requireTypedIRUnitRust(t)
	dir := t.TempDir()
	// Exercise the exact emitted body and memory asset with already sampled
	// operands. Allocation deltas exclude construction of the inputs.
	harness := `
mod go_memory;
mod typed_ir_runtime;
use go_memory::{Array, Place, Slice};
use std::alloc::{GlobalAlloc, Layout, System};
use std::sync::atomic::{AtomicUsize, Ordering::Relaxed};

struct Count;
static ALLOC: AtomicUsize = AtomicUsize::new(0);
static REALLOC: AtomicUsize = AtomicUsize::new(0);
unsafe impl GlobalAlloc for Count {
    unsafe fn alloc(&self, layout: Layout) -> *mut u8 {
        ALLOC.fetch_add(1, Relaxed);
        System.alloc(layout)
    }

    unsafe fn dealloc(&self, ptr: *mut u8, layout: Layout) {
        System.dealloc(ptr, layout);
    }

    unsafe fn realloc(&self, ptr: *mut u8, layout: Layout, size: usize) -> *mut u8 {
        REALLOC.fetch_add(1, Relaxed);
        System.realloc(ptr, layout, size)
    }
}
#[global_allocator]
static GLOBAL: Count = Count;

fn join(__rg_elems: &Slice<Vec<u8>>, __rg_sep: &[u8]) -> Vec<u8> {
    ` + typedIRStringJoinBody + `
}

fn check(elems: &Slice<Vec<u8>>, sep: &[u8], expected: &[u8], allocations: usize) {
    let start = (ALLOC.load(Relaxed), REALLOC.load(Relaxed));
    let got = std::hint::black_box(join(std::hint::black_box(elems), std::hint::black_box(sep)));
    let end = (ALLOC.load(Relaxed), REALLOC.load(Relaxed));
    assert_eq!((end.0 - start.0, end.1 - start.1), (allocations, 0));
    assert_eq!(got, expected);
}

fn main() {
    let initial = ` + typedIRStringJoinInitialSize + `;
    let add = ` + typedIRStringJoinAddSize + `;
    let limit = i64::MAX as usize;
    assert_eq!(initial(0, limit), Some(0));
    assert_eq!(initial(1, limit), Some(0));
    assert_eq!(initial(2, limit), None);
    assert_eq!(initial(2, limit - 1), Some(limit - 1));
    assert_eq!(initial(3, limit / 2), None);
    assert_eq!(initial(3, limit / 2 - 1), Some(limit - 3));
    assert_eq!(initial(limit, 0), Some(0));
    assert_eq!(add(0, limit), Some(limit));
    assert_eq!(add(limit, 0), Some(limit));
    assert_eq!(add(limit - 1, 1), Some(limit));
    assert_eq!(add(limit - 1, 2), None);
    assert_eq!(add(limit, 1), None);

    check(&Slice::default(), b"!", b"", 0);
    check(&Slice::literal(vec![]), b"!", b"", 0);
    check(&Slice::literal(vec![vec![]]), b"!", b"", 0);
    check(&Slice::literal(vec![b"\x00\xff".to_vec()]), b"!", b"\x00\xff", 1);
    check(&Slice::literal(vec![vec![], vec![]]), b"", b"", 0);
    let elems = Slice::literal(vec![b"hidden".to_vec(), b"a".to_vec(), b"\x00\xff".to_vec(), b"unused".to_vec()]);
    let view = elems.view(Some(1), Some(3), Some(4));
    elems.set(1, b"xy".to_vec());
    check(&view, b"!", b"xy!\x00\xff", 1);
    assert_eq!(view.get(0), b"xy");
    let slot = Place::new(Array([b"hidden".to_vec(), b"a".to_vec(), b"b".to_vec()]));
    let from_array = Slice::from_array(&slot, Some(1), None, None);
    check(&from_array, b"!", b"a!b", 1);
    let source = Slice::literal(vec![b"x".to_vec(); 4096]);
    let expected = b"xy".repeat(4096);
    let expected = &expected[..expected.len() - 1];
    check(&source, b"y", expected, 1);
}
`
	for name, body := range map[string]string{
		"go_memory.rs":        genericMemoryRuntime,
		"typed_ir_runtime.rs": typedIRRustRuntime,
		"join.rs":             harness,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, mode := range []struct {
		name string
		opt  string
	}{{"debug", "0"}, {"release", "3"}} {
		t.Run(mode.name, func(t *testing.T) {
			bin := filepath.Join(dir, mode.name)
			cmd := exec.Command("rustc", "--edition=2021", "-C", "opt-level="+mode.opt, "-o", bin, filepath.Join(dir, "join.rs"))
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("compile Join target harness: %v\n%s", err, out)
			}
			cmd = exec.Command(bin)
			cmd.Env = append(os.Environ(), "PATH=/nonexistent")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("run Join target harness: %v\n%s", err, out)
			}
		})
	}
}
