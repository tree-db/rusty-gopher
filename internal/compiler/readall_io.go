package compiler

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const readAllGoSHA = "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"

func (c *Compiler) pinnedIOPath(method string) string {
	if c.stockExternalUnit != nil {
		// The external-test loader already matched this physical GOROOT/src
		// and pinned the source. Do not consult the caller's toolchain or
		// run another Go process while emitting its native adapters.
		return filepath.Join(c.root, "io", "io.go")
	}
	cmd := exec.Command("go", "env", "GOROOT")
	cmd.Dir = c.root
	root, err := cmd.Output()
	if err != nil {
		fail("stdlib-profile", "cannot locate pinned Go io source for "+method)
	}
	return filepath.Join(strings.TrimSpace(string(root)), "src", "io", "io.go")
}

func isPinnedIOSource(b []byte) bool {
	return fmt.Sprintf("%x", sha256.Sum256(b)) == readAllGoSHA
}

func (c *Compiler) checkReadAllSource() {
	b, err := os.ReadFile(c.pinnedIOPath("io.ReadAll"))
	if err != nil || !isPinnedIOSource(b) {
		fail("stdlib-profile", "io.ReadAll requires pinned Go 1.26.3 io/io.go")
	}
	c.files["go2rust-readall-profile.json"] = []byte(fmt.Sprintf("{\"source\":\"io/io.go\",\"sha256\":\"%s\",\"append_profile\":\"%s\"}\n", readAllGoSHA, heapMode))
}

const readAllRuntime = `
// Go 1.26.3 ReadAll. The requested windows and the returned capacity are
// observable to the Reader/caller, so keep the pinned heap growth schedule.
pub fn read_all(reader: Reader) -> (Slice<u8>, GError) {
    let mut current = Slice::make(0, Some(512));
    let mut chunks = Vec::new();
    let mut total: i64 = 0;
    let mut next: i64 = 256;
    loop {
        let used = current.len() as usize;
        let cap = current.cap() as usize;
        let (n, err) = reader.read(current.view(Some(used), Some(cap), None));
        let new_len = current.len().wrapping_add(n);
        current = current.view(None, Some(usize::try_from(new_len).expect("slice bound out of range")), None);
        if err.is_some() {
            let err = if is_eof(&err) { None } else { err };
            if chunks.is_empty() {
                return (current, err);
            }
            total = total.wrapping_add(current.len());
            let n = usize::try_from(total).expect("slice length out of range");
            let final_buf = Slice::rounded_empty_bytes(n).view(None, Some(n), None);
            let mut off = 0;
            chunks.push(current);
            for part in chunks {
                part.with_bytes(|src| {
                    final_buf.view(Some(off), None, None).write_prefix(src);
                    off += src.len();
                });
            }
            return (final_buf, err);
        }
        if current.cap() - current.len() < current.cap() / 16 {
            total = total.wrapping_add(current.len());
            chunks.push(current);
            current = Slice::rounded_empty_bytes(usize::try_from(next).expect("slice length out of range"));
            next = next.wrapping_add(next / 2);
        }
    }
}
`
const readAllSliceRuntime = `
impl Slice<u8> {
    pub(crate) fn rounded_empty_bytes(n: usize) -> Self {
        Self::make(0, Some(go_heap_cap(n, 0, 1, false)))
    }
}
`
const repeatStringRuntime = `
pub fn repeat(s: Str, n: i64) -> Str {
    assert!(n >= 0, "strings: negative Repeat count");
    if n == 1 {
        return s;
    }
    if n == 0 || s.len() == 0 {
        return Str::default();
    }
    let count = usize::try_from(n).expect("strings: Repeat output length overflow");
    assert!(s.len().checked_mul(count).is_some_and(|n| n <= i64::MAX as usize),
            "strings: Repeat output length overflow");
    Str(Rc::new(s.bytes().repeat(count)))
}
`
