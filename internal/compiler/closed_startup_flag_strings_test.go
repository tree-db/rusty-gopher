package compiler

import (
	"go/ast"
	"strings"
	"testing"
)

const checkedStringFlagMetadataOwner = `
func describe(owner any) string {
	v := r.ValueOf(owner).Elem()
	typ := v.Type()
	tag := typ.Field(4).Tag
	var b text.Builder
	m := b.Len()
	if s, yes := tag.Lookup("name"); yes {
		b.WriteString(s)
	}
	b.WriteString(text.Repeat(" ", 24-(b.Len()-m)))
	return b.String()
}
func show() string {
	var v Cols
	return describe(&v)
}
`

func flagStringTestPlans(p *Package) (*joinedReflectRecordBinding,*ast.ImportSpec) {
	f:=p.Files[0]
	q:=planAddressableReflectValues(planAddressableReflectRecord(p,settableReflectControlDecl(p)))
	read:=planReadOnlyReflectPackage(p)
	var joined *joinedReflectRecordBinding
	var std *ast.ImportSpec
	for _,im:=range f.Imports {
		if b:=checkedInitImport(p,im); b!=nil && b.Imported().Path()=="strings" {
			std=im
		}
		if ready:=planJoinedReflectRecordBinding(p,f,im,read,q); ready!=nil {
			joined=ready
		}
	}
	return joined,std
}

func TestFlagStringsCompletePhysicalBinding(t *testing.T) {
	src:=strings.Replace(addressableReflectValuesWitness(),"import r \"reflect\"",
		"import (r \"reflect\"; text \"strings\")",1)+checkedStringFlagMetadataOwner
	src=strings.Replace(src,"return val.NumField()",
		"if text.HasPrefix(args[0], \"--\") && text.IndexByte(args[0], '=') >= 0 { return 0 }; return val.NumField()",1)
	for _,row:=range []struct { source string; allowed bool }{
		{src,true},
		{strings.Replace(src,"IndexByte(args[0], '=')","IndexByte(args[0], args[0][0])",1),false},
		{src+"\nfunc unrelated(s string) string { return text.ToUpper(s) }\n",false},
	}{
		p:=startupStrconvTestPackage(t,row.source)
		join,im:=flagStringTestPlans(p)
		q:=planFlagStringsBinding(p,p.Files[0],im,join)
		if (q!=nil)!=row.allowed {
			t.Fatalf("incomplete or unowned physical strings scope: %#v",q)
		}
		if q!=nil && (len(q.prefix)!=1 || len(q.bytes)!=1 || q.repeat==nil || q.repeat.bytes!=24) {
			t.Fatalf("lost checked source call: %#v",q)
		}
	}
}
