package hexdecodelibrary

import stockhex "encoding/hex"

func Decode(s string) ([]byte, error) { return stockhex.DecodeString(s) }
