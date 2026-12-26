"""Reuse the ordinary dynamic-value comparison harness for newly authored cases."""
import importlib.util
from pathlib import Path

here=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location("shared_equality_compare",here.parent/"shared-equality-cut"/"compare.py")
mod=importlib.util.module_from_spec(spec)
spec.loader.exec_module(mod)
mod.main(here/"manifest.json",7,(b"crate::go_channel::select_ready_case(",))
