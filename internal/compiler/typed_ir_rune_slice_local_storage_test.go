package compiler

import (
	"bytes"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func typedIRLocalRuneSample(t *testing.T, p *IRProgram) (*IRFunction, IRInstr) {
	t.Helper()
	var frame *IRFunction
	var conversion IRInstr
	for _, f := range p.Functions {
		if f == nil {
			t.Fatal("missing actual generated frame")
		}
		for _, block := range f.Blocks[1:] {
			for _, op := range block.Instrs {
				if op.Op != IRConvert || len(op.Results) != 1 || len(op.Inputs) != 1 || !typedIRProcessIdentical(typedIRNoGrowthValueType(p, f, op.Inputs[0]), types.Typ[types.String]) ||
					!typedIRProcessIdentical(typedIRNoGrowthValueType(p, f, op.Results[0]), types.NewSlice(types.Typ[types.Int32])) {
					continue
				}
				if frame != nil {
					t.Fatal("different actual unique conversion roster")
				}
				frame, conversion = f, op
			}
		}
	}
	if frame == nil {
		t.Fatal("missing actual checked rune conversion")
	}
	return frame, conversion
}
func TestTypedIRPrivateRuneLocalMutableSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	const neutral = `package main
func rewrite(s string)string{
 r:=[]rune(s)
 if len(r)>1{r[0],r[len(r)-1]=r[len(r)-1],r[0]}
 return string(r)
}
func main(){println(rewrite("λ世界"))}
`
	cases := []struct {
		name, source string
		want         bool
	}{
		{"mutable", neutral, true},
		{"cap", `package main
func rewrite(s string)string{r:=[]rune(s);println(cap(r));return string(r)}
func main(){println(rewrite("abc"))}`, false},
		{"alias", `package main
func rewrite(s string)string{r:=[]rune(s);q:=r;return string(q)}
func main(){println(rewrite("abc"))}`, false},
		{"escape", `package main
func rewrite(s string)[]rune{r:=[]rune(s);return r}
func main(){println(len(rewrite("abc")))}`, false},
		{"view", `package main
func rewrite(s string)string{r:=[]rune(s);return string(r[:])}
func main(){println(rewrite("abc"))}`, false},
		{"append", `package main
func rewrite(s string)string{r:=[]rune(s);r=append(r,'x');return string(r)}
func main(){println(rewrite("abc"))}`, false},
		{"address", `package main
func rewrite(s string)string{r:=[]rune(s);if len(r)>0{p:=&r[0];*p='x'};return string(r)}
func main(){println(rewrite("abc"))}`, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			layouts := []string{"default", "readable"}
			if !c.want {
				layouts = []string{"default"}
			}
			for _, layout := range layouts {
				t.Run(layout, func(t *testing.T) {
					dir := t.TempDir()
					for n, s := range map[string]string{"go.mod": "module example.test/rune_local_geometry\n\ngo 1.26.3\n", "main.go": c.source} {
						if e := os.WriteFile(filepath.Join(dir, n), []byte(s), 0600); e != nil {
							t.Fatal(e)
						}
					}
					before := typedIRFlagOrdinaryTree(t, dir)
					defer func() {
						if !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
							t.Fatal("different actual untouched source")
						}
					}()
					p, e := loadTypedIR(dir, ".", "omit")
					if e != nil {
						t.Fatal(e)
					}
					p.Compiler.typedIRReadableLocals = layout == "readable"
					p.Compiler.typedIRReadableModules = layout == "readable"
					if !c.want {
						b, e := prepareTypedIRReachableFunctions(p)
						if e != nil || b == nil {
							t.Fatal("actual checked graph", e)
						}
						if e = lowerTypedIRInstances(p, b); e != nil {
							t.Fatal("actual lowering", e)
						}
						f, i := typedIRLocalRuneSample(t, p)
						if typedIRLocalRuneSliceSlotProof(p, b, f, i) {
							t.Fatal("unexpected capacity-blind local authority", c.name)
						}
						t.Log("ACTUAL_LOCAL_RUNE_REFUSAL", c.name)
						return
					}
					q, _, e := typedIRErrorsJoinPrepareOrdinary(p)
					if e != nil || q == nil || q.familyBindings == nil {
						t.Fatal("actual ordinary preparation", e)
					}
					f, i := typedIRLocalRuneSample(t, p)
					b := q.familyBindings
					if !typedIRLocalRuneSliceSlotProof(p, b, f, i) {
						t.Fatal("missing actual local rune source and physical authority")
					}
					copied := 0
					for _, block := range f.Blocks[1:] {
						for j, op := range block.Instrs {
							if op.Op != IRStore || len(op.Inputs) != 1 || op.Inputs[0] != i.Results[0] {
								continue
							}
							old := block.Instrs[j]
							bad := old
							bad.Inputs = []IRValueID{0}
							block.Instrs[j] = bad
							got := typedIRLocalRuneSliceSlotProof(p, b, f, i)
							block.Instrs[j] = old
							if got || !typedIRLocalRuneSliceSlotProof(p, b, f, i) {
								t.Fatal("different copied descriptor store refusal")
							}
							copied++
						}
					}
					for j := 1; j < len(f.Places); j++ {
						if f.Places[j].Kind != IRPlaceIndex {
							continue
						}
						old := f.Places[j]
						f.Places[j].Parent = 1
						got := typedIRLocalRuneSliceSlotProof(p, b, f, i)
						f.Places[j] = old
						if got || !typedIRLocalRuneSliceSlotProof(p, b, f, i) {
							t.Fatal("different copied index projection refusal")
						}
						copied++
						break
					}
					if copied != 2 {
						t.Fatal("different copied control census", copied)
					}
					if e = emitTypedIR(p, q); e != nil {
						t.Fatal("actual local rune source emission", e)
					}
					if len(p.Compiler.manifest) != 1 {
						t.Fatal("different emitted counterpart count")
					}
					raw := p.Compiler.files[p.Compiler.manifest[0].Rust]
					if bytes.Count(raw, []byte("crate::go_string_range::StringRange::new(")) != 1 || bytes.Count(raw, []byte("let __rg_runes = &(")) != 1 {
						t.Fatal("different rune conversion occurrence")
					}
					t.Logf("ACTUAL_LOCAL_RUNE_SOURCE %s copied=%d", layout, copied)
				})
			}
		})
	}
}
