#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.."; pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
unset GOEXPERIMENT GODEBUG
[[ $(go env GOVERSION GOOS GOARCH | paste -sd/) == go1.26.3/linux/amd64 ]]
[[ $(rustc --version | cut -d' ' -f2) == 1.93.1 ]]
o="$d/oracle/go-rendezvous"
cp -a "$d/upstream/dgryski-rendezvous-9f7001d" "$w/original"
[[ -z $(find "$w/original" ! -type f ! -type d -print -quit) ]]
(cd "$w/original"; sha256sum -c SHA256SUMS; while read -r hash f; do [[ $(git hash-object "$f") == "$hash" ]]; done < GIT-BLOBS)
c=${1:-"$w/go2rust"}
if [[ -z ${1:-} ]]; then (cd "$d"; go build -p 1 -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
goflag='-gcflags=all=-d=variablemakethreshold=0'
profile=go1.26.3-linux-amd64-v1-heap
(cd "$w/original"; go test -p 1 -count=1 -buildvcs=false "$goflag" -v .) > "$w/original-test"
grep -F -- '--- PASS: TestEmpty ' "$w/original-test"
for out in native repeat; do
 "$c" translate --source "$w/original" --package . --tests unit --test-file rdv_test.go --append-profile "$profile" --postprocess none --out "$w/$out"
done
diff -rq "$w/native" "$w/repeat"
diff -rq "$d/generated/go-rendezvous" "$w/native"
python3 -I - "$w/native" "$w/original" <<'PY'
from pathlib import Path
import hashlib,json,sys
r,g=map(Path,sys.argv[1:])
m=json.loads((r/'go2rust-manifest.json').read_text())
assert len(m['files'])==2 and {p['go'] for p in m['files']}=={'rdv.go','rdv_test.go'}
for p in m['files']:
    assert p['sha256']==hashlib.sha256((g/p['go']).read_bytes()).hexdigest()
    assert (r/p['rust']).is_file() and p['rust']=='src/ported/'+Path(p['go']).with_suffix('.rs').name
assert not list(r.rglob('*.go'))
PY
cp -a "$o/field" "$w/field"
"$c" translate --source "$w/field" --package ./late --tests omit --append-profile "$profile" --postprocess none --out "$w/late"
mkdir -p "$w/original/cmd/probe"
cp "$o/routing.go.in" "$w/original/cmd/probe/main.go"
for p in heap noinline; do
 flag=$goflag
 [[ $p == heap ]] || flag="$goflag -l"
 (cd "$w/original"; go run -buildvcs=false "$flag" ./cmd/probe) > "$w/route-$p"
 for proc in store append; do (cd "$w/field"; go run -buildvcs=false "$flag" "./cmd/$proc") > "$w/$proc-$p"; done
done
for proc in route store append; do cmp "$w/$proc-heap" "$w/$proc-noinline"; done
[[ $(wc -l < "$w/route-heap") == 4136 && $(wc -l < "$w/store-heap") == 5 && $(wc -l < "$w/append-heap") == 6 ]]
grep -Fqx '0:ok:1:[1 2 6]:[3 4 9]:[4 9]:2' "$w/append-heap"
grep -Fqx '1:ok:1:[1 2 6]:[3 4 5]:[7 9]:2' "$w/append-heap"
grep -Fqx '2:trap:2:[1 2 6]:[3 4 5]:[1]:3' "$w/append-heap"
grep -Fqx '3:rhs:3:[1 2 6]:[3 4 5]:[1]:3' "$w/append-heap"

mkdir -p "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc ar as ld; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
install(){
 local tree=$1 proc=$2 file=$3 sym
 sym=$(sed -n 's/.*pub mod \(p_[0-9a-f]*\);$/\1/p' "$w/$tree/src/lib.rs")
 [[ "$sym" =~ ^p_[0-9a-f]{16}$ ]]
 mkdir -p "$w/$tree/src/bin"
 sed "s/__PACKAGE__/$sym/g" "$file" > "$w/$tree/src/bin/$proc.rs"
}
install native route "$o/routing.rs.in"
install late store "$o/store.rs.in"
install late append "$o/append.rs.in"
rm -rf "$w/original" "$w/field"
native(){
 local tree=$1; shift
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home" TMPDIR="$w" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" "$@" --manifest-path "$w/$tree/Cargo.toml"
}
for prof in debug release; do
 opts=(); [[ $prof == debug ]] || opts=(--release)
 native native test --quiet --offline --locked --lib "${opts[@]}" > "$w/native-$prof"
 grep -Fq '1 passed; 0 failed' "$w/native-$prof"
 native native run --quiet --offline --locked --bin route "${opts[@]}" > "$w/route-$prof"
 for proc in store append; do native late run --quiet --offline --locked --bin "$proc" "${opts[@]}" > "$w/$proc-$prof"; done
 for proc in route store append; do cmp "$w/$proc-heap" "$w/$proc-$prof"; done
done
# A deliberately early header capture must compile but fail the alias tape.
cp -a "$w/late" "$w/early"
rm -rf -- "$w/early/target"
python3 -I - "$w/early/src/ported/late/store.rs" <<'PYMUT'
from pathlib import Path
import re,sys
p=Path(sys.argv[1]);s=p.read_text()
pat=r'(let _g_store_elem = [^;]+; )(let _g_store_hdr = [^;]+; )'
s,n=re.subn(pat,r'\2\1',s,count=1)
assert n==1
p.write_text(s)
PYMUT
native early run --quiet --offline --locked --bin append > "$w/mutant"
rc=0
cmp -s "$w/append-heap" "$w/mutant" || rc=$?
[[ $rc == 1 ]]
grep -Fqx '0:ok:1:[1 9 6]:[3 4 5]:[1 9]:3' "$w/mutant"

mkdir "$w/control"
printf 'module replay.invalid/negative\ngo 1.26.3\n' > "$w/control/go.mod"
cat > "$w/control/p.go" <<'GO'
package negative
type State struct{ Values []uint64 }
func rhs(mark []int)uint64 {mark[0]=1;return 7}
GO
deny(){
 local name=$1 rc=0
 (cd "$w/control"; go test -p 1 -buildvcs=false .)
 "$c" translate --source "$w/control" --package . --tests omit --append-profile "$profile" --postprocess none --out "$w/reject-$name" > "$w/$name.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/reject-$name" && ! -L "$w/reject-$name" ]]
 grep -Fq "separate a map, pointer or slice read from sibling calls into separate statements" "$w/$name.log"
}
cat > "$w/control/control.go" <<'GO'
package negative
func get(s *State,mark []int)*State{mark[0]=2;return s}
func Store(s *State,mark []int){get(s,mark).Values[0] = rhs(mark)}
GO
deny effectful-base
cat > "$w/control/control.go" <<'GO'
package negative
func Store(s *State,mark []int){s.Values[0],s.Values[1] = rhs(mark),rhs(mark)}
GO
deny parallel
cat > "$w/control/control.go" <<'GO'
package negative
func mutate(i *int,mark []int)uint64{*i=2;return rhs(mark)}
func Store(s *State,i int,mark []int){s.Values[i] = mutate(&i,mark)}
GO
deny address-backed-index
cat > "$w/control/control.go" <<'GO'
package negative
func Store(s,t *State,mark []int){s.Values=append(t.Values,rhs(mark))}
GO
deny different-base
# Go-folded constant subtrees emit no field stores; keep byte-for-byte
# compatibility with the unmodified #122 compiler for this exact program.
mkdir "$w/folded"
cp "$o/folded.go.in" "$w/folded/main.go"
printf 'module replay.invalid/folded-field\n\ngo 1.26.3\n' > "$w/folded/go.mod"
(cd "$w/folded"; go test -p 1 -buildvcs=false .)
"$c" translate --source "$w/folded" --package . --tests omit --postprocess none --out "$w/folded-rust"
(cd "$w/folded-rust"; find . -type f -print0 | sort -z | xargs -0 sha256sum) > "$w/folded-sha"
cmp "$o/folded-parent.sha256" "$w/folded-sha"

# A syntactically dead runtime branch can still emit the new machinery
# and must therefore activate the graph-order checks.
cat > "$w/control/control.go" <<'GO'
package negative
func DeadStore(s *State, mark []int) { if false { s.Values[0] = rhs(mark) } }
func Len(v []int)int{return len(v)}
func Observe(v []int,d int)int{return 10/d+Len(v)}
GO
rc=0
(cd "$w/control"; go test -p 1 -buildvcs=false .)
"$c" translate --source "$w/control" --package . --tests omit --append-profile "$profile" --postprocess none --out "$w/dead-emits" > "$w/dead-emits.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/dead-emits" && ! -L "$w/dead-emits" ]]
grep -Fq "ordered slice field graph mixes calls with potentially trapping operands" "$w/dead-emits.log"
echo 'PASS: exact rendezvous original Rust unit, 4136 routing + 5 store + 6 append rows per Go-free profile'
