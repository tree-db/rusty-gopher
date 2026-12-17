package shape

import "testing"

func TestValueReceiver(t *testing.T) {
	p := Point{X: 3, Y: 4}
	q := p.Shift(5, 6)
	if p.X != 3 || q.X != 8 || q.Y != 10 {
		t.Fatal("wrong shifted copy")
	}
	r := Rect{Origin: p}
	if r.Shift(2).Origin.X != 5 || r.Origin.X != 3 {
		t.Fatal("wrong nested copy")
	}
	if p.Token() != 7 || p.Code() != 8 || p.init() != 3 || Shift(3) != 4 {
		t.Fatal("wrong method namespace")
	}
}
func (Point) TestHelper() int64 { return 23 }
func TestInternalHelper(t *testing.T) {
	if (Point{}).TestHelper() != 23 {
		t.Fatal("method in a test file was not callable")
	}
}
