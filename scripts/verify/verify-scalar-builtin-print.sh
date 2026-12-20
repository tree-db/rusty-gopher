#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath "${1:?CLI path required}")
scratch=$(mktemp -d)
trap 'rm -rf -- "$scratch"' EXIT
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local
[[ "$(go version)" == "go version go1.26.3 linux/amd64" ]]
[[ "$(rustc --version)" == 'rustc 1.93.1 '* ]]
root=$(go env GOROOT)
mkdir -p "$scratch"/{tools,home,hello,raw,parens,shadow,unsupported}
for f in hello raw parens shadow unsupported; do printf 'module example.invalid/scalar-print-%s\n\ngo 1.26.3\n' "$f" > "$scratch/$f/go.mod"; done
cp -- "$root/test/helloworld.go" "$scratch/hello/main.go"
printf 'c60aab2915331f83129dd28ae3bfe9f960054120b11acdf0e235a481a6141051  %s\n853ff93762a06ddbf722c4ebe9ddd66d8f63ddaea97f521c3ecc20da7c976020  %s\n' "$scratch/hello/main.go" "$root/test/helloworld.out" | sha256sum -c
(cd "$root/src"; go test -p 1 -count=1 -v -run '^Test$/^helloworld\.go$' cmd/internal/testdir) >"$scratch/official.log"
grep -Fq -- '--- PASS: Test/helloworld.go' "$scratch/official.log"
cat > "$scratch/raw/main.go" <<'GO'
package main
func f(n int) int { print("f",n); return n+1 }
func main(){
 print()
 print("A",f(1),f(2),"\xff\x00",true,int8(-7),uint16(99))
 println("line",5,"end")
 print()
}
GO
cat > "$scratch/parens/main.go" <<'GO'
package main
func note(n int) int { (print)("<",n,">"); return n+10 }
func relay(s string) string { return s+"!" }
func main() {
 print("direct/")
 (print)("single-",note(3),"/")
 ((print))((relay)("double"),note(4))
}
GO
cat > "$scratch/shadow/main.go" <<'GO'
package main
func print(n int) { println(n+11) }
func main(){ print(2); (print)(5); ((print))(6) }
GO
cat > "$scratch/unsupported/main.go" <<'GO'
package main
func main(){ print(float64(1.25)) }
GO
sys="$(rustc --print sysroot)/bin"
for x in cargo rustc rustdoc; do ln -s "$sys/$x" "$scratch/tools/$x"; done
for x in cc gcc as ar ld; do ln -s "$(command -v "$x")" "$scratch/tools/$x"; done
if PATH="$scratch/tools" command -v go >/dev/null; then exit 2; fi
for m in hello raw parens shadow; do
  (cd "$scratch/$m"; go build -p 1 -trimpath -buildvcs=false -o "$scratch/go-$m" .)
  "$scratch/go-$m" >"$scratch/$m.go.stdout" 2>"$scratch/$m.go.stderr"
  "$cli" translate --source "$scratch/$m" --package . --tests omit --postprocess none --out "$scratch/rust-$m"
  [[ ! -s "$scratch/$m.go.stdout" ]]
  if [[ "$m" == hello ]]; then cmp -- "$root/test/helloworld.out" "$scratch/hello.go.stderr"; fi
  # Generated code must build and run without its input source and without Go.
  rm -rf -- "$scratch/$m"
  for profile in debug release; do
    opt=(); [[ "$profile" != release ]] || opt=(--release)
    (cd "$scratch/rust-$m"; env -i "PATH=$scratch/tools" "HOME=$scratch/home" "CARGO_HOME=$scratch/home/cargo" CARGO_BUILD_JOBS=1 CARGO_PROFILE_DEV_DEBUG=0 CARGO_INCREMENTAL=0 RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$scratch/$m.$profile.stdout" 2>"$scratch/$m.$profile.stderr"
    cmp -- "$scratch/$m.go.stdout" "$scratch/$m.$profile.stdout"
    cmp -- "$scratch/$m.go.stderr" "$scratch/$m.$profile.stderr"
  done
done
printf 'f1f2A23\377\000true-799line 5 end\n' | cmp - "$scratch/raw.go.stderr"
printf 'direct/<3>single-13/<4>double!14' | cmp - "$scratch/parens.go.stderr"
printf '13\n16\n17\n' | cmp - "$scratch/shadow.go.stderr"
rc=0
"$cli" translate --source "$scratch/unsupported" --package . --tests omit --postprocess none --out "$scratch/unsupported-rust" >"$scratch/unsupported.log" 2>&1 || rc=$?
[[ "$rc" == 2 && ! -e "$scratch/unsupported-rust" ]]
grep -Fq 'builtin print supports exact integer, boolean and string values' "$scratch/unsupported.log"
# Only print enables the graph-wide order guard in this original side-effect shape.
mkdir -- "$scratch/order"
printf 'module example.invalid/scalar-print-order\n\ngo 1.26.3\n' >"$scratch/order/go.mod"
cat > "$scratch/order/main.go" <<'GO'
package main
func mark() int { print("7\n"); return 3 }
func bad(d int) int { return 10/d + mark() }
func main() { _ = bad(0) }
GO
(cd "$scratch/order"; go build -p 1 -trimpath -buildvcs=false -o "$scratch/go-order" .)
rc=0
GOTRACEBACK=none "$scratch/go-order" >"$scratch/order.stdout" 2>"$scratch/order.stderr" || rc=$?
[[ "$rc" == 2 && ! -s "$scratch/order.stdout" ]]
printf '7\npanic: runtime error: integer divide by zero\n' | cmp - "$scratch/order.stderr"
rc=0
"$cli" translate --source "$scratch/order" --package . --tests omit --postprocess none --out "$scratch/order-rust" >"$scratch/order.log" 2>&1 || rc=$?
[[ "$rc" == 2 && ! -e "$scratch/order-rust" ]]
grep -Fq 'operands' "$scratch/order.log"
printf 'PASS: unchanged Go testdir hello and scalar print controls matched native Go and both Rust profiles.\n'
