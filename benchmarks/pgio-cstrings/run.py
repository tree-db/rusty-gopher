#!/usr/bin/env python3
import importlib.util
from pathlib import Path
tools=Path(__file__).resolve().parent.parent/'tools'
s=importlib.util.spec_from_file_location('paired_generated',tools/'paired_generated.py')
pair=importlib.util.module_from_spec(s);s.loader.exec_module(pair)
pair.benchmark(__file__,'pgio-cstrings','upstream/jackc-pgx-pgio-e2af963','upstream/jackc-pgx-pgio-e2af963/SHA256SUMS',
    '6b5e83a8a8c3341bfafe608d8499964ac24de31ac90f583188c97cccaf2717f3',
    {'single-short':180000,'single-long':9000,'early-tail':60000,'packed-64':12000,'packed-512':1000,'missing':9000,'sticky':9000},
    count_calls=256, go_flags=('-gcflags=all=-d=variablemakethreshold=0',),translation_flags=('--append-profile','go1.26.3-linux-amd64-v1-heap'),package='./internal/pgio')
