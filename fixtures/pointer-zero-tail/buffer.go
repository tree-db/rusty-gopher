package buffer

type Buffer struct{ store []byte }

func New(store []byte) *Buffer { return &Buffer{store: store} }
func Extend(b *Buffer, n int, ref []byte) {
	b.store = append(b.store, make([]byte, n-len(ref))...)
}
func Get(b *Buffer) []byte { return b.store }
