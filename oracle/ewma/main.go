package main

import (
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/VividCortex/ewma"
)

var sink float64

func counts() {
	concrete := new(ewma.SimpleEWMA)
	var handle ewma.MovingAverage = concrete
	handle.Add(10)
	fmt.Printf("warm add/value %.2f\n", testing.AllocsPerRun(500, func() { handle.Add(1.5); sink = handle.Value() }))
	fmt.Printf("warm box existing pointer %.2f\n", testing.AllocsPerRun(500, func() { var v ewma.MovingAverage = concrete; sink = v.Value() }))
}

func f(x float64) string {
	if math.IsNaN(x) {
		return "NaN"
	}
	return fmt.Sprintf("%016x", math.Float64bits(x))
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "--allocations" {
		counts()
		return
	}
	var ages = [][]float64{
		nil, {30}, {5}, {1}, {2.5}, {-1}, {-3}, {0}, {math.Copysign(0, -1)},
		{math.Inf(1)}, {math.Inf(-1)}, {math.NaN()}, {30, 90}, {5, 30},
	}
	for i, age := range ages {
		for seed := uint64(0); seed < 7; seed++ {
			m := ewma.NewMovingAverage(age...)
			copied := m
			state := seed + 187
			fmt.Printf("init %d %d %s\n", i, seed, f(m.Value()))
			for j := 0; j < 97; j++ {
				state = state*6364136223846793005 + 1442695040888963407
				value := float64(int64(state>>33)-1073741824) / 512.0
				if seed == 1 && j%11 == 0 {
					value = math.Copysign(0, -1)
				}
				if seed == 2 && j%11 == 0 {
					value = 1e-300
				}
				if seed == 3 && j%11 == 0 {
					value = 1e300
				}
				if seed == 4 && j%11 == 0 {
					value = math.Inf(+1)
				}
				if seed == 5 && j%11 == 0 {
					value = math.Inf(-1)
				}
				if seed == 6 && j%11 == 0 {
					value = math.NaN()
				}
				if j == 28 || j == 55 || (seed == 6 && j == 3) {
					copied.Set(value)
					fmt.Printf("set %d %d %d %s %s\n", i, seed, j, f(m.Value()), f(copied.Value()))
				}
				m.Add(value)
				fmt.Printf("add %d %d %d %s %s\n", i, seed, j, f(m.Value()), f(copied.Value()))
			}
		}
	}
}
