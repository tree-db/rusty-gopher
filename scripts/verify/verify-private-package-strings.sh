#!/usr/bin/env bash
set -euo pipefail
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1
cli=$(realpath "$1")
mkdir -- "$2"; report=$(realpath "$2")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir "$w/go"
cat >"$w/go/go.mod" <<'GO'
module example.com/private-package-strings
go 1.26.3
GO
cat >"$w/go/main.go" <<'GO'
package main
var got, want string
func payload() string { want = "inside"; got = "temporary"; return "raw\xff" }
func appendRaw(s string) { got += "\x00" + s }
func local(got string) string { got += "!"; return got }
func mark() string { want = "ordered"; return "safe" }
func choose(n int, tag string) string { if n == 4 { return tag }; return "unexpected" }
func main() {
	println(got == "", want == "")
	got = payload()
	appendRaw("end")
	println(got)
	localText := local("shadow")
	println(want, localText)
	values := []int{9, 4}
	idx := 1
	item := values[idx]
	tag := mark()
	got = choose(item, tag)
	println(got, want)
}
GO
(cd "$w/go"; go build -o "$w/native" .)
"$w/native" >"$report/go.stdout" 2>"$report/go.stderr"
test ! -s "$report/go.stdout"
printf 'true true\nraw\377\000end\ninside shadow!\nsafe ordered\n' | cmp - "$report/go.stderr"
"$cli" translate --source "$w/go" --package . --tests omit --out "$w/rust"
grep -F 'static _rg_init_global_g_got:' "$w/rust/src/ported/main.rs"
grep -F 'static _rg_init_global_g_want:' "$w/rust/src/ported/main.rs"
tools="$w/tools"; home="$w/home"; mkdir "$tools" "$home"
sys="$(rustc --print sysroot)/bin"
[[ "$("$sys/rustc" --version)" == 'rustc 1.93.1 '* ]]
for tool in cargo rustc rustdoc; do ln -s "$sys/$tool" "$tools/$tool"; done
for tool in cc gcc as ar ld; do ln -s "$(command -v "$tool")" "$tools/$tool"; done
if PATH="$tools" command -v go >/dev/null; then exit 2; fi
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$w/rust"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/rust-$profile.stdout" 2>"$report/rust-$profile.stderr"
  cmp -- "$report/go.stdout" "$report/rust-$profile.stdout"
  cmp -- "$report/go.stderr" "$report/rust-$profile.stderr"
done
cp "$w/go/main.go" "$w/positive.go"
for probe in compound-call slot-address packed-order; do
  python3 -IB - "$w/positive.go" "$w/go/main.go" "$probe" <<'PY'
import sys
from pathlib import Path
base, out, mode = sys.argv[1:]
text = Path(base).read_text()
if mode == 'packed-order':
    split = 'item := values[idx]\n\ttag := mark()\n\tgot = choose(item, tag)'
    assert text.count(split) == 1
    Path(out).write_text(text.replace(split, 'got = choose(values[idx], mark())'))
    raise SystemExit(0)
needle = 'got += "\\x00" + s'
assert text.count(needle) == 1
if mode == 'compound-call':
    text = text.replace(needle, 'got += suffix(s)')
    text += '\nfunc suffix(s string) string { return "\\x00" + s }\n'
else:
    text = text.replace(needle, 'p := &got; *p += "\\x00" + s')
Path(out).write_text(text)
PY
  (cd "$w/go"; go build -o "$w/native" .)
  "$w/native" >"$report/$probe.go.stdout" 2>"$report/$probe.go.stderr"
  cmp -- "$report/go.stdout" "$report/$probe.go.stdout"
  cmp -- "$report/go.stderr" "$report/$probe.go.stderr"
  status=0
  "$cli" translate --source "$w/go" --package . --tests omit --out "$w/fail-$probe" >"$report/$probe.stdout" 2>"$report/$probe.stderr" || status=$?
  [[ "$status" == 2 && ! -e "$w/fail-$probe" ]]
  if [[ "$probe" == packed-order ]]; then
    # The existing storage-order preflight runs before the native fence.
    grep -F 'separate a map, pointer or slice read from sibling calls into separate statements' "$report/$probe.stderr"
  fi
done

# Keep this probe free of print/println and formatting imports: those
# activate older whole-graph checks and would mask the private-string gate.
guards="$w/guards"; mkdir "$guards"
cp "$w/go/go.mod" "$guards/go.mod"
cat >"$guards/main.go" <<'GO'
package main
var label string
func count(raw string) int { return len([]byte(raw)) }
func storedCount(raw string) int { local := []byte(raw); return len(local) }
func main() {
	label = "a\xff\x00"
	if count(label) != 3 || storedCount(label) != 3 { panic("string guard control mismatch") }
}
GO
(cd "$guards"; go build -o "$w/guards-go" .)
"$w/guards-go" >"$report/guards-go.stdout" 2>"$report/guards-go.stderr"
"$cli" translate --source "$guards" --package . --tests omit --out "$w/guards-rust"
for profile in debug release; do
  opt=(); [[ "$profile" != release ]] || opt=(--release)
  (cd "$w/guards-rust"; timeout 90s env -i "PATH=$tools" "HOME=$home" "CARGO_HOME=$home/cargo" CARGO_BUILD_JOBS=1 CARGO_NET_OFFLINE=true RUSTFLAGS=-Awarnings cargo run --offline --locked --quiet "${opt[@]}") >"$report/guards-$profile.stdout" 2>"$report/guards-$profile.stderr"
  cmp -- "$report/guards-go.stdout" "$report/guards-$profile.stdout"
  cmp -- "$report/guards-go.stderr" "$report/guards-$profile.stderr"
done
cp "$guards/main.go" "$w/guards-positive.go"
for probe in capacity-escape stored-alias parenthesized-builtin; do
  python3 -IB - "$w/guards-positive.go" "$guards/main.go" "$probe" <<'PY'
import sys
from pathlib import Path
source, path, probe = sys.argv[1:]
text = Path(source).read_text()
old = 'len([]byte(raw))'
assert text.count(old) == 1
if probe == 'capacity-escape':
    text = text.replace(old, 'len(detach(raw))') + '\nfunc detach(raw string) []byte { return []byte(raw) }\n'
elif probe == 'stored-alias':
    assert text.count('return len(local)') == 1
    text = text.replace('return len(local)', 'alias := local; return len(alias)')
else:
    text = text.replace(old, '(len)(raw)')
Path(path).write_text(text)
PY
  (cd "$guards"; go build -o "$w/guards-probe-go" .)
  "$w/guards-probe-go" >"$report/$probe.go.stdout" 2>"$report/$probe.go.stderr"
  cmp -- "$report/guards-go.stdout" "$report/$probe.go.stdout"
  cmp -- "$report/guards-go.stderr" "$report/$probe.go.stderr"
  status=0
  "$cli" translate --source "$guards" --package . --tests omit --out "$w/rejected-$probe" >"$report/$probe.stdout" 2>"$report/$probe.stderr" || status=$?
  [[ "$status" == 2 && ! -e "$w/rejected-$probe" ]]
  if [[ "$probe" == capacity-escape || "$probe" == stored-alias ]]; then
    grep -F 'dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using private package string slots' "$report/$probe.stderr"
  else
    grep -F 'parenthesized builtin is not lowered with private package string slots: len' "$report/$probe.stderr"
  fi
done
