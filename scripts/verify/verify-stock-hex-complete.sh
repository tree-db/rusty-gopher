#!/usr/bin/env bash
# Full original stock units AND stdout examples, without omitting or editing an upstream test.
set -euo pipefail
(( $# == 1 )) || { echo 'usage: verify-stock-hex-complete.sh /path/to/existing-compiler' >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
c=$(realpath -e "$1")
gr=$(go env GOROOT)
sys=$(rustc --print sysroot)/bin
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{tools,home}
export GOWORK=off GOENV=off GOPROXY=off GOSUMDB=off GOOS=linux GOARCH=amd64 GOAMD64=v1 GOTOOLCHAIN=local CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$t")")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" test --offline --locked --lib "$@"
}
heap=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
(cd "$gr/src"; sha256sum -c "$d/oracle/stock-hex/SHA256SUMS")
GOROOT="$gr" go test -p 1 "$heap" -count=1 -run '^(Test|Example)' -v encoding/hex >"$w/stock-go"
sed -n 's/^--- PASS: \(\(Test\|Example\)[^ ]*\) .*$/\1/p' "$w/stock-go" | LC_ALL=C sort >"$w/go-roots"
[[ $(wc -l <"$w/go-roots") == 18 ]]
grep -Fxq ExampleDumper "$w/go-roots"
grep -Fxq TestEncoderDecoder "$w/go-roots"
stock() {
 GOROOT="$gr" "$c" translate --source "$gr/src" --stock-stdlib --package ./encoding/hex --tests unit-examples --append-profile "$profile" --postprocess none "$@"
}
stock --out "$w/stock"
stock --out "$w/repeat"
diff -rq "$w/stock" "$w/repeat"
python3 -I - "$w" "$gr" <<'PY'
from pathlib import Path
import hashlib,json,sys
w,gr=map(Path,sys.argv[1:])
r=w/'stock'
m=json.loads((r/'go2rust-manifest.json').read_text())
assert {x['go']:x['role'] for x in m['files']}=={
 'encoding/hex/hex.go':'production','encoding/hex/hex_test.go':'test','encoding/hex/example_test.go':'test'}
for x in m['files']:
 assert hashlib.sha256((gr/'src'/x['go']).read_bytes()).hexdigest()==x['sha256']
 assert x['rust']=='src/ported/'+x['go'].removesuffix('.go')+'.rs' and (r/x['rust']).is_file()
sel=json.loads((r/'go2rust-test-selection.json').read_text())
assert sel['mode']=='unit-examples'
assert sorted(x['name'] for x in sel['roots'] if x['selected'])==(w/'go-roots').read_text().splitlines()
assert not [x for x in sel['roots'] if not x['selected'] and x['kind'] in ('unit','example')]
assert not list(r.rglob('*.go'))
PY
for mode in debug release; do
 args=(); [[ $mode != release ]] || args+=(--release)
 native --manifest-path "$w/stock/Cargo.toml" "${args[@]}" -- --test-threads=1 >"$w/stock-$mode" 2>&1
 sed -n 's/^test .*::g_\(\(Test\|Example\)[^ ]*\) .* ok$/\1/p' "$w/stock-$mode" | LC_ALL=C sort | cmp - "$w/go-roots"
 grep -Fq '18 passed; 0 failed; 0 ignored;' "$w/stock-$mode"
done
cp -a "$w/repeat" "$w/flush-mutant"
python3 -I - "$w/flush-mutant/src/ported/encoding/hex/example_test.rs" <<'PY'
from pathlib import Path
import sys,re
p=Path(sys.argv[1]);s=p.read_text()
part=s.index('fn g_ExampleDumper(')
body=s[part:]
needle=r'^[ \t]*\*_g_example_registered_close = Some\([^\n]+\);$'
body,n=re.subn(needle,'// deliberately skip registering the native close',body,count=1,flags=re.M)
assert n==1
p.write_text(s[:part]+body)
PY
name=$(sed -n 's/^test \(.*::g_ExampleDumper\) .* ok$/\1/p' "$w/stock-debug")
[[ -n $name ]]
rc=0
native --manifest-path "$w/flush-mutant/Cargo.toml" -- "$name" --exact >"$w/flush-mutant.log" 2>&1 || rc=$?
[[ $rc == 101 ]]
grep -Fq 'Go Example stdout differs' "$w/flush-mutant.log"
grep -Fq '0 passed; 1 failed; 0 ignored;' "$w/flush-mutant.log"
grep -Fqx "    $name" "$w/flush-mutant.log"
# In an isolated copy only, observe cleanup on the explicit unwind path
# and inspect both payloads of an unexpected double panic. These are
# runtime tests, not extra roots in the original Hex suite.
cp -a "$w/repeat" "$w/runtime-controls"
cat "$d/oracle/example-stream-close/runtime-controls.rs" >>"$w/runtime-controls/src/go_example.rs"
native --manifest-path "$w/runtime-controls/Cargo.toml" -- scoped_close_controls --test-threads=1 >"$w/runtime-controls.log" 2>&1
grep -Fq '2 passed; 0 failed; 0 ignored;' "$w/runtime-controls.log"
grep -Eq '::closes_once_after_unwind_and_preserves_original_payload \.\.\. ok$' "$w/runtime-controls.log"
grep -Eq '::unexpected_double_unwind_retains_both_payloads_without_abort \.\.\. ok$' "$w/runtime-controls.log"
fixture="$w/fixture"
cp -a "$d/oracle/example-stream-close/fixture" "$fixture"
(cd "$fixture"; go test -p 1 "$heap" -count=1 -v -run '^Example_(before|after|normal)$' .) >"$w/control-go"
[[ $(grep -c '^--- PASS: Example_' "$w/control-go") == 3 ]]
rc=0; (cd "$fixture"; go test -p 1 "$heap" -count=1 -run '^Example_panic$' .) >"$w/control-go-panic" 2>&1 || rc=$?
[[ $rc == 1 ]]
grep -Fq 'example scoped panic sentinel' "$w/control-go-panic"
"$c" translate --source "$fixture" --package . --tests examples --append-profile "$profile" --postprocess none --out "$w/control"
for mode in debug release; do
 args=(); [[ $mode != release ]] || args+=(--release)
 native --manifest-path "$w/control/Cargo.toml" "${args[@]}" -- --skip g_Example_panic --test-threads=1 >"$w/control-$mode" 2>&1
 grep -Fq '3 passed; 0 failed; 0 ignored;' "$w/control-$mode"
 for n in before after normal; do grep -Eq "::g_Example_$n \.\.\. ok$" "$w/control-$mode"; done
 rc=0
 native --manifest-path "$w/control/Cargo.toml" "${args[@]}" -- g_Example_panic --nocapture >"$w/control-$mode-panic" 2>&1 || rc=$?
 [[ $rc == 101 ]]
 grep -Fq 'example scoped panic sentinel' "$w/control-$mode-panic"
 grep -Fq '0 passed; 1 failed; 0 ignored;' "$w/control-$mode-panic"
