package main

func FoldVisible(data []byte) uint32 {
	var sum uint32
	for i, value := range data {
		sum += uint32(i+1) * uint32(value)
	}
	return sum
}

func MixWord(value uint32) uint32 {
	return value*3 + 7
}

func CombineVisible(data []byte) uint32 {
	return MixWord(FoldVisible(data)) + uint32(len(data))
}
