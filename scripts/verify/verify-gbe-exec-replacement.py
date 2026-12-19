#!/usr/bin/env python3
"""Local finite Linux replay; OLD NEW PINNED_GOBYEXAMPLE FRESH. All executables are trusted."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess as sp
import sys

OLD, NEW, UP, OUT = map(lambda x: Path(x).resolve(), sys.argv[1:])
if len(sys.argv) != 5 or OUT.exists():
    sys.exit("Usage: verify-gbe-exec-replacement.py OLD NEW PINNED_GOBYEXAMPLE FRESH")
OUT.mkdir(mode=0o700, parents=True)
def run(argv, cwd=None, env=None, ok=True):
    r=sp.run(list(map(str,argv)),cwd=cwd,env=env,stdout=sp.PIPE,stderr=sp.PIPE,timeout=45)
    if ok and r.returncode: raise RuntimeError((argv,r.returncode,r.stdout[-1200:],r.stderr[-2000:]))
    return r
def sha(b): return hashlib.sha256(b).hexdigest()
def note(s): print(s,flush=True)
def demand(ok,msg):
    if not ok: raise RuntimeError(msg)
UPFILE=UP/"examples/execing-processes/execing-processes.go"
source=UPFILE.read_bytes()
demand(sha(source)=="bf68541d4768c22da37c06286f3bfdf6dc3bf38f6e1b5dd69e6d9c9da1209a6f","wrong Go source")
demand(run(["git","-C",UP,"rev-parse","HEAD"]).stdout.strip()==b"0383d41ee84bd75e07cd5603944af1613477f421","wrong upstream revision")
demand(b"go1.26.3 linux/amd64" in run(["go","version"]).stdout,"wrong Go toolchain")
demand(b"rustc 1.93.1 " in run(["rustc","-V"]).stdout,"wrong Rust toolchain")
demand(os.uname().sysname=="Linux" and os.uname().machine=="x86_64","wrong host")
native=OUT/"rust-only-path";native.mkdir()
for name in ("cargo","rustc","rustdoc","cc","gcc","as","ld","ar"):
    f=shutil.which(name)
    if f: (native/name).symlink_to(f)
ne=dict(os.environ,PATH=str(native),CARGO_HOME=str(OUT/"cargo"),CARGO_TARGET_DIR=str(OUT/"target"),
        CARGO_INCREMENTAL="0",CARGO_PROFILE_DEV_DEBUG="0",CARGO_NET_OFFLINE="true")
demand(shutil.which("go",path=ne["PATH"]) is None,"Go leaked into native tool path")
simple=r'''package main
import ( envpkg "os"; search "os/exec"; sc "syscall" )
func main() {
    environ := envpkg.Environ()
    values := []string{"my argv[0]", "raw\xff", "", "\n", "name with spaces"}
    path, e := search.LookPath("probe"+"-tool")
    if nil != e { panic(e) }
    failed := sc.Exec(path, values, environ)
    if failed != nil { panic(failed) }
}
'''.encode()
module=b"module example.invalid/gbe-exec-replay\n\ngo 1.26.3\n"
def source_dir(name,data,filename="main.go",mod=module):
    d=OUT/name;d.mkdir()
    (d/filename).write_bytes(data);(d/"go.mod").write_bytes(mod)
    return d
def translate(exe,d,dest,extra=()):
    return run([exe,"translate","--source",d,"--package",".","--tests","omit","--postprocess","none",*extra,"--out",dest],ok=False)
original=source_dir("upstream",source,"execing-processes.go")
r=translate(OLD,original,OUT/"before")
demand(r.returncode!=0 and not (OUT/"before").exists() and b"unsupported import os" in r.stderr+r.stdout,(r.returncode,r.stderr,r.stdout))
note("Before: unchanged upstream refused with unsupported import os; no output crate.")
def builds(d,label):
    go=OUT/("go-"+label)
    run(["go","build","-buildvcs=false","-o",go,"."],cwd=d)
    dest=OUT/("generated-"+label)
    r=translate(NEW,d,dest)
    demand(r.returncode==0,(label,r.stderr,r.stdout))
    fn=next(d.glob("*.go"))
    emitted=dest/"src/ported"/fn.with_suffix(".rs").name
    demand(emitted.exists() and b"::go_exec_replace::replace(" in emitted.read_bytes(),"not a real one-file translation")
    bins=[go]
    for profile in ("debug","release"):
        run(["cargo","build","--offline"]+(["--release"] if profile=="release" else []),cwd=dest,env=ne)
        path=OUT/(label+"-"+profile); shutil.copy2(OUT/"target"/profile/"go2rust-output",path);bins.append(path)
    return bins
probe_source=r'''
#define _POSIX_C_SOURCE 200809L
#include <stdio.h>
#include <stdlib.h>
#include <signal.h>
#include <string.h>
#include <unistd.h>
extern char **environ;
static void hx(const char *tag, const unsigned char *s, size_t n) {
    fputs(tag,stdout); putchar(':'); for(size_t i=0;i<n;i++)printf("%02x",s[i]);putchar('\n');
}
int main(int argc,char **argv) {
    printf("PID=%ld\n",(long)getpid());
    for(int j=0;j<argc;j++)hx("arg",(unsigned char*)argv[j],strlen(argv[j]));
    for(char **e=environ;*e;e++)hx("env",(unsigned char*)*e,strlen(*e));
    char buf[8192]; if(!getcwd(buf,sizeof(buf)))return 97;
    hx("cwd",(unsigned char*)buf,strlen(buf));
    ssize_t n=read(0,buf,sizeof(buf));if(n<0)return 98;hx("stdin",(unsigned char*)buf,n);
    const char* f=getenv("PROBE_FD");if(!f)return 96;
    n=read(atoi(f),buf,sizeof(buf));if(n<0)return 95;hx("fd",(unsigned char*)buf,n);
    struct sigaction sa; if(sigaction(SIGPIPE,NULL,&sa))return 94;
    printf("pipe_default:%d\n",sa.sa_handler==SIG_DFL);
    const unsigned char note[]={0x66,0x64,0x32,0xff,10};fwrite(note,1,sizeof(note),stderr);
    return 37;
}
'''
raw_launcher=r'''
#define _POSIX_C_SOURCE 200809L
#include <stdlib.h>
#include <unistd.h>
extern char **environ;
int main(int ac,char **av) {
    if(ac!=2)return 90;
    size_t n=0; while(environ[n])n++;
    char **v=calloc(n+5,sizeof *v); if(!v)return 91;
    for(size_t i=0;i<n;i++)v[i]=environ[i];
    v[n++]="DUP=first";v[n++]="DUP=second";v[n++]="raw-without-equals";v[n++]="";
    char *a[]={av[1],NULL}; execve(av[1],a,v);return 92;
}
'''
def cbuild(name,text):
    src=OUT/(name+".c");src.write_text(text)
    run(["cc","-O2","-std=c11","-Wall","-Werror","-o",OUT/name,src]);return OUT/name
probe=cbuild("trusted-test-image",probe_source)
launcher=cbuild("trusted-env-wrapper",raw_launcher)
cwd=OUT/"cwd";cwd.mkdir()
for n in ("probe-bin","coreutils-bin","directory","not-executable","invalid","empty-bin"):
    (OUT/n).mkdir()
# All destinations are known local programs or inert data owned by this verifier.
ls=Path("/usr/bin/ls")
ls_hash=sha(ls.read_bytes());note("GNU ls /usr/bin/ls sha256="+ls_hash)
demand(ls_hash=="833d6f9cf3ede2225d80eaa159ef78a141c92842a691179aec37d182cc808a5c","unrecognized coreutils executable; verify/pin your host explicitly")
(OUT/"coreutils-bin"/"ls").symlink_to(ls)
for n in ("ls","probe-tool"):
    (OUT/"probe-bin"/n).symlink_to(probe)
    (OUT/"directory"/n).mkdir()
    (OUT/"not-executable"/n).write_bytes(b"fixture: unread as a command\n")
    (OUT/"not-executable"/n).chmod(0o600)
    (OUT/"invalid"/n).write_bytes(b"\x7fELF\0"); (OUT/"invalid"/n).chmod(0o700)
    (cwd/n).symlink_to(probe)
(cwd/"regular").write_bytes(b"x")
(cwd/".hidden").write_bytes(b"y")
(OUT/"inheritable").write_bytes(b"extra\x00descriptor\xfe")
batches=[]
def row(label,bins,path,outcome,arg0=b"ls",raw=False,override=None):
    with (OUT/"inheritable").open("rb") as fd:
        env={b"GOTRACEBACK":b"none",b"LANG":b"C",b"LC_ALL":b"C",b"TZ":b"UTC",b"RAW":b"\xfe\x80",b"PROBE_FD":str(fd.fileno()).encode()}
        if path is not None:env[b"PATH"]=os.fsencode(path)
        if override is not None:env[b"GODEBUG"]=override
        observed=[]
        for binary in bins:
            fd.seek(0)
            p=sp.Popen([launcher,binary] if raw else [binary],cwd=cwd,env=env,
                       stdin=sp.PIPE,stdout=sp.PIPE,stderr=sp.PIPE,pass_fds=[fd.fileno()])
            try:stdout,stderr=p.communicate(b"binary\0stdin\xff",timeout=6)
            except sp.TimeoutExpired:
                p.kill();p.communicate();raise
            if outcome=="probe":
                first,rest=stdout.split(b"\n",1)
                demand(first==f"PID={p.pid}".encode(),(label,"different PID",first,p.pid))
                stdout=b"PID=<launch-pid>\n"+rest
                demand(p.returncode==37 and stderr==b"fd2\xff\n",(label,"did not exec fixture",p.returncode,stderr))
                for fragment in (b"arg:"+arg0.hex().encode()+b"\n",
                                 b"stdin:"+b"binary\0stdin\xff".hex().encode(),
                                 b"fd:"+b"extra\x00descriptor\xfe".hex().encode(),b"pipe_default:1"):
                    demand(fragment in stdout,(label,"missing",fragment,stdout))
                if raw:
                    demand(b"env:"+b"DUP=first".hex().encode() in stdout and b"DUP=second".hex().encode() not in stdout
                           and b"env:"+b"raw-without-equals".hex().encode() in stdout,(label,"environ shape"))
            elif outcome=="ls":
                demand(p.returncode==0 and stderr==b"" and b".hidden" in stdout and b"regular" in stdout,(label,"unexpected ls output",stdout,stderr))
            elif outcome=="unsupported":
                demand(p.returncode==125 and stdout==b"" and b"unsupported process-replacement profile" in stderr,(label,stdout,stderr,p.returncode))
            else:
                demand(p.returncode==2 and stdout==b"" and outcome in stderr,(label,stderr,p.returncode))
            observed.append((p.returncode,stdout,stderr))
        demand(all(t==observed[0] for t in observed),(label,"parity mismatch",observed))
        batches.append((label,outcome if isinstance(outcome,str) else outcome.decode(),len(bins)))
        note(label+": "+("Go/Rust debug/release agree" if len(bins)==3 else "both Rust profiles refuse"))
main_bins=builds(original,"original")
row("GNU ls, private fixed cwd",main_bins,OUT/"coreutils-bin","ls")
row("same PID/argv/env/cwd/stdin/extra descriptor/stderr/status",main_bins,OUT/"probe-bin","probe")
row("PATH skips directory and nonexecutable; duplicate/raw env",main_bins,":".join(str(OUT/x) for x in ("directory","not-executable","probe-bin")),"probe",raw=True)
row("lexical PATH cleanup",main_bins,str(OUT/"absent"/".."/"probe-bin"),"probe")
notfound=b"executable file not found in $PATH"
relative=b"cannot run executable found relative to current directory"
for label,v in (("PATH unset",None),("PATH empty",""),("lookup miss",OUT/"empty-bin"),("non-executable only",OUT/"not-executable")):row(label,main_bins,v,notfound)
for label,v in (("relative first",".:"+str(OUT/"probe-bin")),("empty PATH component",":"+str(OUT/"probe-bin"))):row(label,main_bins,v,relative)
row("invalid ELF returns ENOEXEC",main_bins,OUT/"invalid",b"exec format error")
row("unsupported runtime execerrdot override",main_bins[1:],OUT/"probe-bin","unsupported",override=b"execerrdot=1")
alias=source_dir("alias",simple)
alias_bins=builds(alias,"alias")
row("renamed imports, reordered declarations, distinct argv0, arbitrary Go bytes",alias_bins,OUT/"probe-bin","probe",arg0=b"my argv[0]",raw=True)
nul=source_dir("nul",simple.replace(b'"raw\\xff"',b'"raw\\x00"'))
row("NUL in argv returns EINVAL",builds(nul,"nul"),OUT/"probe-bin",b"invalid argument")
# The existing readable CLI intentionally excludes imported process adapters.
dest=OUT/"readable-refusal"
r=translate(NEW,alias,dest,("--rust-layout","readable"))
demand(r.returncode and not dest.exists() and b"rust-layout" in r.stdout+r.stderr,"readable profile unexpectedly widened")
negative={
 "dynamic-args":simple.replace(b'"my argv[0]"',b'envpkg.Getenv("NAME")'),
 "dynamic-search":simple.replace(b'"probe"+"-tool"',b'envpkg.Getenv("NAME")'),
 "direct-path":simple.replace(b'"probe"+"-tool"',b'"./probe-tool"'),
 "swapped-values":simple.replace(b'sc.Exec(path, values, environ)',b'sc.Exec(path, environ, values)'),
 "partial-errors":simple.replace(b'if failed != nil { panic(failed) }',b'if failed != nil { return }'),
 "keyed-args":simple.replace(b'[]string{"my argv[0]"',b'[]string{1:"my argv[0]"'),
 "extra-effect":simple.replace(b'    failed :=',b'    println("not in this lowering")\n    failed :='),
}
for label,data in negative.items():
    bad=source_dir("neg-"+label,data);run(["go","test","-buildvcs=false","."],cwd=bad)
    out=OUT/("out-"+label); r=translate(NEW,bad,out)
    demand(r.returncode!=0 and not out.exists() and b"unsupported" in r.stderr+r.stdout,(label,r.stdout,r.stderr))
bad=source_dir("module-override",simple,mod=module+b"\ngodebug execerrdot=1\n")
out=OUT/"out-module-override";r=translate(NEW,bad,out)
demand(r.returncode and not out.exists(),("godebug not refused",r.stderr))
note(f"{len(batches)-1} matched runtime cases x2 Rust profiles; 1 Rust-only runtime-profile refusal x2; {len(negative)+2} compile refusals; no Go in native build or execution PATH.")
(OUT/"observations.json").write_text(json.dumps({"upstream":sha(source),"before":sha(OLD.read_bytes()),"after":sha(NEW.read_bytes()),"ls_sha256":ls_hash,"cases":batches,"compile_refusals":list(negative)+["module-override","readable-layout"]},indent=2)+"\n")
