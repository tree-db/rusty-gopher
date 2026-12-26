package library

var value int64 = 19

func init() { value += 4 }

func Value() int64 { return value }

// The explicit scalar root selection must not expose this separate export.
func Unselected() int64 { return 999 }
