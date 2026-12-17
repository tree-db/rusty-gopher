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
    "outer-local-write": (
      "value:=countInt(src.Write(markBytes(trace)))\nfirst:=1/d\nreturn chooseInt(first,value)",
      "return chooseInt(1/d,countInt(src.Write(markBytes(trace))))"),
    "outer-local-read": (
      "value:=countInt(src.Read(markBytes(trace)))\nfirst:=1/d\nreturn chooseInt(first,value)",
      "return chooseInt(1/d,countInt(src.Read(markBytes(trace))))"),
    "outer-local-read-byte": (
      "value:=joinInt(byteAsInt(src.ReadByte()),mark(trace))\nfirst:=1/d\nreturn chooseInt(first,value)",
      "return chooseInt(1/d,joinInt(byteAsInt(src.ReadByte()),mark(trace)))"),
    "outer-local-string": (
      "value:=textAndMark(src.String(),mark(trace))\nfirst:=1/d\nreturn chooseInt(first,value)",
      "return chooseInt(1/d,textAndMark(src.String(),mark(trace)))"),
}
address_functions = {
    "address-addressed": "OuterAddressed",
    "address-aliased": "OuterAliased",
    "address-rebound": "OuterRebound",
    "address-passed": "passedWrite",
    "address-writer": "OuterWriter",
    "address-reader": "OuterReader",
    "address-readfull": "OuterReadFull",
}
if which in address_functions:
    start=s.index("func "+address_functions[which]+"(")
    end=s.index("\n}", start)
    body,n=re.subn(r"\tvalue:=([^\n]+)\n\tfirst:=1/d\n\treturn chooseInt\(first,value\)",
                   r"\treturn chooseInt(1/d,\1)", s[start:end])
    assert n==1, which
    p.write_text(s[:start]+body+s[end:])
    sys.exit()
old,new=choices[which]
pat=r"^[ \t]+"+r"[ \t]*\n[ \t]*".join(re.escape(line) for line in old.splitlines())
s,n=re.subn(pat,"\t"+new,s,flags=re.MULTILINE)
assert n==1,which
p.write_text(s)
