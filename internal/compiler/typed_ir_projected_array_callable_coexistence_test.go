package compiler

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Four source-distinct ownership states of the same ordinary callable
// load/store path. A sampled function remains live through reentry and
// table/backing mutation; no allocation-count inference is made here.
const typedIRCallableProjectedCoexistenceBoth = `package main

type Pulse func(*Bay, []byte, int) (int, int)

type Bay struct {
 mark int
 table [256]Pulse
 other [256]Pulse
}

func (b *Bay) walk(data []byte) int {
 if b.mark < 0 { return -99 }
 score:=0
 for j:=0;j<len(data);j++ {
  work:=b.table[data[j]]
  if work!=nil {
   x,y:=work(b,data,j)
   score+=x*10+y
  } else { score++ }
 }
 return score
}

func amber(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+1
 b.table['!']=blue
 data[1]='?'
 b.table['?']=cyan
 inner:=b.walk([]byte{'!'})
 b.mark=b.mark*10+3
 return 1,inner
}

func blue(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+2
 b.table['!']=nil
 return 2,5
}

func cyan(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+4
 b.table['?']=nil
 return 3,6
}

func main() {
 b:=&Bay{}
 b.table['!']=amber
 data:=[]byte{'!','!','!'}
 one:=b.walk(data)
 two:=b.walk(data)
 trace:=b.mark
 changed:=int(data[1])
 firstGone:=b.table['!']==nil
 nextGone:=b.table['?']==nil
 println(one,two,trace,changed,firstGone,nextGone)
 b.mark=-1
 guarded:=b.walk(data)
 println(guarded,b.mark)
}
`

const typedIRCallableProjectedCoexistenceOnlyCallable = `package main

type Pulse func(*Bay, []byte, int) (int, int)

type Bay struct {
 mark int
 table [128]Pulse
 other [128]Pulse
}

func (b *Bay) walk(data []byte) int {
 if b.mark < 0 { return -99 }
 score:=0
 for j:=0;j<len(data);j++ {
  work:=b.table[data[j]]
  if work!=nil {
   x,y:=work(b,data,j)
   score+=x*10+y
  } else { score++ }
 }
 return score
}

func amber(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+1
 b.table['!']=blue
 data[1]='?'
 b.table['?']=cyan
 inner:=b.walk([]byte{'!'})
 b.mark=b.mark*10+3
 return 1,inner
}

func blue(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+2
 b.table['!']=nil
 return 2,5
}

func cyan(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+4
 b.table['?']=nil
 return 3,6
}

func main() {
 b:=&Bay{}
 b.table['!']=amber
 data:=[]byte{'!','!','!'}
 one:=b.walk(data)
 two:=b.walk(data)
 trace:=b.mark
 changed:=int(data[1])
 firstGone:=b.table['!']==nil
 nextGone:=b.table['?']==nil
 println(one,two,trace,changed,firstGone,nextGone)
 b.mark=-1
 guarded:=b.walk(data)
 println(guarded,b.mark)
}
`

const typedIRCallableProjectedCoexistenceOnlyProjected = `package main

type Pulse func(*Bay, []byte, int) (int, int)

type Bay struct {
 mark int
 table [256]Pulse
 other [256]Pulse
}

func (b *Bay) walk(data []byte) int {
 if b.mark < 0 { return -99 }
 score:=0
 for j:=0;j<len(data);j++ {
  work:=b.table[data[j]]
  if work!=nil {
   x,y:=work(b,data,j)
   score+=x*10+y
  } else { score++ }
  if work!=nil { score++ }
 }
 return score
}

func amber(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+1
 b.table['!']=blue
 data[1]='?'
 b.table['?']=cyan
 inner:=b.walk([]byte{'!'})
 b.mark=b.mark*10+3
 return 1,inner
}

func blue(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+2
 b.table['!']=nil
 return 2,5
}

func cyan(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+4
 b.table['?']=nil
 return 3,6
}

func main() {
 b:=&Bay{}
 b.table['!']=amber
 data:=[]byte{'!','!','!'}
 one:=b.walk(data)
 two:=b.walk(data)
 trace:=b.mark
 changed:=int(data[1])
 firstGone:=b.table['!']==nil
 nextGone:=b.table['?']==nil
 println(one,two,trace,changed,firstGone,nextGone)
 b.mark=-1
 guarded:=b.walk(data)
 println(guarded,b.mark)
}
`

