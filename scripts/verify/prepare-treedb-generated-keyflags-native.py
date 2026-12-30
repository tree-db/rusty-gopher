#!/usr/bin/env python3
"""Fresh original 597 writer and independent observer custody helpers.

Never reuses old fixture hashes as new native authority. Exact original
Go module h1 pins from previously authenticated writer source. No network
or execution in this helper. All paths refer to an owned private scratch.
"""
import hashlib,json,os,shutil,stat,sys
from pathlib import Path

PINS=[
  [
    "github.com/tree-db/go-crc32-asm",
    "v0.1.0",
    "h1:E5SDZL6X4kDosvo+zV4kLtnxV6+Uc0j47wbcfWj/1pk=",
    "h1:EpR2vvQOWOcIJAr5BhzfP6mFNkcoFwf5nE2vAKf/CQY="
  ],
  [
    "golang.org/x/sys",
    "v0.48.0",
    "h1:bbX/i/6MgT9BVLM9RT1thmxL04yeTAhbEz4SyadbXoo=",
    "h1:hNLxWAXmnKAxqDtdwIYC4bM9oQPEecfsnNMuSxOs3og="
  ],
  [
    "github.com/prince776/go-dst-kit",
    "v0.4.0",
    "h1:KIBnLBHhvc18ZRA94wG+U8QoatSJ1Tn0j//k0UZ4aJA=",
    "h1:tIPbnYTmMvBEICpHbzTam6GG5sPchDXstzGcGv+4v/c="
  ],
  [
    "github.com/tree-db/compress",
    "v1.20.5-treedb.1",
    "h1:m36eC74Ni2AR4uHFuLq174Lyhky0diSI5bmoTyjyZyo=",
    "h1:BZ2FDgwaUDxyQjvZwvruTM6jxfCukyw+XVp+5h0O1ng="
  ],
  [
    "github.com/cespare/xxhash/v2",
    "v2.3.0",
    "h1:UL815xU9SqsFlibzuggzjXhog7bL6oX9BbNZnL2UFvs=",
    "h1:VGX0DQ3Q6kWi7AoAeZDth3/j3BFtOZR5XLFGgcrjCOs="
  ],
  [
    "github.com/pierrec/lz4/v4",
    "v4.1.36-0.20261212211254-8812da3e29e4",
    "h1:L1jUHkhDNeKXLcfCnmBw3GI4JsPU+r6lIacQOlDagTA=",
    "h1:R7aiqKav9M7+k1JW19D7y7rcavDvw9Te/YTdFJyNXBs="
  ],
  [
    "github.com/tree-db/minlz",
    "v0.2.0",
    "h1:YUPFAGnMrzQOZ+uAro8sLXN+IIR53RwPngH2ERV9+Pc=",
    "h1:TMUh7YuyVaaCNSb9cPWvTVIJNiDAGIaDm81pxSnFMww="
  ],
  [
    "github.com/zeebo/xxh3",
    "v1.2.0",
    "h1:J5D9epA3pBi041LR569/d9Adg8FoKMDlRPkipmnvPBg=",
    "h1:Ixz7D6573Znr/qeF4abgw0rLO/D2WsgAjKl9Z1IwJak="
  ],
  [
    "github.com/tidwall/btree",
    "v1.8.1",
    "h1:27ehoXvm5AG/g+1VxLS1SD3vRhp/H7LuEfwNvddEdmA=",
    "h1:jBbTdUWhSZClZWoDg54VnvV7/54modSOzDN7VXftj1A="
  ],
  [
    "github.com/klauspost/cpuid/v2",
    "v2.4.2",
    "h1:xRw7IZEsAgVCp6trS/DgWbTAqpixhmywgVgBjYGg1bQ=",
    "h1:19jmZ9mjzoF//ddRSUsv0zfBTJWh3QJh9FNxZTMrGxU="
  ],
  [
    "github.com/klauspost/compress",
    "v1.20.5",
    "h1:rJj5VjH4xQxbnLphg6eqUcDxRFCw1jpMdDY9qXlrwSs=",
    "h1:LUdAzn7YLVvxLpc7y3V1m40wESHTgc1422pwwBSKYuI="
  ]
]
MISSES=(b"",b"0000",b"alpha/9999",b"zzz/missing",b"alpha/0005",b"beta/0042",b"gamma/0199")
ORIGINAL_TEST_SHA="5e24b9a8cfbaacc28778f3dc21232a6016455a22c9b45abc749d42248f2f5ae2"
def req(ok,msg):
    if not ok:raise ValueError(msg)
