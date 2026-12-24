package main

import "example.test/cross-package-record-transfer/records"

func main() {
	back := []int{10, 20, 30}
	value := 40
	p := records.Make([2]int{1, 2}, back, &value)
	q := records.Update(p, 7, 8, 9)
	println(p.Fixed[0], q.Fixed[0], p.View[1], q.View[0], len(p.View), len(q.View), value)

	fixed, view, link := records.Expose(q)
	fixed[1] = 11
	view[0] = 12
	*link = 13
	println(q.Fixed[1], fixed[1], back[1], p.View[1], q.View[0], value, link == p.Link)

	table := map[string]records.Packet[int]{"packet": q}
	r := table["packet"]
	r.Fixed[0] = 14
	r.View[0] = 15
	*r.Link = 16
	r.View = nil
	kept := table["packet"]
	println(kept.Fixed[0], r.Fixed[0], len(kept.View), len(r.View), back[1], value)

	window := q.Fixed[:]
	address := &window[0]
	snapshot := q
	records.Replace(&q, p)
	println(window[0], *address, q.Fixed[0], snapshot.Fixed[0], address == &q.Fixed[0], q.View[0], snapshot.View[0])
}
