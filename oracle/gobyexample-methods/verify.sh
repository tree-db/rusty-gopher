#!/usr/bin/env bash
# No compiler build. Replays pinned original plus generated-only controls.
set -euo pipefail
[[ $# == 5 ]] || { echo 'usage: verify-local.sh OLD_COMPILER NEW_COMPILER PINNED_METHODS_GO CONTROLS NEW_OUTPUT' >&2; exit 2; }
old=$(realpath -e "$1"); new=$(realpath -e "$2"); source_file=$(realpath -e "$3"); controls=$(realpath -e "$4"); w=$5
[[ "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64' ]]
tool="$(rustc --print sysroot)/bin"
[[ "$("$tool/rustc" --version | awk '{print $2}')" = 1.93.1 ]]
printf '%s  %s\n' e45520c211458cfeca1319c01657b537f3bbe23ee6aa2dc6456257b0a9292b27 "$source_file" | sha256sum -c
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
mkdir -- "$w"; w=$(realpath -e "$w"); mkdir "$w"/{original,bin,receipts,empty}
for n in cargo rustc rustdoc; do ln -s "$tool/$n" "$w/bin/$n"; done
for n in cc gcc as ar ld; do ln -s "$(command -v "$n")" "$w/bin/$n"; done
if PATH="$w/bin" command -v go >/dev/null; then exit 2; fi
native(){ env -i HOME="$w" PATH="$w/bin" "$@"; }
cp "$source_file" "$w/original/methods.go"
printf 'module example.invalid/gobyexample/methods\n\ngo 1.26.3\n' >"$w/original/go.mod"
if "$old" translate --source "$w/original" --package . --tests omit --postprocess none --out "$w/refused-original" >"$w/receipts/old-original.log" 2>&1; then
 echo 'Old compiler already admits original' >&2; exit 2
else rc=$?; test "$rc" = 2; fi
test ! -e "$w/refused-original"
grep -F 'promoted, interface or pointer calls are not direct value-receiver calls' "$w/receipts/old-original.log"
for n in original observed nil-receiver effect-arg trap-arg outer-effect receiver-arg-order grouped-builtin dynamic-byte-capacity transitive-trap method-value promoted interface slice-field; do
  src="$controls/$n"; [[ $n != original ]] || src="$w/original"
  (cd "$src"; go build -p 1 -buildvcs=false -trimpath -o "$w/build-go" .)
  rc=0; (cd "$w/empty"; "$w/build-go") >"$w/receipts/$n-go.out" 2>"$w/receipts/$n-go.stderr" || rc=$?
  if [[ "$n" == nil-receiver ]]; then
    test "$rc" != 0
    printf 'before nil receiver\n' | cmp - "$w/receipts/$n-go.out"
    grep -F 'nil pointer dereference' "$w/receipts/$n-go.stderr" >/dev/null
  elif [[ "$n" == transitive-trap ]]; then
    test "$rc" != 0
    printf 'mutated 7\n' | cmp - "$w/receipts/$n-go.out"
    grep -F 'integer divide by zero' "$w/receipts/$n-go.stderr" >/dev/null
  else
    test "$rc" = 0
  fi
done
rm -- "$w/build-go"
printf 'area:  50\nperim: 30\narea:  50\nperim: 30\n' | cmp - "$w/receipts/original-go.out"
printf '25 35 1 3\n55 45 50 9\n' | cmp - "$w/receipts/observed-go.out"
for profile in default heap; do
  args=(); [[ "$profile" == default ]] || args+=(--append-profile go1.26.3-linux-amd64-v1-heap)
  for n in original observed nil-receiver effect-arg trap-arg outer-effect receiver-arg-order grouped-builtin dynamic-byte-capacity transitive-trap method-value promoted interface slice-field; do
    src="$controls/$n"; [[ $n != original ]] || src="$w/original"
    out="$w/$n-$profile"
    rc=0; "$new" translate --source "$src" --package . --tests omit --postprocess none "${args[@]}" --out "$out" >"$w/receipts/$n-$profile-translate.log" 2>&1 || rc=$?
    case "$n" in
    original|observed|nil-receiver)
      test "$rc" = 0
      grep -F '.with(|_g_record_value| _g_record_value.clone())' "$out"/src/ported/*.rs >/dev/null
      for cfg in debug release; do
        flags=(); [[ "$cfg" == debug ]] || flags+=(--release)
        native "$tool/cargo" build --manifest-path "$out/Cargo.toml" --locked --offline "${flags[@]}" >"$w/receipts/$n-$profile-$cfg-build.log" 2>&1
        rc=0; (cd "$w/empty"; native "$out/target/$cfg/go2rust-output") >"$w/receipts/$n-$profile-$cfg.out" 2>"$w/receipts/$n-$profile-$cfg.stderr" || rc=$?
        cmp "$w/receipts/$n-go.out" "$w/receipts/$n-$profile-$cfg.out"
        if [[ "$n" == nil-receiver ]]; then
          test "$rc" != 0
          grep -F 'nil Go pointer' "$w/receipts/$n-$profile-$cfg.stderr" >/dev/null
        else
          test "$rc" = 0
        fi
        rm -r -- "$out/target"
      done
      ;;
    *)
      test "$rc" = 2; test ! -e "$out"; test ! -L "$out"
      case "$n" in
      effect-arg|outer-effect)
        msg='separate a map, pointer or slice read from sibling calls into separate statements' ;;
      trap-arg|receiver-arg-order|transitive-trap)
        msg='implicit record value receiver mixes calls or potentially trapping operands' ;;
      grouped-builtin)
        msg='parenthesized builtin is not lowered with implicit record value receivers: len' ;;
      dynamic-byte-capacity)
        msg='dynamic string-to-byte conversion may expose unmodeled slice capacity in a graph using implicit record value receivers; use make([]byte, len(s)) and copy(dst, []byte(s)) for explicit capacity' ;;
      *) msg='' ;;
      esac
      if [[ -n "$msg" ]]; then
        python3 -I - "$w/receipts/$n-$profile-translate.log" "$msg" <<'CHECK'
import json,sys
from pathlib import Path
diag = json.loads(Path(sys.argv[1]).read_text())
assert diag["code"] == "unsupported" and diag["path"] == "main.go" and diag["detail"] == sys.argv[2], diag
CHECK
      fi
      ;;
    esac
  done
done
echo 'PASS original + alias/copy/once/nil parity in stock and heap debug/release; ten unchanged out-of-scope/competing operand shapes fail closed.'
