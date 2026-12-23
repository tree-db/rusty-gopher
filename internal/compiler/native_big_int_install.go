package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"os"
	"path/filepath"
)

type preparedNativeBigIntProgram struct {
	program     *nativeBigIntProgram
	shapes      *nativeBigIntShapes
	goRoot      string
	writerShape *closedEncoderWriterPlan
}

// Prepare only from a trusted, already selected Go toolchain and a call set
// approved by the complete caller-owned scope analysis. Proposing a shape
// does not establish its ownership, order or native interface activation.
func (c *Compiler) prepareNativeBigIntProgram(order []*Package, shapes *nativeBigIntShapes,
	approved map[*ast.CallExpr]nativeBigIntCallProof, goRoot string) *preparedNativeBigIntProgram {
	if shapes == nil || !filepath.IsAbs(goRoot) || c.rustLayout != nil || c.stdlibCallAudit != nil {
		return nil
	}
	for call, fact := range approved {
		if shape, ok := shapes.calls[call]; !ok || shape != fact {
			return nil
		}
		if shapes.scratch[call] != nil &&
			(c.heapProfileName != heapMode || c.heapGoRoot != goRoot || c.heapClasses == "") {
			return nil
		}
	}
	program := checkNativeBigIntProgram(c, order, approved)
	if program == nil {
		return nil
	}
	for source, want := range nativeBigIntGoSources {
		raw, err := os.ReadFile(filepath.Join(goRoot, "src", filepath.FromSlash(source)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != want {
			return nil
		}
	}
	return &preparedNativeBigIntProgram{program: program, shapes: shapes, goRoot: goRoot}
}

// The pure local sink proof can run before the separate Preview proof. At
// phase commit, the compiler must present the completed D ticket for the exact
// same checked Writer shape, or refuse the entire application transaction.
func (p *preparedNativeBigIntProgram) matchesOwnedWriter(w *closedEncoderWriterEmission) bool {
	if p == nil || p.program == nil {
		return false
	}
	if p.writerShape == nil {
		return true
	}
	return w != nil && w.owners == p.writerShape && w.owners.owner != nil &&
		w.p != nil && w.p.Type == w.owners.owner.Obj().Pkg() && w.preview != nil &&
		w.panics.complete() && w.panics.owners == w.owners && w.panics.preview == w.preview
}

// No checks or I/O here. Install together with the already prepared E payload
// and only after F/D's final fallible phase, including matchesOwnedWriter.
func (c *Compiler) commitNativeBigIntProgram(p *preparedNativeBigIntProgram) {
	if p == nil {
		return
	}
	c.nativeBigInt, c.nativeBigIntShapes, c.nativeBigIntGoRoot = p.program, p.shapes, p.goRoot
}

var nativeBigIntGoSources = map[string]string{
	"math/big/int.go":     "7689a5447c12d8c4cb350697cd7cdb4c827b3bdd3f0fb875441588cde3b18676",
	"math/big/intconv.go": "facceb8aaa8f8741637847f7d5d418980dfaa1f485bc6e74d5d11dc2182468d9",
	"math/big/nat.go":     "9d2cffd653f28a983014397ad220867c49a0a31f14aca30ff0a653638c15b955",
	"math/big/natconv.go": "a5ba99ff1e8e0fee8ff50958a0360ad0516eee7b7208d965e10f9b99e0289820",
	"runtime/slice.go":   "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
}
