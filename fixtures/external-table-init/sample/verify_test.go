package sample_test

import (
	"fmt"
	"testing"

	"example.org/external-table-fixture/sample"
)

func TestTableContent(t *testing.T) {
	if len(table) != 305 {
		t.Fatalf("fixture size: %d", len(table))
	}
	for j, row := range table {
		switch j {
		case 0:
			if row.text != "\xff\x00\xc3" || row.tick != -7 || !row.ok || row.tag != 255 {
				t.Fatal("first row bytes/scalars")
			}
		case 1:
			if row.text != "initial" || row.tick != -3 || row.ok || row.tag != 4 {
				t.Fatal("second row bytes/scalars")
			}
		default:
			i := (j - 2) / 3
			if row.tick != i {
				t.Fatal("loop index or append order")
			}
			switch (j - 2) % 3 {
			case 0:
				if !row.ok || row.tag != 5 || sample.ByteLength(row.text) != 2*i+3 {
					t.Fatal("first repeat row")
				}
				for k := range i {
					if row.text[2*k] != 195 || row.text[2*k+1] != 0 {
						t.Fatalf("byte repeat at %d", k)
					}
				}
				if row.text[2*i:] != "土" {
					t.Fatal("raw bytes followed by a multibyte suffix")
				}
			case 1:
				if row.ok || row.tag != 7 || sample.ByteLength(row.text) != 1+3*i || row.text[0] != 'x' {
					t.Fatal("second repeat row")
				}
				for k := range i {
					k = k*3 + 1
					if row.text[k:k+3] != "界" {
						t.Fatalf("multibyte repeat at %d", k)
					}
				}
			case 2:
				if !row.ok || row.tag != 9 || row.text != "!!" {
					t.Fatal("constant-count repeat row")
				}
			}
		}
	}
}

func TestOtherFixture(t *testing.T) {
	if len(other) != 2 {
		t.Fatal("independent init length")
	}
	for _, row := range other {
		if row.text != "second fixture" || row.tick != 8 || !row.ok || row.tag != 11 {
			t.Fatal("independent init value")
		}
	}
}

func ExampleByteLength() {
	fmt.Println(len(table), len(other), sample.ByteLength("土"))
	// Output: 305 2 3
}
