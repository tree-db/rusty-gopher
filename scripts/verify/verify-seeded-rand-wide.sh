#!/usr/bin/env bash
# Pure deterministic compatibility of explicit Go math/rand NewSource.
set -euo pipefail
[[ $# == 2 ]] || { printf 'usage: %s PREVIOUS_GO2RUST CANDIDATE_GO2RUST\n' "$0" >&2; exit 2; }
old="$(realpath -e -- "$1")"; new="$(realpath -e -- "$2")"
repo="$(cd -- "$(dirname -- "$0")/../.." && pwd -P)"
evidence="$repo/evidence/treedb-mvcc-seeded-rand-frontier"
w="$(mktemp -d)"; trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOPROXY=off GOSUMDB=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR
[[ "$(go env GOVERSION)" == go1.26.3 ]]
[[ "$(rustc --version | awk '{print $2}')" == 1.93.1 ]]
(cd "$(go env GOROOT)/src/math/rand"; sha256sum -c <<'SUMS'
e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab  rng.go
a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39  rand.go
SUMS
)
mkdir "$w"/{src,legacy,folded,tools,home}
printf 'module example.invalid/seeded-rand-wide\n\ngo 1.26.3\n' >"$w/src/go.mod"
cp "$w/src/go.mod" "$w/legacy/go.mod"
cp "$w/src/go.mod" "$w/folded/go.mod"
cat >"$w/src/main.go" <<'GO'
package main
import ("fmt"; r "math/rand")
func emit(seed int64) {
    fmt.Println(seed)
    a:=r.New(r.NewSource(seed))
    b:=r.New(r.NewSource(seed))
    x:=[]byte{251,252,1,1,1,1,1,1,1,1,1,1,1,1,253,254}
    alias:=x[:]
    n,err:=a.Read(nil)
    fmt.Println(n)
    fmt.Println(err==nil)
    n,err=a.Read(x[2:2:2])
    fmt.Println(n)
    fmt.Println(err==nil)
    n,err=a.Read(x[2:8:8]) // six of one stock seven-byte chunk
    fmt.Println(n)
    fmt.Println(err==nil)
    word:=a.Uint64()
    fmt.Println(word)     // does not erase the one remaining cached byte
    _,_=a.Read(x[8:9:9])
    small:=a.Intn(100000)
    fmt.Println(small)
    _,_=a.Read(x[6:14:14]) // crosses a fresh chunk boundary
    word=b.Uint64()       // a different instance still starts at its first word
    fmt.Println(word)
    for _, v:=range alias {fmt.Println(v)}
    word=a.Uint64()
    fmt.Println(word)
    short:=a.Uint32()
    fmt.Println(short)
}
func main() {
    for _, seed:=range []int64{0,1,3670,-12,-9223372036854775808,9223372036854775807} {emit(seed)}
}
GO
cat >"$w/legacy/main.go" <<'GO'
package main
import ("fmt"; r "math/rand")
func main() {
  a:=r.New(r.NewSource(3670))
  u:=a.Uint32()
  n:=a.Intn(100000)
  fmt.Println(u)
  fmt.Println(n)
}
GO
cat >"$w/folded/main.go" <<'GO'
package main
import ("fmt"; r "math/rand")
func main() {
    a := r.New(r.NewSource(3670))
    // Declaring a const proves the array length folds. The function
    // literal is not called; its typed Read site still selects the runtime.
    const folded = len([1]func(){func(){ _, _ = a.Read(nil) }})
    fmt.Println(folded)
    fmt.Println(a.Uint32())
}
GO
translate(){
  "$1" translate --source "$2" --package . --tests omit --postprocess none --out "$3"
}
(cd "$w/src"; go run -p 1 -buildvcs=false .) >"$w/go"
[[ "$(wc -l < "$w/go")" == 168 ]]
rc=0
translate "$old" "$w/src" "$w/old" >"$w/old.log" 2>&1 || rc=$?
[[ "$rc" == 2 && ! -e "$w/old" && ! -L "$w/old" ]]
grep -F 'native legacy Rand local cannot escape, rebind, or use unsupported methods' "$w/old.log" >/dev/null
translate "$old" "$w/legacy" "$w/legacy-old"
translate "$new" "$w/legacy" "$w/legacy-new"
# Compare the two legacy trees in the final custody check, after
# authenticating the exact top-level notice pair.
translate "$new" "$w/src" "$w/rust"
translate "$new" "$w/src" "$w/twin"
diff -rq "$w/rust" "$w/twin"
grep -F 'buffered Read' "$w/rust/go2rust-legacy-rand-profile.json" >/dev/null
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s -- "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$x")")" "$w/tools/$x"; done
! PATH="$w/tools" command -v go >/dev/null
native(){
  env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" TMPDIR="$w" \
    CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
    "$w/tools/cargo" run -j1 --locked --offline --quiet --manifest-path "$1/Cargo.toml" "${@:2}"
}
# No live byte-slice source or emitted Read call can cause go_slice to
# appear here. The chosen Read runtime must declare its own dependency.
[[ ! -e "$w/legacy-new/src/go_slice.rs" ]]
(cd "$w/folded"; go run -p 1 -buildvcs=false .) >"$w/folded-go"
[[ "$(wc -l < "$w/folded-go")" == 2 && "$(head -n1 "$w/folded-go")" == 1 ]]
translate "$new" "$w/folded" "$w/folded-rust"
test -f "$w/folded-rust/src/go_slice.rs"
grep -Fx 'pub mod go_slice;' "$w/folded-rust/src/main.rs" >/dev/null
grep -F 'target: crate::go_slice::Slice<u8>' "$w/folded-rust/src/go_legacy_rand.rs" >/dev/null
read_status=0
grep -Fq '.read(' "$w/folded-rust/src/ported/main.rs" || read_status=$?
[[ "$read_status" == 1 ]] || {
  printf 'folded Read call was emitted or could not be checked (grep status %s)\n' "$read_status" >&2; exit 1;
}
native "$w/folded-rust" >"$w/folded-debug"
native "$w/folded-rust" --release >"$w/folded-release"
cmp "$w/folded-go" "$w/folded-debug"
cmp "$w/folded-go" "$w/folded-release"
native "$w/rust" >"$w/debug"
native "$w/rust" --release >"$w/release"
cmp "$w/go" "$w/debug"
cmp "$w/go" "$w/release"
x="$w/twin/src/go_legacy_rand.rs"
grep -Fq 'self.1.set((word, left));' "$x"
sed -i 's/self.1.set((word, left));/self.1.set((0, 0));/' "$x"
native "$w/twin" >"$w/mutant"
! cmp -s "$w/go" "$w/mutant"
[[ "$(wc -l < "$w/mutant")" == 168 ]]
python3 -I -B - "$w" "$evidence" <<'PYTHON'
from pathlib import Path
from hashlib import sha256
import json
import stat
import subprocess
import sys
if not __debug__:
    raise SystemExit("assertions required")
d,e=map(Path,sys.argv[1:])
notice_pins = {
    "LICENSE-Go": "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad",
    "PATENTS-Go": "96f408bfae65bf137fc2525d3ecb030271c50c1e90799f87abf8846d8dd505cc",
}
notice_names = set(notice_pins)


def checked_notices(root, required):
    present = {p.name for p in root.iterdir()} & notice_names
    assert present == notice_names or (not required and not present), root
    for name in present:
        path = root / name
        metadata = path.lstat()
        assert stat.S_ISREG(metadata.st_mode) and metadata.st_nlink == 1, path
        assert 0 < metadata.st_size < 16 * 1024, path
        assert sha256(path.read_bytes()).hexdigest() == notice_pins[name], path


legacy_old, legacy_new = d / "legacy-old", d / "legacy-new"
checked_notices(legacy_old, False)
checked_notices(legacy_new, True)
# Remove only the two individually checked names at the project root.
# Retain recursive equality of every other path, including any nested names.
left = {p.name: p for p in legacy_old.iterdir() if p.name not in notice_names}
right = {p.name: p for p in legacy_new.iterdir() if p.name not in notice_names}
assert left.keys() == right.keys()
for name in sorted(left):
    old_kind = stat.S_IFMT(left[name].lstat().st_mode)
    new_kind = stat.S_IFMT(right[name].lstat().st_mode)
    # A file-vs-directory diff can otherwise compare to a nested basename.
    assert old_kind == new_kind and old_kind in {stat.S_IFREG, stat.S_IFDIR}, name
    subprocess.run(["diff", "-rq", "--", left[name], right[name]], check=True)

r=json.loads((e/"REPLAY.json").read_text())
want=(e/"expected-tape.txt").read_bytes()
assert len(want.splitlines())==r["rows"]==168
for phase in ("go","debug","release","mutant"):
    tape=(d/phase).read_bytes()
    assert sha256(tape).hexdigest()==r["tape_sha256"][phase]
    assert (tape==want)==(phase!="mutant")
def listing(root):
    return {p.relative_to(root).as_posix():p for p in root.rglob("*")
            if p.is_file() and "target" not in p.relative_to(root).parts}
archive_root, fresh_root = e / "generated", d / "rust"
checked_notices(archive_root, False)
checked_notices(fresh_root, True)
checked_notices(d / "folded-rust", True)
archive=listing(archive_root)
fresh=listing(fresh_root)
assert archive.keys()==r["generated_fixture_sha256"].keys()
assert archive.keys()-notice_names==fresh.keys()-notice_names
for path in archive:
    raw=archive[path].read_bytes()
    assert sha256(raw).hexdigest()==r["generated_fixture_sha256"][path]
    assert fresh[path].read_bytes()==raw
print("Frozen paired tapes and all generated fixture files match.")
PYTHON
printf '%s\n' 'Seeded Rand native parity: six seeds, interleaved words, alias/sentinel writes, nil/empty, cache mutant and exact legacy bytes'
