package skip_test

import "testing"

func Test1(t *testing.T) {
}

func Test2(t *testing.T) {
	t.Run("3", func(t *testing.T) {})
}

func ExampleTest1() {
	// Output:
}
