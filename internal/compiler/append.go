package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
)

const heapBuildFlag = "-gcflags=all=-d=variablemakethreshold=0"
const heapMode = "go1.26.3-linux-amd64-v1-heap"
const heapPureGoMode = "go1.26.3-linux-amd64-v1-heap-purego"
const heapNoInlineMode = "go1.26.3-linux-amd64-v1-heap-noinline"

var heapSources = map[string]string{
	"runtime/slice.go":                   "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
	"runtime/msize.go":                   "0164d15295726608812842b429e241f553a314985a7c6aa48cb1ad24346a52dd",
	"runtime/malloc.go":                  "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
	"internal/runtime/gc/sizeclasses.go": "7626b00bbb416c25c5279b29aa73a072d74ace3444e58b178a6ff855a2deec2c",
	"internal/runtime/gc/malloc.go":      "889e4ee48345fd246b261a9352a0f8b9deb2c595ab59629c0ca70f7eaf06462c",
	"cmd/compile/internal/ssagen/ssa.go": "d83c6e8be402c91de44bd628edf3246478d4dc67ac08a11593c034e39355adbe",
	"cmd/compile/internal/base/flag.go":  "796554ec94a3b6eae434ba0cacb4b5cf74c15b6323c593e71e4c818b44015c73",
}

func loadHeapProfile(root, mode string) (string, []byte, string, string) {
	classes, receipt, flag, sdk, _ := loadHeapProfileSelection(root, mode)
	return classes, receipt, flag, sdk
}

func loadHeapProfileSelection(root, mode string) (string, []byte, string, string, bool) {
	command := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS", "GOROOT", "CGO_ENABLED")
	command.Dir = root
	raw, e := command.Output()
	if e != nil {
		fail("append-profile", e.Error())
	}
	env := map[string]string{}
	if e = json.Unmarshal(raw, &env); e != nil {
		fail("append-profile", e.Error())
	}
	classes,receipt,goFlag,goRoot,e:=verifiedHeapProfileFromEnvironment(mode,env)
	if e!=nil{fail("append-profile",e.Error())}
	return classes, receipt, goFlag, goRoot, env["CGO_ENABLED"] == "1"
}

// The ordinary loader and exact report-only fragment both join the same
// actual selected Go environment to pinned toolchain sources. The
// caller owns environment authenticity; this helper never enables a
// compiler profile, invokes the Go driver, or publishes a receipt.
func verifiedHeapProfileFromEnvironment(mode string,env map[string]string)(string,[]byte,string,string,error){
	proofSources, goFlag := heapSources, heapBuildFlag
	if mode == heapNoInlineMode {
		proofSources = make(map[string]string, len(heapSources)+1)
		for path, sum := range heapSources {
			proofSources[path] = sum
		}
		proofSources["runtime/string.go"] = "ba5aca9b7febcacdbe0e49c308768d79e09da1b2ddd4184e973d9f0c33b95c75"
		goFlag += " -l"
	}

	// A separate, exact selection-only profile can read existing pure-Go
	// build variants. The plain and no-inline profiles still forbid GOFLAGS.
	wantFlags, wantCGO := "", ""
	if mode == heapPureGoMode {
		wantFlags, wantCGO = "-tags=purego", "0"
	}
	if env["GOVERSION"] != "go1.26.3" || env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOAMD64"] != "v1" || env["GOEXPERIMENT"] != "" || env["GOFLAGS"] != wantFlags || wantCGO != "" && env["CGO_ENABLED"] != wantCGO {
		if mode == heapPureGoMode {
			return "",nil,"","",fmt.Errorf("requires Go 1.26.3, linux/amd64 v1, empty GOEXPERIMENT, exact GOFLAGS=-tags=purego and CGO_ENABLED=0")
		}
		return "",nil,"","",fmt.Errorf("requires Go 1.26.3, linux/amd64 v1, empty GOEXPERIMENT and GOFLAGS")
	}
	var classes string
	for rel, digest := range proofSources {
		data, e := os.ReadFile(filepath.Join(env["GOROOT"], "src", rel))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != digest {
			return "",nil,"","",fmt.Errorf("toolchain source differs: %s",rel)
		}
		if rel == "internal/runtime/gc/sizeclasses.go" {
			m := regexp.MustCompile(`var SizeClassToSize = [^{]+\{([0-9, ]+)\}`).FindSubmatch(data)
			if len(m) != 2 {
				return "",nil,"","",fmt.Errorf("cannot extract verified class table")
			}
			classes = string(m[1])
		}
	}
	data, e := json.MarshalIndent(struct {
		Profile             string            `json:"profile"`
		GoFlag              string            `json:"oracle_go_flag"`
		Sources             map[string]string `json:"go_source_sha256"`
		SelectionGOFLAGS    string            `json:"selection_goflags,omitempty"`
		SelectionCGOEnabled string            `json:"selection_cgo_enabled,omitempty"`
	}{mode, goFlag, proofSources, wantFlags, wantCGO}, "", "  ")
	if e != nil {
		return "",nil,"","",e
	}
	return classes, append(data, '\n'), goFlag, env["GOROOT"],nil
}

