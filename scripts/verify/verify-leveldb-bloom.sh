#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOENV=off GOWORK=off CGO_ENABLED=0 GOFLAGS= GOAMD64=v1 GOEXPERIMENT= GOPROXY=off GOTOOLCHAIN=local
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = '1.93.1'
mkdir -p "$w/source" "$w/home/tmp" "$w/tools"
cp -R "$d/upstream/leveldb-bloom/." "$w/source/"
go_opts=(-gcflags=all=-d=variablemakethreshold=0)
profile=go1.26.3-linux-amd64-v1-heap
(
 cd "$w/source"
 sha256sum -c SHA256SUMS
 go test -p 1 -v -count=1 "${go_opts[@]}" ./bloom >"$w/go-tests"
)
test "$(grep -c '^--- PASS: Test' "$w/go-tests")" -eq 3
compiler=${BLOOM_COMPILER:-"$w/gopher"}
if [[ -z ${BLOOM_COMPILER:-} ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
for o in rust repeat; do
 "$compiler" translate --source "$w/source" --package ./bloom --tests include --append-profile "$profile" --postprocess none --out "$w/$o"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq "$d/generated/leveldb-bloom" "$w/rust"
python3 - "$w/source" "$w/rust" <<'PY'
import hashlib,json,pathlib,sys
go,rs=map(pathlib.Path,sys.argv[1:])
manifest=json.loads((rs/'go2rust-manifest.json').read_text())
expect={'bloom/bloom.go':'production','bloom/bloom_test.go':'test'}
got={f['go']:f['role'] for f in manifest['files']}
if got != expect or manifest.get('not_selected'): raise SystemExit(f'unexpected coverage {got}')
for f in manifest['files']:
    if f['rust'] != 'src/ported/'+f['go'][:-3]+'.rs' or not (rs/f['rust']).is_file():
        raise SystemExit(f'wrong source/native counterpart: {f}')
    if hashlib.sha256((go/f['go']).read_bytes()).hexdigest() != f['sha256']:
        raise SystemExit(f'changed Go source: {f}')
PY
mkdir -p "$w/source/cmd/probe" "$w/rust/src/bin"
cp "$d/oracle/leveldb-bloom/probe.go.in" "$w/source/cmd/probe/main.go"
(cd "$w/source"; go build -p 1 -buildvcs=false "${go_opts[@]}" -o "$w/oracle" ./cmd/probe)
"$w/oracle" >"$w/expected"
test "$(wc -l <"$w/expected")" -eq 4097

mkdir -p "$w/cast/cmd/go" "$w/unsafe-cap" "$w/unsafe-order" "$w/method-cap"
for f in cast unsafe-cap unsafe-order method-cap snapshot-direct snapshot-argument snapshot-nested; do
 mkdir -p "$w/$f"
 printf 'module example.invalid/%s\n\ngo 1.26\n' "$f" >"$w/$f/go.mod"
done
cp "$d/oracle/leveldb-bloom/cast.go.in" "$w/cast/cast.go"
cp "$d/oracle/leveldb-bloom/cast-driver.go.in" "$w/cast/cmd/go/main.go"
(cd "$w/cast"; go build -p 1 -buildvcs=false "${go_opts[@]}" -o "$w/cast-go" ./cmd/go)
go tool objdump -s '^example.invalid/cast.Convert$' "$w/cast-go" >"$w/cast-s"
grep -Fq CVTTSD2SIQ "$w/cast-s"
"$w/cast-go" >"$w/cast-expected"
test "$(wc -l <"$w/cast-expected")" -eq 16417
"$compiler" translate --source "$w/cast" --package . --tests omit --append-profile "$profile" --postprocess none --out "$w/cast-rust"
mkdir -p "$w/cast-rust/src/bin"

cat >"$w/unsafe-cap/unsafe.go" <<'EOF'
package witness
type A []byte
func As(x []byte) A { return A(x) }
//go:noinline
func Expose(x string) int { b := []byte(x); b[0] = '!'; return int(b[0])+cap(b) }
EOF
cat >"$w/method-cap/unsafe.go" <<'EOF'
package witness
type A []byte
func (a A) Read(b []byte) int { return len(a)+cap(b) }
func Use(a []byte, b string) int { return A(a).Read([]byte(b)) }
EOF
cat >"$w/unsafe-order/unsafe.go" <<'EOF'
package witness
type A []byte
func As(x []byte) A { return A(x) }
func Mark(b []byte) int { b[0]=7; return 1 }
func Observe(b []byte, d int) int { return 10/d + Mark(b) }
EOF
# A byte-to-string snapshot reads the live backing; a mere nominal cast
# copies the slice header. Pin Go's observed order before requiring refusal
# of each mixed expression shape.
for f in snapshot-direct snapshot-argument snapshot-nested; do
 case "$f" in
  snapshot-direct) expression='string(A(b))+mark(b)' ;;
  snapshot-argument) expression='join(string(A(b)),mark(b))' ;;
  snapshot-nested) expression='(string(A(b))+"")+join(mark(b),"")' ;;
 esac
 cat >"$w/$f/p.go" <<EOF
