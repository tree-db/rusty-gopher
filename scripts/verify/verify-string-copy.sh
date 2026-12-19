#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd); w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOFLAGS= GOEXPERIMENT= GOPROXY=off GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0
unset CARGO_TARGET_DIR GOCOMPILEDEBUG GODEBUG
test "$(go env GOVERSION)" = go1.26.3
test "$(rustc --version | awk '{print $2}')" = 1.93.1
gor=$(go env GOROOT)
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]];then
 (cd "$d"; GOGC=20 GOMEMLIMIT=420MiB go build -p 1 -buildvcs=false -trimpath -o "$compiler" .)
fi

# Validate that the real stdlib files and their isolated declarations were not
# edited, and that production of the whole codecs still fails closed elsewhere.
up="$d/upstream/go-string-copy"
o="$d/oracle/string-copy"
(
 cd "$gor/src"
 printf '%s\n' \
   '3d6d77a6117113a5cd7843f4dd7b0f5aa549b46db6162378c01dc8f5afb18e17  encoding/base32/base32.go' \
   'e6437c7716ecd1ae91c9d10037362cab186e5873a6365b713e2d8c57d8fc32fc  encoding/base64/base64.go' |
   sha256sum -c
 go test -p 1 -buildvcs=false -count=1 encoding/base32 encoding/base64
)
python3 - "$gor" "$up" <<'PY'
from pathlib import Path
import sys
g,d=map(Path,sys.argv[1:])
for pkg in ('base32','base64'):
    src=(g/'src'/'encoding'/pkg/(pkg+'.go')).read_bytes()
    start=src.index(b'// An Encoding is a radix')
    end=src.index(b'\n}\n',src.index(b'\nfunc NewEncoding('))+3
    notice=src.split(b'\n\n',1)[0]
    assert (d/pkg/'constructor.go').read_bytes()==notice+b'\n\npackage '+pkg.encode()+b'\n\n'+src[start:end]
PY
for p in base32 base64;do
 deps=(); first_copy=68
 if [[ "$p" == base64 ]];then deps=(--stdlib-dependency internal/byteorder); first_copy=71; fi
 if "$compiler" translate --source "$gor/src" --package "./encoding/$p" --stock-stdlib "${deps[@]}" \
    --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$w/full-$p" >"$w/full-$p.log" 2>&1;then
    test -f "$w/full-$p/go2rust-manifest.json"
 else
    test "$?" -eq 2
    test ! -e "$w/full-$p"
    # Guard the work just done, not the persistence of the next limitation.
    python3 - "$w/full-$p.log" "$p" "$first_copy" <<'PYIN'
import json, sys
from pathlib import Path
path, pkg, first = sys.argv[1:]
d = json.loads(Path(path).read_text())
assert (d['path'] != f'encoding/{pkg}/{pkg}.go'
        or d['line'] not in (int(first),int(first)+1)), d
PYIN
 fi
 cat "$w/full-$p.log"
done

g="$w/go"; mkdir "$g"
cp -a "$up/." "$g"; cp -a "$o"/{window,shadow} "$g/"
(cd "$g"; go test -count=1 -p 1 -buildvcs=false -v ./...) >"$w/go-tests"
test "$(grep -c '^--- PASS:' "$w/go-tests")" = 4
for p in rust repeated;do "$compiler" translate --source "$g" --tests include --postprocess none --out "$w/$p";done
diff -rq "$w/rust" "$w/repeated"
diff -rq --exclude=target "$d/generated/go-string-copy" "$w/rust"
python3 - "$w/rust" "$g" <<'PY'
from pathlib import Path
import hashlib,json,sys
p,g=map(Path,sys.argv[1:])
m=json.loads((p/'go2rust-manifest.json').read_text())
assert {r['go'] for r in m['files']}=={'base32/constructor.go','base64/constructor.go','window/copy.go','window/copy_test.go','shadow/copy.go','shadow/copy_test.go'}
for row in m['files']:
    assert row['rust']=='src/ported/'+row['go'][:-3]+'.rs'
    assert hashlib.sha256((g/row['go']).read_bytes()).hexdigest()==row['sha256']
    assert (p/row['rust']).is_file()
for module in ('base32','base64'):
    code=(p/'src/ported'/module/'constructor.rs').read_text()
    assert '.copy_string_bytes(_g_copy_src.bytes())' in code
    assert '.copy_string_bytes(&[255,255,255' in code
assert 'copy_string_bytes' not in (p/'src/ported/shadow/copy.rs').read_text()
runtime=(p/'src/go_slice.rs').read_text().split('pub fn copy_string_bytes',1)[1].split('\n}\n',1)[0]
assert 'copy_from_slice(&source[..count])' in runtime and '.to_vec()' not in runtime
assert not (p/'go2rust-append-profile.json').exists()
PY
cp "$o/probe.go.in" "$g/probe.go"
(cd "$g"; go build -p 1 -buildvcs=false -o "$w/go-oracle" .)
test "$(python3 "$o/cases.py" "$w/tape" "$w/expected")" = 2566
"$w/go-oracle" <"$w/tape" >"$w/go-result"
cmp "$w/expected" "$w/go-result"
printf '%s  %s\n' '713fdd863754e1458945e838560d237db78a302d61072669b2dd970567061778' "$w/expected" | sha256sum -c
"$w/go-oracle" alloc >"$w/go-alloc"

