#!/usr/bin/env bash
# Run on the pinned Go and Rust toolchains with writable warm GOCACHE.
# Usage: ./verify-saferio-default.sh BEFORE AFTER FRESH_OUTPUT
set -euo pipefail
base=$(realpath -e "$1"); after=$(realpath -e "$2")
mkdir "$3"; out=$(realpath -e "$3")
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w"/{tools,home,tmp,empty,go/internal/saferio,go/cmd/probe}
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=2 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
unset GOCOMPILEDEBUG GODEBUG
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version | awk '{print $2}') == '1.93.1' ]]
gr=$(go env GOROOT)
for p in "$gr/src/internal/saferio" "$d/upstream/go-saferio"; do
 (cd "$p"; sha256sum -c <<'INPUTS'
efadc03e4126b93f9924cd2d3f70019387bd2945a86657bc6663207d0c8cebc1  io.go
fd8ef61c3fee260343e153aec264d64c8b47bb16a835c26f811b03c503fb0e35  io_test.go
INPUTS
 )
done >"$out/inputs.log"
rust_bin=$(rustc --print sysroot)/bin
for t in rustc rustdoc cargo; do ln -s "$rust_bin/$t" "$w/tools/$t"; done
for t in cc gcc ld as ar; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
! PATH="$w/tools" command -v go
stock() {
 local comp=$1 mode=$2 output=$3; shift 3
 "$comp" translate --stock-stdlib --source "$gr/src" --package ./internal/saferio --tests "$mode" --postprocess none --out "$output" "$@"
}
for mode in omit unit-examples; do
 rc=0; stock "$base" "$mode" "$w/before-default-$mode" >"$out/baseline-$mode.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/before-default-$mode" ]]
 grep -Fq '"path":"internal/saferio/io.go","line":58,"column":9' "$out/baseline-$mode.log"
 grep -Fq 'variadic spread requires a translated direct function or method' "$out/baseline-$mode.log"
 stock "$after" "$mode" "$out/generated-$mode"
 stock "$base" "$mode" "$w/heap-before-$mode" --append-profile go1.26.3-linux-amd64-v1-heap
 stock "$after" "$mode" "$w/heap-after-$mode" --append-profile go1.26.3-linux-amd64-v1-heap
 diff -rq "$w/heap-before-$mode" "$w/heap-after-$mode"
done
stock "$after" unit-examples "$w/repeat"
diff -rq "$out/generated-unit-examples" "$w/repeat"
python3 -I -B - "$out" "$gr/src" <<'PY'
import hashlib, json, sys
from pathlib import Path
o, g = map(Path, sys.argv[1:])
for mode, roles in (("omit", {"io.go":"production"}), ("unit-examples", {"io.go":"production","io_test.go":"test"})):
    r = o / ("generated-"+mode)
    assert not (r/"go2rust-append-profile.json").exists()
    proof = json.loads((r/"go2rust-default-byte-spread.json").read_bytes())
    assert proof["go_profile"] == "go1.26.3-linux-amd64-v1-default"
    assert [(x["go"],x["line"],x["column"]) for x in proof["sites"]] == [
        ("internal/saferio/io.go",58,9),("internal/saferio/io.go",98,9)]
    meta = json.loads((r/"go2rust-manifest.json").read_bytes())
    assert {Path(f["go"]).name:f["role"] for f in meta["files"]}==roles
    for f in meta["files"]:
        assert (r/f["rust"]).is_file()
        assert hashlib.sha256((g/f["go"]).read_bytes()).hexdigest()==f["sha256"]
PY
go test -p 1 -count=1 -v internal/saferio >"$out/originals-go.log"
for count in ReadData:6 ReadDataAt:4 SliceCap:4; do
 n=${count%:*}; [[ $(grep -c "^    --- PASS: Test$n/" "$out/originals-go.log") == "${count#*:}" ]]
