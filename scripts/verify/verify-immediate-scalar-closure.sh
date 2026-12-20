#!/usr/bin/env bash
set -euo pipefail
cli=$(realpath -e -- "$1")
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
unset GOCOMPILEDEBUG RUSTFLAGS CARGO_ENCODED_RUSTFLAGS
[[ $(go version) == 'go version go1.26.3 linux/amd64' ]]
[[ $(rustc --version) == 'rustc 1.93.1 '* ]]
w=$(mktemp -d)
trap 'rm -rf -- "$w"' EXIT
original=$(go env GOROOT)/test/closure1.go
printf '%s  %s\n' '708393f8219fe46d577a9dee9bfe48f323205c03fad7e4405f0bd27dffc419cb' "$original" | sha256sum -c -
mkdir -- "$w/tools" "$w/home"
sys=$(rustc --print sysroot)/bin
for tool in cargo rustc rustdoc; do ln -s -- "$sys/$tool" "$w/tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s -- "$(command -v "$tool")" "$w/tools/$tool"; done
for c in original live early-return addressed aggregate nested deferred; do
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
cat >"$w/deferred/main.go" <<'EOF'
package main
func main() { func(){ defer func(){ println(1) }() }() }
EOF
for c in original live early-return addressed aggregate nested deferred; do
  (cd "$w/$c" && go build -p 1 -o "$w/$c.go-bin" .)
  "$w/$c.go-bin" >"$w/$c.go.stdout" 2>"$w/$c.go.stderr"
  rm -- "$w/$c.go-bin"
  status=0
  "$cli" translate --source "$w/$c" --package . --tests omit --postprocess none --out "$w/$c.rust" >"$w/$c.translate.out" 2>"$w/$c.translate.err" || status=$?
  if [[ $c != original && $c != live ]]; then
    [[ $status == 2 && ! -e $w/$c.rust ]]
    grep -q '"code":"unsupported"' "$w/$c.translate.err"
    printf 'refused %s without a crate\n' "$c"
    continue
  fi
  if [[ $status != 0 ]]; then cat "$w/$c.translate.err" >&2; exit "$status"; fi
  [[ $c != original ]] || cmp -- "$original" "$w/$c/closure1.go"
  rm -r -- "$w/$c"
  for profile in debug release; do
    args=()
    [[ $profile == debug ]] || args+=(--release)
    rust=(env -i PATH="$w/tools" HOME="$w/home" CARGO_INCREMENTAL=0 CARGO_PROFILE_DEV_DEBUG=0 RUSTFLAGS=-Awarnings)
    (
      cd "$w/$c.rust"
      "${rust[@]}" cargo build --offline --locked "${args[@]}" --message-format=json >"$w/artifacts.json"
      exe=$(python3 -c 'import json,sys; print(next(x["executable"] for x in map(json.loads,sys.stdin) if x.get("executable")))' <"$w/artifacts.json")
      "${rust[@]}" "$exe" >"$w/$c.$profile.stdout" 2>"$w/$c.$profile.stderr"
    )
    cmp -- "$w/$c.go.stdout" "$w/$c.$profile.stdout"
    cmp -- "$w/$c.go.stderr" "$w/$c.$profile.stderr"
    printf 'unchanged paired %s %s raw stdout and stderr pass\n' "$c" "$profile"
  done
done
printf '7 1\n45\n16 9\n16 9\n' | cmp - "$w/live.go.stderr"
