package main

func idle() {}

func trap(n int) uint64 {
    defer idle()
    return uint64(3) << n
}

func main() {
    _ = trap(-3)
}
