package ops

type Number interface { ~int | ~int64 }

type Counter[T Number] struct { N T }

func (c Counter[T]) Value() T { return c.N }

func (c *Counter[T]) Add(ds ...T) T {
	for _, d := range ds { c.N += d }
	return c.N
}

func (c *Counter[T]) ReplaceFirst(ds ...T) T {
	old := ds[0]
	ds[0] = c.N
	return old
}

func (c Counter[T]) Relay() func(T) T {
	return func(delta T) T {
		c.N += delta
		return c.N
	}
}

type Embedded[T Number] struct { *Counter[T] }

func Fold[T any, U any](xs []T, start U, f func(U, T) U) U {
	for _, x := range xs { start = f(start, x) }
	return start
}

func Identity[T any](x T) T { return x }
