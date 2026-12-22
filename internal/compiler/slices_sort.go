package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func standardExactSlices(p *Package, n *ast.CallExpr) *ast.Ident {
	x := ast.Unparen(n.Fun)
	switch f := x.(type) {
	case *ast.IndexExpr:
		x = ast.Unparen(f.X)
	case *ast.IndexListExpr:
		x = ast.Unparen(f.X)
	}
	sel, ok := x.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	if sel.Sel.Name != "Sort" && sel.Sel.Name != "SortFunc" && sel.Sel.Name != "Equal" && sel.Sel.Name != "Grow" &&
		sel.Sel.Name != "IndexFunc" && sel.Sel.Name != "ContainsFunc" && sel.Sel.Name != "DeleteFunc" && sel.Sel.Name != "Compact" &&
		sel.Sel.Name != "Repeat" {
		return nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pn, ok := p.Info.Uses[id].(*types.PkgName)
	if !ok || pn.Imported().Path() != "slices" {
		return nil
	}
	f, ok := p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || f.Pkg() != pn.Imported() {
		return nil
	}
	return sel.Sel
}

// A callback-free Equal uses only primitive integers or byte strings.
func supportedPrimitiveSliceEqual(p *Package, n *ast.CallExpr, f *types.Func) (types.Type, types.Type) {
	id := standardExactSlices(p, n)
	if f == nil || f.Name() != "Equal" || id == nil || p.Info.Uses[id] != f ||
		len(n.Args) != 2 || n.Ellipsis.IsValid() {
		return nil, nil
	}
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 2 {
		return nil, nil
	}
	st, elem := inst.TypeArgs.At(0), inst.TypeArgs.At(1)
	if !types.Identical(elem, types.Typ[types.String]) && !types.Identical(elem, types.Typ[types.Int]) {
		return nil, nil
	}
	return st, elem
}

func (e Emitter) exactSlicesCall(n *ast.CallExpr) (string, bool) {
	id := standardExactSlices(e.p, n)
	if id == nil || e.c.pkgs["slices"] != nil {
		return "", false
	}
	f := e.p.Info.Uses[id].(*types.Func)
	inst, ok := e.p.Info.Instances[id]
	if f.Name() == "Compact" {
		return e.emitSlicesCompact(n), true
	}
	if f.Name() == "Repeat" {
		return e.emitSlicesRepeat(n, f, inst), true
	}
	if f.Name() == "Sort" {
		if !ok || inst.TypeArgs.Len() != 2 || len(n.Args) != 1 || n.Ellipsis.IsValid() {
			e.reject(n, "slices.Sort requires an exact one-argument instantiation")
		}
		st, elem := types.Unalias(inst.TypeArgs.At(0)), types.Unalias(inst.TypeArgs.At(1))
		return e.emitExactOrderedSliceSort(n, st, elem), true
	}
	if !ok || inst.TypeArgs.Len() != 2 || len(n.Args) != 2 || n.Ellipsis.IsValid() {
		e.reject(n, "slices."+f.Name()+" requires an exact two-argument instantiation")
	}
	if f.Name() == "DeleteFunc" {
		return e.emitSlicesDeleteFunc(n), true
	}
	st, elem := inst.TypeArgs.At(0), inst.TypeArgs.At(1)
	if f.Name() == "IndexFunc" || f.Name() == "ContainsFunc" {
		return e.emitSlicesPredicate(n, st, elem, f.Name() == "ContainsFunc"), true
	}
	if f.Name() == "Grow" {
		return e.slicesGrowCall(n, st, elem), true
	}
	if f.Name() == "SortFunc" && e.exactByteSliceSortSite(n) {
		e.checkSiblingTrapOrder(n.Args, "byte-slice SortFunc mixes calls with potentially trapping operands")
		e.c.usesSlicesSort, e.c.usesByteSliceSortFunc = true, true
		e.c.usesStd, e.c.usesSlice, e.c.usesBytesLexCompare = true, true, true
		return "{ let _g_sort_slice = " + e.eval(n.Args[0], st) +
			"; crate::go_slices::sort_func(_g_sort_slice, crate::go_std::compare_bytes); }", true
	}
	if f.Name() == "Equal" {
		st, _ := supportedPrimitiveSliceEqual(e.p, n, f)
		if st == nil {
			e.reject(n, "slices.Equal supports only builtin string or int elements")
		}
		if e.sliceType(st, n) == nil {
			e.reject(n, "slices.Equal requires a supported slice")
		}
		e.c.usesSlicesEqual = true
		return "crate::go_slices::equal(" + e.eval(n.Args[0], st) + ", " + e.eval(n.Args[1], st) + ")", true
	}
	localRecord := f.Name() == "SortFunc" && e.c.sortRecordCalls[n] != nil &&
		e.c.sortRecordCalls[n] == e.sortLocalRecord(elem)
	if !localRecord && !types.Identical(elem, types.Typ[types.String]) && !types.Identical(elem, types.Typ[types.Int]) {
		if f.Name() == "SortFunc" {
			e.reject(n, "slices.SortFunc supports only builtin string or int elements or a checked lexical flat record")
		}
		e.reject(n, "slices."+f.Name()+" supports only builtin string or int elements")
	}
	if e.sliceType(st, n) == nil {
		e.reject(n, "slices."+f.Name()+" requires a supported slice")
	}
	literal, ok := ast.Unparen(n.Args[1]).(*ast.FuncLit)
	if !ok {
		if lowered := e.emitBoundSortClosure(n, st); lowered != "" {
			return lowered, true
		}
		if f := e.exactNamedSortComparator(n); f != nil {
			e.c.usesSlicesSort, e.c.usesNamedSortFunc = true, true
			return "{ let _g_sort_slice = " + e.eval(n.Args[0], st) + "; crate::go_slices::sort_func(_g_sort_slice, " +
				e.object(f, f.Name()) + "); }", true
		}
		e.reject(n.Args[1], "slices.SortFunc requires an inline comparator or a direct compiled package function")
	}
	s, ok := e.p.Info.TypeOf(literal).(*types.Signature)
	if !ok || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || !types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) {
		e.reject(literal, "slices.SortFunc requires func(a, b E) int")
	}
	args := make([]string, 0, 2)
	for i := 0; i < 2; i++ {
		p := s.Params().At(i)
		if p.Name() == "" || p.Name() == "_" || !types.Identical(p.Type(), elem) || e.slots[p] {
			e.reject(literal, "slices.SortFunc requires named, non-addressed exact comparator parameters")
		}
		args = append(args, "mut "+name(p.Name())+": "+e.valueType(elem, literal))
	}
	// Reuse the synchronous inline comparator capture checks. No borrow of
	// sorted storage is kept while the callback executes, so permitted reads
	// or writes through other views see the in-progress Go swaps.
	e.checkSearchCaptures(literal)
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	e.c.usesSlicesSort = true
	e.c.usesInlineScalarSortFunc = e.c.usesInlineScalarSortFunc || !localRecord
	e.c.usesLocalSortExtension = e.c.usesLocalSortExtension || localRecord
	ret := types.Typ[types.Int]
	return "{ let _g_sort_slice = " + e.eval(n.Args[0], st) + "; crate::go_slices::sort_func(_g_sort_slice, |" +
		strings.Join(args, ", ") + "| -> i64 {\n" + child.seq(literal.Body.List, ret) +
		terminalSwitchTail(literal.Body, true) + "}); }", true
}

