package vararg

type Counter struct{ N string }

func (c Counter) collect(ss ...string) string {
	if ss == nil {
		return "nil"
	}
	if len(ss) == 0 {
		return "empty"
	}
	ss[0] = "updated"
	for _, s := range ss {
		c.N += s
	}
	return c.N
}
func f(x int, ss ...string) string {
	if x < 0 {
		panic("negative")
	}
	return Counter{"pre:"}.collect(ss...)
}
func run() bool {
	a := []string{"orig", "tail"}
	return f(0) == "nil" && f(0, []string{}...) == "empty" && f(0, "value") == "pre:updated" && f(0, a...) == "pre:updatedtail" && a[0] == "updated"
}
