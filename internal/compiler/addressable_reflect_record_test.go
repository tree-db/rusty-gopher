package compiler

import (
	"go/ast"
	"go/types"
	"strings"
	"testing"
)

const settableReflectRecordControl = `package value
import r "reflect"
type Cols struct {
	On bool
	Label string
	Count *int
	Names []string
	Values []any
	Args map[string]string
}
func scan(args []string, owner any) int {
	val := r.ValueOf(owner).Elem()
	val.Field(0).SetBool(true)
	val.Field(1).SetString(args[0])
	val.Field(2).Set(r.New(val.Field(2).Type().Elem()))
	val.Field(2).Elem().SetInt(31)
	return val.NumField()
}
func run(args []string) int {
	var v Cols
	return scan(args, &v)
}
`

func settableReflectControlDecl(p *Package) *ast.FuncDecl {
	for _, f := range p.Files {
		for _, raw := range f.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok && d.Name.Name == "scan" {
				return d
			}
		}
	}
	return nil
}

func TestReflectRecordKeepsAddressableStorage(t *testing.T) {
	p := startupStrconvTestPackage(t, settableReflectRecordControl)
	q := planAddressableReflectRecord(p, settableReflectControlDecl(p))
	if q == nil || q.root.Name() != "val" || q.param.Name() != "owner" ||
		len(q.inputs) != 1 || len(q.fields) != 6 {
		t.Fatalf("wrong exact addressable record view: %#v", q)
	}
	for i, kind := range []addressableReflectKind{reflectSlotBool, reflectSlotString, reflectSlotIntPointer,
		reflectSlotStrings, reflectSlotAnys, reflectSlotStringMap} {
		if q.fields[i].kind != kind {
			t.Fatalf("field %d did not retain its concrete header or scalar: %#v", i, q.fields[i])
		}
	}
	p.ImportPath = p.Type.Path()
	c := &Compiler{pkgs: map[string]*Package{p.Type.Path(): p}}
	for call, recv := range q.inputs {
		e := Emitter{c: c, p: p, slots: map[*types.Var]bool{recv.local: true}}
		if e.renderAddressableReflectOwner(q, call) != "" {
			t.Fatal("[]any fields must wait for the real ordinary data role")
		}
		c.ordinaryAnyPackages = map[*types.Package]bool{p.Type: true}
		c.ordinaryAnyCollectionPackages = map[*types.Package]bool{p.Type: true}
		out := e.renderAddressableReflectOwner(q, call)
		if !strings.HasPrefix(out, "crate::go_reflect_record::Record::new(g_v.clone(), vec![") ||
			strings.Count(out, "g_v.clone()") != 1 || !strings.Contains(out, "r.g_Values.clone()") ||
			!strings.Contains(out, "r.g_Args = x; true") || strings.Contains(out, "g_v.with") {
			t.Fatalf("view must retain one owner clone and field-local reads/writes: %s", out)
		}
		delete(e.slots, recv.local)
		if e.renderAddressableReflectOwner(q, call) != "" {
			t.Fatal("an ordinary value copy is not an addressable view")
		}
	}
}

func TestReflectRecordDeclinesUnownedViews(t *testing.T) {
	for _, tc := range []struct{ name, before, after string }{
		{"unexported", "On bool", "on bool"},
		{"named-payload", "On bool", "On int64"},
		{"owner-used", "val := r.ValueOf(owner).Elem()", "val := r.ValueOf(owner).Elem(); _ = owner"},
		{"nil-copy", "return scan(args, &v)", "_ = v; return scan(args, nil)"},
		{"different-frame", "return scan(args, &v)", "return func() int { return scan(args, &v) }()"},
		{"retained", "return scan(args, &v)", "indirect := scan; return indirect(args, &v)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(settableReflectRecordControl, tc.before, tc.after, 1)
			p := startupStrconvTestPackage(t, src)
			if q := planAddressableReflectRecord(p, settableReflectControlDecl(p)); q != nil {
				t.Fatal("unsupported storage path obtained a settable reflection owner")
			}
		})
	}
}