# Exact Go order witnesses: the earlier slice read in fmt.Println can
# observe the already copied byte, and the source call can print before a
# sibling division trap. Accept neither Rust's eager read nor its early trap.
order="$w/order"; mkdir -p "$order"/{argument,enclosing,shared-read}
printf 'module example.org/copy-order\n\ngo 1.26.0\n' >"$order/go.mod"
cat >"$order/argument/main.go" <<'GO'
package main
import "fmt"
func marker() string {fmt.Println("COPY_MARKER");return "x"}
func probe(k int) { b:=[]byte{1}; _=copy(b[:k],marker()) }
func main(){probe(2)}
GO
cat >"$order/enclosing/main.go" <<'GO'
package main
import "fmt"
func marker() string {fmt.Println("COPY_MARKER");return "x"}
func probe(k int) int { b:=[]byte{1};return (1/k) + copy(b, marker()) }
func main(){_=probe(0)}
GO
cat >"$order/shared-read/main.go" <<'GO'
package main
import "fmt"
func main(){b:=[]byte{'A'}; fmt.Println(b[0],copy(b,"X"))}
GO
refuse() {
 local p=$1 detail=$2
 if "$compiler" translate --source "$order" --package "./$p" --tests omit --postprocess none --out "$w/denied-$p" >"$w/$p-denied.log" 2>&1;then exit 1;else test "$?" -eq 2;fi
 grep -Fq "$detail" "$w/$p-denied.log"
 test ! -e "$w/denied-$p"
}
for p in argument enclosing shared-read;do
 (cd "$order"; go build -p 1 -buildvcs=false -o "$w/$p" "./$p")
done
if "$w/argument" >"$w/argument-go.log" 2>&1;then exit 1;fi
grep -Fq 'slice bounds out of range' "$w/argument-go.log"
refuse argument 'string copy operands mix calls with potentially trapping operands'
if "$w/enclosing" >"$w/enclosing-go.log" 2>&1;then exit 1;fi
test "$(head -1 "$w/enclosing-go.log")" = COPY_MARKER
grep -Fq 'integer divide by zero' "$w/enclosing-go.log"
refuse enclosing 'string copy in enclosing operands mixes calls with potentially trapping operands'
"$w/shared-read" >"$w/shared-read-go.log"
test "$(cat "$w/shared-read-go.log")" = '88 1'
refuse shared-read 'separate a map, pointer or slice read from sibling calls'

mkdir -p "$w/rust/src/bin" "$w/tools" "$w/home/tmp"
python3 - "$o/probe.rs.in" "$w/rust/src/bin/probe.rs" <<'PY'
import hashlib
from pathlib import Path
import sys
source,destination=map(Path,sys.argv[1:])
s=source.read_text()
for pkg in ('base32','base64','window'):
    path='example.org/copy-constructor/'+pkg
    s=s.replace('__'+pkg.upper()+'__','p_'+hashlib.sha256(path.encode()).hexdigest()[:16])
destination.write_text(s)
PY
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc;do ln -s "$sys/$x" "$w/tools/$x";done
for x in cc gcc as ar ld;do ln -s "$(command -v "$x")" "$w/tools/$x";done
! PATH="$w/tools" command -v go
rm -r "$g"
native() {
 (cd "$w/rust"; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo" \
  CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
for mode in debug release;do
 flags=(); if [[ "$mode" == release ]];then flags+=(--release);fi
 native test --offline --locked --lib "${flags[@]}" >"$w/rust-$mode-tests"
 grep -Fq '4 passed; 0 failed; 0 ignored' "$w/rust-$mode-tests"
 native run --offline --locked --quiet "${flags[@]}" --bin probe <"$w/tape" >"$w/rust-$mode-result"
 cmp "$w/expected" "$w/rust-$mode-result"
done
native run --offline --locked --quiet --release --bin probe -- alloc >"$w/rust-alloc"
cmp "$w/go-alloc" "$w/rust-alloc"
cat "$w/rust-alloc"

# Keep the actual returned count but suppress the write; the emitted Go
# unit tests must catch it. Save the unmutated crate for any archive.
q="$w/rust/src/go_slice.rs"
cp "$q" "$w/clean"
python3 - "$q" <<'PY'
from pathlib import Path
import sys
p=Path(sys.argv[1]); s=p.read_text()
write='dst[self.off..self.off+count].copy_from_slice(&source[..count]);'
assert s.count(write)==1
p.write_text(s.replace(write,'let _ = (&mut dst, source);'))
PY
if native test --offline --locked --lib g_TestRawBytesAndCapacity >"$w/mutant.log" 2>&1;then exit 1;fi
grep -Fq 'copies raw prefix bytes' "$w/mutant.log"
cp "$w/clean" "$q"

if [[ -n ${STRING_COPY_ARCHIVE:-} ]];then
 mkdir -p "$STRING_COPY_ARCHIVE"/{generated-rust,inputs,receipts}
 (cd "$w/rust"; tar --exclude=target -cf - .) | (cd "$STRING_COPY_ARCHIVE/generated-rust"; tar -xf -)
 cp -a "$up" "$STRING_COPY_ARCHIVE/inputs/stock-constructors"
 cp -a "$o" "$STRING_COPY_ARCHIVE/inputs/oracles"
 cp -a "$order" "$STRING_COPY_ARCHIVE/inputs/ordering"
 cp "$w"/{tape,expected,go-result,go-tests,go-alloc,rust-debug-result,rust-release-result,rust-debug-tests,rust-release-tests,rust-alloc,full-base32.log,full-base64.log,argument-go.log,enclosing-go.log,shared-read-go.log,argument-denied.log,enclosing-denied.log,shared-read-denied.log,mutant.log} "$STRING_COPY_ARCHIVE/receipts"
fi
echo 'PASS: native original constructors; all 2,566 independent byte-exact rows and four translated tests in both Go-free profiles; alias/trap guards and lost-write mutant'
