package main

type Seq2[K, V any] func(func(K, V) bool)

type Rows[K, V any] struct {
	keys []K
	values []V
	hits int
}

func (r *Rows[K, V]) Scan(yield func(K, V) bool) {
	for i := 0; i < len(r.keys); i++ {
		r.hits++
		if !yield(r.keys[i], r.values[i]) {
			return
		}
	}
}

func main() {
	rows := Rows[string, int]{
		keys: []string{"a", "b", "c", "d"},
		values: []int{2, 4, 8, 16},
	}
	var selected Seq2[string, int] = rows.Scan
	var saved [3]func() int
	pos, sum := 0, 0
	for key, value := range selected {
		saved[pos] = func() int { return value }
		pos++
		if key == "b" {
			continue
		}
		sum += value
		if key == "c" {
			break
		}
	}
	println(rows.hits, pos, sum, saved[0](), saved[1](), saved[2]())

	var key string
	value, count := 0, 0
	for key, value = range rows.Scan {
		count++
		if count == 2 {
			break
		}
	}
	println(rows.hits, key, value, count)
}