// Use the same typed boundary in the order prepass and in emission, so a
// helper containing only this lexical compare is fenced before callers emit.
func (e Emitter) exactByteSliceSortSite(call *ast.CallExpr) bool {
	id := standardExactSlices(e.p, call)
	if id == nil || id.Name != "SortFunc" || e.c.pkgs["slices"] != nil ||
		len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return false
	}
	inst, ok := e.p.Info.Instances[id]
	return ok && inst.TypeArgs.Len() == 2 &&
		e.exactByteSliceSortComparator(call.Args[0], call.Args[1], inst.TypeArgs.At(0), inst.TypeArgs.At(1))
}

// Admit only an exact [][]byte and the direct stock lexical comparator, not
// general slice elements or first-class functions. Supply the same comparison
// routine as ordinary bytes.Compare to the pinned Go pdqSort control flow;
// swaps preserve the existing headers, including aliased backing storage.
func (e Emitter) exactByteSliceSortComparator(dst, x ast.Expr, st, elem types.Type) bool {
	bytes := types.NewSlice(types.Typ[types.Uint8])
	keys := types.NewSlice(bytes)
	// An explicit generic S can be unnamed while its assignable actual
	// argument has a distinct named slice type. Check both identities.
	if e.c.stdlibCallAudit != nil || e.c.pkgs["bytes"] != nil ||
		!types.Identical(elem, bytes) || !types.Identical(st, keys) ||
		!types.Identical(e.p.Info.TypeOf(dst), keys) {
		return false
	}
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Compare" {
		return false
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return false
	}
	pkg, ok := e.p.Info.Uses[id].(*types.PkgName)
	if !ok || pkg.Imported().Path() != "bytes" {
		return false
	}
	fn, ok := e.p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || fn.Pkg() != pkg.Imported() || pkg.Imported().Scope().Lookup("Compare") != fn {
		return false
	}
	t := fn.Type().(*types.Signature)
	return t.Recv() == nil && !t.Variadic() && t.TypeParams().Len() == 0 && t.Params().Len() == 2 &&
		types.Identical(t.Params().At(0).Type(), bytes) && types.Identical(t.Params().At(1).Type(), bytes) &&
		t.Results().Len() == 1 && types.Identical(t.Results().At(0).Type(), types.Typ[types.Int])
}

