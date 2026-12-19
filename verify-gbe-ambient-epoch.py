#!/usr/bin/env python3
"""Historical public entry; keep the real script location for runpy/sibling loads."""
import os
import sys
from pathlib import Path

p=Path(__file__).resolve().parent/"scripts/verify/verify-gbe-ambient-epoch.py"
os.execv(sys.executable, [sys.executable, "-IB", str(p), *sys.argv[1:]])
