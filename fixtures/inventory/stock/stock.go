package stock

type bin struct {
	name      string
	remaining int64
}

func New(name string, n int64) bin { return bin{name, n} }
func (b bin) Name() string         { return b.name }
func (b bin) Count() int64         { return b.remaining }
func (b bin) take(n int64) bin     { b.remaining -= n; return b }
