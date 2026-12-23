package compiler

import (
	"strings"
	"testing"
)

const addressableReflectValuesExtra = `
	tab := map[string]r.Value{}
	typ := val.Type()
	if alias, ok := typ.Field(4).Tag.Lookup("name"); ok {
		tab[alias] = val.Field(4)
	}
	var live r.Value
	var ok bool
	if live, ok = tab["args"]; ok && live.IsValid() && live.Kind() == r.Slice {
		live.Set(r.Append(live, r.ValueOf("one")))
		live.Set(r.Append(live, r.Zero(live.Type().Elem())))
	}
	tmp := val.Field(5)
	if tmp.IsNil() {
		tmp.Set(r.MakeMap(tmp.Type()))
	}
	tmp.SetMapIndex(r.ValueOf("a"), r.ValueOf(args[0]))
`

func addressableReflectValuesWitness() string {
	src := strings.Replace(settableReflectRecordControl,"Values []any","Values []any `name:\"args\"`",1)
	return strings.Replace(src,"return val.NumField()",addressableReflectValuesExtra+"\n\treturn val.NumField()",1)
}

func TestAddressableReflectValueCensusKeepsAliasedFieldOperations(t *testing.T) {
	p:=startupStrconvTestPackage(t,addressableReflectValuesWitness())
	q:=planAddressableReflectValues(planAddressableReflectRecord(p,settableReflectControlDecl(p)))
	if q==nil || len(q.metadata)!=6 || len(q.metadata[4])!=1 ||
		q.metadata[4][0]!=(readOnlyReflectTagPair{"name","args"}) {
		t.Fatalf("closed real mutation sites and physical tag lost their shape: %#v",q)
	}
	count:=map[addressableReflectOp]int{}
	for _,op:=range q.calls { count[op]++ }
	for op,want:=range map[addressableReflectOp]int{
		reflectRecordPointer:1, reflectValuePut:1,reflectAppendOne:2,
		reflectNewInt:1,reflectMakeMap:1,reflectValueSetInt:1,reflectZeroElem:1,
	}{
		if count[op]!=want { t.Fatalf("mutation operation %d count=%d want=%d",op,count[op],want) }
	}
}

func TestAddressableReflectValueCensusRefusesEscapedOrUnownedOperands(t *testing.T) {
	for _,tc:=range []struct{ before,after string }{
		{"return val.NumField()","_ = observe(val); return val.NumField()"},
		{"tab[alias] = val.Field(4)","published = val.Field(4); tab[alias] = val.Field(4)"},
		{"r.Append(live, r.ValueOf(\"one\"))","r.Append(live, r.ValueOf(\"one\"), r.ValueOf(\"two\"))"},
		{"r.Append(live, r.ValueOf(\"one\"))","r.Append(live, val.Field(0))"},
		{"r.MakeMap(tmp.Type())","r.MakeMap(typ)"},
		{"typ.Field(4).Tag.Lookup(\"name\")","typ.Field(4).Tag.Lookup(args[0])"},
	}{
		src:=strings.Replace(addressableReflectValuesWitness(),tc.before,tc.after,1)+
			"\nvar published r.Value\nfunc observe(v any) bool { return v != nil }\n"
		p:=startupStrconvTestPackage(t,src)
		if q:=planAddressableReflectValues(planAddressableReflectRecord(p,settableReflectControlDecl(p)));q!=nil {
			t.Fatalf("unmodeled same-carrier use was permitted: %s",tc.after)
		}
	}
}
