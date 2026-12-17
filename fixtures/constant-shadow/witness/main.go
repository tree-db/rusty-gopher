package main

const s1 = 2

func read(b []byte) byte {
 s1 := b[0]
 return s1
}
func constant() int { return s1 }
func main() { println(read([]byte{173}), constant()) }
