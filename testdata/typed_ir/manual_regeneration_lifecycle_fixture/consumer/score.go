package main

// FoldSample returns the weighted sum of the bytes in the visible slice.
func FoldSample(data []byte) uint32 {
	var sum uint32
	for i, value := range data {
		sum += uint32(i+1) * uint32(value)
	}
	return sum
}
