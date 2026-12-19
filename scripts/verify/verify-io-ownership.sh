#!/usr/bin/env bash
set -euo pipefail
d=$(cd "$(dirname "$0")/../.." && pwd)
w=$(mktemp -d); trap 'rm -rf "$w"' EXIT
unset CARGO_TARGET_DIR
export GOWORK=off GOPROXY=off GOTOOLCHAIN=local GOFLAGS= GOAMD64=v1
(cd "$d";go build -buildvcs=false -trimpath -o "$w/rusty" .)
mkdir "$w/go" "$w/empty"
printf 'module example.org/ioownership\ngo 1.26.0\n' >"$w/go/go.mod"
src="$w/go/main.go"
cat >"$src" <<'GO'
package main
import("fmt";"io")
type sink struct{ data []byte; at int }
func(s *sink) Write(p []byte)(int,error){
 if s==nil {return 0,io.EOF}
 n:=copy(s.data[s.at:],p)
 s.at+=n
 return n,nil
}
type relay struct{ Next io.Writer; Calls int }
func(r *relay) Write(p []byte)(int,error){
 r.Calls++
 return r.Next.Write(p)
}
type owner struct{ R relay }
func(o *owner) Write(p []byte)(int,error){return o.R.Next.Write(p)}
func makeWriter(raw []byte) io.Writer {
 // The returned interface is the only remaining owner of this slot.
 // The slot holds only a writer that was evaluated before it existed.
 s:=&sink{data:raw}
 r:=relay{Next:s}
 return &r
}
func main(){
 raw:=[]byte("------")
 w:=makeWriter(raw)
 n,err:=w.Write([]byte("AB"))
 fmt.Println("SCOPED",n,err==nil,string(raw))
 n,err=w.Write([]byte("CD"))
 fmt.Println("SAME SLOT",n,err==nil,string(raw))
 inner:=&sink{data:raw[4:]}
 // Nested constructor-only ownership and scalars stay supported.
 h:=&owner{R:relay{Next:inner}}
 var path io.Writer
 path=h
 n,err=path.Write([]byte("EF"))
 fmt.Println("NESTED",n,err==nil,string(raw))
 // Plain local value replacement is not a write into the old slot.
 detached:=relay{Next:&sink{data:raw}}
 detached=relay{Next:&sink{data:raw}}
 n,err=detached.Next.Write([]byte("xy"))
 fmt.Println("LOCAL",n,err==nil,string(raw))
 var p *sink
 path=p
 n,err=path.Write([]byte("Z"))
 fmt.Println("TYPED NIL",path==nil,n,err==io.EOF)
}
GO
native(){ (cd "$w/go";go test -buildvcs=false -count=1 .); }
translate(){ "$w/rusty" translate --source "$w/go" --out "$w/$1"; }
(cd "$w/go";go build -buildvcs=false -o "$w/go-bin" .)
"$w/go-bin" >"$w/go.out"
for row in 'SCOPED 2 true AB----' 'SAME SLOT 2 true ABCD--' 'NESTED 2 true ABCDEF' 'LOCAL 2 true xyCDEF' 'TYPED NIL false 0 true';do
 grep -Fxq "$row" "$w/go.out"
done
translate supported
translate repeat
diff -ru "$w/supported" "$w/repeat"
for mode in debug release;do
 flags=()
 if [[ $mode == release ]];then flags=(--release);fi
 cargo build --offline --locked --manifest-path "$w/supported/Cargo.toml" "${flags[@]}"
 (cd "$w/empty";env -i PATH="$w/empty" "$w/supported/target/$mode/go2rust-output") >"$w/rust.out"
 cmp "$w/go.out" "$w/rust.out"
done

check_change(){
 local caseid=$1 fn=$2
 cat >"$src" <<'GO'
package ownership
import "io"
type Writer struct{Next io.Writer; Counter int}
func(w *Writer)Write(p []byte)(int,error){return len(p),nil}
type Nested struct{Inner Writer}
func(w *Nested)Write(p []byte)(int,error){return len(p),nil}
type Reader struct{Next io.Reader}
func(r *Reader)Read(p []byte)(int,error){return 0,io.EOF}
GO
 printf 'func hold(){%s}\n' "$fn" >>"$src"
 native >"$w/go-valid" 2>&1
 if translate "$caseid" >"$w/reject" 2>&1;then exit 1;fi
 grep -Fq '"code":"unsupported"' "$w/reject"
 case "$caseid" in
   self|reader) phrase='mutable I/O interface fields require leaf-owned receivers' ;;
   *) phrase='I/O interface fields require constructor initialization' ;;
 esac
 grep -Fq "$phrase" "$w/reject" || { cat "$w/reject";exit 1; }
 test ! -e "$w/$caseid"
}
check_change self 'w:=&Writer{};w.Next=w'
check_change whole 'w:=&Writer{};*w=Writer{Next:w}'
check_change nested 'w:=&Nested{};w.Inner=Writer{Next:w}'
check_change saved 'var w Writer;p:=&w;w=Writer{Next:p}'
check_change mixed_short 'var w Writer;p:=&w;w,n:=Writer{Next:p},4;_=n'
check_change parallel 'w:=&Writer{};n:=0;w.Next,n=w,4;_=n'
check_change reader 'r:=&Reader{};r.Next=r'
echo 'PASS: returned I/O owns its receiver, nested construction and local rebinding preserve Go behavior, seven post-construction backreferences reject'
