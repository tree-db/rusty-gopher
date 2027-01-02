package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

const typedIRArchiveFileFprintfEnvelopeMain = `package main

import (
 "fmt"
 "io"
 proc "os"
 "example.test/middle"
)

type relay struct {
 sink io.Writer
 feed io.Reader
 fault io.Writer
}

func initial(r io.Reader) int {
 var b [1]byte
 n, e := r.Read(b[:])
 if e == io.EOF { return 0 }
 if e != nil || n != 1 { return 12 }
 return 3
}
func marker(w io.Writer) { _, _ = w.Write([]byte("after\n")) }
func (p *relay) run() int {
 code := initial(p.feed)
 fmt.Fprintf(p.sink, "%s=%d\n", "value", 7)
 func() { marker(p.fault) }()
 return code
}
func main() {
 code := (&relay{fault: proc.Stderr, feed: proc.Stdin, sink: proc.Stdout}).run()
 code = middle.Adjust(code)
 proc.Exit(code)
}
`
const typedIRArchiveFileFprintfEnvelopeBase = `package base

func Step(n int) int { return n + 1 }
`
const typedIRArchiveFileFprintfEnvelopeMiddle = `package middle

import "example.test/base"

func Adjust(n int) int { return base.Step(n) }
`
const typedIRArchiveFileFprintfEnvelopeMainB = `package main

import (
 format "fmt"
 "io"
 host "os"
 adjust "example.test/middle"
)

type endpoint struct {
 warnings io.Writer
 transmit io.Writer
 receive io.Reader
}

func ready(r io.Reader) int {
 var one [1]byte
 n, e := r.Read(one[:])
 if e == io.EOF { return 0 }
 if e != nil || n != 1 { return 14 }
 return 5
}
func before(w io.Writer) { _, _ = w.Write([]byte("start\n")) }
func (p *endpoint) drive() int {
 code := ready(p.receive)
 before(p.transmit)
 func() { format.Fprintf(p.warnings, "%d:%s\n", 8, "report") }()
 return code
}
func main() {
 code := (&endpoint{receive: host.Stdin, transmit: host.Stdout, warnings: host.Stderr}).drive()
 code = adjust.Shift(code)
 host.Exit(code)
}
`
const typedIRArchiveFileFprintfEnvelopeBaseB = `package base

func Move(n, k int) int { return n + k }
`
const typedIRArchiveFileFprintfEnvelopeMiddleB = `package middle

import "example.test/base"

func Shift(n int) int { return base.Move(n, 02) }
`

// Source/physical only. The new observer must not install an inventory
// planner provider, mutate stock uses, grant archive startup or emit.
func typedIRArchiveFileFprintfEnvelopeSource(t *testing.T, v archiveTestVariation) (*IRProgram, *typedIRInheritedFileSourceReceipt, *types.Package) {
	t.Helper()
	archiveTestProfile(t)
	app := archiveTestMakeFixture(t, v)
	p, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
	if err != nil || p == nil || p.archiveSource == nil {
		t.Fatal("actual locked source", err)
	}
	b, err := prepareTypedIRReachableFunctions(p)
	if err != nil {
		t.Fatal("actual source graph", err)
	}
	if err = lowerTypedIRInstances(p, b); err != nil {
		t.Fatal("actual source lower", err)
	}
	g, err := typedIRInheritedCarrierGeometry(p, b)
	if err != nil || g == nil {
		t.Fatal("actual archived retained geometry", err)
	}
	o, err := authenticateTypedIRInheritedFileSource(p, b, g)
	if err != nil || o == nil {
		t.Fatal("actual canonical File source receipt", err)
	}
	q := newTypedIRInterfacePlanner(p)
	q.familyBindings = b
	fmtPkg, err := q.actualStockPackage("fmt")
	if err != nil || fmtPkg == nil || q.inheritedFile != nil || q.processStreams != nil || q.stock != nil || len(q.standardUses) != 0 {
		t.Fatal("different non-granting source planner", err)
	}
	return p, o, fmtPkg
}

