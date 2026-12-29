package rewrite

import "testing"

func TestRewrite(t *testing.T) {
    if Rewrite("id:π id:x", "v.") != "id:v.π id:v.x" || Lower("K")!="k" {
        t.Fatal("prefix rewrite")
    }
}
