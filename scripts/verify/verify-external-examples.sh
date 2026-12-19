#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOFLAGS= GOEXPERIMENT= GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOMAXPROCS=1
export CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0
unset CARGO_TARGET_DIR
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$(rustc --version | awk '{print $2}')" = 1.93.1
compiler=${1:-"$w/gopher"}
if [[ $# == 0 ]]; then
 (cd "$d"; GOGC=20 GOMEMLIMIT=250MiB go build -p 1 -buildvcs=false -trimpath -gcflags=example.invalid/go2rust/...=-l -o "$compiler" .)
fi
src=$(go env GOROOT)/src
up="$d/upstream/go-external-examples"
(cd "$up"; sha256sum -c SHA256SUMS)
cmp "$src/go/doc/testdata/examples/whole_file.go" "$up/go-doc/whole_file.go"
cmp "$src/cmd/go/testdata/script/test_skip.txt" "$up/cmd-go/test_skip.txt"
python3 - "$up/cmd-go/test_skip.txt" "$up/cmd-go/skip_test.go" <<'PY'
from pathlib import Path
import sys
script,test=map(Path,sys.argv[1:])
raw=script.read_bytes()
marker=b'-- skip_test.go --\n'
assert raw.count(marker)==1 and raw.split(marker,1)[1]==test.read_bytes()
PY

g="$w/go"
mkdir -p "$g"/{foo,skip,mixed,mapiface,methodset,sortclean,sortmap,readmap,fullmap,fullclean,fullzero,denied} "$w/tools" "$w/home/tmp"
printf 'module example.org/original\ngo 1.26.0\n' >"$g/go.mod"
printf 'package foo\n' >"$g/foo/foo.go"
printf 'package skip\n' >"$g/skip/skip.go"
cp "$up/go-doc/whole_file.go" "$g/foo/whole_file_test.go"
cp "$up/cmd-go/skip_test.go" "$g/skip/skip_test.go"
go_test() { (cd "$g"; go test -p 1 -buildvcs=false -count=1 "$@"); }
translate() {
 local pkg=$1 out=$2; shift 2
 "$compiler" translate --source "$g" --package "./$pkg" --tests include --postprocess none --out "$w/$out" "$@"
}
cargo_at() {
 (cd "$w/$1"; shift; env -i PATH="$w/tools" HOME="$w/home" TMPDIR="$w/home/tmp" CARGO_HOME="$w/home/cargo"   CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings "$w/tools/cargo" "$@")
}
go_test -v ./foo ./skip >"$w/original-go"
grep -Fq -- '--- PASS: ExampleTest1' "$w/original-go"
grep -Fq -- '--- PASS: Test2/3' "$w/original-go"
grep -Fq -- '--- PASS: Example (' "$w/original-go"
for case in foo skip; do
 translate "$case" "$case-rust"
 translate "$case" "$case-repeat"
 diff -rq "$w/$case-rust" "$w/$case-repeat"
done
diff -rq --exclude=target "$d/generated/external-go-doc" "$w/foo-rust"
diff -rq --exclude=target "$d/generated/external-go-skip" "$w/skip-rust"
python3 - "$g" "$w" <<'PY'
import hashlib,json,pathlib,sys
go,w=map(pathlib.Path,sys.argv[1:])
for package,tests in [('foo','whole_file_test'),('skip','skip_test')]:
    r=w/(package+'-rust')
    primary='example.org/original/'+package
    external=primary+'_test ['+primary+'.test]'
    m=json.loads((r/'go2rust-manifest.json').read_text())
    assert m['test_only_packages']==[external]
    assert [(f['go'],f['role'],f['package']) for f in m['files']]==[
        (package+'/'+package+'.go','production',primary),
        (package+'/'+tests+'.go','test',external)]
    for f in m['files']:
        assert f['rust']=='src/ported/'+f['go'][:-3]+'.rs'
        assert (r/f['rust']).is_file()
        assert hashlib.sha256((go/f['go']).read_bytes()).hexdigest()==f['sha256']
PY
cp "$g/foo/whole_file_test.go" "$w/whole_file.go"
sed -i 's@// Output: Hello, world!@// Output: Deliberately wrong.@' "$g/foo/whole_file_test.go"
if go_test -v -run '^Example$' ./foo >"$w/wrong-go" 2>&1; then exit 1; fi
grep -Fq -- '--- FAIL: Example' "$w/wrong-go"
grep -Fxq 'Deliberately wrong.' "$w/wrong-go"
translate foo wrong-rust
mv "$w/whole_file.go" "$g/foo/whole_file_test.go"

cat >"$g/mixed/mixed.go" <<'GO'
package mixed
import "fmt"
func Display(s string) { fmt.Println("production:",s) }
func UnrelatedMapSum() int {
 m:=map[int]int{1:1,2:2,3:3}
 sum:=0
 for k:=range m {sum+=k}
 return sum
}
GO
cat >"$g/mixed/export_test.go" <<'GO'
package mixed
import "testing"
const VisibleToExample = "test export"
func TestUnrelatedMap(t *testing.T) {
 if UnrelatedMapSum()!=6 {t.Fatal("wrong non-Example map result")}
}
GO
cat >"$g/mixed/example_test.go" <<'GO'
package mixed_test
import ("fmt"; "example.org/original/mixed")
func ExampleDisplay() {
 fmt.Printf("%s", "\u3000\t")
 mixed.Display(mixed.VisibleToExample)
 m:=map[int]int{1:8}
 fmt.Printf("%d|%x|%%\u0085",m[1],[]rune{'A',-1})
 // Output:
 // production: test export
 // 8|[41 -1]|%
}
func Example_empty() {
 fmt.Println("\u1680 ")
 // Output:
}
func Example_docsOnly() { mixed.Display("documentation only") }
GO
go_test -v ./mixed >"$w/mixed-go"
test "$(grep -c '^--- PASS:' "$w/mixed-go")" = 3
translate mixed mixed-rust

printf 'package denied\n' >"$g/denied/denied.go"
reject() {
 local package=$1 label=$2 detail=$3; shift 3
 go_test -run '^$' "./$package" >/dev/null
 if translate "$package" "$label-rejected" "$@" >"$w/$label.log" 2>&1; then exit 1; fi
 grep -Fq "$detail" "$w/$label.log" || { cat "$w/$label.log" >&2; exit 1; }
 test ! -e "$w/$label-rejected"
}
cat >"$g/denied/example_test.go" <<'GO'
package denied_test
import "fmt"
func Example() {
 fmt.Println("two")
 fmt.Println("one")
 // Unordered output:
 // one
 // two
}
GO
reject denied unordered 'only ordered Example roots'
cat >"$g/denied/example_test.go" <<'GO'
package denied_test
import "fmt"
func Example() {
 fmt.Printf("%02x\n",3)
 // Output: 03
}
GO
go_test ./denied >/dev/null
reject denied format 'Example fmt.Printf supports unadorned'
cat >"$g/denied/example_test.go" <<'GO'
package denied_test
import "fmt"
func callback(){}
func Example() {
 go callback()
 fmt.Println("done")
 // Output: done
}
GO
go_test ./denied >/dev/null
reject denied concurrency 'external Example cannot launch a goroutine'
cat >"$g/denied/example_test.go" <<'GO'
package denied_test
import ("fmt"; "testing")
func Example() {
 fmt.Println("once")
 // Output: once
}
func TestOrdinaryCall(t *testing.T) { Example() }
GO
reject denied ordinary-call 'runnable Example must not be invoked as an ordinary function'
cat >"$g/denied/example_test.go" <<'GO'
package denied_test
import "fmt"
func show() {
 m:=map[int]int{1:1,2:2,3:3}
 for k:=range m { fmt.Println(k) }
}
func Example() {
 show()
 // Output:
 // 1
 // 2
 // 3
}
GO
reject denied indirect-map 'external Example reaches unordered Go map iteration'
cat >"$g/mapiface/show.go" <<'GO'
package mapiface
import "fmt"
type R interface { Visit() int }
type K struct { V int }
func (k *K) Visit() int {
 m:=map[int]int{1:1,2:2,3:3}
 for key:=range m { fmt.Println(key) }
 return k.V
}
func Wrap(n int) R { return &K{V:n} }
GO
cat >"$g/mapiface/example_test.go" <<'GO'
package mapiface_test
import "example.org/original/mapiface"
func Example() {
 _=mapiface.Wrap(7).Visit()
 // Output:
 // 1
 // 2
 // 3
}
GO
reject mapiface interface-map 'external Example reaches unordered Go map iteration'

cat >"$g/methodset/show.go" <<'GO'
package methodset
import "fmt"
type V interface { Visit() int; Count() int }
type Good struct{ N int }
func(g *Good) Visit()int{return g.N}
func(g *Good) Count()int{return 1}
type WrongSignature struct{ N int }
func(g *WrongSignature) Visit(x int)int{
 for k:=range map[int]int{1:1,2:2,3:3}{fmt.Println(k)}
 return x
}
func(g *WrongSignature) Count()int{return 2}
type MissingMethod struct{ N int }
func(g *MissingMethod) Visit()int{
 for k:=range map[int]int{1:1,2:2,3:3}{fmt.Println(k)}
 return g.N
}
func Build(n int)V{return &Good{n}}
func Read(v V)int{return v.Visit()}
GO
cat >"$g/methodset/example_test.go" <<'GO'
package methodset_test
import("fmt";"example.org/original/methodset")
func Example(){
 fmt.Println(methodset.Read(methodset.Build(7)))
 // Output: 7
}
GO
go_test ./methodset
translate methodset methodset-rust

cat >"$g/sortclean/num.go" <<'GO'
package sortclean
import "fmt"
type Numbers []int
func(n Numbers) Len()int{return len(n)}
func(n Numbers) Less(i,j int)bool{return n[i]<n[j]}
func(n Numbers) Swap(i,j int){n[i],n[j]=n[j],n[i]}
type Unrelated []int
func(n Unrelated) Len()int {
 for k:=range map[int]int{1:1,2:2,3:3}{fmt.Println(k)}
 return len(n)
}
func(n Unrelated) Less(i,j int)bool{return n[i]<n[j]}
func(n Unrelated) Swap(i,j int){n[i],n[j]=n[j],n[i]}
GO
cat >"$g/sortclean/example_test.go" <<'GO'
package sortclean_test
import("fmt";"sort";"example.org/original/sortclean")
func Example(){
 n:=sortclean.Numbers{2,1}
 sort.Stable(n)
 fmt.Println(n[0],n[1])
 // Output: 1 2
}
GO
go_test ./sortclean
translate sortclean sortclean-rust

# The Go call's own syntax has no method selectors. Each of these cases
# enters a different typed callback that the adapter invokes implicitly.
cat >"$w/sort-map-template.go" <<'GO'
package sortmap
import "fmt"
type Numbers []int
func orderedOutput(){
 for k:=range map[int]int{1:1,2:2,3:3}{fmt.Println(k)}
}
func(n Numbers) Len()int {
 // LEN
 return len(n)
}
func(n Numbers) Less(i,j int)bool{
 // LESS
 return n[i]<n[j]
}
func(n Numbers) Swap(i,j int){
 // SWAP
 n[i],n[j]=n[j],n[i]
}
GO
cat >"$g/sortmap/example_test.go" <<'GO'
package sortmap_test
import("fmt";"sort";"example.org/original/sortmap")
func Example(){
 n:=sortmap.Numbers{2,1}
 sort.Stable(n)
 fmt.Println(n[0],n[1])
 // Output:
 // 1
 // 2
 // 3
 // 1 2
}
GO
for callback in LEN LESS SWAP; do
 sed "s@// $callback@orderedOutput()@" "$w/sort-map-template.go" >"$g/sortmap/num.go"
 reject sortmap "stable-$callback" 'external Example reaches unordered Go map iteration'
done

cat >"$g/readmap/read.go" <<'GO'
package readmap
import("fmt";"io")
type Source struct{ N int }
func(r *Source) Read(dst []byte)(int,error){
 for k:=range map[int]int{1:1,2:2,3:3}{fmt.Println(k)}
 return 0,io.EOF
}
func Run()int{
 r:=&Source{1}
 data,_:=io.ReadAll(r)
 return len(data)
}
GO
cat >"$g/readmap/example_test.go" <<'GO'
package readmap_test
import("fmt";"example.org/original/readmap")
func Example(){
 fmt.Println(readmap.Run())
 // Output:
 // 1
 // 2
 // 3
 // 0
}
GO
reject readmap readall-map 'external Example reaches unordered Go map iteration' --append-profile go1.26.3-linux-amd64-v1-heap

cat >"$g/fullmap/read.go" <<'GO'
package fullmap
import("fmt";"io")
type Source struct{ N int }
func(r *Source) Read(dst []byte)(int,error){
 for k:=range map[int]int{1:1,2:2,3:3}{fmt.Println(k)}
 dst[0]=65
 return 1,nil
}
func Build()io.Reader{return &Source{7}}
func Run()(int,int){
 dst:=[]byte{0}
 n,_:=io.ReadFull(Build(),dst)
 return n,int(dst[0])
}
GO
cat >"$g/fullmap/example_test.go" <<'GO'
package fullmap_test
import("fmt";"example.org/original/fullmap")
func Example(){
 n,b:=fullmap.Run()
 fmt.Println(n,b)
 // Output:
 // 1
 // 2
 // 3
 // 1 65
}
GO
reject fullmap readfull-map 'external Example reaches unordered Go map iteration'

# A deterministic ReadFull really reaches the custom Read implementation.
# An empty literal or nil destination does not, even for the same reader
# whose Read would cause the unordered-output refusal on a nonempty window.
sed 's/package fullmap/package fullclean/; s@for k:=range.*@fmt.Println("callback",r.N)@' "$g/fullmap/read.go" >"$g/fullclean/read.go"
sed 's/fullmap/fullclean/g; /\/\/ [123]$/d; /\/\/ 1 65/i\ // callback 7' "$g/fullmap/example_test.go" >"$g/fullclean/example_test.go"
sed '/^func Run()/,$d; s/package fullmap/package fullzero/' "$g/fullmap/read.go" >"$g/fullzero/read.go"
cat >>"$g/fullzero/read.go" <<'GO'
func Run()(int,int){
 a,_:=io.ReadFull(Build(),[]byte{})
 b,_:=io.ReadFull(Build(),nil)
 return a,b
}
GO
sed 's/fullmap/fullzero/g; /\/\/ [123]$/d; s/\/\/ 1 65/\/\/ 0 0/' "$g/fullmap/example_test.go" >"$g/fullzero/example_test.go"
go_test ./fullclean ./fullzero
translate fullclean fullclean-rust
translate fullzero fullzero-rust



# Optionally retain the complete successful source/Rust inputs, not test build
# caches or mutated archives. The canonical two stock fixtures are also checked in.
if [[ -n ${EXTERNAL_EXAMPLE_EVIDENCE:-} ]]; then
 mkdir "$EXTERNAL_EXAMPLE_EVIDENCE"
 mkdir "$EXTERNAL_EXAMPLE_EVIDENCE/go"
 cp "$g/go.mod" "$EXTERNAL_EXAMPLE_EVIDENCE/go/"
 for package in foo skip mixed; do
  cp -R "$g/$package" "$EXTERNAL_EXAMPLE_EVIDENCE/go/"
  cp -R "$w/$package-rust" "$EXTERNAL_EXAMPLE_EVIDENCE/"
 done
fi
rm -rf "$g"
sys=$(rustc --print sysroot)/bin
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$w/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$w/tools/$x"; done
if PATH="$w/tools" command -v go; then exit 1; fi
for mode in debug release; do
 args=(); [[ $mode != release ]] || args+=(--release)
 cargo_at foo-rust test --offline --locked --lib "${args[@]}" >"$w/foo-$mode"
 grep -Fq '1 passed; 0 failed' "$w/foo-$mode"
 grep -Fq '::g_Example ... ok' "$w/foo-$mode"
 cargo_at skip-rust test --offline --locked --lib "${args[@]}" >"$w/skip-$mode"
 grep -Fq '3 passed; 0 failed' "$w/skip-$mode"
 grep -Fq '::g_ExampleTest1 ... ok' "$w/skip-$mode"
 cargo_at mixed-rust test --offline --locked --lib "${args[@]}" >"$w/mixed-$mode"
 grep -Fq '3 passed; 0 failed' "$w/mixed-$mode"
 grep -Fq '::g_ExampleDisplay ... ok' "$w/mixed-$mode"
 grep -Fq '::g_Example_empty ... ok' "$w/mixed-$mode"
 for case in methodset sortclean fullclean fullzero; do
  cargo_at "$case-rust" test --offline --locked --lib "${args[@]}" >"$w/$case-$mode"
  grep -Fq '1 passed; 0 failed' "$w/$case-$mode"
  grep -Fq '::g_Example ... ok' "$w/$case-$mode"
 done
 cargo_at mixed-rust test --offline --locked --lib "${args[@]}" -- --list >"$w/names-$mode"
 if grep -Fq 'g_Example_docsOnly: test' "$w/names-$mode"; then exit 1; fi
 if cargo_at wrong-rust test --offline --locked --lib "${args[@]}" >"$w/wrong-$mode" 2>&1; then exit 1; fi
 grep -Fq 'Go Example stdout differs' "$w/wrong-$mode"
done
for file in src/go_example.rs src/ported/foo/whole_file_test.rs; do
 path="$w/foo-rust/$file"
 cp "$path" "$w/clean.rs"
 printf '\ncompile_error!("external example test-only poison");\n' >>"$path"
 cargo_at foo-rust build --offline --locked --lib
 if cargo_at foo-rust test --offline --locked --lib >"$w/poison" 2>&1; then exit 1; fi
 grep -Fq 'external example test-only poison' "$w/poison"
 mv "$w/clean.rs" "$path"
done
echo 'PASS: two complete original Go toolchain fixtures, exact debug/release stdout, mixed external Example, typed interface, sort and reader positives, live comment fault, and eleven atomic scope refusals'
