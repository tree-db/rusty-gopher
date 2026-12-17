package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	strict "treedb.dev/internal/strictjson"
	"unicode/utf8"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	s.Buffer(make([]byte, 1024), 1024*1024)
	for s.Scan() {
		b, e := hex.DecodeString(s.Text())
		if e != nil {
			panic(e)
		}
		n, e := strconv.ParseUint(string(b), 16, 16)
		desc := ""
		if e != nil {
			desc = e.Error()
		}
		fmt.Printf("%t %t %t %d %x:", json.Valid(b), strict.Valid(b), utf8.Valid(b), n, desc)
		for i, r := range string(b) {
			fmt.Printf(" %d=%d", i, r)
		}
		fmt.Println()
	}
	if s.Err() != nil {
		panic(s.Err())
	}
}
