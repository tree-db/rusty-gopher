package scrub

type ByteWindow []byte

func Window(s []byte, low, high, max int) { clear(s[low:high:max]) }
func Bytes(s []byte)                      { clear(s) }
func Float32s(s []float32)                { clear(s) }
func Float64s(s []float64)                { clear(s) }
func Strings(s []string)                  { clear(s) }
func Nested(s [][]byte)                   { clear(s[:1]) }
func ThroughPointer(s *ByteWindow)        { clear((*s)[1:3]) }

func Array() byte {
	a := [4]byte{1, 2, 3, 4}
	clear(a[1:3])
	return a[0] + a[1] + a[2] + a[3]
}

func selected(s, calls []byte) []byte {
	calls[0]++
	return s[1:3]
}
func SelectedSlice(s, calls []byte) { clear(selected(s, calls)) }

func lo(calls []byte, x int) int {
	calls[0] = 10*calls[0] + 1
	return x
}
func hi(calls []byte) int {
	calls[0] = 10*calls[0] + 2
	return 3
}
func StagedBounds(s, calls []byte, lower int) { clear(s[lo(calls, lower):hi(calls)]) }
