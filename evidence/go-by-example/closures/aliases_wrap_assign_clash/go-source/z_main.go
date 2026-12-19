package main
import report "fmt"
func main() {
	orig := ((makeNext))()
	alias := (orig)
	independent := makeNext()
	(report.Println)((orig)(),alias(),independent(),orig())
	alias()
	value := orig()
	report.Println(value)
	_ = orig()
	value = orig()
	report.Println("rebound", value)
	d := lower()
	s := sub()
	report.Println(d(),s(),d(),s())
	{ orig := 4; report.Println(orig) }
	report.Println((len)("ordinary shadow"))
}
