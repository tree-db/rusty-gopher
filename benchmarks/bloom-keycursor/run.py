#!/usr/bin/env python3
from pathlib import Path
import sys
sys.path.insert(0,str(Path(__file__).resolve().parents[1]/'tools'))
from paired_generated import benchmark
benchmark(__file__, 'bloom-keycursor','upstream/leveldb-bloom','upstream/leveldb-bloom/SHA256SUMS','b3a6dd718d4a5a8b00bb9fbc53455d19584d0e89d08c7482cbbaeb7fef7672f1',{'0':120000,'4':120000,'16':120000,'64':100000,'255':45000,'1024':15000},count_calls=1024,go_flags=('-gcflags=all=-d=variablemakethreshold=0',),translation_flags=('--append-profile','go1.26.3-linux-amd64-v1-heap'),package='./bloom')
