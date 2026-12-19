#!/usr/bin/env bash
# Existing strings.Builder.Write must compose with the shared string ABI.
# Optional first argument: exact unpatched translator for the negative replay.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$w/gopher" .)
mkdir -p "$w/empty" "$w/go-shared" "$w/go-cut" "$w/go-legacy"
cat >"$w/main.in" <<'GO'
package main
import ("fmt";"strings")
func observe(s string) string { __OBSERVE__ }
func write(b *strings.Builder, data []byte) {
 n,err:=b.Write(data)
 fmt.Println("write",n,err==nil)
}
func main() {
 b:=new(strings.Builder)
 alias:=b
 initial:=b.String()
 write(b,[]byte("ABC"))
 first:=alias.String()
 fmt.Println("first",len(first),first,observe(first))
 write(alias,nil)
 afterEmpty:=b.String()
 view:=first[1:3]
 write(alias,[]byte(view))
 second:=b.String()
 write(b,[]byte("\xff\x00É"))
 third:=alias.String()
 write(alias,[]byte("Z"))
 last:=b.String()
 fmt.Println("lengths",len(initial),len(first),len(afterEmpty),len(second),len(third),len(last))
 fmt.Println("snapshots",first,afterEmpty,view,second)
 fmt.Println("raw",third,last,observe(last))
}
GO
for variant in shared cut legacy; do
 source="$w/go-$variant"
 printf 'module example.org/builder-replay\ngo 1.26.0\n' >"$source/go.mod"
 value='return s'
 if [[ "$variant" == shared ]]; then value='return strings.ToLower(s)'; fi
 if [[ "$variant" == cut ]]; then value='a,b,ok:=strings.Cut(s,"B"); if ok {return b}; return a'; fi
 sed "s/__OBSERVE__/$value/" "$w/main.in" >"$source/main.go"
 (cd "$source"; go build -p 1 -buildvcs=false -o "$w/go-bin-$variant" .)
 "$w/go-bin-$variant" >"$w/want-$variant"
done
python3 - "$w" <<'PY'
from pathlib import Path
import sys
w=Path(sys.argv[1])
for mode,first,last in (
    ('shared',b'abc',b'abcbc\xef\xbf\xbd\x00\xc3\xa9z'),
    ('cut',b'C',b'CBC\xff\x00\xc3\x89Z'),
    ('legacy',b'ABC',b'ABCBC\xff\x00\xc3\x89Z'),
):
    out=(w/f'want-{mode}').read_bytes()
    assert b'first 3 ABC '+first+b'\n' in out,out
    assert b'lengths 0 3 3 5 9 10\n' in out,out
    assert b'snapshots ABC ABC BC ABCBC\n' in out,out
    assert b'raw ABCBC\xff\x00\xc3\x89 ABCBC\xff\x00\xc3\x89Z '+last+b'\n' in out,out
    assert [line for line in out.splitlines() if line.startswith(b'write ')] == [
        b'write 3 true',b'write 0 true',b'write 2 true',b'write 4 true',b'write 1 true'],out
PY
translate() {
 "$1" translate --source "$w/go-$2" --package . --postprocess none --out "$w/$3"
}
native() {
 local dir=$1 mode=$2 flags=()
 if [[ "$mode" == release ]]; then flags+=(--release); fi
 RUSTFLAGS=-Awarnings cargo build --offline --locked --quiet "${flags[@]}" --manifest-path "$w/$dir/Cargo.toml"
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/$dir/target/$mode/go2rust-output")
}
if [[ -n "$old" ]]; then
 translate "$old" shared old
 if native old debug >"$w/old.out" 2>"$w/old.err"; then
  echo 'expected the old empty snapshot to fail its bounds check' >&2
  exit 1
 fi
 grep -aFxq 'write 3 true' "$w/old.out"
 grep -aFxq 'first 0  ' "$w/old.out"
 grep -aFq 'string slice bounds out of range' "$w/old.err"
fi
for variant in shared cut legacy; do translate "$w/gopher" "$variant" "$variant"; done
grep -qF 'pub struct Str(Rc<Vec<u8>>, usize, usize);' "$w/shared/src/go_string.rs"
grep -qF 'pub struct Str(Rc<Vec<u8>>, usize, usize);' "$w/cut/src/go_string.rs"
grep -qF 'pub struct Str(Rc<Vec<u8>>);' "$w/legacy/src/go_string.rs"
rm -rf "$w/go-shared" "$w/go-cut" "$w/go-legacy"
for variant in shared cut legacy; do
 for mode in debug release; do
  native "$variant" "$mode" >"$w/got"
  cmp "$w/want-$variant" "$w/got"
 done
done
echo 'PASS: existing Builder writes, nil append, raw bytes, and old snapshots under both string representations and native Rust profiles'
