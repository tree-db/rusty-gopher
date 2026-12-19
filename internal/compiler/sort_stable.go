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
)

// Both lowering and Example reachability use these exact methods. The
// source call contains no Len/Less/Swap selector of its own.
func (e Emitter) concreteSortCallbacks(n *ast.CallExpr, op string) (*types.Named, [3]*types.Func) {
	if len(n.Args) != 1 || n.Ellipsis.IsValid() {
		e.reject(n, "sort."+op+" requires one concrete selected receiver")
	}
	a := n.Args[0]
	t := e.p.Info.TypeOf(a)
	v := e.nominalSlice(t)
	if v == nil {
		e.reject(a, "sort."+op+" requires a concrete named slice")
	}
	set := types.NewMethodSet(t)
	method := func(name string, arity int, result types.Type) *types.Func {
		m := set.Lookup(nil, name)
		if m == nil || m.Indirect() || len(m.Index()) != 1 {
			e.reject(a, "sort."+op+" requires a direct value "+name+" method")
		}
		f := m.Obj().(*types.Func)
		s := f.Type().(*types.Signature)
		if !types.Identical(s.Recv().Type(), t) || s.Variadic() || s.Params().Len() != arity {
			e.reject(a, "sort."+op+" method shape: "+name)
		}
		for i := 0; i < arity; i++ {
			if !types.Identical(s.Params().At(i).Type(), types.Typ[types.Int]) {
				e.reject(a, "sort."+op+" method parameter: "+name)
			}
		}
		if result == nil {
			if s.Results().Len() != 0 {
				e.reject(a, "sort."+op+" method result: "+name)
			}
		} else if s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), result) {
			e.reject(a, "sort."+op+" method result: "+name)
		}
		return f
	}
	return v, [3]*types.Func{method("Len", 0, types.Typ[types.Int]), method("Less", 2, types.Typ[types.Bool]), method("Swap", 2, nil)}
}

func (e Emitter) sortStable(n *ast.CallExpr) string {
	v, callbacks := e.concreteSortCallbacks(n, "Stable")
	symbol := func(m *types.Func) string {
		return "crate::" + packageName(v.Obj().Pkg().Path()) + "::" + flatMethodName(v, m.Name())
	}
	e.c.usesStd, e.c.usesStable = true, true
	return fmt.Sprintf("{let _gs_receiver = %s; let _gs_n = %s(_gs_receiver.clone()); crate::go_std::sort_stable(_gs_n, |i,j| %s(_gs_receiver.clone(),i,j), |i,j| %s(_gs_receiver.clone(),i,j)); }", e.eval(n.Args[0], v), symbol(callbacks[0]), symbol(callbacks[1]), symbol(callbacks[2]))
}

var sortStableFiles = map[string]string{
	"src/sort/sort.go":           "100e49103d23dd6b8335a50b17ae6e9db2b056cb1217d964dcf58852c3c6f8a1",
	"src/sort/zsortinterface.go": "8978a49cc4174b0c35a84a2ddf73175d41254eb340ebeda29f21d3e546088a3b",
}

func (c *Compiler) sortCallbackProfile(op string) {
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOROOT")
	cmd.Dir = c.root
	raw, err := cmd.Output()
	if err != nil {
		fail("sort-profile", err.Error())
	}
	env := map[string]string{}
	if json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" {
		fail("sort-profile", op+" requires Go 1.26.3")
	}
	for _, path := range []string{"src/sort/sort.go", "src/sort/zsortinterface.go"} {
		b, err := os.ReadFile(filepath.Join(env["GOROOT"], path))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != sortStableFiles[path] {
			fail("sort-profile", "toolchain source differs: "+path)
		}
	}
	receipt, err := json.MarshalIndent(struct {
		Version string            `json:"go_version"`
		Sources map[string]string `json:"go_source_sha256"`
	}{"go1.26.3", sortStableFiles}, "", "  ")
	if err != nil {
		fail("sort-profile", err.Error())
	}
	c.files["go2rust-sort-profile.json"] = append(receipt, '\n')
}