func (e Emitter) emitExactOrderedSliceSort(n *ast.CallExpr, st, elem types.Type) string {
	b, builtin := elem.(*types.Basic)
	if !builtin || !genericScalar(b) || b.Info()&(types.IsInteger|types.IsString) == 0 || e.sliceType(st, n) == nil {
		e.reject(n, "slices.Sort requires a supported slice of builtin integers or strings")
	}
	e.c.usesOrderedSort = true
	return "(" + e.eval(n.Args[0], st) + ").sort_ordered()"
}

// The stock sort.Ints wrapper delegates to slices.Sort. For ordinary int
// slices that is exactly the existing order of each value in the live window.
// No new comparator, function value, or general sort.Interface path.
func (e Emitter) emitStockSortInts(n *ast.CallExpr, pkg *types.Package) string {
	fn := e.c.standardImportedFunc(e.p, n)
	if !e.c.standardSortFind || pkg == nil || pkg.Path() != "sort" || e.c.pkgs["sort"] != nil ||
		fn == nil || fn.Pkg() != pkg || fn.Name() != "Ints" || pkg.Scope().Lookup("Ints") != fn {
		e.reject(n, "sort.Ints requires the exact stock function")
	}
	sig := fn.Type().(*types.Signature)
	ints := types.NewSlice(types.Typ[types.Int])
	if len(n.Args) != 1 || n.Ellipsis.IsValid() || sig.Recv() != nil || sig.Variadic() ||
		sig.Params().Len() != 1 || sig.Results().Len() != 0 || !types.Identical(sig.Params().At(0).Type(), ints) {
		e.reject(n, "sort.Ints requires one exact builtin []int argument")
	}
	arg := n.Args[0]
	if !e.nilLiteral(arg) && !types.Identical(e.p.Info.TypeOf(arg), ints) {
		e.reject(arg, "sort.Ints requires an unnamed builtin []int slice or nil")
	}
	if e.c.stdlibCallAudit != nil {
		e.reject(n, "sort.Ints is outside the fixed stdlib call-site audit")
	}
	e.c.usesOrderedSort, e.c.usesStockSortInts, e.c.usesSlice = true, true, true
	// Eval supplies one slice header; the mutation stays on its backing.
	return "(" + e.eval(arg, ints) + ").sort_ordered()"
}

