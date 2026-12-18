# Source this helper from the Go/Rust proof verifiers.
publish_rust_replay() (
    local target=$1 generated=$2 driver=$3 input=$4 expected=$5
    local parent stage='' payload
    parent=$(dirname -- "$target") || return 1
    if [[ -e $target || -L $target || ! -d $parent ]]; then
        echo 'cannot publish replay: destination exists or parent is missing' >&2
        return 1
    fi
    # Only the payload moves. The owned staging directory stays at its unique
    # name and is removed on success, copy/move failure, or a destination race.
    trap 'if [[ -n $stage ]]; then rm -rf -- "$stage"; fi' EXIT
    stage=$(mktemp -d -- "$parent/.rusty-replay.XXXXXXXX") || return 1
    payload="$stage/payload"
    mkdir -- "$payload" || return 1
    cp -a -- "$generated" "$payload/generated-rust" || return 1
    mkdir -- "$payload/generated-rust/src/bin" || return 1
    cp -- "$driver" "$payload/generated-rust/src/bin/" || return 1
    cp -- "$input" "$expected" "$payload/" || return 1
    if ! mv -nT -- "$payload" "$target" || [[ -e $payload || -L $payload || ! -d $target || -L $target ]]; then
        echo 'cannot publish replay without replacing an existing destination' >&2
        return 1
    fi
)
