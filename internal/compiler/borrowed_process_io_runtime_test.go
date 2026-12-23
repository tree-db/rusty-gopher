package compiler

import (
	"go/ast"
	"strings"
	"testing"
)

func TestBorrowedProcessRuntimePlanKeepsTypedFieldTargets(t *testing.T) {
	c, pkg, file, _ := checkedLocalContextTest(t, mixedBorrowedProcessFields)
	c.stockProcessOS = true
	var spec *ast.ImportSpec
	for _, im := range file.Imports {
		if im.Name != nil && im.Name.Name == "proc" {
			spec = im
		}
	}
	var args *ast.SelectorExpr
	ast.Inspect(file, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Args" {
			args = sel
		}
		return true
	})
	if spec == nil || args == nil {
		t.Fatal("exact test binding and argv selector required")
	}
	group := c.planBorrowedProcessBinding(pkg, file, spec, []processOSClaim{{selector: args, role: processOSArgs}})
	if group == nil {
		t.Fatal("stock mixed binding did not prove all exact roles")
	}
	claimed := []*borrowedProcessBindingPlan{group}
	ready := map[*ast.SelectorExpr]processOSRole{args: processOSArgs}
	if c.planBorrowedProcessIO(claimed, nil) != nil ||
		c.planBorrowedProcessIO(claimed, map[*ast.SelectorExpr]processOSRole{args: processOSGetenv}) != nil {
		t.Fatal("native fields cannot authorize uncovered or wrong argv roles")
	}
	plan := c.planBorrowedProcessIO(claimed, ready)
	if plan == nil || len(plan.fields) != 3 || !plan.hasOutput || !plan.imports[spec] {
		t.Fatalf("one exact native view per typed field and shared import required: %#v", plan)
	}
	if c.borrowedProcessIO != nil || c.usesReaderIO || c.usesWriterIO {
		t.Fatal("planning must not emit or commit a compatibility mode")
	}

	// Inspect only Rust expressions and scoped runtime bytes. Do not
	// install the closed startup profile or execute descriptor access.
	c.borrowedProcessIO = plan
	e := Emitter{c: c, p: pkg}
	want := map[borrowedProcessFileRole]string{
		borrowedProcessStdin:  "crate::go_live_input_file::numbered_stdin()",
		borrowedProcessStdout: "crate::go_io::Writer::from_borrowed_output(crate::go_borrowed_process_output::stdout())",
		borrowedProcessStderr: "crate::go_io::Writer::from_borrowed_output(crate::go_borrowed_process_output::stderr())",
	}
	for site, field := range plan.fields {
		if got := e.eval(site, field.field.Type()); got != want[field.role] {
			t.Fatalf("%s: got %s, want exact field role %s", field.value.Name(), got, want[field.role])
		}
	}
	if got := e.borrowedProcessIOExpr(args, pkg.Info.TypeOf(args)); got != "" {
		t.Fatalf("D must not consume F's independently proved expression: %s", got)
	}
	for _, part := range []string{"wait_fd(fd, 0x001)", "wait_fd(fd, 0x004)", "poll(&mut entry, 1, -1)"} {
		if strings.Count(string(c.borrowedProcessFileSource()), part) != 1 {
			t.Fatalf("expected one exact fd adapter hook %q", part)
		}
	}
	if rt := c.processOutputWriterSource(writerRuntime); !strings.Contains(rt, "pub(crate) fn checked_borrowed_output(") {
		t.Fatal("missing retained concrete output identity")
	}
	c.borrowedProcessIO = nil
	if got := c.processOutputWriterSource(writerRuntime); got != writerRuntime ||
		string(c.borrowedProcessFileSource()) != string(jsonV1LiveInputFile) {
		t.Fatal("disabled mode changed a previously emitted runtime")
	}
}
