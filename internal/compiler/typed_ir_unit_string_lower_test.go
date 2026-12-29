package compiler

import "testing"

func TestTypedIRUnitStringLower(t *testing.T) {
	const body = `package offset
import s "strings"
func Fold(x string) string { return s.ToLower(x) }
func ToLower(x int) int { return x+1 }
`
	const original = `package offset
import "testing"
func TestCase(t *testing.T) {
    x := "BÄ"
    if Fold(x) != "bä" || x != "BÄ" || Fold("AZ") != "az" ||
       Fold("") != "" || Fold("same") != "same" || Fold("KK") != "kk" ||
       Fold("𐐀") != "𐐨" || Fold("A\x00B") != "a\x00b" ||
       Fold("A\xffZ") != "a�z" || ToLower(3) != 4 { t.Fatal("case") }
}
`
	const mixed = `package offset
import ("testing"; "strings")
func TestMixed(t *testing.T) {
    if strings.Index(Fold(strings.Repeat("K", 8)+"Ä"), "ä") != 8 { t.Fatal("fold and search") }
}
`
	const unsupported = `package offset
import ("testing"; "strings")
func TestAnother(t *testing.T) {
    if !strings.EqualFold(Fold("A"), "A") { t.Fatal("fold") }
}
`
	checkTypedIRStringUnits(t, true, []stringUnitCase{
		{"lower", body, original, ""},
		{"mixed", body, mixed, ""},
		{"unsupported", body, unsupported, "different actual selected ordinary stock profile"},
	})
}
