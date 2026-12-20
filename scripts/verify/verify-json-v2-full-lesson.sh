#!/usr/bin/env bash
# verify-json-v2-full-lesson.sh GO2RUST PINNED_GOBYEXAMPLE_CHECKOUT NEW_OUTDIR
set -eu -o pipefail
[[ $# == 3 ]] || { echo "usage: $0 GO2RUST PINNED_GOBYEXAMPLE_CHECKOUT NEW_OUTDIR" >&2; exit 2; }
cli=$(realpath "$1"); upstream=$(realpath "$2"); mkdir "$3"; w=$(realpath "$3")
mkdir "$w"/{full,witness,bounds,record-index,record-string-index,partial-unmarshal,partial-reader,typed-defer,typed-recover,argv-defer,argv-marshal,argv-alias,argv-reslice,argv-mutation,results,tools,tmp}
[[ "$(go version)" == 'go version go1.26.3 linux/amd64' && "$(rustc --version)" == 'rustc 1.93.1 '* ]]
go=$(command -v go); rust="$(rustc --print sysroot)/bin/rustc"
for tool in cc gcc as ld; do ln -s "$(command -v "$tool")" "$w/tools/$tool"; done
native=(env -i "PATH=$w/tools" "HOME=$w" "TMPDIR=$w/tmp" "LC_ALL=C.UTF-8" "GOTRACEBACK=none")
export GOENV=off GOFLAGS= GOWORK=off GOEXPERIMENT=jsonv2 GOTOOLCHAIN=local
export GOOS=linux GOARCH=amd64 GOAMD64=v1 CGO_ENABLED=0 GOPROXY=off GOSUMDB=off GOTELEMETRY=off GOMAXPROCS=2 TMPDIR="$w/tmp"
unset GOCACHEPROG GOCOMPILEDEBUG GODEBUG
git --no-replace-objects -C "$upstream" show 0383d41ee84bd75e07cd5603944af1613477f421:examples/json/json.go >"$w/full/main.go"
[[ $(sha256sum "$w/full/main.go" | cut -d' ' -f1) == 2fc7c85f636a5f22d5480a7bc36262db6891d56890ea257470a8789afdb460a7 ]]
sha256sum "$cli" >"$w/results/compiler.sha256"
"$go" version >"$w/results/go.version"
"$rust" --version >"$w/results/rust.version"
for sample in full witness bounds record-index record-string-index partial-unmarshal partial-reader argv-defer argv-marshal argv-alias argv-reslice argv-mutation; do
  printf 'module example.invalid/recorddecode\n\ngo 1.26.3\n' > "$w/$sample/go.mod"
done
python3 - "$w" <<'PY'
from pathlib import Path
import sys
w=Path(sys.argv[1])
o=(w/"full/main.go").read_text()
a=o.index("\t// Now let's look at decoding JSON data")
b=o.index("\t// We can also decode JSON into custom data types.")
s='package main\nimport ("encoding/json/v2"; "fmt"; "os")\n\nfunc main() {\n'+o[a:b]+'}\n'
literal='[]byte(`{"num":6.13,"strs":["a","b"]}`)'
assert s.count(literal)==1
s=s.replace("\tbyt := "+literal+"\n","").replace("json.Unmarshal(byt, &dat)","json.Unmarshal([]byte(os.Args[1]), &dat)")
(w/"witness/main.go").write_text(s)
# The unchanged lesson still uses index zero. Use a separate compiled source
# projection to exercise both signs without annotating or changing the lesson.
index="str1 := strs[0].(string)"
assert s.count(index)==1
(w/"bounds/main.go").write_text(s.replace(
 index, "i := len(os.Args) - 3\n\tstr1 := strs[i].(string)"))
# Exercise actual typed decode observations separately from the map adapter.
typed='''package main
import ( "encoding/json/v2"; "fmt"; "os" )
type record struct { Fruits []string; Text string }
func main() {
    r := record{}
    _ = json.Unmarshal([]byte(os.Args[1]), &r)
    fmt.Println("before")
    fmt.Println(r.Fruits[1])
    fmt.Println("after")
}
'''
(w/"record-index/main.go").write_text(typed)
(w/"record-string-index/main.go").write_text(
 typed.replace('"os"','"os"; "strings"')
      .replace('Unmarshal([]byte(os.Args[1]), &r)',
               'UnmarshalRead(strings.NewReader(os.Args[1]), &r)')
      .replace("r.Fruits[1]","r.Text[1]"))
entry="func main() {"
assert typed.count(entry)==1
(w/"typed-defer/main.go").write_text(
 typed.replace(entry,entry+'\n    defer fmt.Println("deferred")'))
(w/"typed-recover/main.go").write_text(
 typed.replace(entry,entry+'\n    defer func(){ fmt.Println(recover()) }()'))

# Observe the deliberately ignored decode error's destination state. Use the
# two admitted entry points, not a manual Rust call or an original-source edit.
partial='''package main
import ("encoding/json/v2"; "fmt"; "os")
type record struct {
    Count int `json:"count"`
    Ready bool
    Fruits []string
    Text string
}
func main() {
    r := record{}
    _ = json.Unmarshal([]byte(os.Args[1]), &r)
    fmt.Println(r)
    fmt.Println(len(r.Fruits))
    fmt.Println(r.Fruits == nil)
    fmt.Println(len(r.Text))
}
'''
(w/"partial-unmarshal/main.go").write_text(partial)
(w/"partial-reader/main.go").write_text(partial.replace('"os"','"os";"strings"').replace(
  'Unmarshal([]byte(os.Args[1]), &r)','UnmarshalRead(strings.NewReader(os.Args[1]), &r)'))
# Unlike typed-defer, this source has no decoded-field index. The only
# potential bounds failure is os.Args, and the defer is in an unused function.
unchecked=partial[:partial.index("    fmt.Println(len(r.Fruits))")]+"}\n"
(w/"argv-defer/main.go").write_text(unchecked+"\nfunc unused() { defer cleanup() }\nfunc cleanup() {}\n")
(w/"argv-marshal/main.go").write_text('''package main
import ("encoding/json/v2"; "fmt"; "os")
type record struct { Text string }
func main() {
    r := record{Text: os.Args[1]}
    b, _ := json.Marshal(&r)
    fmt.Println(string(b))
}
''')
(w/"argv-alias/main.go").write_text(partial.replace('    _ = json.Unmarshal([]byte(os.Args[1]), &r)',
  '    argv := os.Args\n    _ = json.Unmarshal([]byte(argv[1]), &r)'))
(w/"argv-reslice/main.go").write_text(partial.replace('[]byte(os.Args[1])','[]byte(os.Args[1:][0])'))
(w/"argv-mutation/main.go").write_text(partial.replace('    r := record{}',
  '    os.Args[1] = "changed"\n    r := record{}'))
for control in ("typed-defer","typed-recover"):
 (w/control/"go.mod").write_bytes((w/"record-index/go.mod").read_bytes())
PY
for sample in full witness bounds record-index record-string-index partial-unmarshal partial-reader; do
  (cd "$w/$sample" && "$go" build -p 2 -trimpath -buildvcs=false -o "$w/$sample.go-bin" .)
  "$cli" translate --source "$w/$sample" --package . --tests omit --postprocess none --out "$w/$sample.generated"
  for profile in debug release; do
    opt=(-C opt-level=0 -C debug-assertions=yes -C overflow-checks=yes)
    [[ $profile == debug ]] || opt=(-C opt-level=3 -C debug-assertions=no -C overflow-checks=no)
    "${native[@]}" "$rust" --edition 2021 -Awarnings "${opt[@]}" "$w/$sample.generated/src/main.rs" -o "$w/$sample.$profile-bin"
  done
done
# Terminal failure is not admissible in the presence of source defer/recover.
for control in typed-defer typed-recover; do
  (cd "$w/$control" && "$go" build -p 2 -trimpath -buildvcs=false -o "$w/$control.go-bin" .)
  rc=0
  "$cli" translate --source "$w/$control" --package . --tests omit --postprocess none --out "$w/$control.generated" >"$w/results/$control.refusal.stdout" 2>"$w/results/$control.refusal.stderr" || rc=$?
  [[ $rc == 2 && ! -e "$w/$control.generated" ]]
  grep -Fq 'unsupported import encoding/json/v2' "$w/results/$control.refusal.stderr"
done

# Do not silently route newly admitted JSON argv into unchecked Slice::get.
for control in argv-defer argv-marshal argv-alias argv-reslice argv-mutation; do
  (cd "$w/$control" && "$go" build -p 2 -trimpath -buildvcs=false -o "$w/$control.go-bin" .)
  "${native[@]}" "$w/$control.go-bin" '{}' >"$w/results/$control.go.valid.stdout" 2>"$w/results/$control.go.valid.stderr"
  [[ ! -s "$w/results/$control.go.valid.stderr" ]]
  rc=0
  "${native[@]}" "$w/$control.go-bin" >"$w/results/$control.go.missing.stdout" 2>"$w/results/$control.go.missing.stderr" || rc=$?
  [[ $rc == 2 && ! -s "$w/results/$control.go.missing.stdout" ]]
  rc=0
  "$cli" translate --source "$w/$control" --package . --tests omit --postprocess none --out "$w/$control.generated" >"$w/results/$control.refusal.stdout" 2>"$w/results/$control.refusal.stderr" || rc=$?
  [[ $rc == 2 && ! -e "$w/$control.generated" && ! -s "$w/results/$control.refusal.stdout" ]]
done
python3 - "$w" <<'PYARGV'
from pathlib import Path
import json,sys
w=Path(sys.argv[1])
for name in ("argv-defer","argv-marshal","argv-alias","argv-reslice","argv-mutation"):
 source=(w/name/"main.go").read_text().splitlines()
 at=next(i for i,line in enumerate(source,1) if "os.Args" in line)
 column=source[at-1].index("os.Args")+1
 if name in ("argv-defer","argv-marshal"):
  detail="JSON v2 indexed argv requires a closed decode command without defer, recover or goroutines"
 else:
  detail="JSON v2 argv requires direct len or a checked read without aliasing or mutation"
 expected={"code":"unsupported","path":"main.go","line":at,"column":column,"detail":detail}
 text=(w/"results"/f"{name}.refusal.stderr").read_text()
 assert json.loads(text)==expected,(name,text,expected)
 bounds="[0] with length 0" if name=="argv-reslice" else "[1] with length 1"
 assert (w/"results"/f"{name}.go.missing.stderr").read_text()==f"panic: runtime error: index out of range {bounds}\n"
PYARGV
for mode in go debug release; do
  "${native[@]}" "$w/full.$mode-bin" >"$w/results/full.$mode.stdout" 2>"$w/results/full.$mode.stderr"
  [[ ! -s "$w/results/full.$mode.stderr" ]]
done
rc=0
GOEXPERIMENT= "$cli" translate --source "$w/full" --package . --tests omit --postprocess none --out "$w/default.refused" >"$w/results/default.refusal.stdout" 2>"$w/results/default.refusal.stderr" || rc=$?
[[ $rc == 2 && ! -e "$w/default.refused" ]]
grep -Fq 'build constraints exclude all Go files' "$w/results/default.refusal.stderr"
python3 - "$w" <<'PY'
from pathlib import Path
import base64,json,random,subprocess,sys
w=Path(sys.argv[1]); p=w/"results"
modes=("go","debug","release")
rows=[(p/f"full.{m}.stdout").read_bytes().splitlines() for m in modes]
assert all(len(x)==15 for x in rows), rows
order={b'{"apple":5,"lettuce":7}',b'{"lettuce":7,"apple":5}'}
for i,vals in enumerate(zip(*rows)):
 assert set(vals) <= order if i in (5,13) else len(set(vals))==1,(i,vals)
# One wholly generated witness takes raw bytes from argv and executes the
# three original dynamic output statements and original panic-on-error branch.
cases=[
 b'{"num":6.13,"strs":["a","b"]}',b'{"num":9007199254740993,"strs":["a"]}',b'{"num":-0,"strs":["wow",null]}',
 b'{"num":4e-324,"strs":["a"]}',b'{"num":1e999,"tail":true}',b'null',b'{}',b'[]',b'1',b'true',b'"hello"',b'',b' ',b'{',
 b'{"num":',b'{"num":0',b'{"num":0,',b'{"num":1,"num":2}',b'{"num":1,"\\u006eum":2}',b'{"A/B~":{"X":1,"X":2}}',
 b'{"strs":[{"name":"a","name":"b"}]}',b'{"num":1,"strs":["ok",]}',b'{"num":01}',b'{"num":1e}',b'{"num":-}',b'{"num":+1}',b'{"num":1}true',
 b'{"strs":["\\uD800"]}',b'{"a":"\\z"}',b'{"a":"\xff"}',b'{["a"]:2}',b'{"x" 1}',b'{"x":true "z":9}',b'{"x":nulx}',b'{"x":trux}',b'{"x":falsx}',b'{"x":false,"y":[012]}',
 b'{"num":"x","strs":["x"]}',b'{"num":3}',b'{"num":3,"strs":[null]}',b'{"num":3,"strs":[]}',
]
r=random.Random(42)
base=b'{"num":6.13,"strs":["alpha","b"],"foo":[0,{"u":true}]}'
for _ in range(360):
 k=r.randrange(len(base)); mode=r.randrange(3)
 if mode==0: cases.append(base[:k])
 if mode==1: cases.append(base[:k]+r.choice([b'}',b':',b' ',b',',b'x',b'\xff'])+base[k+1:])
 if mode==2: cases.append(base[:k]+base[k+1:])
# Destination type takes precedence over errors inside an incompatible root.
# The two long-key cases force real 2,000-level parsing and replay both a
# truncated diagnostic pointer and the success path after unwinding frames.
deep=b'{"'+b'k'*32000+b'":'+b'['*2000
unwind=b']'*2000
cases.extend([
 b'[1e999]',b'[{"a":1,"a":2}]',b'[',b'["\\uD800"]',
 deep+b'x'+unwind+b'}',
 deep+b'0'+unwind+b',"num":1,"strs":["ok"]}',
 b'{"x":[{"nest":[0,1]},{"a/b~":"\\z"}]}',
])
payload=b'{"num":3,"strs":["ok"]}'
matrix=[("witness",(s,)) for s in cases]+[
 ("bounds", (payload,)),             # len(os.Args)-3 == -1
 ("bounds", (payload,b"unused")),    # in bounds: 0
 ("bounds", (payload,b"_",b"_")),    # nonnegative out of bounds: 1
]
# Preserve those 411 cases verbatim, then append raw wire-length boundaries
# and the independently translated record-field bounds observations.
def overflow(n):
 token=b"1"+b"0"*(n-5)+b"e999"
 assert len(token)==n
 return token
matrix.extend(("witness",(b'{"num":'+token+b'}',)) for token in
              (overflow(99),overflow(100),overflow(101),b"9"*310))
matrix.extend(("record-index",(s,)) for s in
              (b'{}',b'{"Fruits":null}',b'{"Fruits":[]}',b'{"Fruits":["one"]}',
               b'{"Fruits":["one","two"]}',b'{"Fruits":["one",null]}'))
matrix.extend(("record-string-index",(s,)) for s in
              (b'{}',b'{"Text":null}',b'{"Text":""}',b'{"Text":"x"}',
               b'{"Text":"xy"}',b'{"Text":"\xc3\xa9"}'))
# Keep all 427 earlier cases verbatim. Exercise the two Go conversion
# routes around its 800-digit workspace rather than treating every long
# mantissa as a fallback. Use printable byte payloads, not cooked floats.
def obj(number):
 return b'{"num":'+number+b',"strs":["ok"]}'
def sci(digits, exponent):
 return digits+b"e"+str(exponent).encode("ascii")
for count in (799,800,801):
 for digits in (b"1"+b"0"*(count-1),b"1"+b"0"*(count-2)+b"1",
                (b"314159265358979323846264338327950288419716939937510"*17)[:count]):
  for magnitude in (0,308,309,-323):
   matrix.append(("witness",(obj(sci(digits,magnitude-(count-1))),)))
# The exponent stops accumulating after the first value at least 10000,
# while long leading fractional zeros still change the decimal point.
for number in (
 b"0."+b"0"*10000+b"1e100010",
 b"0."+b"0"*12344+b"1E+00012345999",
 b"1"+b"0"*10000+b"e-1000099",
 b"-1"+b"0"*12344+b"e-0001234599",
):
 matrix.append(("witness",(obj(number),)))
# Exact halfway-to-the-first-subnormal, with one opposite ulp of input
# decimal resolution on either side, padded to the workspace boundary.
midpoint=5**1075
for count in (799,800,801):
 tail=count-len(str(midpoint))
 for delta in (-1,0,1):
  digits=str(midpoint*10**tail+delta).encode("ascii")
  matrix.append(("witness",(obj(sci(digits,-1075-tail)),)))
long_rng=random.Random(6731)
for i in range(144):
 count=long_rng.randrange(777,825)
 digits=bytes([long_rng.randrange(49,58)])+bytes(long_rng.randrange(48,58) for _ in range(count-1))
 if i%3==0:
  digits=digits[:1]+b"0"*(count-20)+digits[-19:]
 if i%7==0:
  before=long_rng.randrange(1,17)
  mant=b"0."+b"0"*before+digits
  point=-before
 elif i%5==0:
  point=long_rng.randrange(1,count)
  mant=digits[:point]+b"."+digits[point:]
 else:
  point=count
  mant=digits
 magnitude=long_rng.choice((-326,-324,-322,-308,-20,-1,0,1,19,306,308,309))
 if i&1: mant=b"-"+mant
 matrix.append(("witness",(obj(sci(mant,magnitude-point+1)),)))
for root in (b' []',b'\t[1e999]',b' \r\n true',b'  false ',b'\t"str"',
             b'\r\n  1e999',b'  "bad\\z"',b' \t null',
             b' \n'+obj(b'123.5'),b' \r '+obj(b'1e999')):
 matrix.append(("witness",(root,)))
# Go's typed outer map uses ReadValue for its key. Delimiter-looking keys
# must surface their inner syntax errors before the illegal key type. The
# dynamic nested map only uses ReadToken, intentionally rejecting sooner.
for raw in (
 b'{"x":]}', b'{"x": ]}', b'{"outer":{"x":]}}', b'{"outer":[{"x":]}]}',
 b'{"a/b~":{"p~q":]}}', b'{"x":}', b'{"x":[}}', b'{"x":[0}}',
 b'{"x":0]}', b' \n{"outer": {"a": 1,"x": ]}}',
 b'{[x]:2}', b'{"x":1,[x]:2}', b'{"outer":{"x":1,[x]:2}}',
 b'{"outer":[{"x":1,[x]:2}]}', b'{"outer":{[x]:2}}',
 b'{[0,]:2}', b'{"x":1,[0,]:2}', b'{"x":1,[0,}]:2}', b'{"x":1,[0,',
 b'{"x":1,[', b'{"x":1,{', b'{"x":1,[x', b'{"x":1,[0 x]:2}',
 b'{"x":1,[{"k":x}]:2}', b'{"x":1,{"k":x}:2}', b'{"x":1,{"k":]}:2}',
 b'{"x":1,{"k":1,"\\u006b":2}:2}', b'{"x":1,{x:1}:2}',
 b'{"x":1,{[0]:1}:2}', b'{"x":1,{]}:2}', b'{"x":1,[}]:2}',
 b'{"x":1,{"k":', b'{"x":1,{"k"', b'{"x":1,{"k":1,}', b'{"x":1,{"k":1',
 b'{"x":1,[{"k":1}x]:2}', b'{"x":1,[{"k":"\\z"}]:2}',
 b'{"x":1,{"a/b~":{"k":3,"k":4}}:2}',
 b'{"x":1,-', b'{"x":1,1e', b'{"x":1,1.', b'{"x":1,1e-', b'{"x":1,-x:2}',
 b'{"outer":{"x":1, -', b'{"outer":{"x":1, 1e',
 b'{"x":1,1e999:2}', b'{"x":1,[1e999]:2}', b'{"x":1,[1e]:2}',
 b'{"x":1,nu', b'{"x":1,[nu', b'{"x":1,[]:2}', b'{"x":1,[1]:2}', b'{"x":1,{}:2}',
 # Root map key consumes and validates huge nesting without recursion in Rust.
 b'{'+b'['*9999+b'0'+b']'*9999+b':1}',
 b'{'+b'['*10000+b'0'+b']'*10000+b':1}',
 b'{"x":1,'+b'{"a/b~":'*1200+b'[0,]'+b'}'*1200+b':1}',
):
 matrix.append(("witness",(raw,)))
# A missing argv element is a Go bounds panic, not an empty argument and
# not a JSON parser error. Keep prior rows, including empty/invalid strings.
for fixture in ("witness","bounds","record-index","record-string-index"):
 matrix.append((fixture,()))
for fixture in ("record-index","record-string-index"):
 for arg in (b"",b"not JSON"):
  matrix.append((fixture,(arg,)))
# The colon's offset and container pointer survive PeekKind lookahead.
# Both closers suppress the implicit comma, regardless of matching kind;
# EOF and non-closers must keep the existing separator requirement.
for raw in (
 b'{"x":0:}', b'{"x":0:]}', b'{"x":[0:]}', b'{"x":[0:}}',
 b'{"x":0:\r\n\t }', b'{"x":[0:\r\n\t ]}',
 b'{"a/b~":{"v":true: }}', b'{"a/b~":{"v":[{},[]: ]}}',
 b'{"a/b~":[{"v":{}: ]}]}', b'{"a/b~":{"v":[0: }]}',
 b'{"x":0:', b'{"x":0: ', b'{"x":[0:', b'{"x":[0: ',
 b'{"x":0: x}', b'{"x":[0: null]}', b'{"x":0:\v}', b'{"x":[0:\xc2\xa0]}',
 b'{"x":0,}', b'{"x":[0,]}',
):
 matrix.append(("witness",(raw,)))

# Hold the original 714 rows fixed. In both typed entry points, compare the
# actual partially decoded destination, its slice length and its nil state.
partial=(
 b'{"count":9,"Ready":true,"Fruits":["one",3],"Text":"never"}',
 b'{"count":9,"Ready":true,"Fruits":["one",false],"Text":"never"}',
 b'{"count":9,"Ready":true,"Fruits":["one","\\z"],"Text":"never"}',
 b'{"count":9,"Ready":true,"Fruits":["one",],"Text":"never"}',
 b'{"count":9,"Ready":true,"Fruits":["one" 2],"Text":"never"}',
 b'{"count":9,"Ready":true,"Fruits":["one"',
 b'{"count":9,"Ready":true,"Fruits":[',
 b'{"count":9,"Ready":true,"Fruits":[3],"Text":"never"}',
 b'{"count":9,"Ready":true,"Fruits":"bad","Text":"never"}',
 b'{"count":9,"Ready":true,"Fruits":null,"Text":3}',
 b'{"count":9,"Ready":true,"Fruits":[],"Text":3}',
 b'{"count":9,"Ready":true,"Fruits":["one",null],"Text":3}',
 b'{"count":9,"Ready":true,"Fruits":["one","two"],"Text":"kept","unknown":[3,]}',
 b'{"count":9,"Ready":true,"Fruits":["one","two"],"Text":"kept"} garbage',
 b'{"count":9,"Ready":true,"Fruits":["one","two"],"Text":"kept","\\u0054ext":"duplicate"}',
 b'{"Text":"kept","Fruits":["one"],"count":9223372036854775808,"Ready":true}',
 b'{"Text":"kept","Fruits":["one"],"count":01,"Ready":true}',
 b'{"Text":"kept","Fruits":["one"],"count":1.0,"Ready":true}',
 b'{"Text":"kept","Fruits":["one"],"Ready":3,"count":9}',
 b'{"Text":"kept","Fruits":["one"],"Ready":truex,"count":9}',
 b'{"Text":"kept","Fruits":["one"],"Ready":trux,"count":9}',
 b'{"Text":"kept","Fruits":["one"],"Ready":false,"count":-9}',
 b'{"count":-9,"Ready":false,"Fruits":[],"Text":"\xc3\xa9"}',
 b'{"count":9,"Fruits":["one","\xff"],"Ready":true}',
 b'{"count":9,"Fruits":["one","\\ud800"],"Ready":true}',
 b'{"count":9,"Fruits":["one",{"nested":true}],"Ready":true}',
 b'{"count":9,"Fruits":["one","two"],"Fruits":[],"Ready":true}',
 b'{"count":9,"Fruits":["one"],"Unknown":"\\z","Ready":true}',
 b'{"count":9,"Fruits":["one"],"Unknown":[{"x":0,"x":1}],"Ready":true}',
 b'{"count":9,"Fruits":["one"],"Unknown":[{"x":0,"X":1}],"Ready":true}',
 b'{"count":9,"Unknown":[{"x":0,"X":1}],"Fruits":null,"Ready":true,"Text":"\x01"}',
 b'{"count":9,"Ready":true,"Fruits":["one","two"],"Text":"kept"}',
 b'{}',
 b'null',
 b'[{"Fruits":["x"]}]',
)
for kind in ("partial-unmarshal","partial-reader"):
 for raw in partial:
  matrix.append((kind,(raw,)))

# Go's quoted-rune semantics apply to the exact malformed wire bytes, not a
# UTF-8-normalized substitute. Include non-printable, printable, raw-byte,
# RuneError, backtick, space, field-name and twelve-byte surrogate controls.
def malformed_hex(raw):
 assert 1 <= len(raw) <= 4
 return b"\\u"+raw+b"1"*(4-len(raw))
for rune in (
 0x202e, 0x200b, 0x200d, 0x2066, 0xe000, 0x10fffd, 0xfeff,
 0x00ad, 0x00a0, 0x2028, 0x0378, 0xfdd0, 0xfffd, 0x007f,
 0x0020, 0x0060, 0x00e9, 0x0301, 0x4e2d, 0x1f642,
):
 token=malformed_hex(chr(rune).encode("utf-8"))
 matrix.append(("witness",(b'{"x":"'+token+b'"}',)))
for raw in (b"\xff",b"\xe2\x80",b"\xf0\x9f",b"\t",b"\x01"):
 matrix.append(("witness",(b'{"x":"'+malformed_hex(raw)+b'"}',)))
for rune in (0x202e,0xe000,0xe9):
 token=malformed_hex(chr(rune).encode("utf-8"))
 matrix.append(("witness",(b'{"a/b~":[{"k":"\\uD800'+token+b'"}]}',)))
 matrix.append(("witness",(b'{"name'+token+b'":0}',)))
matrix.append(("witness",(b'{"num":3,"strs":["\\ud83d\\ude42"]}',)))
env={"PATH":"","GOTRACEBACK":"none","LC_ALL":"C.UTF-8"}
phrase=b"panic: json: unable to unmarshal "
chosen=b"panic: json: cannot unmarshal "
def agree(got,want):
 if got[:2]!=want[:2]:
  return False
 def stable(b):
  return chosen+b[len(phrase):] if b.startswith(phrase) else b
 return stable(got[2]) == stable(want[2])
def enc(buf): return base64.b64encode(buf).decode('ascii')
fail=[]
with (p/"matrix.raw.jsonl").open("w") as f:
 for i,(fixture,argv) in enumerate(matrix):
  obs=[]
  for m in modes:
   q=subprocess.run([str(w/f"{fixture}.{m}-bin"),*argv],env=env,capture_output=True)
   obs.append((q.returncode,q.stdout,q.stderr))
  if not argv:
   assert obs[0]==(2,b"",b"panic: runtime error: index out of range [1] with length 1\n"),obs[0]
  f.write(json.dumps({"case":i,"fixture":fixture,"argv_b64":enc(argv[0]) if argv else None,"argvs_b64":[enc(s) for s in argv],"profiles":{m:{"exit":z[0],"stdout_b64":enc(z[1]),"stderr_b64":enc(z[2])} for m,z in zip(modes,obs)}},sort_keys=True)+"\n")
  if not (agree(obs[1],obs[0]) and agree(obs[2],obs[0]) and obs[1]==obs[2]):
   fail.append((i,fixture,tuple(s[:200] for s in argv),obs))
if fail:
 for entry in fail[:12]: print(repr(entry))
 raise SystemExit(f"{len(fail)} raw mismatches")
print(f"PASS: all 15 unchanged JSON rows; {len(matrix)} runtime cases (784 prior and {len(matrix)-784} new) with native Go/Rust raw output and exit parity. Only stock map order and Go v2 two-verb wording may vary. Two terminal-scope and five unchecked argv refusals passed.")
PY
