package main

type Wire struct {
	Fixed [2]int `json:"fixed"`
	View []int `json:"view"`
	Ref *int `json:"ref"`
	Shared map[string]int `json:"shared"`
}
type Record struct {
	Fixed [2]int
	View []int
	Ref *int
	Shared map[string]int
}

var calls int
func sample(w Wire) Wire {
	calls++
	return w
}

func main() {
	backing := []int{10, 20}
	value := 30
	w := Wire{Fixed: [2]int{1, 2}, View: backing, Ref: &value, Shared: map[string]int{"x": 40}}
	r := Record(sample(w))
	r.Fixed[0] = 7
	r.View[0] = 8
	*r.Ref = 9
	r.Shared["x"] = 10
	println(w.Fixed[0], r.Fixed[0], w.View[0], value, w.Shared["x"], calls, r.Ref == w.Ref)

	var u struct {
		Fixed [2]int
		View []int
		Ref *int
		Shared map[string]int
	} = r
	u.Fixed[1] = 11
	u.View[1] = 12
	u.Shared["x"] = 13
	println(r.Fixed[1], u.Fixed[1], backing[1], w.View[1], r.Shared["x"], len(u.View))

	var round Record = u
	round.View = nil
	v := Wire(round)
	v.Fixed[0] = 14
	*v.Ref = 15
	v.Shared["x"] = 16
	println(round.Fixed[0], v.Fixed[0], len(v.View), v.View == nil, len(u.View), value, r.Shared["x"])

	type EmptyA struct{}
	type EmptyB struct{}
	println(EmptyB(EmptyA{}) == EmptyB{})
}
