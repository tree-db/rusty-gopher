//go:build gojq_original_argv_qualification

package compiler

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"
)

// Called by the existing pinned GoJQ load. This checks original AST and
// producer custody only; it neither installs the native provider nor emits
// a Rust application and never treats the limited Writer as Buffer/Builder.
func reportOriginalGoJQBigIntScratchConsumers(t *testing.T, c *Compiler, root string) {
	t.Helper()
	core := c.pkgs["github.com/itchyny/gojq"]
	cli := c.pkgs["github.com/itchyny/gojq/cli"]
	if core == nil || cli == nil || core.Type == nil || cli.Type == nil {
		t.Fatal("complete unchanged command graph lacks core or CLI encoder package")
	}
	decl, _ := core.Type.Scope().Lookup("encoder").(*types.TypeName)
	if decl == nil {
		t.Fatal("unchanged core encoder declaration missing")
	}
	owner, _ := types.Unalias(decl.Type()).(*types.Named)
	writer := planClosedEncoderWriter(core, owner)
	if writer == nil || writer.local == nil || len(writer.boxes) != 4 || len(writer.calls) != 30 {
		t.Fatal("unchanged core encoder did not certify its complete Writer-family and call roster")
	}
	families := map[encoderWriterFamily]int{}
	for _, b := range writer.boxes {
		families[b.family]++
	}
	if families[encoderWriterBuffer] != 1 || families[encoderWriterBuilder] != 2 || families[encoderWriterLocal] != 1 {
		t.Fatalf("unexpected unchanged core Writer producer families: %v", families)
	}
	proposed := proposeNativeBigIntShapes([]*Package{core, cli})
	if len(proposed.scratch) != 2 || len(proposed.consumers) != 2 {
		t.Fatalf("whole original command should supply exactly two direct scratch Append consumers; saw %d and %d",
			len(proposed.scratch), len(proposed.consumers))
	}
	seen := map[*Package]bool{}
	for inner, use := range proposed.consumers {
		candidate := proposed.calls[inner]
		p := candidate.pkg
		if p == nil || seen[p] || candidate.provider == nil || candidate.provider.Path() != stockBigIntPath ||
			candidate.target == nil || candidate.target.Name() != "Append" || use.appendSite != proposed.scratch[inner] ||
			ast.Unparen(use.call.Args[0]) != inner {
			t.Fatal("original scratch consumer lost its exact native Int method, role or first argument")
		}
		seen[p] = true
		physical := c.fs.PositionFor(inner.Pos(), false)
		rel, err := filepath.Rel(root, physical.Filename)
		if err != nil {
			t.Fatal(err)
		}
		switch p {
		case core:
			call, found := writer.calls[use.call]
			if rel != "encoder.go" || physical.Line != 64 || !found ||
				use.writerField != writer.writer || use.scratch != writer.scratch || use.trailingBytes != nil ||
				call.field != ast.Unparen(use.selector.X) || call.method != use.method || use.method.Name() != "Write" {
				t.Fatal("original core Int.Append no longer joins the exact live Writer field and array view")
			}
		case cli:
			if rel != "cli/encoder.go" || physical.Line != 58 || use.writerField != nil ||
				use.trailingBytes != cli.Type.Scope().Lookup("numberColor") || use.method.Name() != "write" {
				t.Fatal("original CLI Int.Append no longer joins its local method and original trailing color header")
			}
		default:
			t.Fatal("unexpected production owner of the original scratch Append")
		}
	}
	if !seen[core] || !seen[cli] {
		t.Fatal("both physical original encoder roles must be present")
	}
	t.Log("ORIGINAL_GOJQ_BIG_INT_SCRATCH core=encoder.go:64(writer-before-append,3-families,30-writer-sites) cli=cli/encoder.go:58(owner-before-append-before-color) typed-only")
}
