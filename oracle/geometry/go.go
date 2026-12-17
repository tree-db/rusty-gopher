package main

import (
	"bufio"
	"fmt"
	"math"
	"os"

	"github.com/twpayne/go-geom/xy/internal/robustdeterminate"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	for {
		var a, b, c, d uint64
		n, _ := fmt.Fscan(reader, &a, &b, &c, &d)
		if n != 4 {
			break
		}
		fmt.Println(robustdeterminate.SignOfDet2x2(math.Float64frombits(a), math.Float64frombits(b), math.Float64frombits(c), math.Float64frombits(d)))
	}
}
