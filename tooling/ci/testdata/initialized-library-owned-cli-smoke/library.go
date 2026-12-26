package smoke

import "errors"

var retained, retainedKey []byte
var Missing = errors.New("missing")

func Remember(key, value []byte) []byte {
    if len(key)>0 {key[0]=5}
    if len(value)>0 {value[0]++}
    retainedKey=key
    retained=value
    return value
}
func Current() []byte {return retained}
func CurrentKey() []byte {return retainedKey}
func Pair(ok bool) ([]byte,error) {
    if ok {return retained,nil}
    return retained,Missing
}
func BadSnapshot() int {return 3}