def sha(b):return hashlib.sha256(b).hexdigest()
def pin(b):return {"bytes":len(b),"sha256":sha(b)}
def raw(p):
    req(p.is_absolute() and p.resolve(strict=True)==p and stat.S_ISREG(p.lstat().st_mode),"noncanonical "+str(p))
    return p.read_bytes()
def write(p,b):
    req(not p.exists() and not p.is_symlink(),"different fresh output "+str(p))
    p.parent.mkdir(parents=True,exist_ok=True)
    with p.open("xb") as f:f.write(b)
def emit(p,obj):write(p,(json.dumps(obj,sort_keys=True,indent=2)+"\n").encode())
def escaped(m):return "".join("!"+c.lower() if "A"<=c<="Z" else c for c in m)
def copy_cache(r):
    original=r/"original";src=Path(os.environ["RG_KEYFLAGS_ACQUIRED_GO_CACHE"])/"cache/download";dst=r/"mod/cache/download"
    req(src.is_absolute() and src.resolve(strict=True)==src and src.is_dir(),"noncanonical acquired Go cache")
    sums={}
    for line in raw(original/"go.sum").decode().splitlines():
        a,b,c=line.split();sums[(a,b)]=c
    for path,version,module,mod in PINS:
        req(sums[(path,version)]==module and sums[(path,version+"/go.mod")]==mod,"different original go.sum pin")
    copied=0
    for path,version in sorted({(a,b.removesuffix("/go.mod")) for a,b in sums}):
        for suffix in (".mod",".info"):
            a=src/escaped(path)/"@v"/(version+suffix)
            if a.is_file():
                b=dst/escaped(path)/"@v"/(version+suffix);b.parent.mkdir(parents=True,exist_ok=True)
                shutil.copy2(a,b);copied+=1
    files={}
    for path,version,module,mod in PINS:
        for suffix in (".zip",".ziphash",".mod",".info"):
            a=src/escaped(path)/"@v"/(version+suffix);b=dst/escaped(path)/"@v"/(version+suffix)
            data=raw(a)
            if suffix==".ziphash":
                req(data.decode().strip()==module,"different existing cached module h1 "+path)
            b.parent.mkdir(parents=True,exist_ok=True);shutil.copy2(a,b)
            req(raw(b)==data,"different copied selected cache file")
            files[str(b.relative_to(r/"mod"))]=pin(data)
    emit(r/"cache-preseed.json",{"metadata_files":copied,"selected":PINS,"files":files,
        "original_go_sum":pin(raw(original/"go.sum")),"network":False})

def check_extractor(r):
    orig=raw(r/"original/readonly/readonly_test.go")
    req(len(orig)==22986 and sha(orig)==ORIGINAL_TEST_SHA,"different whole original writer source")
    got=raw(r/"original/cmd/readonly_597_native_writer/writer_test.go")
    rec=json.loads(raw(r/"writer-source.json"))
    req(rec["schema"]=="treedb-original-writer-source/v1" and rec["original_sha256"]==sha(orig)
        and rec["original_git"]==hashlib.sha1(b"blob "+str(len(orig)).encode()+b"\0"+orig).hexdigest()
        and rec["original_bytes"]==len(orig) and rec["writer_start_line"]==43 and rec["writer_end_line"]==97
        and rec["generated_test"]=="TestFreezeOriginal597" and rec["generated_bytes"]==len(got)
        and rec["generated_sha256"]==sha(got) and rec["actual_application_execution"] is False,
        "different actual original writer extraction receipt")
    def span(data,x):
        a,b=x["start"],x["end"];req(type(a)is int and type(b)is int and 0<=a<b<=len(data),"different writer span")
        return data[a:b]
    for k,h in (("original_body_prefix","original_body_prefix_sha256"),("directory_statement","directory_source_sha256"),("unchanged_writer_suffix","unchanged_writer_suffix_sha256")):
        req(sha(span(orig,rec[k]))==rec[h],"different exact original writer source interval "+k)
    req(span(orig,rec["unchanged_writer_suffix"])==span(got,rec["generated_original_suffix"]),"changed original writer suffix")
    emit(r/"writer-extraction-verified.json",{"original":pin(orig),"generated":pin(got),"receipt":pin(raw(r/"writer-source.json")),"unchanged_suffix":True})

