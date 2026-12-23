package main

func main() {
	text := "A\U0001F600\xff\uFFFD"
	keys, runes := 0, 0
	for at, value := range text {
		println(at, value)
		runes++
	}
	for at := range text {
		keys += at
	}
	steps := 0
	for range text {
		steps++
	}
	println(keys, runes, steps)
	bytes := []byte(text)
	bytes[0] = 'Z'
	replaced := string(bytes)
	println(len(text), text[0], replaced[0], len(replaced[1:3]))
}
