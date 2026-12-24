package main

func produce(log *[]int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i:=0;i<5;i++ {
			*log=append(*log,i)
			if !yield(i) {
				*log=append(*log,90+i)
				return
			}
			*log=append(*log,20+i)
		}
	}
}

func pairs(yield func(string,int) bool) {
	if !yield("a",2) {return}
	if !yield("b",4) {return}
	yield("c",8)
}

func ticks(yield func() bool) {
	for i:=0;i<4;i++ {if !yield(){return}}
}

func main() {
	log:=[]int{}
	var calls []func()int
	sum:=0
	for x:=range produce(&log) {
		calls=append(calls,func()int{return x})
		sum+=x
		if x==1 {continue}
		if x==3 {break}
		log=append(log,10+x)
	}
	println(sum,calls[0](),calls[1](),calls[2](),calls[3]())
	println(len(log),log[0],log[1],log[2],log[3],log[4],log[5],log[6],log[7],log[8],log[9])

	var key string
	value,total:=0,0
	for key,value=range pairs {
		total+=value
		if key=="b" {break}
	}
	println(key,value,total)

	n:=0
	for range ticks {
		n++
		if n==2 {break}
	}
	println(n)
}
