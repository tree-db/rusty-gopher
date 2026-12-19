#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd);w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/in"
printf 'module test.example/handles\ngo 1.26.0\n' >"$w/in/go.mod"
printf 'package handles\n' >"$w/in/main.go"
cat >"$w/in/main_test.go" <<'GO'
package handles
import("fmt";"errors";"testing")
func ordinarySwitch(x int) int {if x>0 {switch x {case 1:return 2;default:return 3}; ; } else {return 4}}
func TestFormat(t *testing.T) {
 helper:=func(other *testing.T, x int) int {other.Helper(); if x!=4{other.Fatalf("got %d",x)};return x+1}
 another:=func(other *testing.T){other.Helper();if helper(other,4)!=5{other.Fatalf("forwarded helper result")}}
 another(t)
 choose:=func(x int) int {{switch x {case 1:return 2;default:return 3}; ; }}
 if choose(1)!=2||choose(4)!=3||ordinarySwitch(1)!=2||ordinarySwitch(4)!=3||ordinarySwitch(0)!=4 {t.Fatalf("wrong exhaustive switch")}

 var nilError error
 e:=fmt.Errorf("bad %d %v %v", -2, errors.New("é"),nilError)
 if e.Error()!="bad -2 é <nil>" || e==fmt.Errorf("bad %d %v %v", -2, errors.New("é"),nilError){t.Fatal("message or identity")}
}
GO
(cd "$w/in";go test -buildvcs=false -count=1 ./...)
"$w/rusty" translate --source "$w/in" --out "$w/rust"
cargo test --offline --locked --manifest-path "$w/rust/Cargo.toml"
cargo test --offline --locked --release --manifest-path "$w/rust/Cargo.toml"
sed -i 's/helper(other,4)/helper(other,9)/' "$w/in/main_test.go"
if (cd "$w/in";go test -buildvcs=false -count=1 ./...) >"$w/go-fail" 2>&1;then exit 1;fi
"$w/rusty" translate --source "$w/in" --out "$w/rust-fail"
if cargo test --offline --locked --manifest-path "$w/rust-fail/Cargo.toml" >"$w/rs-fail" 2>&1;then exit 1;fi
grep -Fq 'got 9' "$w/go-fail";grep -Fq 'got 9' "$w/rs-fail"
reject(){
 printf '%s\n' "$1" >"$w/in/main_test.go";(cd "$w/in";go test -buildvcs=false -count=1 ./...)
 if "$w/rusty" translate --source "$w/in" --out "$w/bad" 2>"$w/diag";then exit 1;fi
 grep -Fq "$2" "$w/diag";test ! -e "$w/bad"
}
reject 'package handles;import "testing";func TestNil(t *testing.T){f:=func(other *testing.T){};f(nil)}' 'requires the current testing.T handle'
reject 'package handles;import "testing";func TestParallel(t *testing.T){t.Parallel()}' 'unsupported operation on forwarded testing.T'
reject 'package handles;import("fmt";"errors");func Wrap()error{return fmt.Errorf("wrap: %w",errors.New("e"))}' 'unsupported format verb'
echo 'PASS: byte-exact formatted error identity, typed forwarding of current T only, Fatalf failure and unsupported testing/wrapping rejected'
