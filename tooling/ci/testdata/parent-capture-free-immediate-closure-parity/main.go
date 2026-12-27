package main

var scores = map[int]int{1:4}
var workerSeed = uint16(8)
func worker(out chan any) { out <- workerSeed }

func main() {
 rows := map[int]int{1:3}
 nums := []int{2,5}
 out := make(chan any,1)
 go worker(out)
 left := func(m map[int]int, xs []int, delta int) []int {
  m[1] += xs[0] + delta
  scores[1] += m[1]
  xs[1] += scores[1]
  return xs
 }(rows,nums,4)
 left[0] += 6
 right := func(m map[int]int, xs []int) int {
  m[1] += xs[0]
  xs[1] += m[1]
  scores[1] += xs[1]
  return xs[1] + scores[1]
 }(rows,left)
 left[1] += 3
 println(rows[1],nums[0],nums[1],left[0],left[1],right,scores[1],(<-out).(uint16))
}
