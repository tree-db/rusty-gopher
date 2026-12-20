"""Validate the isolated HTTP profile manifest/lock without Cargo."""
import argparse
import re
import tomllib
from pathlib import Path

PACKAGE={"name":"go2rust-output","version":"0.0.0","edition":"2021","rust-version":"1.93","publish":False}
PINS={"hyper":("1.12.0",{"http1","server"}),
      "hyper-util":("0.1.21",{"tokio"}),
      "tokio":("1.53.1",{"rt","net","time","sync"}),
      "socket2":("0.6.3",set())}
SOURCE="registry+https://github.com/rust-lang/crates.io-index"

def require(ok,message):
    if not ok:
        raise ValueError(message)

def manifest(path):
    d=tomllib.loads(path.read_text())
    require(set(d)=={"package","dependencies"} and d["package"]==PACKAGE,"unexpected manifest sections or package")
    require(set(d["dependencies"])==set(PINS),"unexpected direct dependencies")
    for name,(version,features) in PINS.items():
        item=d["dependencies"][name]
        require(isinstance(item,dict) and set(item)<={"version","features","default-features"},f"{name}: dependency override")
        require(item.get("version")=="="+version and item.get("default-features") is False,
                f"{name}: package version or default features changed")
        value=item.get("features",[])
        require(isinstance(value,list) and set(value)==features and len(value)==len(features),f"{name}: features changed")
    return d

def lock(path):
    d=tomllib.loads(path.read_text())
    require(set(d)=={"version","package"} and d["version"]==4,"requires a Cargo v4 lock")
    rows=d["package"]
    require(len({(p["name"],p["version"]) for p in rows})==len(rows),"duplicate locked package")
    roots=[p for p in rows if p.get("source") is None]
    require(len(roots)==1 and roots[0]["name"]==PACKAGE["name"] and roots[0]["version"]==PACKAGE["version"]
            and "checksum" not in roots[0],"unexpected local or path dependency")
    deps=roots[0].get("dependencies",[])
    require(len(deps)==len(PINS) and {v.split(" ")[0] for v in deps}==set(PINS),"lock direct set changed")
    pairs={(p["name"],p["version"]) for p in rows}
    for name,(version,_) in PINS.items():
        require((name,version) in pairs,f"missing lock pin {name}={version}")
        entry=next(v for v in deps if v.split(" ")[0]==name)
        require(entry in {name,f"{name} {version}"},f"ambiguous direct dependency {entry}")
        if entry==name:
            require(sum(p["name"]==name for p in rows)==1,f"{name}: ambiguous lock versions")
    for p in rows:
        if p is roots[0]:
            continue
        require(p.get("source")==SOURCE and re.fullmatch("[0-9a-f]{64}",p.get("checksum","")) is not None,
                f"{p['name']}: requires a canonical crates.io checksum")
    return d

if __name__=="__main__":
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument("manifest",type=Path)
    parser.add_argument("lock",type=Path,nargs="?")
    args=parser.parse_args()
    manifest(args.manifest)
    if args.lock:
        lock(args.lock)
