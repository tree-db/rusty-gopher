package compiler

import (
	"go/types"
	"testing"
)

func TestNativeEncoderIOOnlyBorrowedWriterTypes(t *testing.T) {
	const src = `package ordinary
import writing "io"
type pack struct {
	w interface {
		writing.Writer
		writing.ByteWriter
		writing.StringWriter
	}
	staging [64]byte
}
`
	for _, tc := range []struct {
		add string
		ok  bool
	}{
		{"", true},
		{`var extra = writing.EOF`, false},
		{`type retained writing.Writer`, false},
	} {
		p := startupStrconvTestPackage(t, src+tc.add, `package ordinary
import writing "io"
var other = writing.Copy
`)
		owner := p.Type.Scope().Lookup("pack").Type().(*types.Named)
		field, scratch := encoderWriterRecordFields(owner)
		if field == nil || scratch == nil {
			t.Fatal("exact Writer record fields not found")
		}
		shape := &closedEncoderWriterPlan{owner: owner, writer: field, scratch: scratch}
		f, other := p.Files[0], p.Files[1]
		if (checkedNativeEncoderIOBinding(p, f, f.Imports[0], shape) != nil) != tc.ok ||
			checkedNativeEncoderIOBinding(p, other, other.Imports[0], shape) != nil {
			t.Fatalf("incorrectly crossed a physical io binding: %q", tc.add)
		}
	}
}
