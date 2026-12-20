#!/usr/bin/env bash
set -euo pipefail
[[ $# == 3 ]] || { echo "usage: $0 GO2RUST PINNED_GO_EXP_GIT_CHECKOUT NEW_RESULTS" >&2; exit 2; }
cli=$(realpath "$1")
source_checkout=$(realpath "$2")
out=$3
pin=6f3686660aeea92f6340fbebc4c99578334fa568
profile=go1.26.3-linux-amd64-v1-heap
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1
export CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG GOCACHEPROG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
if [[ -n ${RG_SLICEX_GOCACHEPROG:-} ]]; then export GOCACHEPROG="$RG_SLICEX_GOCACHEPROG"; fi
[[ $(go version) == "go version go1.26.3 linux/amd64" && $(go version "$cli") == *': go1.26.3' ]]
[[ $(rustc --version | awk '{print $2}') == 1.93.1 ]]
mkdir "$out"
out=$(realpath "$out")
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w/module/iterx" "$w/module/slicex" "$w/bin" "$w/home"
python3 -I - "$source_checkout" "$pin" "$w/module" <<'PINNED'
import hashlib,pathlib,subprocess,sys
checkout,pin,root=sys.argv[1:]
files = {
 "go.mod":"e84dcc36b9f915eaebec7c9493258909a0c9e137",
 "LICENSE":"f49a4e16e68b128803cc2dcea614603632b04eac",
 "iterx/iterx.go":"9016e72d231a11d8f550625b03956b1ed0290bb2",
 "iterx/example_iterx_test.go":"e3bcd7b0a2bef91ad2c2cd49ac4fdc5c7416dd7f",
 "slicex/index.go":"2be9569536e8aa8c6ce74a11cdc82f75da1f7bd0",
 "slicex/iter.go":"37332eae3a92502de8bf01fa04446dccc2676533",
 "slicex/example_index_test.go":"1937905ae4d7a00f974c5162e3284cf4835a70b1",
 "slicex/example_iter_test.go":"0e71c79b479236b1a8f5d50fae139d7c85ab124a",
}
tracked=subprocess.check_output(["git","-C",checkout,"ls-tree","-r","--name-only",pin,"iterx","slicex"]).decode().splitlines()
assert set(tracked)==set(files)-{"go.mod","LICENSE"},tracked
for rel,oid in files.items():
    raw=subprocess.check_output(["git","-C",checkout,"show",f"{pin}:{rel}"])
    assert hashlib.sha1(f"blob {len(raw)}\0".encode()+raw).hexdigest()==oid,rel
    (pathlib.Path(root)/rel).write_bytes(raw)
PINNED
original=(ExampleFirstOr ExampleLast ExampleLastOr ExampleMap ExampleFilter)
selection=()
for name in "${original[@]}"; do selection+=(--example-root "$name"); done
go_original() {
    local root=$1 selector=$2
    (cd "$root"; go test -p 1 -count=1 -v -gcflags=all=-d=variablemakethreshold=0 -run "$selector" ./slicex)
}
go_original "$w/module" '^Example(FirstOr|Last|LastOr|Map|Filter)$' >"$out/original-go.log" 2>&1
for name in "${original[@]}"; do grep -Ex -- "--- PASS: $name \([0-9]+\.[0-9]+s\)" "$out/original-go.log"; done
args=(--package ./slicex --append-profile "$profile" --postprocess none)
"$cli" translate --source "$w/module" "${args[@]}" --tests omit --out "$out/production"
"$cli" translate --source "$w/module" "${args[@]}" --tests examples "${selection[@]}" --out "$out/native"
"$cli" translate --source "$w/module" "${args[@]}" --tests examples "${selection[@]}" --out "$w/repeat"
diff -r "$out/native" "$w/repeat"
python3 -I - "$w/module" "$out" <<'COUNTERS'
import hashlib,json,pathlib,sys
root,out=map(pathlib.Path,sys.argv[1:])
prod={"slicex/index.go":"production","slicex/iter.go":"production","iterx/iterx.go":"production"}
for name,expected in (("production",prod),("native",prod|{"slicex/example_index_test.go":"test","slicex/example_iter_test.go":"test"})):
    native=out/name
    rows=json.loads((native/"go2rust-manifest.json").read_text())["files"]
    assert len(rows)==len(expected) and {r["go"]:r["role"] for r in rows}==expected,rows
    for r in rows:
        assert (native/r["rust"]).is_file() and r["sha256"]==hashlib.sha256((root/r["go"]).read_bytes()).hexdigest(),r
roots=json.loads((out/"native/go2rust-test-selection.json").read_text())["roots"]
assert sorted((r["name"],r["kind"],r["selected"]) for r in roots)==[
    ("Example"+name,"example",True) for name in ("Filter","FirstOr","Last","LastOr","Map")],roots
fmt=json.loads((out/"native/go2rust-eager-rune-profile.json").read_text())
assert len(fmt["active_go_source_sha256"])==6 and "src/fmt/format.go" in fmt["active_go_source_sha256"],fmt
COUNTERS

for mode in runes capture changed-cap; do
    mod="$w/$mode"
    cp -r "$w/module" "$mod"
    python3 -I - "$mod" "$mode" <<'VARIANT'
import pathlib,sys
mod,mode=pathlib.Path(sys.argv[1]),sys.argv[2]
tests=mod/"slicex/example_iter_test.go"
if mode=="runes":
    with tests.open("a") as dest:
        dest.write("""
func ExampleMap_runes() {
    input := []int{0x1f642, 0xd800, -1, 0x110000, 65}
    output := slicex.Map(input, func(x int) string { return fmt.Sprintf("%c", x) })
    fmt.Println(output)
    // Output:
    // [🙂 � � � A]
}
""")
elif mode=="capture":
    s=tests.read_text()
    assert s.count("output := slicex.Map")==1 and s.count("'A'+x")==1
    tests.write_text(s.replace("output := slicex.Map","shift := 0\n\toutput := slicex.Map").replace("'A'+x","'A'+x+shift"))
else:
    provider=mod/"slicex/iter.go"
    s=provider.read_text()
    assert s.count("cap(input)")==1
    provider.write_text(s.replace("cap(input)","len(input)"))
VARIANT
    if [[ $mode == runes ]]; then
        go_original "$mod" '^ExampleMap_runes$' >"$out/runes-go.log" 2>&1
        grep -E '^--- PASS: ExampleMap_runes' "$out/runes-go.log"
        "$cli" translate --source "$mod" "${args[@]}" --tests examples --example-root ExampleMap_runes --out "$w/runes-rust"
        python3 -I - "$w/runes-rust/go2rust-test-selection.json" <<'RUNE_SELECTION'
import json,pathlib,sys
roots=json.loads(pathlib.Path(sys.argv[1]).read_text())["roots"]
selected=[(r["go"],r["name"],r["kind"]) for r in roots if r["selected"]]
assert selected==[("slicex/example_iter_test.go","ExampleMap_runes","example")], roots
RUNE_SELECTION
    else
        go_original "$mod" '^ExampleMap$' >"$out/$mode-go.log" 2>&1
        grep -E '^--- PASS: ExampleMap ' "$out/$mode-go.log"
        dest="$w/refused-$mode"
        rc=0
        "$cli" translate --source "$mod" "${args[@]}" --tests examples "${selection[@]}" --out "$dest" >"$out/$mode.json" 2>&1 || rc=$?
        [[ $rc == 2 && ! -e "$dest" && ! -L "$dest" ]]
        python3 -I - "$out/$mode.json" "$mode" <<'REFUSAL'
import json,pathlib,sys
d=json.loads(pathlib.Path(sys.argv[1]).read_text())
wanted={
    "capture":("slicex/example_iter_test.go","eager generic slice transforms requires a capture-free scalar callback literal"),
    "changed-cap":("slicex/iter.go","generic function must be a private local function with a body unless it has a certified Go ABI Sizeof body"),
}[sys.argv[2]]
assert d["code"]=="unsupported" and (d["path"],d["detail"])==wanted,d
REFUSAL
    fi
done

mkdir "$w/module/abi_probe"
cat > "$w/module/abi_probe/main.go" <<'GO_ABI'
package main
import ("fmt"; "github.com/min0625/go-exp/slicex")
func main() {
    owner := []int{777,1,2,3,4,888}
    for _, s := range [][]int{nil, make([]int,0,6), owner[1:5:5]} {
        mapped:=slicex.Map(s,func(i int)int { return i*2 })
        filtered:=slicex.Filter(s,func(i int)bool { return i%2==0 })
        fmt.Printf("%d:%d:%t %v %d:%d:%t %v %d:%d\n",len(mapped),cap(mapped),mapped==nil,mapped,
            len(filtered),cap(filtered),filtered==nil,filtered,slicex.FirstOr(s,-1),slicex.LastOr(s,-1))
        if len(mapped)>0 { mapped[0]=99; fmt.Println(s[0],slicex.Last(s)) }
    }
    mapInput := []int{1,2,3}
    mapAlias := mapInput[:]
    mapped := slicex.Map(mapInput,func(i int) int { if i==1 { mapAlias[1]=20 }; return i*2 })
    fmt.Printf("alias-map %v %v\n", mapped, mapInput)
    filterInput := []int{1,2,3}
    filterAlias := filterInput[:]
    filtered := slicex.Filter(filterInput,func(i int) bool { if i==1 { filterAlias[1]=20 }; return i>=10 })
    fmt.Printf("alias-filter %v %v\n", filtered, filterInput)
}
GO_ABI
(cd "$w/module"; go run -p 1 -gcflags=all=-d=variablemakethreshold=0 ./abi_probe) >"$out/abi-go.log"
mod=$(printf '%s' 'github.com/min0625/go-exp/slicex' | sha256sum | cut -c1-16)
cat >"$w/abi-template.rs" <<'RUST_ABI'
use go2rust_output::{
    go_slice::Slice,
    P_MOD::{g_Filter,g_FirstOr,g_Last,g_LastOr,g_Map},
};
fn text(s: &Slice<i64>) -> String {
    format!("[{}]",s.to_vec().iter().map(i64::to_string).collect::<Vec<_>>().join(" "))
}
fn main() {
    let owner=Slice::literal(vec![777,1,2,3,4,888]);
    for s in [Slice::<i64>::default(),Slice::make(0,Some(6)),owner.view(Some(1),Some(5),Some(5))]{
        let m=g_Map(s.clone(),Some(|i:i64|i*2));
        let f=g_Filter(s.clone(),Some(|i:i64|i%2==0));
        println!("{}:{}:{} {} {}:{}:{} {} {}:{}",m.len(),m.cap(),m.is_nil(),text(&m),
            f.len(),f.cap(),f.is_nil(),text(&f),g_FirstOr(s.clone(),-1),g_LastOr(s.clone(),-1));
        if m.len()>0 {m.set(0,99);println!("{} {}",s.get(0),g_Last(s));}
    }
    let map_input=Slice::literal(vec![1i64,2,3]);
    let map_alias=map_input.clone();
    let mapped=g_Map(map_input.clone(),Some(|i:i64| {if i==1 {map_alias.set(1,20);} i*2}));
    println!("alias-map {} {}",text(&mapped),text(&map_input));
    let filter_input=Slice::literal(vec![1i64,2,3]);
    let filter_alias=filter_input.clone();
    let filtered=g_Filter(filter_input.clone(),Some(|i:i64| {if i==1 {filter_alias.set(1,20);} i>=10}));
    println!("alias-filter {} {}",text(&filtered),text(&filter_input));
}
RUST_ABI
sed "s/P_MOD/p_$mod/" "$w/abi-template.rs" >"$w/abi.rs"
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/bin/$x"; done
for x in cc gcc ld as ar; do ln -s "$(command -v "$x")" "$w/bin/$x"; done
! PATH="$w/bin" command -v go
native() {
    local op=$1 manifest=$2 target="$w/target"
    shift 2
    # The two generated library roots have the same Cargo identity. Never
    # let the isolated example reuse the original suite's test executable.
    if [[ $manifest == "$w/runes-rust/Cargo.toml" ]]; then target="$w/target-runes"; fi
    env -i HOME="$w/home" PATH="$w/bin" CARGO_HOME="$w/home" CARGO_TARGET_DIR="$target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/bin/cargo" "$op" --offline --locked --manifest-path "$manifest" "$@"
}
for mode in debug release; do
    flags=(); opt=()
    if [[ $mode == release ]]; then flags+=(--release); opt+=(-C opt-level=3); fi
    native build "$out/production/Cargo.toml" "${flags[@]}" --lib >"$out/production-$mode.log" 2>&1
    env -i HOME="$w/home" PATH="$w/bin" "$w/bin/rustc" --edition=2021 "${opt[@]}" \
        --extern "go2rust_output=$w/target/$mode/libgo2rust_output.rlib" -L "dependency=$w/target/$mode/deps" "$w/abi.rs" -o "$w/abi-$mode" >"$out/abi-build-$mode.log" 2>&1
    env -i HOME="$w/home" PATH="$w/bin" "$w/abi-$mode" >"$out/abi-rust-$mode.log"
    cmp "$out/abi-go.log" "$out/abi-rust-$mode.log"
    native test "$out/native/Cargo.toml" "${flags[@]}" --lib -- --list >"$out/rust-$mode-list.log" 2>&1
    [[ $(grep -Ec ': test$' "$out/rust-$mode-list.log") == 5 ]]
    for name in "${original[@]}"; do grep -E "(^|::)g_$name: test$" "$out/rust-$mode-list.log"; done
    native test "$out/native/Cargo.toml" "${flags[@]}" --lib >"$out/rust-$mode.log" 2>&1
    grep -F '5 passed; 0 failed' "$out/rust-$mode.log"
    native test "$w/runes-rust/Cargo.toml" "${flags[@]}" --lib -- --list >"$out/runes-$mode-list.log" 2>&1
    [[ $(grep -Ec ': test$' "$out/runes-$mode-list.log") == 1 ]]
    rune_test=$(sed -nE 's/^((.*::)?g_ExampleMap_runes): test$/\1/p' "$out/runes-$mode-list.log")
    [[ -n $rune_test ]]
    native test "$w/runes-rust/Cargo.toml" "${flags[@]}" --lib -- --exact "$rune_test" >"$out/runes-$mode.log" 2>&1
    grep -F '1 passed; 0 failed' "$out/runes-$mode.log"
done
printf '%s\n' 'PASS: entire pinned slicex production graph and all 5 unchanged examples, plus live-slice ABI and codepoint controls'
