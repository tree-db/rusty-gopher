#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local
export GOFLAGS=
test "$(go env GOVERSION)" = go1.26.3
stock=$(go env GOROOT)/src/cmd/internal/edit
check() { (cd "$1"; printf '%s\n' \
 'f85e8319eabf9d4df01a8fa34e95c3dcac55ec2dd9c3bc8cc4f752f656eea84b  edit.go' \
 '8b3681ec165e0c3bcbcc626117639a76615c9b859e2c6cfe8c67b3c87c1a78db  edit_test.go' | sha256sum -c); }
check "$stock"; check "$d/upstream/go-edit"
goflag=-gcflags=all=-d=variablemakethreshold=0
profile=go1.26.3-linux-amd64-v1-heap
go test -buildvcs=false "$goflag" -count=1 -run '^TestEdit$' cmd/internal/edit
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir -p "$w/go/cmd/internal/edit" "$w/go/cmd/oracle" "$w/go/cmd/trap"
printf 'module gopher.example/edit-replay\ngo 1.26.0\n' >"$w/go/go.mod"
install -m0644 "$d/upstream/go-edit/"*.go "$w/go/cmd/internal/edit/"
for out in crate repeat; do
 "$w/rusty" translate --source "$w/go" --package ./cmd/internal/edit --tests unit --test-file edit_test.go --append-profile "$profile" --out "$w/$out"
done
diff -ru "$w/crate" "$w/repeat"
if [[ -d "$d/generated/edit" ]]; then diff -ru "$d/generated/edit" "$w/crate"; fi
install -m0644 "$d/oracle/edit/go.go" "$w/go/cmd/oracle/main.go"
install -m0644 "$d/oracle/edit/trap.go" "$w/go/cmd/trap/main.go"
for mode in oracle trap; do
 (cd "$w/go"; go build -buildvcs=false "$goflag" -o "$w/go-$mode" "./cmd/$mode")
 "$w/rusty" translate --source "$w/go" --package "./cmd/$mode" --tests omit --append-profile "$profile" --out "$w/$mode"
done
"$w/go-oracle" >"$w/go.out"
test "$(wc -l <"$w/go.out")" -eq 12699
if "$w/go-trap" >"$w/trap-go.out" 2>"$w/trap-go.err"; then exit 1; fi
printf 'left\nright\nfirst\nsecond\n' | cmp - "$w/trap-go.out"
grep -q 'index out of range' "$w/trap-go.err"
for mode in debug release; do
 flags=(); if [[ $mode == release ]]; then flags=(--release); fi
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/crate/Cargo.toml" -- --list >"$w/list"
 test "$(grep -c '::g_TestEdit: test' "$w/list")" -eq 1
 cargo test --offline --locked "${flags[@]}" --manifest-path "$w/crate/Cargo.toml"
 for bin in oracle trap; do cargo build --offline --locked "${flags[@]}" --manifest-path "$w/$bin/Cargo.toml"; done
 env -i PATH=/usr/bin:/bin "$w/oracle/target/$mode/go2rust-output" >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
 if env -i PATH=/usr/bin:/bin "$w/trap/target/$mode/go2rust-output" >"$w/trap-rust.out" 2>"$w/trap-rust.err"; then exit 1; fi
 cmp "$w/trap-go.out" "$w/trap-rust.out"
 grep -q 'slice index out of range' "$w/trap-rust.err"
done

# A correct final permutation is not enough: compare all callback events too.
sed -i 's/let mut block = 20i64;/let mut block = 21i64;/' "$w/oracle/src/go_std.rs"
grep -q 'block = 21i64' "$w/oracle/src/go_std.rs"
cargo build --offline --locked --manifest-path "$w/oracle/Cargo.toml"
"$w/oracle/target/debug/go2rust-output" >"$w/mutant.out"
grep -vE '^(less|swap) ' "$w/go.out" >"$w/final-go.out"
grep -vE '^(less|swap) ' "$w/mutant.out" >"$w/final-mutant.out"
cmp "$w/final-go.out" "$w/final-mutant.out"
if cmp -s "$w/go.out" "$w/mutant.out"; then echo 'sort callback mutation passed unexpectedly'; exit 1; fi

# Go-valid paths that are outside the concrete, single-base subset.
mkdir -p "$w/no"
printf 'module gopher.example/reject\ngo 1.26.0\n' >"$w/no/go.mod"
for tc in interface rebind; do
 case $tc in
 interface)
  sed '0,/sort.Stable(once(absent))/s//sort.Stable(\&absent)/' "$d/oracle/edit/go.go" | sed '\|gopher.example/edit-replay/cmd/internal/edit|d; /func edits()/,$d' >"$w/no/main.go"
  printf '\nfunc main(){sortTrace()}\n' >>"$w/no/main.go"
  expected='sort.Stable requires a concrete named slice'
  ;;
 rebind)
  cat >"$w/no/main.go" <<'GO'
package main
type Q []int
func main(){q:=Q{1};other:=Q{2};fn:=func()int{q=other;return 0};q[fn()],q[0]=3,4}
GO
  expected='captur'
  ;;
 esac
 (cd "$w/no"; go build -buildvcs=false -o "$w/no-go" .)
 if "$w/rusty" translate --source "$w/no" --out "$w/rejected-$tc" >"$w/rejected.out" 2>"$w/rejected.err"; then exit 1; fi
 test ! -e "$w/rejected-$tc"
 grep -qi "$expected" "$w/rejected.err" || { cat "$w/rejected.err"; exit 1; }
done
# On the pinned Go profile, calls can precede a division elsewhere in a
# slice assignment even though simple eager Rust temporaries do not.
for expr in 'q[1/z]=called()' 'q[1/z],q[1]=called(),3' 'q[0],q[1]=1/z,called()'; do
 cat >"$w/no/main.go" <<GO
package main
import "fmt"
type Q []int
func called() int { fmt.Println("called"); return 2 }
func main() { q := Q{1,2}; z := 0; $expr; fmt.Println(q[0]) }
GO
 (cd "$w/no"; go build -buildvcs=false "$goflag" -o "$w/no-go" .)
 if "$w/no-go" >"$w/order.out" 2>"$w/order.err"; then exit 1; fi
 printf 'called\n' | cmp - "$w/order.out"
 grep -q 'integer divide by zero' "$w/order.err"
 if "$w/rusty" translate --source "$w/no" --out "$w/rejected-order" >"$w/rejected.out" 2>"$w/rejected.err"; then exit 1; fi
 test ! -e "$w/rejected-order"
 grep -Fq 'slice store mixes calls with potentially trapping operands' "$w/rejected.err"
done
# A lone simple destination does not change when an argument can trap.
cat >"$w/no/main.go" <<'GO'
package main
import "fmt"
type Q []int
func called(v int) int { fmt.Println("called", v); return v+1 }
func main() { q := Q{1,2}; i := 0; q[i]=called(q[1]); q[1]=called(q[i]); fmt.Println(q[0],q[1]) }
GO
(cd "$w/no"; go build -buildvcs=false "$goflag" -o "$w/ok-go" .)
"$w/ok-go" >"$w/ok-go.out"
"$w/rusty" translate --source "$w/no" --out "$w/ok-rust"
cargo build --offline --locked --manifest-path "$w/ok-rust/Cargo.toml"
"$w/ok-rust/target/debug/go2rust-output" >"$w/ok-rust.out"
cmp "$w/ok-go.out" "$w/ok-rust.out"
echo 'PASS: unchanged TestEdit, Go-free native debug/release, 12,699 exact records, callback mutation caught, indexed trap ordering and fail-closed call/trap controls'
