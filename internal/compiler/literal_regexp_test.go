package compiler

import "testing"

// These particular Go regexp APIs return nil or a slice with at least one
// element, not a nonnil zero-length slice. Check literal empty shape as well
// as nil in the constructor, independent of the stock API's current output.
func TestLiteralRegexpTypedEmptySlices(t *testing.T) {
	for name, element := range map[string]string{
		"index": rxIntElement, "string": rxStringElement,
		"row": rxRowElement, "byte": rxByteElement,
	} {
		t.Run(name, func(t *testing.T) {
			head := "crate::go_slice::Slice::<" + element + ">"
			if got := rxSlice(element, true, nil); !got.slice || got.value != head+"::default()" {
				t.Fatalf("nil lowered to %q (slice %v)", got.value, got.slice)
			}
			if got := rxSlice(element, false, []string{}); !got.slice || got.value != head+"::literal(vec![])" {
				t.Fatalf("nonnil empty lowered to %q (slice %v)", got.value, got.slice)
			}
		})
	}
}
