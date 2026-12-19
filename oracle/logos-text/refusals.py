"""Run valid Go shapes that must not be admitted by this new proof."""
import os
import pathlib
import subprocess
import sys

compiler, base = map(pathlib.Path, sys.argv[1:])
template = 'package p\nfunc Cut(s string, n int) string {\n%s\n}\n'
seed = 'r := []rune(s); '
bound = 'if len(r) <= n { return s }; '
view = 'return string(r[:n])'
prefix = "string to []rune requires local contents-only"
grouped = "parenthesized builtin"
same_name = "same-name"
cases = {
    "missing-dominance": (template % (seed+view), prefix),
    "different-owner": (template % (seed+'other := []rune(s); if len(other) <= n { return s }; '+view), prefix),
    "different-bound": (template.replace('n int', 'n,k int') % (seed+bound+'return string(r[:k])'), prefix),
    "skipped-guard": (template % (seed+'if n!=0 { '+bound+' }; '+view), prefix),
    "rebind-limit": (template % (seed+bound+'n++; '+view), prefix),
    "address-limit": (template % (seed+'_ = &n; '+bound+view), prefix),
    "extend-from-capacity": (template % (seed+bound+'_ = cap(r); '+view), prefix),
    "mutation-through-alias": (template % (seed+bound+"alias := r; if len(alias)>0 {alias[0] = 'x'}; "+view), prefix),
    "escaping-alias": (template % (seed+bound+'alias := r; consume(alias); '+view) + '\nfunc consume(a []rune){}\n', prefix),
    "return-view": (template.replace(") string", ") []rune") % (seed+'if len(r)<=n { return nil }; return r[:n]'), prefix),
    "negative-wrap": (template % (seed+bound+'return string(r[:n-2])'), prefix),
    "alias-limit-declaration": (template.replace("func Cut", "type Bound = int\nfunc Cut").replace("n int", "n Bound") % (seed+bound+view), "type alias requires"),
    "named-limit": (template.replace('func Cut','type Bound int\nfunc Cut').replace('n int','n Bound') % (seed+'if len(r)<=int(n) {return s}; '+view), ""),
    "grouped-len-earlier-file": ({
        "a.go": 'package p\nfunc G(s string) int {return (len)([]byte(s))}\n',
        "z.go": 'package p\nimport "unicode/utf8"\nfunc F(s string) bool {return utf8.ValidString(s)}\n',
    }, grouped),
    "grouped-cap": ('package p\nimport "unicode/utf8"\nfunc F(s string) bool {return utf8.ValidString(s)}\nfunc G(s string) int {b:=[]byte{1,2};return ((cap))(b)}\n', grouped),
    "grouped-len-at-bound-guard": (template % (seed+'if (len)(r)<=n {return s}; '+view), grouped),
    "same-named-method": ('package p\ntype fake struct{x int}\nfunc (f fake) ValidString(v string) bool {return v=="" && f.x==0}\nfunc F(s string) bool {var f fake;return f.ValidString(s)}\n', same_name),
    "same-named-function": ('package p\nfunc ValidString(v string) bool {return v==""}\nfunc F(s string) bool {return ValidString(s)}\n', same_name),
}
for key,(src,diagnostic) in cases.items():
    root = base/("refusal-"+key)
    root.mkdir()
    (root/"go.mod").write_text("module example.invalid/refusal\ngo 1.26\n")
    for name, body in (src if isinstance(src, dict) else {"p.go": src}).items():
        (root/name).write_text(body)
    subprocess.run(["go","test","-run","^$"],cwd=root,check=True,capture_output=True)
    target = root/"out"
    before = sorted(root.iterdir())
    run = subprocess.run([str(compiler),"translate","--source",str(root),"--package",".","--out",str(target),"--tests","omit","--postprocess","none"],capture_output=True,text=True)
    if diagnostic == same_name:
        # Same-name local code must never be silently replaced by stdlib.
        assert run.returncode == 0 and target.is_dir(), (key,run.stderr)
        assert not os.path.lexists(target/"src/go_string_cursor.rs"), key
    else:
        assert run.returncode == 2 and diagnostic in run.stderr and not os.path.lexists(target), (key,run.returncode,run.stderr)
        assert sorted(root.iterdir()) == before, (key,"left partial outputs")
    print(key,"ok")
