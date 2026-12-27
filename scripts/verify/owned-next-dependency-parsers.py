# Exact extracted rustc/Cargo dependency dialects from tracked qualified c9adc556.
from pathlib import Path
import os

def direct_rustc_test_sources(raw, dependency, executable, directory, *, source_root=None):
    # rustc 1.93.1 compiler/rustc_interface/src/passes.rs:
    # escape_dep_filename escapes spaces only (556-560), but each output
    # target is path.display() with no Make escaping (708-726). The fake
    # input targets are NOT link evidence. This is the direct rustc .d
    # adjacent to a Cargo artifact, not Cargo's root .d dialect.
    if (dependency.resolve(strict=True) != dependency or not dependency.is_file()
            or dependency.is_symlink()):
        raise RuntimeError("missing physical direct rustc test dependency file")
    targets = {dependency, executable}
    # Ordinary standalone tests retain their original crate containment.
    # A separately verified local dependency may use a distinct copied
    # source root while rustc relative spellings are still invocation-dir relative.
    explicit_copy=source_root is not None
    allowed=source_root if explicit_copy else directory
    if explicit_copy and (not allowed.is_absolute() or allowed.resolve(strict=True)!=allowed or not allowed.is_dir()):
        raise RuntimeError("different explicit copied direct rustc source root")
    if any(": " in str(t) or any(c in str(t) for c in "\r\n\0\t") for t in targets):
        raise RuntimeError("ambiguous direct rustc dep-info target path")
    def lexical_path(word):
        p = Path(word)
        return Path(os.path.abspath(directory / p if not p.is_absolute() else p))
    def prerequisites(text):
        words, word, i = [], [], 0
        while i < len(text):
            ch = text[i]
            if ch == "\\" and i + 1 < len(text) and text[i + 1] == " ":
                word.append(" ")
                i += 2
                continue
            if ch == " ":
                if not word:
                    raise RuntimeError("empty direct rustc prerequisite")
                words.append("".join(word))
                word = []
            elif ch in "\r\n\0\t":
                raise RuntimeError("ambiguous direct rustc prerequisite")
            else:
                word.append(ch)
            i += 1
        if not word:
            raise RuntimeError("empty direct rustc prerequisite rule")
        words.append("".join(word))
        if " ".join(w.replace(" ", "\\ ") for w in words) != text:
            raise RuntimeError("noncanonical direct rustc prerequisite dialect")
        linked = set()
        for w in words:
            lexical = lexical_path(w)
            real = lexical.resolve(strict=True)
            raw=Path(w)
            if not raw.is_absolute():raw=directory/raw
            if (real != lexical or not real.is_relative_to(allowed) or not real.is_file() or
                    (explicit_copy and raw.resolve(strict=True)!=lexical)):
                raise RuntimeError("direct rustc test dependency is not an actual generated file")
            linked.add(real)
        return linked
    rules = {}
    for line in raw.decode("utf-8", "strict").split("\n"):
        if not line or line.startswith("#"):
            continue
        lhs, sep, rhs = line.partition(": ")
        if not sep:
            continue
        target = lexical_path(lhs)
        if target not in targets:
            continue
        if explicit_copy:
            target_raw=Path(lhs)
            if not target_raw.is_absolute():target_raw=directory/target_raw
            if target_raw.resolve(strict=True)!=target or target.resolve(strict=True)!=target:
                raise RuntimeError("different actual direct rustc artifact target path")
        if target in rules:
            raise RuntimeError("multiple direct rustc rules for one actual output")
        rules[target] = prerequisites(rhs)
    # Require the rule for the actual linked artifact. Matching only
    # the dep-info name, another artifact, or a union of fake rules is not
    # sufficient. When a dep-info target is present it must agree exactly.
    sources = rules.get(executable)
    if not sources or (dependency in rules and rules[dependency] != sources):
        raise RuntimeError("missing or inconsistent actual executable rustc dependency rule")
    return sources


def cargo_dependency_words(text):
    """Cargo 1.93.1 output_depinfo escapes ASCII spaces, and only spaces."""
    words, current = [], []
    pos = 0
    while pos < len(text):
        ch = text[pos]
        pos += 1
        if ch == "\\" and pos < len(text) and text[pos] == " ":
            current.append(" ")
            pos += 1
        elif ch == " ":
            if current:
                words.append("".join(current))
                current = []
        else:
            current.append(ch)
    if current:
        words.append("".join(current))
    return words


def bound_dependency_sources(raw, dependency, executable, directory):
    # Cargo's root executable .d file is one actual rule. Its pinned
    # writer escapes ASCII spaces only. Preserve all other path bytes;
    # do not interpret comments, variables or general Make escaping.
    text = raw.decode("utf-8")
    if not text.endswith("\n"):
        raise RuntimeError("Cargo dependency receipt lacks its complete rule")
    line = text[:-1]
    if any(ch in line for ch in ("\n", "\r", "\t", "\0")):
        raise RuntimeError("unsupported path spelling in Cargo dependency receipt")
    lhs, sep, rhs = line.partition(": ")
    def lexical(word):
        path = Path(word)
        return Path(os.path.normpath(path if path.is_absolute() else directory / path))
    targets = cargo_dependency_words(lhs)
    if not sep or len(targets) != 1 or lexical(targets[0]) != lexical(executable):
        raise RuntimeError("Cargo dependency receipt lacks exact executable target")
    result = {lexical(word) for word in cargo_dependency_words(rhs)}
    if not result:
        raise RuntimeError("Cargo executable dependency rule has no prerequisites")
    return result

