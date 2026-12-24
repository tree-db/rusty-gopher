package main

import (
	"errors"
	"fmt"
)

type localCause struct{ inner error }

func (e localCause) Error() string { return "local" }
func (e localCause) Unwrap() error { return e.inner }

func main() {
	cause := errors.New("root")
	plain := fmt.Errorf("page %d", 7)
	plainAgain := fmt.Errorf("page %d", 7)
	wrapped := fmt.Errorf("page %d: %w", 7, cause)
	again := fmt.Errorf("page %d: %w", 7, cause)
	saved := wrapped

	fmt.Println(plain.Error(), errors.Unwrap(plain) == nil, plain == plainAgain)
	fmt.Println(wrapped.Error(), errors.Unwrap(wrapped) == cause, saved == wrapped, wrapped == again)
	single := wrapped.(interface{ Unwrap() error })
	fmt.Println(single.Unwrap() == cause)
	nested := fmt.Errorf("again: %w", wrapped)
	fmt.Println(nested.Error(), errors.Unwrap(nested) == wrapped)

	var local error = localCause{inner: cause}
	wrappedLocal := fmt.Errorf("local: %w", local)
	fmt.Println(wrappedLocal.Error(), errors.Unwrap(wrappedLocal) == local, errors.Unwrap(local) == cause)
	var none error
	fmt.Println(errors.Unwrap(none) == nil)
	fmt.Printf("%T %T\n", plain, wrapped)
}
