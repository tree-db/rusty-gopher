package library

import "errors"

var Unavailable = errors.New("unavailable")

type Token struct {
    label string
    closed bool
}

func NewToken(label string, available bool) (*Token, error) {
    if !available { return nil, Unavailable }
    return &Token{label: label}, nil
}

func (t *Token) Contents() []byte {
    if t.closed { return nil }
    return []byte(t.label)
}

func (t *Token) Close() bool {
    if t.closed { return false }
    t.closed = true
    return true
}
