package readonly

import "io"

type remoteReaderAt struct {
	r io.ReaderAt
}

func (rr remoteReaderAt) ReadAt(p []byte, off int64) (int, error) {
	n, err := rr.r.ReadAt(p, off)
	if err == io.EOF && n == len(p) {
		return n, nil
	}
	return n, err
}
