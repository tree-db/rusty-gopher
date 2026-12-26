#!/usr/bin/env python3
"""Verify declared compiler origin against two real, independently built revisions."""
from pathlib import Path
import runpy
import tempfile

PROOF = runpy.run_path(str(Path(__file__).with_name("verify-gbe-tcp-original.py")))
checkout_revision = PROOF["checkout_revision"]
prepare_compiler = PROOF["prepare_compiler"]
run = PROOF["run"]
go_profile = PROOF["go_profile"]
require = PROOF["require"]
sha = PROOF["sha"]


def main():
    with tempfile.TemporaryDirectory(prefix="tcp-provenance-") as tmp:
        root = Path(tmp)
        repo = root/"checkout"
        repo.mkdir()
        template = root/"empty-git-template"
        template.mkdir()
        run("git", "init", "-q", "--template", template, cwd=repo)
        run("git", "config", "user.email", "test@example.invalid", cwd=repo)
        run("git", "config", "user.name", "TCP proof control", cwd=repo)
        (repo/"go.mod").write_text("module example.invalid/compiler-control\n\ngo 1.23\n")
        (repo/".gitignore").write_text("ignored.go\n")
        entry = repo/"main.go"
        env = go_profile()
        for tag in ("old", "current"):
            entry.write_text('package main\nimport "fmt"\nfunc main(){fmt.Println("' + tag + '")}\n')
            run("git", "add", ".", cwd=repo)
            run("git", "-c", "commit.gpgsign=false", "commit", "-qm", tag, cwd=repo)
            if tag == "old":
                previous = checkout_revision(repo)
                build = root/"old"; build.mkdir()
                old, old_meta = prepare_compiler(repo, previous, None, None, build, env)
                require(run(old) == b"old\n", "old executable did not come from the old revision")
        current = checkout_revision(repo)
        require(current != previous, "control must have a different commit and tree")
        entry.write_text("not valid Go (dirty tracked file)\n")
        (repo/"ignored.go").write_text("not valid Go (ignored file)\n")
        require(run("git", "check-ignore", "ignored.go", cwd=repo) == b"ignored.go\n",
                "invalid untracked Go file is not ignored")
        staged = root/"current"; staged.mkdir()
        actual, built = prepare_compiler(repo, current, None, None, staged, env)
        require(run(actual) == b"current\n" and built["compiler_sha256"] == sha(actual) and
                built["compiler_commit"] == current[0] and built["compiler_tree"] == current[1],
                "fresh build did not use the committed snapshot")
        supplied = root/"supplied"; supplied.mkdir()
        external, claimed = prepare_compiler(repo, current, old, old_meta["compiler_sha256"], supplied, env)
        require(run(external) == b"old\n" and claimed == {"compiler_origin": "external-digest-only",
                "compiler_sha256": old_meta["compiler_sha256"]} and
                claimed["compiler_sha256"] != built["compiler_sha256"],
                "external compiler falsely inherited the verifier checkout revision")
        bad = root/"wrong-digest"; bad.mkdir()
        try:
            prepare_compiler(repo, current, old, built["compiler_sha256"], bad, env)
        except ValueError as err:
            require(str(err) == "wrong exact compiler binary", "unexpected wrong-digest refusal")
        else:
            raise ValueError("external compiler accepted somebody else's digest")
    print("TCP compiler provenance: two real revisions distinguished; dirty checkout ignored; wrong digest refused.")


if __name__ == "__main__":
    main()
