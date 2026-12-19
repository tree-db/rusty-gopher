#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go version | awk '{print $3,$4}')" == 'go1.26.3 linux/amd64' ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
c=${1:-"$w/go2rust"}
if [[ $# -eq 0 ]]; then (cd "$d"; go build -p 1 -trimpath -buildvcs=false -o "$c" .); fi
c=$(realpath -- "$c")
u="$d/upstream/go-mod-semver-dc121ce"
p="$d/oracle/sort-interface"
(cd "$u"; sha256sum -c SHA256SUMS)
while read -r sha f; do [[ "$(git hash-object "$u/$f")" == "$sha" ]]; done < "$u/GIT-BLOBS"
python3 -I - "$u" <<'PY'
import hashlib
from pathlib import Path
import sys
u=Path(sys.argv[1])
files={p.name:p.read_bytes() for p in (u/'semver').iterdir()}
assert set(files) == {'semver.go','semver_test.go'}
def h(kind,data):
    return hashlib.sha1(kind+b' '+str(len(data)).encode()+b'\0'+data).digest()
tree=b''.join(b'100644 '+k.encode()+b'\0'+h(b'blob',v) for k,v in sorted(files.items()))
assert h(b'tree',tree).hex()=='137a30ebcc1ceecfb62dd4ee4cf282e92af09569'
PY
cp -a "$u" "$w/semver"
mkdir -p "$w/trace"
printf 'module example.invalid/sorttrace\n\ngo 1.26\n' > "$w/trace/go.mod"
cp "$p/trace.go.in" "$w/trace/trace.go"
(cd "$w/semver"; go test -p 1 -count=1 -v ./semver) > "$w/semver-go-test.log"
[[ "$(grep -c '^--- PASS: Test' "$w/semver-go-test.log")" == 9 ]]
grep -F -- '--- PASS: TestSort' "$w/semver-go-test.log"
for target in semver trace; do
  pkg=.; if [[ "$target" == semver ]]; then pkg=./semver; fi
  for gen in rust twin; do "$c" translate --source "$w/$target" --package "$pkg" --tests omit --postprocess none --out "$w/$target-$gen"; done
  diff -rq -- "$w/$target-rust" "$w/$target-twin"
done
rc=0
"$c" translate --source "$w/semver" --package ./semver --tests unit-examples --postprocess none --out "$w/semver-units" > "$w/frontier.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/semver-units" && ! -L "$w/semver-units" ]]
grep -F 'unsupported import math/rand' "$w/frontier.log"
python3 -I "$p/cases.py" "$w"
mkdir -p "$w"/{semver,trace}/cmd/probe "$w"/{semver,trace}-rust/src/bin
cp "$p/semver.go.in" "$w/semver/cmd/probe/main.go"
cp "$p/trace-driver.go.in" "$w/trace/cmd/probe/main.go"
python3 -I - "$p" "$w" <<'PY'
from pathlib import Path
import hashlib,sys
p,w=map(Path,sys.argv[1:])
for a,name,lib in [('semver','semver','golang.org/x/mod/semver'), ('trace','trace-driver','example.invalid/sorttrace')]:
    m='p_'+hashlib.sha256(lib.encode()).hexdigest()[:16]
    (w/(a+'-rust')/'src/bin/probe.rs').write_text((p/(name+'.rs.in')).read_text().replace('__PACKAGE__',m))
PY
for target in semver trace; do
  (cd "$w/$target"; go build -p 1 -trimpath -buildvcs=false -o "$w/$target-go-probe" ./cmd/probe)
  "$w/$target-go-probe" < "$w/$target.rows" > "$w/$target-go.out"
done
[[ $(wc -l < "$w/semver-go.out") == 4096 && $(wc -l < "$w/trace-go.out") == 512 ]]
for target in fake-len bad-order bad-capacity dynamic; do
  mkdir "$w/$target"
  printf 'module example.invalid/sort-denied-%s\n\ngo 1.26\n' "$target" >"$w/$target/go.mod"
  if [[ "$target" == fake-len ]]; then
    sed 's/return len(r)/return 19/' "$w/trace/trace.go" > "$w/$target/p.go"
  elif [[ "$target" == bad-order || "$target" == bad-capacity ]]; then
    cat >"$w/$target/p.go" <<'GO'