const sortStableRuntime = `
// Adapted from Go 1.26.3 sort.Stable and zsortinterface.go.
// Copyright 2009, 2022 The Go Authors. All rights reserved.
// BSD-style license: see Go third-party notices.
type SortLess<'a> = dyn Fn(i64, i64) -> bool + 'a;
type SortSwap<'a> = dyn Fn(i64, i64) + 'a;
fn sort_mid(a: i64, b: i64) -> i64 {
    ((a.wrapping_add(b) as u64) >> 1) as i64
}
fn sort_insertion(l: &SortLess, s: &SortSwap, a: i64, b: i64) {
    for i in a.wrapping_add(1)..b {
        let mut j = i;
        while j > a && l(j, j.wrapping_sub(1)) {
            s(j, j.wrapping_sub(1));
            j = j.wrapping_sub(1);
        }
    }
}
fn sort_swap_range(s: &SortSwap, a: i64, b: i64, n: i64) {
    for i in 0..n {
        s(a.wrapping_add(i), b.wrapping_add(i));
    }
}
fn sort_rotate(s: &SortSwap, a: i64, m: i64, b: i64) {
    let (mut i, mut j) = (m.wrapping_sub(a), b.wrapping_sub(m));
    while i != j {
        if i > j {
            sort_swap_range(s, m.wrapping_sub(i), m, j);
            i = i.wrapping_sub(j);
        } else {
            sort_swap_range(s, m.wrapping_sub(i), m.wrapping_add(j).wrapping_sub(i), i);
            j = j.wrapping_sub(i);
        }
    }
    sort_swap_range(s, m.wrapping_sub(i), m, i);
}
fn sort_sym_merge(l: &SortLess, s: &SortSwap, a: i64, m: i64, b: i64) {
    if m.wrapping_sub(a) == 1 {
        let (mut i, mut j) = (m, b);
        while i < j {
            let h = sort_mid(i, j);
            if l(h, a) {
                i = h.wrapping_add(1)
            } else {
                j = h
            }
        }
        for k in a..i.wrapping_sub(1) {
            s(k, k.wrapping_add(1));
        }
        return;
    }
    if b.wrapping_sub(m) == 1 {
        let (mut i, mut j) = (a, m);
        while i < j {
            let h = sort_mid(i, j);
            if !l(m, h) {
                i = h.wrapping_add(1)
            } else {
                j = h
            }
        }
        let mut k = m;
        while k > i {
            s(k, k.wrapping_sub(1));
            k = k.wrapping_sub(1);
        }
        return;
    }
    let mid = sort_mid(a, b);
    let n = mid.wrapping_add(m);
    let (mut start, mut r) = if m > mid {
        (n.wrapping_sub(b), mid)
    } else {
        (a, m)
    };
    let p = n.wrapping_sub(1);
    while start < r {
        let c = sort_mid(start, r);
        if !l(p.wrapping_sub(c), c) {
            start = c.wrapping_add(1)
        } else {
            r = c
        }
    }
    let end = n.wrapping_sub(start);
    if start < m && m < end {
        sort_rotate(s, start, m, end);
    }
    if a < start && start < mid {
        sort_sym_merge(l, s, a, start, mid);
    }
    if mid < end && end < b {
        sort_sym_merge(l, s, mid, end, b);
    }
}
pub fn sort_stable(n: i64, l: impl Fn(i64, i64) -> bool, s: impl Fn(i64, i64)) {
    let mut block = 20i64;
    let (mut a, mut b) = (0, block);
    while b <= n {
        sort_insertion(&l, &s, a, b);
        a = b;
        b = b.wrapping_add(block);
    }
    sort_insertion(&l, &s, a, n);
    while block < n {
        let step = block.wrapping_mul(2);
        a = 0;
        b = step;
        while b <= n {
            sort_sym_merge(&l, &s, a, a.wrapping_add(block), b);
            a = b;
            b = b.wrapping_add(step);
        }
        let m = a.wrapping_add(block);
        if m < n {
            sort_sym_merge(&l, &s, a, m, n);
        }
        block = step;
    }
}
`
