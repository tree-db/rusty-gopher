#!/usr/bin/env bash
set -eu -o pipefail
[[ $# == 3 ]] || { echo "usage: $0 GO2RUST PINNED_GOBYEXAMPLE_CHECKOUT FRESH_OUTPUT" >&2; exit 2; }
cli=$(realpath "$1"); upstream=$(realpath "$2"); mkdir "$3"; w=$(realpath "$3")
mkdir "$w"/{original,tools,results,tmp}
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' && "$(rustc --version)" == 'rustc 1.93.1 '* ]]
rust="$(rustc --print sysroot)/bin/rustc"
for tool in cc gcc as ld; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
no_go=(env -i "PATH=$w/tools" "HOME=$w" "TMPDIR=$w/tmp")
export GOENV=off GOFLAGS= GOWORK=off GOEXPERIMENT= GOTOOLCHAIN=local
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOTELEMETRY=off GOMAXPROCS=2
git --no-replace-objects -C "$upstream" show 0383d41ee84bd75e07cd5603944af1613477f421:examples/testing-and-benchmarking/main_test.go >"$w/original/main_test.go"
[[ "$(sha256sum "$w/original/main_test.go" | cut -d' ' -f1)" == 4070ecf5d264e90d2d8ddb6f456e7d8430562fe804961de80690a340ab44a17e ]]
printf 'module example.invalid/benchloop\n\ngo 1.26.3\n' >"$w/original/go.mod"
translate() { "$cli" translate --source "$1" --package . --tests include --bench-replay "$2" --postprocess none --out "$3"; }
pair() {
  local d=$1 n=$2 bench=$3 check=$4 label=$5
  (cd "$d" && go test -p 2 -buildvcs=false -count=1 -v -run 'TestIntMin' -bench "^$bench$" -benchtime="${n}x" .) >"$w/results/$label.go"
  grep -Eq "^$bench(-[0-9]+)?[[:space:]]+$n[[:space:]]" "$w/results/$label.go"
  translate "$d" "$n" "$w/$label.rust"
  test -f "$w/$label.rust/src/lib.rs"
  test ! -e "$w/$label.rust/src/main.rs"
  python3 - "$w/$label.rust/go2rust-benchmark-replay.json" "$n" "$bench" <<'PY' >"$w/results/$label.target"
import sys,json
from pathlib import Path
doc=json.loads(Path(sys.argv[1]).read_text())
assert doc["iterations"] == int(sys.argv[2])
assert len(doc["roots"]) == 1 and doc["roots"][0]["name"] == sys.argv[3], doc
print(doc["roots"][0]["rust_test"])
PY
  read -r target <"$w/results/$label.target"
  for profile in debug release; do
    opt=(-C opt-level=0 -C debug-assertions=yes -C overflow-checks=yes)
    [[ $profile == debug ]] || opt=(-C opt-level=3 -C debug-assertions=no -C overflow-checks=no)
    "${no_go[@]}" "$rust" --test --edition 2021 -Awarnings "${opt[@]}" "$w/$label.rust/src/lib.rs" -o "$w/$label-$profile"
    if [[ $check == original ]]; then
      "${no_go[@]}" "$w/$label-$profile" --test-threads=1 >"$w/results/$label.$profile.units"
      grep -F '2 passed; 0 failed; 1 ignored;' "$w/results/$label.$profile.units"
    fi
    "${no_go[@]}" "$w/$label-$profile" --ignored --exact "$target" --nocapture --test-threads=1 >"$w/results/$label.$profile"
    grep -F '1 passed; 0 failed; 0 ignored;' "$w/results/$label.$profile"
    if [[ $check != original ]]; then
      for log in "$w/results/$label.go" "$w/results/$label.$profile"; do grep -F "$check" "$log"; done
    fi
  done
}
pair "$w/original" 17 BenchmarkIntMin original original
for n in 1 7 127; do
  d="$w/witness-$n"; mkdir "$d"; cp "$w/original/go.mod" "$d/go.mod"
  k=$(( (n+1)/2 * ((n+1)/2) ))
  cat >"$d/main_test.go" <<GO
package main

import ("testing"; "fmt")
func BenchmarkCount(b *testing.B) {
	total, kept := 0, 0
	for b.Loop() {
		total++
		if total%2==0 { continue }
		kept += total
	}
	fmt.Println("counter:", total, kept)
	if total != $n || kept != $k { b.Fatal("wrong fixed loop count") }
}
GO
  pair "$d" "$n" BenchmarkCount "counter: $n $k" "count-$n"
done
for label in early-break early-return two-loops b-n-mixed loop-as-value; do
  d="$w/$label"; mkdir "$d"; cp "$w/original/go.mod" "$d/go.mod"
  case $label in
    early-break) stmt='for b.Loop() { break }';;
    early-return) stmt='for b.Loop() { return }';;
    two-loops) stmt='for b.Loop() {}; for b.Loop() {}';;
    b-n-mixed) stmt='for b.Loop() { _ = b.N }';;
    loop-as-value) stmt='if b.Loop() {}';;
  esac
  printf 'package main\nimport "testing"\nfunc BenchmarkControl(b *testing.B) { %s }\n' "$stmt" >"$d/main_test.go"
  (cd "$d"; go test -p 2 -run '^$' -bench '^$' -count=1 .) >"$w/results/$label.go"
  rc=0; translate "$d" 17 "$d.refused" >"$w/results/$label.refusal" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$d.refused" ]]
  grep -F '"code":"benchmark-replay"' "$w/results/$label.refusal"
done
printf 'PASS: unchanged benchmark and two unit roots, three side-effect oracles, five scoped refusals; no performance claim.\n'

