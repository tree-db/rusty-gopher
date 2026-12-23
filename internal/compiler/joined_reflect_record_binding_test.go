package compiler

import (
	"go/ast"
	"testing"
)

const additionalReadOnlyReflectPeer = `
func inspect(owner any) string {
	val := r.ValueOf(owner).Elem()
	typ := val.Type()
	tag := typ.Field(4).Tag
	return tag.Get("name")
}
func show() string {
	var v Cols
	return inspect(&v)
}
`

func TestJoinedReflectImportNeedsBothWholeDirectScopes(t *testing.T) {
	src := addressableReflectValuesWitness()+additionalReadOnlyReflectPeer
	for _, extra := range []string{"", "func outside(v any) bool { return r.ValueOf(v).IsValid() }\n"} {
		p := startupStrconvTestPackage(t,src+extra)
		read := planReadOnlyReflectPackage(p)
		write := planAddressableReflectValues(planAddressableReflectRecord(p,settableReflectControlDecl(p)))
		if read==nil || len(read.bodies)!=1 || len(read.imports)!=0 || write==nil {
			t.Fatal("both separate function owners must be available, without separate import approval")
		}
		f := p.Files[0]
		q := planJoinedReflectRecordBinding(p,f,f.Imports[0],read,write)
		if (q!=nil)!=(extra=="") {
			t.Fatalf("wrong ownership of physical mixed import: %#v %q",q,extra)
		}
		if q!=nil {
			for call,op:=range q.writable.calls {
				switch op {
				case reflectRecordPointer:
					got:=renderAddressableReflectCall(write,call,"",[]string{"actual_owner_once()"})
					want:="{ let (_g_record, _g_tags) = actual_owner_once(); crate::go_reflect_record::Value::RecordPointer(_g_record, _g_tags) }"
					if got.code!=want || got.fault { t.Fatalf("the actual owner must be sampled once: %s",got.code) }
				case reflectAppendOne:
					got:=renderAddressableReflectCall(write,call,"",[]string{"old","element"})
					if got.code!="(old).append_one(element)" || !got.fault {
						t.Fatalf("the ordinary fault contract cannot be silently discarded: %#v",got)
					}
				}
			}
		}
		if planJoinedReflectRecordBinding(p,&ast.File{},f.Imports[0],read,write)!=nil {
			t.Fatal("cannot license a different physical file")
		}
	}
}
