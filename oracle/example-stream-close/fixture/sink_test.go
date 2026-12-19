package streamclose_test

import (
	"fmt"
	out "os"

	iofixture "example.com/example-stream-close"
)

func early() bool { return true }

func Example_before() {
	sink := iofixture.Open(out.Stdout)
	if early() {
		fmt.Println("before")
		return
	}
	defer sink.Close()
	// Output:
	// before
}

func Example_after() {
	sink := iofixture.Open(out.Stdout)
	defer sink.Close()
	data := "body\n"
	sink.Write([]byte(data))
	if early() {
		return
	}
	fmt.Println("unreachable")
	// Output:
	// body
	// close
}

func Example_normal() {
	sink := iofixture.Open(out.Stdout)
	text := "one\ntwo\n"
	defer sink.Close()
	sink.Write([]byte(text))
	// Output:
	// one
	// two
	// close
}

func Example_panic() {
	sink := iofixture.Open(out.Stdout)
	defer sink.Close()
	panic("example scoped panic sentinel")
	// Output:
}
