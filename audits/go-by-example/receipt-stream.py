"""Read a fixed archived transcript and verify the claimed digest."""
import hashlib
from pathlib import Path


def read_verified_stream(stem, suffix, receipt):
    path = Path(f"{stem}.{suffix}")
    if path.resolve() != path.absolute() or not path.is_file():
        raise ValueError(f"{path}: missing or unsafe archived transcript")
    raw = path.read_bytes()
    if hashlib.sha256(raw).hexdigest() != receipt[suffix + "_sha256"]:
        raise ValueError(f"{path}: transcript digest mismatch")
    return raw
