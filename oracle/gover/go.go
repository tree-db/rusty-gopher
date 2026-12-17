package main

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"

	v "example.org/gover-replay/internal/gover"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		pair := strings.Split(scanner.Text(), ";")
		x, err := hex.DecodeString(pair[0])
		if err != nil {
			panic(err)
		}
		y, err := hex.DecodeString(pair[1])
		if err != nil {
			panic(err)
		}
		a, b := string(x), string(y)
		p := v.Parse(a)
		fmt.Printf("%x;%x;%x;%x;%x;%t;%t;%x;%d;%x;%x\n", p.Major, p.Minor, p.Patch, p.Kind, p.Pre, v.IsValid(a), v.IsLang(a), v.Lang(a), v.Compare(a, b), v.Max(a, b), v.DecInt(a))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
