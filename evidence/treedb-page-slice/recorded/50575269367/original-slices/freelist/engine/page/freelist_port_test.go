package page

import "testing"

func TestFreelistDurableBytes(t *testing.T) {
    for n := 0; n <= MaxFreeIDs; n++ {
        next := uint64(0xfedcba9876543210) + uint64(n)
        ids := make([]uint64, n)
        for i := 0; i < n; i++ {
            ids[i] = uint64(i+1) * uint64(0x9e3779b97f4a7c15)
        }
        buf := make([]byte, 4082)
        for i := 0; i < len(buf); i++ { buf[i] = 0xa7 }
        body := FreelistPageBody{NextPageID: next, FreeIDs: ids}
        body.Encode(buf[1:4081])
        if buf[0] != 0xa7 || buf[4081] != 0xa7 { t.Fatal("boundary overwritten") }
        for i := 0; i < 8; i++ { if buf[i+1] != byte(next >> uint(8*i)) { t.Fatal("next page is not little endian") } }
        for j := 0; j < n; j++ {
            for i := 0; i < 8; i++ { if buf[9+8*j+i] != byte(ids[j] >> uint(8*i)) { t.Fatal("free id is not little endian") } }
        }
        for i := 9+n*8; i < len(buf); i++ { if buf[i] != 0xa7 {t.Fatal("overwrote trailing space")} }
        got := DecodeFreelistBody(buf[1:4081], uint16(n))
        if got.NextPageID != next || len(got.FreeIDs) != n { t.Fatal("decode shape mismatch") }
        buf[1] = 0
        for i := 0; i < n; i++ { if got.FreeIDs[i] != ids[i] {t.Fatal("wrong free id")} }
    }
}
