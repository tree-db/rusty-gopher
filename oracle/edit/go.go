package main

import (
	"fmt"
	"gopher.example/edit-replay/cmd/internal/edit"
	"sort"
)

type Row struct {
	Key, Seq int
	Label    string
}
type Q []Row

func (q Q) Len() int           { fmt.Println("len", len(q)); return len(q) }
func (q Q) Less(i, j int) bool { fmt.Println("less", i, j); return q[i].Key < q[j].Key }
func (q Q) Swap(i, j int)      { fmt.Println("swap", i, j); q[i], q[j] = q[j], q[i] }
func once(q Q) Q               { fmt.Println("arg", len(q), q == nil); return q }

func sortTrace() {
	var absent Q
	sort.Stable(once(absent))
	sort.Stable(once(Q{}))
	for _, n := range []int{0, 1, 19, 20, 21, 39, 40, 41, 79, 80, 81, 121} {
		var q Q
		for i := 0; i < n; i++ {
			q = append(q, Row{Key: (7*i + 3*n) % 13, Seq: i, Label: "π"})
		}
		fmt.Println("start", n, cap(q))
		sort.Stable(once(q))
		for _, r := range q {
			fmt.Println("row", r.Key, r.Seq, r.Label)
		}
	}
}

func alias() {
	var a Q
	z := Q{}
	m := make(Q, 0)
	v := a[:0]
	fmt.Println(a == nil, z == nil, m == nil, v == nil, len(z), cap(m))
	q := Q{{1, 1, "old"}, {2, 2, "shared"}}
	h := q
	item := q[0]
	q[0] = Row{3, 3, "new"}
	fmt.Println(item.Key, item.Label, h[0].Key, h[0].Label)
	h = h[1:]
	h[0] = Row{4, 4, "through"}
	fmt.Println(q[1].Key, q[1].Label, len(q), len(h))
	q[0], q[0] = Row{5, 5, "one"}, Row{6, 6, "two"}
	fmt.Println(q[0].Key, q[0].Label)
	s := fmt.Sprintf("%s", "\xff")
	b := []byte(s)
	fmt.Println(len(b), b[0])
}

func edits() {
	for n := 1; n <= 97; n++ {
		base := []byte("abcdefghijklmnopqrstuvwx")
		b := edit.NewBuffer(base)
		base[n%len(base)] = byte(n)
		for k := 0; k < 8; k++ {
			pos := ((3*k + n) % 8) * 3
			b.Insert(pos, "λ")
			b.Insert(pos, "\xff")
			b.Replace(pos, pos+1, "-")
			if k%2 == 0 {
				b.Delete(pos+1, pos+2)
			}
		}
		got := b.Bytes()
		fmt.Println("edit", n, len(got))
		for i, x := range got {
			fmt.Println(i, x)
		}
		if b.String() != string(got) {
			panic("nonrepeatable edit")
		}
	}
}

func main() { sortTrace(); alias(); edits() }
