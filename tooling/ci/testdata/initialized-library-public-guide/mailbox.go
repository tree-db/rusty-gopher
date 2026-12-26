package mailbox

import "errors"

var Missing = errors.New("missing")
var epoch = 8

func init() { epoch++ }

type Mailbox struct {
    value []byte
    version int
    closed bool
}

func Open(seed int) *Mailbox {
    if seed < 0 { return nil }
    return &Mailbox{version: epoch + seed}
}

func (m *Mailbox) Version() int { return m.version }

func (m *Mailbox) Store(value []byte) int {
    if m.closed { return -1 }
    m.value = value
    return len(m.value)
}

func (m *Mailbox) Snapshot() []byte {
    if m.closed { return nil }
    return m.value
}

func (m *Mailbox) Read(partial bool) ([]byte, error) {
    if m.closed { return nil, Missing }
    if partial { return m.value, Missing }
    return m.value, nil
}

func (m *Mailbox) Close() bool {
    if m.closed { return false }
    m.closed = true
    return true
}
