# The published Rust source tree is the archive input, not Cargo's default
# top-level build cache. Copy all other entries, including dotfiles and any
# nested directory named target, without changing the source checkout.
copy_dag_archive_tree() (
    local src=$1 dest=$2 entry
    mkdir -- "$dest"
    shopt -s dotglob nullglob
    for entry in "$src"/*; do
        if [[ ${entry##*/} == target && -d "$entry" && ! -L "$entry" ]]; then
            continue
        fi
        cp -a -- "$entry" "$dest/"
    done
)
