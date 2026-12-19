#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../..";pwd -P)
compiler=$(realpath "$1"); mkdir "$2"; out=$(realpath "$2")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
mkdir "$w/tools" "$w/home" "$w/prime"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
cp -R "$root/oracle/readable-rust-layout/module" "$w/mod"
cp "$root/oracle/readable-rust-layout/primes.go.in" "$w/prime/main.go"
printf 'module example.invalid/primes\ngo 1.26.3\n' >"$w/prime/go.mod"
(cd "$w/mod"; go run -buildvcs=false .; go test -count=1 ./service >&2) >"$out/command-go.txt"
(cd "$w/prime"; go run -buildvcs=false .) >"$out/prime-go.txt"
for pair in "mod command ." "mod library ./service" "prime prime ."; do
 read -r folder label pkg <<<"$pair"
 tests=omit; [[ $label != library ]] || tests=unit-examples
 for dest in "$out/$label" "$w/$label-repeat"; do
  "$compiler" translate --source "$w/$folder" --package "$pkg" --tests "$tests" --rust-layout readable --postprocess none --out "$dest"
 done
 diff -rq "$out/$label" "$w/$label-repeat"
done
"$compiler" translate --source "$w/mod" --package . --tests omit --postprocess none --out "$out/legacy"
"$compiler" translate --source "$w/mod" --package . --tests omit --rust-layout legacy --postprocess none --out "$w/legacy-explicit"
diff -rq "$out/legacy" "$w/legacy-explicit"
[[ ! -e "$out/legacy/go2rust-rust-layout.json" ]]
grep -F 'if is_prime(n) {' "$out/prime/src/ported/main.rs"
grep -F 'pub(super) fn is_prime' "$out/prime/src/ported/main.rs"
[[ ! -d "$out/command/src/groups" && ! -d "$out/library/src/groups" ]]
python3 -I -B - "$out" <<'PYTHON'
import pathlib,json,sys
out=pathlib.Path(sys.argv[1])
for root in ("command","library","prime"):
    d=out/root
    base=json.loads((d/"go2rust-manifest.json").read_bytes())
    plan=json.loads((d/"go2rust-rust-layout.json").read_bytes())
    assert plan["schema"]=="go2rust-rust-layout/v1" and plan["layout"]=="readable"
    assert {(f["go"],f["rust"]) for f in plan["files"]}=={(f["go"],f["rust"]) for f in base["files"]}
    assert len({p["rust_module"] for p in plan["packages"]})==len(plan["packages"])
    assert len({p["rust_module"] for p in plan["files"]})==len(plan["files"])
    assert len({p["id"] for p in plan["symbols"]})==len(plan["symbols"])
    assert all(len(p["id"])==16 for p in plan["symbols"])
    if root=="library":
        assert not any(p["go_name"]=="t" and p["go"].endswith("_test.go") for p in plan["symbols"])
        assert {p["go_name"] for p in plan["symbols"] if p["go_name"].startswith("Test")}=={"TestLocal","TestPublic"}
    if root=="command":
        shared=[p["rust_module"] for p in plan["packages"] if p["go_package"].endswith("/shared")]
        assert len(shared)==2 and "shared" in shared
        symbols=plan["symbols"]
        api={p["rust_name"] for p in symbols if p["go_name"] in ("APIValue","ApiValue")}
        assert len(api)==2 and "api_value" in api
        values={p["rust_name"] for p in symbols if p["go_name"]=="n" and p["go"]=="service/service.go"}
        assert "n" in values and len(values)==2
PYTHON
printf 'package main\nfunc main(){ _ = []int{1} }\n' >"$w/prime/main.go"
(cd "$w/prime"; go run -buildvcs=false .)
rc=0
"$compiler" translate --source "$w/prime" --package . --tests omit --rust-layout readable --postprocess none --out "$out/refused" >"$out/refusal.txt" 2>&1||rc=$?
[[ $rc == 2 && ! -e "$out/refused" && ! -L "$out/refused" ]]
grep -F '"code":"rust-layout"' "$out/refusal.txt"
printf 'package main\nfunc _(){}\nfunc _(){}\nfunc main(){}\n' >"$w/prime/main.go"
(cd "$w/prime"; go run -buildvcs=false .)
rc=0
"$compiler" translate --source "$w/prime" --package . --tests omit --rust-layout readable --postprocess none --out "$out/blank-refused" >"$out/blank-refusal.txt" 2>&1||rc=$?
[[ $rc == 2 && ! -e "$out/blank-refused" && ! -L "$out/blank-refused" ]]
grep -F 'readable layout requires ordinary non-generic functions' "$out/blank-refusal.txt"
rm -rf "$w/mod" "$w/prime" "$w/legacy-explicit" "$w/"*-repeat
for tool in rustc rustdoc cargo cc gcc ld as ar;do ln -s "$(command -v "$tool")" "$w/tools/$tool";done
! PATH="$w/tools" command -v go
native() {
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-${rust_case:?}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for mode in debug release; do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 for label in command prime; do
  rust_case="$label" native run --quiet --offline --locked --manifest-path "$out/$label/Cargo.toml" "${flags[@]}" >"$out/$label-rust-$mode.txt"
  cmp "$out/$label-go.txt" "$out/$label-rust-$mode.txt"
 done
 rust_case=library native test --quiet --offline --locked --manifest-path "$out/library/Cargo.toml" "${flags[@]}" >"$out/library-rust-$mode.txt"
 grep -F '2 passed; 0 failed' "$out/library-rust-$mode.txt"
done
