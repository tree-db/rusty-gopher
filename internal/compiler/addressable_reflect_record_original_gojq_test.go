//go:build gojq_original_argv_qualification

package compiler

import (
	"go/ast"
	"path/filepath"
	"testing"
)

func auditOriginalGoJQAddressableFlagsStorage(t *testing.T, c *Compiler, root string) {
	t.Helper()
	for _, p := range c.pkgs {
		if p.Dir != filepath.Join(root, "cli") || p.ForTest != "" {
			continue
		}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil || physical.Name() != filepath.Join(root, "cli", "flags.go") {
				continue
			}
			for _, raw := range f.Decls {
				d, _ := raw.(*ast.FuncDecl)
				if d == nil || d.Name.Name != "parseFlags" {
					continue
				}
				q := planAddressableReflectRecord(p, d)
				if q == nil || len(q.fields) != 25 || q.typ.Obj().Name() != "flagopts" ||
					q.root.Name() != "val" || len(q.inputs) != 1 {
					t.Fatal("the exact original parseFlags requires its live flagopts owner")
				}
				count := map[addressableReflectKind]int{}
				for _, f := range q.fields {
					count[f.kind]++
				}
				if count[reflectSlotBool] != 17 || count[reflectSlotIntPointer] != 1 ||
					count[reflectSlotStrings] != 1 || count[reflectSlotAnys] != 2 ||
					count[reflectSlotStringMap] != 4 {
					t.Fatalf("original field kinds were lost or copied through a fallback ABI: %v", count)
				}
				for call, input := range q.inputs {
					if c.fs.File(call.Pos()).Name() != filepath.Join(root, "cli", "cli.go") || input.local.Name() != "opts" {
						t.Fatal("the original live options cell must come from runInternal")
					}
				}
				ops := planAddressableReflectValues(q)
				if ops == nil || len(ops.metadata) != 25 {
					t.Fatal("the original finite Value/Type/Tag consumers did not stay in the actual local owner")
				}
				got := map[addressableReflectOp]int{}
				for _, op := range ops.calls {
					got[op]++
				}
				for op, want := range map[addressableReflectOp]int{
					reflectRecordPointer: 1, reflectValueString: 5, reflectAppendOne: 4,
					reflectNewInt: 1, reflectZeroElem: 1, reflectMakeMap: 1, reflectValuePut: 1,
					reflectValueSet: 6, reflectValueValid: 3, reflectTagLookup: 3,
				} {
					if got[op] != want {
						t.Fatalf("original finite reflection operation %d: got %d want %d", op, got[op], want)
					}
				}
				faults := proveAddressableReflectFaults(ops)
				if faults == nil || len(faults.checked) != len(ops.calls) {
					t.Fatal("actual options Reflections must close each Value/Type fault without simulating the parser")
				}
				read := planReadOnlyReflectPackage(p)
				whole := 0
				for _, spec := range f.Imports {
					if planJoinedReflectRecordBinding(p, f, spec, read, ops) != nil {
						whole++
					}
				}
				if whole != 1 || read == nil || len(read.imports) != 0 {
					t.Fatal("the physical original reflect binding requires both independent owners")
				}
				t.Log("ORIGINAL_GOJQ_ADDRESSABLE_FLAGS_STORAGE=untouched parseFlags; same local pointer, 25 fields, exact finite Value/Type/Tag consumers and mixed reflect qualifier; proved same-owner reflection fault guards; runtime not installed")
				return
			}
		}
	}
	t.Fatal("the pinned original CLI flags body is absent")
}
