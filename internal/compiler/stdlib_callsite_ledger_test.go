package compiler

import (
	"encoding/json"
	"go/token"
	"reflect"
	"strings"
	"testing"
)

func TestStdlibLedgerOnlySurvivingFragments(t *testing.T) {
	const dst = "src/ported/client.rs"
	kept := stdlibCallSite{"client", "client.go", 12, 14, "math/bits.Len64", "rust-primitive"}
	discarded := stdlibCallSite{"client", "client.go", 13, 13, "unicode/utf8.RuneCountInString", "compatibility-shim"}
	escapedUser := `let exact = b"\x00GO2RUST_STDLIB_CALL_SITE:17\x00"; // GO2RUST_STDLIB_CALL_SITE:99`
	original := "let a = f(" + stdlibCallSiteMarker + "17\x00x); let b = f(" + stdlibCallSiteMarker + "17\x00x); " + escapedUser
	clean := "let a = f(x); let b = f(x); " + escapedUser
	c := Compiler{files: map[string][]byte{dst: []byte(original)}, manifest: []Entry{{Rust: dst}},
		stdlibCallAudit: &stdlibCallSiteAudit{map[token.Pos]stdlibCallSite{17: kept, 99: discarded}}}
	c.finishStdlibCallSites()
	if got := string(c.files[dst]); got != clean {
		t.Fatalf("unbalanced strip: %q", got)
	}
	var stamp struct {
		Sites  []stdlibCallSite `json:"sites"`
		Counts []struct{ Count int }
	}
	if err := json.Unmarshal(c.files[stdlibCallSiteFile], &stamp); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(stamp.Sites, []stdlibCallSite{kept}) || len(stamp.Counts) != 1 || stamp.Counts[0].Count != 1 {
		t.Fatalf("discarded/repeated fragments overcounted: %+v", stamp)
	}
}

func TestStdlibLedgerLeaksFailBeforeWrite(t *testing.T) {
	const dst = "src/ported/client.rs"
	for name, test := range map[string]struct {
		files map[string][]byte
		want  string
	}{
		"unknown site": {map[string][]byte{dst: []byte(stdlibCallSiteMarker + "10\x00")}, "no typed source site"},
		"unclosed":     {map[string][]byte{dst: []byte(stdlibCallSiteMarker + "17")}, "unterminated"},
		"other file":   {map[string][]byte{"src/lib.rs": []byte(stdlibCallSiteMarker + "17\x00")}, "leaked outside"},
	} {
		t.Run(name, func(t *testing.T) {
			c := Compiler{files: test.files, manifest: []Entry{{Rust: dst}},
				stdlibCallAudit: &stdlibCallSiteAudit{map[token.Pos]stdlibCallSite{17: {}}}}
			defer func() {
				r, ok := recover().(Reject)
				if !ok || r.Code != "stdlib-call-sites" || !strings.Contains(r.Detail, test.want) || c.files[stdlibCallSiteFile] != nil {
					t.Fatalf("expected pre-publish refusal, got %+v; files %+v", r, c.files)
				}
			}()
			c.finishStdlibCallSites()
		})
	}
}