package p
import "sort"
type Values []int
func (v Values) Len() int {return len(v)}
func (v Values) Less(i,j int) bool {return v[i]<v[j]}
func (v Values) Swap(i,j int) {v[i],v[j]=v[j],v[i]}
func Sort(v Values){sort.Sort(v)}
GO
    if [[ "$target" == bad-order ]]; then
      cat >>"$w/$target/p.go" <<'GO'
func touch(b []byte) int {b[0]=3;return 5}
func Trouble(d int, b []byte) int {return 10/d+touch(b)}
GO
    else
      cat >>"$w/$target/p.go" <<'GO'
func Cap(s string) int {b:=[]byte(s); b[0]=0; return cap(b)}
GO
    fi
  else
    cat >"$w/$target/p.go" <<'GO'
package p
import "sort"
func Dynamic(v sort.Interface) bool {return sort.IsSorted(v)}
GO
  fi
  rc=0
  "$c" translate --source "$w/$target" --package . --tests omit --postprocess none --out "$w/$target-rust" > "$w/$target.log" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e "$w/$target-rust" && ! -L "$w/$target-rust" ]]
done
grep -F 'requires Len to return the real named slice length' "$w/fake-len.log"
grep -F 'calls with potentially trapping operands' "$w/bad-order.log"
grep -F 'dynamic string-to-byte conversion may expose unmodeled slice capacity' "$w/bad-capacity.log"
grep -F 'sort.Interface' "$w/dynamic.log"
sys="$(rustc --print sysroot)/bin"
mkdir "$w/tools" "$w/home"
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
rm -rf -- "$w/trace" "$w/semver"
native() { env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
for target in semver trace; do
  for profile in debug release; do
    flags=(); if [[ "$profile" == release ]]; then flags=(--release); fi
    native run --manifest-path "$w/$target-rust/Cargo.toml" --offline --locked --quiet --bin probe "${flags[@]}" < "$w/$target.rows" > "$w/$target-$profile.out"
    cmp "$w/$target-go.out" "$w/$target-$profile.out"
  done
done
sed -i 's/SortInterface { less, swap }.pdq(0, n, limit);/let _ = (less,swap,limit);/' "$w/trace-rust/src/go_sort_interface.rs"
native run --manifest-path "$w/trace-rust/Cargo.toml" --offline --locked --quiet --bin probe < "$w/trace.rows" > "$w/trace-mutant.out"
if cmp -s "$w/trace-go.out" "$w/trace-mutant.out"; then exit 1; fi
printf '%s\n'   'cde40e0546343750ecc557f538c4e413a19fce914baa1f09d11d2fde485d0e30  semver-go.out'   '7dc41e3150c0ea9f02175aad17dbcfca607ceeb4bcb1211764a98cbd20a69b64  trace-go.out'   | (cd "$w"; sha256sum -c)
if [[ -n ${SORT_INTERFACE_REPLAY_OUT:-} ]]; then
  out=$SORT_INTERFACE_REPLAY_OUT
  [[ ! -e "$out" && ! -L "$out" ]]
  parent=$(cd -- "$(dirname -- "$out")" && pwd -P)
  out="$parent/$(basename -- "$out")"
  stage=$(mktemp -d "$parent/.sort-interface.XXXXXXXX")
  trap 'rm -rf -- "$w" "$stage"' EXIT
  cp -a "$w/semver-twin" "$stage/generated-semver"
  cp -a "$w/trace-twin" "$stage/generated-side-effect-fixture"
  cp "$w/semver-go-test.log" "$w/frontier.log" "$stage/"
  mv -nT "$stage" "$out"
  [[ ! -e "$stage" ]]
fi
echo 'PASS: unchanged semver production, 4096 semantic rows and 512 callback traces/profile, all 9 original Go tests, atomic full native selection refusal (global Shuffle), and mutant detected; see verify-semver-string-singletons.sh for the separate eight-unit Rust selection'
