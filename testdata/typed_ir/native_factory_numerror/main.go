package main

import (
	"errors"

	"example/native-factory-numerror/maker"
)

func main() {
	first := errors.New("first")
	second := errors.New("second")
	third := errors.New("third")

	record := maker.Make("oak", first)
	text := maker.Pass(record).Error
	unwrap := maker.Pass(record).Unwrap
	println(text(), unwrap() == first)

	// The retained methods observe the actual live exported fields.
	record.Func = "Again"
	record.Num = "line\tend"
	record.Err = second
	println(text(), unwrap() == second)

	// Rebinding the variable does not retarget the sampled methods.
	record = maker.Make("elm", third)
	println(text(), unwrap() == second)
	println(maker.Pass(record).Error(), maker.Pass(record).Unwrap() == third)
}
