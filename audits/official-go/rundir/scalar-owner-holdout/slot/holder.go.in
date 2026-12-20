package slot
type Parcel[T any] struct {datum T}
func Peek[T any](ptr *Parcel[T]) T { return ptr.datum }
func Move[T any](ptr *Parcel[T], data T) { ptr.datum = data }
