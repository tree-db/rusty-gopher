package maker

import "strconv"

func Make(raw string, cause error) *strconv.NumError {
	return &strconv.NumError{Func: "Construct", Num: raw, Err: cause}
}

func Pass(value *strconv.NumError) *strconv.NumError {
	return value
}
