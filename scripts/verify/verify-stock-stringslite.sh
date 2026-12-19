#!/usr/bin/env bash
# Usage: ./verify-stock-stringslite.sh [current-go2rust]
set -euo pipefail
(( $# <= 1 )) || { echo "usage: $0 [current-go2rust]" >&2; exit 2; }
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
gr=$(go env GOROOT); gr=$(cd -- "$gr" && pwd -P)
sys="$(rustc --print sysroot)/bin"
w=$(mktemp -d); w=$(cd -- "$w" && pwd -P)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{home,native-home,tmp,tools}
export GOROOT="$gr" HOME="$w/home" XDG_CONFIG_HOME="$w/home/config" TMPDIR="$w/tmp"
export GOENV=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=off GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1
unset GOCOMPILEDEBUG GODEBUG CARGO_TARGET_DIR
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
[[ $("$sys/rustc" --version | awk '{print $2}') == '1.93.1' ]]
a="$d/oracle/stringslite"
p="$d/upstream/go-stock-stringslite"
c=${1:-"$w/compiler"}
if (( $# == 0 )); then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e -- "$c")
cmp "$p/strings.go" "$gr/src/internal/stringslite/strings.go"
(cd "$p"; printf '%s  strings.go\n' '764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985' | sha256sum -c)
[[ $(go list -f '{{.GoFiles}} {{.TestGoFiles}} {{.XTestGoFiles}}' internal/stringslite) == '[strings.go] [] []' ]]
package() {
 "$c" translate --source "$GOROOT/src" --stock-stdlib --package "./internal/$1" --tests omit --postprocess none --out "$w/$2"
}
package stringslite rust
package stringslite repeat
diff -rq "$w/rust" "$w/repeat"
diff -rq "$w/rust" "$d/generated/stringslite"
python3 -I - "$w/rust" <<'PY'
import json,sys
from pathlib import Path
out=Path(sys.argv[1])
manifest=json.loads((out/"go2rust-manifest.json").read_text())
assert manifest["files"]==[dict(go="internal/stringslite/strings.go",rust="src/ported/internal/stringslite/strings.rs",
    package="internal/stringslite",role="production",sha256="764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985")],manifest
receipt=json.loads((out/"go2rust-bytealg-profile.json").read_text())
assert receipt["provided"]==["internal/bytealg.IndexString","internal/bytealg.IndexRabinKarp","internal/bytealg.Cutover"],receipt
assert receipt["stringslite_fixed_tuning"]==31 and receipt["profile"]=="go1.26.3-linux-amd64-v1",receipt
assert not any(out.rglob("*.go"))
PY
atomic() {
 local name=$1 expected=$2 rc=0
 shift 2
 "$@" >"$w/refuse-$name.log" 2>&1 || rc=$?
 if [[ "$rc" != 2 || -e "$w/$name" || -L "$w/$name" ]] || ! grep -Fq "$expected" "$w/refuse-$name.log"; then
  cat "$w/refuse-$name.log" >&2
  echo "expected atomic refusal for $name, got $rc" >&2
  exit 1
 fi
}
atomic bad-profile 'requires Go 1.26.3 linux/amd64 v1 with empty GOFLAGS and GOEXPERIMENT' \
 env GOFLAGS=-tags=stringlite_replay_extra "$c" translate --source "$gr/src" --stock-stdlib --package ./internal/stringslite --tests omit --postprocess none --out "$w/bad-profile"

python3 -I "$a/cases.py" >"$w/cases.tsv"
cp "$a/observe.go.in" "$w/observe_test.go"
python3 -I - "$gr" "$w" <<'PY'
import json,sys
from pathlib import Path
gr,w=map(Path,sys.argv[1:])
# Adds only a test driver; none of the real Go source bytes are rewritten.
(w/"overlay.json").write_text(json.dumps({"Replace":{str(gr/"src/internal/stringslite/zz_rusty_gopher_observe_test.go"):str(w/"observe_test.go")}}))
PY
for branch in default avx2-off; do
 if [[ "$branch" == avx2-off ]]; then export GODEBUG=cpu.avx2=off; fi
 STRINGSLITE_CASES="$w/cases.tsv" go test -p 1 -vet=off -overlay "$w/overlay.json" -count=1 -v -run '^TestBytealgObserver$' internal/stringslite >"$w/go-$branch.log" 2>&1
 grep '^obs:' "$w/go-$branch.log" >"$w/go-$branch"
 grep '^tuning:' "$w/go-$branch.log"
 unset GODEBUG
done
grep -Fxq 'tuning:31' "$w/go-avx2-off.log"
[[ $(wc -l <"$w/go-default") == 4096 ]]
cmp "$w/go-default" "$w/go-avx2-off"
printf '880edf9acb59f9f329e54556f0cb28776495bf3cbe0bf779d8601e262b33c3ac  %s\n' "$w/go-default" | sha256sum -c

# Add separate authored Go callers to a scratch stock tree, not to the
# original package. The four fingerprinted standard files remain exact.
m="$w/toolchain"; mkdir -p "$m/src/internal"
for f in "$gr"/*; do if [[ "${f##*/}" != src ]]; then ln -s "$f" "$m/${f##*/}"; fi; done
for f in "$gr/src"/*; do if [[ "${f##*/}" != internal ]]; then ln -s "$f" "$m/src/${f##*/}"; fi; done
for f in "$gr/src/internal"/*; do if [[ "${f##*/}" != bytealg ]]; then ln -s "$f" "$m/src/internal/${f##*/}"; fi; done
cp -a "$gr/src/internal/bytealg" "$m/src/internal/bytealg"
cp -a "$a"/typed/* "$m/src/internal/"
export GOROOT="$m"
for name in bytealgreplay bytealgfold; do
 go run -p 1 "internal/$name" >"$w/$name.go"
 package "$name" "$name"
done
[[ ! -e "$w/bytealgfold/go2rust-bytealg-profile.json" ]]
for row in 'bytealgorder|byte-string cursor graph mixes calls with potentially trapping operands' \
 'bytealgcap|dynamic string-to-byte conversion may expose unmodeled slice capacity' \
 'bytealgbuiltin|parenthesized builtin is not lowered with native stock byte algorithms: len' \
 'bytealgmax|nonlocal selector or field/method' \
 'bytealgunsafeindex|nonlocal selector or field/method'; do
 name=${row%%|*}
 go test -p 1 "internal/$name" >"$w/$name.go-check"
 atomic "$name" "${row#*|}" package "$name" "$name"
done

for name in cargo rustc rustdoc; do ln -s "$sys/$name" "$w/tools/$name"; done
for name in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$name")")" "$w/tools/$name"; done
if PATH="$w/tools" command -v go >/dev/null; then echo 'Go on native PATH' >&2; exit 1; fi
native() {
 local target=$1 profile=$2 action=$3 flags=()
 shift 3
 if [[ "$profile" == release ]]; then flags=(--release); fi
 (cd "$target"; env -i PATH="$w/tools" HOME="$w/native-home" TMPDIR="$w/tmp" \
  CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings \
  STRINGSLITE_CASES="$w/cases.tsv" "$w/tools/cargo" "$action" --quiet --offline --locked "${flags[@]}" "$@")
}
cp "$a/observe.rs.in" "$w/rust/src/observe.rs"
printf '\n#[cfg(test)] mod observe;\n' >>"$w/rust/src/lib.rs"
for profile in debug release; do
 native "$w/rust" "$profile" test --lib -- --nocapture >"$w/rust-$profile.log" 2>&1
 grep '^obs:' "$w/rust-$profile.log" >"$w/rust-$profile"
 cmp "$w/go-default" "$w/rust-$profile"
 for name in bytealgreplay bytealgfold; do
  native "$w/$name" "$profile" run >"$w/$name.$profile"
  cmp "$w/$name.go" "$w/$name.$profile"
 done
done
# A hash hit is not equality. Each corpus contains an actual collision.
src="$w/rust/src/go_bytealg.rs"
grep -Fq 'h == expected && &s[..n] == sep' "$src"
sed -i 's/h == expected \&\& \&s\[\.\.n\] == sep/h == expected/' "$src"
native "$w/rust" release test --lib -- --nocapture >"$w/wrong-collision.log" 2>&1
grep '^obs:' "$w/wrong-collision.log" >"$w/wrong-collision"
rc=0; cmp -s "$w/go-default" "$w/wrong-collision" || rc=$?
[[ "$rc" == 1 ]] || { echo "collision mutant comparator returned $rc" >&2; exit 1; }
echo 'PASS: stock stringslite production, 4,096 comparisons/profile, typed bytealg controls and caught collision mutant'
