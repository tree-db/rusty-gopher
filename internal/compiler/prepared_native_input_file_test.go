package compiler

import (
	"go/ast"
	"testing"
)

// These tests check the compiler's typed metadata only. They do not open
// a file, run a generated command, or allow a new stock import.
func TestPreparedNativeInputFileUsesActualTypedSlots(t *testing.T) {
	src := `package input

import (
	"io"
	"os"
)

type holder struct { file *os.File }

type owner struct {
	current io.Reader
	inherited io.Reader
}

func (o *owner) next(path string) (any, bool) {
	file, err := os.Open(path)
	if err != nil {
		return err, true
	}
	o.current = file
	return nil, false
}

func (o *owner) finish() {
	if r, ok := o.current.(io.Closer); ok && o.current != o.inherited {
		r.Close()
	}
}
`
	_, p, f, _ := checkedLocalContextTest(t, src)
	openBinding := testImportObject(p, f.Imports[1])
	next := f.Decls[len(f.Decls)-2].(*ast.FuncDecl)
	finish := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
	opened := planNativeInputFileOpen(p, next, next.Body, 0, openBinding)
	if opened == nil || opened.path.Name != "path" || opened.field.Name() != "current" ||
		opened.file.Name() != "file" || opened.err.Name() != "err" ||
		opened.guard != next.Body.List[1] || opened.store != next.Body.List[2] {
		t.Fatal("expected the stock read-only open, real error return, and one typed file-field store")
	}
	guard := finish.Body.List[0].(*ast.IfStmt)
	roles := proposeNativeInputFileBinding(p, f, f.Imports[1])
	if roles == nil || roles.binding != openBinding || roles.open.call != opened.call ||
		len(roles.fileTypeViews) != 1 || len(roles.closes) != 1 ||
		roles.closes[guard] == nil {
		t.Fatal("expected one physical stock import with one open, one pointer view, and one original close")
	}
	closed := planNativeInputFileClose(p, finish, guard)
	if closed == nil || closed.file != opened.field || closed.stdin.Name() != "inherited" ||
		closed.statement != guard || closed.owner == opened.owner {
		t.Fatal("expected the same file field in the second receiver and the original stdin identity guard")
	}
}
