//go:build timefmt_original_qualification

package compiler

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// This optional check is an actual consumer-graph probe, not a replacement
// Example or a hand-copied table. Only a checkout with all exact original
// files can count. It type-checks both retained-root modes and exercises the
// real table declaration emitter, then leaves full Timefmt runtime separate.
func TestOriginalTimefmtWallCalendarInitializers(t *testing.T) {
	root := os.Getenv("GO2RUST_PINNED_TIMEFMT_SOURCE")
	if root == "" {
		t.Fatal("requires the exact upstream Timefmt v0.1.6 checkout")
	}
	pins := map[string]string{
		"LICENSE":        "ed76be872cfa9127de7290be8aaf7d2400790e69d684bc655b020481eba0c95a",
		"go.mod":         "e21189c35ee9127b2439fa5ff4dc5aac75d45db85df138d131a6fadc8d5da96c",
		"timefmt.go":     "98f01623f68be096565e07e20246cb64ce7ab5bba75a071e7f5def09e584f434",
		"format.go":      "8c20b5a28bc053770e8da0eda23e6400ed001a509ed99ceff1aa27537a907304",
		"parse.go":       "5f617d964cd90e882f4d7377c1c6b73f027914e3da7ea53174e20e0305fce5e0",
		"diff_test.go":   "d24d9e54dc80c1a1d12b17daa542752458994e5f78cc50f10083859a208622a1",
		"format_test.go": "b6913f91ae9f98cd699cec8acd9e7de4151a8be2d4b46904d1bf60aeff3661ac",
		"parse_test.go":  "26c4c975521f7016ea929dfaf12cb88bae73b48db0d344b905c53751ffd286a6",
	}
	checkInput := func() {
		t.Helper()
		dir, err := os.ReadDir(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range dir {
			if strings.HasSuffix(file.Name(), ".go") && pins[file.Name()] == "" {
				t.Fatalf("extra upstream Go file: %s", file.Name())
			}
		}
		for file, want := range pins {
			name := filepath.Join(root, file)
			st, err := os.Lstat(name)
			if err != nil || !st.Mode().IsRegular() {
				t.Fatalf("not a regular pinned original input %s: %v", file, err)
			}
			got, err := os.ReadFile(name)
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(got)) != want {
				t.Fatalf("pinned original input differs: %s: %v", file, err)
			}
		}
	}
	checkInput()
	for key, value := range map[string]string{
		"GOWORK": "off", "GOENV": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "", "GOEXPERIMENT": "",
		"GOOS": "linux", "GOARCH": "amd64", "GOAMD64": "v1", "CGO_ENABLED": "0", "GOGC": "100",
		"GOPROXY": "off", "GOSUMDB": "off", "GOTELEMETRY": "off", "TZ": "UTC",
	} {
		t.Setenv(key, value)
	}
	for _, tc := range []struct {
		mode string
		roots []string
	}{
		{stdoutExamplesMode, []string{"ExampleFormat", "ExampleAppendFormat"}},
		{unitExamplesMode, nil},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			c := load(root, "", ".", "", tc.mode, false, nil, false, false, tc.roots, nil, nil, nil)
			c.wallCalendarUTCProfile = true // load does not apply the CLI profile.
			c.collectWallCalendarFixtures()
			if len(c.wallCalendarFixtures) != 1 {
				t.Fatalf("did not certify both unchanged table declarations in the intact original graph: %d", len(c.wallCalendarFixtures))
			}
			for pkg, p := range c.wallCalendarFixtures {
				e := Emitter{c:c,p:pkg,test:true}
				if len(p.order) != 2 || p.order[0].binding.Name() != "formatTestCases" || p.order[1].binding.Name() != "parseTestCases" {
					t.Fatalf("Go checked initialization order differs: %+v", p.order)
				}
				timeDecls, errorDecls, fixedDecls, decimals := 0,0,0,0
				namedUTC, numericWithSeconds, distinctUTC := false,false,false
				firstMarker, lastMarker := "", ""
				for idx, table := range p.order {
					wantRows, wantDates, wantErrors := 123,110,0
					if idx == 1 {
						wantRows, wantDates, wantErrors = 230,128,102
					}
					if len(table.data) != wantRows {
						t.Fatalf("%s has %d literal rows, expected %d", table.binding.Name(),len(table.data),wantRows)
					}
					actual, leaf, private := e.globalDecl(table.spec,false)
					if !private || !strings.Contains(leaf, " as "+name(table.binding.Name())) ||
						!strings.Contains(actual, "crate::go_slice::Slice<crate::go_records::") ||
						strings.Count(actual, "crate::go_wall_calendar::Wall::from_parts(") != wantDates ||
						strings.Count(actual,"Some(std::rc::Rc::new(")+strings.Count(actual,"crate::go_error::new_text(") != wantErrors ||
						strings.Count(actual,"..Default::default()") < wantRows-wantDates {
						t.Fatalf("the genuine declaration did not reach the typed Rust slice/data emitter: %s",table.binding.Name())
					}
					if idx==0 {
						firstMarker=e.wallFixtureTableName(table.binding)+".with(|_| ());"
					} else {
						lastMarker=e.wallFixtureTableName(table.binding)+".with(|_| ());"
					}
					for _, fields := range table.data {
						for _, f := range fields {
							if f.instant != nil {
								timeDecls++
								if f.instant.offset != 0 || f.instant.zone != "UTC" {
									fixedDecls++
								}
								namedUTC = namedUTC || f.instant.zone=="JST" && f.instant.offset==9*3600
								numericWithSeconds = numericWithSeconds || f.instant.zone=="" && f.instant.offset==3602
								distinctUTC = distinctUTC || f.instant.zone=="UTC" && f.instant.offset==0 && !f.instant.canonicalUTC
							} else if f.err {
								errorDecls++
							} else if len(f.text)==1024 && strings.HasSuffix(f.text,"2020") &&
								strings.Count(f.text[:1020],"0")==1020 {
								decimals++
							}
						}
					}
				}
				if timeDecls!=238 || errorDecls!=102 || fixedDecls!=32 || decimals!=4 || !namedUTC || !numericWithSeconds || !distinctUTC {
					t.Fatalf("original table inventory or fixed-second offsets changed: dates=%d errors=%d fixed=%d decimal=%d",timeDecls,errorDecls,fixedDecls,decimals)
				}
				prelude:=e.wallFixturePrelude()
				if strings.Index(prelude,firstMarker)!=0 || strings.Index(prelude,lastMarker)<=0 {
					t.Fatal("original roots do not prime the two materialized tables in Go order")
				}
				low,high:=int64(0),int64(0)
				for _,table:=range p.order {
					for _,row:=range table.data {
						for _,f:=range row {
							if f.instant!=nil {
								low=min(low,f.instant.second)
								high=max(high,f.instant.second)
							}
						}
					}
				}
				if low!=time.Date(0,time.January,1,0,0,0,0,time.UTC).Unix() ||
					high!=time.Date(10000,time.January,1,0,0,0,0,time.UTC).Unix() {
					t.Fatalf("UTC proleptic boundary missing: %d..%d",low,high)
				}
				t.Logf("unchanged Timefmt %s: 123 + 230 actual initializer rows reached native Wall and typed Rust declaration emission; not a Rust original-suite result",tc.mode)
			}
			checkInput()
		})
	}
}
