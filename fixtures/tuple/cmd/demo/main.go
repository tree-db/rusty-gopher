package main

import (
	t "example.net/tuples/tally"
	"fmt"
)

func main() {
	x, y := t.Forward("begin", 3)
	fmt.Println("start", x, y)
	x, y = y, x
	fmt.Println("swap", x, y)
	x, y = t.Mark("read-x", x+y), t.Mark("read-y", x-y)
	fmt.Println("snapshot", x, y)
	x, x = t.Mark("repeat-l", 20), t.Mark("repeat-r", 30)
	fmt.Println("repeat", x)
	x, z := t.Forward("mix", x+1)
	fmt.Println("mix", x, y, z)
	_, z = t.Forward("one-drop", 40)
	fmt.Println("blank", x, z)
	_, _ = t.Mark("drop-l", 50), t.Mark("drop-r", 51)
	fmt.Println("forwarded", t.Join(t.Forward("arg", 60)))
	obj := t.Box{X: 1, Y: 2}
	copy, ok := t.Flip(obj)
	fmt.Println("struct", obj.X, obj.Y, copy.X, copy.Y, ok)
	var u, v = t.Forward("var", 70)
	var w, j int64
	var _, drop = t.Forward("blankvar", 80)
	fmt.Println("locals", u, v, w, j, drop)
	{
		x, next := t.Forward("scope", x+1)
		fmt.Println("inside", x, next)
	}
	fmt.Println("outside", x)
	label := "stable"
	got, n := t.Label(label, 91)
	fmt.Println("mixed-type", label, got, n)
	obj, obj.X = t.Box{X: 20, Y: 30}, obj.X+5
	fmt.Println("overlap", obj.X, obj.Y)
}
