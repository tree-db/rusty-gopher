#!/usr/bin/env bash
# Pinned source and array-pointer alias/order comparison, not a speed gate.
set -euo pipefail
cd "$(dirname "$0")/../.."
repo=$PWD
scratch=$(mktemp -d)
trap 'rm -rf "$scratch"' EXIT
export GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOOS=linux GOARCH=amd64 GOFLAGS=
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_TARGET_DIR="$scratch/target"
test "$(go env GOVERSION)" = go1.26.3
go build -p 1 -buildvcs=false -o "$scratch/go2rust" .
translate() {
    "$scratch/go2rust" translate --source "$1" --package . --tests omit --postprocess none --out "$2"
}
translate "$repo/fixtures/array-pointers" "$scratch/native"
(cd fixtures/array-pointers && go run -p 1 ./cmd/observe) >"$scratch/go.log"
# These traces demonstrate that nil/bounds checks have not moved ahead
# of the Go index, bound or RHS evaluation.
grep -Fqx 'trap 0 true 2' "$scratch/go.log"
grep -Fqx 'trap 1 true 34' "$scratch/go.log"
grep -Fqx 'trap 2 true 56' "$scratch/go.log"
grep -Fqx 'trap 3 true 2' "$scratch/go.log"
grep -Fqx 'trap 4 true 34' "$scratch/go.log"
grep -Fqx 'trap 5 true 56' "$scratch/go.log"
mkdir -p "$scratch/native/src/bin" "$scratch/tools"
mod=$(sed -nE 's/^.*pub mod (p_[0-9a-f]+);$/\1/p' "$scratch/native/src/lib.rs")
test -n "$mod"
sed "s/MODULE_SLOT/$mod/" fixtures/array-pointers/observe.rs.in >"$scratch/native/src/bin/observe.rs"
for tool in cargo rustc cc as ld; do ln -s "$(command -v "$tool")" "$scratch/tools/$tool"; done
! PATH="$scratch/tools" command -v go
run_rust() {
    PATH="$scratch/tools" RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet \
        --manifest-path "$scratch/native/Cargo.toml" "$@" --bin observe
}
run_rust >"$scratch/debug.log"
run_rust --release >"$scratch/release.log"
cmp "$scratch/go.log" "$scratch/debug.log"
cmp "$scratch/go.log" "$scratch/release.log"
# Detaching the address from its array must produce a visible alias failure.
sed -i 's/ArrayPtr(self.shared_view())/ArrayPtr(Slice::literal(self.shared_view().to_vec()))/' "$scratch/native/src/go_slice.rs"
run_rust >"$scratch/detached.log"
detached_cmp=0
cmp -s "$scratch/go.log" "$scratch/detached.log" || detached_cmp=$?
if [ "$detached_cmp" -ne 1 ]; then
    echo "detached array mutation must change parity (cmp exit $detached_cmp)" >&2
    exit 1
fi
reject() {
    local name=$1 expected=$2
    mkdir -p "$scratch/$name"
    printf 'module example.invalid/%s\n\ngo 1.26.3\n' "$name" >"$scratch/$name/go.mod"
    cat >"$scratch/$name/p.go"
    (cd "$scratch/$name" && go test -p 1 >/dev/null)
    if translate "$scratch/$name" "$scratch/$name-rust" >"$scratch/$name.log" 2>&1; then
        echo "unexpected admission $name" >&2
        exit 1
    fi
    grep -Fq "$expected" "$scratch/$name.log"
    test ! -e "$scratch/$name-rust"
}
reject array_local 'array pointer address needs a direct fixed array field' <<'GO'
package p
func F() *[4]uint32 { var a [4]uint32; return &a }
GO
reject array_pointer_field 'pointer fields are not lowered' <<'GO'
package p
type Cell struct{ P *[4]uint32 }
GO
reject array_pointer_loop 'per-iteration storage' <<'GO'
package p
type Cell struct{ V [4]uint32 }
func F(n int) *[4]uint32 {
    var p *[4]uint32
    for c := (Cell{}); n > 0; n-- { p = &c.V }
    return p
}
GO
reject array_dynamic_parallel 'parallel array pointer stores require constant indices' <<'GO'
package p
func F(p *[4]uint32,i int) { p[i],p[0] = 1,2 }
GO
reject array_unordered_load 'separate a map, pointer or slice read' <<'GO'
package p
func mutate(p *[4]uint32) uint32 {p[0]=8;return 1}
func F(p *[4]uint32) uint32 {return p[0]+mutate(p)}
GO
reject array_enclosing_trap 'array pointer sibling expressions mix calls' <<'GO'
package p
func note(p []uint32,trace []int) uint32 {trace[0]=8;return p[0]}
func F(p *[4]uint32,d uint32,trace []int) uint32 {return 1/d+note(p[:],trace)}
GO
prepare_witness() {
    mkdir -p "$scratch/$1"
    cat >"$scratch/$1/p_test.go"
}
prepare_witness array_graph_capacity <<'GO'
package p
import "testing"
var retain []byte
func TestCapacity(t *testing.T) {
    retain=F("123456789")
    if len(retain)!=9 || cap(retain)!=16 {t.Fatalf("%d/%d", len(retain),cap(retain))}
}
GO
reject array_graph_capacity 'unmodeled slice capacity in a graph using an addressable array pointer' <<'GO'
package p
type Cell struct{ V [4]uint32 }
func F(s string) []byte { var c Cell; p := &c.V; p[0]=9; return []byte(s) }
GO
cp -R "$scratch/array_graph_capacity" "$scratch/receiver_graph_capacity"
reject receiver_graph_capacity 'unmodeled slice capacity in a graph using an addressable copy' <<'GO'
package p
type Cell struct{ V [4]uint32 }
func (c *Cell) poke(){c.V[0]=9}
func (c Cell) isolated(){c.poke()}
func F(s string) []byte {var c Cell; c.isolated();return []byte(s)}
GO
establish_order() {
  local mode=$1 ret=$2 expr=$3
  mkdir -p "$scratch/$mode"
  cat >"$scratch/$mode/p_test.go" <<'GO'
package p
import "testing"
func TestBeforeDivision(t *testing.T) {
    trace:=[]int{0}
    defer func(){r:=recover();if r==nil || trace[0]!=8 {t.Fatalf("panic=%v order=%d",r,trace[0])}}()
    F(0,trace)
}
GO
  reject "$mode" 'array pointer sibling expressions mix calls' <<GO
package p
type Cell struct{ V [4]uint32 }
func note(trace []int)*[4]uint32 {trace[0]=8;return nil}
func (c *Cell) poke() { c.V[0]=1 }
func (c Cell) tagged(trace []int) int { c.poke(); trace[0]=8; return 1 }
func F(d int,trace []int)(int,$ret) {
    var c Cell
    _ = c
    return 1/d,$expr
}
GO
}
establish_order array_size_order int 'len(note(trace))'
establish_order array_cap_order int 'cap(note(trace))'
establish_order array_nil_order bool 'note(trace)==nil'
establish_order array_value_order '*[4]uint32' 'note(trace)'
establish_order receiver_value_order int 'c.tagged(trace)'
echo "PASS: $(wc -l < "$scratch/go.log") observations in each Go-free Rust profile, one detected detached-array mutation and 13 valid-Go refusals"
