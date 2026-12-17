package lots

type Lot struct {
	Count, Rate int64
	Ready       bool
}
type Shelf struct {
	Lot  Lot
	Name string
}
