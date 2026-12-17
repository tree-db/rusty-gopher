from pathlib import Path
import re
import sys

p=Path(sys.argv[1])
s=p.read_text()
which=sys.argv[2]
choices={
    "nested-buffer": (
      "marker:=mark(trace)\nfirst:=1/d\nsrc.WriteTo(pick(first,marker,&dst))",
      "src.WriteTo(pick(1/d,mark(trace),&dst))"),
    "nested-space": (
      "marker:=mark(trace)\nfirst:=1/d\nreturn unicode.IsSpace(pickRune(first,marker))",
      "return unicode.IsSpace(pickRune(1/d,mark(trace)))"),
    "outer-space": (
      "value:=unicode.IsSpace(pickRune(1,mark(trace)))\nfirst:=1/d\nreturn choose(first,value)",
      "return choose(1/d,unicode.IsSpace(pickRune(1,mark(trace))))"),
    "outer-buffer": (
      "n:=count(src.WriteTo(pick(1,mark(trace),&dst)))\nfirst:=1/d\nreturn chooseCount(first,n)",
      "return chooseCount(1/d,count(src.WriteTo(pick(1,mark(trace),&dst))))"),
}
old,new=choices[which]
pat=r"^[ \t]+"+r"[ \t]*\n[ \t]*".join(re.escape(line) for line in old.splitlines())
s,n=re.subn(pat,"\t"+new,s,flags=re.MULTILINE)
assert n==1,which
p.write_text(s)