// Emit the historical Vec-only interface unchanged in crates without a fixed
// stack-staged append. Both call paths otherwise share exactly the same backing writes,
// Go capacity policy, and overflow handling.
func appendRuntimeFor(borrowed, preserveOwned bool) string {
	if borrowed {
		if preserveOwned {
			// The rune-only activation must not reroute existing Vec calls
			// through the borrowed growth path.
			return appendRuntimePrefix + ownedAppendSignature + appendRuntimeFast + appendRuntimeGrowthBody +
				borrowedAppendEntry + appendRuntimeFast + borrowedAppendGrow + appendRuntimeGrowth
		}
		return appendRuntimePrefix + borrowedAppendWrapper + borrowedAppendEntry + appendRuntimeFast + borrowedAppendGrow + appendRuntimeGrowth
	}
	return appendRuntimePrefix + ownedAppendSignature + appendRuntimeFast + appendRuntimeGrowth
}

const ownedAppendSignature = `    pub fn append_values(mut self,values:Vec<T>,width:usize,scan:bool)->Self {
`
const borrowedAppendWrapper = `    pub fn append_values(self,values:Vec<T>,width:usize,scan:bool)->Self {
        self.append_borrowed_values(&values,width,scan)
    }
`

const borrowedAppendEntry = `    #[inline(always)]
    pub(crate) fn append_borrowed_values(mut self,values:&[T],width:usize,scan:bool)->Self {
`

const appendRuntimePrefix = `
impl<T: Clone + Default> Slice<T> {
    pub fn append_slice(mut self,tail:Self,width:usize,scan:bool)->Self {
        if tail.len==0 { return self; }
        let new_len=self.len.checked_add(tail.len).expect("append length overflow");
        let src=tail.store.as_ref().unwrap();
        if new_len>self.cap {
            // Growth has a distinct destination even when tail views self.
            let cap=go_heap_cap(new_len,self.cap,width,scan);
            let mut dst=vec![T::default();cap];
            if self.len>0 {
                dst[..self.len].clone_from_slice(&self.store.as_ref().unwrap().borrow()[self.off..self.off+self.len]);
            }
            dst[self.len..new_len].clone_from_slice(&src.borrow()[tail.off..tail.off+tail.len]);
            return Self {store:Some(Rc::new(RefCell::new(dst))),off:0,len:new_len,cap};
        }
        let dst=self.store.as_ref().unwrap();
        if Rc::ptr_eq(dst,src) {
            let added=src.borrow()[tail.off..tail.off+tail.len].to_vec();
            dst.borrow_mut()[self.off+self.len..self.off+new_len].clone_from_slice(&added);
        } else {
            let view=src.borrow();
            dst.borrow_mut()[self.off+self.len..self.off+new_len].clone_from_slice(&view[tail.off..tail.off+tail.len]);
        }
        self.len=new_len;
        self
    }
`

const appendRuntimeFast = `        if values.is_empty() { return self; }
        let new_len = self.len.checked_add(values.len()).expect("append length overflow");
        if new_len <= self.cap {
            self.store.as_ref().unwrap().borrow_mut()[self.off+self.len..self.off+new_len].clone_from_slice(&values);
            self.len = new_len;
            return self;
        }
`

const borrowedAppendGrow = `        self.grow_borrowed_values(values,width,scan,new_len)
    }
    #[inline(never)]
    fn grow_borrowed_values(self,values:&[T],width:usize,scan:bool,new_len:usize)->Self {
`

const appendRuntimeGrowthBody = `        let cap = go_heap_cap(new_len,self.cap,width,scan);
        let mut dst=vec![T::default();cap];
        if self.len > 0 {
            dst[..self.len].clone_from_slice(&self.store.as_ref().unwrap().borrow()[self.off..self.off+self.len]);
        }
        dst[self.len..new_len].clone_from_slice(&values);
        Self {store:Some(Rc::new(RefCell::new(dst))),off:0,len:new_len,cap}
    }
`

const appendRuntimeGrowth = appendRuntimeGrowthBody + appendRuntimeHeapCap
const appendRuntimeHeapCap = `}

fn go_heap_cap(len:usize, old:usize, width:usize, scan:bool)->usize {
    let doubled=old.saturating_mul(2);
    let mut cap=old;
    if len>doubled {
        cap=len;
    } else if old<256 {
        cap=doubled;
    } else {
        while cap<len {
            cap=cap.checked_add(cap.saturating_add(768)/4).expect("append cap overflow");
        }
    }
    let requested=cap.checked_mul(width).expect("append allocation overflow");
    let rounded=if requested<=32760 {
        let header=if scan && requested>512 {8} else {0};
        let total=requested+header;
        GO_CLASSES[GO_CLASSES.partition_point(|&x| x<total)] - header
    } else {
        requested.checked_add(8191).expect("append allocation overflow") & !8191
    };
    rounded/width
}
`
