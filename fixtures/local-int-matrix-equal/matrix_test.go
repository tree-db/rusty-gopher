package matrix

import (
	"reflect"
	"testing"
)

func TestNilAndEmptyMatrices(t *testing.T) {
	var nilMatrix [][]int
	emptyA := [][]int{}
	emptyB := [][]int{}
	if !reflect.DeepEqual(nilMatrix, nilMatrix) {
		t.Fatal("nil matrices differ")
	}
	if reflect.DeepEqual(nilMatrix, emptyA) {
		t.Fatal("nil and allocated-empty matrices compare equal")
	}
	if !reflect.DeepEqual(emptyA, emptyB) {
		t.Fatal("allocated-empty matrices differ")
	}
	nilRows := [][]int{nil}
	emptyRows := [][]int{{}}
	otherNilRows := [][]int{nil}
	if reflect.DeepEqual(nilRows, emptyRows) {
		t.Fatal("nil and allocated-empty rows compare equal")
	}
	if !reflect.DeepEqual(nilRows, otherNilRows) {
		t.Fatal("separately allocated matrices with nil rows differ")
	}
}

func TestJaggedMatrixContents(t *testing.T) {
	a := [][]int{{1, -7}, nil, {}, {42}}
	identical := [][]int{{1, -7}, nil, {}, {42}}
	fewerRows := [][]int{{1, -7}, nil, {}}
	shorterRow := [][]int{{1}, nil, {}, {42}}
	differentCell := [][]int{{1, -8}, nil, {}, {42}}
	swappedRows := [][]int{{1, -7}, {}, nil, {42}}
	if !reflect.DeepEqual(a, identical) {
		t.Fatal("equal jagged contents differ")
	}
	if reflect.DeepEqual(a, fewerRows) {
		t.Fatal("different outer lengths compare equal")
	}
	if reflect.DeepEqual(a, shorterRow) {
		t.Fatal("different row lengths compare equal")
	}
	if reflect.DeepEqual(a, differentCell) {
		t.Fatal("different cell values compare equal")
	}
	if reflect.DeepEqual(a, swappedRows) {
		t.Fatal("changed row order compares equal")
	}
}

func TestAliasedMatrixWindows(t *testing.T) {
	backing := []int{99, 5, 5, 5, 77}
	left := backing[1:3]
	right := backing[2:4]
	full := [][]int{{-88}, left, nil, {88}}
	view := full[1:3]
	alias := view
	overlap := [][]int{right, nil}
	independent := [][]int{{5, 5}, nil}
	if !reflect.DeepEqual(view, alias) {
		t.Fatal("aliased outer view differs")
	}
	if !reflect.DeepEqual(view, overlap) {
		t.Fatal("overlapping live row windows differ")
	}
	if !reflect.DeepEqual(view, independent) {
		t.Fatal("hidden backing data leaked into equality")
	}
}
