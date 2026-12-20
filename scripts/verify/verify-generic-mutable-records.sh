#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../.."; pwd -P)
p="$root/oracle/generic-mutable-records"
up="$root/upstream/zyedidia-stack-fa8e326"
cli=$(realpath "$1")
w=$(mktemp -d)
echo "phase A replay results: $w"
export GOTOOLCHAIN=local GOENV=off GOPROXY=off GOSUMDB=off GOWORK=off CGO_ENABLED=0 GOAMD64=v1 GOMAXPROCS=1 GOFLAGS=
mkdir -p "$w/upstream/stack" "$w/upstream/control" "$w/consumer/src" "$w/toolbin" "$w/empty-home"
cp "$up/stack/stack.go" "$up/stack/stack_test.go" "$w/upstream/stack/"
cp "$up/go.mod" "$up/go.sum" "$up/LICENSE" "$w/upstream/"
while read -r sha source; do
    [[ $(git hash-object "$w/upstream/$source") == "$sha" ]]
done < "$p/source.tsv"
cp "$p/go_oracle.go.in" "$w/upstream/control/main.go"
mkdir -p "$w/upstream/portconsumer"
cp "$p/caller/check.go.in" "$w/upstream/portconsumer/check.go"
cp "$p/caller/check_test.go.in" "$w/upstream/portconsumer/check_test.go"
for c in int64 function_value method_value; do
    mkdir -p "$w/upstream/no_$c"
    cp "$p/caller/$c.go.in" "$w/upstream/no_$c/demo.go"
done
(
    cd "$w/upstream"
    go test -buildvcs=false -p 1 -count=1 -v ./stack ./portconsumer ./no_int64 ./no_function_value ./no_method_value
    GOFLAGS="-gcflags=all=-d=variablemakethreshold=0" go build -buildvcs=false -p 1 -o "$w/go-oracle" ./control
) > "$w/go.log"
profile=go1.26.3-linux-amd64-v1-heap
for out in first repeat; do
    "$cli" translate --source "$w/upstream" --package ./stack --tests omit --append-profile "$profile" --postprocess none --out "$w/$out"
done
diff -ru "$w/first" "$w/repeat"
# A distinct Go source package has to use go/types ctor binding and method
# dispatch. Its generated Rust runs the unchanged fixture assertions.
"$cli" translate --source "$w/upstream" --package ./portconsumer --tests unit-examples --append-profile "$profile" --postprocess none --out "$w/typed-client"
for c in int64 function_value method_value; do
    rc=0
    "$cli" translate --source "$w/upstream" --package "./no_$c" --tests omit --append-profile "$profile" --out "$w/refused-$c" > "$w/refused-$c.json" 2>&1 || rc=$?
    [[ $rc == 2 && ! -e "$w/refused-$c" && ! -L "$w/refused-$c" ]]
done
python3 - "$w" <<'PY_ABI'
import hashlib,json,pathlib,sys
w=pathlib.Path(sys.argv[1])
records={
 ("github.com/zyedidia/generic/stack","Stack",k,"__rg_record_g_Stack_"+k,False)
 for k in ("int","string")
}
ctors={
 ("github.com/zyedidia/generic/stack","New",k,"__rg_ctor_g_New_"+k,False)
 for k in ("int","string")
}
for out in (w/"first",w/"typed-client"):
 for name,key,want in (("generic-records","type",records),("specializations","function",ctors)):
  raw=json.loads((out/f"go2rust-{name}.json").read_text())
  tuples={(row["package"],row[key],row["go_type_args"][0],row["rust_symbol"],row.get("test_only",False)) for row in raw}
  assert len(raw)==2 and tuples==want,(out,name,raw)
src=(w/"typed-client/src/ported/portconsumer/check.rs").read_text()
for _,_,_,s,_ in records|ctors:
 assert s in src,(s,src)
for f, diagnostic in {
 "int64":"generic mutable constructor currently supports only builtin int or string",
 "function_value":"generic function values are not lowered",
 "method_value":"method values and method expressions are not lowered",
}.items():
 diag=json.loads((w/f"refused-{f}.json").read_text())
 assert diag.get("code")=="unsupported" and diag.get("path")==f"no_{f}/demo.go" and diagnostic in diag.get("detail",""),(f,diag)