def decode_list(data):
    s=data.decode();d=json.JSONDecoder();i=0;rows=[]
    while i<len(s):
        while i<len(s) and s[i].isspace():i+=1
        if i==len(s):break
        x,i=d.raw_decode(s,i);rows.append(x)
    return rows
def check_selection(r,kind):
    data=raw(r/(kind+".list.json"));rows=decode_list(data)
    allowed={tuple(x) for x in PINS}
    Seen=set();physical={};modules=set()
    for row in rows:
        req(not(row.get("Error") or row.get("DepsErrors") or row.get("Incomplete")),"incomplete selected module metadata")
        name=row["ImportPath"];req(name not in Seen,"duplicate actual package");Seen.add(name)
        m=row.get("Module")
        if m and not m.get("Main"):
            key=(m["Path"],m["Version"],m.get("Sum"),m.get("GoModSum"))
            req(key in allowed and not m.get("Replace"),"unowned selected module "+str(key))
            modules.add(key)
            for field in ("GoFiles","CompiledGoFiles","CgoFiles","SFiles","HFiles","CFiles","CXXFiles","SysoFiles"):
                for file in row.get(field,[]):
                    path=Path(file)
                    if not path.is_absolute():path=Path(row["Dir"])/path
                    module=Path(m["Dir"])
                    req(module in path.parents,"nonphysical selected external file")
                    actual=pin(raw(path));local=path.relative_to(module).as_posix()
                    keyfile=m["Path"]+"@"+m["Version"]+"/"+local
                    req(keyfile not in physical or physical[keyfile]==actual,"different duplicated selected source")
                    physical[keyfile]=actual
    req(rows and modules,"missing actual selected module closure")
    if kind=="writer":
        pkg="treedb.dev/cmd/readonly_597_native_writer"
        req({pkg,pkg+".test",pkg+" ["+pkg+".test]"}.issubset(Seen),"missing exact three writer roots")
    else:
        req("treedb.dev/cmd/readonly_full_probe" in Seen,"missing actual native observer")
    emit(r/(kind+".selection.json"),{"rows":len(rows),"modules":sorted(modules),"physical_selected_external":physical,"raw_list":pin(data)})

def reference_rows(data):
    lines=data.split(b"\n")
    req(len(lines)==599 and lines[0]==b"TREEDB_ORIGINAL_597_REFERENCE_V1\t597" and lines[-1]==b"","different fresh writer reference envelope")
    rows=[];prior=None
    for line in lines[1:-1]:
        f=line.split(b"\t");req(len(f)==3 and f[2]==b"0","different fresh nonnil live value ownership")
        k,v=(bytes.fromhex(x.decode("ascii")) for x in f[:2])
        req(k and k.hex().encode()==f[0] and v.hex().encode()==f[1] and (prior is None or prior<k),"different fresh canonical row")
        rows.append((k,v));prior=k
    wanted=sorted(("%s/%04d"%(prefix,i)).encode("ascii") for prefix in ("alpha","beta","gamma") for i in range(200) if ("%s/%04d"%(prefix,i)).encode("ascii") not in set(MISSES[-3:]))
    req([k for k,_ in rows]==wanted and len(rows)==597 and sum(not v for _,v in rows)==149,"different fresh key/empty roster")
    return rows
