package cleanup

import "testing"

func TestCleanupOrder(t *testing.T) {
    trace := ""
    add := func(s string) { trace += s }

    t.Cleanup(func() {
        if trace != "SabcdFDPA" {
            t.Errorf("unexpected cleanup order: %s",trace)
        }
        t.Logf("cleanup trace %s",trace)
    })
    task := func() { add("A") }
    t.Cleanup(task)
    task = func() { add("X") }
    _ = task

    ok := t.Run("child",func(c *testing.T) {
        c.Cleanup(func() {
            add("c")
            c.Cleanup(func() { add("d") })
        })
        c.Cleanup(func() { add("b") })
        t.Cleanup(func() { add("P") })
        defer add("a")
        add("S")
    })
    if !ok {
        t.Errorf("child did not pass")
    }
    add("F")
    defer add("D")
}
