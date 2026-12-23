//go:build gojq_original_argv_qualification

package compiler

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"
)

// Extend the one authenticated whole original load. The tests below check
// physical typed paths; they do not execute GoJQ or any decoder failure.
func reportOriginalGoJQDecoderRole(t *testing.T, c *Compiler, p *Package, root string,
	argv *preparedBorrowedProcessArgv, open *preparedNativeCommandFiles) {
	t.Helper()
	if c == nil || p == nil || p.Type == nil || argv == nil || open == nil || open.origins == nil {
		t.Fatal("original decoder requires previously proved original argv/Reader roles")
	}
	on := func(n ast.Node, file string, line int) bool {
		if n == nil {
			return false
		}
		where := c.fs.PositionFor(n.Pos(), false)
		return where.Line == line && filepath.Clean(where.Filename) == filepath.Join(root, "cli", file)
	}
	ctor, _ := p.Type.Scope().Lookup("newInputReader").(*types.Func)
	decl := logicalDecl(p, ctor)
	if decl == nil || !on(decl, "inputs.go", 22) {
		t.Fatal("missing actual pinned File-or-Tee factory")
	}
	holder := planLiveFileOrTee(p, decl)
	if holder == nil || !on(holder.seek, "inputs.go", 24) || !on(holder.tee, "inputs.go", 29) {
		t.Fatal("the actual File-or-Tee holder lost its two original concrete paths")
	}
	field, blocked := auditLogicalDecoderField(p, ctor, holder.owner)
	if field == nil {
		t.Fatalf("original typed decoder field proof failed: %s", blocked)
	}
	if len(field.producers) != 2 || len(field.readerUses) != 3 {
		t.Fatalf("wrong original decoder factory census: producers=%d reader uses=%d",
			len(field.producers), len(field.readerUses))
	}
	if !on(field.consumer, "inputs.go", 91) || !on(field.contents, "inputs.go", 103) ||
		len(field.errorOutputs) != 1 || !on(field.errorOutputs[0].ret, "inputs.go", 104) {
		t.Fatal("the original exact live pull, contents, or tagged parse-error sites moved")
	}
	if len(field.more) != 1 || !on(field.more[0], "stream.go", 39) ||
		len(field.tokenRead) != 1 || !on(field.tokenRead[0], "stream.go", 48) {
		t.Fatal("the original same-receiver Token/More sites moved")
	}
	var decode, temporal int
	for _, s := range field.producers {
		switch s.kind {
		case liveDecoderOwnedClosure:
			if !on(s.decode, "inputs.go", 83) {
				t.Fatal("owned Decode does not map to the original closure")
			}
			decode++
		case liveDecoderTokenMethod:
			if !on(s.relay, "inputs.go", 127) {
				t.Fatal("Token route does not retain the original bound receiver")
			}
			temporal++
		}
	}
	if decode != 1 || temporal != 1 || field.errorOutputs[0].concrete.Obj().Name() != "jsonParseError" {
		t.Fatal("original concrete decoder roles or parse-error identity lost")
	}
	t.Log("ORIGINAL_GOJQ_DECODER_PRODUCERS=owned Decode, bound Token/More, same live pull and typed parse-error return; metadata only")
	in := proveLogicalDecoderReaderInputs(p, field, holder, open.origins, proveNativeCommandStdinReads(p, argv.binding))
	if in == nil || len(in.localText) != 2 || len(in.lease) != 3 || len(in.openRoute) != 1 ||
		len(in.alternates) != 5 || len(in.additionalHolders) != 1 ||
		!on(in.inherited, "cli.go", 318) || !on(in.forwarded, "cli.go", 320) {
		t.Fatal("original same-lease input, five live factories or true direct strings readers were not retained")
	}
	for c := range in.localText {
		if !on(c, "cli.go", 162) && !on(c, "cli.go", 192) {
			t.Fatal("unexpected extra original strings reader call")
		}
	}
	for c := range in.openRoute {
		if !on(c, "cli.go", 282) {
			t.Fatal("unexpected original nil-stdin File factory")
		}
	}
	for _, c := range in.additionalHolders {
		if !on(c, "inputs.go", 272) {
			t.Fatal("the shared non-JSON holder is not the genuine unmodified YAML choice")
		}
	}
	cursor := proveLiveInputCursor(p, holder, field)
	if cursor == nil || len(cursor.fileUses) != 6 ||
		!on(cursor.save, "inputs.go", 36) || !on(cursor.deferSeek, "inputs.go", 37) || !on(cursor.rewind, "inputs.go", 39) {
		t.Fatal("original same-file query/defer/rewind cursor roles were not retained")
	}
	copy := proveLiveInputBoundedCopies(p, cursor)
	if copy == nil || !on(copy.chunkCopy, "inputs.go", 45) || !on(copy.fullCopy, "inputs.go", 60) {
		t.Fatal("original limited Copy and retained raw File alternative were not both kept")
	}
	line := planLogicalDecoderLine(p, field)
	if line == nil || !on(line.address, "inputs.go", 101) || !on(line.currentRead, "inputs.go", 103) ||
		!on(line.add, "inputs.go", 108) {
		t.Fatal("original same line slot lost its address, passive post-call read, or live update")
	}
	t.Log("original GoJQ Reader/Decoder source: both numbered factories and the real Token/More receiver, five retained chooser alternatives, actual disk/borrowed/StringReader identities, immutable cursor restore and diagnostic line slots. Type-only; no native app or Rust replay.")
}
