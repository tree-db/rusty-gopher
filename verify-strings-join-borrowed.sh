#!/usr/bin/env bash
# Run only with already-built, exact old and new compiler executables.
set -euo pipefail
[[ $# == 2 || $# == 3 ]]
old=$(realpath -e -- "$1") new=$(realpath -e -- "$2"); evidence=${3:-}
[[ -z $evidence || ( ! -e $evidence && ! -L $evidence ) ]]
# Ignore inherited Go paths, flags, process hooks and rustup installation
# before querying either toolchain. PATH selects the installed Go executable.
unset GOROOT GOCACHEPROG GODEBUG GOCOMPILEDEBUG GOTMPDIR GOTOOLDIR
unset RUSTC RUSTFLAGS CARGO_ENCODED_RUSTFLAGS CARGO_TARGET_DIR CARGO_HOME
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOMAXPROCS=1 GOTELEMETRY=off GOPROXY=off GOSUMDB=off RUSTUP_AUTO_INSTALL=0
# As with GOCACHEPROG, an explicit trusted opt-in may include arguments.
if [[ -n ${RG_STRINGS_JOIN_GOCACHEPROG:-} ]]; then
  export GOCACHEPROG="$RG_STRINGS_JOIN_GOCACHEPROG"
fi
[[ $(go version | awk '{print $3,$4}') == 'go1.26.3 linux/amd64' ]]
for compiler in "$old" "$new"; do
  [[ -x $compiler ]]
  [[ $(go version -m "$compiler" | awk 'NR == 1 { version=$NF } END { print version }') == go1.26.3 ]] ||
    { echo 'both go2rust executables must be built with Go 1.26.3' >&2; exit 2; }
done
sys=$(rustc --print sysroot)/bin
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
std_go=$(go env GOROOT)/src/strings/strings.go
[[ $(sha256sum "$std_go" | cut -d' ' -f1) == ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{tools,home,legacy/go,shared/go,receipts}
printf 'old %s\nnew %s\n' "$(sha256sum "$old" | awk '{print $1}')" "$(sha256sum "$new" | awk '{print $1}')" >"$w/receipts/compiler-sha256.txt"
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
for t in cc gcc as ar ld; do ln -s "$(realpath -- "$(command -v "$t")")" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
for abi in legacy shared; do printf 'module example.invalid/join/%s\n\ngo 1.26.3\n' "$abi" >"$w/$abi/go/go.mod"; done
cat >"$w/legacy/go/main.go" <<'GO'
package main

import (
    "fmt"
    "strings"
)

func change(a []string) string {
    a[1] = "from-separator"
    return ":\x00\xff:"
}

func main() {
    var nils []string
    empty := []string{}
    elems := []string{"OFF-LEFT", "a\x00", "\xffe\u0301", "", "OFF-RIGHT"}
    slice := elems[1:4:4]
    backingSep := "J\xff\x00Q"
    sep := backingSep[1:3]
    fmt.Println("nil", strings.Join(nils, sep))
    fmt.Println("empty", strings.Join(empty, sep))
    fmt.Println("zero", strings.Join([]string{"", ""}, ""))
    oneView := elems[2:3]
    one := strings.Join(oneView, "ignored")
    elems[2] = "after-single"
    fmt.Println("one", one)
    joined := strings.Join(slice, sep)
    elems[1] = "after-join"
    fmt.Println("joined", joined)
    fmt.Println("live", strings.Join(slice, change(elems)))
}
GO
python3 -I - "$w" <<'PY'
from pathlib import Path
import sys
w=Path(sys.argv[1]); src=(w/'legacy/go/main.go').read_bytes()
marker=b'func main() {\n'
assert src.count(marker)==1
(w/'shared/go/main.go').write_bytes(src.replace(marker,marker+b'    fmt.Println("shared", strings.TrimSpace(" pad "))\n',1))
PY
translate() { "$1" translate --source "$2" --package . --tests omit --postprocess none --out "$3"; }
native() {
  local crate=$1
  shift
  (cd "$crate"; env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for abi in legacy shared; do
  stage="$w/$abi"
  (cd "$stage/go"; go build -p 1 -buildvcs=false -o "$stage/program" .)
  "$stage/program" >"$w/receipts/$abi-go.stdout" 2>"$w/receipts/$abi-go.stderr"
  [[ ! -s "$w/receipts/$abi-go.stderr" ]]
  translate "$old" "$stage/go" "$stage/old"
  translate "$new" "$stage/go" "$stage/new"
  translate "$new" "$stage/go" "$stage/repeat"
  diff -rq -- "$stage/new" "$stage/repeat"
  rm -rf -- "$stage/go" "$stage/program" "$stage/repeat"
  if [[ $abi == legacy ]]; then
    grep -Fxq 'pub struct Str(Rc<Vec<u8>>);' "$stage/new/src/go_string.rs"
    [[ $(grep -c 'fn from_vec' "$stage/new/src/go_string.rs") == 1 ]]
  else
    grep -Fxq 'pub struct Str(Rc<Vec<u8>>, usize, usize);' "$stage/new/src/go_string.rs"
    [[ $(grep -c 'fn from_vec' "$stage/new/src/go_string.rs") == 1 ]]
  fi
  cmp -- "$stage/old/src/ported/main.rs" "$stage/new/src/ported/main.rs"
  cmp -- "$stage/old/go2rust-manifest.json" "$stage/new/go2rust-manifest.json"
  cmp -- "$stage/old/go2rust-stdlib-adapters.json" "$stage/new/go2rust-stdlib-adapters.json"
  for variant in old new; do
    for profile in debug release; do
      flags=(); [[ $profile == debug ]] || flags+=(--release)
      native "$stage/$variant" build --quiet --offline --locked "${flags[@]}"
      env -i PATH="$w/tools" HOME="$w/home" "$stage/$variant/target/$profile/go2rust-output" >"$w/receipts/$abi-$variant-$profile.stdout" 2>"$w/receipts/$abi-$variant-$profile.stderr"
      [[ ! -s "$w/receipts/$abi-$variant-$profile.stderr" ]]
      cmp -- "$w/receipts/$abi-go.stdout" "$w/receipts/$abi-$variant-$profile.stdout"
      rm -rf -- "$stage/$variant/target"
    done
  done
done
python3 -I - "$w/receipts" <<'PY'
from pathlib import Path
import sys
w=Path(sys.argv[1])
exp = (
    b"nil \nempty \nzero \none \xffe\xcc\x81\n"
    b"joined a\x00\xff\x00after-single\xff\x00\n"
    b"live from-separator:\x00\xff:after-single:\x00\xff:\n"
)
assert (w/'legacy-go.stdout').read_bytes()==exp
assert (w/'shared-go.stdout').read_bytes()==b"shared pad\n"+exp
PY
# Scope witnesses: identical spelling in a local package must not enable
# the stock runtime, and an escaping stock function value stays refused.
mkdir -p "$w/fake/go/strings" "$w/function-value/go"
printf 'module example.invalid/join/fake\n\ngo 1.26.3\n' >"$w/fake/go/go.mod"
cat >"$w/fake/go/strings/strings.go" <<'GO'
package strings
func Join(items []string, sep string) string { return items[1] + sep + items[0] }
GO
cat >"$w/fake/go/main.go" <<'GO'
package main

import (
    "fmt"
    "example.invalid/join/fake/strings"
)

func main() { fmt.Println(strings.Join([]string{"left", "right"}, "<>")) }
GO
printf 'module example.invalid/join/functionvalue\n\ngo 1.26.3\n' >"$w/function-value/go/go.mod"
cat >"$w/function-value/go/main.go" <<'GO'
package main

import ("fmt"; "strings")

func main() {
    fmt.Println(strings.Join([]string{"direct", "stock"}, "/"))
    f := strings.Join
    fmt.Println(f([]string{"first", "class"}, ":"))
}
GO
for scope in fake function-value; do
  stage="$w/$scope"
  (cd "$stage/go"; go build -p 1 -buildvcs=false -o "$stage/program" .)
  "$stage/program" >"$w/receipts/$scope-go.stdout" 2>"$w/receipts/$scope-go.stderr"
  [[ ! -s "$w/receipts/$scope-go.stderr" ]]
  rm -- "$stage/program"
done
printf 'right<>left\n' | cmp - "$w/receipts/fake-go.stdout"
printf 'direct/stock\nfirst:class\n' | cmp - "$w/receipts/function-value-go.stdout"
for variant in old new; do
  c=$old; [[ $variant == old ]] || c=$new
  translate "$c" "$w/fake/go" "$w/fake/$variant"
  if grep -R -qF -- 'strings_join' "$w/fake/$variant/src"; then exit 1; fi
  if [[ -f "$w/fake/$variant/go2rust-stdlib-adapters.json" ]]; then
    if grep -Fq '"strings.Join"' "$w/fake/$variant/go2rust-stdlib-adapters.json"; then exit 1; fi
  fi
  rc=0; out="$w/function-value/$variant"
  translate "$c" "$w/function-value/go" "$out" >"$w/receipts/function-value-$variant.json" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e $out && ! -L $out ]]
done
cmp -- "$w/receipts/function-value-old.json" "$w/receipts/function-value-new.json"
python3 -I - "$w/receipts/function-value-new.json" <<'PY'
import json, sys
from pathlib import Path
r = json.loads(Path(sys.argv[1]).read_bytes())
assert r["code"] == "unsupported" and r["path"] == "main.go" and r["line"] == 7, r
assert r["detail"] == "nonlocal selector or field/method", r
PY
diff -rq -- "$w/fake/old" "$w/fake/new"
rm -rf -- "$w/fake/go" "$w/function-value/go"
for variant in old new; do
  for profile in debug release; do
    flags=(); [[ $profile == debug ]] || flags+=(--release)
    native "$w/fake/$variant" build --quiet --offline --locked "${flags[@]}"
    env -i PATH="$w/tools" HOME="$w/home" "$w/fake/$variant/target/$profile/go2rust-output" >"$w/receipts/fake-$variant-$profile.stdout" 2>"$w/receipts/fake-$variant-$profile.stderr"
    [[ ! -s "$w/receipts/fake-$variant-$profile.stderr" ]]
    cmp -- "$w/receipts/fake-go.stdout" "$w/receipts/fake-$variant-$profile.stdout"
    rm -rf -- "$w/fake/$variant/target"
  done
done
# Add a private synthetic numeric test to a disposable copy, not an
# emitted acceptance crate or an original test suite. No huge allocation.
cp -a "$w/legacy/new" "$w/overflow"
cat >>"$w/overflow/src/go_std.rs" <<'RS'
#[cfg(test)]
mod join_size_receipt {
    use super::strings_join_size;

    #[test]
    fn pinned_go_join_length_guard() {
        let max = i64::MAX as usize;
        assert_eq!(strings_join_size(1, 0, [0, 0]), 0);
        assert_eq!(strings_join_size(3, max / 3 - 1, [4]), max);
        assert_eq!(strings_join_size(1, 0, [max]), max);
        let r = std::panic::catch_unwind(|| strings_join_size(3, max / 3, [0]));
        let m = r.expect_err("Go rejects separator equality threshold");
        assert_eq!(m.downcast_ref::<&str>(), Some(&"strings: Join output length overflow"));
        let r = std::panic::catch_unwind(|| strings_join_size(3, max / 3 - 1, [5]));
        let m = r.expect_err("Go rejects element sum above MaxInt");
        assert_eq!(m.downcast_ref::<&str>(), Some(&"strings: Join output length overflow"));
    }
}
RS
for profile in debug release; do
 flags=(); [[ $profile == debug ]] || flags+=(--release)
 native "$w/overflow" test --quiet --offline --locked "${flags[@]}" go_std::join_size_receipt::pinned_go_join_length_guard -- --exact >"$w/receipts/overflow-$profile.log" 2>&1
 grep -Fq '1 passed; 0 failed' "$w/receipts/overflow-$profile.log"
 rm -rf -- "$w/overflow/target"
done
if [[ -n $evidence ]]; then
 mkdir "$evidence"
 cp -a "$w/receipts" "$evidence/results"
 for abi in legacy shared fake; do
  mkdir "$evidence/$abi"
  cp -a "$w/$abi/old" "$w/$abi/new" "$evidence/$abi"
 done
fi
echo 'PASS Join-only and shared ABI outputs, live backing, unchanged call/metadata, typed fake and atomic function-value boundary, explicit numeric guard edges.'
