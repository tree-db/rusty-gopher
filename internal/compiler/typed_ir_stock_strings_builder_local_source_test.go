package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTypedIROrdinaryLocalStringBuilderSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	for _, readable := range []bool{false, true} {
		layout := "default"
		if readable {
			layout = "readable"
		}
		t.Run(layout, func(t *testing.T) {
			dir := t.TempDir()
			for name, raw := range map[string]string{"go.mod": "module example.test/ordinary_strings_builder_zero\n\ngo 1.26.3\n", "main.go": typedIRPrivateZeroBuilderFixture} {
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
			if e != nil || q == nil || s == nil || s.stringBuilder == nil {
				t.Fatal("actual canonical zero local Builder source owner", e)
			}
			r := s.stringBuilder
			if !r.revalidate() || len(r.slots) != 1 || len(r.sites) != 8 || !r.owns(r.source.Type, r.stock) || !q.standardUses[r.source.Type][r.stock] {
				t.Fatal("different actual local Builder storage and startup proof")
			}
			methods := map[string]int{}
			var first, second typedIRLocalStringBuilderSite
			for _, site := range r.sites {
				methods[site.method.Name()]++
				if first.receipt == nil {
					first = site
				} else if second.receipt == nil {
					second = site
				}
			}
			if methods["Len"] != 2 || methods["String"] != 3 || methods["WriteString"] != 2 || methods["WriteByte"] != 1 || first.receipt == nil || second.receipt == nil {
				t.Fatal("different actual complete Builder method roster", methods)
			}
			// Copied physical call, sampled address operand, receiver place and
			// slot receipt controls use the same actual source and restore each.
			call := &r.frame.Blocks[first.invocation.block].Instrs[first.invocation.index]
			oldCallee := call.Callee
			call.Callee = 0
			refused := !r.revalidate()
			call.Callee = oldCallee
			if !refused || !r.revalidate() {
				t.Fatal("different copied Builder call refusal/restoration")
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
			r.slots = map[IRSymbolID]typedIRLocalStringBuilderSlot{}
			refused = !r.revalidate()
			r.slots = slots
			if !refused || !r.revalidate() {
				t.Fatal("different copied lexical slot refusal/restoration")
			}
			startup := r.startup
			r.startup = nil
			refused = !q.ownsStandardImport(r.source.Type, r.stock)
			r.startup = startup
			if !refused || !q.ownsStandardImport(r.source.Type, r.stock) {
				t.Fatal("different copied selected strings startup receipt")
			}
			if e = emitTypedIR(p, q); e != nil {
				t.Fatal("actual ordinary local Builder source emission", e)
			}
			actual := p.Compiler.files["src/go/main.rs"]
			if len(p.Compiler.manifest) != 1 || p.Compiler.manifest[0].Go != "main.go" ||
				bytes.Count(actual, []byte("buf.load().len()")) != 2 ||
				bytes.Count(actual, []byte("buf.load().to_vec()")) != 6 ||
				bytes.Count(actual, []byte("data.push(arguments.0)")) != 1 ||
				bytes.Count(actual, []byte("data.extend_from_slice(&arguments.0)")) != 2 ||
				!reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("different actual local Builder output or original source")
			}
			t.Logf("ACTUAL_ORDINARY_LOCAL_BUILDER_SOURCE layout=%s local=1 bound=8 len=2 string=3 writeString=2 writeByte=1 copied=5 strings_startup=1 no_runtime", layout)
		})
	}
}

func TestTypedIROrdinaryLocalStringBuilderRefusesUnownedSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	const prefix = "package main\nimport \"strings\"\n"
	for _, tc := range []struct{ name, body string }{
		{"copy-zero", "func main(){var a strings.Builder; b:=a; println(b.Len())}"},
		{"retained-method", "func main(){var b strings.Builder; f:=b.Len; println(f())}"},
		{"capacity", "func main(){var b strings.Builder; println(b.Len()); _=b.Cap()}"},
		{"pointer-alias", "func main(){var b strings.Builder; p:=&b; println(p.Len())}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, raw := range map[string]string{"go.mod": "module example.test/ordinary_local_builder_refusal\n\ngo 1.26.3\n", "main.go": prefix + tc.body + "\n"} {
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
			if e == nil || !strings.Contains(e.Error(), "unproved canonical local strings.Builder") || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 || !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("different actual unsupported Builder source ownership boundary", e)
			}
			t.Logf("ACTUAL_ORDINARY_LOCAL_BUILDER_REFUSAL case=%s source_only=true", tc.name)
		})
	}
}

func TestTypedIRImportOnlyStringBuilderMustBeInactive(t *testing.T) {
	p := &IRProgram{}
	q := &typedIRInterfacePlanner{program: p}
	stock := &preparedTypedIRStock{program: p, owner: q}
	q.stock = stock
	owners, err := typedIRImportOnlyKnownProviders(p, q)
	if err != nil || len(owners) != 2 || owners[0].role != "interface" || owners[0].owner != q || owners[1].role != "stock" || owners[1].owner != stock {
		t.Fatalf("different fixed capsule inactive string Builder census: %v %v", owners, err)
	}
	stock.stringBuilder = &typedIRLocalStringBuilder{}
	if owners, err = typedIRImportOnlyKnownProviders(p, q); err == nil || owners != nil ||
		!strings.Contains(err.Error(), "local strings.Builder provider is outside dependency capsule scope") {
		t.Fatalf("active ordinary local strings.Builder provider was not refused: %v %v", owners, err)
	}
}
