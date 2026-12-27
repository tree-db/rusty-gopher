package main

type Buffer struct {
 Values []int
 Pair [2]int
 Bias int
 Spare int
}

func (b *Buffer) Eval(flag bool) int {
 if b == nil { return -3 }
 if len(b.Values) == 0 { return b.Bias }
 if flag { b.Values[0] += b.Pair[1] + b.Bias }
 return b.Values[0] + b.Bias
}

func touched(marks map[int]int, value bool) bool {
 marks[1]++
 return value
}

func worker(out chan any) { out <- uint16(9) }

func main() {
 marks := map[int]int{1:0}
 yes, no := true, false
 values := []int{2,4}
 out := make(chan any,1)
 go worker(out)
 empty := (*Buffer).Eval(&Buffer{}, true)
 nilValue := (*Buffer).Eval(nil, false)
 first := (*Buffer).Eval(&Buffer{Values:values, Pair:[2]int{1:3}, Bias:5}, no && touched(marks,yes))
 afterFirst := marks[1]
 second := (*Buffer).Eval(&Buffer{Bias:7, Pair:[2]int{1:4}, Values:values}, yes && touched(marks,yes))
 nested := (*Buffer).Eval(&Buffer{Values:[]int{2:6,0:1}, Pair:[2]int{0:2,1:4}, Bias:3, Spare:99}, true)
 orSkip := (*Buffer).Eval(&Buffer{Bias:1}, yes || touched(marks,no))
 orRun := (*Buffer).Eval(&Buffer{Bias:2}, no || touched(marks,no))
 println(empty,nilValue,first,afterFirst,second,values[0],nested,orSkip,orRun,marks[1],(<-out).(uint16))
}
