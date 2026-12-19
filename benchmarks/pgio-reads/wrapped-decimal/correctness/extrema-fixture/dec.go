package probe

import ("errors";"fmt")

func Signed(a int8, b int16, c int32, d int64, e int) error {
 return fmt.Errorf("%d|%d|%d|%d|%d",a,b,c,d,e)
}
func Unsigned(a uint8, b uint16, c uint32, d uint64, e uint) error {
 return fmt.Errorf("%d|%d|%d|%d|%d",a,b,c,d,e)
}
func Cause(s string) error { return errors.New(s) }
func Decorate(a int64, x error, b uint64) error {
 return fmt.Errorf("%d [%w] %d", a,x,b)
}
func Text(x error) string { return x.Error() }
func Link(x, cause error) bool { return errors.Unwrap(x)==cause && errors.Is(x,cause) }
