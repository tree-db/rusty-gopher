package compiler

import (
	"fmt"
	"go/types"
	"strings"
)

type jsonV2RecordPlan struct {
	typ    *types.Named
	fields []jsonV2RecordField
}

type jsonV2RecordField struct {
	member, field, render string
}

func jsonV2CertifiedMember(s string) bool {
	if s == "" {
		return false
	}
	for i, x := range []byte(s) {
		if x == '_' || 'a' <= x && x <= 'z' || 'A' <= x && x <= 'Z' || i != 0 && '0' <= x && x <= '9' {
			continue
		}
		return false
	}
	return true
}

// This is a concrete typed call, not general serialization by reflection.
// Match the exact record and field types, check for absent method dispatch,
// and admit only the explicit rename form (not options such as omitempty).
func jsonV2LocalRecord(p *Package, typ types.Type) *jsonV2RecordPlan {
	ptr, _ := types.Unalias(typ).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	record, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if record == nil || record.Obj().Pkg() != p.Type || record.Obj().Parent() != p.Type.Scope() ||
		record.TypeParams().Len() != 0 || record.NumMethods() != 0 {
		return nil
	}
	st, _ := record.Underlying().(*types.Struct)
	if st == nil {
		return nil
	}
	plan := &jsonV2RecordPlan{typ: record}
	seen := map[string]bool{}
	for i := 0; i < st.NumFields(); i++ {
		v, tag := st.Field(i), st.Tag(i)
		if v.Embedded() {
			return nil
		}
		if !v.Exported() {
			if tag != "" {
				return nil
			}
			continue
		}
		member := v.Name()
		if tag != "" {
			var ok bool
			member, ok = strings.CutPrefix(tag, `json:"`)
			if !ok {
				return nil
			}
			member, ok = strings.CutSuffix(member, `"`)
			if !ok {
				return nil
			}
		}
		if !jsonV2CertifiedMember(member) || seen[member] {
			return nil
		}
		seen[member] = true
		render := ""
		switch t := v.Type(); {
		case types.Identical(t, types.Typ[types.Int]):
			render = "int"
		case types.Identical(t, types.Typ[types.Bool]):
			render = "bool"
		case types.Identical(t, types.Typ[types.String]):
			render = "string"
		case types.Identical(t, types.NewSlice(types.Typ[types.String])):
			render = "strings"
		default:
			return nil
		}
		plan.fields = append(plan.fields, jsonV2RecordField{member, v.Name(), render})
	}
	if len(plan.fields) == 0 {
		return nil
	}
	return plan
}

func (c *Compiler) jsonV2CertifiedRecord(typ types.Type) bool {
	rec, _ := typ.(*types.Named)
	return rec != nil && c.jsonV2Buffer != nil && c.jsonV2Buffer.records[rec]
}

func (e Emitter) emitJSONV2Record(site jsonV2BufferSite) string {
	e.c.usesSlice, e.c.usesPtr = true, true
	var code strings.Builder
	arg := e.eval(site.arg, types.NewPointer(site.record.typ))
	fmt.Fprintf(&code, "let %s = crate::go_json_v2_buffer::marshal_record(%s, |_g_out, _g_rec| {\n",
		e.object(site.result, site.result.Name()), arg)
	for _, f := range site.record.fields {
		fmt.Fprintf(&code, "_g_out.add_%s(b%q, &_g_rec.%s);\n", f.render, f.member, name(f.field))
	}
	code.WriteString("});\n")
	return code.String()
}

const jsonV2RecordRuntime = `
pub(crate) fn marshal_record<T>(
    value: crate::go_ptr::Ptr<T>,
    encode: impl FnOnce(&mut RecordWriter, &T),
) -> crate::go_slice::Slice<u8> {
    if value.is_nil() {
        return crate::go_slice::Slice::literal(b"null".to_vec());
    }
    let mut out = RecordWriter { bytes: vec![b'{'], first: true, failed: false };
    value.with(|row| encode(&mut out, row));
    if !out.failed { out.bytes.push(b'}'); }
    crate::go_slice::Slice::literal(out.bytes)
}

pub(crate) struct RecordWriter {
    bytes: Vec<u8>,
    first: bool,
    failed: bool,
}

impl RecordWriter {
    fn member(&mut self, key: &[u8]) -> bool {
        if self.failed { return false; }
        if !self.first { self.bytes.push(b','); }
        self.first = false;
        append_json_quoted(&mut self.bytes, key);
        true
    }

    pub(crate) fn add_int(&mut self, key: &[u8], value: &i64) {
        if !self.member(key) { return; }
        self.bytes.push(b':');
        self.bytes.extend_from_slice(value.to_string().as_bytes());
    }

    pub(crate) fn add_bool(&mut self, key: &[u8], value: &bool) {
        if !self.member(key) { return; }
        self.bytes.extend_from_slice(if *value { b":true" } else { b":false" });
    }

    pub(crate) fn add_string(&mut self, key: &[u8], value: &crate::go_string::Str) {
        if !self.member(key) { return; }
        if std::str::from_utf8(value.bytes()).is_err() {
            self.failed = true;
            return;
        }
        self.bytes.push(b':');
        append_json_quoted(&mut self.bytes, value.bytes());
    }

    pub(crate) fn add_strings(&mut self, key: &[u8], value: &crate::go_slice::Slice<crate::go_string::Str>) {
        if !self.member(key) { return; }
        // Default v2 encodes nil and empty []string identically.
        self.bytes.extend_from_slice(b":[");
        value.with_values(|values| {
            for (i, value) in values.iter().enumerate() {
                // An invalid string aborts without committing the delimiter.
                // Marshal still returns the prefix it has finished so far.
                if std::str::from_utf8(value.bytes()).is_err() {
                    self.failed = true;
                    return;
                }
                if i != 0 { self.bytes.push(b','); }
                append_json_quoted(&mut self.bytes, value.bytes());
            }
            self.bytes.push(b']');
        });
    }
}
`

