package blocksource

import (
	"errors"
	"io"
	"os"
)

const BlockSize = 8

var ErrExtent = errors.New("invalid original block extent")
var ErrBounds = errors.New("block outside original snapshot")

// Reader owns one real read-only file and its immutable byte snapshot.
type Reader struct {
	file    *os.File
	data    []byte
	count   uint64
	verify  bool
	closed  bool
}

func OpenBlocks(path string, chunkBytes int64) (*Reader, error) {
	if chunkBytes <= 0 || chunkBytes%BlockSize != 0 {
		return nil, ErrExtent
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if info.Size() < 0 || info.Size()%BlockSize != 0 {
		_ = f.Close()
		return nil, ErrExtent
	}
	data, err := io.ReadAll(f)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if int64(len(data)) != info.Size() {
		_ = f.Close()
		return nil, ErrExtent
	}
	return &Reader{file: f, data: data, count: uint64(len(data) / BlockSize)}, nil
}

func (r *Reader) EnableCheck(verify bool) {
	r.verify = verify
}

func (r *Reader) Blocks() uint64 {
	return r.count
}

func (r *Reader) ReadBlock(id uint64) ([]byte, error) {
	if r.closed || id >= r.count {
		return nil, ErrBounds
	}
	lo := int(id) * BlockSize
	view := r.data[lo : lo+BlockSize]
	if r.verify {
		var sum byte
		for _, x := range view[:BlockSize-1] {
			sum += x
		}
		if sum != view[BlockSize-1] {
			return nil, ErrExtent
		}
	}
	return view, nil
}

func (r *Reader) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	r.data = nil
	return r.file.Close()
}
