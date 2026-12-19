package main
import ( out "fmt"; delay "time" )
func serve(identity int, incoming <-chan int, outgoing chan<- int) {
    for task := range incoming {
        out.Println("lane",identity,"started packet",task)
        delay.Sleep(20*delay.Millisecond)
        out.Println("lane",identity,"finished packet",task)
        outgoing <- task * 3; outgoing <- task * 3
    }
}
func main() {
    const n = 4
    incoming := make(chan int, 7)
    outgoing := make(chan int, n)
    for id := 1; id <= 2; id++ { go serve(id, incoming, outgoing) }
    for task := 1; task <= n; task++ { incoming <- task }
    close(incoming)
    for c := 1; c <= n; c++ {
        answer := <-outgoing
        out.Println("result",answer)
    }
}
