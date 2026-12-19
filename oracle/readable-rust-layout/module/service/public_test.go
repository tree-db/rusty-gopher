package service_test
import (
 "testing"
 "example.invalid/readability/service"
)
func TestPublic(t *testing.T) { if service.Combine(4)!=44 {t.Error("outside")} }
