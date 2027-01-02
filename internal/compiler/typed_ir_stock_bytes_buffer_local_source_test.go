package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTypedIROrdinaryLocalBytesBufferSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	for _, readable := range []bool{false, true} {
		layout := "default"
		if readable {
			layout = "readable"
		}
		t.Run(layout, func(t *testing.T) {
			dir := t.TempDir()
			for name, raw := range map[string]string{"go.mod": "module example.test/ordinary_bytes_buffer_zero\n\ngo 1.26.3\n", "main.go": typedIRPrivateZeroBufferFixture} {
				if e := os.WriteFile(filepath.Join(dir, name), []byte(raw), 0600); e != nil {
					t.Fatal(e)
				}
			}
			before := typedIRFlagOrdinaryTree(t, dir)
			p, e := loadTypedIR(dir, ".", "omit")
			if e != nil {
				t.Fatal(e)
			}
			p.Compiler.typedIRReadableLocals = readable
			p.Compiler.typedIRReadableModules = readable
			q, s, e := typedIRErrorsJoinPrepareOrdinary(p)
			if e != nil || q == nil || s == nil || s.bytesProvider == nil || s.bytesProvider.buffer == nil {
				t.Fatal("actual canonical zero local Buffer source owner", e)
			}
			r := s.bytesProvider.buffer
			if !r.revalidate() || len(r.slots) != 1 || len(r.sites) != 7 || !s.bytesProvider.ownsStandardImport(r.source.Type, r.owner.stock) || !q.standardUses[r.source.Type][r.owner.stock] {
				t.Fatal("different actual local Buffer storage and startup proof")
			}
			methods := map[string]int{}
			var first, second typedIRBytesBufferSite
			for _, site := range r.sites {
				methods[site.method.Name()]++
				if first.receipt == nil {
					first = site
				} else if second.receipt == nil {
					second = site
				}
			}
			if methods["Len"] != 2 || methods["String"] != 3 || methods["WriteString"] != 2 || first.receipt == nil || second.receipt == nil {
				t.Fatal("different actual complete Buffer method roster", methods)
			}
			// Copied physical call, sampled address operand, receiver place and
			// slot receipt controls use the same actual source and restore each.
			call := &r.frame.Blocks[first.invocation.block].Instrs[first.invocation.index]
			oldCallee := call.Callee
			call.Callee = 0
			refused := !r.revalidate()
			call.Callee = oldCallee
			if !refused || !r.revalidate() {
				t.Fatal("different copied Buffer call refusal/restoration")
			}
			ref := &r.frame.Blocks[first.receipt.block].Instrs[first.receipt.instructionIndex]
			oldInputs := ref.Inputs
			ref.Inputs = append([]IRValueID(nil), oldInputs...)
			ref.Inputs[0] = second.address
			refused = !r.revalidate()
			ref.Inputs = oldInputs
			if !refused || !r.revalidate() {
				t.Fatal("different copied receiver address refusal/restoration")
			}
			ix := newTypedIRStaticCallableIndex(r.bindings, r.frame, newTypedIRRecursiveMethodFileIndex(p))
			a, b := ix.positions[first.address], ix.positions[second.address]
			address := &r.frame.Blocks[a.block].Instrs[a.index]
			other := r.frame.Blocks[b.block].Instrs[b.index]
			oldPlaces := address.Places
			address.Places = append([]IRPlaceID(nil), oldPlaces...)
			address.Places[0] = other.Places[0]
			refused = !r.revalidate()
			address.Places = oldPlaces
			if !refused || !r.revalidate() {
				t.Fatal("different copied receiver place refusal/restoration")
			}
			slots := r.slots
			r.slots = map[IRSymbolID]typedIRBytesBufferSlot{}
			refused = !r.revalidate()
			r.slots = slots
			if !refused || !r.revalidate() {
				t.Fatal("different copied lexical slot refusal/restoration")
			}
			if e = emitTypedIR(p, q); e != nil {
				t.Fatal("actual ordinary local Buffer source emission", e)
			}
			actual := p.Compiler.files["src/go/main.rs"]
			if len(p.Compiler.manifest) != 1 || p.Compiler.manifest[0].Go != "main.go" ||
				bytes.Count(actual, []byte("buf.load().len() - off.load()")) != 2 ||
				bytes.Count(actual, []byte("buf.load().view(Some(off.load()), None, None).to_vec()")) != 3 ||
				bytes.Count(actual, []byte("last.store(0i8);")) != 2 ||
				bytes.Count(actual, []byte("data.extend_from_slice(&arguments.0)")) != 2 ||
				!reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("different actual local Buffer output or original source")
			}
			t.Logf("ACTUAL_ORDINARY_LOCAL_BUFFER_SOURCE layout=%s local=1 bound=7 len=2 string=3 writes=2 copied=4 bytes_startup=1 no_runtime", layout)
		})
	}
}

func TestTypedIROrdinaryLocalBytesBufferRefusesUnownedSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	const prefix = "package main\nimport \"bytes\"\n"
	for _, tc := range []struct{ name, body string }{
		{"copy-zero", "func main(){var a bytes.Buffer; b:=a; println(b.Len())}"},
		{"retained-method", "func main(){var b bytes.Buffer; f:=b.Len; println(f())}"},
		{"slice-alias", "func main(){var b bytes.Buffer; println(b.Len()); _=b.Bytes()}"},
		{"pointer-alias", "func main(){var b bytes.Buffer; p:=&b; println(p.Len())}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, raw := range map[string]string{"go.mod": "module example.test/ordinary_local_buffer_refusal\n\ngo 1.26.3\n", "main.go": prefix + tc.body + "\n"} {
				if e := os.WriteFile(filepath.Join(dir, name), []byte(raw), 0600); e != nil {
					t.Fatal(e)
				}
			}
			before := typedIRFlagOrdinaryTree(t, dir)
			p, e := loadTypedIR(dir, ".", "omit")
			if e != nil {
				t.Fatal(e)
			}
			_, _, e = typedIRErrorsJoinPrepareOrdinary(p)
			if e == nil || !strings.Contains(e.Error(), "native bytes comparison does not own stock named storage type") || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 || !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("different actual unsupported Buffer source ownership boundary", e)
			}
			t.Logf("ACTUAL_ORDINARY_LOCAL_BUFFER_REFUSAL case=%s source_only=true", tc.name)
		})
	}
}
