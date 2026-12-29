#!/usr/bin/env python3
"""Replay the pinned original-test differential using readable Rust layout."""
from pathlib import Path
from runpy import run_path


def main():
    # Reuse the receipt checker's exact-byte loader. The private namespace
    # leaves the ordinary command and all historical receipts unchanged.
    loader = Path(__file__).with_name("verify-typed-ir-stock-noop-receipt.py")
    author = run_path(str(loader))["existing_author"]()
    successful = author["successful"]

    def readable(label, args, directory, env, proof):
        if label == "translate":
            if args[1:4] != ["translate", "--backend", "typed-ir"] or args[args.index("--tests") + 1] != "unit":
                raise RuntimeError("readable replay requires a typed-IR unit translation")
            args = [*args, "--rust-layout", "readable"]
        return successful(label, args, directory, env, proof)

    author["successful"] = readable
    author["main"]()


if __name__ == "__main__":
    main()
