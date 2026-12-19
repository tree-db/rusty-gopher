package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
)

const slicesGrowSHA256 = "8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf"

func (e Emitter) slicesGrowCall(n *ast.CallExpr, slice, elem types.Type) string {
	if e.c.heapClasses == "" {
		e.reject(n, "slices.Grow requires the pinned --append-profile for observable Go capacity")
	}
	if !genericScalar(types.Unalias(elem)) || e.sliceType(slice, n) == nil {
		e.reject(n, "slices.Grow requires a supported slice of builtin scalars")
	}
	width := types.SizesFor("gc", "amd64").Sizeof(elem)
	e.c.usesSlicesGrow = true
	// Both Go arguments are evaluated before a capacity check or backing
	// borrow. A call computing n can still change values in the backing.
	return fmt.Sprintf("{ let _g_grow_slice = %s; let _g_grow_extra: i64 = %s; _g_grow_slice.grow(_g_grow_extra, %d, %t) }",
		e.eval(n.Args[0], slice), e.eval(n.Args[1], types.Typ[types.Int]), width, goStr(elem))
}

func (c *Compiler) verifySlicesGrowProfile() {
	if os.Getenv("GOCOMPILEDEBUG") != "" {
		fail("append-profile", "slices.Grow requires empty GOCOMPILEDEBUG; it can override the pinned heap flag")
	}
	const rel = "src/slices/slices.go"
	data, err := os.ReadFile(filepath.Join(c.heapGoRoot, rel))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != slicesGrowSHA256 {
		fail("append-profile", "slices.Grow toolchain source differs: "+rel)
	}
	c.files["go2rust-slices-grow-profile.json"] = []byte("{\"implementation\":\"slices.Grow\",\"go_source\":\"" + rel + "\",\"go_sha256\":\"" + slicesGrowSHA256 + "\",\"capacity_profile\":\"go2rust-append-profile.json\"}\n")
}

const slicesGrowRuntime = `
impl<T: Clone + Default> Slice<T> {
    pub fn grow(self, n:i64, width:usize, scan:bool) -> Self {
        let extra = usize::try_from(n).expect("cannot be negative");
        if extra <= self.cap - self.len { return self; }

        // Go/amd64's runtime rejects unrepresentable requests before the
        // allocator. This is not a promise about real machine OOM.
        const GO_MAX_ALLOC: u64 = 1 << 48;
        let max = GO_MAX_ALLOC / width as u64;
        let desired = self.len.checked_add(extra)
            .filter(|&v| v as u64 <= max).expect("growslice: len out of range");
        let cap = go_heap_cap(desired, self.cap, width, scan);
        assert!(cap as u64 <= max, "growslice: len out of range");
        let mut dst = Vec::new();
        dst.try_reserve_exact(cap).expect("growslice: allocation failed");
        // Grow appends to s[:cap(s)] and then restores the old length;
        // values beyond len are copied too, not overwritten with zeros.
        if self.cap != 0 {
            dst.extend_from_slice(&self.store.as_ref().unwrap().borrow()[self.off..self.off+self.cap]);
        }
        dst.resize(cap, T::default());
        Self { store:Some(Rc::new(RefCell::new(dst))), off:0, len:self.len, cap }
    }
}
`
