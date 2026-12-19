#!/usr/bin/env bash
# Future qualification with provenance-checked baseline/candidate compilers.
# Does not build either compiler. Compiles only the tiny native control apps.
set -euo pipefail
[[ "$#" == 5 ]]
before=$(realpath -e -- "$1")
after=$(realpath -e -- "$2")
controls=$(realpath -e -- "$3")
scratch=$4
pin=$(realpath -e -- "$5")
mkdir -- "$scratch"
scratch=$(realpath -e -- "$scratch")
mkdir "$scratch/bin" "$scratch/results" "$scratch/tmp"
for n in cc gcc as ar ld; do
  ln -s "$(command -v "$n")" "$scratch/bin/$n"
done
if PATH="$scratch/bin" command -v go >/dev/null; then exit 2; fi
test "$(go version | awk '{print $3,$4}')" = 'go1.26.3 linux/amd64'
test "$("$pin" --version | awk '{print $2}')" = 1.93.1
export GOENV=off GOWORK=off GOFLAGS= GOEXPERIMENT= GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOMAXPROCS=1 GOTOOLCHAIN=local GOTELEMETRY=off
for n in ordered panic; do
  (cd "$controls/$n"; go build -p 1 -trimpath -buildvcs=false -o "$scratch/$n-go" .)
done
"$scratch/ordered-go" > "$scratch/results/ordered-go"
printf 'left right true 0 21\nowned true 0 213 9\naccent 0 true 2134\n' | cmp - "$scratch/results/ordered-go"
if "$scratch/panic-go" > "$scratch/results/panic-go" 2>"$scratch/results/panic-go.stderr"; then
  echo 'The original Go panic control unexpectedly returned' >&2; exit 1
fi
printf 'right first\n' | cmp - "$scratch/results/panic-go"
grep -F 'index out of range' "$scratch/results/panic-go.stderr" >/dev/null
rust() {
  env -i HOME="$scratch" TMPDIR="$scratch/tmp" PATH="$scratch/bin" "$pin" --edition=2021 -Awarnings "$@"
}
native() { env -i HOME="$scratch" PATH="$scratch/bin" "$@"; }
for abi in default heap; do
  args=()
  [[ "$abi" != heap ]] || args+=(--append-profile go1.26.3-linux-amd64-v1-heap)
  for lane in before after; do
    compiler=$before; [[ "$lane" != after ]] || compiler=$after
    for n in ordered panic; do
      crate="$scratch/$abi-$lane-$n"
      "$compiler" translate --source "$controls/$n" --package . --tests omit --postprocess none "${args[@]}" --out "$crate"
      src="$crate/src/ported/main.rs"
      test -f "$src"
      want=3; [[ "$n" != panic ]] || want=1
      if [[ "$lane" == before ]]; then
        test "$(grep -Fc '..Default::default()' "$src")" = "$want"
      else
        if grep -Fq '..Default::default()' "$src"; then echo "unexpected whole struct default" >&2; exit 1; fi
        if [[ "$n" == panic ]]; then
          test "$(grep -Fc 'g_Count: Default::default()' "$src")" = 1
        else
          test "$(grep -Fc 'g_Count: Default::default()' "$src")" = 2
          test "$(grep -Fc 'u_5ac3a9726f: Default::default()' "$src")" = 1
        fi
      fi
      for opt in 0 3; do
        dest="$scratch/results/$abi-$lane-$n-O$opt"
        extern=()
        if [[ -f "$crate/src/lib.rs" ]]; then
          rust -C "opt-level=$opt" --crate-type rlib --crate-name go2rust_output "$crate/src/lib.rs" -o "$scratch/libgo2rust_output.rlib"
          extern=(--extern "go2rust_output=$scratch/libgo2rust_output.rlib")
        fi
        rust -C "opt-level=$opt" --crate-name keyed_control "${extern[@]}" "$crate/src/main.rs" -o "$scratch/native-control"
        if [[ "$n" == panic ]]; then
          if native "$scratch/native-control" > "$dest" 2> "$dest.stderr"; then
            echo 'Native panic control unexpectedly returned' >&2; exit 1
          fi
          grep -F 'index out of range' "$dest.stderr" >/dev/null
        else
          native "$scratch/native-control" > "$dest"
        fi
        cmp "$scratch/results/$n-go" "$dest"
        rm -- "$scratch/native-control"
        if [[ -f "$scratch/libgo2rust_output.rlib" ]]; then rm -- "$scratch/libgo2rust_output.rlib"; fi
      done
    done
    for family in fallback fallback-alias fallback-array; do
      fallback="$scratch/$abi-$lane-$family"
      rc=0
      "$compiler" translate --source "$controls/$family" --package . --tests omit --postprocess none "${args[@]}" --out "$fallback" > "$fallback.log" 2>&1 || rc=$?
      # All three separate fallback programs are known admitted by the
      # exact #181 compiler. An accidental refusal cannot make this test pass.
      if [[ "$rc" != 0 || ! -d "$fallback" ]]; then cat "$fallback.log" >&2; exit 1; fi
      printf '%d\n' "$rc" > "$fallback.status"
    done
  done
  for family in fallback fallback-alias fallback-array; do
    cmp "$scratch/$abi-before-$family.status" "$scratch/$abi-after-$family.status"
    cmp "$scratch/$abi-before-$family.log" "$scratch/$abi-after-$family.log"
    if [[ -d "$scratch/$abi-before-$family" ]]; then
      diff -ru "$scratch/$abi-before-$family" "$scratch/$abi-after-$family"
    fi
  done
done
echo 'Exact explicit field order 21, omitted nil/zero, alias write-through, prior output before panic, both ABIs/debug/release and exact fallback outputs'
