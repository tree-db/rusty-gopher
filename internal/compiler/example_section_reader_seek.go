package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"os"
)

const exampleSectionSeekFeature = "io.SectionReader.Seek (proved constant in-window start or end position)"

// The caller proved a direct use of a non-nil local section, with a
// nonnegative base/size wholly in one fixed-size strings.Reader. Start and
// end are independent of its current cursor and are the only origins whose
// target we prove here. Both original arguments are Go constants, so folding
// them into one section-relative offset loses no evaluation or effects.
func (e Emitter) closedExampleSectionSeekOffset(call *ast.CallExpr, f *types.Func, size int64) (int64, bool) {
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "io" || f.Name() != "Seek" ||
		call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return 0, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || e.readerKind(sig.Recv().Type()) != sectionReader || sig.Variadic() ||
		sig.Params().Len() != 2 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int64]) ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.Int]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int64]) ||
		!goError(sig.Results().At(1).Type()) {
		return 0, false
	}
	off, knownOffset := workerConstInt(e.p, call.Args[0])
	origin, knownOrigin := workerConstInt(e.p, call.Args[1])
	if !knownOffset || !knownOrigin {
		return 0, false
	}
	switch origin {
	case 0: // io.SeekStart
		if 0 <= off && off <= size {
			return off, true
		}
	case 2: // io.SeekEnd
		if -size <= off && off <= 0 {
			return size + off, true
		}
	}
	return 0, false
}

func (e Emitter) exampleSectionReaderSeek(n *ast.CallExpr, receiver ast.Expr) (string, bool) {
	relative, ok := e.c.exampleSectionReaderSeeks[n]
	if !ok {
		return "", false
	}
	if !e.example || !e.c.literalNumericProfile() {
		e.reject(n, exampleSectionSeekFeature+" requires the selected Example and stock Go 1.26.3 linux/amd64 v1")
	}
	e.checkSiblingTrapOrder([]ast.Expr{receiver}, exampleSectionSeekFeature+" receiver mixes calls with potentially trapping operands")
	e.c.usesReaderIO = true
	e.c.usesExampleSectionReaderSeek = true
	return fmt.Sprintf("(%s).seek_within_window(%di64)", e.eval(receiver, nil), relative), true
}

func (c *Compiler) appendExampleSectionReaderSeek(rt []byte, provided []string) ([]byte, []string) {
	if !c.usesExampleSectionReaderSeek {
		return rt, provided
	}
	b, err := os.ReadFile(c.pinnedIOPath("io.SectionReader.Seek"))
	if err != nil || !isPinnedIOSource(b) {
		fail("stdlib-profile", exampleSectionSeekFeature+" requires pinned Go 1.26.3 io/io.go")
	}
	return append(rt, exampleSectionReaderSeekRuntime...), append(provided, exampleSectionSeekFeature)
}

// The new absolute offset lies between base and limit, inclusive. Keep the
// same live SectionState used by Read and Copy; do not seek its ReaderAt.
const exampleSectionReaderSeekRuntime = `
#[cfg(test)]
impl SectionReader {
    pub(crate) fn seek_within_window(&self, relative: i64) -> (i64, GError) {
        self.0.with_mut(|s| {
            s.pos = s.base + relative;
            (relative, None)
        })
    }
}
`
