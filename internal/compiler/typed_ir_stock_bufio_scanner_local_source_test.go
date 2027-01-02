package compiler

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTypedIROrdinaryLocalScannerLinesSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	for _, readable := range []bool{false, true} {
		layout := "default"
		if readable {
			layout = "readable"
		}
		t.Run(layout, func(t *testing.T) {
			dir := t.TempDir()
			for name, raw := range map[string]string{"go.mod": "module example.test/ordinary_bufio_scanner_lines\n\ngo 1.26.3\n", "main.go": typedIRPrivateScannerLinesFixture} {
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
			if e != nil || q == nil || s == nil || s.scanner == nil {
				t.Fatal("actual canonical local finite Scanner source owner", e)
			}
			r := s.scanner
			if !r.revalidate() || len(r.sites) != 3 || !q.ownsStandardImport(r.source.Type, r.stock) || s.ioStartup == nil || r.startup == nil || r.reader == nil {
				t.Fatal("different real Scanner source and startup receipt")
			}
			methods := map[string]int{}
			var first typedIRLocalScannerMethod
			for _, site := range r.sites {
				methods[site.method.Name()]++
				if first.receipt == nil {
					first = site
				}
			}
			if methods["Scan"] != 1 || methods["Text"] != 1 || methods["Err"] != 1 || first.receipt == nil {
				t.Fatal("different actual finite Scanner call roster", methods)
			}
			call := &r.frame.Blocks[first.position.block].Instrs[first.position.index]
			oldCallee := call.Callee
			call.Callee = 0
			bad := !r.revalidate()
			call.Callee = oldCallee
			if !bad || !r.revalidate() {
				t.Fatal("different copied bound scanner callable proof")
			}
			ix := newTypedIRStaticCallableIndex(r.owner.bindings, r.frame, newTypedIRRecursiveMethodFileIndex(p))
			loc := ix.positions[r.box]
			box := &r.frame.Blocks[loc.block].Instrs[loc.index]
			oldInputs := box.Inputs
			box.Inputs = append([]IRValueID(nil), oldInputs...)
			box.Inputs[0] = 0
			bad = !r.revalidate()
			box.Inputs = oldInputs
			if !bad || !r.revalidate() {
				t.Fatal("different copied Reader interface operand proof")
			}
			st := &r.frame.Blocks[r.store.block].Instrs[r.store.index]
			oldInputs = st.Inputs
			st.Inputs = append([]IRValueID(nil), oldInputs...)
			st.Inputs[0] = 0
			bad = !r.revalidate()
			st.Inputs = oldInputs
			if !bad || !r.revalidate() {
				t.Fatal("different copied Scanner store proof")
			}
			startup := r.startup
			r.startup = nil
			bad = !q.ownsStandardImport(r.source.Type, r.stock)
			r.startup = startup
			if !bad || !q.ownsStandardImport(r.source.Type, r.stock) {
				t.Fatal("different copied selected startup receipt")
			}
			if e = emitTypedIR(p, q); e != nil {
				t.Fatal("actual ordinary local Scanner source emission", e)
			}
			out := string(p.Compiler.files["src/go/main.rs"])
			if len(p.Compiler.manifest) != 1 || p.Compiler.manifest[0].Go != "main.go" || strings.Count(out, "let input = ") < 2 || strings.Count(out, "remaining.iter().position(|b| *b == b'\\n')") != 1 || strings.Count(out, "remaining[..token_end].to_vec()") != 1 || !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("different actual finite Scanner emitted source/original")
			}
			t.Logf("ACTUAL_ORDINARY_LOCAL_SCANNER_SOURCE layout=%s constructors=2 box=1 methods=3 copied=4 startup=1 no_runtime", layout)
		})
	}
}
func TestTypedIROrdinaryLocalScannerRefusesUnownedSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	const prefix = "package main\nimport (\"bufio\";\"strings\")\n"
	for _, tc := range []struct{ name, body string }{
		{"nonconstant", "func main(){text:=\"a\";s:=bufio.NewScanner(strings.NewReader(text));println(s.Scan())}"},
		{"alias", "func main(){s:=bufio.NewScanner(strings.NewReader(\"a\"));alias:=s;println(alias.Scan())}"},
		{"retained-method", "func main(){s:=bufio.NewScanner(strings.NewReader(\"a\"));f:=s.Scan;println(f())}"},
		{"alternate-split", "func main(){s:=bufio.NewScanner(strings.NewReader(\"a b\"));s.Split(bufio.ScanWords);println(s.Scan())}"},
		{"sentinel-observer", "func main(){s:=bufio.NewScanner(strings.NewReader(\"a\"));println(s.Scan(),bufio.ErrTooLong==nil)}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, raw := range map[string]string{"main.go": prefix + tc.body + "\n", "go.mod": "module example.test/ordinary_scanner_refusal\n\ngo 1.26.3\n"} {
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
			if e == nil || !strings.Contains(e.Error(), "unproved canonical local finite bufio.Scanner") || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 || !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("different actual unsupported ordinary finite Scanner boundary", e)
			}
			t.Logf("ACTUAL_ORDINARY_LOCAL_SCANNER_REFUSAL case=%s source_only=true", tc.name)
		})
	}
}
func TestTypedIRImportOnlyScannerMustBeInactive(t *testing.T) {
	p := &IRProgram{}
	q := &typedIRInterfacePlanner{program: p}
	s := &preparedTypedIRStock{program: p, owner: q}
	q.stock = s
	owners, e := typedIRImportOnlyKnownProviders(p, q)
	if e != nil || len(owners) != 2 || owners[0].owner != q || owners[1].owner != s {
		t.Fatal("different fixed capsule inactive Scanner census", e)
	}
	s.scanner = &typedIRLocalScanner{}
	if owners, e = typedIRImportOnlyKnownProviders(p, q); e == nil || owners != nil || !strings.Contains(e.Error(), "finite local Scanner provider is outside dependency capsule scope") {
		t.Fatal("active local Scanner acquired capsule scope", e)
	}
}
