package bytescope

func Fill(d []byte, b byte) {
	for i := range d {
		d[i] = b
	}
}

// The result may depend on a previous write through another header.
func CopyForward(d, s []byte) {
	for i := range d {
		d[i] = s[i]
	}
}

// The target header is rebound; range retains the original length.
func Shrink(d []byte, b byte) {
	for i := range d {
		if i == 0 {
			d = d[:1]
		}
		d[i] = b
	}
}

// RHS effects must remain inside the loop: it need not run on empty input.
func advance(d []byte) byte { d[0]++; return d[0] }
func Effect(d []byte, b byte) {
	for i := range d {
		d[i] = advance(d) + b
	}
}
func Different(d []byte, b byte) {
	for i := range d {
		d[i] = d[0] + byte(i) + b
	}
}
