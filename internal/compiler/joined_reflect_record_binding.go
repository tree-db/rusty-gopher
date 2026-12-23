package compiler

import (
	"fmt"
	"go/ast"
	"strings"
)

// A real file may use both read-only Type/StructTag metadata and
// addressable Value operations. Neither function's private role is a
// license for its peer or for any other stock reflect import.
type joinedReflectRecordBinding struct {
	pkg      *Package
	file     *ast.File
	imported *ast.ImportSpec
	metadata *readOnlyReflectPackage
	writable *addressableReflectValuePlan
}

func planJoinedReflectRecordBinding(p *Package, file *ast.File, im *ast.ImportSpec,
	read *readOnlyReflectPackage, write *addressableReflectValuePlan) *joinedReflectRecordBinding {
	if p == nil || read == nil || write == nil || write.root == nil || p != read.pkg || p != write.root.pkg ||
		p.ForTest != "" || file == nil || im == nil || im.Name != nil &&
		(im.Name.Name == "_" || im.Name.Name == ".") {
		return nil
	}
	binding := checkedInitImport(p, im)
	if binding == nil || binding.Pkg() != p.Type || binding.Imported() != write.types.stock {
		return nil
	}
	belongs, hasImport, writable := false, false, false
	for _, f := range p.Files {
		if f == file {
			belongs = true
			break
		}
	}
	for _, spec := range file.Imports {
		if spec == im {
			hasImport = true
			break
		}
	}
	for _, d := range file.Decls {
		if d == write.root.decl {
			writable = true
			break
		}
	}
	if !belongs || !hasImport || !writable {
		return nil
	}
	readonly := map[*ast.Ident]bool{}
	for _, d := range file.Decls {
		if b, ok := d.(*ast.FuncDecl); ok && read.bodies[b] != nil {
			for id := range read.bodies[b].uses {
				readonly[id] = true
			}
		}
	}
	seenRead, seenWrite := false, false
	for id, obj := range p.Info.Uses {
		if obj != binding {
			continue
		}
		r, w := readonly[id], write.qual[id]
		if r == w { // neither owner, or ambiguous ownership
			return nil
		}
		seenRead, seenWrite = seenRead || r, seenWrite || w
	}
	if !seenRead || !seenWrite {
		return nil
	}
	return &joinedReflectRecordBinding{p, file, im, read, write}
}

func emitReflectRecordTags(rows [][]readOnlyReflectTagPair) string {
	var b strings.Builder
	b.WriteString("crate::go_reflect_metadata::Record::new(&[")
	for _, row := range rows {
		b.WriteString("&[")
		for _, pair := range row {
			fmt.Fprintf(&b, "(%s,%s),", readOnlyReflectByteLiteral(pair.key),readOnlyReflectByteLiteral(pair.value))
		}
		b.WriteString("],")
	}
	b.WriteString("])")
	return b.String()
}

// This is the Rust replacement for one formal value only, after the
// ordinary call evaluator has staged its original sibling operands. No
// C/CLI-specific parser or fabricated option record is involved.
func (e Emitter) renderJoinedReflectRecordArgument(q *joinedReflectRecordBinding, call *ast.CallExpr) string {
	if q == nil || e.p != q.pkg || q.writable == nil || q.writable.root == nil {
		return ""
	}
	owner := e.renderAddressableReflectOwner(q.writable.root, call)
	if owner == "" {
		return ""
	}
	return "(" + owner + "," + emitReflectRecordTags(q.writable.metadata) + ")"
}

type addressableReflectCallRendering struct {
	code  string
	fault bool
}

// These strings operate on already evaluated original Go expressions.
// Neither this helper nor the private file plan approves evaluation order,
// decides how a fault exits Go, or widens the active Rust ABI. The actual
// transaction must stage receiver and arguments before using these leaves.
func renderAddressableReflectCall(q *addressableReflectValuePlan, call *ast.CallExpr,
	recv string, argv []string) addressableReflectCallRendering {
	if q == nil || call == nil || len(argv) != len(call.Args) {
		return addressableReflectCallRendering{}
	}
	op := q.calls[call]
	if op == 0 {
		return addressableReflectCallRendering{}
	}
	const rt = "crate::go_reflect_record::Value"
	args := strings.Join(argv,", ")
	plain := func(code string) addressableReflectCallRendering { return addressableReflectCallRendering{code,false} }
	fallible := func(code string) addressableReflectCallRendering { return addressableReflectCallRendering{code,true} }
	direct := func(f string) string { return rt+"::"+f+"("+args+")" }
	method := func(f string) string { return "("+recv+")."+f+"("+args+")" }
	switch op {
	case reflectRecordPointer:
		if recv!="" || len(argv)!=1 {
			break
		}
		// The formal is one sampled tuple; do not evaluate its producer
		// twice simply because both descriptor parts are needed.
		return plain("{ let (_g_record, _g_tags) = "+argv[0]+"; "+rt+"::RecordPointer(_g_record, _g_tags) }")
	case reflectValueString:
		return plain(direct("of_string"))
	case reflectNewInt:
		return fallible(direct("new_int"))
	case reflectZeroElem:
		return fallible(direct("zero"))
	case reflectMakeMap:
		return fallible(direct("make_map"))
	case reflectAppendOne:
		if recv!="" || len(argv)!=2 {
			break
		}
		return fallible("("+argv[0]+").append_one("+argv[1]+")")
	default:
		if recv=="" {
			break
		}
		switch op {
		case reflectValueElem, reflectTypeElem: return fallible(method("elem"))
		case reflectValueType: return fallible(method("typ"))
		case reflectValueCount: return fallible(method("num_field"))
		case reflectValueField: return fallible(method("field"))
		case reflectValueValid: return plain(method("is_valid"))
		case reflectValueKind, reflectTypeKind: return plain(method("kind"))
		case reflectValueSet: return fallible(method("set"))
		case reflectValueBool: return fallible(method("set_bool"))
		case reflectValueSetString: return fallible(method("set_string"))
		case reflectValueSetInt: return fallible(method("set_int"))
		case reflectValueLen: return fallible(method("len"))
		case reflectValueNil: return fallible(method("is_nil"))
		case reflectValuePut: return fallible(method("set_map_index"))
		case reflectTypeField: return fallible(method("field_tag"))
		case reflectTagLookup: return plain(method("lookup"))
		case reflectTagGet: return plain(method("get"))
		}
	}
	return addressableReflectCallRendering{}
}
