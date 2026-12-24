package rundiscard

import "testing"

func TestDiscardRunResult(t *testing.T) {
    state := "before"
    t.Run("child",func(child *testing.T) {
        state = "after"
        child.Log("child ran")
    })
    if state != "after" {
        t.Errorf("subtest effect missing: %s",state)
    }
    t.Log(state)
}
