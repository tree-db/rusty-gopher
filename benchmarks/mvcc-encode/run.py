from pathlib import Path
import importlib.util
p=Path(__file__).resolve().parent.parent/'tools/paired_generated.py'
sp=importlib.util.spec_from_file_location('paired',p);m=importlib.util.module_from_spec(sp);sp.loader.exec_module(m)
m.benchmark(__file__,'mvcc-encode','upstream/treedb-mvcc','oracle/mvcc-units/SHA256SUMS','8a6ecceadcf3f7d02e42dbdda955be41beae6be286dae7612c47f9bc02be95f2',{'prefix-spare':350000,'prefix-grow':140000,'spare-0':180000,'spare-8':120000,'spare-64':18000,'grow-8':80000,'zero-err':140000},count_calls=4096,go_flags=('-gcflags=all=-d=variablemakethreshold=0',),translation_flags=('--append-profile','go1.26.3-linux-amd64-v1-heap'),package='./internal/mvcckey')
