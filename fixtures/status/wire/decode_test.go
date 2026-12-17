package wire

import "testing"

func TestPartialResults(t *testing.T) {
	v, err := Forward(1)
	if v != 7 || err == nil || err.Error() != "" {
		t.Fatal("empty error lost partial result")
	}
	v, err = Decode(2)
	if v != 5 || nil == err || err.Error() != "café ☃" {
		t.Fatal("unicode error")
	}
	if Scored(0) != 3 || Scored(2) != 14 {
		t.Fatal("forwarded call")
	}
}
func TestZeroAndCopy(t *testing.T) {
	var zero error
	v, retained := Decode(1)
	var keep error = retained
	v, retained = Forward(0)
	if v != 3 || retained != nil || zero != (nil) || keep == nil {
		t.Fatal("reference or zero value lost")
	}
	ignored, _ := Decode(2)
	if ignored != 5 {
		t.Fatal("blank error loses partial result")
	}
}
