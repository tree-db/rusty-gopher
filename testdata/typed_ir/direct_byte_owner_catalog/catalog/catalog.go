package catalog

import "errors"

var ErrClosed = errors.New("byte catalog closed")
var ErrDisabled = errors.New("byte catalog disabled")

type Options struct {
	Seed    byte
	Enabled bool
}

type Catalog struct {
	entries [][]byte
	closed  bool
}

func Open(opts Options) (*Catalog, error) {
	if !opts.Enabled {
		return nil, ErrDisabled
	}
	return &Catalog{entries: [][]byte{{opts.Seed, opts.Seed + 1}, {}, {opts.Seed + 2}}}, nil
}

func (c *Catalog) Read(key []byte) ([]byte, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	index := -1
	if key != nil {
		if len(key) == 0 {
			index = 1
		} else if len(key) == 1 && key[0] == 'a' {
			index = 0
		} else if len(key) == 1 && key[0] == 'b' {
			index = 2
		}
	}
	if index < 0 {
		return nil, nil
	}
	value := c.entries[index]
	out := make([]byte, len(value))
	copy(out, value)
	return out, nil
}

func (c *Catalog) Has(key []byte) (bool, error) {
	if c == nil || c.closed {
		return false, ErrClosed
	}
	if key == nil {
		return false, nil
	}
	return len(key) == 0 || len(key) == 1 && (key[0] == 'a' || key[0] == 'b'), nil
}

func (c *Catalog) Close() error {
	if c == nil || c.closed {
		return nil
	}
	c.closed = true
	return nil
}
