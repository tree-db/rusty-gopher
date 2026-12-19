#!/usr/bin/env bash
set -euo pipefail
root=$(cd "$(dirname "$0")/../..";pwd -P)
before=$(realpath "$1"); after=$(realpath "$2"); mkdir "$3"; out=$(realpath "$3")
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
mkdir "$w/tools" "$w/home" "$w/go" "$w/tests"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
printf 'module example.invalid/readablestrings\ngo 1.26.3\n' >"$w/go/go.mod"
printf 'module example.invalid/readabletests\ngo 1.26.3\n' >"$w/tests/go.mod"
python3 -I -B - "$root/oracle/readable-string-literals/main.go.in" "$w/go/main.go" <<'PYTHON'
import pathlib,sys
a,b=map(pathlib.Path,sys.argv[1:])
source=a.read_text()
assert source.count("@ALLBYTES@")==1
b.write_text(source.replace("@ALLBYTES@", "".join("\\x%02x"%j for j in range(256))))
PYTHON
cp "$root/oracle/readable-string-literals/diag.go.in" "$w/tests/diag.go"
cp "$root/oracle/readable-string-literals/diag_test.go.in" "$w/tests/diag_test.go"
(cd "$w/go";go run -buildvcs=false .) >"$out/command-go.txt"
for case in TestPass TestErrorText TestFatalText TestRawError TestRawFatal TestNonliteral; do
 rc=0; (cd "$w/tests";go test -v -count=1 -run "^$case$") >"$out/$case-go.txt" 2>&1||rc=$?
 if [[ $case == TestPass ]]; then [[ $rc == 0 ]]; else [[ $rc != 0 ]]; fi
done
for flow in go tests; do
 tests_mode=omit; [[ $flow != tests ]] || tests_mode=include
 for stage in before after readable; do
  c=$after; args=()
  [[ $stage != before ]] || c=$before
  [[ $stage != readable ]] || args=(--rust-layout readable)
  "$c" translate --source "$w/$flow" --package . --tests "$tests_mode" --postprocess none "${args[@]}" --out "$out/$flow-$stage"
 done
 diff -rq "$out/$flow-before" "$out/$flow-after"
done
"$before" translate --source "$w/tests" --package . --tests include --postprocess none --rust-layout readable --out "$out/tests-readable-before"
cmd="$out/go-readable/src/ported/main.rs"; tests="$out/tests-readable/src/ported/diag_test.rs"
grep -F 'crate::go_string::Str::new(b"normal text")' "$cmd"
grep -F 'panic!("{}", "normal {raw braces}: {:invalid}' "$tests"
grep -F 'b"invalid \xff\x00\xc0\x80 raw {data}"' "$tests"
grep -F 'panic!("{}", crate::go_string::Str::new(b"fatal \xff\x00\xc0\x80 raw {data}"))' "$tests"
grep -F '\u{202e}' "$tests"
grep -F '.bytes().to_vec()' "$tests"
! grep -F 'Str::new(&[' "$cmd"
rm -rf "$w/go" "$w/tests"
for tool in rustc rustdoc cargo cc gcc ld as ar;do ln -s "$(command -v "$tool")" "$w/tools/$tool";done
! PATH="$w/tools" command -v go
native() {
 env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target-${rust_case:?}" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings RUSTDOCFLAGS=-Awarnings "$w/tools/cargo" "$@"
}
for mode in debug release; do
 flags=();[[ $mode == debug ]]||flags+=(--release)
 rust_case=cmd native run --quiet --offline --locked --manifest-path "$out/go-readable/Cargo.toml" "${flags[@]}" >"$out/command-rust-$mode.txt"
 cmp "$out/command-go.txt" "$out/command-rust-$mode.txt"
 for pair in TestPass:test_pass TestErrorText:test_error_text TestFatalText:test_fatal_text TestRawError:test_raw_error TestRawFatal:test_raw_fatal TestNonliteral:test_nonliteral; do
  case=${pair%:*}; test=${pair#*:}
  rc=0
  rust_case=tests native test --quiet --offline --locked --manifest-path "$out/tests-readable/Cargo.toml" "${flags[@]}" "$test" -- --nocapture >"$out/$case-rust-$mode.txt" 2>&1||rc=$?
  if [[ $case == TestPass ]]; then [[ $rc == 0 ]]; else [[ $rc != 0 ]]; fi
  if [[ $case == TestRawFatal ]]; then
   rc=0
   rust_case=tests-before native test --quiet --offline --locked --manifest-path "$out/tests-readable-before/Cargo.toml" "${flags[@]}" "$test" -- --nocapture >"$out/$case-rust-before-$mode.txt" 2>&1||rc=$?
   [[ $rc != 0 ]]
  fi
 done
done
python3 -I -B - "$out" <<'PYTHON'
from pathlib import Path
import sys
out=Path(sys.argv[1])
want={
    "TestPass": ["passed sentinel"],
    "TestErrorText": ['normal {raw braces}: "quoted" \\ path 🐈 \u202e', "line\x00end", "AFTER-ERROR"],
    "TestFatalText": ['normal {raw braces}: {:invalid} "quote" \\ 🐈', "last"],
    "TestRawError": [b"invalid \xff\x00\xc0\x80 raw {data}", "AFTER-RAW-ERROR"],
    "TestRawFatal": [b"fatal \xff\x00\xc0\x80 raw {data}"],
    "TestNonliteral": ["dynamic text", "AFTER-DYNAMIC"],
}
for name,expected in want.items():
    for engine in ("go","rust-debug","rust-release"):
        data=(out/f"{name}-{engine}.txt").read_bytes()
        offsets=[]
        for sample in expected:
            sample=sample.encode() if isinstance(sample,str) else sample
            if name=="TestRawFatal" and engine!="go":
                previous=(out/f"{name}-rust-before-{engine.removeprefix('rust-')}.txt").read_bytes()
                assert sample not in data and sample not in previous
                display=sample.decode("utf-8","replace").encode()
                assert previous.count(display)==1 and data.count(display)==1,(engine,previous,data)
                assert b"AFTER-RAW-FATAL" not in previous
                sample=display
            assert data.count(sample)==1,(engine,name,sample,data)
            offsets.append(data.index(sample))
        assert offsets==sorted(offsets),(name,engine,data)
        assert not any(x in data for x in [b"AFTER-FATAL",b"AFTER-RAW-FATAL",b"unexpected evaluation"])
command=(out/"command-go.txt").read_bytes()
assert bytes(range(256))+b"\n" in command and b"unexpected evaluation" not in command
PYTHON
