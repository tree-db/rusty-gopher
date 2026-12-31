package custom

import (
    "os"
    "testing"
)

func TestMain(m *testing.M) {
    f, err := os.OpenFile(os.Getenv("RG_CORE_FIXTURE_MARKER"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
    if err != nil { panic(err) }
    if _, err := f.WriteString("one\n"); err != nil { panic(err) }
    if err := f.Close(); err != nil { panic(err) }
    os.Exit(m.Run())
}

func TestÉtat(t *testing.T) {}
func TestNested(t *testing.T) {
    t.Run("child", func(t *testing.T) {})
}
