#!/usr/bin/env bash
# Go 1.26.3 ReadAll is not equivalent to Rust read_to_end: buffer boundaries,
# returned capacity, partial bytes and error identity are observable.
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOAMD64=v1 GOFLAGS=
(cd "$d"; go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/readall\ngo 1.26.0\n' >"$w/go/go.mod"
cat >"$w/go/main.go" <<'GO'
package main
import ("errors";"fmt";"io";"strings")

type trace struct {
	size, cursor, step, readCount int
	immediate bool
	signal error
}

func (t *trace) Read(out []byte)(int,error) {
 length := len(out)
 room := cap(out)
 count := t.readCount
 fmt.Println("window",count,length,room)
 t.readCount += 1
 if count == 0 {
  // One legal zero-progress call, without inventing EOF.
  return 0,nil
 }
 remain := t.size-t.cursor
 if remain<=0 {return 0,t.signal}
 n:=length
 if n>remain {n=remain}
 if n>t.step {n=t.step}
 pos:=t.cursor
 for i:=0;i<n;i++ {out[i]=byte(pos+i*13)}
 t.cursor += n
 if t.immediate && n==remain {return n,t.signal}
 return n,nil
}

func hash(x []byte) uint64 {
 v:=uint64(1)
 for _,b:=range x {v = v*31 + uint64(b)}
 return v
}

func main(){
 fake:=errors.New("EOF")
 for _,n:=range []int{0,1,480,481,511,512,513,766,768,769,1024,4097,10000,33261,100000} {
  for k:=0;k<4;k++ {
   signal:=io.EOF
   if k>=2 {signal=fake}
   step := 99999
   if k%2==1 {step=97}
   t:=&trace{size:n,step:step,immediate:k%2==1,signal:signal}
   fmt.Println("case",n,k)
   b,e:=io.ReadAll(t)
   check:=hash(b)
   fmt.Println("received",len(b),cap(b),b==nil,e==nil,e==io.EOF,e==fake,check)
  }
 }
 fmt.Println("repeat",len(strings.Repeat(" ",2048)),strings.Repeat("\xff\x00",3),strings.Repeat("",1<<62)=="")
}
GO
(cd "$w/go"; go build -buildvcs=false -gcflags=all=-d=variablemakethreshold=0 -o "$w/go-bin" .)
"$w/go-bin" >"$w/go.out"
test "$(grep -a -c '^case' "$w/go.out")" -eq 60
grep -aq '^received 513 576 false true false false ' "$w/go.out"
grep -aq '^received 100000 106496 false false false true ' "$w/go.out"
translate() {
 "$w/rusty" translate --source "$w/go" --out "$w/$1" "${@:2}"
}
if translate wrong --postprocess none 2>"$w/wrong.log";then exit 1;fi
grep -Fq 'io.ReadAll requires the pinned append heap profile' "$w/wrong.log"
test ! -e "$w/wrong"
profile=(--append-profile go1.26.3-linux-amd64-v1-heap)
translate rust "${profile[@]}"
translate repeat "${profile[@]}"
diff -ru "$w/rust" "$w/repeat"
grep -q '3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274' "$w/rust/go2rust-readall-profile.json"
for mode in debug release;do
 flag=()
 if [[ $mode == release ]];then flag=(--release);fi
 cargo build --offline --locked --manifest-path "$w/rust/Cargo.toml" "${flag[@]}"
 (cd "$w/empty"; env -i PATH="$w/empty" "$w/rust/target/$mode/go2rust-output") >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done
for n in negative overflow; do
 case "$n" in
 negative) count='-1'; msg='strings: negative Repeat count' ;;
 overflow) count='1<<62'; msg='strings: Repeat output length overflow' ;;
 esac
 printf 'package main\nimport "strings"\nfunc main(){_=strings.Repeat("ab",%s)}\n' "$count" >"$w/go/main.go"
 (cd "$w/go"; go build -buildvcs=false -o "$w/go-bin" .)
 if "$w/go-bin" >"$w/go.trap" 2>&1;then exit 1;fi
 grep -Fq "$msg" "$w/go.trap"
 translate "$n"
 test ! -e "$w/$n/src/go_io.rs"
 cargo build --offline --locked --manifest-path "$w/$n/Cargo.toml"
 if "$w/$n/target/debug/go2rust-output" >"$w/rust.trap" 2>&1;then exit 1;fi
 grep -Fq "$msg" "$w/rust.trap"
done
echo 'PASS: 60 ReadAll cases with exact reader windows/capacities, partial bytes, same-text errors, and Repeat byte/overflow parity'
