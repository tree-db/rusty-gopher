"""Archive only tutorial result ledgers and raw output streams, even on partial runs."""
import argparse
from pathlib import Path
import re
import shutil

STREAMS = {f"{p}.{s}" for p in ("go", "debug", "release") for s in ("stdout", "stderr")}


def collect(profile, source, dest):
    dest.mkdir(parents=True, exist_ok=True)
    source = source.resolve()

    def copy(p, to):
        # Explicit allowlist: no build directories, binaries, caches, or
        # symlink traversal even when an interrupted replay left partial files.
        if p.is_file() and p.resolve() == p:
            to.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(p, to)
            return True
        return False

    if profile == "all":
        source = source/"replay-default"
        expected = ("admission.jsonl", "native.jsonl")
    elif profile == "behavior":
        expected = ("behavior.jsonl",)
        for p in sorted((source/"transcripts").glob("*/*")):
            slug = p.parent.name
            if re.fullmatch(r"[a-z0-9-]+", slug) and re.fullmatch(r"(go|debug|release)\.[01]\.(stdout|stderr)", p.name):
                copy(p, dest/"transcripts"/slug/p.name)
    else:
        expected = ("results.jsonl", "summary.json")
        for p in sorted((source/"transcripts").glob("*/*")):
            slug = p.parent.name
            if re.fullmatch(r"[a-z0-9-]+", slug) and p.name in STREAMS:
                copy(p, dest/"transcripts"/slug/p.name)
    copied = [name for name in expected if copy(source/name, dest/name)]
    if len(copied) != len(expected):
        raise ValueError(f"{profile}: incomplete result set (preserved {copied}); see original replay status")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("profile", choices=("all", "default", "heap", "behavior"))
    parser.add_argument("source", type=Path)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    collect(args.profile, args.source, args.destination)
