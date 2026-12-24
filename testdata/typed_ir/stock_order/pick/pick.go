package pick

import "cmp"

// This package has a real type-only import and no native cmp call.
func Smaller[T cmp.Ordered](a, b T) T {
    if a < b {
        return a
    }
    return b
}