var slicesSortFiles = map[string]string{
	"src/slices/sort.go":         "e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
	"src/slices/zsortanyfunc.go": "50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492",
}

func (c *Compiler) slicesSortProfile() {
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOROOT")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	env := map[string]string{}
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" {
		fail("sort-profile", "slices.SortFunc requires Go 1.26.3 linux/amd64")
	}
	for _, path := range []string{"src/slices/sort.go", "src/slices/zsortanyfunc.go"} {
		b, err := os.ReadFile(filepath.Join(env["GOROOT"], path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != slicesSortFiles[path] {
			fail("sort-profile", "toolchain source differs: "+path)
		}
	}
	receipt, err := json.MarshalIndent(struct {
		Version string            `json:"go_version"`
		Sources map[string]string `json:"go_source_sha256"`
	}{"go1.26.3", slicesSortFiles}, "", "  ")
	if err != nil {
		fail("sort-profile", err.Error())
	}
	c.files["go2rust-slices-sort-profile.json"] = append(receipt, '\n')
}

func (c *Compiler) emitExactSlices(top *strings.Builder) {
	compactInts := c.files[slicesCompactProfile] != nil
	orderedReads := c.usesSortedSliceCheck || c.usesOrderedSliceSearch || c.usesSortedSliceComparator
	recordReads := c.usesRecordBinarySearch || c.usesRecordSliceExtrema
	if !c.usesSliceReverse && !c.usesSlicesSort && !c.usesSlicesEqual && !c.usesSlicesGrow && !c.usesSlicesRepeat && !c.usesOrderedSort && !orderedReads && !c.usesOrderedSliceCompare && !c.usesSlicesPredicate && !c.usesSlicesDeleteFunc && !recordReads && !compactInts {
		return
	}
	rt := ""
	if c.usesSlicesEqual || c.usesSlicesSort || c.usesSlicesRepeat || orderedReads || c.usesOrderedSliceCompare || c.usesSlicesPredicate || c.usesSlicesDeleteFunc || recordReads || compactInts {
		top.WriteString("pub mod go_slices;\n")
		c.usesSlice = true
		rt = "use crate::go_slice::Slice;\n"
	}
	const manifest = "go2rust-stdlib-adapters.json"
	var stamp struct {
		Provided []string `json:"provided"`
	}
	if old := c.files[manifest]; len(old) > 0 {
		if err := json.Unmarshal(old, &stamp); err != nil {
			fail("stdlib-manifest", err.Error())
		}
	}
	if c.usesSlicesSort {
		c.slicesSortProfile()
		rt += slicesSortRuntime
		if c.usesInlineScalarSortFunc {
			stamp.Provided = append(stamp.Provided, "slices.SortFunc (exact Go 1.26.3, inline string/int comparator)")
		}
		if c.usesByteSliceSortFunc {
			stamp.Provided = append(stamp.Provided, "slices.SortFunc (exact Go 1.26.3, [][]byte and direct stock bytes.Compare)")
		}
		if c.usesNamedSortFunc {
			stamp.Provided = append(stamp.Provided, "slices.SortFunc (exact Go 1.26.3, named compiled string/int comparator)")
		}
		if c.usesLocalSortExtension {
			stamp.Provided = append(stamp.Provided, "slices.SortFunc (exact Go 1.26.3, checked lexical comparator or flat scalar record)")
		}
	}
	if c.usesSliceReverse {
		stamp.Provided = append(stamp.Provided, sliceReverseAdapter)
	}
	if c.usesOrderedSort {
		stamp.Provided = append(stamp.Provided, "slices.Sort (in-place builtin integer and raw byte-string order)")
	}
	if c.usesStockSortInts {
		stamp.Provided = append(stamp.Provided, "sort.Ints (in-place ordinary builtin []int)")
	}
	if c.usesSlicesEqual {
		rt += slicesEqualRuntime
		stamp.Provided = append(stamp.Provided, "slices.Equal (string/int)")
	}
	if c.usesSlicesRepeat {
		rt += slicesRepeatRuntime
		stamp.Provided = append(stamp.Provided, slicesRepeatAdapter)
	}
	if c.usesSlicesGrow {
		c.verifySlicesGrowProfile()
		stamp.Provided = append(stamp.Provided, "slices.Grow (builtin scalar slices, pinned Go heap capacity)")
	}
	if orderedReads {
		rt += orderedSliceSharedRuntime
	}
	if c.usesSortedSliceCheck {
		rt += sortedSliceCheckRuntime
		stamp.Provided = append(stamp.Provided, "slices.IsSorted (borrowed scalar order)")
	}
	if c.usesSortedSliceComparator {
		if !c.usesSlicesSort {
			c.slicesSortProfile()
		}
		c.emitGo1263Licenses()
		rt += sortedSliceComparatorRuntime
		stamp.Provided = append(stamp.Provided, "slices.IsSortedFunc (Go 1.26.3, exact []string and inline comparator)")
	}
	if c.usesOrderedSliceSearch {
		rt += orderedSliceSearchRuntime
		stamp.Provided = append(stamp.Provided, "slices.BinarySearch (borrowed scalar lower bound)")
	}
	if c.usesOrderedSliceCompare {
		rt += orderedSliceCompareRuntime
		stamp.Provided = append(stamp.Provided, orderedSliceCompareAdapter)
	}
	if recordReads {
		if !c.usesSlicesSort && !c.usesSortedSliceComparator {
			c.slicesSortProfile()
		}
		c.emitGo1263Licenses()
	}
	if c.usesRecordBinarySearch {
		rt += recordBinarySearchRuntime
		stamp.Provided = append(stamp.Provided, "slices.BinarySearchFunc (Go 1.26.3, lexical flat test record and inline same-type comparator)")
	}
	if c.usesRecordSliceExtrema {
		rt += recordSliceExtremaRuntime
		stamp.Provided = append(stamp.Provided, "slices.MinFunc/MaxFunc (Go 1.26.3, lexical flat test record and inline comparator)")
	}
	if c.usesSlicesPredicate {
		rt += slicesPredicateRuntime
		stamp.Provided = append(stamp.Provided, "slices.IndexFunc/ContainsFunc (live builtin scalar slices; inline or nil predicate)")
	}
	if c.usesSlicesDeleteFunc {
		c.recordSlicesDeleteFuncProfile()
		rt += slicesDeleteFuncRuntime
		stamp.Provided = append(stamp.Provided, "slices.DeleteFunc (Go 1.26.3, exact []int and inline predicate)")
	}
	if compactInts {
		rt += slicesCompactRuntime
		stamp.Provided = append(stamp.Provided, "slices.Compact (Go 1.26.3, exact []int live adjacent compaction)")
	}
	data, err := json.Marshal(stamp)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files[manifest] = append(data, '\n')
	if rt != "" {
		c.files["src/go_slices.rs"] = []byte(rt)
	}
}

const slicesSortRuntime = `
// Adapted from Go 1.26.3 slices.SortFunc and zsortanyfunc.go.
// Copyright 2022, 2023 The Go Authors. All rights reserved.
// BSD-style license: see Go third-party notices.
struct Sort<'a, T, F> {
    data: &'a Slice<T>,
    cmp: F,
}

` + pdqSortHints + `
pub fn sort_func<T: Clone + Default>(data: Slice<T>, cmp: impl FnMut(T, T) -> i64) {
    let n = data.len();
    let limit = 64 - (n as u64).leading_zeros();
    Sort { data: &data, cmp }.pdq(0, n, limit);
}

impl<'a, T: Clone + Default, F: FnMut(T, T) -> i64> Sort<'a, T, F> {
    fn less(&mut self, i: i64, j: i64) -> bool {
        // Load both values before calling the comparator. A Go comparator
        // can read an alias of this buffer, even during an in-place sort.
        let a = self.data.get(i as usize);
        let b = self.data.get(j as usize);
        (self.cmp)(a, b) < 0
    }

    fn swap(&self, i: i64, j: i64) {
        self.data.sort_swap(i as usize, j as usize);
    }

` + pdqSortMethods + `}
`

const pdqSortHints = `const UNKNOWN: u8 = 0;
const INCREASING: u8 = 1;
const DECREASING: u8 = 2;
`

// The pinned sort.Interface and slices.SortFunc sources expand the same
// algorithm over their respective less/swap primitives. Keep it shared.
const pdqSortMethods = `    fn insert(&mut self, a: i64, b: i64) {
        for i in a + 1..b {
            let mut j = i;
            while j > a && self.less(j, j - 1) {
                self.swap(j, j - 1);
                j -= 1;
            }
        }
    }

    fn sift_down(&mut self, lo: i64, hi: i64, first: i64) {
        let mut root = lo;
        loop {
            let mut child = 2 * root + 1;
            if child >= hi {
                break;
            }
            if child + 1 < hi && self.less(first + child, first + child + 1) {
                child += 1;
            }
            if !self.less(first + root, first + child) {
                return;
            }
            self.swap(first + root, first + child);
            root = child;
        }
    }

    fn heap(&mut self, a: i64, b: i64) {
        let hi = b - a;
        for i in (0..=(hi - 1) / 2).rev() {
            self.sift_down(i, hi, a);
        }
        for i in (0..hi).rev() {
            self.swap(a, a + i);
            self.sift_down(0, i, a);
        }
    }

    fn pdq(&mut self, mut a: i64, mut b: i64, mut limit: u32) {
        let (mut balanced, mut partitioned) = (true, true);
        loop {
            let length = b - a;
            if length <= 12 {
                self.insert(a, b);
                return;
            }
            if limit == 0 {
                self.heap(a, b);
                return;
            }
            if !balanced {
                self.break_patterns(a, b);
                limit -= 1;
            }
            let (mut pivot, mut hint) = self.choose_pivot(a, b);
            if hint == DECREASING {
                self.reverse(a, b);
                pivot = (b - 1) - (pivot - a);
                hint = INCREASING;
            }
            if balanced && partitioned && hint == INCREASING && self.partial_insert(a, b) {
                return;
            }
            if a > 0 && !self.less(a - 1, pivot) {
                a = self.partition_equal(a, b, pivot);
                continue;
            }
            let (mid, done) = self.partition(a, b, pivot);
            partitioned = done;
            let (left, right, threshold) = (mid - a, b - mid, length / 8);
            if left < right {
                balanced = left >= threshold;
                self.pdq(a, mid, limit);
                a = mid + 1;
            } else {
                balanced = right >= threshold;
                self.pdq(mid + 1, b, limit);
                b = mid;
            }
        }
    }

    fn partition(&mut self, a: i64, b: i64, pivot: i64) -> (i64, bool) {
        self.swap(a, pivot);
        let (mut i, mut j) = (a + 1, b - 1);
        while i <= j && self.less(i, a) {
            i += 1;
        }
        while i <= j && !self.less(j, a) {
            j -= 1;
        }
        if i > j {
            self.swap(j, a);
            return (j, true);
        }
        self.swap(i, j);
        i += 1;
        j -= 1;
        loop {
            while i <= j && self.less(i, a) {
                i += 1;
            }
            while i <= j && !self.less(j, a) {
                j -= 1;
            }
            if i > j {
                break;
            }
            self.swap(i, j);
            i += 1;
            j -= 1;
        }
        self.swap(j, a);
        (j, false)
    }

    fn partition_equal(&mut self, a: i64, b: i64, pivot: i64) -> i64 {
        self.swap(a, pivot);
        let (mut i, mut j) = (a + 1, b - 1);
        loop {
            while i <= j && !self.less(a, i) {
                i += 1;
            }
            while i <= j && self.less(a, j) {
                j -= 1;
            }
            if i > j {
                break;
            }
            self.swap(i, j);
            i += 1;
            j -= 1;
        }
        i
    }

    fn partial_insert(&mut self, a: i64, b: i64) -> bool {
        let mut i = a + 1;
        for _ in 0..5 {
            while i < b && !self.less(i, i - 1) {
                i += 1;
            }
            if i == b {
                return true;
            }
            if b - a < 50 {
                return false;
            }
            self.swap(i, i - 1);
            if i - a >= 2 {
                // Match Go's absolute lower bound of 1 (not a + 1).
                for j in (1..i).rev() {
                    if !self.less(j, j - 1) {
                        break;
                    }
                    self.swap(j, j - 1);
                }
            }
            if b - i >= 2 {
                for j in i + 1..b {
                    if !self.less(j, j - 1) {
                        break;
                    }
                    self.swap(j, j - 1);
                }
            }
        }
        false
    }

    fn break_patterns(&self, a: i64, b: i64) {
        let len = b - a;
        if len < 8 {
            return;
        }
        let mut random = len as u64;
        let modulus = 1u64 << (64 - random.leading_zeros());
        let mid = a + (len / 4) * 2;
        for i in mid - 1..=mid + 1 {
            random ^= random << 13;
            random ^= random >> 7;
            random ^= random << 17;
            let mut other = (random & (modulus - 1)) as i64;
            if other >= len {
                other -= len;
            }
            self.swap(i, a + other);
        }
    }

    fn choose_pivot(&mut self, a: i64, b: i64) -> (i64, u8) {
        let len = b - a;
        let mut swaps = 0;
        let (mut i, mut j, mut k) = (a + len / 4, a + (len / 4) * 2, a + (len / 4) * 3);
        if len >= 8 {
            if len >= 50 {
                i = self.median(i - 1, i, i + 1, &mut swaps);
                j = self.median(j - 1, j, j + 1, &mut swaps);
                k = self.median(k - 1, k, k + 1, &mut swaps);
            }
            j = self.median(i, j, k, &mut swaps);
        }
        let hint = match swaps {
            0 => INCREASING,
            12 => DECREASING,
            _ => UNKNOWN,
        };
        (j, hint)
    }

    fn order(&mut self, a: i64, b: i64, swaps: &mut u8) -> (i64, i64) {
        if self.less(b, a) {
            *swaps += 1;
            (b, a)
        } else {
            (a, b)
        }
    }

    fn median(&mut self, a: i64, b: i64, c: i64, swaps: &mut u8) -> i64 {
        let (a, b) = self.order(a, b, swaps);
        let (b, _) = self.order(b, c, swaps);
        let (_, b) = self.order(a, b, swaps);
        b
    }

    fn reverse(&self, mut i: i64, b: i64) {
        let mut j = b - 1;
        while i < j {
            self.swap(i, j);
            i += 1;
            j -= 1;
        }
    }
`
const sortSwapRuntime = `
impl<T: Clone + Default> Slice<T> {
    pub(crate) fn sort_swap(&self, a: usize, b: usize) {
        assert!(a < self.len && b < self.len, "slice index out of range");
        self.store.as_ref().unwrap().borrow_mut().swap(self.off + a, self.off + b);
    }
}
`
const slicesEqualRuntime = `
pub fn equal<T: Clone + Default + PartialEq>(left: Slice<T>, right: Slice<T>) -> bool {
    left.with_values(|l| right.with_values(|r| l == r))
}
`
