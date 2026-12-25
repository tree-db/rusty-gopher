package catalog

import "errors"

var ErrClosed = errors.New("catalog closed")
var ErrDisabled = errors.New("catalog disabled")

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

func (c *Catalog) Read(index int) ([]byte, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	if index < 0 || index >= len(c.entries) {
		return nil, nil
	}
	value := c.entries[index]
	out := make([]byte, len(value))
	copy(out, value)
	return out, nil
}

func (c *Catalog) Has(index int) (bool, error) {
	if c == nil || c.closed {
		return false, ErrClosed
	}
	return index >= 0 && index < len(c.entries), nil
}

func (c *Catalog) Close() error {
	if c == nil || c.closed {
		return nil
	}
	c.closed = true
	return nil
}
