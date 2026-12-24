package main

func main() {
	data := []byte{3, 5, 7, 11}
	println(FoldVisible(data), MixWord(9), CombineVisible(data))
	data[1] = 13
	println(FoldVisible(data), MixWord(0), CombineVisible(data))
	println(CombineVisible(data[:0]))
}
