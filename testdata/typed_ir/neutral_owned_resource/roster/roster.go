package roster

import "errors"

var ErrClosed = errors.New("roster closed")
var ErrDisabled = errors.New("roster disabled")

type Options struct {
	Seed byte
	Enabled bool
}

type Roster struct {
	rows [][]byte
	closed bool
}

func Open(opts Options) (*Roster, error) {
	if !opts.Enabled {
		return nil, ErrDisabled
	}
	return &Roster{rows: [][]byte{{opts.Seed, opts.Seed + 1}, {}, {opts.Seed + 2}}}, nil
}

func (r *Roster) Read(index int) ([]byte, error) {
	if r == nil || r.closed {
		return nil, ErrClosed
	}
	if index < 0 || index >= len(r.rows) {
		return nil, nil
	}
	v := r.rows[index]
	out := make([]byte, len(v))
	copy(out, v)
	return out, nil
}

func (r *Roster) Has(index int) (bool, error) {
	if r == nil || r.closed {
		return false, ErrClosed
	}
	return index >= 0 && index < len(r.rows), nil
}

func (r *Roster) Cursor() (Cursor, error) {
	if r == nil || r.closed {
		return nil, ErrClosed
	}
	return &RosterCursor{parent: r}, nil
}

func (r *Roster) Close() error {
	if r == nil || r.closed {
		return nil
	}
	r.closed = true
	return nil
}
