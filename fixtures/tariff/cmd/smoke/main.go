package main

import (
	quotes "example.net/holdout/quote"
	"fmt"
)

func main() {
	for i := int64(-2); i <= 7; i++ {
		fmt.Println(i, quotes.Score(i, false), quotes.Score(i, true))
	}
}
