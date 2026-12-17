package wire

import problem "errors"

func Decode(kind int64) (int64, error) {
	if kind == 0 {
		return 3, nil
	}
	if kind == 1 {
		return 7, problem.New("")
	}
	return 5, problem.New("café ☃")
}
func Forward(kind int64) (int64, error) { return Decode(kind) }
func Score(v int64, err error) int64 {
	if (nil) == err {
		return v
	}
	return v + int64(len(err.Error()))
}
func Scored(kind int64) int64 { return Score(Forward(kind)) }