done
for n in escape twice conditional arbitrary-stdout close-panic write-cap range-rebind fatal-defer; do
 dst="$w/deny-$n"
 mkdir -- "$dst"
 cp -- "$fixture/go.mod" "$fixture/sink.go" "$dst/"
 case $n in
  escape) body='sink:=iofixture.Open(os.Stdout); defer sink.Close(); copied:=sink; copied.Write([]byte("x"))' ;;
  twice) body='sink:=iofixture.Open(os.Stdout); defer sink.Close(); defer sink.Close()' ;;
  conditional) body='sink:=iofixture.Open(os.Stdout); if true { defer sink.Close() }' ;;
  arbitrary-stdout) body='sink:=iofixture.Open(os.Stdout); defer sink.Close(); fmt.Fprintln(os.Stdout, "other stdout use")' ;;
  close-panic) body='sink:=iofixture.Open(os.Stdout); defer sink.Close(); panic("body")' ;;
  write-cap) body='sink:=iofixture.Open(os.Stdout); defer sink.Close(); sink.Write([]byte("x"))' ;;
  range-rebind) body='sink:=iofixture.Open(os.Stdout); defer sink.Close(); sink.Write([]byte("x"))' ;;
  fatal-defer) body='sink:=iofixture.Open(os.Stdout); defer sink.Close(); log.Fatal(errors.New("no unwind"))' ;;
 esac
 imports='"os"; iofixture "example.com/example-stream-close"'
 if [[ $n == arbitrary-stdout ]]; then imports+='; "fmt"'; fi
 if [[ $n == fatal-defer ]]; then imports+='; "errors"; "log"'; fi
 cat >"$dst/control_test.go" <<GO
package streamclose_test
import ($imports)
func Example() {
 $body
 // Output:
}
GO
 case $n in
  close-panic) sed -i '/func (s \*sink) Close()/a\ panic("cleanup")' "$dst/sink.go" ;;
  write-cap) sed -i '/func (s \*sink) Write(p \[\]byte)/a\ if cap(p)>len(p) {return 0,nil}' "$dst/sink.go" ;;
  range-rebind) sed -i '/for i := range p {/a\ i++' "$dst/sink.go" ;;
 esac
 (cd "$dst"; go test -p 1 "$heap" -run '^$' .) >/dev/null
 rc=0
 "$c" translate --source "$dst" --package . --tests examples --append-profile "$profile" --postprocess none --out "$w/refused-$n" >"$w/refusal-$n" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/refused-$n" && ! -L "$w/refused-$n" ]]
 if [[ $n == fatal-defer ]]; then
  grep -Fq 'log.Fatal example failure cannot unwind a Go defer' "$w/refusal-$n"
 else
  grep -Fq 'unsupported import os' "$w/refusal-$n"
 fi
done
if [[ -n ${HEX_COMPLETE_ARCHIVE:-} ]]; then
 mkdir -- "$HEX_COMPLETE_ARCHIVE"
 cp -a "$w/repeat" "$HEX_COMPLETE_ARCHIVE/generated"
 cp -- "$w/"{go-roots,stock-go,stock-debug,stock-release,flush-mutant.log,runtime-controls.log,control-go,control-debug,control-release,control-go-panic,control-debug-panic,control-release-panic} "$w"/refusal-* "$HEX_COMPLETE_ARCHIVE/"
fi
echo 'PASS: all 18 unchanged stock Hex roots together in Go and Go-free Rust debug/release; final dumper line catches missing close, three normal/early-return and one body-panic scope controls, exact unwind/double-payload runtime observers, eight atomic refusals'
