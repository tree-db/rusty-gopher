"""Snapshot exact nested notices, keeping the shared generated-reader policy unchanged."""

import hashlib
import os
from pathlib import Path
import stat
from contextlib import ExitStack


def read_carried_notices(crate, pins):
    """Return only pinned notice files inside the physical frozen crate."""
    assert 0 < len(pins) <= 8
    crate = Path(crate)
    dir_flags = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
    files = {}
    for relative, expected in sorted(pins.items()):
        parts = tuple(relative)
        assert 3 < len(parts) <= 10 and parts[:2] == ("licenses", "external")
        assert all(p not in ("", ".", "..") and "/" not in p and "\\" not in p for p in parts)
        with ExitStack() as stack:
            def directory(name, parent):
                fd = os.open(name, dir_flags, dir_fd=parent)
                stack.callback(os.close, fd)
                return fd

            fd = directory(crate.parent, None)
            for p in (crate.name, *parts[:-1]):
                fd = directory(p, fd)
            flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
            with os.fdopen(os.open(parts[-1], flags, dir_fd=fd), "rb") as notice:
                before = os.fstat(notice.fileno())
                assert stat.S_ISREG(before.st_mode) and before.st_nlink == 1 and 0 < before.st_size <= 64*1024
                raw = notice.read(before.st_size + 1)
                after = os.fstat(notice.fileno())
                assert (before.st_dev, before.st_ino, before.st_size, before.st_nlink,
                        before.st_mtime_ns, before.st_ctime_ns) == (
                            after.st_dev, after.st_ino, after.st_size, after.st_nlink,
                            after.st_mtime_ns, after.st_ctime_ns)
                assert len(raw) == before.st_size and hashlib.sha256(raw).hexdigest() == expected, parts
                files[parts] = raw
    return files
