package endian

import "testing"

func TestStorageBytes(t *testing.T) {
	{
		b := make([]byte, 4)
		b[0] = 3
		b[3] = 5
		PutBE16(b, 4370)
		if ReadBE16(b) != 4370 || b[0] != 3 || b[3] != 5 {
			t.Fatal("BE16 round trip or guard")
		}
		if b[1] != 17 {
			t.Fatal("BE16 wrong bytes")
		}
		if b[2] != 18 {
			t.Fatal("BE16 wrong bytes")
		}
	}
	{
		b := make([]byte, 6)
		b[0] = 3
		b[5] = 5
		PutBE32(b, 286397204)
		if ReadBE32(b) != 286397204 || b[0] != 3 || b[5] != 5 {
			t.Fatal("BE32 round trip or guard")
		}
		if b[1] != 17 {
			t.Fatal("BE32 wrong bytes")
		}
		if b[2] != 18 {
			t.Fatal("BE32 wrong bytes")
		}
		if b[3] != 19 {
			t.Fatal("BE32 wrong bytes")
		}
		if b[4] != 20 {
			t.Fatal("BE32 wrong bytes")
		}
	}
	{
		b := make([]byte, 10)
		b[0] = 3
		b[9] = 5
		PutBE64(b, 1230066625199609624)
		if ReadBE64(b) != 1230066625199609624 || b[0] != 3 || b[9] != 5 {
			t.Fatal("BE64 round trip or guard")
		}
		if b[1] != 17 {
			t.Fatal("BE64 wrong bytes")
		}
		if b[2] != 18 {
			t.Fatal("BE64 wrong bytes")
		}
		if b[3] != 19 {
			t.Fatal("BE64 wrong bytes")
		}
		if b[4] != 20 {
			t.Fatal("BE64 wrong bytes")
		}
		if b[5] != 21 {
			t.Fatal("BE64 wrong bytes")
		}
		if b[6] != 22 {
			t.Fatal("BE64 wrong bytes")
		}
		if b[7] != 23 {
			t.Fatal("BE64 wrong bytes")
		}
		if b[8] != 24 {
			t.Fatal("BE64 wrong bytes")
		}
	}
	{
		b := make([]byte, 4)
		b[0] = 3
		b[3] = 5
		PutLE16(b, 4625)
		if ReadLE16(b) != 4625 || b[0] != 3 || b[3] != 5 {
			t.Fatal("LE16 round trip or guard")
		}
		if b[1] != 17 {
			t.Fatal("LE16 wrong bytes")
		}
		if b[2] != 18 {
			t.Fatal("LE16 wrong bytes")
		}
	}
	{
		b := make([]byte, 6)
		b[0] = 3
		b[5] = 5
		PutLE32(b, 336794129)
		if ReadLE32(b) != 336794129 || b[0] != 3 || b[5] != 5 {
			t.Fatal("LE32 round trip or guard")
		}
		if b[1] != 17 {
			t.Fatal("LE32 wrong bytes")
		}
		if b[2] != 18 {
			t.Fatal("LE32 wrong bytes")
		}
		if b[3] != 19 {
			t.Fatal("LE32 wrong bytes")
		}
		if b[4] != 20 {
			t.Fatal("LE32 wrong bytes")
		}
	}
	{
		b := make([]byte, 10)
		b[0] = 3
		b[9] = 5
		PutLE64(b, 1735880461161533969)
		if ReadLE64(b) != 1735880461161533969 || b[0] != 3 || b[9] != 5 {
			t.Fatal("LE64 round trip or guard")
		}
		if b[1] != 17 {
			t.Fatal("LE64 wrong bytes")
		}
		if b[2] != 18 {
			t.Fatal("LE64 wrong bytes")
		}
		if b[3] != 19 {
			t.Fatal("LE64 wrong bytes")
		}
		if b[4] != 20 {
			t.Fatal("LE64 wrong bytes")
		}
		if b[5] != 21 {
			t.Fatal("LE64 wrong bytes")
		}
		if b[6] != 22 {
			t.Fatal("LE64 wrong bytes")
		}
		if b[7] != 23 {
			t.Fatal("LE64 wrong bytes")
		}
		if b[8] != 24 {
			t.Fatal("LE64 wrong bytes")
		}
	}
}