func TestTypedIRArchivedFileFprintfEnvelopeSourceAndPhysicalInverse(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	for _, v := range []struct{ name, main, base, middle string }{
		{"separate-writer", typedIRArchiveFileFprintfEnvelopeMain, typedIRArchiveFileFprintfEnvelopeBase, typedIRArchiveFileFprintfEnvelopeMiddle},
		{"captured-opposite-writer", typedIRArchiveFileFprintfEnvelopeMainB, typedIRArchiveFileFprintfEnvelopeBaseB, typedIRArchiveFileFprintfEnvelopeMiddleB},
	} {
		t.Run(v.name, func(t *testing.T) {
			p, o, pkg := typedIRArchiveFileFprintfEnvelopeSource(t, archiveTestVariation{main: v.main, base: v.base, middle: v.middle})
			r, e := observeTypedIRArchivedFileFprintfEnvelope(o, pkg)
			if e != nil || r == nil || r.self != r || r.entry != p.Function(p.Entry).Package || r.entrySource != o.geometry.source ||
				len(r.sources) != 3 || len(r.donors) != 2 || len(r.bodies) != 2 || len(r.iterDue) != 1 || r.iterDue[0] != r.entry ||
				r.iterRank < 0 || r.osRank <= r.iterRank || r.revalidate() != nil || len(p.Compiler.files) != 0 {
				t.Fatal("different actual non-granting archive source/body receipt", e)
			}
			// Positive gates rejoin real selected source, not fixture names.
			var donor *IRFunction
			var binary, load int = -1, -1
			for _, row := range r.bodies {
				for j, op := range row.function.Blocks[1].Instrs {
					if op.Op == IRBinary && op.Token == token.ADD {
						if donor != nil {
							t.Fatal("ambiguous donor operator")
						}
						donor = row.function
						binary = j
					}
				}
			}
			if donor == nil || binary < 0 {
				t.Fatal("missing actual entered scalar donor binary")
			}
			for j, op := range donor.Blocks[1].Instrs {
				if op.Op == IRLoad && len(op.Places) == 1 && donor.Places[op.Places[0]].Symbol == donor.Params[0] {
					load = j
					break
				}
			}
			if load < 0 {
				t.Fatal("missing actual donor formal load")
			}
			restore := func() {
				t.Helper()
				if err := r.revalidate(); err != nil {
					t.Fatal("original exact archive proof did not restore", err)
				}
			}
			reject := func(label string, checkGeneric bool, mutate func() func()) {
				t.Helper()
				undo := mutate()
				// Read actual generic verifier before restoring. Same-type copied
				// rows cannot be mistaken for the original source/physical receipt.
				generic := verifyTypedIR(p)
				fresh, bad := observeTypedIRArchivedFileFprintfEnvelope(o, pkg)
				inverse := r.revalidate()
				undo()
				if checkGeneric && generic != nil {
					t.Fatal("copied control did not preserve generic structure", label, generic)
				}
				if bad == nil || fresh != nil || inverse == nil {
					t.Fatal("copied source/body acquired archived envelope", label, bad, inverse)
				}
				restore()
			}
			reject("same-type ADD to QUO", true, func() func() {
				op := &donor.Blocks[1].Instrs[binary]
				old := op.Token
				op.Token = token.QUO
				return func() { op.Token = old }
			})
			reject("copied same-type operand order", true, func() func() {
				op := &donor.Blocks[1].Instrs[binary]
				x, z := op.Inputs[0], op.Inputs[1]
				op.Inputs[0], op.Inputs[1] = z, x
				return func() { op.Inputs[0], op.Inputs[1] = x, z }
			})
			// Mutable checked AST tokens/roles also lack authority unless they
			// still bind their original physical bytes.
			var expr *ast.BinaryExpr
			ast.Inspect(donor.Body, func(n ast.Node) bool {
				if x, ok := n.(*ast.BinaryExpr); ok {
					expr = x
					return false
				}
				return true
			})
			if expr == nil {
				t.Fatal("missing actual donor binary source")
			}
			reject("copied checked AST operator", false, func() func() { old := expr.Op; expr.Op = token.QUO; return func() { expr.Op = old } })
			var literal *ast.BasicLit
			for _, row := range r.donors {
				ast.Inspect(row.decl.Body, func(n ast.Node) bool {
					if x, ok := n.(*ast.BasicLit); ok && x.Kind == token.INT {
						literal = x
						return false
					}
					return true
				})
			}
			if literal == nil {
				t.Fatal("missing actual donor literal source")
			}
			reject("copied checked AST literal spelling", false, func() func() { old := literal.Value; literal.Value = "9"; return func() { literal.Value = old } })
			if len(donor.Params) == 2 {
				// Coordinated copied AST + Types + actual IRConst/Span still must
				// not treat a physical whole token 02 as its shorter prefix 0.
				var actualLit *ast.BasicLit
				var actualOwner *Package
				var actualBody *IRFunction
				for _, d := range r.donors {
					ast.Inspect(d.decl.Body, func(n ast.Node) bool {
						if x, ok := n.(*ast.BasicLit); ok && x.Value == "02" {
							actualLit = x
							actualOwner = d.owner
						}
						return true
					})
				}
				if actualLit == nil || actualOwner == nil {
					t.Fatal("missing physical 02 donor literal")
				}
				priorSpan := p.SpanNode(actualLit)
				index := -1
				for _, row := range r.bodies {
					for j, op := range row.function.Blocks[1].Instrs {
						if op.Op == IRConst && op.Span == priorSpan {
							actualBody = row.function
							index = j
						}
					}
				}
				if actualBody == nil || index < 0 {
					t.Fatal("missing actual physical donor literal row")
				}
				reject("coordinated copied literal prefix", false, func() func() {
					oldText := actualLit.Value
					oldTV := actualOwner.Info.Types[actualLit]
					tv := oldTV
					tv.Value = constant.MakeInt64(0)
					oldRow := actualBody.Blocks[1].Instrs[index]
					oldValue := actualBody.Values[oldRow.Results[0]]
					actualLit.Value = "0"
					actualOwner.Info.Types[actualLit] = tv
					row := &actualBody.Blocks[1].Instrs[index]
					row.Constant = tv.Value
					row.Span = p.SpanNode(actualLit)
					actualBody.Values[oldRow.Results[0]].Span = row.Span
					return func() {
						actualLit.Value = oldText
						actualOwner.Info.Types[actualLit] = oldTV
						actualBody.Blocks[1].Instrs[index] = oldRow
						actualBody.Values[oldRow.Results[0]] = oldValue
					}
				})
			}
			if len(donor.Params) == 2 {
				reject("copied different same-type formal place", true, func() func() {
					pid := donor.Blocks[1].Instrs[load].Places[0]
					place := &donor.Places[pid]
					old := place.Symbol
					place.Symbol = donor.Params[1]
					return func() { place.Symbol = old }
				})
			}
			reject("copied different return value", true, func() func() {
				term := &donor.Blocks[1].Term
				old := term.Inputs[0]
				term.Inputs[0] = donor.Blocks[1].Instrs[load].Results[0]
				return func() { term.Inputs[0] = old }
			})
			reject("copied looping CFG", false, func() func() {
				block := &donor.Blocks[1]
				old := block.Term
				block.Term = IRTerminator{Kind: IRJump, Targets: []IRBlockID{donor.Entry}, Span: old.Span}
				return func() { block.Term = old }
			})
			// A copied self receipt or alternate actual entry/rank cannot be
			// installed even when all scalar source operations remain intact.
			cloned := *r
			if cloned.revalidate() == nil {
				t.Fatal("copied source envelope acquired identity")
			}
			oldEntry := r.entry
			r.entry = r.sources[0].id
			if r.entry == oldEntry {
				r.entry = r.sources[1].id
			}
			bad := r.revalidate()
			r.entry = oldEntry
			if bad == nil {
				t.Fatal("copied different actual source entry acquired authority")
			}
			oldRank := r.osRank
			r.osRank = r.iterRank
			bad = r.revalidate()
			r.osRank = oldRank
			if bad == nil {
				t.Fatal("copied native rank acquired source envelope")
			}
			restore()
		})
	}
}

