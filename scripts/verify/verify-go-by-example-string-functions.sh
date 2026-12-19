#!/usr/bin/env bash
set -euo pipefail
[[ $# == 2 || $# == 3 ]] || { echo 'usage: verify-go-by-example-string-functions.sh COMPILER PINNED_STRING_FUNCTIONS_GO [NEW_EVIDENCE_DIR]' >&2; exit 2; }
c=$(realpath -e -- "$1")
source=$(realpath -e -- "$2")
evidence=${3:-}
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
if [[ -n $evidence ]]; then [[ ! -e $evidence && ! -L $evidence && -d $(dirname "$evidence") ]]; fi
sha=8380ad154f5972f19da7d1919e9099460d6719a560427803e0b32d8e557cebf8
printf '%s  %s\n' "$sha" "$source" | sha256sum -c
[[ $(git hash-object --no-filters -- "$source") == a30752b5a305bb3012dbd5dcedb62a832fec1e26 ]]
export GOENV=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0
export GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTELEMETRY=off
unset GODEBUG GOCOMPILEDEBUG CARGO_TARGET_DIR RUSTFLAGS
[[ $(go env GOVERSION) == go1.26.3 ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
mkdir "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
[[ $("$sys/rustc" --version | awk '{print $2}') == 1.93.1 ]]
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(realpath -- "$(command -v "$tool")")" "$w/tools/$tool"; done
if PATH="$w/tools" command -v go >/dev/null; then exit 1; fi
for n in original alias replace upper rebind address escape results closure grouped trap tests; do
  mkdir "$w/$n"
  printf 'module example.invalid/gobyexample/string-functions/%s\n\ngo 1.26.3\n' "$n" >"$w/$n/go.mod"
done
cp -- "$source" "$w/original/string-functions.go"
cat >"$w/alias/a_printer.go" <<'GO'
package main
import f "fmt"
var printLine = (f.Println)
GO
cat >"$w/alias/main.go" <<'GO'
package main
import "strings"
func edit(xs []string) int { xs[0]="edited"; return 2 }
func main() {
 ((printLine))("split", strings.Split("a-\xff--", "-"))
 xs:=[]string{"before","\x00"}
 printLine("live", xs, edit(xs), xs)
 printLine()
 { printLine:=4; _=printLine }
}
GO
cat >"$w/replace/main.go" <<'GO'
package main
import ("fmt"; "strings")
func note(s string) string { fmt.Println("arg",s);return s }
func limit() int { fmt.Println("limit"); return 1 }
func main() {
 fmt.Println(strings.Replace(note("abcabc"),note("ab"),note("X"),limit()))
 fmt.Println(strings.Replace("aaaaa","aa","X",-9223372036854775808))
 fmt.Println(strings.Replace("aaaaa","aa","X",0))
 fmt.Println(strings.Replace("aaaaa","aa","X",1))
 fmt.Println(strings.Replace("aaaaa","aa","X",99))
 fmt.Println(strings.Replace("same","sam","sam",4))
 fmt.Println(strings.Replace("","","+",-1))
 fmt.Println(strings.Replace("abc","z","+",-1))
 fmt.Println(strings.Replace("a界\xff\xe2\x82b","","+",-1))
 fmt.Println(strings.Replace("a界\xff\xe2\x82b","","+",2))
 fmt.Println(strings.Replace("a界\xff\x00b","\xff\x00","\xfe",-1))
}
GO
cat >"$w/upper/main.go" <<'GO'
package main
import ("fmt"; "strings")
func main() {
 fmt.Println(strings.ToUpper(""))
 fmt.Println(strings.ToUpper("ALREADY 42"))
 fmt.Println(strings.ToUpper("Some ascii!"))
 fmt.Println(strings.ToUpper("aéßıſσς K\ufb03\x00\uFFFD\xff\xe2\x82界"))
 fmt.Println(strings.ToUpper("\xff\xfe😀"))
}
GO
for n in rebind address escape results closure grouped trap tests; do
  printf 'package main\nimport "fmt"\nvar p=fmt.Println\n' >"$w/$n/main.go"
done
printf 'func main(){p=fmt.Print; p("valid Go") }\n' >>"$w/rebind/main.go"
printf 'func main(){q:=&p; (*q)("valid Go") }\n' >>"$w/address/main.go"
printf 'var escaped=p\nfunc main(){escaped("valid Go") }\n' >>"$w/escape/main.go"
printf 'func main(){n,_:=p("valid Go");p(n) }\n' >>"$w/results/main.go"
printf 'func main(){invoke:=func(){p("valid Go")};invoke() }\n' >>"$w/closure/main.go"
printf 'func grouped(s string)int{return ((len))(s)}\nfunc main(){p(grouped("valid Go"))}\n' >>"$w/grouped/main.go"
cat >>"$w/trap/main.go" <<'GO'
func mark(b []byte) int { b[0]=9; return 3 }
func unsequenced(n int,b []byte) int { return 10/n+mark(b) }
func main() { p("valid Go") }
GO
cat >"$w/trap/main_test.go" <<'GO'
package main
import "testing"
func TestGoOrder(t *testing.T) {
 b:=[]byte{0}
 defer func(){ if rec:=recover(); rec==nil || b[0]!=9 { t.Fatalf("panic=%v, bytes=%v",rec,b) } }()
 unsequenced(0,b)
}
GO
printf 'func main(){p("ordinary") }\n' >>"$w/tests/main.go"
cat >"$w/tests/z_alias_test.go" <<'GO'
package main
import "testing"
func TestScope(t *testing.T) { p("selected test") }
GO
translate() { "$c" translate --source "$1" --package . --tests "${3:-omit}" --postprocess none --out "$2"; }
native() { env -i PATH="$w/tools" HOME="$w/home" CARGO_HOME="$w/home/cargo" CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@"; }
for n in original alias replace upper; do
  (cd "$w/$n"; go run -p 1 -buildvcs=false .) >"$w/$n-go.stdout"
  translate "$w/$n" "$w/$n-rust"
  translate "$w/$n" "$w/$n-repeat"
  diff -ru "$w/$n-rust" "$w/$n-repeat"
  if [[ $n != alias ]]; then
    cmp "$d/licenses/go-1.26.3/LICENSE" "$w/$n-rust/LICENSE-Go"
    cmp "$d/licenses/go-1.26.3/PATENTS" "$w/$n-rust/PATENTS-Go"
  fi
  for mode in debug release; do
    flags=(); [[ $mode == debug ]] || flags+=(--release)
    native run --offline --locked --quiet "${flags[@]}" --manifest-path "$w/$n-rust/Cargo.toml" >"$w/$n-$mode.stdout"
    cmp "$w/$n-go.stdout" "$w/$n-$mode.stdout"
    rm -rf -- "$w/$n-rust/target"
  done
done
python3 -I - "$w" "$sha" <<'PY'
import json, sys
from pathlib import Path
w, sha = Path(sys.argv[1]), sys.argv[2]
assert (w/'original-go.stdout').read_bytes() == (
    b'Contains:   true\nCount:      2\nHasPrefix:  true\nHasSuffix:  true\nIndex:      1\nJoin:       a-b\n'
    b'Repeat:     aaaaa\nReplace:    f00\nReplace:    f0o\nSplit:      [a b c d e]\nToLower:    test\nToUpper:    TEST\n')
assert (w/'alias-go.stdout').read_bytes() == b'split [a \xff  ]\nlive [edited \x00] 2 [edited \x00]\n\n'
r=(w/'replace-go.stdout').read_bytes(); assert r.startswith(b'arg abcabc\narg ab\narg X\nlimit\nXcabc\nXXa\naaaaa\nXaaa\nXXa\nsame\n+\nabc\n') and b'\xff+\xe2+\x82+' in r and r.endswith('a界'.encode()+b'\xfeb\n'), r
upper=(w/'upper-go.stdout').read_bytes(); assert b'\xef\xbf\xbd'*2+'😀\n'.encode() in upper and 'ÉßISS'.encode() not in upper and 'ÉßISΣΣ'.encode() in upper, upper
for name in ['replace','upper']:
    rt=(w/(name+'-rust')/'src/go_std.rs').read_text()
    assert ('pub fn strings_to_upper' in rt)==(name=='upper') and ('pub fn strings_replace' in rt)==(name=='replace')
m=json.loads((w/'original-rust/go2rust-manifest.json').read_text())
assert m['files']==[{'go':'string-functions.go','rust':'src/ported/string-functions.rs','package':'example.invalid/gobyexample/string-functions/original','role':'production','sha256':sha}],m
leaf=(w/'original-rust/src/ported/string-functions.rs').read_text()
assert 'Closed standard Println alias lowered' in leaf and 'g_p(' not in leaf and 'append_print_strings' in leaf and 'strings_replace' in leaf and 'strings_to_upper' in leaf
PY
for n in rebind address escape results closure grouped; do (cd "$w/$n"; go run -p 1 -buildvcs=false .)>"$w/$n-go.log"; done
(cd "$w/trap"; go test -p 1 -buildvcs=false -count=1 -run '^TestGoOrder$' .)>"$w/trap-go.log"
(cd "$w/tests"; go test -p 1 -buildvcs=false -count=1 -run '^TestScope$' .)>"$w/tests-go.log"
for n in rebind address escape results closure grouped trap tests; do
  mode=omit; [[ $n != tests ]] || mode=unit-examples
  rc=0
  translate "$w/$n" "$w/$n-denied" "$mode" >"$w/$n-refusal.json" 2>&1 || rc=$?
  [[ $rc == 2 && ! -e $w/$n-denied && ! -L $w/$n-denied ]] || { cat "$w/$n-refusal.json"; exit 1; }
done
python3 -I - "$w" <<'PY'
import json,sys
from pathlib import Path
w=Path(sys.argv[1])
for n in ['rebind','address','escape','results','closure','grouped','trap','tests']:
    d=json.loads((w/(n+'-refusal.json')).read_text()); assert d['code']=='unsupported',d
    expected={'grouped':'parenthesized builtin is not lowered with closed immutable Println alias: len','trap':'closed immutable Println alias mixes calls with potentially trapping operands'}.get(n,'closed immutable Println alias requires only ordinary discarded-result direct calls')
    assert expected in d['detail'],d
    if n=='tests': assert d['path']=='z_alias_test.go',d
PY
if [[ -n $evidence ]]; then
  mkdir -- "$evidence"
  cp -a -- "$w/original-rust" "$evidence/generated"
  cp -- "$w/"*.stdout "$w/"*-refusal.json "$evidence/"
  (cd "$evidence"; find . -type f ! -name SHA256SUMS -print0 | sort -z | xargs -0 sha256sum >SHA256SUMS)
fi
cmp "$source" "$w/original/string-functions.go"
printf '%s\n' 'String Functions: unchanged command and separate alias/Replace/ToUpper controls, byte-exact Go and Go-free debug/release, eight Go-valid atomic refusals.'
