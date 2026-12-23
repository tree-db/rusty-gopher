package compiler

import (
	"strings"
	"testing"
)

const readOnlyReflectControl = `package ordinary
import metadata "reflect"
type options struct {
	Bare bool
	One string @@short:"x" long:"flag"@@
	Two string @@long:"empty" short:""@@
	Three int @@long:"escaped" short:"\t"@@
}
func inspect(p any) string {
	val := metadata.ValueOf(p).Elem()
	typ := val.Type()
	var out string
	for i, n := 0, typ.NumField(); i < n; i++ {
		tag := typ.Field(i).Tag
		if v, exists := tag.Lookup("short"); exists {
			out += v
		}
		out += tag.Get("long")
	}
	return out
}
func app() string {
	var o options
	return inspect(&o)
}
`

func TestReadOnlyReflectActualCellsAndTagLookup(t *testing.T) {
	src := strings.ReplaceAll(readOnlyReflectControl, "@@", "`")
	p := startupStrconvTestPackage(t, src)
	q := planReadOnlyReflectPackage(p)
	if q == nil || len(q.bodies) != 1 || len(q.calls) != 1 || len(q.imports) != 1 {
		t.Fatal("checked private record metadata did not yield its exact one-call plan")
	}
	for _, arg := range q.calls {
		if len(arg.fields) != 4 || len(arg.fields[0]) != 0 ||
			len(arg.fields[1]) != 2 || arg.fields[1][0] != (readOnlyReflectTagPair{"long", "flag"}) ||
			arg.fields[2][1] != (readOnlyReflectTagPair{"short", ""}) ||
			arg.fields[3][1] != (readOnlyReflectTagPair{"short", "\t"}) {
			t.Fatalf("Go field order, escapes or missing/empty tag distinction changed: %#v", arg.fields)
		}
	}
}

func TestReadOnlyReflectRejectsMutableOrUnprovedUse(t *testing.T) {
	src := strings.ReplaceAll(readOnlyReflectControl, "@@", "`")
	for _, tc := range []struct {
		name, before, after string
	}{
		{"nil-interface", "inspect(&o)", "inspect(nil)"},
		{"unsafe-field-index", "typ.Field(i)", "typ.Field(i+1)"},
		{"mutated-counter", "tag := typ.Field(i).Tag", "i += 2; tag := typ.Field(i).Tag"},
		{"escaped-tag", "tag := typ.Field(i).Tag", "tag := typ.Field(i).Tag; _ = any(tag)"},
		{"used-address", "i++ {", "i++ { _ = &i"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := strings.Replace(src, tc.before, tc.after, 1)
			if tc.name == "nil-interface" {
				s = strings.Replace(s, "var o options", "", 1)
			}
			p := startupStrconvTestPackage(t, s)
			if q := planReadOnlyReflectPackage(p); q != nil {
				t.Fatal("an open reflection consumer acquired a read-only role")
			}
		})
	}
}

func TestReadOnlyReflectMixedBindingIsNotAnImportProof(t *testing.T) {
	src := strings.ReplaceAll(readOnlyReflectControl, "@@", "`")
	// Same qualified binding, different real owner. The read-only function
	// is still recognized, but the complete binding must remain refused.
	p := startupStrconvTestPackage(t, src+`
func other(x any) bool { return metadata.ValueOf(x).IsValid() }
`)
	q := planReadOnlyReflectPackage(p)
	if q == nil || len(q.bodies) != 1 || len(q.calls) != 1 || len(q.imports) != 0 {
		t.Fatal("partial metadata proof must not license a retained reflection peer")
	}
	for call := range q.calls {
		if (Emitter{c: &Compiler{}, p: p}).emitReadOnlyReflectMetadata(call) != "" {
			t.Fatal("default output must not activate private StructTag metadata")
		}
	}
}
