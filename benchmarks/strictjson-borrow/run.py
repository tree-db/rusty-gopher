#!/usr/bin/env python3
import importlib.util
from pathlib import Path
d=Path(__file__).resolve().parent.parent/'tools'
s=importlib.util.spec_from_file_location('paired_generated',d/'paired_generated.py');pair=importlib.util.module_from_spec(s);s.loader.exec_module(pair)
pair.benchmark(__file__,'strictjson-borrow','upstream/strictjson','benchmarks/strictjson-borrow/SHA256SUMS','c6da27418e0c45cddd04ddd1cdb4f57af3d2fa6f90e4ed6dc8e82e82e85668c8',
    {'small':180000,'plain8k':8000,'escapes':12000,'surrogate':8500,'syntax-early':40000,'utf8-early':150000,'utf8-late':40000},count_calls=512)
