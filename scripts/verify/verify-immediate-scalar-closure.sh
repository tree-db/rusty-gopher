#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath -e -- "$1")
shift
nested_only=0
evidence=
while (( $# )); do
  case $1 in
    --nested-positive-only) nested_only=1; shift;;
    --evidence)
      [[ $# -ge 2 && -z "$evidence" ]]
      evidence=$(realpath -m -- "$2")
      shift 2;;
    *) printf 'unknown verifier option: %s\n' "$1" >&2; exit 2;;
  esac
done
helper=$(cd -- "$(dirname -- "$0")" && pwd -P)/verify-immediate-scalar-closure-custody.py
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
unset GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
goroot=$(go env GOROOT)
original="$goroot/test/closure1.go"
printf '%s  %s\n' '708393f8219fe46d577a9dee9bfe48f323205c03fad7e4405f0bd27dffc419cb' "$original" | sha256sum -c -
if [[ -n "$evidence" ]]; then
  mkdir -m 700 -- "$evidence"
  revision=$(git --no-replace-objects -C "$(dirname -- "$helper")" rev-parse HEAD)
  tree=$(git --no-replace-objects -C "$(dirname -- "$helper")" rev-parse 'HEAD^{tree}')
  [[ -z ${GITHUB_SHA-} || "$revision" == "${GITHUB_SHA-}" ]]
  printf 'compiler_commit=%s\ncompiler_tree=%s\ncompiler_sha256=%s\nstock_go=go1.26.3/linux/amd64/v1\nrust=1.93.1\n' \
    "$revision" "$tree" "$(sha256sum -- "$cli" | cut -d ' ' -f 1)" >"$evidence/PROVENANCE.txt"
  python3 -IB "$helper" notices "$evidence" "$goroot"
fi
keep_streams() {
  local dest=$1 record=$2 status=$3 retained=0
  python3 -IB "$helper" streams "$evidence" "$dest" "$record" "$status" "$4" "$5" || retained=$?
  if (( status != 0 )); then
    printf '%s exited %s; see its scoped evidence\n' "$record" "$status" >&2
    return "$status"
  fi
  return "$retained"
}
mkdir -- "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(command -v "$tool")" "$w/tools/$tool"; done
cases=(original live early-return addressed aggregate nested nested-live deferred trap-helper terminal-panic shadow-panic sequenced dynamic-panic trap-predicate sequenced-predicate mixed-panic)
run_cases=("${cases[@]}")
if (( nested_only )); then run_cases=(original nested nested-live); fi
for c in "${cases[@]}"; do
  mkdir -- "$w/$c"
  printf 'module example.invalid/immediate-closure\n\ngo 1.26.3\n' >"$w/$c/go.mod"
done
cp -- "$original" "$w/original/closure1.go"
cat >"$w/live/main.go" <<'EOF'
package main
func main() {
 x,y := 1,7
 func() { x,y = y,x; println(x,y) }()
 func() { x := 44; x++; println(x) }()
 y = 9
 (func() { if y > x { x += y }; println(x,y) })()
 println(x,y)
}
EOF
cat >"$w/early-return/main.go" <<'EOF'
package main
func main() { func(){ return }(); println(7) }
EOF
cat >"$w/addressed/main.go" <<'EOF'
package main
func main() { x := 1; p := &x; func(){ x++; println(x) }(); println(*p) }
EOF
cat >"$w/aggregate/main.go" <<'EOF'
package main
func main() { x := []int{1}; func(){ println(x[0]) }() }
EOF
cat >"$w/nested/main.go" <<'EOF'
package main
func main() { func(){ func(){ println(1) }() }() }
EOF
cat >"$w/nested-live/main.go" <<'EOF'
package main

func main() {
	total := 4
	shadow := 2
	func() {
		step := 3
		func() {
			shadow := 7
			func() {
				total += step
				step += shadow
				shadow++
			}()
			total *= 2
			println(shadow)
		}()
		total += step
	}()
	before := total
	total++
	steps := loopControl()
	println(before, total, shadow, steps)
}

func loopControl() int {
	hits := 0
	for i := 0; i < 2; i++ {
		func() {
			func() {
				for j := 0; j < 3; j++ {
					if j == 0 {
						continue
					}
					hits += i + j
					break
				}
			}()
		}()
		hits += 10
	}
	return hits
}
EOF
cat >"$w/deferred/main.go" <<'EOF'
package main
func main() { func(){ defer func(){ println(1) }() }() }
EOF
cat >"$w/trap-helper/main.go" <<'EOF'
package main
import "fmt"
func f() int { x := 123; func(){ fmt.Println(x) }(); return 1 }
func main(){ i := 2; s := "a"; _ = int(s[i]) + f() }
EOF
cat >"$w/terminal-panic/main.go" <<'EOF'
package main
func main(){ func(){ panic("oops") }() }
EOF
cat >"$w/dynamic-panic/main.go" <<'EOF'
package main
func main(){ msg := "oops"; func(){ panic(msg) }() }
EOF
cat >"$w/shadow-panic/main.go" <<'EOF'
package main
import "fmt"
func panic(){ fmt.Println("not builtin") }
func main(){ func(){ panic() }() }
EOF
cat >"$w/sequenced/main.go" <<'EOF'
package main
import "fmt"
func f() int { x := 123; func(){ fmt.Println(x) }(); return 1 }
func main(){ n:=f(); i := 0; s := "a"; fmt.Println(int(s[i]) + n) }
EOF
for c in trap-predicate sequenced-predicate; do
  cat >"$w/$c/main.go" <<'EOF'
package main
import ("fmt"; "sort")
func f() int { return sort.Search(3, func(i int) bool { func(){ fmt.Println(i) }(); return i >= 2 }) }
EOF
  if [[ $c == trap-predicate ]]; then
    printf 'func main(){ i:=2; s:="a"; _ = int(s[i]) + f() }\n'
  else
    printf 'func main(){ n:=f(); i:=0; s:="a"; fmt.Println(int(s[i]) + n) }\n'
  fi >>"$w/$c/main.go"
done
cat >"$w/mixed-panic/main.go" <<'EOF'
package main
func fail() { panic("bad") }
func main(){ fail(); func(){ panic("ok") }() }
EOF
for c in "${run_cases[@]}"; do
  proof=
  if [[ -n "$evidence" && ( "$c" == original || "$c" == nested || "$c" == nested-live ) ]]; then
    proof="$evidence/$c"
    mkdir -m 700 -- "$proof"
    file=main.go
    if [[ "$c" == original ]]; then file=closure1.go; fi
    python3 -IB "$helper" inputs "$proof" "$c" "$w/$c/$file" "$w/$c/go.mod"
    gb=0
    (cd "$w/$c" && go build -p 1 -o "$w/$c.go-bin" .) >"$w/$c.go-build.stdout" 2>"$w/$c.go-build.stderr" || gb=$?
    keep_streams "$proof" go-build "$gb" "$w/$c.go-build.stdout" "$w/$c.go-build.stderr"
  else
    (cd "$w/$c" && go build -p 1 -o "$w/$c.go-bin" .)
  fi
  gs=0
  GOTRACEBACK=none "$w/$c.go-bin" >"$w/$c.go.stdout" 2>"$w/$c.go.stderr" || gs=$?
  if [[ -n "$proof" ]]; then keep_streams "$proof" go-runtime "$gs" "$w/$c.go.stdout" "$w/$c.go.stderr"; fi
  case "$c" in
    trap-helper) test "$gs" = 2
                 printf '123\n' | cmp - "$w/$c.go.stdout"
                 printf 'panic: runtime error: index out of range [2] with length 1\n' | cmp - "$w/$c.go.stderr";;
    trap-predicate) test "$gs" = 2
                    printf '1\n2\n' | cmp - "$w/$c.go.stdout"
                    printf 'panic: runtime error: index out of range [2] with length 1\n' | cmp - "$w/$c.go.stderr";;
    mixed-panic) test "$gs" = 2; test ! -s "$w/$c.go.stdout"
                 printf 'panic: bad\n' | cmp - "$w/$c.go.stderr";;
    terminal-panic|dynamic-panic) test "$gs" = 2; test ! -s "$w/$c.go.stdout"
                    printf 'panic: oops\n' | cmp - "$w/$c.go.stderr";;
    *) test "$gs" = 0;;
  esac
  rm -- "$w/$c.go-bin"
  status=0
  "$cli" translate --source "$w/$c" --package . --tests omit --postprocess none --out "$w/$c.rust" >"$w/$c.translate.out" 2>"$w/$c.translate.err" || status=$?
  if [[ -n "$proof" ]]; then keep_streams "$proof" translate "$status" "$w/$c.translate.out" "$w/$c.translate.err"; fi
  if [[ $c != original && $c != live && $c != nested && $c != nested-live && $c != shadow-panic && $c != sequenced && $c != terminal-panic && $c != sequenced-predicate ]]; then
    [[ $status == 2 && ! -e $w/$c.rust ]]
    grep -q '"code":"unsupported"' "$w/$c.translate.err"
    case "$c" in
      trap-helper|trap-predicate) grep -Fq 'immediate scalar closure graph mixes calls with potentially trapping operands' "$w/$c.translate.err";;
      dynamic-panic|mixed-panic) grep -Fq 'immediate scalar closure panic requires a proved terminal lowering' "$w/$c.translate.err";;
    esac
    printf 'refused %s without a crate\n' "$c"
    continue
  fi
  if [[ $status != 0 ]]; then cat "$w/$c.translate.err" >&2; exit "$status"; fi
  [[ $c != original ]] || cmp -- "$original" "$w/$c/closure1.go"
  if [[ -n "$proof" ]]; then
    cmp -- "$w/$c/$file" "$proof/input.go.source"
    cmp -- "$w/$c/go.mod" "$proof/input.go.mod"
    python3 -IB "$helper" seal "$w/$c.rust" "$proof" "$c"
  fi
  rm -r -- "$w/$c"
  for profile in debug release; do
    args=()
    [[ $profile == debug ]] || args+=(--release)
    rust=(env -i PATH="$w/tools" HOME="$w/home" CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings)
    crate="$w/$c.rust"
    if [[ -n "$proof" ]]; then
      crate="$w/$c.$profile.sealed"
      target="$w/$c.$profile.target"
      log="$proof/$profile"
      mkdir -m 700 -- "$log"
      [[ ! -e "$target" && ! -L "$target" ]]
      python3 -IB "$helper" clone "$proof" "$crate"
      rust+=(CARGO_TARGET_DIR="$target")
    fi
    (
      cd "$crate"
      if [[ -n "$proof" ]]; then
        cs=0
        "${rust[@]}" cargo build --offline --locked "${args[@]}" --message-format=json \
          >"$w/$c.$profile.cargo.stdout" 2>"$w/$c.$profile.cargo.stderr" || cs=$?
        keep_streams "$log" cargo-build "$cs" "$w/$c.$profile.cargo.stdout" "$w/$c.$profile.cargo.stderr"
        exe=$(python3 -IB "$helper" linked "$evidence" "$proof" "$crate" "$target" "$log" "$profile" "$c")
      else
        "${rust[@]}" cargo build --offline --locked "${args[@]}" --message-format=json >"$w/artifacts.json"
        exe=$(python3 -c 'import json,sys; print(next(x["executable"] for x in map(json.loads,sys.stdin) if x.get("executable")))' <"$w/artifacts.json")
      fi
      rs=0
      "${rust[@]}" GOTRACEBACK=none "$exe" >"$w/$c.$profile.stdout" 2>"$w/$c.$profile.stderr" || rs=$?
      if [[ -n "$proof" ]]; then
        keep_streams "$log" runtime "$rs" "$w/$c.$profile.stdout" "$w/$c.$profile.stderr"
        python3 -IB "$helper" check "$proof" "$crate"
      fi
      test "$rs" = "$gs"
    )
    cmp -- "$w/$c.go.stdout" "$w/$c.$profile.stdout"
    cmp -- "$w/$c.go.stderr" "$w/$c.$profile.stderr"
    printf 'unchanged paired %s %s raw stdout and stderr pass\n' "$c" "$profile"
  done
done
printf '1\n' | cmp - "$w/nested.go.stderr"
printf '8\n24 25 2 23\n' | cmp - "$w/nested-live.go.stderr"
test ! -s "$w/nested.go.stdout"
test ! -s "$w/nested-live.go.stdout"
if (( ! nested_only )); then
  printf '7 1\n45\n16 9\n16 9\n' | cmp - "$w/live.go.stderr"
  printf 'not builtin\n' | cmp - "$w/shadow-panic.go.stdout"
  printf '123\n98\n' | cmp - "$w/sequenced.go.stdout"
  printf '1\n2\n99\n' | cmp - "$w/sequenced-predicate.go.stdout"
fi
