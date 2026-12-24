package main
import "io"

type byteReader struct{ value byte }
func (r byteReader) Read(dst []byte) (int, error) {
    if len(dst) == 0 { return 0, nil }
    dst[0] = r.value
    return 1, nil
}
func main() {
    var source any = byteReader{65}
    selected, ok := source.(io.Reader)
    println(ok, selected != nil)
    again := source.(io.Reader)
    println(again != nil)
}
