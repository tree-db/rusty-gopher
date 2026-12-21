"""CLI negative controls for the alias gate and its operand-order preflight."""


def verify(binary, work, run, env):
    import json

    cases = {
        "nominal": ("type W int16; type A = W", "unsupported", "already selected plain"),
        "chain": ("type A = int16; type B = A", "unsupported", "already selected plain"),
        "generic": ("type A[T any] = int16", "unsupported", "not an alias"),
        "slice": ("type A = []int16", "unsupported", "already selected plain"),
        "pointer": ("type A = *int16", "unsupported", "already selected plain"),
        "uintptr": ("type A = uintptr", "unsupported", "already selected plain"),
        "profile": ("type A = int16", "go-alias-profile", "require materialization"),
        # Put the alias after the function. A source-order check at declaration
        # emission is too late for this Go operand/effect ordering witness.
        "order": ("type R struct{ Field int }; func Mark(b []byte) int {b[0]=7; return 1}; "
                  "func Broken(d int,b []byte) R{return R{Field:10/d+Mark(b)}}; type A = int16",
                  "unsupported", "mixes calls with potentially trapping operands"),
    }
    for name, (program, code, detail) in cases.items():
        src = work / ("control-" + name)
        src.mkdir()
        (src / "go.mod").write_text("module proof.invalid/aliasgate\n\ngo 1.26.3\n")
        (src / "shape.go").write_text("package shape\n" + program + "\n")
        dest = work / ("rejected-" + name)
        e = dict(env, GODEBUG="gotypesalias=0") if name == "profile" else env
        p = run("guard-"+name, [binary, "translate", "--source", src, "--package", ".", "--out", dest,
                                "--tests", "omit", "--postprocess", "none"], environ=e, code=2)
        d = json.loads(p.stderr)
        if dest.exists() or dest.is_symlink() or d["code"] != code or detail not in d["detail"]:
            raise SystemExit(f"{name}: wrong rejection {d}")
