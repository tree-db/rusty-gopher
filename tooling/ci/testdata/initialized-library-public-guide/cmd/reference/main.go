package main

import (
    "fmt"
    lib "example.invalid/initialized-library-public-guide"
)

func owned(value []byte) []byte {
    if value == nil { return nil }
    copyValue := make([]byte, len(value))
    copy(copyValue, value)
    return copyValue
}

func show(label string, value []byte) {
    fmt.Printf("%s %t %x\n", label, value == nil, value)
}

func outcome(label string, value []byte, err error) {
    class := "nil"
    if err == lib.Missing { class = "Missing" } else if err != nil { panic("unexpected error") }
    fmt.Printf("%s %t %x %s\n", label, value == nil, value, class)
}

func main() {
    fmt.Println("nil factory", lib.Open(-1) == nil)
    m := lib.Open(2)
    fmt.Println("version", m.Version())
    show("initial", m.Snapshot())
    caller := []byte{0, 255, 53}
    fmt.Println("store", m.Store(owned(caller)))
    held := owned(m.Snapshot())
    show("held", held)
    caller[0] = 77
    held[1] = 17
    fmt.Printf("caller %x held %x retained %x\n", caller, held, m.Snapshot())
    value, err := m.Read(true)
    outcome("partial", owned(value), err)
    m.Store(owned([]byte{}))
    show("empty", owned(m.Snapshot()))
    value, err = m.Read(false)
    outcome("ok empty", owned(value), err)
    fmt.Println("close", m.Close(), m.Close())
    value, err = m.Read(false)
    outcome("closed", owned(value), err)
}
