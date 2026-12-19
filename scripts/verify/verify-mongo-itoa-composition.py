import os, pathlib, statistics, subprocess, sys, tempfile, time

candidate, baseline, compiler = (pathlib.Path(p).resolve() for p in sys.argv[1:])
env = dict(os.environ, GOENV="off", GOOS="linux", GOARCH="amd64", GOAMD64="v1", CGO_ENABLED="0", GOTOOLCHAIN="local", GOWORK="off", GOPROXY="off", GOFLAGS="", GOEXPERIMENT="", GOMAXPROCS="1")
with tempfile.TemporaryDirectory(prefix="itoa-composition-") as td:
    w = pathlib.Path(td)
    def run(exe, src, package, name, expected=None):
        out = w / name
        t = time.monotonic()
        p = subprocess.run([str(exe), "translate", "--source", str(src), "--package", package, "--tests", "omit", "--postprocess", "none", "--out", str(out)], capture_output=True, env=env)
        secs = time.monotonic()-t
        if expected is None:
            if p.returncode: raise SystemExit(p.stderr)
        elif p.returncode != 2 or out.exists() or out.is_symlink() or expected not in p.stderr:
            raise SystemExit(f"Expected atomic refusal {expected!r}, got {p.returncode} {p.stderr!r}")
        return secs, out, p.stderr
    def compatible_case(lhs, rhs, package, label):
        _,a,_ = run(baseline,lhs,package,label+"-before")
        _,b,_ = run(candidate,rhs,package,label+"-after")
        files = lambda d: {p.relative_to(d): p.read_bytes() for p in d.rglob("*") if p.is_file()}
        if files(a) != files(b):
            raise SystemExit(f"{label} output changed")
    compatible_case(compiler/"upstream/ximage-fixed-e7e23ba5",compiler/"upstream/ximage-fixed-e7e23ba5","./math/fixed","existing-fixed")
    def src(name, main, additions=0):
        d = w / name
        d.mkdir()
        (d/"go.mod").write_text("module example.invalid/itoa-composition\n\ngo 1.26\n")
        (d/"main.go").write_text("package main\n"+main+"\n")
        if additions:
            (d/"arithmetic.go").write_text("package main\nfunc arithmetic(x int) int { return x" + "+x"*additions + " }\n")
        return d
    trap = 'func reach() int {fmt.Println("called"); return 1}; func main(){var x int; fmt.Println(1/x+reach());fmt.Println(pad(3))}'
    def check_pair(label, prior, after, detail):
        _,_,prev = run(baseline,prior,".",label+"-before",detail)
        _,_,new = run(candidate,after,".",label+"-after",detail)
        if new != prev:
            raise SystemExit(f"{label} diagnostic changed: {prev!r} -> {new!r}")
    pad = 'func pad(n int) string {return fmt.Sprintf("%02d",n)};'
    it = 'func itoa(n int) string {return strconv.Itoa(n)};'
    cap = 'func sized(s string)int{a:=[]byte(s);a[0]=100;return cap(a)};func main(){fmt.Println(pad(3),sized("abc"))}'
    for label,body,detail in [
            ("pad-order",trap,b"zero-padded decimal format graph mixes calls with potentially trapping operands"),
            ("pad-capacity",cap,b"unmodeled slice capacity in a graph using zero-padded decimal formatting")]:
        check_pair(label,src(label+"-input-old",'import "fmt"\n'+pad+body),src(label+"-input-new",'import ("fmt";"strconv")\n'+pad+body+"\n"+it),detail)
    plain = src("timed-plain",'import "fmt";func show(x int)string{return fmt.Sprintf("%d",x)};func main(){fmt.Println(show(1),arithmetic(1))}',800)
    itoa = src("timed-itoa",'import ("fmt";"strconv");func show(x int)string{return strconv.Itoa(x)};func main(){fmt.Println(show(1),arithmetic(1))}',800)
    ss = {"plain":[],"itoa":[]}
    rust = {}
    print("program\tadditions\tsample\tseconds")
    for i in range(3):
        for label, d in (("plain",plain),("itoa",itoa)) if i%2==0 else (("itoa",itoa),("plain",plain)):
            secs,out,_ = run(candidate,d,".",f"timed-{label}-{i}")
            print(f"{label}\t800\t{i+1}\t{secs:.6f}")
            ss[label].append(secs)
            f, = list((out/"src"/"ported").rglob("arithmetic.rs"))
            rust[label] = f.read_bytes()
        if rust["plain"] != rust["itoa"]:
            raise SystemExit("unrelated arithmetic output changed")
    p,i = (statistics.median(ss[n]) for n in ("plain","itoa"))
    if i > max(2,8*p):
        raise SystemExit(f"Itoa graph unexpectedly slow: plain={p:.6f}, Itoa={i:.6f}")
    print(f"PASS: archived fixed tree and diagnostics unchanged; 800-node median plain={p:.6f}s, Itoa={i:.6f}s")
