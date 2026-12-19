#!/usr/bin/env bash
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.."; pwd -P)
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 CGO_ENABLED=0 GOMAXPROCS=1
unset GOEXPERIMENT GODEBUG
[[ $(go env GOVERSION GOOS GOARCH | paste -sd/) == go1.26.3/linux/amd64 ]]
[[ $(rustc --version | cut -d' ' -f2) == 1.93.1 ]]
a="$d/upstream/go-stock-godebugs"
o="$d/oracle/stock-godebugs"
g="$(go env GOROOT)"
(cd "$a"; sha256sum -c SHA256SUMS)
cmp "$a/LICENSE" "$g/LICENSE"
cmp "$a/PATENTS" "$g/PATENTS"
for f in table.go godebugs_test.go; do
 cmp "$a/internal/godebugs/$f" "$g/src/internal/godebugs/$f"
done
go test -p 1 -count=1 -v internal/godebugs > "$w/original-go.log"
grep -Fq -- '--- PASS: TestRemoved ' "$w/original-go.log"
grep -E -- '--- (PASS|SKIP): TestAll ' "$w/original-go.log"

c=${1:-"$w/go2rust"}
if [[ ${1:-} == '' ]]; then (cd "$d"; go build -buildvcs=false -o "$c" .); fi
c=$(realpath -e "$c")
for out in rust repeat; do
 "$c" translate --source "$g/src" --stock-stdlib --package ./internal/godebugs --tests omit --postprocess none --out "$w/$out"
done
diff -rq "$w/rust" "$w/repeat"
diff -rq "$d/generated/stock-godebugs" "$w/rust"
rc=0
"$c" translate --source "$g/src" --stock-stdlib --package ./internal/godebugs --tests unit-examples --postprocess none --out "$w/original-native" > "$w/native-frontier.log" 2>&1 || rc=$?
[[ $rc == 2 && ! -e "$w/original-native" && ! -L "$w/original-native" ]]
grep -Fq 'unsupported import internal/testenv' "$w/native-frontier.log"

python3 -I - "$w/rust" "$a" <<'PY'
from pathlib import Path
import hashlib,json,sys
r,a=map(Path,sys.argv[1:])
m=json.loads((r/'go2rust-manifest.json').read_text())
f=m['files'][0]
assert len(m['files'])==1 and f['role']=='production' and f['go']=='internal/godebugs/table.go'
assert f['rust']=='src/ported/internal/godebugs/table.rs' and (r/f['rust']).is_file()
assert f['sha256']==hashlib.sha256((a/f['go']).read_bytes()).hexdigest()
assert m['not_selected']==['internal/godebugs/godebugs_test.go']
assert not list(r.rglob('*.go'))
PY

mkdir -p "$w/source/godebugs" "$w/rust/src/bin" "$w/tools" "$w/home"
cp "$a/internal/godebugs/table.go" "$w/source/godebugs/"
cp "$o/probe.go.in" "$w/source/main.go"
printf 'module replay.invalid/control\ngo 1.26.3\n' > "$w/source/go.mod"
(cd "$w/source"; go run -buildvcs=false .) > "$w/expected"
n=$(grep -Ec '^alias:' "$w/expected")
[[ $n -ge 1 && "$(grep -Ec '^restored:' "$w/expected")" == "$n" ]]
[[ "$(wc -l < "$w/expected")" == "$((2060 + 6*n))" ]]
rm -rf "$w/source"
m=$(sed -n 's/.*pub mod \(p_[0-9a-f]*\);$/\1/p' "$w/rust/src/lib.rs")
[[ "$m" =~ ^p_[a-f0-9]{16}$ ]]
sed "s/__PACKAGE__/$m/g" "$o/probe.rs.in" > "$w/rust/src/bin/probe.rs"
sys=$(rustc --print sysroot)/bin
for t in cc gcc ar as ld; do ln -s "$(command -v "$t")" "$w/tools/$t"; done
for t in cargo rustc rustdoc; do ln -s "$sys/$t" "$w/tools/$t"; done
if PATH="$w/tools" command -v go >/dev/null; then
 echo "Go leaked into the Rust tool PATH" >&2
 exit 1
fi
native(){
 local crate=$1; shift
 env -i HOME="$w/home" PATH="$w/tools" CARGO_HOME="$w/home" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings \
 "$w/tools/cargo" run --quiet --offline --locked --manifest-path "$w/$crate/Cargo.toml" "$@"
}
native rust > "$w/rust-debug"
native rust --release > "$w/rust-release"
cmp "$w/expected" "$w/rust-debug"
cmp "$w/expected" "$w/rust-release"
mkdir -p "$w/repeat/src/bin"
cp "$w/rust/src/bin/probe.rs" "$w/repeat/src/bin/"
python3 -I - "$w/repeat/src/ported/internal/godebugs/table.rs" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
orig='table.row_address(_g_record_row)'
assert s.count(orig)==1
p.write_text(s.replace(orig,'crate::go_ptr::Ptr::new(table.get(_g_record_row))'))
PY
native repeat > "$w/mutant"
rc=0
cmp -s "$w/expected" "$w/mutant" || rc=$?
if [[ $rc != 1 ]]; then
 printf "expected changed output from the alias mutant (cmp status %s)\n" "$rc" >&2
 exit 1
fi
grep -Fqx 'alias:0:false::' "$w/mutant"
mkdir -p "$w/control"
printf 'module replay.invalid/tableguard\ngo 1.26.3\n' > "$w/control/go.mod"
cat > "$w/control/table.go" <<'GO'
package tableguard

type Row struct{ Value int }
var Table=[]Row{{11}}
func Address(i int) *Row { return &Table[i] }
GO
deny(){
 local name=$1 expected=$2 rc=0
 (cd "$w/control"; go test -p 1 -buildvcs=false .)
 "$c" translate --source "$w/control" --package . --tests omit --postprocess none --out "$w/denied-$name" > "$w/$name.log" 2>&1 || rc=$?
 [[ $rc == 2 && ! -e "$w/denied-$name" && ! -L "$w/denied-$name" ]]
 grep -F -- "$expected" "$w/$name.log"
}
cat > "$w/control/effect.go" <<'GO'
package tableguard
func Escape() []Row { return Table }
GO
deny header "global table must be used in a read-only operation"
cat > "$w/control/effect.go" <<'GO'
package tableguard
func Reorder(log []int,d int) int { return 10/d+Mark(log) }
func Mark(log []int)int{log[0]=7;return 1}
GO
deny order "live record table graph mixes calls with potentially trapping operands"
cat > "$w/control/effect.go" <<'GO'
package tableguard
func Rebind(){ Table = []Row{{12}} }
GO
deny rebind "global writes are not lowered"
echo "PASS: unchanged stock internal/godebugs production, $(wc -l < "$w/expected") byte-exact rows per Go-free Rust profile; copy-pointer mutation caught"