def prepare_native_observer(r):
    proof=r/"proof";data=raw(proof/"expected-reference.tsv");rows=reference_rows(data)
    lines=["package main","","// Fresh mechanically derived key-only input (no values).","var liveKeys = [...]string{"]
    lines += ["    "+json.dumps(key.decode("ascii"),ensure_ascii=True)+"," for key,_ in rows]
    source=("\n".join(lines+["}",""])).encode("ascii")
    write(r/"original/cmd/readonly_full_probe/keys.go",source)
    write(proof/"keys-only.hex",b"\n".join(k.hex().encode() for k,_ in rows)+b"\n")
    beta=[(k,v) for k,v in rows if b"beta/"<=k<b"beta0"];req(len(beta)==199,"different fresh beta range")
    expected=[]
    def row(*f):expected.append(b" ".join(f))
    def hx(v):return v.hex().encode()
    for verify in (b"true",b"false"):
        row(b"reader_open",verify,b"true")
        for k,v in rows:row(b"point",verify,hx(k),hx(v),b"true",b"true")
        for k in MISSES:row(b"miss",verify,hx(k),b"true",b"false")
        for tag,items,keys_only in ((b"forward",rows,False),(b"prefix_forward",beta,True),(b"reverse",list(reversed(rows)),False),(b"prefix_reverse",list(reversed(beta)),True)):
            for k,v in items:
                if keys_only:row(b"scan_key",verify,tag,hx(k))
                else:row(b"scan_row",verify,tag,hx(k),hx(v))
            row(b"scan_done",verify,tag,str(len(items)).encode(),b"true",b"true")
        row(b"reader_closed",verify,b"true",b"true",b"true",b"true",b"true")
    row(b"reader_done",b"true")
    body=b"\n".join(expected)+b"\n"
    req(len(expected)==4405,"different fresh independent transcript count")
    write(proof/"writer-derived-expected.stderr",body)
    emit(proof/"independent-native-expectation.json",{"reference":pin(data),"key_source":pin(source),"key_only":pin(raw(proof/"keys-only.hex")),"expected_stderr":pin(body),"rows":4405,"live":597,"empty":149,"fresh":True})
def census(db):
    out={}
    for p in sorted(db.rglob("*")):
        s=p.lstat();rel=p.relative_to(db).as_posix()
        req(not stat.S_ISLNK(s.st_mode),"fresh database symlink")
        if stat.S_ISDIR(s.st_mode):out[rel]={"kind":"dir","mode":oct(stat.S_IMODE(s.st_mode))}
        else:
            req(stat.S_ISREG(s.st_mode),"fresh database nonregular leaf")
            out[rel]={"kind":"file","mode":oct(stat.S_IMODE(s.st_mode)),**pin(raw(p))}
    return out
def freeze(r):
    db=r/"proof/database";req(db.is_dir() and not db.is_symlink(),"fresh DB absent")
    for p in db.rglob("*"):
        mode=p.lstat().st_mode;req(stat.S_ISREG(mode) or stat.S_ISDIR(mode),"unsafe fresh DB path")
        p.chmod(0o500 if stat.S_ISDIR(mode) else 0o400)
    db.chmod(0o500)
    before=census(db);req(sum(v["kind"]=="file" for v in before.values())>0,"missing actual fresh files")
    emit(r/"proof/database.before.json",before)
def verify(r):
    p=r/"proof"
    out=raw(p/"native-observer.stdout");err=raw(p/"native-observer.stderr");expect=raw(p/"writer-derived-expected.stderr")
    req(raw(p/"native-observer.status")==b"0\n" and out==b"" and err==expect and len(err.splitlines())==4405,"different actual fresh native observer transcript/status")
    req(census(p/"database")==json.loads(raw(p/"database.before.json")),"actual native reader mutated frozen fresh DB")
    emit(p/"native-observer-verified.json",{"native_stdout":pin(out),"native_stderr":pin(err),"expected":pin(expect),"rows":4405,"status":0,"actual_database_inverse":True,"fresh":True,"rust":False})
if __name__=="__main__":
    phase=sys.argv[1];r=Path(sys.argv[2]).resolve(strict=True)
    {"copy-cache":copy_cache,"check-extractor":check_extractor,"check-writer":lambda r:check_selection(r,"writer"),
     "prepare-observer":prepare_native_observer,"check-observer":lambda r:check_selection(r,"observer"),
     "freeze":freeze,"verify":verify}[phase](r)
