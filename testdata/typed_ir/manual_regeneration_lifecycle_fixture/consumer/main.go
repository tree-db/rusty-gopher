package main

func observe(data []byte) {
	println(len(data), FoldSample(data))
}

func main() {
	input := []byte{100, 2, 5, 7, 11, 99}
	sample := input[1:5]
	observe(sample)
	input[3] = 13
	observe(sample)
	println(input[3], FoldSample(input[2:4]))
	observe(input[3:3])
}
