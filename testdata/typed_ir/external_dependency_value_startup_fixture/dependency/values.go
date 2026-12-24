package extstate

// A private ordinary value is initialized before any importing package.
var values = func() [3]uint32 {
    var out [3]uint32
    for i := range out {
        out[i] = uint32((i + 1) * 17)
    }
    return out
}()

func Value(index int) uint32 {
    return values[index]
}

// This public observer is intentionally outside the bounded Rust API.
// The original checked source remains present.
func Snapshot() [3]uint32 {
    return values
}