const typedIRCallableProjectedCoexistenceUnguarded = `package main

type Pulse func(*Bay, []byte, int) (int, int)

type Bay struct {
 mark int
 table [256]Pulse
 other [256]Pulse
}

func (b *Bay) walk(data []byte) int {
 score:=0
 for j:=0;j<len(data);j++ {
  work:=b.table[data[j]]
  if work!=nil {
   x,y:=work(b,data,j)
   score+=x*10+y
  } else { score++ }
 }
 return score
}

func amber(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+1
 b.table['!']=blue
 data[1]='?'
 b.table['?']=cyan
 inner:=b.walk([]byte{'!'})
 b.mark=b.mark*10+3
 return 1,inner
}

func blue(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+2
 b.table['!']=nil
 return 2,5
}

func cyan(b *Bay,data []byte,j int)(int,int) {
 b.mark=b.mark*10+4
 b.table['?']=nil
 return 3,6
}

func main() {
 b:=&Bay{}
 b.table['!']=amber
 data:=[]byte{'!','!','!'}
 one:=b.walk(data)
 two:=b.walk(data)
 trace:=b.mark
 changed:=int(data[1])
 firstGone:=b.table['!']==nil
 nextGone:=b.table['?']==nil
 println(one,two,trace,changed,firstGone,nextGone)
 b.mark=-1
 guarded:=b.walk(data)
 println(guarded,b.mark)
}
`

