package main

import (
	"example.net/inventory/stock"
	"fmt"
)

func main() {
	b := stock.New("blue", 4)
	rest, err := b.Reserve(5)
	fmt.Println(b.Name(), b.Count(), rest.Count(), err.Error(), stock.New("white", 2).Count())
}
