#!/usr/bin/env python3
"""Exercise a rustup-like launcher with a default or directory-selected rustc."""
import os
from pathlib import Path
import runpy
import tempfile

VERIFY = Path(__file__).with_name("verify-gbe-tcp-original.py")
mod = runpy.run_path(str(VERIFY))
select = mod["selected_rustc"]
run = mod["run"]
require = mod["require"]
LAUNCHER = br'''#!/bin/sh
selected="$HOME/selected-root"
if [ -r "$PWD/selected-root" ]; then selected="$PWD/selected-root"; fi
IFS= read -r root < "$selected" || exit 2
case "$*" in
  "--print sysroot") printf '%s\n' "$root" ;;
  *) exec "$root/bin/rustc" "$@" ;;
esac
'''


def main():
    actual = select()
    root_line = run(actual,"--print","sysroot")
    version = run(actual,"-V")
    require(b"rustc 1.93.1 " in version, "test requires pinned Rust 1.93.1")
    with tempfile.TemporaryDirectory(prefix="rg-rustc-selector-") as tmp:
        p = Path(tmp)
        bin_dir, home, directory, isolated, neutral = (p/x for x in
            ("launcher","default-home","directory-override","isolated-home","neutral"))
        for x in (bin_dir,home,directory,isolated,neutral):
            x.mkdir()
        proxy = bin_dir/"rustc"
        proxy.write_bytes(LAUNCHER)
        proxy.chmod(0o700)
        (home/"selected-root").write_bytes(root_line)
        launch_env = {"PATH":str(bin_dir),"HOME":str(home)}
        require("RUSTUP_TOOLCHAIN" not in launch_env,"test must exercise default discovery")
        require(run(proxy,"-V",env=launch_env,cwd=neutral)==version,"proxy could not use the valid default")
        default = select(env=launch_env,cwd=neutral)
        require(default == actual and default != proxy, "selected the default launcher instead of rustc")
        (home/"selected-root").write_bytes(b"/nonexistent-default-for-this-directory\n")
        (directory/"selected-root").write_bytes(root_line)
        override = select(env=launch_env,cwd=directory)
        require(override == actual and override != proxy, "directory selection did not return rustc")
        clean = {"PATH":"","HOME":str(isolated),"LC_ALL":"C"}
        try:
            run(proxy,"-V",env=clean,cwd=neutral)
        except ValueError:
            pass
        else:
            raise ValueError("proxy unexpectedly ran after its selector configuration was removed")
        require(run(default,"-V",env=clean)==run(override,"-V",env=clean)==version,
                "installed rustc did not run after removing the selector environment")
    print("TCP Rust locator: pinned direct binary works after default and directory proxy selection.")


if __name__ == "__main__":
    main()
