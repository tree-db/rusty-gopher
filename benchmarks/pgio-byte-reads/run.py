#!/usr/bin/env python3
import importlib.util
from pathlib import Path
here=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location('paired_generated',here.parent/'tools'/'paired_generated.py')
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,'pgio-byte-reads','upstream/jackc-pgx-pgio-e2af963','upstream/jackc-pgx-pgio-e2af963/SHA256SUMS',
 '6b5e83a8a8c3341bfafe608d8499964ac24de31ac90f583188c97cccaf2717f3',
 {'byte-1':700000,'byte-16':150000,'byte-128':16000,'byte-1024':2600,'sticky-empty':160000},
 count_calls=1024,go_flags=('-gcflags=all=-d=variablemakethreshold=0',),
 translation_flags=('--append-profile','go1.26.3-linux-amd64-v1-heap'),package='./internal/pgio',baseline=True)
