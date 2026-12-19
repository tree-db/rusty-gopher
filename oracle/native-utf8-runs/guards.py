"""Pinned translator next-regression controls; all controls type-check in Go."""
from pathlib import Path
import os
import re
import subprocess
import sys

compiler, w = map(Path, sys.argv[1:])
cases = {
    "repair-grouped-earlier": (
        {"a.go": "package p\nfunc G(s string) int {return ((len))([]byte(s))}\n",
         "z.go": 'package p\nimport "strings"\nfunc F(s string) string {return strings.ToValidUTF8(s,"")}\n'},
        "parenthesized builtin",
    ),
    "boundary-grouped-earlier": (
        {"a.go": "package p\nfunc G(s string) int {b:=[]byte(s);return (cap)(b)}\n",
         "z.go": 'package p\nimport "unicode/utf8"\nfunc F(b byte) bool {return utf8.RuneStart(b)}\n'},
        "parenthesized builtin",
    ),
    "repair-mixed-trap": (
        {"p.go": 'package p\nimport "strings"\nfunc f() string {return "r"}\nfunc G(s string) string {return strings.ToValidUTF8(s[1:],f())}\n'},
        "potentially trapping operands",
    ),
    "same-named-local": (
        {"p.go": '''package p
func RuneStart(b byte) bool { return b==0 }
func ToValidUTF8(a,b string) string {return a+b}
func F(a string) string {return ToValidUTF8(a,a)}
func G(b byte) bool {return RuneStart(b)}
'''},
        None,
    ),
}
independent = {
    "repair-only": (
        'package p\nimport "strings"\nfunc Repair(s,r string) string {return strings.ToValidUTF8(s,r)}\n',
        """#[test]
fn repair_only() {
    use go2rust_output::go_string::Str;
    assert_eq!(p::g_Repair(Str::new(b"ok"), Str::new(b"unused")).bytes(), b"ok");
    assert_eq!(p::g_Repair(Str::new(b"a\\xff\\x80b"), Str::new(b"\\xff")).bytes(), b"a\\xffb");
}
""",
    ),
    "repair-shared": (
        '''package p
import ("strings"; "unicode/utf8")
func Repair(s,r string) string {return strings.ToValidUTF8(s,r)}
func Lead(s string) (rune,int) {return utf8.DecodeRuneInString(s)}
''',
        """#[test]
fn repair_shared() {
    use go2rust_output::go_string::Str;
    let input = Str::new(b"\\xff\\x80after");
    assert_eq!(p::g_Lead(input.clone()), (0xfffd, 1));
    let repaired = p::g_Repair(input, Str::new(b"\\xc2\\xa3"));
    assert_eq!(repaired.bytes(), b"\\xc2\\xa3after");
    assert_eq!(p::g_Lead(repaired), (0xa3, 2));
}
""",
    ),
    "boundary-only": (
        'package p\nimport "unicode/utf8"\nfunc Boundary(b byte) bool {return utf8.RuneStart(b)}\n',
        """#[test]
fn boundary_only() {
    for b in 0u8..=255 {
        assert_eq!(p::g_Boundary(b), !(128..192).contains(&b));
    }
}
""",
    ),
}
for name,(files,diagnostic) in cases.items():
    p=w/name
    p.mkdir()
    (p/"go.mod").write_text("module example.invalid/probe\ngo 1.26.0\n")
    for fname,src in files.items():
        (p/fname).write_text(src)
    subprocess.run(["go","test","-mod=readonly","-run","^$"],cwd=p,check=True,capture_output=True)
    out=p/"generated"
    initial=set(p.iterdir())
    r=subprocess.run([compiler,"translate","--source",p,"--package",".","--tests","omit","--postprocess","none","--out",out],capture_output=True,text=True)
    if diagnostic is None:
        assert r.returncode==0 and out.is_dir(),(name,r.stderr)
        assert not os.path.lexists(out/"src/go_string_cursor.rs"),name
    else:
        assert r.returncode==2 and diagnostic in r.stderr,(name,r.returncode,r.stderr)
        assert not os.path.lexists(out) and set(p.iterdir())==initial,name
    print(name,"ok")


for name, (src, test) in independent.items():
    p=w/name
    p.mkdir()
    (p/"go.mod").write_text("module example.invalid/probe\ngo 1.26.0\n")
    (p/"p.go").write_text(src)
    subprocess.run(["go","test","-mod=readonly","-run","^$"],cwd=p,check=True,capture_output=True)
    out=p/name
    r=subprocess.run([compiler,"translate","--source",p,"--package",".","--tests","omit",
                      "--postprocess","none","--out",out],capture_output=True,text=True)
    assert r.returncode==0,(name,r.stderr)
    runtime=(out/"src/go_string.rs").read_text()
    cursor=(out/"src/go_string_cursor.rs").read_text()
    shared=name=="repair-shared"
    layout="pub struct Str(Rc<Vec<u8>>, usize, usize);" if shared else "pub struct Str(Rc<Vec<u8>>);"
    assert layout in runtime,name
    assert runtime.count("fn from_vec(")==(0 if name=="boundary-only" else 1),name
    assert ("fn to_valid_utf8(" in cursor)==(name!="boundary-only"),name
    assert ("fn decode_first(" in cursor)==shared,name
    assert ("fn rune_start_byte(" in cursor)==(name=="boundary-only"),name
    if name=="boundary-only":
        assert "use crate::go_string::Str;" not in cursor,name
    manifest=(out/"src/lib.rs").read_text()
    groups=re.findall(r"pub mod (p_[a-f0-9]+);",manifest)
    assert len(groups)==1,(name,groups)
    tests=out/"tests"
    tests.mkdir()
    (tests/"activation.rs").write_text("use go2rust_output::"+groups[0]+" as p;\n"+test)
    print(name,"expected shared string layout" if shared else "unchanged base string layout")
