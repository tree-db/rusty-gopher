package readonly

import (
	"errors"
	"io"
)

type qualificationReaderAt struct {
	n int
	err error
	seed byte
	calls int
	offset int64
}

func (r *qualificationReaderAt) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	r.offset = off
	for i := 0; i < r.n && i < len(p); i++ {
		p[i] = r.seed + byte(i)
	}
	return r.n, r.err
}

func qualificationRemoteCase(label string, width int, n int, input error, equalTextOther error, seed byte, off int64) {
	backing := [5]byte{9, 7, 7, 7, 8}
	p := backing[1:1+width]
	owner := &qualificationReaderAt{n: n, err: input, seed: seed}
	adapter := remoteReaderAt{r: owner}
	result, failure := adapter.ReadAt(p, off)
	print(label, ":", result, ":", failure == nil, ":", failure == io.EOF, ":", failure == input, ":", failure == equalTextOther, ":", owner.calls, ":", owner.offset, ":", len(p))
	for i := 0; i < len(backing); i++ {
		print(":", int(backing[i]))
	}
	println()
}

func QualificationRemoteReaderAt() {
	other := errors.New("EOF")
	equalTextOther := errors.New("EOF")
	qualificationRemoteCase("full-eof", 3, 3, io.EOF, equalTextOther, 40, 17)
	qualificationRemoteCase("partial-eof", 3, 2, io.EOF, equalTextOther, 50, 18)
	qualificationRemoteCase("full-nil", 3, 3, nil, equalTextOther, 60, 19)
	qualificationRemoteCase("full-same-text", 3, 3, other, equalTextOther, 70, 20)
	qualificationRemoteCase("partial-same-text", 3, 1, other, equalTextOther, 80, 21)
	qualificationRemoteCase("zero-eof", 0, 0, io.EOF, equalTextOther, 90, 22)
	qualificationRemoteCase("zero-nil", 0, 0, nil, equalTextOther, 100, 23)
	qualificationRemoteCase("negative-offset-other", 3, 0, other, equalTextOther, 110, -5)
}
