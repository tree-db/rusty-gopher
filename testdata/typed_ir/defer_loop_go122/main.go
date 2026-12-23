package main

func note(label string, value int) { println(label, value) }

func classic() {
	for i:=0;i<3;i++ {
		defer note("argument",i)
		defer func(){note("capture",i)}()
	}
}

func ranged() {
	for _,v:=range []int{4,5,6} {
		defer note("range-argument",v)
		defer func(){note("range-capture",v)}()
	}
}

func result()(r int) {
	for i:=0;i<3;i++ {
		defer func(){r=r*10+i}()
	}
	return 7
}

func sampledCallable() {
	f:=func(v int){note("old",v)}
	defer f(1)
	f=func(v int){note("new",v)}
	defer f(2)
}

func main() {
	classic()
	ranged()
	println(result())
	sampledCallable()
}
