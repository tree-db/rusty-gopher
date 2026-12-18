package ordered

import (
	"example.org/ordered-slice-reads/fakeslices"
	orderedSlices "slices"
)

func Ints(values []int, target int) (int, bool, bool) {
	index, found := orderedSlices.BinarySearch[[]int, int](values, target)
	return index, found, orderedSlices.IsSorted(values)
}

func Uint64s(values []uint64, target uint64) (int, bool, bool) {
	index, found := orderedSlices.BinarySearch(values, target)
	return index, found, orderedSlices.IsSorted(values)
}

func Strings(values []string, target string) (int, bool, bool) {
	index, found := orderedSlices.BinarySearch(values, target)
	return index, found, orderedSlices.IsSorted(values)
}

func Floats(values []float64, target float64) (int, bool, bool) {
	index, found := orderedSlices.BinarySearch(values, target)
	return index, found, orderedSlices.IsSorted(values)
}

func Bytes(s string, target byte) (int, bool, bool) {
	index, found := orderedSlices.BinarySearch([]byte(s), target)
	return index, found, orderedSlices.IsSorted([]byte(s))
}

func changeFirst(values []int) int {
	values[0] = values[0] + 1
	return values[0]
}

func LiveAlias() (int, bool, int, int) {
	values := []int{-5, 1, 2, 4, 5}
	sub := values[1:4:4]
	index, found := orderedSlices.BinarySearch(sub, changeFirst(sub))
	return index, found, values[1], values[4]
}

func Fake() (int, bool, bool) {
	index, found := fakeslices.BinarySearch([]int{1, 2}, 1)
	return index, found, fakeslices.IsSorted([]int{1, 2})
}
