package roster

type Cursor interface {
	Read() ([]byte, error)
	Has() (bool, error)
	Next() error
	Seek(index int) error
	View() ([]byte, error)
	Copy(dst []byte) ([]byte, error)
	Close() error
}

type RosterCursor struct {
	parent *Roster
	index int
	closed bool
}

func (c *RosterCursor) Read() ([]byte, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	return c.parent.Read(c.index)
}

func (c *RosterCursor) Has() (bool, error) {
	if c == nil || c.closed {
		return false, ErrClosed
	}
	return c.parent.Has(c.index)
}

func (c *RosterCursor) Next() error {
	if c == nil || c.closed || c.parent == nil || c.parent.closed {
		return ErrClosed
	}
	c.index++
	return nil
}

func (c *RosterCursor) Seek(index int) error {
	if c == nil || c.closed || c.parent == nil || c.parent.closed {
		return ErrClosed
	}
	c.index = index
	return nil
}

// View exposes the current read-only row until cursor reposition/close.
func (c *RosterCursor) View() ([]byte, error) {
	if c == nil || c.closed || c.parent == nil || c.parent.closed {
		return nil, ErrClosed
	}
	if c.index < 0 || c.index >= len(c.parent.rows) {
		return nil, nil
	}
	return c.parent.rows[c.index], nil
}

// Copy is ordinary generated-capable source, not a hand resource method.
func (c *RosterCursor) Copy(dst []byte) ([]byte, error) {
	v, err := c.View()
	if err != nil {
		return nil, err
	}
	if v == nil {
		return nil, nil
	}
	return append(dst[:0], v...), nil
}

func (c *RosterCursor) Close() error {
	if c == nil || c.closed {
		return nil
	}
	c.closed = true
	return nil
}
