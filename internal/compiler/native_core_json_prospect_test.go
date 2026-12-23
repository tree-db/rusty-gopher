package compiler

import (
	"go/ast"
	"go/types"
	"testing"
)

func TestNativeCoreJSONOnlyOwnsSameTokenEOF(t *testing.T) {
	const primary = `package ordinary
import (
	j "encoding/json"
	input "io"
	"strings"
)
type typeFault struct{}
func normalize(v any) any { return v }
func cast(v string) any { return number(j.Number(v)) }
func read(v any) any {
	s, ok := v.(string)
	if !ok { return &typeFault{} }
	var w any
	d := j.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	if err := d.Decode(&w); err != nil { return &typeFault{} }
	if _, err := d.Token(); err != input.EOF { return &typeFault{} }
	return normalize(w)
}
`
	const peer = `package ordinary
import (
	input "io"
	j "encoding/json"
)
var peer = input.Copy
func number(v j.Number) any { return v }
`
	for _, extra := range []string{"", "var extra = input.Copy\n"} {
		p := startupStrconvTestPackage(t, primary+extra, peer)
		f, other := p.Files[0], p.Files[1]
		read, _ := p.Type.Scope().Lookup("read").(*types.Func)
		normalize, _ := p.Type.Scope().Lookup("normalize").(*types.Func)
		number, _ := p.Type.Scope().Lookup("number").(*types.Func)
		shape := planNativeStringJSON(p, f, logicalDecl(p, read), normalize, number)
		if extra != "" {
			if shape != nil {
				t.Fatal("the same physical io binding includes an unowned use")
			}
			continue
		}
		if shape == nil {
			t.Fatal("lost the exact same-decoder Token/EOF path")
		}
		var ioSpec, jsonSpec *ast.ImportSpec
		for spec, binding := range shape.bindings {
			switch binding.Imported().Path() {
			case "io":
				ioSpec = spec
			case "encoding/json":
				jsonSpec = spec
			}
		}
		if ioSpec == nil || jsonSpec == nil {
			t.Fatal("missing the exact physical import specs")
		}
		c := &Compiler{stockRegularReadIO: true}
		q := &nativeCoreJSONProspect{compiler: c, plan: shape}
		if !q.owns(c, p, f, jsonSpec) || q.owns(c, p, f, ioSpec) {
			t.Fatal("an absent stock io pin changed the JSON or authorized EOF")
		}
		q.stockEOF = true // Exercise the post-import census; no host pin lookup.
		if !q.owns(c, p, f, ioSpec) || q.owns(c, p, other, other.Imports[0]) ||
			q.owns(c, p, other, ioSpec) {
			t.Fatal("EOF proof crossed physical bindings or lost its original site")
		}
		c.stockRegularReadIO = false
		if q.owns(c, p, f, ioSpec) {
			t.Fatal("EOF authorization survived loss of the selected stock io profile")
		}
	}
}
