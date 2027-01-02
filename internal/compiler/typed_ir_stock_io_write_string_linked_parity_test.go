package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The distinct conforming second writer copies the fallback bytes into
// an owned local slice, mutates only that copy, and checks that the source Go string
// and the StringWriter's retained string remain unchanged.
const typedIRIOWriteStringOwnedCopyFixture = `package main
import "io"

type fast struct { calls int; payload string }
func (w *fast) Write(p []byte)(int,error) { w.calls+=10; w.payload=string(p); return len(p),nil }
func (w *fast) WriteString(s string)(int,error) { w.calls++; w.payload=s; return len(s),nil }

type plain struct { calls int; payload []byte }
func (w *plain) Write(p []byte)(int,error) { w.calls++; owned:=make([]byte,len(p)); copy(owned,p); owned[0]='X'; w.payload=owned; return len(p),nil }

func dispatch(w io.Writer,s string)(int,error) { return io.WriteString(w,s) }

func main(){
    var a fast
    var b plain
    text:="aλ世界"
    n,e:=dispatch(&a,text)
    m,f:=dispatch(&b,text)
    println(n,m,e==nil,f==nil,a.calls,b.calls)
    println(text)
    println(a.payload)
    println(string(b.payload))
}
`

func TestTypedIROrdinaryIOWriteStringLinkedParity(t *testing.T) {
	for _, fixture := range []struct{ name, module, source, argv0, stderr string }{
		{"dispatch", "example.test/ordinary_io_write_string", typedIRPrivateIOWriteStringFixture, "ordinary-io-writestring-dispatch-neutral", "9 9 true true 1 9 1 9\n"},
		{"payload-owned-copy", "example.test/ordinary_io_write_string_ownedcopy", typedIRIOWriteStringOwnedCopyFixture, "ordinary-io-writestring-ownedcopy-neutral", "9 9 true true 1 1\naλ世界\naλ世界\nXλ世界\n"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			for _, readable := range []bool{false, true} {
				layout := "default"
				if readable {
					layout = "readable"
				}
				t.Run(layout, func(t *testing.T) {
					empty := ""
					rows := []typedIRNumericParityArgvCase{{name: fixture.name, args: []string{}, status: 0, stdout: "", stderr: fixture.stderr}}
					typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t, "", "", nil, 0, "", &empty, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
						root, e := filepath.EvalSymlinks(t.TempDir())
						if e != nil || !filepath.IsAbs(root) {
							t.Fatal("noncanonical ordinary io source root", e)
						}
						inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte("module " + fixture.module + "\n\ngo 1.26.3\n"), filepath.Join(root, "main.go"): []byte(fixture.source)}
						for name, data := range inputs {
							if e = os.WriteFile(name, data, 0600); e != nil {
								t.Fatal(e)
							}
						}
						return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs"},
							ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: fixture.argv0, rows: rows},
							verifyEmission: func(t *testing.T, generated string) {
								read := func(name string) []byte {
									t.Helper()
									b, e := os.ReadFile(filepath.Join(generated, name))
									if e != nil {
										t.Fatal(e)
									}
									return b
								}
								var manifest struct {
									Schema, Backend string
									Files           []Entry
								}
								if e := json.Unmarshal(read("go2rust-manifest.json"), &manifest); e != nil || manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" || len(manifest.Files) != 1 {
									t.Fatal("different actual ordinary io source mapping", e)
								}
								row := manifest.Files[0]
								if row.Go != "main.go" || row.Rust != "src/go/main.rs" || row.Package != fixture.module || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(fixture.source))) {
									t.Fatal("different original io source counterpart", row)
								}
								if !bytes.Equal(read("src/go_interface_std.rs"), typedIRInterfaceStdRuntime) || strings.Count(string(read("src/go/main.rs")), "crate::go_interface_std::write_string(") != 1 {
									t.Fatal("different actual canonical local io writer runtime/call")
								}
								for _, bad := range []string{"go2rust-stock-process-exit.json", "go2rust-stock-flag-command.json", "go2rust-stock-ordinary-log.json", "go2rust-sdk-source-spec.json"} {
									if _, e := os.Lstat(filepath.Join(generated, bad)); !os.IsNotExist(e) {
										t.Fatal("unexpected unrelated stock owner", bad, e)
									}
								}
							}}
					}, "", readable)
				})
			}
		})
	}
}