sel=json.loads((w/"typed-client/go2rust-test-selection.json").read_text())["roots"]
assert [(row["name"],row["kind"],row["selected"]) for row in sel]==[("TestTranspiledStackBindings","unit",True)],sel
manifest=json.loads((w/"typed-client/go2rust-manifest.json").read_text())["files"]
expected={"stack/stack.go":"production","portconsumer/check.go":"production","portconsumer/check_test.go":"test"}
assert len(manifest)==len(expected) and {row["go"]:row["role"] for row in manifest}==expected,manifest
for row in manifest:
 assert hashlib.sha256((w/"upstream"/row["go"]).read_bytes()).hexdigest()==row["sha256"],row
 assert (w/"typed-client"/row["rust"]).is_file(),row
PY_ABI
python3 - "$w/first/go2rust-manifest.json" "$w/upstream" <<'PY'
import hashlib,json,pathlib,sys
mf,upstream = map(pathlib.Path,sys.argv[1:])
files=json.loads(mf.read_text())['files']
assert len(files)==1 and files[0]['go']=='stack/stack.go' and files[0]['role']=='production', files
assert files[0]['sha256']==hashlib.sha256((upstream/files[0]['go']).read_bytes()).hexdigest()
assert (mf.parent/files[0]['rust']).is_file(),files
source = (mf.parent/files[0]['rust']).read_text()
for kind in ("int", "string"):
    declaration = f"#[derive(Clone, Debug, Default)]\npub struct __rg_record_g_Stack_{kind} {{"
    assert source.count(declaration) == 1, (kind, files)
PY
cp "$p/rust_consumer.rs.in" "$w/consumer/src/main.rs"
cat > "$w/consumer/Cargo.toml" <<'CARGO'
[package]
name = "stack-abi-consumer"
version = "0.0.0"
edition = "2021"
publish = false
[dependencies.go2rust-output]
path = "../first"
CARGO
rustbin=$(rustc --print sysroot)/bin
for name in rustc rustdoc cargo; do ln -s "$rustbin/$name" "$w/toolbin/$name"; done
for name in cc gcc ar as ld; do ln -s "$(command -v "$name")" "$w/toolbin/$name"; done
rustrun() { env -i HOME="$w/empty-home" CARGO_HOME="$w/empty-home/cargo" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 RUSTFLAGS=-Awarnings PATH="$w/toolbin" "$w/toolbin/cargo" run -q --offline --manifest-path "$w/consumer/Cargo.toml" "$@"; }
for mode in debug release; do
    cargoargs=(); [[ "$mode" == debug ]] || cargoargs=(--release)
    native_test() { env -i HOME="$w/empty-home" CARGO_HOME="$w/empty-home/cargo" CARGO_INCREMENTAL=0 CARGO_BUILD_JOBS=1 RUSTFLAGS=-Awarnings PATH="$w/toolbin" "$w/toolbin/cargo" test --offline --manifest-path "$w/typed-client/Cargo.toml" "${cargoargs[@]}" --lib -- "$@"; }
    native_test --list > "$w/client.$mode.list"
    root=$(sed -n 's/: test$//p' "$w/client.$mode.list")
    [[ $root =~ ^p_[a-f0-9]{16}::f_[a-f0-9]{16}::g_TestTranspiledStackBindings$ ]]
    native_test --exact "$root" > "$w/client.$mode.log"
    grep -F -- "test $root ... ok" "$w/client.$mode.log"
    grep -F '1 passed; 0 failed' "$w/client.$mode.log"
done
for seed in 0x123456789abcdef 0xd0cab0011357a68c; do
    "$w/go-oracle" "$seed" > "$w/go.$seed"
    for mode in debug release; do
        cargoargs=(); [[ "$mode" == debug ]] || cargoargs=(--release)
        rustrun "${cargoargs[@]}" -- "$seed" > "$w/$mode.$seed"
        cmp "$w/go.$seed" "$w/$mode.$seed"
        rustrun "${cargoargs[@]}" -- nil
    done
done
echo "Phase A semantics verified; original Go tests ran on Go, not yet native (separate phase B)."
