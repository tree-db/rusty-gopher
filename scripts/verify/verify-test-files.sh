#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$d";go build -buildvcs=false -o "$w/rusty-gopher" .)
mkdir "$w/mod"
printf 'module tests.example/unit\ngo 1.26.0\n' >"$w/mod/go.mod"
printf 'package unit\nfunc Add(x int) int {return x+1}\n' >"$w/mod/core.go"
cat >"$w/mod/unit_test.go" <<'GO'
package unit
import("fmt";"testing")
func Test(t *testing.T){fmt.Println("kept");if Add(TesticularCancer())!=42{t.Fatal("sum")}}
func TestΩ(t *testing.T){if Add(4)!=5{t.Fatal("unicode root")}}
func TesticularCancer() int {return 41}
GO
cat >"$w/mod/bench_test.go" <<'GO'
package unit
import("fmt";"testing")
var sink []byte
func BenchmarkCost(b *testing.B){for i:=0;i<b.N;i++{sink=append(sink,1);sink=sink[:0]}}
func FuzzOrdinary(f *testing.F){f.Add(3);f.Fuzz(func(t *testing.T,x int){_ = Add(x)})}
func Example(){
 fmt.Println("example")
 // Output: example
}
GO
(cd "$w/mod";go test -buildvcs=false -count=1 -shuffle=off -run '^(Test|TestΩ)$' .)
for o in rust repeat; do "$w/rusty-gopher" translate --source "$w/mod" --package . --tests unit --test-file unit_test.go --out "$w/$o";done
diff -ru "$w/rust" "$w/repeat"
cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml" -- --list >"$w/list"
test "$(grep -c ': test$' "$w/list")" -eq 2
grep -q '::g_Test: test' "$w/list"
grep -q '::u_54657374cea9: test' "$w/list"
jq -e '.files|map(select(.selected==false))[0].roots|map(.kind)==["benchmark","fuzz","example"]' "$w/rust/go2rust-test-files.json" >/dev/null
jq -e '.not_selected|index("bench_test.go")!=null' "$w/rust/go2rust-manifest.json" >/dev/null
test "$(sha256sum "$w/mod/unit_test.go" | cut -d' ' -f1)" = "$(jq -r '.files[]|select(.selected)|.sha256' "$w/rust/go2rust-test-files.json")"
cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml"
cargo test --offline --locked --release --manifest-path "$w/rust/Cargo.toml"
cp "$w/mod/unit_test.go" "$w/original-unit";cp "$w/mod/bench_test.go" "$w/original-bench"
reject() {
 local code=$1;shift
 if "$w/rusty-gopher" translate --source "$w/mod" "$@" --out "$w/bad" >"$w/diag" 2>&1;then exit 1;fi
 grep -Fq "\"code\":\"$code\"" "$w/diag";test ! -e "$w/bad"
}
unitflags=(--package . --tests unit --test-file unit_test.go)
reject tests-mode --package . --tests unit
reject tests-mode --package . --test-file unit_test.go
reject test-file "${unitflags[@]}" --test-file unit_test.go
reject test-file --package . --tests unit --test-file ./unit_test.go
reject test-file --package . --tests unit --test-file bench_test.go
printf '\nfunc TestMain(m *testing.M){m.Run()}\n' >>"$w/mod/bench_test.go"
reject test-harness "${unitflags[@]}"
cp "$w/original-bench" "$w/mod/bench_test.go"
printf '\nvar sink2=Add(0)\n' >>"$w/mod/bench_test.go"
reject test-init "${unitflags[@]}"
cp "$w/original-bench" "$w/mod/bench_test.go"
printf '\nfunc init(){}\n' >>"$w/mod/bench_test.go"
reject test-init "${unitflags[@]}"
cp "$w/original-bench" "$w/mod/bench_test.go"
printf '\nfunc omitted()int{return 41}\n' >>"$w/mod/bench_test.go"
sed -i 's/Add(TesticularCancer())/Add(omitted())/' "$w/mod/unit_test.go"
reject test-dependency "${unitflags[@]}"
cp "$w/original-unit" "$w/mod/unit_test.go"
printf 'package unit\nfunc helper(){}\n' > "$w/mod/helper_test.go"
reject test-file --package . --tests unit --test-file helper_test.go
printf '//go:build never_selected\n\npackage unit\n' >"$w/mod/inactive_test.go"
reject test-file --package . --tests unit --test-file inactive_test.go
if [[ $# == 1 ]];then
 root=$1
 (cd "$root";go test -buildvcs=false -count=1 -shuffle=off -gcflags=all=-d=variablemakethreshold=0 -run '^TestStringSet$' ./internal/stringset)
 "$w/rusty-gopher" translate --source "$root" --package ./internal/stringset --tests unit --test-file set_test.go --append-profile go1.26.3-linux-amd64-v1-heap --out "$w/real"
 cargo test --offline --locked --manifest-path "$w/real/Cargo.toml"
 cargo test --offline --locked --release --manifest-path "$w/real/Cargo.toml"
fi
echo 'PASS: selected roots exact, omitted files and original hashes recorded, unsupported startup and dependencies fail closed'
