package main

import (
	bin "example.net/stockhold/lots"
	"fmt"
)

func main() {
	var z bin.Lot
	a := bin.Lot{Ready: true, Count: 4}
	var b bin.Lot
	b = a
	b.Count = 9
	b.Rate += 2
	c := bin.Positional(7, 8, true)
	d := bin.Shift(a, 3)
	fmt.Println(z.Count, z.Rate, z.Ready)
	fmt.Println(a.Count, a.Rate, a.Ready)
	fmt.Println(b.Count, b.Rate, b.Ready)
	fmt.Println(c.Count, c.Rate, c.Ready)
	fmt.Println(d.Count, d.Rate, d.Ready)
	shelf := bin.Shelf{Lot: a, Name: "north"}
	copy := shelf
	copy.Lot.Count = 12
	copy.Name = "south"
	fmt.Println(shelf.Name, shelf.Lot.Count, copy.Name, copy.Lot.Count)
}
