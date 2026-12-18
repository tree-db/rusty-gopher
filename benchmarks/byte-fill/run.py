#!/usr/bin/env python3
import importlib.util
from pathlib import Path
tools=Path(__file__).resolve().parent.parent/'tools'
spec=importlib.util.spec_from_file_location('paired_generated',tools/'paired_generated.py')
pair=importlib.util.module_from_spec(spec);spec.loader.exec_module(pair)
pair.benchmark(__file__,'parquet-fill','upstream/parquet-bytealg-v0330','upstream/parquet-bytealg-v0330/SHA256SUMS','4ed09473db446bab5f1eb053bb068441b59601044e0094929d48773f49031c51',
    {'view-0':500000,'view-1':500000,'view-8':500000,'view-128':250000,'view-4096':24000,'view-65536':3200},count_calls=512,package='./internal/bytealg',go_tags=('purego',))
