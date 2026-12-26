package main

func calculate(pc, match int) int {
	total := pc
	total_2 := match
	t_1 := 0
	goDeferred := 0
	{
		total := pc + 1
		pc = total
	}
	return total + total_2 + pc + t_1 + goDeferred
}

func counter(n int) func(int) int {
	return func(add int) int {
		n += add
		{
			n := 3
			println(n)
		}
		return n
	}
}

func main() {
	println(calculate(3, 5))
	c := counter(4)
	println(c(2), c(1))
	println("\x00rg_local:1:1\x00 v_4_g_helper")
}
