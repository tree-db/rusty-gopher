package compiler

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTypedIROrdinaryLexicalPathJoinSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	for _, readable := range []bool{false, true} {
		layout := "default"
		if readable {
			layout = "readable"
		}
		t.Run(layout, func(t *testing.T) {
			dir := t.TempDir()
			for name, raw := range map[string]string{"go.mod": "module example.test/ordinary_path_join\n\ngo 1.26.3\n", "main.go": typedIRPrivatePathJoinFixture} {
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
			if e != nil || q == nil || s == nil || s.pathJoin == nil {
				t.Fatal("actual canonical lexical path source owner", e)
			}
			r := s.pathJoin
			if len(r.sites) != 6 || r.revalidate() != nil || !q.ownsStandardImport(r.source.Type, r.stock) {
				t.Fatal("different actual lexical source receipt")
			}
			var spread *typedIRPathJoinSite
			packs, zero := 0, 0
			for j := range r.sites {
				site := &r.sites[j]
				if site.instruction.Ellipsis {
					spread = site
				} else if len(site.call.Args) == 0 {
					zero++
				} else {
					packs++
				}
			}
			if spread == nil || packs != 4 || zero != 1 {
				t.Fatal("different actual variadic geometry")
			}
			call := &spread.frame.Blocks[spread.block].Instrs[spread.index]
			call.Ellipsis = false
			bad := r.revalidate() != nil
			call.Ellipsis = true
			if !bad || r.revalidate() != nil {
				t.Fatal("different copied variadic role")
			}
			old := call.Inputs
			call.Inputs = []IRValueID{0}
			bad = r.revalidate() != nil
			call.Inputs = old
			if !bad || r.revalidate() != nil {
				t.Fatal("different copied physical operand")
			}
			original := r.source.typedIRStockOriginalCalls
			r.source.typedIRStockOriginalCalls = nil
			bad = r.revalidate() != nil
			r.source.typedIRStockOriginalCalls = original
			if !bad || r.revalidate() != nil {
				t.Fatal("different copied original source owner")
			}
			startup := r.startup
			r.startup = nil
			bad = !q.ownsStandardImport(r.source.Type, r.stock)
			r.startup = startup
			if !bad || !q.ownsStandardImport(r.source.Type, r.stock) {
				t.Fatal("different copied lexical startup owner")
			}
			sites := r.sites
			r.sites = sites[:len(sites)-1]
			bad = r.revalidate() != nil
			r.sites = sites
			if !bad || r.revalidate() != nil {
				t.Fatal("different copied lexical site census")
			}
			if e = emitTypedIR(p, q); e != nil {
				t.Fatal("actual ordinary lexical path source emission", e)
			}
			out := string(p.Compiler.files["src/go/main.rs"])
			if len(p.Compiler.manifest) != 1 || p.Compiler.manifest[0].Go != "main.go" || strings.Count(out, "let mut __rg_segments:Vec<&[u8]>") != 6 || strings.Count(out, "__rg_raw.split(") != 6 || !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("different actual lexical emitted counterpart")
			}
			t.Logf("ACTUAL_LEXICAL_PATH_JOIN_SOURCE layout=%s joins=6 spread=1 packs=4 nil=1 copied=5 startup=1 no_runtime", layout)
		})
	}
}
func TestTypedIROrdinaryLexicalPathJoinRefusesUnownedSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	const prefix = "package main\nimport \"path\"\n"
	for _, tc := range []struct{ name, body string }{
		{"sentinel", "func main(){println(path.Join(\"a\",\"b\"));println(path.ErrBadPattern==nil)}"},
		{"retained", "func main(){println(path.Join(\"a\"));f:=path.Join;println(f(\"b\"))}"},
		{"other-operation", "func main(){println(path.Join(\"a\"));println(path.Clean(\"b\"))}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, raw := range map[string]string{"main.go": prefix + tc.body + "\n", "go.mod": "module example.test/ordinary_path_refusal\n\ngo 1.26.3\n"} {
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
			if e == nil || !strings.Contains(e.Error(), "unproved ordinary lexical path.Join") || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 || !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("different actual lexical source refusal", e)
			}
			t.Logf("ACTUAL_LEXICAL_PATH_JOIN_REFUSAL case=%s source_only=true", tc.name)
		})
	}
}
func TestTypedIRImportOnlyPathJoinMustBeInactive(t *testing.T) {
	p := &IRProgram{}
	q := &typedIRInterfacePlanner{program: p}
	s := &preparedTypedIRStock{program: p, owner: q}
	q.stock = s
	owners, e := typedIRImportOnlyKnownProviders(p, q)
	if e != nil || len(owners) != 2 || owners[0].owner != q || owners[1].owner != s {
		t.Fatal("different fixed capsule inactive lexical census", e)
	}
	s.pathJoin = &typedIRPathJoinProvider{}
	if owners, e = typedIRImportOnlyKnownProviders(p, q); e == nil || owners != nil || !strings.Contains(e.Error(), "actual lexical path.Join provider is outside dependency capsule scope") {
		t.Fatal("active lexical path acquired capsule scope", e)
	}
	s.pathJoin = nil
	s.unicodePure = &typedIRUnicodeProvider{}
	if owners, e = typedIRImportOnlyKnownProviders(p, q); e == nil || owners != nil || !strings.Contains(e.Error(), "actual stock Unicode provider is outside dependency capsule scope") {
		t.Fatal("nonnil Unicode provider acquired fixed capsule scope", e)
	}
}
