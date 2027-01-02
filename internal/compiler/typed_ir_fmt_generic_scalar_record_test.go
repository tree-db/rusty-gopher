package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const typedIRFmtGenericScalarRecordNeutral = `package main
import "fmt"
type Record[T any] struct{Ready bool; Value T; Spare T}
func(r Record[T]) String()string{
 if r.Ready{return fmt.Sprintf("value=%v",r.Value)}
 return "empty"
}
func filled[T any](v T)Record[T]{return Record[T]{Ready:true,Value:v}}
func vacant[T any]()Record[T]{return Record[T]{Ready:false}}
func main(){a:=filled[int](7);b:=vacant[int]();fmt.Println(a,b)}
`
const typedIRFmtGenericScalarOriginal = "// run\n\n// Copyright 2021 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\npackage main\n\nimport (\n\t\"errors\"\n\t\"fmt\"\n)\n\ntype Option[T any] struct {\n\tok  bool\n\tval T\n}\n\nfunc (o Option[T]) String() string {\n\tif o.ok {\n\t\treturn fmt.Sprintf(\"Some(%v)\", o.val)\n\t}\n\treturn \"None\"\n}\n\nfunc Some[T any](val T) Option[T] { return Option[T]{ok: true, val: val} }\nfunc None[T any]() Option[T]      { return Option[T]{ok: false} }\n\ntype Result[T, E any] struct {\n\tok  bool\n\tval T\n\terr E\n}\n\nfunc (r Result[T, E]) String() string {\n\tif r.ok {\n\t\treturn fmt.Sprintf(\"Ok(%v)\", r.val)\n\t}\n\treturn fmt.Sprintf(\"Err(%v)\", r.err)\n}\n\nfunc Ok[T, E any](val T) Result[T, E]  { return Result[T, E]{ok: true, val: val} }\nfunc Err[T, E any](err E) Result[T, E] { return Result[T, E]{ok: false, err: err} }\n\nfunc main() {\n\ta := Some[int](1)\n\tb := None[int]()\n\tfmt.Println(a, b)\n\n\tx := Ok[int, error](1)\n\ty := Err[int, error](errors.New(\"test\"))\n\tfmt.Println(x, y)\n\t// fmt.Println(x)\n\t_, _, _, _ = a, b, x, y\n}\n"

func TestTypedIRFmtGenericScalarRecordSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	load := func(t *testing.T, source string, readable bool) *IRProgram {
		t.Helper()
		dir := t.TempDir()
		files := map[string]string{"go.mod": "module example.test/generic_record_scalar\n\ngo 1.26.3\n", "main.go": source}
		if source == typedIRFmtGenericScalarOriginal {
			files = map[string]string{"go.mod": "module example.test/official_issue47272\n\ngo 1.26.3\n\n", "issue47272.go": source}
		}
		for name, body := range files {
			if e := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); e != nil {
				t.Fatal(e)
			}
		}
		before := typedIRFlagOrdinaryTree(t, dir)
		t.Cleanup(func() {
			if !reflect.DeepEqual(before, typedIRFlagOrdinaryTree(t, dir)) {
				t.Fatal("actual original source changed")
			}
		})
		p, e := loadTypedIR(dir, ".", "omit")
		if e != nil {
			t.Fatal(e)
		}
		p.Compiler.typedIRReadableLocals = readable
		p.Compiler.typedIRReadableModules = readable
		return p
	}
	for _, readable := range []bool{false, true} {
		layout := "default"
		if readable {
			layout = "readable"
		}
		t.Run(layout, func(t *testing.T) {
			p := load(t, typedIRFmtGenericScalarRecordNeutral, readable)
			q, s, e := typedIRErrorsJoinPrepareOrdinary(p)
			if e != nil || q == nil || s == nil || len(q.fmtRecoveryCandidates) != 1 {
				t.Fatal("actual generic scalar record nomination", e)
			}
			marker, e := prepareTypedIRFmtRecovery(p, q)
			if e != nil || marker != nil || !q.fmtRecoverySealed {
				t.Fatal("actual separate generic scalar totality", e)
			}
			for _, c := range q.fmtRecoveryCandidates {
				source := typedIRFmtGenericRecordNomination(p, c.dynamic, c.method)
				f := p.Function(q.methodSymbols[c.method.Selection])
				if !c.total || !c.genericRecord || source == nil || !typedIRFmtGenericRecordPhysical(p, q, f, source) || !typedIRFmtGenericRecordCallers(p, q, source) {
					t.Fatal("different exact instantiated scalar record source/physical proof")
				}
				var field *IRPlace
				for j := 1; j < len(f.Places); j++ {
					pl := &f.Places[j]
					if pl.Kind == IRPlaceField && len(pl.Field) == 1 && pl.Field[0] == 1 {
						if field != nil {
							t.Fatal("ambiguous field")
						}
						field = pl
					}
				}
				if field == nil {
					t.Fatal("missing actual scalar field")
				}
				prior := field.Field
				field.Field = []int{2}
				wrong := typedIRFmtGenericRecordPhysical(p, q, f, source)
				field.Field = prior
				if wrong || !typedIRFmtGenericRecordPhysical(p, q, f, source) {
					t.Fatal("copied alternate same-type field acquired authority")
				}
				entry := p.Function(p.Entry)
				var box *IRInstr
				for j := range entry.Blocks[1].Instrs {
					op := &entry.Blocks[1].Instrs[j]
					if op.Op == IRBox && len(op.Inputs) == 1 {
						box = op
						break
					}
				}
				if box == nil {
					t.Fatal("missing actual outer box")
				}
				saved := box.Span
				box.Span = IRSpan{}
				wrongOuter := typedIRFmtGenericRecordCallers(p, q, source)
				box.Span = saved
				if wrongOuter || !typedIRFmtGenericRecordCallers(p, q, source) {
					t.Fatal("different restored outer constructor closure")
				}
				_ = entry
			}
			if e = emitTypedIR(p, q); e != nil {
				t.Fatal("actual generic scalar record emission", e)
			}
			if len(p.Compiler.manifest) != 1 {
				t.Fatal("different actual counterpart roster")
			}
			for path, raw := range p.Compiler.files {
				if strings.HasSuffix(path, "/go_recover.rs") || strings.HasSuffix(path, ".rs") && (bytes.Contains(raw, []byte(".fmt_catcher(")) || bytes.Contains(raw, []byte(".fmt_pointer_catcher("))) {
					t.Fatal("total generic record acquired catcher")
				}
			}
			t.Logf("ACTUAL_GENERIC_SCALAR_RECORD_SOURCE layout=%s concrete=1 constructor=2 outer=2 copied=2", layout)
		})
	}
	for _, c := range []struct{ name, source, want string }{
		{"interface-field", strings.ReplaceAll(typedIRFmtGenericScalarRecordNeutral, "[int]", "[any]"), "implicit callback"},
		{"unchecked-format", strings.Replace(typedIRFmtGenericScalarRecordNeutral, "value=%v", "value=%q", 1), "implicit callback"},
		{"uncertified-constructor", strings.Replace(typedIRFmtGenericScalarRecordNeutral, "a:=filled[int](7)", "a:=Record[int]{Ready:true,Value:7}", 1), "implicit fmt recovery"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := load(t, c.source, false)
			q, _, e := typedIRErrorsJoinPrepareOrdinary(p)
			if e == nil && q != nil {
				e = emitTypedIR(p, q)
			}
			if e == nil || !strings.Contains(e.Error(), c.want) || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 {
				t.Fatal("different exact conservative refusal", e)
			}
			t.Logf("ACTUAL_GENERIC_SCALAR_RECORD_REFUSAL case=%s actual=%v", c.name, e)
		})
	}
}
