package main

func main() {
	var callback func()
	defer callback()
	defer func() { println(recover() == nil, 41) }()
}
