package service
import "testing"
func TestLocal(t *testing.T) { if fromOther()!=5 {t.Error("inside")} }
