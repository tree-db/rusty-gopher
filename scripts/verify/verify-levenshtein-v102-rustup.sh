#!/usr/bin/env bash
# Optional portability regression: rustup proxies, toolchain installed
# under the caller's HOME, no RUSTUP_HOME, no RUSTUP_TOOLCHAIN or install.
# Usage: [LEVEN_COMPILER=/path] ./verify-levenshtein-v102-rustup.sh [old-compiler]
set -euo pipefail
d=$(cd -- "$(dirname -- "$0")/../.." && pwd -P)
toolchain=1.93.1-x86_64-unknown-linux-gnu
sys=$(rustc --print sysroot)
proxy=$(realpath -e -- "$(command -v rustup)")
w=$(mktemp -d); trap 'rm -rf -- "$w"' EXIT
mkdir -p "$w/home/.rustup/toolchains" "$w/proxies"
ln -s "$sys" "$w/home/.rustup/toolchains/$toolchain"
ln -s "$proxy" "$w/proxies/rustc"
printf 'version = "12"\nprofile = "minimal"\ndefault_toolchain = "%s"\n' "$toolchain" >"$w/home/.rustup/settings.toml"
(
 unset RUSTUP_HOME RUSTUP_TOOLCHAIN
 export HOME="$w/home" PATH="$w/proxies:$PATH"
 test "$(rustc --version | awk '{print $2}')" = '1.93.1'
 "$d/scripts/verify/verify-levenshtein-v102.sh" "$@"
)
