#!/usr/bin/env bash
# Prove scoped filepath behavior and keep generated runs independent of the Go checkout.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_PROFILE_TEST_DEBUG=0
export RUSTFLAGS=-Awarnings
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
src="$w/go/replay"
mkdir -p "$src/testdata" "$w/empty"
printf 'module example.org/pathfixture\ngo 1.26.0\n' >"$w/go/go.mod"
printf 'package replay\nimport p "path/filepath"\nfunc Base(s string) string {return p.Base(s)}\n' >"$src/replay.go"
for i in $(seq -w 52 -1 1); do printf 'fixture # %s\n\000\377' "$i" >"$src/testdata/$i.txt"; done
printf '"duplicate, also raw bytes"\000\377' >"$src/testdata/.hidden.txt"
cp "$src/testdata/.hidden.txt" "$src/testdata/same.txt"
printf '' >"$src/testdata/other.dat"
printf 'square brackets\n' >"$src/testdata/[raw].cap"
cat >"$src/replay_test.go" <<'GO'
package replay
import ("fmt"; loc "path/filepath"; "testing")
const wildcard string = "testdata/*.txt"
func TestPaths(t *testing.T) {
    for _, s := range []string{"","/","//","///","foo","./foo","/foo//bar//","/a/..", "a/\xff","foo\\bar\\", "a/\x00b","/ñ//","x/", "a/."} {
        fmt.Println("OBS base",Base(s))
    }
    files,err:=loc.Glob(wildcard)
    fmt.Println("OBS glob",len(files),cap(files),files==nil,err==nil)
    for _, f := range files {
        t.Run(loc.Base(f),func(c *testing.T){
            fmt.Println("OBS file",f,loc.Base(f))
            if f=="" {c.Fatal("file name lost")}
        })
    }
    one,err:=loc.Glob("testdata/other.dat")
    fmt.Println("OBS literal",len(one),cap(one),err==nil,one[0])
    escaped,err:=loc.Glob("testdata/\\[raw\\].cap")
    fmt.Println("OBS escaped",len(escaped),cap(escaped),err==nil,escaped[0])
    none,err:=loc.Glob("testdata/?.absent")
    fmt.Println("OBS absent",len(none),cap(none),none==nil,err==nil)
}
GO
(cd "$src"; go test -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -count=1 -v .) >"$w/go.log"
LC_ALL=C grep -a 'OBS ' "$w/go.log" >"$w/expected"
translate() {
    "$w/gopher" translate --source "$w/go" --package ./replay --tests include --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none "$@"
}
translate --test-fixtures testdata --out "$w/rust"
translate --test-fixtures testdata --out "$w/again"
diff -ru "$w/rust" "$w/again"
python3 - "$w/rust" "$src" <<'PY'
from pathlib import Path
import hashlib,json,sys
out,src=map(Path,sys.argv[1:])
ledger=json.loads((out/'go2rust-test-fixtures.json').read_text())
assert ledger['root']=='replay/testdata'
entries=ledger['files']
assert len(entries)==56
assert [e['path'] for e in entries]==sorted(e['path'] for e in entries)
for e in entries:
    emitted=(out/e['output']).read_bytes()
    assert emitted==(src/e['path']).read_bytes()
    assert len(emitted)==e['bytes'] and hashlib.sha256(emitted).hexdigest()==e['sha256']
assert len(list((out/'go2rust-fixture-data').iterdir()))==55
PY
# Move the original authored fixture directory away before compiling or
# running Rust. Cargo's include_bytes paths must resolve to the sealed copy.
mv "$src/testdata" "$w/moved-fixtures"
for mode in debug release; do
    opts=()
    if [[ $mode == release ]]; then opts=(--release); fi
    (cd "$w/empty"; cargo test --quiet --offline --locked --manifest-path "$w/rust/Cargo.toml" "${opts[@]}" -- --nocapture --test-threads=1) >"$w/$mode.log" 2>&1
    LC_ALL=C grep -a 'OBS ' "$w/$mode.log" | sed 's/^\.//;s/^test .* \.\.\. //' >"$w/result"
    cmp "$w/expected" "$w/result"
done
# A result-order regression must fail even if all of the paths are present.
sed -i 's/for p in paths {/for p in paths.iter().rev() {/' "$w/rust/src/go_fixtures.rs"
(cd "$w/empty"; cargo test --quiet --offline --locked --manifest-path "$w/rust/Cargo.toml" -- --nocapture --test-threads=1) >"$w/mutant.log" 2>&1
LC_ALL=C grep -a 'OBS ' "$w/mutant.log" | sed 's/^\\.//;s/^test .* \\.\\.\\. //' >"$w/mutant"
if cmp -s "$w/expected" "$w/mutant"; then
    echo 'glob order mutant survived' >&2; exit 1
fi
mv "$w/moved-fixtures" "$src/testdata"

refuses() {
    local msg=$1 id=$2
    shift 2
    if translate "$@" --out "$w/$id" >"$w/$id.log" 2>&1; then
        echo "unexpectedly translated: $id" >&2; exit 1
    fi
    grep -Fq "$msg" "$w/$id.log"
    test ! -e "$w/$id"
}
refuses 'filepath.Glob requires --test-fixtures' no-opt
refuses 'expected one literal directory name beneath' nonleaf --test-fixtures ./testdata
ln -s testdata "$src/linked"
refuses 'fixture directory must exist and not be a symlink' root-link --test-fixtures linked
ln -s other.dat "$src/testdata/linked.dat"
refuses 'fixture entries must be regular files' entry-link --test-fixtures testdata
rm "$src/testdata/linked.dat"
sed -i 's@const wildcard string = "testdata/\*.txt"@const wildcard string = "testdata/["@' "$src/replay_test.go"
refuses 'malformed filepath.Glob fixture pattern' malformed --test-fixtures testdata
sed -i 's@const wildcard string = "testdata/\["@const wildcard string = "testdata/nested/*.txt"@' "$src/replay_test.go"
refuses 'filepath.Glob requires one component under' nested --test-fixtures testdata
sed -i 's@const wildcard string = "testdata/nested/\*.txt"@func pattern() string {return "testdata/*.txt"}@;s@loc.Glob(wildcard)@loc.Glob(pattern())@' "$src/replay_test.go"
refuses 'filepath.Glob requires a constant pattern' dynamic --test-fixtures testdata
printf 'fixture paths: %s exact native Go/Rust records; %s files captured and hashed; order mutant detected, absent and unapproved scopes checked\n' \
    "$(wc -l <"$w/expected")" 56
