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

const bufferedReadRuneFeature = "bufio.Reader.ReadRune (concrete buffered reader)"
const bufferedReadRuneGoSHA = "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b"
const bufferedReadRuneUTF8SHA = "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54"

func (e Emitter) exactBufferedReadRune(call *ast.CallExpr, fn *types.Func) bool {
	p := fn.Pkg()
	sig := fn.Type().(*types.Signature)
	if p == nil || p.Path() != "bufio" || e.c.pkgs[p.Path()] != nil ||
		sig.Recv() == nil || e.readerKind(sig.Recv().Type()) != bufferedReader ||
		fn.Name() != "ReadRune" || sig.Variadic() || sig.Params().Len() != 0 ||
		call.Ellipsis.IsValid() || len(call.Args) != 0 || sig.Results().Len() != 3 {
		return false
	}
	return types.Identical(sig.Results().At(0).Type(), types.Typ[types.Rune]) &&
		types.Identical(sig.Results().At(1).Type(), types.Typ[types.Int]) &&
		goError(sig.Results().At(2).Type())
}

func (c *Compiler) checkBufferedReadRuneSource() {
	cmd := exec.Command("go", "env", "GOROOT", "GOVERSION")
	cmd.Dir = c.root
	out, err := cmd.Output()
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if err != nil || len(lines) != 2 || lines[1] != "go1.26.3" {
		fail("stdlib-profile", bufferedReadRuneFeature+" requires pinned Go 1.26.3")
	}
	proof := struct {
		GoVersion string            `json:"go_version"`
		Sources   map[string]string `json:"sources"`
	}{lines[1], map[string]string{
		"bufio/bufio.go":        bufferedReadRuneGoSHA,
		"unicode/utf8/utf8.go": bufferedReadRuneUTF8SHA,
	}}
	for _, path := range []string{"bufio/bufio.go", "unicode/utf8/utf8.go"} {
		data, err := os.ReadFile(filepath.Join(lines[0], "src", filepath.FromSlash(path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != proof.Sources[path] {
			fail("stdlib-profile", bufferedReadRuneFeature+" source mismatch: "+path)
		}
	}
	data, err := json.Marshal(proof)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files["go2rust-buffered-read-rune-profile.json"] = append(data, '\n')
}

const bufferedReadRuneRuntime = `
// Go's buffered rune fetch reuses the existing fill/partial-read state.
// No rune pushback capability is exposed by this adapter.
impl BufferedReader {
    pub fn read_rune(&self) -> (i32, i64, GError) {
        let state = self.0.as_ref().expect("nil *bufio.Reader");
        loop {
            {
                let mut q = state.borrow_mut();
                if q.r == q.w {
                    if q.err.is_some() {
                        return (0, 0, q.err.take());
                    }
                } else {
                    let buffered = q.w - q.r;
                    let can_stop = q.err.is_some() || buffered == q.buf.len() as usize;
                    let end = q.r + buffered.min(4);
                    let decoded = view(&q.buf, q.r, end).with_values(|prefix| {
                        // If a short prefix ends in a potentially valid
                        // incomplete rune, fill first. An invalid byte or
                        // any complete leading rune is already decidable.
                        let complete = prefix.len() == 4 || match std::str::from_utf8(prefix) {
                            Ok(_) => true,
                            Err(err) => err.valid_up_to() > 0 || err.error_len().is_some(),
                        };
                        if can_stop || complete {
                            Some(crate::go_string::raw_rune(prefix))
                        } else {
                            None
                        }
                    });
                    if let Some((rune, width)) = decoded {
                        q.r += width;
                        return (rune, width as i64, None);
                    }
                }
            }
            // Existing fill preserves legal partial reads and pending
            // EOF/errors, and keeps its established progress bound.
            self.fill();
        }
    }
}
`
