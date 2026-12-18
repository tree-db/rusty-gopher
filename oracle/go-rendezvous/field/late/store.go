package late

type State struct{ Values []uint64 }

func Rebind(s *State, i int, next []uint64, mark []int) {
	s.Values[i] = replace(s, next, mark)
}
func replace(s *State, next []uint64, mark []int) uint64 {
	mark[0] = 1
	s.Values = next
	return 9
}
func Store(s *State, i int, mark []int) {
	s.Values[i] = ordinary(mark)
}
func ordinary(mark []int) uint64 {
	mark[0] = 2
	return 8
}
func Throw(s *State, i int, mark []int) {
	s.Values[i] = fail(mark)
}
func fail(mark []int) uint64 {
	mark[0] = 3
	panic("rhs")
}

func Append(s *State, next []uint64, mark []int) {
	s.Values = append(s.Values, replace(s, next, mark))
}
func AppendOrdinary(s *State, mark []int) {
	s.Values = append(s.Values, ordinary(mark))
}
func AppendThrow(s *State, mark []int) {
	s.Values = append(s.Values, fail(mark))
}
