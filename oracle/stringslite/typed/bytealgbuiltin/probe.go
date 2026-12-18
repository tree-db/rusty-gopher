package bytealgbuiltin

import "internal/bytealg"

func Hash(s string) (uint32, uint32) { return bytealg.HashStr(s) }
func Size(s string) int              { return (len)(s) }
