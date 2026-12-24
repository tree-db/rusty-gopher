package main

import (
    "io"
    "strings"
)

type embedded struct{ *strings.Reader }
type envelope struct{ embedded }
type valueEmbedded struct{ strings.Reader }

func main() {
    original := strings.NewReader("abcdef")
    var r io.Reader = envelope{embedded{original}}
    dst := make([]byte, 2)
    n, err := r.Read(dst)
    println(n, dst[0], dst[1], err == nil, original.Len())

    // Sample the real bound interface method, then rebind its source
    // interface. The old method still reads the old actual pointer.
    oldRead := r.Read
    other := strings.NewReader("xy")
    r = envelope{embedded{other}}
    n, err = oldRead(dst)
    println(n, dst[0], dst[1], err == nil, original.Len())
    n, err = r.Read(dst)
    println(n, dst[0], dst[1], err == nil, other.Len())

    // A pointer to an outer value promotes the embedded Reader's
    // pointer method using the actual addressable field, not a copy.
    var box valueEmbedded
    box.Reset("uv")
    var r2 io.Reader = &box
    n, err = r2.Read(dst[:1])
    println(n, dst[0], err == nil, box.Len(), box.Size())
}