done
printf 'module example.org/saferio-replay\n\ngo 1.26.3\n' >"$w/go/go.mod"
cp "$gr/src/internal/saferio/"{io.go,io_test.go} "$w/go/internal/saferio/"
cp -a "$out/generated-omit" "$w/probe"
mkdir "$w/probe/src/bin"
python3 -I -B - "$d" "$w" <<'PY'
from pathlib import Path
import hashlib,sys
d,w=map(Path,sys.argv[1:])
oracle=d/"oracle/saferio"
go=(oracle/"go.go.in").read_text()
s="func data(b []byte, off uint64, salt byte) string {"
assert go.count(s)==1
go=go.replace(s,s+'''
	for _, v := range b[len(b):cap(b)] {
		if v != 0 { panic("Go tail is not zeroed") }
	}
''')
(w/"go/cmd/probe/main.go").write_text(go)
rust=(oracle/"rust.rs").read_text()
r="fn data(buf: Slice<u8>, off: u64, salt: u8) -> String {"
assert rust.count(r)==1
rust=rust.replace(r,r+'''
    let tail = buf.view(Some(buf.len() as usize), Some(buf.cap() as usize), None);
    assert!(tail.to_vec().iter().all(|x| *x == 0), "Rust tail is not zeroed");
''')
mod="p_"+hashlib.sha256(b"internal/saferio").hexdigest()[:16]
(w/"probe/src/bin/probe.rs").write_text(rust.replace("PACKAGE as p",mod+" as p"))
PY
(cd "$w/go"; go build -p 1 -buildvcs=false -o "$w/reference" ./cmd/probe)
python3 -I -B "$d/oracle/saferio/cases.py" >"$w/cases"
"$w/reference" <"$w/cases" >"$out/reference.stdout"
[[ $(wc -l <"$out/reference.stdout") == 6644 ]]
greater_than_32=$(grep -cE 'false/[1-9][0-9]{6,}/[1-9][0-9]{6,}' "$out/reference.stdout")
[[ $greater_than_32 -gt 0 ]]
printf '%s  %s\n' 10d8a001e8144d78ecb400681e872c456fdc4b90f957b5e9fe4f503fb9685838 "$out/reference.stdout" | sha256sum -c
native() {
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home/cargo" TMPDIR="$w/tmp" CARGO_TARGET_DIR="$w/target-${case_name:?}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$@"
}
for mode in debug release; do
 args=(); [[ $mode == debug ]] || args+=(--release)
 case_name=originals native "$w/tools/cargo" test --offline --locked --lib --manifest-path "$out/generated-unit-examples/Cargo.toml" "${args[@]}" >"$out/originals-$mode.log"
 for n in ReadData ReadDataAt SliceCap; do grep -Fq "::g_Test$n ... ok" "$out/originals-$mode.log"; done
 grep -Fq '3 passed; 0 failed' "$out/originals-$mode.log"
 case_name=probe native "$w/tools/cargo" build --quiet --offline --locked --bin probe --manifest-path "$w/probe/Cargo.toml" "${args[@]}"
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/target-probe/$mode/probe") <"$w/cases" >"$out/$mode.stdout"
 cmp "$out/reference.stdout" "$out/$mode.stdout"
done
# Independent observable-capacity and tail controls: each changes a test copy
# only, never the genuine emitted crate or the original Go inputs.
awk '$1 == "R" && $2 == 20971537 && $5 == "plain"' "$w/cases" >"$w/large-cases"
[[ -s "$w/large-cases" ]]
for mutant in cap dirty; do
 cp -a "$w/probe" "$w/$mutant"
 python3 -I -B - "$w/$mutant/src/go_slice.rs" "$mutant" <<'PY'
from pathlib import Path
import sys
p = Path(sys.argv[1]); s = p.read_text()
if sys.argv[2] == "cap":
 old, new = ("let cap=go_heap_cap(new_len,self.cap,width,scan);", "let cap=new_len;")
else:
 old, new = ("let mut dst=vec![T::default();cap];", "let mut dst=vec![src.borrow()[tail.off].clone();cap];")
assert s.count(old) == 1
p.write_text(s.replace(old,new))
PY
 case_name=mutant native "$w/tools/cargo" build --quiet --offline --locked --bin probe --manifest-path "$w/$mutant/Cargo.toml"
 rc=0; (cd "$w/empty"; env -i PATH="$w/empty" "$w/target-mutant/debug/probe") <"$w/large-cases" >"$out/mutant-$mutant.stdout" 2>"$out/mutant-$mutant.stderr" || rc=$?
 if [[ $mutant == cap ]]; then
  [[ $rc == 0 ]]; "$w/reference" <"$w/large-cases" >"$w/large-reference"
  ! cmp -s "$w/large-reference" "$out/mutant-$mutant.stdout"
 else
  [[ $rc != 0 ]]; grep -Fq 'Rust tail is not zeroed' "$out/mutant-$mutant.stderr"
 fi
done
mkdir "$w/reject"
printf 'module example.invalid/default-spread-reject\n\ngo 1.26.3\n' >"$w/reject/go.mod"
for bad in alias mixed made call-bound; do
 case "$bad" in
 alias) f='var b []byte; a:=b; b=append(b,p[:n]...); return append(b,a...)';;
 mixed) f='var b []byte; b=append(b,byte(1)); b=append(b,p[:n]...); return b';;
 made) f='b:=make([]byte,0,32); b=append(b,p[:n]...); return b';;
 call-bound) f='var b []byte; b=append(b,p[:index(n)]...); return b';;
 esac
 printf 'package reject\nfunc index(x int) int { return x }\nfunc F(p []byte,n int) []byte { %s }\n' "$f" >"$w/reject/input.go"
 (cd "$w/reject"; go build -p 1 -buildvcs=false .)
 rc=0
 "$after" translate --source "$w/reject" --package . --tests omit --postprocess none --out "$w/rejected-$bad" >"$out/reject-$bad.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/rejected-$bad" ]]
 detail='variadic spread requires a translated direct function or method'
 if [[ $bad == mixed ]]; then detail='unsupported builtin append'; fi
 grep -Fq "$detail" "$out/reject-$bad.log"
done
(cd "$out"; sha256sum {reference,debug,release}.stdout > PAIRED.sha256)
echo 'PASS: stock default saferio production and all 3 original unit roots (14 subtests); 6,644 cap/content/zero-tail observations per native Rust profile; 2 caught mutants'