package witness
type A []byte
func mark(b []byte) string { b[0]='z'; return "!" }
func join(a,b string) string { return a+b }
func Snapshot(b []byte) string { return $expression }
EOF
 cat >"$w/$f/p_test.go" <<'EOF'
package witness
import "testing"
func TestSnapshot(t *testing.T) {
 b:=[]byte{'a'}
 if got:=Snapshot(b); got!="z!" || b[0]!='z' { t.Fatal(got,b) }
}
EOF
 (cd "$w/$f"; go test -p 1 .) >/dev/null
done
for f in unsafe-cap unsafe-order method-cap snapshot-direct snapshot-argument snapshot-nested; do
 (cd "$w/$f"; go test -p 1 .) >/dev/null
 if "$compiler" translate --source "$w/$f" --package . --tests omit --append-profile "$profile" --postprocess none --out "$w/refused-$f" >"$w/$f.log" 2>&1; then
   echo "unexpected acceptance: $f" >&2; exit 1
 fi
 test ! -e "$w/refused-$f"
done
grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/unsafe-cap.log"
grep -Fq 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/method-cap.log"
grep -Fq 'named slice cast graph mixes calls with potentially trapping operands' "$w/unsafe-order.log"
for f in snapshot-direct snapshot-argument snapshot-nested; do
 grep -Fq 'separate a map, pointer or slice read from sibling calls into separate statements' "$w/$f.log"
done

install_probe() {
 local root=$1 template=$2 mod
 mod=$(sed -n 's|^.*groups/\(p_[a-f0-9]*\)/mod.rs.*$|\1|p' "$root/src/lib.rs" | tail -1)
 test -n "$mod"
 sed "s/PACKAGE/$mod/" "$template" >"$root/src/bin/probe.rs"
}
install_probe "$w/rust" "$d/oracle/leveldb-bloom/probe.rs.in"
install_probe "$w/cast-rust" "$d/oracle/leveldb-bloom/cast-driver.rs.in"
rm -rf "$w/source" "$w/cast"
sys=$(rustc --print sysroot)/bin
for p in cargo rustc rustdoc; do ln -s "$sys/$p" "$w/tools/$p"; done
for p in cc gcc as ar ld; do ln -s "$(command -v "$p")" "$w/tools/$p"; done
! PATH="$w/tools" command -v go
native(){
 (cd "$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release; do
 args=(); [[ "$mode" != release ]] || args+=(--release)
 native "$w/rust" test --offline --locked --lib "${args[@]}" >"$w/tests-$mode"
 grep -Fq '3 passed; 0 failed' "$w/tests-$mode"
 native "$w/rust" run --offline --locked --quiet --bin probe "${args[@]}" >"$w/bloom-$mode"
 cmp "$w/expected" "$w/bloom-$mode"
 native "$w/cast-rust" run --offline --locked --quiet --bin probe "${args[@]}" >"$w/cast-$mode"
 cmp "$w/cast-expected" "$w/cast-$mode"
done
sed -i 's/,_g_slice_rhs); }/,0u8); }/' "$w/rust/src/ported/bloom/bloom.rs"
if native "$w/rust" test --offline --locked --lib g_TestSmallBloomFilter >"$w/mutation" 2>&1; then
 echo 'the deliberate filter encoding error was not caught' >&2; exit 1
fi
grep -Fq 'g_TestSmallBloomFilter ... FAILED' "$w/mutation"
printf '4,096 byte-exact Bloom records; SHA256 '; sha256sum "$w/expected" | cut -d' ' -f1
printf '16,417 cast and named-header cases; SHA256 '; sha256sum "$w/cast-expected" | cut -d' ' -f1
printf '%s\n' '3 original roots in native Go and Go-free Rust debug/release; compile-time/semantic controls passed'