func TestTypedIRProjectedArrayCallableLocalCoexistence(t *testing.T) {
	for _, tc := range []struct {
		name, source, tape  string
		projected, callable bool
	}{
		{"both", typedIRCallableProjectedCoexistenceBoth, "72 3 1234 63 true true\n-99 -1\n", true, true},
		{"only-callable", typedIRCallableProjectedCoexistenceOnlyCallable, "72 3 1234 63 true true\n-99 -1\n", false, true},
		{"only-projected", typedIRCallableProjectedCoexistenceOnlyProjected, "75 3 1234 63 true true\n-99 -1\n", true, false},
		{"unguarded", typedIRCallableProjectedCoexistenceUnguarded, "72 3 1234 63 true true\n3 -1\n", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output := func(mapped bool) map[string][]byte {
				p, q, e, plan := typedIRPrivateCallableLocalTestPlan(t, tc.source)
				frameProbe, op := rgProjectedArrayTestFrame(t, p, q, "walk")
				e.fn, e.block, e.instructionIndex = frameProbe.fn, frameProbe.block, frameProbe.instructionIndex
				f := e.fn
				proof := rgProjectedArrayTestProof(e, op)
				if (proof != nil) != tc.projected {
					t.Fatal("different actual projected proof ownership")
				}
				var c *typedIRPrivateCallableLocal
				if plan != nil {
					for _, x := range plan.frames[f] {
						if c != nil {
							t.Fatal("different actual callable local roster")
						}
						c = x
					}
				}
				if (c != nil) != tc.callable {
					t.Fatal("different actual callable local ownership")
				}
				var local IRSymbolID
				for _, id := range f.Locals {
					if p.Symbols[id].Name == "work" {
						if local != 0 {
							t.Fatal("duplicate actual sampled local")
						}
						local = id
					}
				}
				if local == 0 || len(op.Results) != 1 {
					t.Fatal("missing actual sampled terminal/local")
				}
				if c != nil && (c.id != local || len(c.store.op.Inputs) != 1 || c.store.op.Inputs[0] != op.Results[0]) {
					t.Fatal("different actual projected terminal to carrier Store edge")
				}
				if proof != nil && proof.result != op.Results[0] {
					t.Fatal("different actual sampled terminal value")
				}
				if tc.projected && tc.callable {
					// Same-typed physical table retarget is generic valid but neither
					// source owner may accept the copied value producer.
					field := &f.Places[proof.field]
					if len(field.Field) != 1 || field.Field[0] != 1 {
						t.Fatal("different actual selected table field")
					}
					saved := field.Field
					field.Field = []int{2}
					generic := verifyTypedIR(p)
					projected := rgProjectedArrayTestProof(e, op)
					fresh := prepareTypedIRPrivateCallableLocals(e)
					stale := plan.recheckFrame(e)
					field.Field = saved
					if generic != nil || projected != nil || fresh.raw(e, local) != nil || stale == nil || verifyTypedIR(p) != nil ||
						rgProjectedArrayTestProof(e, op) == nil || plan.recheckFrame(e) != nil {
						t.Fatal("copied same-type table retarget acquired owner or failed exact restore", generic, stale)
					}
				}
				owner, err := typedIRDiagnosticInstanceForFunction(q.familyBindings, f)
				if err != nil || owner.DeclarationID == "" || owner.ManualOwned {
					t.Fatal("missing actual source owner", err)
				}
				if mapped {
					capture, err := newTypedIRRustSourceMapCapture(p, q.familyBindings)
					if err != nil {
						t.Fatal(err)
					}
					if err = emitTypedIR(p, q, capture); err != nil {
						t.Fatal(err)
					}
				} else if err = emitTypedIR(p, q); err != nil {
					t.Fatal(err)
				}
				body := p.Compiler.files["src/go/main.rs"]
				want := 0
				if tc.projected {
					want = 1
				}
				if !typedIRProjectedArrayHasExactPhysicalRows(string(body), want) {
					t.Fatal("different actual projected physical row census")
				}
				frame := string(body)
				marker := "pub fn " + e.unqualified(f.Symbol) + "("
				if strings.Count(frame, marker) != 1 {
					t.Fatal("actual ordinary walk function absent")
				}
				frame = frame[strings.Index(frame, marker):]
				if at := strings.Index(frame[len(marker):], "\npub fn "); at >= 0 {
					frame = frame[:len(marker)+at]
				}
				if tc.projected {
					if strings.Count(frame, e.value(op.Results[0])+" = ") != 1 || !strings.Contains(frame, ".read_array_field_value(") ||
						strings.Contains(frame, "crate::go_memory::Array::index_place(&(") {
						t.Fatal("different actual projected walk RHS")
					}
				} else {
					if !strings.Contains(frame, e.value(op.Results[0])+" = (crate::go_memory::Array::index_place(&(") ||
						!strings.Contains(frame, ".field(1, |v| &v.f_1_g_table, |v| &mut v.f_1_g_table)),") {
						t.Fatal("different actual legacy walk RHS")
					}
				}
				if !strings.Contains(frame, ".call_or(") {
					t.Fatal("missing original indirect callable execution")
				}
				if c != nil {
					typedIRPrivateCallableLocalAssertEmission(t, e, c, body)
				} else {
					name := e.local(local)
					for _, needle := range []string{"let mut " + name + ": crate::go_memory::Place<", name + " = crate::go_memory::Place::new(", "(" + name + ").load()", "(" + name + ").store("} {
						if !strings.Contains(frame, needle) {
							t.Fatal("missing actual legacy callable slot row", needle)
						}
					}
				}
				runtime := string(p.Compiler.files["src/go_memory.rs"])
				if tc.projected {
					if strings.Count(runtime, typedIRProjectedArrayRuntimeAddition) != 1 {
						t.Fatal("missing actual selected runtime")
					}
					before := strings.Replace(runtime, typedIRProjectedArrayRuntimeAddition, "", 1)
					after, ok := typedIRProjectedArrayRuntime(before)
					if !ok || after != runtime {
						t.Fatal("different current actual runtime predecessor")
					}
				} else if strings.Contains(runtime, typedIRProjectedArrayRuntimeAddition) {
					t.Fatal("unexpected projected runtime demand")
				}
				if mapped {
					m, err := typedIRRustSourceMapDecode(p.Compiler.files[typedIRRustSourceMapPath])
					if err != nil || m.Scope != "emitted" || len(m.Ownership.Files) != len(p.Compiler.files)-1 {
						t.Fatal("different actual combined map", err)
					}
					count := 0
					for _, file := range m.Files {
						b := p.Compiler.files[file.Path]
						if file.SHA256 != typedIRManualDigest(b) {
							t.Fatal("different actual mapped bytes")
						}
						for _, r := range file.Ranges {
							if r.DeclarationID != owner.DeclarationID {
								continue
							}
							count++
							if r.Ownership != typedIRRustDiagnosticGeneratedBody || r.Start < 0 || r.End <= r.Start || r.End > len(b) ||
								!strings.Contains(string(b[r.Start:r.End]), marker) ||
								!typedIRProjectedArrayHasExactPhysicalRows(string(b[r.Start:r.End]), want) {
								t.Fatal("different actual combined physical function range")
							}
							if c != nil {
								for _, line := range typedIRPrivateCallableLocalLines(t, e, c) {
									if bytes.Count(b[r.Start:r.End], []byte(line)) != 1 {
										t.Fatal("active callable row outside source map", line)
									}
								}
							}
						}
					}
					if count != 1 {
						t.Fatal("different actual combined source owner count", count)
					}
				}
				return p.Compiler.files
			}
			plain, mapped := output(false), output(true)
			if len(mapped) != len(plain)+1 || len(mapped[typedIRRustSourceMapPath]) == 0 {
				t.Fatal("different combined map roster")
			}
			for path, raw := range plain {
				if path == typedIRRustSourceMapPath || !bytes.Equal(mapped[path], raw) {
					t.Fatal("map changed actual emitted bytes", path)
				}
			}
			want := map[string][]byte{}
			for _, path := range []string{"src/go/main.rs", "src/go_memory.rs", "src/go_callable.rs"} {
				want[path] = append([]byte(nil), plain[path]...)
				if len(want[path]) == 0 {
					t.Fatal("missing actual linked counterpart", path)
				}
			}
			checks := 0
			const module = "example.invalid/ordinary-raw-string-index"
			expected := tc.tape
			typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, strings.Count(expected, "\n"), "", &expected, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
				root, err := filepath.EvalSymlinks(t.TempDir())
				if err != nil || !filepath.IsAbs(root) {
					t.Fatal("noncanonical combined fixture", err)
				}
				inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte("module " + module + "\n\ngo 1.23\n"), filepath.Join(root, "main.go"): []byte(tc.source)}
				for path, raw := range inputs {
					if err := os.WriteFile(path, raw, 0600); err != nil {
						t.Fatal(err)
					}
				}
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs"}, verifyEmission: func(t *testing.T, generated string) {
					raw, err := os.ReadFile(filepath.Join(generated, "go2rust-manifest.json"))
					var m struct {
						Schema, Backend string
						Files           []Entry
					}
					if err != nil || json.Unmarshal(raw, &m) != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.Files) != 1 {
						t.Fatal("different actual combined linked manifest", err)
					}
					row := m.Files[0]
					if row.Go != "main.go" || row.Rust != "src/go/main.rs" || row.Package != module || row.Role != "production" || row.SHA256 != typedIRManualDigest([]byte(tc.source)) {
						t.Fatal("different actual combined linked source owner", row)
					}
					for rel, b := range want {
						file := filepath.Join(generated, filepath.FromSlash(rel))
						info, err := os.Lstat(file)
						if err != nil || !info.Mode().IsRegular() {
							t.Fatal("missing actual combined linked output", rel, err)
						}
						got, err := os.ReadFile(file)
						if err != nil || !bytes.Equal(got, b) {
							t.Fatal("changed actual combined linked output", rel, err)
						}
					}
					checks++
				}}
			})
			if checks != 2 {
				t.Fatal("actual combined linked bytes not rechecked before and after parity")
			}
		})
	}
}
