#!/usr/bin/env bash
set -euo pipefail
root=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOENV=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOMAXPROCS=1 GOPROXY=off GOTELEMETRY=off
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-$w/go2rust}
if [[ $# == 0 ]]; then
  (cd "$root"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
s=$w/go; mkdir -p "$s/core" "$s/other" "$w/tools" "$w/home/tmp"
printf 'module example.org/selfdot\n\ngo 1.26.0\n' > "$s/go.mod"
cat >"$s/core/core.go" <<'GO'
package core
type Code uint8
const Limit = 3
var Initial int = 5
var SharedArray = [2]int{1,2}
func Convert(x Code) int { return int(x)+Initial }
GO
cat >"$s/core/dot_test.go" <<'GO'
package core_test
import (. `example.org/selfdot/core`; "testing")
func viaDot(x Code) int { return Convert(x) }
func TestDot(t *testing.T) {
 if viaDot(Code(3))!=8 || Limit!=3 || Initial!=5 { t.Fatal("typed dot binding") }
 { Convert:=13; if Convert!=13 { t.Fatal("local shadowing") } }
 if Convert(Code(2))!=7 { t.Fatal("dot did not resume after shadow") }
}
GO
cat >"$s/core/named_test.go" <<'GO'
package core_test
import (named "example.org/selfdot/core"; "testing")
func TestNamed(t *testing.T) {
 if viaDot(named.Code(9))!=14 || named.Convert(named.Code(0))!=5 { t.Fatal("nominal type identity") }
 { Limit:=42; if Limit!=42 { t.Fatal("sibling-file local") } }
}
GO
cat >"$s/other/other.go" <<'GO'
package other
func Foreign() int { return 17 }
GO
tr(){ "$1" translate --source "$s" --package ./core --postprocess none --out "$2"; }
go_test(){ (cd "$s"; go test -p 1 -buildvcs=false -count=1 -v ./core); }
reject(){ local status=0; tr "$1" "$w/$2" >"$w/$2.log" 2>&1 || status=$?; if [[ "$status" != 2 || -e "$w/$2" ]] || ! grep -F "$3" "$w/$2.log"; then printf "refusal %s status %s\n" "$2" "$status" >&2; cat "$w/$2.log" >&2; exit 1; fi; }
if [[ $# = 2 ]]; then reject "$2" before 'dot and side-effect imports'; fi
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
rust(){ env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
for profile in plain mixed; do
 if [[ $profile = mixed ]]; then
  cat >"$s/core/export_test.go" <<'GO'
package core
import "testing"
func VisibleDuringTests(x Code) int { return Convert(x)+1 }
func TestInside(t *testing.T) { if VisibleDuringTests(Code(1))!=7 { t.Fatal("internal test") } }
GO
  cat >"$s/core/mixed_test.go" <<'GO'
package core_test
import (. "example.org/selfdot/core"; named "example.org/selfdot/core"; "testing")
func TestOutsideAugmentation(t *testing.T) {
 if VisibleDuringTests(named.Code(3))!=9 || named.VisibleDuringTests(Code(4))!=10 { t.Fatal("wrong augmented package") }
}
GO
 fi
 go_test >"$w/$profile.go.log"
 tr "$compiler" "$w/$profile"; tr "$compiler" "$w/$profile-repeat"; diff -rq "$w/$profile" "$w/$profile-repeat"
 p="$w/$profile/Cargo.toml"
 rust build --offline --locked --manifest-path "$p"
 rust test --offline --locked --manifest-path "$p" >"$w/$profile.debug"
 rust test --offline --locked --release --manifest-path "$p" >"$w/$profile.release"
 count=2; if [[ $profile = mixed ]]; then count=4; fi
 test "$(grep -c '^--- PASS: Test' "$w/$profile.go.log")" = "$count"
 for flavor in debug release; do grep -F "test result: ok. $count passed; 0 failed" "$w/$profile.$flavor"; done
 if [[ $profile = mixed ]]; then
  f="$w/$profile/src/ported/core/export_test.rs"
  cp "$f" "$w/saved.rs"; printf '\ncompile_error!("augmented test poison");\n' >> "$f"
  rust build --offline --locked --manifest-path "$p"
  if rust test --offline --locked --manifest-path "$p" >"$w/poison.log" 2>&1; then exit 1; fi
  grep -F 'augmented test poison' "$w/poison.log"; mv "$w/saved.rs" "$f"
 fi
done
check(){ local n=$1 imports=$2 body=$3 diagnostic=$4;
 printf 'package core_test\nimport (%s; "testing")\nfunc TestControl(t *testing.T) {%s}\n' "$imports" "$body" >"$s/core/control_test.go";
 go_test >"$w/$n.go.log"; reject "$compiler" "$n" "$diagnostic";
}
check foreign '. "example.org/selfdot/other"' 'if Foreign()!=17 {t.Fatal("foreign")}' 'dot and side-effect imports'
check blank '_ "example.org/selfdot/core"' '' 'dot and side-effect imports'
check write '. "example.org/selfdot/core"' 'old:=Initial; Initial=8; Initial=old' 'global writes are not lowered'
check address '. "example.org/selfdot/core"' 'p:=&Initial; old:=*p; *p=8; *p=old' 'scalar address requires an admitted local variable or parameter'
check array '. "example.org/selfdot/core"' 'v:=SharedArray[:]; old:=v[0]; v[0]=5; v[0]=old' 'reslicing requires supported slice'
cat >"$s/core/control_test.go" <<'GO'
package core_test
import "testing"
func TestControl(t *testing.T) { _ = Convert(Code(1)) }
GO
if go_test >"$w/leak.go.log" 2>&1; then exit 1; fi
grep -F 'undefined: Convert' "$w/leak.go.log"
reject "$compiler" leak 'undefined: Convert'
echo 'PASS: typed external self-dot plain and mixed Go tests match both Go-free native Rust profiles; foreign, blank, mutation and scope leak refused atomically'
