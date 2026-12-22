package compiler

import "testing"

func TestJSONV1RecordClosedTextPlan(t *testing.T) {
	p := jsonV1FormatPieces("%% %s / %s\n", 2)
	if len(p) != 3 || p[0] != "% " || p[1] != " / " || p[2] != "\n" {
		t.Fatalf("bad kept JSON example format: %#v", p)
	}
	if jsonV1FormatPieces("%s: %d", 2) != nil {
		t.Fatal("closed string record printer must not claim integer formatting")
	}
	if !jsonV1ProveOrdinaryRecords("{\"A\":\"one\"} {\"a\":\"two\"}", []string{"A"}) {
		t.Fatal("ordinary successive string records should be admitted")
	}
}
