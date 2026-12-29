package slug

import "testing"

func TestSlug(t *testing.T) {
    a, b := Word('Ä')
    c, d := Word('Ⅲ')
    e, f := Word('!')
    if !a || b != 'ä' || !c || d != 'ⅲ' || e || f != '!' || Lower("Å") != "å" {
        t.Fatal("classification or case")
    }
}
