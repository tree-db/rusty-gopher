#!/usr/bin/env bash
# Whole real stock DAG: generated outputs, unmodified Go originals, independent graph model.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
source "$d/oracle/dag-corpus/archive-tree.sh"
src=$(cd "${1:-$d}" && pwd)
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS= CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
stock="$(go env GOROOT)/src/internal/dag"
testmode=${GO_DAG_TEST_MODE:-include}
[[ "$testmode" == include || "$testmode" == omit ]]
cat >"$w/go-pins" <<'PIN'
d3098737d07f2fd3a56ce616c58b6537e380ba0b7e27c9523d01b8ff0f6fdc37  alg.go
69b6f7bd61d971bac5ce944f3fe74c515f50a8121e5e0df3405ec9cc41fdcabd  alg_test.go
f7d404521d59f197ab71ba0df23c92981c6a032adcd3c22d425bcca09244f720  parse.go
841de4af6bdf605108ec816000bb91df14b751cf4d053130c9a882efae32ca65  parse_test.go
PIN
(cd "$stock";sha256sum -c "$w/go-pins")
(cd "$d/upstream/go-dag";sha256sum -c "$w/go-pins")
mkdir -p "$w/go/internal/dag" "$w/go/cmd/replay" "$w/empty"
printf 'module example.org/dag-replay\ngo 1.26.0\n' >"$w/go/go.mod"
cp "$d/upstream/go-dag/"*.go "$w/go/internal/dag/"
cp "$d/oracle/dag-corpus/main.go.in" "$w/go/cmd/replay/main.go"
profile=go1.26.3-linux-amd64-v1-heap
goflag=-gcflags=all=-d=variablemakethreshold=0
(
 cd "$w/go"
 go test -buildvcs=false "$goflag" -count=1 -v ./internal/dag >"$w/stock-tests"
 go build -buildvcs=false "$goflag" -o "$w/go-replay" ./cmd/replay
)
test "$(grep -c '^--- PASS:' "$w/stock-tests")" -eq 4
python3 "$d/oracle/dag-corpus/cases.py" "$w/input" "$w/model"
"$w/go-replay" <"$w/input" >"$w/go.out"
grep -v '^error' "$w/go.out" >"$w/go.good"
cmp "$w/model" "$w/go.good"
test "$(grep -c '^error' "$w/go.out")" -eq 8
rec="$d/oracle/dag-corpus/recorded"
(cd "$rec";sha256sum -c SHA256SUMS)
cmp "$rec/cases.tsv" "$w/input"
cmp "$rec/expected.tsv" "$w/go.out"
if [[ -n "${DAG_CAPTURE_PATH:-}" ]]; then
 test ! -e "$DAG_CAPTURE_PATH"
 mkdir "$DAG_CAPTURE_PATH"
 install -m0644 "$w/input" "$DAG_CAPTURE_PATH/cases.tsv"
 install -m0644 "$w/go.out" "$DAG_CAPTURE_PATH/expected.tsv"
fi
(cd "$src";go build -buildvcs=false -trimpath -o "$w/rusty" .)
for out in rust repeat;do
 "$w/rusty" translate --source "$w/go" --package ./internal/dag --tests "$testmode" \
   --append-profile "$profile" --out "$w/$out"
done
diff -ru "$w/rust" "$w/repeat"
if [[ "$testmode" == include ]];then
 copy_dag_archive_tree "$d/generated/dag" "$w/archive"
 diff -ru "$w/archive" "$w/rust"
fi
sym=$(python3 - "$w/rust/go2rust-manifest.json" "$testmode" <<'PY'
import hashlib,json,sys
m=json.load(open(sys.argv[1]))["files"]
r=[("alg.go","production"),("parse.go","production")]
if sys.argv[2]=="include":r.extend([("alg_test.go","test"),("parse_test.go","test")])
assert sorted((x["go"].rsplit("/",1)[1],x["role"]) for x in m)==sorted(r)
print("p_"+hashlib.sha256(m[0]["package"].encode()).hexdigest()[:16])
PY
)
mkdir "$w/rust/src/bin"
sed "s/PACKAGE as dg/$sym as dg/" "$d/oracle/dag-corpus/main.rs" >"$w/rust/src/bin/dag_corpus.rs"
tool=$(rustc --print sysroot)/bin
mkdir "$w/rust-tools"
for c in cargo rustc rustdoc;do ln -s "$tool/$c" "$w/rust-tools/$c";done
for c in ar as cc gcc ld;do ln -s "$(command -v "$c")" "$w/rust-tools/$c";done
! PATH="$w/rust-tools" command -v go
rm -rf "$w/go"
for mode in debug release;do
 flags=();if [[ $mode == release ]];then flags=(--release);fi
 if [[ "$testmode" == include ]];then
  PATH="$w/rust-tools" "$tool/cargo" test --offline --locked "${flags[@]}" --lib --manifest-path "$w/rust/Cargo.toml" >"$w/tests-$mode"
  grep -Fq '4 passed; 0 failed' "$w/tests-$mode"
 fi
 PATH="$w/rust-tools" "$tool/cargo" build --offline --locked "${flags[@]}" --bin dag_corpus --manifest-path "$w/rust/Cargo.toml"
 (cd "$w/empty";env -i PATH="$w/empty" "$w/rust/target/$mode/dag_corpus") <"$w/input" >"$w/$mode.out"
 cmp "$w/go.out" "$w/$mode.out"
done
# Wrong but compilable algorithm: keep the input instead of transposing it.
python3 - "$w/rust/src/ported/internal/dag/alg.rs" <<'PY'
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
match=re.search(r'(fn g_Transpose\([^\n]+\)\s*\{\n)',s)
assert match is not None
p.write_text(s[:match.end()]+'return;\n'+s[match.end():])
PY
PATH="$w/rust-tools" "$tool/cargo" build --offline --locked --bin dag_corpus --manifest-path "$w/rust/Cargo.toml"
(cd "$w/empty";env -i PATH="$w/empty" "$w/rust/target/debug/dag_corpus") <"$w/input" >"$w/mut.out"
if cmp -s "$w/go.out" "$w/mut.out";then exit 1;fi
printf 'PASS: %s actual stock DAG graph/syntax inputs and %s exact public observations per Rust profile, model parity and transpose mutation; test selection %s\n' "$(wc -l <"$w/input")" "$(wc -l <"$w/go.out")" "$testmode"
