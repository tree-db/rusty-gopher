package mixedrows

import (
	"bytes"
	"errors"
	"testing"
)

func TestReject(t *testing.T) {
    n, shadowErr := shadowSameLeaf()
    if n != 7 || !errors.Is(shadowErr, badWhole) {
        t.Fatal("same-leaf shadow changed error identity")
    }
    {
        badEndian := 9
        if badEndian != 9 {
            t.Fatal("cross-leaf shadow changed local value")
        }
    }

	data := []byte{7, 255, 1}
	rows := []struct {
		name string
		key  []byte
		want error
	}{
		{name: "static", key: marker[:], want: badWhole},
		{name: "truncated", key: data[:len(data)-1], want: badOther},
		{name: "copied and extended", key: append(append([]byte(nil), data...), 0), want: badEndian},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			prefix := []byte{'k', 0, 255}
			got, err := rejectAppend(prefix, row.key)
			if !errors.Is(err, row.want) {
				t.Fatalf("wrong error %v vs %v", err, row.want)
			}
			if !bytes.Equal(got, []byte{'k', 0, 255}) || !bytes.Equal(prefix, []byte{'k', 0, 255}) {
				t.Fatal("destination changed")
			}
		})
	}
}
