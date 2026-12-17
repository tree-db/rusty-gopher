package main

import (
	"example.org/status/wire"
	"fmt"
)

func main() {
	for i := int64(0); i < 3; i++ {
		v, err := wire.Forward(i)
		if err == nil {
			fmt.Println(v, "success")
		} else {
			fmt.Println(v, "problem:", err.Error(), wire.Scored(i))
		}
	}
}
