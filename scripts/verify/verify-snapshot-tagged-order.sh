#!/usr/bin/env bash
# Alias-sensitive byte snapshots and evaluated tagged-error operations in tuples.
# Optional argument: exact old translator, to show each prior mismatch as well.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
old=${1:-}
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GOFLAGS= GOAMD64=v1
export CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 CARGO_PROFILE_TEST_DEBUG=0
export RUSTFLAGS=-Awarnings
unset CARGO_TARGET_DIR
[[ $(go env GOVERSION GOOS GOARCH) == $'go1.26.3\nlinux\namd64' ]]
(cd "$d";go build -buildvcs=false -trimpath -o "$w/gopher" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/snapshot-tagged-order\ngo 1.26.0\n' >"$w/go/go.mod"

write_fixture() {
 local kind=$1 signature expression print
 case "$kind" in
   field) signature='() (string,int)'; expression="s:=row{A:[1]byte{'A'}};return string(s.A[:]),change(s.A[:])"; print='first,second:=pair();fmt.Println(first,second)' ;;
   plain) signature='(b []byte) (string,int)'; expression='return string(b),change(b)'; print="first,second:=pair([]byte{'A'});fmt.Println(first,second)" ;;
   earlier) signature='() (int,string)'; expression="s:=row{A:[1]byte{'A'}};return change(s.A[:]),wrap(string(s.A[:]))"; print='first,second:=pair();fmt.Println(first,second)' ;;
   assertion) signature='(z int64) (int64,Code)'; expression='return 1/z,mark().(Code)'; print='first,second:=pair(0);fmt.Println(first,int64(second))' ;;
   nested-convert) signature='(z int64) (int64,error)'; expression='return 1/z,error(error(Code(logged())))'; print='first,second:=pair(0);fmt.Println(first,second!=nil)' ;;
   embedded-assertion) signature='(z int64) (int64,int64)'; expression='return 1/z,int64(mark().(Code))+5'; print='first,second:=pair(0);fmt.Println(first,second)' ;;
   embedded-convert) signature='(z int64) (int64,int64)'; expression='return 1/z,consume(error(error(Code(logged()))))+5'; print='first,second:=pair(0);fmt.Println(first,second)' ;;
   implicit-argument) signature='(z int64) (int64,int64)'; expression='return 1/z,consume(Code(logged()))'; print='first,second:=pair(0);fmt.Println(first,second)' ;;
 esac
 cat >"$w/go/main.go" <<'GO'
package main
import "fmt"
type row struct{ A [1]byte }
func change(s []byte)int{s[0]='Z';return 1}
func wrap(s string)string{return s+"!"}
type Code int64
func(c Code)Error()string{return "tagged"}
func logged()int64{fmt.Println("CALLED");return 3}
func mark()error{return Code(logged())}
func consume(e error)int64{return int64(e.(Code))}
GO
 # Keep the legacy slice witnesses independent of a selected tagged ABI.
 if [[ "$kind" == field || "$kind" == plain || "$kind" == earlier ]]; then
   sed -i '/^type Code/,$d' "$w/go/main.go"
 fi
 printf 'func pair%s{%s}\nfunc main(){%s}\n' "$signature" "$expression" "$print" >>"$w/go/main.go"
}

for kind in field plain earlier assertion nested-convert embedded-assertion embedded-convert implicit-argument;do
 write_fixture "$kind"
 (cd "$w/go";go build -buildvcs=false -o "$w/native" .)
 case "$kind" in
   field|plain|earlier)
    "$w/native" >"$w/$kind.go"
    if [[ "$kind" == earlier ]];then grep -Fxq '1 Z!' "$w/$kind.go";else grep -Fxq 'Z 1' "$w/$kind.go";fi
    reason='separate a map, pointer or slice read'
    ;;
   *)
    if "$w/native" >"$w/$kind.go" 2>&1;then exit 1;fi
    grep -Fxq 'CALLED' "$w/$kind.go"
    grep -Fq 'integer divide by zero' "$w/$kind.go"
    reason='tagged error tuple mixes calls'
    ;;
 esac
 if [[ -n "$old" && "$kind" != earlier ]]; then
   "$old" translate --source "$w/go" --package . --postprocess none --out "$w/old"
   (cd "$w/old";cargo build --quiet --offline --locked)
   case "$kind" in
    field|plain)
     "$w/old/target/debug/go2rust-output" >"$w/$kind.old"
     grep -Fxq 'A 1' "$w/$kind.old"
     ;;
    *)
     if "$w/old/target/debug/go2rust-output" >"$w/$kind.old" 2>&1;then exit 1;fi
     grep -Fq 'divide by zero' "$w/$kind.old"
     if grep -Fq 'CALLED' "$w/$kind.old";then exit 1;fi
     ;;
   esac
   printf 'Pre-fix Go/Rust mismatch: %s\n' "$kind"
   rm -rf "$w/old"
 fi
 if "$w/gopher" translate --source "$w/go" --package . --postprocess none --out "$w/reject" >"$w/$kind.log" 2>&1;then
   echo "unresolved order admitted: $kind" >&2;exit 1
 fi
 grep -Fq "$reason" "$w/$kind.log" || { cat "$w/$kind.log" >&2;exit 1; }
 test ! -e "$w/reject"
done

cat >"$w/go/main.go" <<'GO'
package main
import "fmt"
type row struct{ A [1]byte }
func change(s []byte)int{s[0]='Z';return 1}
func wrap(s string)string{fmt.Println("WRAPPED");return s+"!"}
func wrapped()(string,int){s:=row{A:[1]byte{'A'}};return wrap(string(s.A[:])),change(s.A[:])}
func header()(int,int,int){s:=row{A:[1]byte{'A'}};return len(s.A[:]),cap(s.A[:]),change(s.A[:])}
type Code int64
func(c Code)Error()string{return "tagged"}
func mark()error{fmt.Println("MARK");return Code(3)}
func plain()int64{fmt.Println("PLAIN");return 5}
func safe(z int64)(int64,int64){x:=int64(mark().(Code));return 1/z,x}
func redundant(z int64)(int64,error){x:=error(error(Code(3)));return 1/z,x}
func notEval(z int64,e error)(int64,int64,bool){
 return 1/z,int64(len([1]Code{e.(Code)}))+plain(),false && int64(mark().(Code))==3
}
func main(){
 first,second:=wrapped()
 n,c,changed:=header()
 x,v:=safe(1)
 a,b:=redundant(1)
 z,k,f:=notEval(1,nil)
 fmt.Println(first,second,n,c,changed,x,v,a,b!=nil,z,k,f)
}
GO
(cd "$w/go";go run -buildvcs=false .) >"$w/safe.go"
printf 'WRAPPED\nMARK\nPLAIN\nA! 1 1 1 1 1 3 1 true 1 6 false\n' | cmp - "$w/safe.go"
"$w/gopher" translate --source "$w/go" --package . --postprocess none --out "$w/safe"
for mode in debug release;do
 opt=()
 if [[ $mode == release ]];then opt=(--release);fi
 (cd "$w/safe";cargo build --quiet --offline --locked "${opt[@]}")
 (cd "$w/empty";env -i PATH="$w/empty" "$w/safe/target/$mode/go2rust-output") >"$w/safe.$mode"
 cmp "$w/safe.go" "$w/safe.$mode"
done
printf 'PASS: guarded snapshots and tagged tuples; wrapped reads, headers, folded/short-circuited branches and ordinary order match pinned Go in both Rust profiles\n'
