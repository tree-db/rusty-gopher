package main

func main() {
	m := Meter{Base: 5, Step: 3}
	println(m.Add(4), m.Base, m.Scale(2), Combine(m, 2))
	got := sample(&m).Add(bump(&m))
	println(got, m.Base, m.Step, Combine(m, 1))
}
