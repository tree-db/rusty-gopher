#!/usr/bin/env bash
# Qualify the statically inlined, append-only Go formatting reporter subset.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
export RUSTFLAGS="-Awarnings"
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/formatreporters\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main
import f "fmt"

func word(s string) string { f.Println("word",s); return s }
func signed(x int64) int64 { f.Println("int",x); return x }
type Syntax string
func (s Syntax) Error() string { return string(s) }

func main() {
    var notes []string
    report := func(format string, args ...any) {
        notes = append(notes, f.Sprintf(format, args...))
    }
    report("start")
    first := notes
    report("%s %% %d",word("raw\xff"),signed(-9223372036854775808))
    f.Println("reallocate",len(first),cap(first),first[0],len(notes),cap(notes),notes[1])
    notes = make([]string,1,12)
    notes[0]="setup"
    full := notes[:cap(notes)]
    const format = "%d | %s | %d %%"
    for i:=0; i<128; i++ {
        report(format,signed(int64(i)),word("λ"),signed(int64(i-5)))
        f.Println("observe",i,len(notes),cap(notes),notes[len(notes)-1])
    }
    f.Println("aliased",full[0],full[1],full[11])
    for _, n := range notes {
        f.Println(n)
    }
    var e error=Syntax("case")
    switch notes:=e.(type) {case Syntax: _=notes}
    report("after a disjoint shadow")
    switch other:=e.(type) {case Syntax: _=other;report("distinct case binding")}
    f.Println(notes[len(notes)-2],notes[len(notes)-1])
}
GO
(cd "$w/go"; go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/native-go" .)
"$w/native-go" >"$w/expected"
translate() {
    "$w/gopher" translate --source "$1" --package . --tests omit --append-profile go1.26.3-linux-amd64-v1-heap --postprocess none --out "$2"
}
translate "$w/go" "$w/rust"
(cd "$w/rust"; cargo build --quiet --offline --locked; cargo build --quiet --offline --locked --release)
for mode in debug release; do
    (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/result"
    cmp "$w/expected" "$w/result"
done
grep -F 'append_values(vec![_g_report_line], 16, true)' "$w/rust/src/ported/main.rs" >/dev/null
# Erase the formatted value without erasing argument side effects.
sed -i 's/vec!\[_g_report_line\]/vec![crate::go_string::Str::new(b"lost diagnostic")]/g' "$w/rust/src/ported/main.rs"
(cd "$w/rust"; cargo build --quiet --offline --locked)
(cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/debug/go2rust-output") >"$w/mutant"
if cmp -s "$w/expected" "$w/mutant"; then
    echo 'report erasure survived' >&2; exit 1
fi
reject() {
    local kind=$1 step=$2 why=$3
    mkdir "$w/$kind"
    cp "$w/go/go.mod" "$w/$kind/go.mod"
    cat >"$w/$kind/main.go" <<GO
package main
import "fmt"
type Syntax string
func (s Syntax) Error() string { return string(s) }
func main() {
    var notes []string
    report := func(f string,args ...any) { notes = append(notes,fmt.Sprintf(f,args...)) }
    $step
    fmt.Println(len(notes))
}
GO
    (cd "$w/$kind"; go build -buildvcs=false -o "$w/go-$kind" .)
    if translate "$w/$kind" "$w/denied-$kind" >"$w/$kind.log" 2>&1; then
        echo "$kind was not rejected" >&2; exit 1
    fi
    grep -F "$why" "$w/$kind.log" >/dev/null
    test ! -e "$w/denied-$kind"
}
reject escape 'f := report; f("bad")' 'directly in its function'
reject nested 'f := func() { report("nested") }; f()' 'directly in its function'
reject deferred 'defer report("deferred")' 'directly in its function'
reject shadow 'if true { notes := []string{"shadow"}; report("there"); fmt.Println(len(notes)) }' 'destination is shadowed'
reject implicit 'var e error=Syntax("shadow");switch notes:=e.(type){case Syntax:_=notes;report("there")}' 'destination is shadowed by a type-switch case'
reject dynamic 'f := "%s"; report(f,"bad")' 'requires a constant format'
reject spread 'report("%s",nil...)' 'requires direct arguments'
reject verb 'report("%q","abc")' 'only lowers %s, %d, and %%'
printf 'local formatted reporters: %s matched output lines per profile, mutation and 8 unsupported controls caught\n' "$(wc -l <"$w/expected")"
