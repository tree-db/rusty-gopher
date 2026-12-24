package main

import "fmt"

type Caption string

func (x Caption) String() string { return "caption" }

type Octet uint8

func (x Octet) String() string { return "octet" }

type Packet struct {
	Name Caption
	Code uint16
	Data []byte
}

func main() {
	row := Packet{Name: Caption("raw"), Code: 15, Data: []byte{65, 90}}
	fmt.Printf("%v %#v\n", row.Name, row.Name)
	fmt.Printf("%#v\n", row)
	fmt.Printf("%#v\n", map[string][]byte{"omega": nil, "alpha": []byte{65}})
	var absent []byte
	fmt.Printf("%#v %#v %#v\n", absent, []byte{}, []uint8{65})
	fmt.Printf("%#v\n", struct {
		Code uint16 `json:"code"`
		Tag string
	}{Code: 3, Tag: "x"})

	bytes := []Octet{71, 111, 33}
	array := [3]byte{65, 90, 63}
	fmt.Printf("%s %q %x %X %d\n", bytes, bytes, bytes, bytes, bytes)
	fmt.Printf("%s %q %x %X %d\n", array, array, array, array, array)
}
