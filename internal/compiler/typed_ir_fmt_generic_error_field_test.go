package compiler

import (
	"bytes"
	"go/constant"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const typedIRFmtGenericErrorRecordNeutral = `package main
import("errors";"fmt")
type Envelope[T,E any] struct{Ready bool; Value T; Err E}
func(r Envelope[T,E]) String()string{
 if r.Ready{return fmt.Sprintf("value=%v",r.Value)}
 return fmt.Sprintf("message=%v",r.Err)
}
func good[T,E any](v T)Envelope[T,E]{return Envelope[T,E]{Ready:true,Value:v}}
func bad[T,E any](e E)Envelope[T,E]{return Envelope[T,E]{Ready:false,Err:e}}
func main(){a:=good[int,error](9);b:=bad[int,error](errors.New("ordinary"));fmt.Println(a,b)}
`

func TestTypedIRFmtGenericErrorRecordSource(t *testing.T) {
	typedIRFlagOrdinaryRequireProfile(t)
	load := func(t *testing.T, source string, readable bool) *IRProgram {
		t.Helper()
		dir := t.TempDir()
		files := map[string]string{"go.mod": "module example.test/generic_error_record\n\ngo 1.26.3\n", "main.go": source}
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
	for _, c := range []struct {
		name, source string
		count        int
	}{{"neutral", typedIRFmtGenericErrorRecordNeutral, 1}, {"original", typedIRFmtGenericScalarOriginal, 2}} {
		for _, readable := range []bool{false, true} {
			layout := "default"
			if readable {
				layout = "readable"
			}
			t.Run(c.name+"/"+layout, func(t *testing.T) {
				p := load(t, c.source, readable)
				q, s, e := typedIRErrorsJoinPrepareOrdinary(p)
				if e != nil || q == nil || s == nil || len(q.fmtRecoveryCandidates) != c.count {
					t.Fatal("actual generic error record nomination", e)
				}
				marker, e := prepareTypedIRFmtRecovery(p, q)
				if e != nil || marker != nil || !q.fmtRecoverySealed {
					t.Fatal("actual separate generic error record totality", e)
				}
				count := 0
				for _, candidate := range q.fmtRecoveryCandidates {
					source := typedIRFmtGenericRecordNomination(p, candidate.dynamic, candidate.method)
					f := p.Function(q.methodSymbols[candidate.method.Selection])
					if !candidate.total || !candidate.genericRecord || source == nil || !typedIRFmtGenericRecordPhysical(p, q, f, source) || !typedIRFmtGenericRecordCallers(p, q, source) {
						t.Fatal("different exact generic record final proof")
					}
					if source.errorOrdinal < 0 {
						continue
					}
					count++
					entry := p.Function(p.Entry)
					var actual *IRInstr
					for j := range entry.Blocks[1].Instrs {
						op := &entry.Blocks[1].Instrs[j]
						if op.Op == IRCall && op.Symbol != 0 && int(op.Symbol) < len(p.Symbols) {
							fn, ok := p.Symbols[op.Symbol].Object.(*types.Func)
							if ok && fn.Pkg() != nil && fn.Pkg().Path() == "errors" && fn.Pkg().Scope().Lookup("New") == fn {
								if actual != nil {
									t.Fatal("duplicate canonical constructor")
								}
								actual = op
							}
						}
					}
					if actual == nil || len(actual.Inputs) != 1 {
						t.Fatal("missing original benign canonical constructor")
					}
					var text *IRInstr
					for j := range entry.Blocks[1].Instrs {
						op := &entry.Blocks[1].Instrs[j]
						if op.Op == IRConst && len(op.Results) == 1 && op.Results[0] == actual.Inputs[0] {
							text = op
						}
					}
					if text == nil || text.Constant == nil || text.Constant.Kind() != constant.String {
						t.Fatal("missing actual canonical constructor text")
					}
					saved := text.Constant
					text.Constant = constant.MakeString("different owned text")
					wrong := typedIRFmtGenericRecordCallers(p, q, source)
					text.Constant = saved
					if wrong || !typedIRFmtGenericRecordCallers(p, q, source) {
						t.Fatal("copied different constructor payload acquired authority")
					}
					savedSpan := actual.Span
					actual.Span = IRSpan{}
					wrong = typedIRFmtGenericRecordCallers(p, q, source)
					actual.Span = savedSpan
					if wrong || !typedIRFmtGenericRecordCallers(p, q, source) {
						t.Fatal("copied detached canonical constructor acquired authority")
					}
				}
				if count != 1 {
					t.Fatal("different canonical error-family count")
				}
				if e = emitTypedIR(p, q); e != nil {
					t.Fatal("actual generic error record source emission", e)
				}
				if len(p.Compiler.manifest) != 1 {
					t.Fatal("different actual counterpart roster")
				}
				for path, raw := range p.Compiler.files {
					if strings.HasSuffix(path, "/go_recover.rs") || strings.HasSuffix(path, ".rs") && (bytes.Contains(raw, []byte(".fmt_catcher(")) || bytes.Contains(raw, []byte(".fmt_pointer_catcher("))) {
						t.Fatal("total generic error record acquired catcher")
					}
				}
				t.Logf("ACTUAL_GENERIC_ERROR_RECORD_SOURCE source=%s layout=%s total=%d canonical=1 omitted=1 copied=2", c.name, layout, c.count)
			})
		}
	}
	for _, c := range []struct{ name, source string }{
		{"wrapped-constructor", strings.Replace(typedIRFmtGenericErrorRecordNeutral, "func main(){", "func makeError()error{return errors.New(\"ordinary\")}\nfunc main(){", 1)},
		{"unsupported-verb", strings.Replace(typedIRFmtGenericErrorRecordNeutral, "message=%v", "message=%q", 1)},
	} {
		t.Run(c.name, func(t *testing.T) {
			source := c.source
			if c.name == "wrapped-constructor" {
				source = strings.Replace(source, "bad[int,error](errors.New(\"ordinary\"))", "bad[int,error](makeError())", 1)
			}
			p := load(t, source, false)
			q, _, e := typedIRErrorsJoinPrepareOrdinary(p)
			if e == nil && q != nil {
				e = emitTypedIR(p, q)
			}
			if e == nil || len(p.Compiler.files) != 0 || len(p.Compiler.manifest) != 0 {
				t.Fatal("unproved canonical error provenance or verb acquired authority", e)
			}
			t.Logf("ACTUAL_GENERIC_ERROR_RECORD_REFUSAL case=%s actual=%v", c.name, e)
		})
	}
}
