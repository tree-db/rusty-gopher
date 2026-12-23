package compiler

import (
	"go/types"
	"testing"
)

func TestEagerByteHeaderRosterUsesSameLiveAddressedSlots(t *testing.T) {
	_, p, _ := checkEagerLiteralTest(t, `package registry
var fixed = fresh("0")
var first = fresh("1")
var second = []byte(nil)
func fresh(s string) []byte { return []byte("<" + s + ">") }
func copyHeaders(s string) {
	for _, dst := range []*[]byte{&second, &first} {
		if s == "" { *dst = nil } else { *dst = fresh(s) }
	}
}
func consume(b []byte) {}
func reads() { consume(fixed); consume(first); consume(second) }
func init() {}
`)
	setter, _ := p.Type.Scope().Lookup("copyHeaders").(*types.Func)
	q := planEagerByteHeaderRoster(p, p.Files[0], setter)
	if q == nil || len(q.slots) != 3 || len(q.order) != 2 ||
		len(q.reads) != 3 || len(q.writes) != 2 || q.target == nil {
		t.Fatalf("lost actual typed global slice initializers/addresses/reads/writes: %#v", q)
	}
	if q.order[0].Name() != "second" || q.order[1].Name() != "first" ||
		q.slots[q.order[0]].ctor != nil || q.slots[q.order[1]].ctor == nil {
		t.Fatal("source roster order or actual nil/constructor distinction changed")
	}
}

func TestEagerByteHeaderRosterRejectsEscapedOrUnprovedSlots(t *testing.T) {
	for _, variant := range []string{
		`for _, dst := range []*[]byte{&slot} { escape(dst) }`,
		`for _, dst := range []*[]byte{&slot, &slot} { *dst = fresh(s) }`,
		`for _, dst := range []*[]byte{&slot} { *dst = fresh(s); escape(dst) }`,
		`for _, dst := range []*[]byte{&slot} { *dst = fresh(s) }; escape(&slot)`,
		`for _, dst := range []*[]byte{&slot} { *dst = fresh(s) }; _ = slot`,
	} {
		_, p, _ := checkEagerLiteralTest(t, "package registry\nvar slot=fresh(\"1\")\n"+
			"func fresh(s string) []byte { return []byte(\"<\"+s+\">\") }\n"+
			"func escape(p *[]byte) {}\nfunc update(s string) { "+variant+" }\nfunc init() {}\n")
		setter, _ := p.Type.Scope().Lookup("update").(*types.Func)
		if q := planEagerByteHeaderRoster(p, p.Files[0], setter); q != nil {
			t.Fatalf("claimed an unproved slot address/header use: %s", variant)
		}
	}
}
