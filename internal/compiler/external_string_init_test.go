package compiler

import (
	"go/ast"
	"strings"
	"testing"
)

func TestExternalStringInitShape(t *testing.T) {
	const source = `package probe
import s "strings"
var many string
var repeated string
func init() {
	const special = "\x00\xff"
	var b s.Builder
	for i := 0; b.Len() < 8; i++ {
		if i%3 == 0 { b.WriteString(special) } else { b.WriteString("abc") }
	}
	many=b.String()
	repeated=s.Repeat(special,8/len(special))
}
func peer() (string,string) { return many,repeated }
`
	check := func(s string) map[string]string {
		c, p := lexicalTestRecordProbe(t, map[string][]byte{"fixture_test.go": []byte(s)})
		f := p.Files[0]
		var got map[string]string
		for _, decl := range f.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == "init" {
				res := c.planExternalStringInit(p, f, fn)
				if len(res) != 0 {
					got = map[string]string{}
					for v, data := range res {
						got[v.Name()] = string(data)
					}
				}
				break
			}
		}
		return got
	}
	if got := check(source); got["many"] != "\x00\xffabcabc" || got["repeated"] != "\x00\xff\x00\xff\x00\xff\x00\xff" {
		t.Fatalf("raw result: %q", got)
	}
	overshoot := strings.NewReplacer(`"\x00\xff"`, `"é"`, `"abc"`, `"ab"`, "< 8", "< 3", "%3", "%2", "8/len", "3/len").Replace(source)
	if got := check(overshoot); got["many"] != "éab" || got["repeated"] != "é" {
		t.Fatalf("overshoot result: %q", got)
	}
	for name, witness := range map[string]string{
		"nonprogress":    strings.Replace(source, `WriteString("abc")`, `WriteString("")`, 1),
		"wrong-receiver": strings.Replace(source, `b.WriteString("abc")`, `func(){ x:=&b; x.WriteString("abc") }()`, 1),
		"observer-init":  source + `var leakage = many`,
		"mutation":       strings.Replace(source, `return many,repeated`, `many = ""; return many,repeated`, 1),
		"address":        strings.Replace(source, `return many,repeated`, `_ = &many; return many,repeated`, 1),
		"large":          strings.Replace(source, `b.Len() < 8`, `b.Len() < 900000`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if got := check(witness); got != nil {
				t.Fatalf("unsafe init accepted: %q", got)
			}
		})
	}
}