func TestTypedIRArchivedFileFprintfEnvelopeSourceRefusals(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	for _, row := range []struct{ name, base string }{
		{"same-closure-blank-os", strings.Replace(typedIRArchiveFileFprintfEnvelopeBase, "package base", "package base\nimport _ \"os\"", 1)},
		{"donor-explicit-init", typedIRArchiveFileFprintfEnvelopeBase + "\nfunc init(){}\n"},
		{"donor-global", typedIRArchiveFileFprintfEnvelopeBase + "\nvar hidden int\n"},
		{"donor-direct-io", strings.Replace(typedIRArchiveFileFprintfEnvelopeBase, "package base", "package base\nimport _ \"io\"", 1)},
		{"donor-source-division", strings.Replace(typedIRArchiveFileFprintfEnvelopeBase, "n + 1", "n / 1", 1)},
	} {
		t.Run(row.name, func(t *testing.T) {
			_, o, pkg := typedIRArchiveFileFprintfEnvelopeSource(t, archiveTestVariation{main: typedIRArchiveFileFprintfEnvelopeMain, base: row.base, middle: typedIRArchiveFileFprintfEnvelopeMiddle})
			r, e := observeTypedIRArchivedFileFprintfEnvelope(o, pkg)
			if r != nil || e == nil {
				t.Fatal("unowned donor source acquired archive envelope")
			}
		})
	}
}
