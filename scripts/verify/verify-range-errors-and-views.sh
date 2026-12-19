#!/usr/bin/env bash
# Verify two ordinary Go lowering gaps against the pinned stock compiler.
# Optional argument: executable compiled from the pre-fix reviewed tree.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
old=${1:-}
if [[ -n "$old" ]]; then old=$(realpath "$old");test -x "$old";fi
w=$(mktemp -d);trap 'rm -rf "$w"' EXIT
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
export GOMAXPROCS=1 CARGO_BUILD_JOBS=1 CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR CARGO_ENCODED_RUSTFLAGS
test "$(go env GOVERSION GOOS GOARCH | paste -sd /)" = go1.26.3/linux/amd64
(cd "$d";go build -trimpath -buildvcs=false -o "$w/new" .)
profile=go1.26.3-linux-amd64-v1-heap
go_opts=(-buildvcs=false -count=1 -gcflags=all=-d=variablemakethreshold=0)
emit() { "$1" translate --source "$w/$2" --package . --tests include \
    --append-profile "$profile" --postprocess none --out "$w/$3"; }
for mod in box refuse-box bounds view;do
 mkdir "$w/$mod"
 printf 'module example.org/range-view/%s\ngo 1.26.0\n' "$mod" >"$w/$mod/go.mod"
done

cat >"$w/box/box.go" <<'GO'
package box
import "strconv"
type Syntax string
func (s Syntax) Error() string { return string(s) }
type Other string
func (s Other) Error() string { return string(s) }
type Offset int64
func (n Offset) Error() string { return strconv.FormatInt(int64(n),10) }

func BindNamed() (key, val, off error) {
	for key, val = range map[Syntax]Other{"\xffbad":"\xffbad"} {}
	for _, off = range map[int]Offset{1:-3} {}
	return
}

func SameSlot() error {
	var out error
	for out, out = range map[Syntax]Other{"one":"two"} {}
	return out
}

func NilAndConcrete() (error, string) {
	var out error
	var empty map[int]Syntax
	for _, out = range empty {}
	text := ""
	for _, concrete := range map[int]Syntax{1:"short"} {
		text = concrete.Error()
	}
	return out,text
}
GO
cat >"$w/box/box_test.go" <<'GO'
package box
import "testing"

func TestTaggedAssignments(t *testing.T) {
	k,v,n := BindNamed()
	if k != Syntax("\xffbad") || v != Other("\xffbad") || k == v {
		t.Fatal("tagged key/value identity lost")
	}
	if k.Error() != "\xffbad" || v.Error() != "\xffbad" ||
		n != Offset(-3) || n.Error() != "-3" {
		t.Fatal("tagged range value or render lost")
	}
	if SameSlot() != Other("two") {
		t.Fatal("range commit order changed")
	}
	x,s := NilAndConcrete()
	if x != nil || s != "short" {
		t.Fatal("empty map or short declaration changed")
	}
}
GO
cat >"$w/refuse-box/no.go" <<'GO'
package nobox
type Custom string
func (s Custom) Error() string { return "unsupported: "+string(s) }
func Box() error {
	var e error
	for _, e = range map[int]Custom{1:"v"} {}
	return e
}
GO
cat >"$w/refuse-box/no_test.go" <<'GO'
package nobox
import "testing"
func TestGo(t *testing.T) {
	if Box().Error() != "unsupported: v" { t.Fatal("Go range conversion failed") }
}
GO

cat >"$w/bounds/traps.go" <<'GO'
package bounds
type Syntax string
func (s Syntax) Error() string { return string(s) }
func failInt() int { panic(Syntax("named bound panic")) }
func Order(b []int) (out int, err error) {
	defer func(){
		e := recover()
		switch e := e.(type) {
		case nil: return
		case Syntax: err=e
		default: panic(e)
		}
	}()
	out=42
	// Stock Go calls failInt before evaluating the competing division;
	// the old Rust emitter instead traps on division before the call.
	s := []int{10/len(b)}[:failInt()]
	out=len(s)
	return
}
GO
cat >"$w/bounds/traps_test.go" <<'GO'
package bounds
import "testing"
func TestNamedBoundWins(t *testing.T) {
	n,e:=Order(nil)
	if n!=42 || e!=Syntax("named bound panic") { t.Fatal("wrong recovered order") }
}
GO

cat >"$w/view/view.go" <<'GO'
package view
type Packet struct{ Data [3]int }
func count() int { return 2 }
func echo(s []int) []int { return s }
func Controls(p *Packet, s []int, input string) (int,int,string) {
	// Existing array-field path obtains the owner and stages the bounds
	// before taking the shared array view. Preserve that specialized path.
	field:=p.Data[:count():cap(p.Data)]
	field[1]=17
	// Constant and plain dynamic bounds must not trigger the new guard.
	a:=s[1:]
	b:=echo(a)[:count()]
	c:=input[1:len(input)-1]
	return p.Data[1], b[1], c
}
GO
cat >"$w/view/view_test.go" <<'GO'
package view
import "testing"
func TestAdmittedOrderedViews(t *testing.T) {
	p := &Packet{Data:[3]int{3,5,8}}
	x,y,z:=Controls(p,[]int{2,4,6,8},"<\xff\x00>")
	if x!=17 || y!=6 || z!="\xff\x00" { t.Fatal("array, slice or string view changed") }
}
GO

for mod in box refuse-box bounds view;do (cd "$w/$mod";go test "${go_opts[@]}" .);done
for profile_mode in debug release;do
 flags=()
 if [[ "$profile_mode" == release ]];then flags+=(--release);fi
 if [[ -n "$old" ]];then
    for mod in box bounds;do
      target="$w/old-$mod-$profile_mode"
      emit "$old" "$mod" "old-$mod-$profile_mode"
      if (cd "$target";cargo test --offline --locked "${flags[@]}") >"$w/old-wrong-$mod-$profile_mode" 2>&1;then
        echo "old compiler unexpectedly passed $mod/$profile_mode" >&2;exit 1
      fi
    done
    printf 'Old compiler witnesses (%s):\n' "$profile_mode"
    grep -m1 'error\[E0308\]: mismatched types' "$w/old-wrong-box-$profile_mode"
    grep -m1 -F 'divide by zero' "$w/old-wrong-bounds-$profile_mode"
 fi
 for mod in box view;do
    emit "$w/new" "$mod" "$mod-$profile_mode"
    (cd "$w/$mod-$profile_mode";cargo test --offline --locked "${flags[@]}")
 done
done
for mod in refuse-box bounds;do
  if emit "$w/new" "$mod" "refused-$mod" >"$w/$mod-diag" 2>&1;then
    echo "accepted unset semantics: $mod" >&2;exit 1
  fi
  test ! -e "$w/refused-$mod"
done
grep -Fq 'range assignment from unsupported concrete value to Go error' "$w/refuse-box-diag"
grep -Fq 'slice view mixes calls with potentially trapping operands' "$w/bounds-diag"
echo 'PASS: tagged range assignments and ordinary views match pinned Go in both Rust profiles; unsupported boxing and competing view operands fail cleanly'
