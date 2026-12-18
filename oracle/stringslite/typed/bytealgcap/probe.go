package bytealgcap

import ba "internal/bytealg"

func Read(s string) uint32 { b := []byte(s); b[0] = 5; h, _ := ba.HashStr(b[:cap(b)]); return h }
