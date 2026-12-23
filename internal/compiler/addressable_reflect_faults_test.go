package compiler

import (
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

const checkedReflectFaultControl = `package values
import r "reflect"
type Options struct {
	Verbose bool @@name:"v"@@
	Mode string @@name:"mode"@@
	Indent *int @@name:"indent"@@
	Paths []string @@name:"path"@@
	Args []any @@name:"args"@@
	Bindings map[string]string @@name:"bind"@@
}
func scan(args []string, owner any) int {
	val := r.ValueOf(owner).Elem()
	typ := val.Type()
	table := map[string]r.Value{}
	for i, l := 0, val.NumField(); i < l; i++ {
		if name, ok := typ.Field(i).Tag.Lookup("name"); ok {
			table[name] = val.Field(i)
		}
	}
	var pos r.Value
	for _, arg := range args {
		v, ok := table[arg]
		if !ok { continue }
		switch v.Kind() {
		case r.Bool:
			v.SetBool(true)
		case r.String:
			v.SetString(arg)
		case r.Ptr:
			if v.Type().Elem().Kind() == r.Int {
				v.Set(r.New(v.Type().Elem()))
				v.Elem().SetInt(3)
			}
		case r.Slice:
			if pos.IsValid() {
				for pos.Len() > v.Len() {
					v.Set(r.Append(v, r.Zero(v.Type().Elem())))
				}
			}
			v.Set(r.Append(v, r.ValueOf(arg)))
			pos = v
		case r.Map:
			if v.IsNil() {
				v.Set(r.MakeMap(v.Type()))
			}
			v.SetMapIndex(r.ValueOf("key"), r.ValueOf(arg))
		}
	}
	if pos.IsValid() {
		pos.Set(r.Append(pos, r.ValueOf("tail")))
	}
	return val.NumField()
}
func run(args []string) int {
	var opts Options
	return scan(args, &opts)
}
`

func TestAddressableReflectFaultProofOnLiveSlots(t *testing.T) {
	src:=strings.ReplaceAll(checkedReflectFaultControl,"@@","`")
	for _,row:=range []struct{ before,after string }{
		{"",""},
		{"table[name] = val.Field(i)","table[name] = val.Field(i+1)"},
		{"v.Set(r.New(v.Type().Elem()))",""},
		{"if v.IsNil() {","if !v.IsNil() {"},
		{"v.SetMapIndex(r.ValueOf(\"key\"), r.ValueOf(arg))","observer(); v.SetMapIndex(r.ValueOf(\"key\"), r.ValueOf(arg))"},
		{"if pos.IsValid() {\n\t\tpos.Set", "if true {\n\t\tpos.Set"},
	}{
		body:=src
		if row.before!="" {
			body=strings.Replace(src,row.before,row.after,1)
		}
		p:=startupStrconvTestPackage(t,body+"\nfunc observer() {}\n")
		values:=planAddressableReflectValues(planAddressableReflectRecord(p,settableReflectControlDecl(p)))
		if values==nil { t.Fatalf("the structural value plan did not reach fault proof: %s",row.after) }
		faults:=proveAddressableReflectFaults(values)
		if (faults!=nil)!=(row.before=="") || faults!=nil && len(faults.checked)!=len(values.calls) {
			t.Fatalf("guarded op was lost or unchecked fault escaped: %q %#v",row.after,faults)
		}
	}
}

// Pure control-flow facts only. This test constructs syntax nodes and
// does not evaluate any reflection operation or generate a program.
func TestReflectCaseRequiresDirectSelectorEntry(t *testing.T) {
	first, next := &ast.CaseClause{}, &ast.CaseClause{}
	group := &ast.BlockStmt{List: []ast.Stmt{first, next}}
	if !reflectCaseDirectEntry(group, first) || !reflectCaseDirectEntry(group, next) ||
		reflectCaseDirectEntry(group, &ast.CaseClause{}) {
		t.Fatal("the direct selector-entry check lost the actual clause order")
	}
	branch := &ast.BranchStmt{Tok: token.FALLTHROUGH}
	first.Body = []ast.Stmt{branch}
	if reflectCaseDirectEntry(group, next) {
		t.Fatal("the predecessor's direct transfer must decline a selector-only fact")
	}
	first.Body = []ast.Stmt{&ast.LabeledStmt{Label: ast.NewIdent("local"), Stmt: branch}}
	if reflectCaseDirectEntry(group, next) {
		t.Fatal("a label does not turn the predecessor's transfer into a selector entry")
	}
	first.Body = []ast.Stmt{&ast.SwitchStmt{Body: &ast.BlockStmt{List: []ast.Stmt{
		&ast.CaseClause{Body: []ast.Stmt{&ast.BranchStmt{Tok: token.FALLTHROUGH}}}, &ast.CaseClause{},
	}}}}
	if !reflectCaseDirectEntry(group, next) {
		t.Fatal("an unrelated nested case does not transfer to this enclosing case")
	}
}
