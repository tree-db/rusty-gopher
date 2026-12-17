"""Run the order fixtures with exactly one newly owned buffer origin."""
from pathlib import Path
import re
import sys

p=Path(sys.argv[1])
mode=sys.argv[2]
assert mode in ("owned-inline", "owned-adjacent")

def rewrite(m):
    indent=m[1]
    lines=[]
    for name in m[2].split(","):
        if mode=="owned-inline":
            lines.append(f"{name}:=bytes.NewBuffer(make([]byte,0,8))")
        else:
            lines.extend((f"{name}Seed:=make([]byte,0,8)", f"{name}:=bytes.NewBuffer({name}Seed)"))
    return "".join(indent+line+"\n" for line in lines)

s,n=re.subn(r"^([ \t]+)var (src(?:,dst)?) bytes\.Buffer\n",rewrite,p.read_text(),flags=re.M)
assert n > 0
s=re.sub(r"&\b(src|dst)\b",r"\1",s)
assert not re.search(r"\bvar .* bytes\.Buffer\b",s)
assert not re.search(r"&\b(src|dst)\b",s)
assert ("bytes.NewBuffer(make(" in s)==(mode=="owned-inline")
assert ("bytes.NewBuffer(srcSeed)" in s)==(mode=="owned-adjacent")
p.write_text(s)
