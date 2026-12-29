"""Export only the Core parity reports and streams owned by this workflow."""
import argparse
from contextlib import ExitStack
import json
import os
from pathlib import Path
import re
import stat

BASELINE = Path(__file__).with_name("library_parity_baseline.json")
FILE_BYTES = 8 * 1024 * 1024
TOTAL_BYTES = 32 * 1024 * 1024
DIRECTORY = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW


def evidence_paths():
    def streams(directory, labels):
        return [directory / f"{label}.{stream}" for label in labels for stream in ("stdout", "stderr")]

    report = Path("report")
    library = report / "library"
    yield Path("parity.log")
    for name in ("scorecard.json", "scorecard.md", "consumer.json", "compiler-build.json"):
        yield report / name
    yield library / "report.json"
    yield from streams(library, ("go-env", "go-version", "go-telemetry", "rust-sysroot",
                                 "cargo-version", "rustc-version"))
    for name, row in sorted(json.loads(BASELINE.read_text())["rows"].items()):
        if re.fullmatch(r"[a-z][a-z0-9_-]*", name) is None or row["expect"].keys() - {"legacy", "typed-ir"}:
            raise ValueError(f"invalid Core library evidence path for {name!r}")
        yield from streams(library / name / "go", ("list", "test"))
        for backend in sorted(row["expect"]):
            directory = library / name / backend
            yield from streams(directory, ("translate",))
            for mode in ("debug", "release"):
                yield from streams(directory, (f"{mode}-{label}" for label in ("metadata", "resolution", "build", "run")))
                yield directory / f"{mode}-sources.d"
                if backend == "typed-ir":
                    yield directory / f"{mode}-original-tests.json"


def read_evidence(root, relative, limit):
    with ExitStack() as opened:
        parent = root
        for part in relative.parts[:-1]:
            parent = os.open(part, DIRECTORY, dir_fd=parent)
            opened.callback(os.close, parent)
        leaf = relative.name
        fd = os.open(leaf, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK, dir_fd=parent)
        with os.fdopen(fd, "rb") as stream:
            before = os.fstat(fd)
            if not stat.S_ISREG(before.st_mode):
                raise ValueError("expected a physical regular file")
            if before.st_size > limit:
                raise ValueError("evidence exceeds byte budget")
            data = stream.read(limit + 1)
            after = os.stat(leaf, dir_fd=parent, follow_symlinks=False)
            if (len(data) != before.st_size or not os.path.samestat(before, after)
                    or before.st_size != after.st_size or before.st_mtime_ns != after.st_mtime_ns):
                raise ValueError("evidence changed during export")
            return data


def collect(source, output, replay_exit):
    if output.resolve().is_relative_to(source.resolve()):
        raise ValueError("Core upload directory must be outside parity scratch")
    output.mkdir(mode=0o700)
    root = os.open(source, DIRECTORY)
    errors = []
    required = {Path("parity.log")}
    if replay_exit == 0:
        required.update((Path("report/scorecard.json"), Path("report/scorecard.md")))
    remaining = TOTAL_BYTES
    try:
        for name in evidence_paths():
            try:
                data = read_evidence(root, name, min(remaining, FILE_BYTES))
            except FileNotFoundError:
                if name in required:
                    errors.append(f"{name}: missing required Core evidence")
                continue  # A refused or interrupted run may leave only partial reports.
            except (OSError, ValueError) as exc:
                errors.append(f"{name}: {exc}")
                continue
            if name in required and not data:
                errors.append(f"{name}: empty required Core evidence")
            dest = output / name
            dest.parent.mkdir(exist_ok=True, parents=True)
            dest.write_bytes(data)
            remaining -= len(data)
    finally:
        os.close(root)
    if errors:
        raise ValueError("incomplete Core evidence export:\n" + "\n".join(errors))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--replay-exit", type=int, required=True)
    args = parser.parse_args()
    try:
        collect(args.source, args.output, args.replay_exit)
    except (OSError, ValueError) as exc:
        raise SystemExit(str(exc)) from None
