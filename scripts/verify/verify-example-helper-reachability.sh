#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 ]]
root=$(cd "$(dirname "$0")/../..";pwd -P)
c=$(realpath "$1");o=$2;mkdir "$o";o=$(realpath "$o")
w=$(mktemp -d);trap 'rm -rf -- "$w"' EXIT
oracle="$root/oracle/example-helper-reachability"
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version|awk '{print $2}') == 1.93.1 ]]
mkdir "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for p in cargo rustc rustdoc;do ln -s "$sys/$p" "$w/tools/$p";done
for p in cc gcc ld as ar;do ln -s "$(command -v "$p")" "$w/tools/$p";done
! PATH="$w/tools" command -v go
native() { env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_TARGET_DIR="$w/target" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
for case in positive retain-live init-import init-local invalid-source unchanged-unit-policy;do
  src="$w/$case";mkdir "$src"
  printf '%s\n' 'module example.invalid/example-reachability' 'go 1.26.3' >"$src/go.mod"
  cp "$oracle/subject.go.in" "$src/subject.go"
  cp "$oracle/subject_test.go.in" "$src/subject_test.go"
  mode=(--tests examples --example-root ExampleLen)
  case "$case" in
    retain-live) sed -i '/fmt.Println(activeStart())/a\	deadA()' "$src/subject_test.go";;
    init-import) mkdir "$src/dependency"; cp "$oracle/dependency.go.in" "$src/dependency/dep.go"; cp "$oracle/import.go.in" "$src/import_test.go";;
    init-local) cp "$oracle/init.go.in" "$src/init_test.go";;
    invalid-source) sed -i '/func TestIgnored(t \*testing.T) {/a\	deliberatelyUndefinedInOmittedUnit()' "$src/subject_test.go";;
    unchanged-unit-policy) mode=(--tests unit-examples --omit-unit-root TestIgnored);;
  esac
  go_rc=0
  (cd "$src";go test -v -count=1 -run '^ExampleLen$' .) >"$o/$case-go.txt" 2>&1||go_rc=$?
  if [[ $case == invalid-source ]];then
    [[ $go_rc != 0 ]]
    grep -F 'undefined: deliberatelyUndefinedInOmittedUnit' "$o/$case-go.txt"
  else
    [[ $go_rc == 0 ]]
    grep -F -- '--- PASS: ExampleLen' "$o/$case-go.txt"
  fi
  rust_rc=0
  "$c" translate --source "$src" --package . "${mode[@]}" --postprocess none --out "$o/$case-generated" >"$o/$case-translation.txt" 2>&1||rust_rc=$?
  if [[ $case == positive ]];then
    [[ $rust_rc == 0 ]]
    "$c" translate --source "$src" --package . "${mode[@]}" --postprocess none --out "$w/repeat"
    diff -rq "$o/positive-generated" "$w/repeat"
    python3 -I -B - "$o/positive-generated" <<'PY'
import json, sys
from pathlib import Path
src = Path(sys.argv[1])
record = json.loads((src/'go2rust-test-selection.json').read_text())
assert sorted(f['name'] for f in record['omitted_example_helpers']) == ['deadA','deadB','unreachableA','unreachableB']
assert all(f['go'] == 'subject_test.go' and not f['selected'] for f in record['omitted_example_helpers'])
assert next(f for f in record['omitted_example_helpers'] if f['name'] == 'deadA')['line'] == 30
assert [f['name'] for f in record['roots'] if f['selected']] == ['ExampleLen']
text = '\n'.join(p.read_text() for p in (src/'src'/'ported').rglob('*.rs'))
assert all('g_'+n in text for n in ('activeStart','activeMiddle','ExportedTestUtility','onlyThroughExport','idleTestMethod','IdleTestGlobal'))
assert not any('g_'+n in text for n in ('deadA','deadB','unreachableA','unreachableB'))
PY
    rm -rf "$src" "$w/repeat"
    for profile in debug release;do
      flags=();[[ $profile == debug ]]||flags+=(--release)
      native test --quiet --offline --locked --manifest-path "$o/positive-generated/Cargo.toml" "${flags[@]}" >"$o/positive-rust-$profile.txt"
      grep -Eq '1 passed; 0 failed' "$o/positive-rust-$profile.txt"
    done
  else
    [[ $rust_rc == 2 && ! -e "$o/$case-generated" && ! -L "$o/$case-generated" ]]
    case "$case" in
      retain-live|unchanged-unit-policy) needle='non-scalar or named type: func\(int, int\) int|function literal|unlowered.*closure';;
      init-import)
        grep -Fx 'import initializer ran' "$o/$case-go.txt"
        needle='package init|may initialize|preserve.*initializ|side-effect import|blank import|unsupported import';;
      init-local)
        grep -Fx 'test initializer ran' "$o/$case-go.txt"
        needle='package init|test init|initializer';;
      invalid-source) needle='undefined: deliberatelyUndefinedInOmittedUnit';;
    esac
    grep -E "$needle" "$o/$case-translation.txt"
    rm -rf "$src"
  fi
done
goroot=$(go env GOROOT)
(cd "$goroot/src/container/ring";sha256sum -c "$root/oracle/recursive-any-callback/ring-source.sha256") >"$o/ring-source-pin.txt"
go test -v -count=1 -run '^ExampleRing_Len$' container/ring >"$o/ring-go.txt"
"$c" translate --stock-stdlib --source "$goroot/src" --package ./container/ring --tests examples \
  --example-root ExampleRing_Len --postprocess none --out "$o/ring-generated" >"$o/ring-translation.txt" 2>&1
"$c" translate --stock-stdlib --source "$goroot/src" --package ./container/ring --tests examples \
  --example-root ExampleRing_Len --postprocess none --out "$w/ring-repeat"
diff -rq "$o/ring-generated" "$w/ring-repeat"
for profile in debug release;do
 flags=();[[ $profile == debug ]]||flags+=(--release)
 native test --quiet --offline --locked --manifest-path "$o/ring-generated/Cargo.toml" "${flags[@]}" >"$o/ring-rust-$profile.txt"
 grep -Eq '1 passed; 0 failed' "$o/ring-rust-$profile.txt"
done
