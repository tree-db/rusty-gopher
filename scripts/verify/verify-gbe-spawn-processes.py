#!/usr/bin/env python3
"""Closed child/pipes replay; runs no Bash, networks or arbitrary programs."""
import ctypes
import hashlib
import json
import os
from pathlib import Path
import re
import resource
import shutil
import signal
import subprocess as sp
import sys
import time

if len(sys.argv) != 5:
    sys.exit("scripts/verify/verify-gbe-spawn-processes.py OLD NEW PINNED_GOBYEXAMPLE FRESH")
OLD, NEW, UPSTREAM, OUT = map(lambda s: Path(s).resolve(), sys.argv[1:])
OUT.mkdir(mode=0o700, parents=True)
def run(args,cwd=None,env=None):
    p=sp.run(list(map(str,args)),cwd=cwd,env=env,capture_output=True,timeout=45)
    if p.returncode: raise RuntimeError((args,p.returncode,p.stdout[-2000:],p.stderr[-2000:]))
    return p.stdout
def check(b,msg):
    if not b: raise RuntimeError(msg)
def sha(f):
    return hashlib.sha256(f.read_bytes()).hexdigest()
def say(*a): print(*a,flush=True)
lesson=UPSTREAM/"examples/spawning-processes/spawning-processes.go"
pin="928e2a97150e9dfbcad8d906eaa02db655ff25b9a66b1f187e56ea8979da4c67"
check(sha(lesson)==pin,"wrong upstream Go file")
check(run(["git","-C",UPSTREAM,"rev-parse","HEAD"]).strip()==b"0383d41ee84bd75e07cd5603944af1613477f421","wrong upstream pin")
check(b"go1.26.3 linux/amd64" in run(["go","version"]),"wrong Go")
check(b"rustc 1.93.1 " in run(["rustc","-V"]),"wrong Rust")
check(signal.getsignal(signal.SIGPIPE)==signal.SIG_IGN,"Python must ignore SIGPIPE for the inherited-ignore fixture")
native=OUT/"native-tools";native.mkdir()
for tool in ("cargo","rustc","rustdoc","cc","gcc","as","ld","ar"):
    p=shutil.which(tool)
    if p: (native/tool).symlink_to(p)
env={**os.environ,"PATH":str(native),"CARGO_HOME":str(OUT/"home"),"CARGO_TARGET_DIR":str(OUT/"target"),"CARGO_NET_OFFLINE":"true","CARGO_INCREMENTAL":"0","CARGO_PROFILE_DEV_DEBUG":"0"}
check(shutil.which("go",path=str(native)) is None,"Go leaked into native tool path")
def create(name,source):
    d=OUT/("source-"+name);d.mkdir()
    (d/(name+".go")).write_bytes(source)
    (d/"go.mod").write_text(f"module example.invalid/{name}\n\ngo 1.26.3\n")
    return d
def translate(c,d,dest):
    return sp.run([c,"translate","--source",d,"--package",".","--tests","omit","--postprocess","none","--out",dest],capture_output=True,timeout=45)
main=create("spawning-processes",lesson.read_bytes())
baseline=translate(OLD,main,OUT/"baseline")
check(baseline.returncode and not (OUT/"baseline").exists() and b"unsupported" in baseline.stdout+baseline.stderr,"baseline did not refuse")
say("Baseline:",baseline.stderr.decode().strip())
def build(d,name):
    go=OUT/(name+"-go")
    run(["go","build","-buildvcs=false","-o",go,"."],cwd=d)
    dest=OUT/("generated-"+name)
    p=translate(NEW,d,dest)
    check(p.returncode==0,(name,p.stdout,p.stderr))
    manifest=json.loads((dest/"go2rust-manifest.json").read_text())["files"]
    src=next(d.glob("*.go"))
    check(len(manifest)==1 and manifest[0]["go"]==src.name and manifest[0]["sha256"]==sha(src),"one-to-one manifest")
    check(b"go_spawn_processes::CheckedCommand::new" in (dest/manifest[0]["rust"]).read_bytes(),"wrong lowering")
    binaries=[go]
    for prof in ("debug","release"):
        run(["cargo","build","--offline"]+(["--release"] if prof=="release" else []),cwd=dest,env=env)
        bin=OUT/(name+"-"+prof);shutil.copyfile(OUT/"target"/prof/"go2rust-output",bin);bin.chmod(0o700);binaries.append(bin)
    return binaries
child=r'''
#define _POSIX_C_SOURCE 200809L
#include <errno.h>
#include <stdio.h>
#include <stdlib.h>
#include <signal.h>
#include <string.h>
#include <sys/stat.h>
#include <time.h>
#include <unistd.h>
extern char **environ;

static void hx(int fd,const char *tag, const unsigned char *s, size_t n) {
    dprintf(fd,"%s:",tag);for(size_t i=0;i<n;i++)dprintf(fd,"%02x",s[i]);dprintf(fd,"\n");
}
static int record_parent_peak(void) {
    char path[128];snprintf(path,sizeof(path),"/proc/%ld/status",(long)getppid());
    FILE *status=fopen(path,"r");if(!status)return 102;
    char line[256];long hwm=-1;
    while(fgets(line,sizeof(line),status))if(sscanf(line,"VmHWM: %ld kB",&hwm)==1)break;
    fclose(status);if(hwm<0)return 103;
    dprintf(atoi(getenv("TRACE_FD")),"parent_peak_kib=%ld\n",hwm);
    return 0;
}
static int mark(int ac,char **av, int stdout_pipe, int stderr_pipe, int stdin_pipe){
    const char *s=getenv("TRACE_FD");if(!s)return 94;
    int fd=atoi(s);
    dprintf(fd,"child=%ld parent=%ld\n",(long)getpid(),(long)getppid());
    for(int i=0;i<ac;i++)hx(fd,"arg",(unsigned char*)av[i],strlen(av[i]));
    for(char **e=environ;*e;e++)hx(fd,"env",(unsigned char*)*e,strlen(*e));
    char where[8192];if(!getcwd(where,sizeof(where)))return 95;
    hx(fd,"cwd",(unsigned char*)where,strlen(where));
    struct sigaction sa;
    if(sigaction(SIGPIPE,NULL,&sa)||sa.sa_handler!=SIG_DFL)return 96;
    struct stat st;
    if(fstat(0,&st)||(stdin_pipe?!S_ISFIFO(st.st_mode):!S_ISCHR(st.st_mode)))return 97;
    if(fstat(1,&st)||(stdout_pipe?!S_ISFIFO(st.st_mode):!S_ISCHR(st.st_mode)))return 98;
    if(fstat(2,&st)||(stderr_pipe?!S_ISFIFO(st.st_mode):!S_ISCHR(st.st_mode)))return 99;
    return 0;
}
int main(int ac,char **av) {
    if(!strcmp(av[0],"grep")){
        int x=mark(ac,av,1,0,1);if(x)return x;
        char input[256];size_t n=fread(input,1,sizeof(input),stdin);
        const char want[]="hello grep\ngoodbye grep";
        if(ac!=2||strcmp(av[1],"hello")||n!=sizeof(want)-1||memcmp(input,want,n))return 90;
        fputs("hello grep\n",stdout);return 0;
    }
    int x=mark(ac,av,1,1,0);if(x)return x;
    if(!strcmp(av[0],"date")){
        if(ac==1){const unsigned char b[]={'d','a','t','e',' ',0xff,'\n'};fwrite(b,1,sizeof(b),stdout);return 0;}
        if(ac!=2||strcmp(av[1],"-x"))return 91;
        // Fill both streams enough to require real concurrent draining.
        if(getenv("LARGE_STDERR")){
            char block[8192];memset(block,'!',sizeof(block));
            for(int i=0;i<8192;i++)if(fwrite(block,1,sizeof(block),stderr)!=sizeof(block))return 101;
            // Read only the live launcher (our parent), after 64 MiB has
            // passed through its stderr pipe. A collecting parent cannot
            // hide its peak by freeing the accumulation on command return.
            int r=record_parent_peak();if(r)return r;
        }else{
            for(int i=0;i<163840;i++)fputc('!',stderr);
        }
        for(int i=0;i<163840;i++)fputc('?',stdout);
        return 23;
    }
    if(!strcmp(av[0],"bash")){
        if(ac!=3||strcmp(av[1],"-c")||strcmp(av[2],"ls -a -l -h"))return 92;
        // This binary only records argv; never parse or run the string.
        fputs("literal shell argument delivered, not evaluated\n",stdout);return 0;
    }
    if(!strcmp(av[0],"reap-probe")){
        if(ac!=1)return 104;
        pid_t direct=getpid(),helper=fork();
        if(helper<0)return 105;
        if(helper>0){
            dprintf(atoi(getenv("TRACE_FD")),"descendant=%ld\n",(long)helper);
            _exit(0);
        }
        // This fixture owns both processes and knows the direct child's PID.
        // It never asks another process to execute or receives commands.
        char path[64];snprintf(path,sizeof(path),"/proc/%ld/stat",(long)direct);
        struct timespec step={0,10000000};
        for(int i=0;i<250;i++){
            if(access(path,F_OK)==-1&&errno==ENOENT){
                const char msg[]="stdout after direct child reap";
                if(write(1,msg,sizeof(msg)-1)!=(ssize_t)sizeof(msg)-1)_exit(107);
                _exit(0);
            }
            nanosleep(&step,NULL);
        }
        _exit(106);
    }
    if(!strcmp(av[0],"probe")){
        if(ac!=2||memcmp(av[1],"byte\xff",6)!=0)return 93;
        fwrite("probe\0\xff",1,7,stdout);return 18;
    }
    if(!strcmp(av[0],"after-closed-stdout")){ return ac==1?0:111; }
    if(!strcmp(av[0],"rss-probe")){
        if(ac!=2)return 112;
        if(!strcmp(av[1],"large")){
            char block[8192];memset(block,'L',sizeof(block));
            for(int i=0;i<1024;i++)if(fwrite(block,1,sizeof(block),stdout)!=sizeof(block))return 113;
            return 0;
        }
        if(!strcmp(av[1],"initial")){fputs("before",stdout);return 0;}
        if(!strcmp(av[1],"final")){
            int r=record_parent_peak();if(r)return r;
            fputs("after",stdout);return 0;
        }
        return 114;
    }
    return 100;
}
'''
c=OUT/"trusted-child.c";c.write_text(child)
exe=OUT/"trusted-child";run(["cc","-O2","-Wall","-Werror","-std=c11","-o",exe,c])
for d in ("tools","system-grep","tools-no-grep","probe-dir","invalid","empty","cwd","not-exec"):
    (OUT/d).mkdir()
for d,names in (("tools",("date","grep","bash")),("tools-no-grep",("date","bash")),("cwd",("date",)),("system-grep",("date","bash")),("probe-dir",("probe","reap-probe","after-closed-stdout","rss-probe"))):
    for name in names: (OUT/d/name).symlink_to(exe)
grep=Path("/usr/bin/grep")
grep_sha=sha(grep)
# Pin the system executable rather than resolving a role through ambient PATH.
check(grep_sha=="bd6686bf7a650a9717fd7e73fdb07dc63b70547a1da41bce093c56df937a66eb","unrecognized /usr/bin/grep; verify the host pin")
(OUT/"system-grep"/"grep").symlink_to(grep)
(OUT/"invalid"/"date").write_bytes(b"\x7fELF\x00")
(OUT/"invalid"/"date").chmod(0o700)
(OUT/"not-exec"/"date").write_bytes(b"inert bytes\n")
(OUT/"not-exec"/"date").chmod(0o600)
rows=[]
def limit_descriptors(limit):
    return lambda: resource.setrlimit(resource.RLIMIT_NOFILE,(limit,limit))

def paired(label,bins,path,want,err=b"",status=0,children=0,stderr_bound=False,descendants=0,
           stdout_bound=False,closed_stdout=False,inherited_ignore=False,fd_limit=None,go_nil_addr=None):
    observations=[]
    peaks=[]
    for i,cmd in enumerate(bins):
        trace=OUT/("trace-"+label+"-"+str(i))
        with trace.open("w+b") as fd:
            env={b"PATH":os.fsencode(path),b"LC_ALL":b"C",b"LANG":b"C",b"TZ":b"UTC",b"GOTRACEBACK":b"none",
                 b"TRACE_FD":str(fd.fileno()).encode(),b"RAW":b"\xfe\xff"}
            if stderr_bound:env[b"LARGE_STDERR"]=b"1"
            w=sp.PIPE
            if closed_stdout:
                r,w=os.pipe()
                os.close(r)
            try:
                # The verifier is single-threaded. Only the isolated test
                # child's limit is lowered, never this process or its host.
                p=sp.Popen([cmd],cwd=OUT/"cwd",env=env,pass_fds=[fd.fileno()],start_new_session=True,
                           stdout=w,stderr=sp.PIPE,stdin=sp.DEVNULL,restore_signals=not inherited_ignore,
                           preexec_fn=limit_descriptors(fd_limit) if fd_limit is not None else None)
            finally:
                if closed_stdout:os.close(w)
            try:o,e=p.communicate(timeout=15 if stdout_bound else 8)
            except sp.TimeoutExpired:
                os.killpg(p.pid,signal.SIGKILL);p.communicate();raise
            if closed_stdout:o=b""
            fd.seek(0);raw=fd.read().splitlines()
        pp=[]
        peak=None
        helpers=[]
        for line in raw:
            if line.startswith(b"descendant="):
                helpers.append(int(line.removeprefix(b"descendant=")))
            elif line.startswith(b"parent_peak_kib="):
                check(peak is None,(label,"duplicate peak record"))
                peak=int(line.removeprefix(b"parent_peak_kib="))
            elif line.startswith(b"child="):
                a,b=line.split()
                check(b==f"parent={p.pid}".encode() and a!=f"child={p.pid}".encode(),(label,"spawn parent/child identity",line))
                pp.append(b"distinct child of this program")
            else: pp.append(line)
        check(pp.count(b"distinct child of this program")==children,(label,"child count",raw))
        check(len(helpers)==descendants and all(h>1 and h!=p.pid for h in helpers),(label,"fixture descendants",helpers))
        for h in helpers:
            # The verifier alone is a subreaper around this witness. Wait
            # only for the helper named by the trusted fixture on its trace FD.
            deadline=time.monotonic()+2
            while True:
                pid,code=os.waitpid(h,os.WNOHANG)
                if pid:
                    check(os.WIFEXITED(code) and os.WEXITSTATUS(code)==0,
                          (label,"trusted descendant did not observe prompt direct-child reaping",os.waitstatus_to_exitcode(code)))
                    break
                check(time.monotonic()<deadline,(label,"trusted descendant did not exit"))
                time.sleep(.01)
        if stderr_bound or stdout_bound:
            cap=96 if stdout_bound else 32
            check(peak is not None and 0<peak<cap*1024,(label,f"accumulation exceeded {cap} MiB RSS",peak))
            peaks.append(peak)
        else:
            check(peak is None,(label,"unexpected RSS probe"))
        if go_nil_addr is not None and i==0:
            # Go reports the instruction pointer from an actual nil dispatch.
            # Rust intentionally emits the stable panic without faking a
            # machine fault. Nothing else about the transcript is ignored.
            fault=rb"\[signal SIGSEGV: segmentation violation code=0x1 addr="+go_nil_addr+rb" pc=0x[0-9a-f]+\]\n"
            check(e.startswith(err) and re.fullmatch(fault,e[len(err):]),(label,"Go nil fault record",e))
            e=err
        check((o,e,p.returncode)==(want,err,status),(label,i,(o,e,p.returncode),(want,err,status)))
        observations.append((o,e,p.returncode,pp))
    check(observations[0]==observations[1]==observations[2],(label,"parity",observations))
    row={"case":label,"matched_rust_profiles":2,"checked_children":children,"stdout_sha256":hashlib.sha256(want).hexdigest(),"exit":status}
    if descendants:row["checked_descendants_reaped_by_verifier"]=descendants
    if go_nil_addr is not None:row["validated_go_only_fault_address_and_pc"]=True
    if stderr_bound or stdout_bound:
        row["parent_peak_kib_go_rust_debug_rust_release"]=peaks
        probe="24 superseded 8 MiB stdout results" if stdout_bound else "64 MiB stderr sender"
        say(probe+"; parent peak KiB Go/Rust debug/Rust release:",*peaks)
    rows.append(row)
    say(label+": Go=Rust debug/release; checked children:",children)
bins=build(main,"original")
for profile in ("debug", "release"):
    flags=["--release"] if profile=="release" else []
    result=run(["cargo","test","--offline","--locked",*flags,"--","go_spawn_processes::output_failure_tests"],
               cwd=OUT/"generated-original",env=env)
    check(b"3 passed; 0 failed" in result,("synthetic wait/copy outcomes",profile,result))
    say("wait/copy precedence: 3 "+profile+" unit tests passed without launching a child")
first=b"> date\ndate \xff\n\ncommand exit rc = 23\n> grep hello\n"
last=b"> ls -a -l -h\nliteral shell argument delivered, not evaluated\n\n"
paired("original-controlled-tools",bins,OUT/"tools",first+b"hello grep\n\n"+last,children=4)
paired("bounded-stderr",bins,OUT/"tools",first+b"hello grep\n\n"+last,children=4,stderr_bound=True)
paired("real-gnu-grep",bins,OUT/"system-grep",first+b"hello grep\n\n"+last,children=3)
paired("ignored-unstarted-pipe",bins,OUT/"tools-no-grep",first+b"\n"+last,children=3)
paired("PATH-noexec-then-good",bins,str(OUT/"not-exec")+":"+str(OUT/"tools"),first+b"hello grep\n\n"+last,children=4)
paired("PATH-miss",bins,OUT/"empty",b"",b'panic: exec: "date": executable file not found in $PATH\n',2)
paired("PATH-relative",bins,".:"+str(OUT/"tools"),b"",b'panic: exec: "date": cannot run executable found relative to current directory\n',2)
paired("no-implicit-shell-on-ENOEXEC",bins,OUT/"invalid",b"",b"panic: fork/exec "+os.fsencode(OUT/"invalid"/"date")+b": exec format error\n",2)
other=r'''package main
import (fail "errors"; display "fmt"; processes "os/exec")
func main(){
  out, outcome:=processes.Command("probe","byte\xff").Output()
  if outcome!=nil {
    if issue, right := fail.AsType[*processes.ExitError](outcome);right {
       code:=issue.ExitCode()
       display.Println("native",code,string(out))
    } else {panic(outcome)}
  }
  _, check:=processes.Command("never-present").Output()
  if nil!=check {
    if missing, right := fail.AsType[*processes.Error](check);right {
        display.Println("lookup",missing)
    } else {panic(check)}
  }
}
'''.encode()
other_rust=build(create("other",other),"other")
paired("typed-aliased-lookups-and-child-error",other_rust,OUT/"probe-dir",b'native 18 probe\x00\xff\nlookup exec: "never-present": executable file not found in $PATH\n',children=1)
reap_source=b"""package main
import ("os/exec"; "fmt")
func main() {
  output, err := exec.Command("reap-probe").Output()
  if err != nil { panic(err) }
  fmt.Println(string(output))
}
"""
reapers=build(create("direct-child-reaping",reap_source),"direct-child-reaping")
prctl=ctypes.CDLL(None,use_errno=True).prctl
prctl.argtypes=(ctypes.c_int,ctypes.c_ulong,ctypes.c_ulong,ctypes.c_ulong,ctypes.c_ulong)
def subreaper(enabled):
    check(prctl(36,enabled,0,0,0)==0,("PR_SET_CHILD_SUBREAPER",ctypes.get_errno()))
subreaper(1)
try:
    paired("reap-before-descendant-EOF",reapers,OUT/"probe-dir",b"stdout after direct child reap\n",children=1,descendants=1)
finally:
    subreaper(0)

closed_source=b"""package main
import ("os/exec"; "fmt")
func main() {
  fmt.Println("reader is closed")
  _, err := exec.Command("after-closed-stdout").Output()
  if err != nil { panic(err) }
}
"""
closed=build(create("closed-stdout",closed_source),"closed-stdout")
paired("closed-stdout-default-SIGPIPE",closed,OUT/"probe-dir",b"",status=-signal.SIGPIPE,closed_stdout=True)
paired("closed-stdout-inherited-SIGPIPE-ignore",closed,OUT/"probe-dir",b"",status=-signal.SIGPIPE,
       closed_stdout=True,inherited_ignore=True)
paired("child-default-after-inherited-SIGPIPE-ignore",closed,OUT/"probe-dir",b"reader is closed\n",children=1,
       inherited_ignore=True)

reassigned=[
  b'package main\nimport ("os/exec"; "fmt")\nfunc main(){',
  b'out, err := exec.Command("rss-probe", "initial").Output()',
  b'if err != nil { panic(err) }',
  b'fmt.Println(string(out))',
]
for i in range(24):
    if i==12:
        reassigned+= [b'out, err2 := exec.Command("rss-probe", "large").Output()',b'if err2 != nil { panic(err2) }']
    else:
        reassigned+= [b'out, _ = exec.Command("rss-probe", "large").Output()']
reassigned += [b'out, err = exec.Command("rss-probe", "final").Output()',
               b'if err != nil { panic(err) }',b'fmt.Println(string(out))',b'}']
reassignment=build(create("reassigned-stdout",b"\n".join(reassigned)+b"\n"),"reassigned-stdout")
paired("reassigned-stdout-memory",reassignment,OUT/"probe-dir",b"before\nafter\n",children=26,stdout_bound=True)

explicit=br"""package main
import ("os/exec"; "fmt"; "io")
func main(){
  c:=exec.Command("grep", "hello")
  in, _ := c.StdinPipe()
  out, _ := c.StdoutPipe()
  c.Start()
  in.Write([]byte("hello grep\ngoodbye grep"))
  in.Close()
  data, _ := io.ReadAll(out)
  c.Wait()
  fmt.Println(string(data))
}
"""
reverse=explicit.replace(b'in, _ := c.StdinPipe()\n  out, _ := c.StdoutPipe()',
                         b'out, _ := c.StdoutPipe()\n  in, _ := c.StdinPipe()')
check(explicit!=reverse,"the pipe allocation order must actually change")
pipe_in=build(create("stdin-pipe-first",explicit),"stdin-pipe-first")
pipe_out=build(create("stdout-pipe-first",reverse),"stdout-pipe-first")
nil_pipe_message=b"panic: runtime error: invalid memory address or nil pointer dereference\n"
paired("both-pipes-before-start-failure",pipe_in,OUT/"empty",b"\n")
paired("failed-stdout-pipe-is-nil",pipe_in,OUT/"tools",b"",err=nil_pipe_message,status=2,
       fd_limit=8,go_nil_addr=b"0x18")
paired("failed-stdin-pipe-is-nil",pipe_out,OUT/"tools",b"",err=nil_pipe_message,status=2,
       fd_limit=8,go_nil_addr=b"0x20")
paired("allocated-pipes-but-resource-limited-start",pipe_in,OUT/"tools",b"\n",fd_limit=10)
paired("stdout-then-stdin-pipe",pipe_out,OUT/"tools",b"hello grep\n\n",children=1)

descriptor_refusal=b"unsupported process-spawn profile: insufficient Go pipe-poller descriptor headroom\n"
for cmd in pipe_in[1:]:
    with (OUT/"trace-too-little-poller-headroom").open("w+b") as fd:
        env={"PATH":str(OUT/"tools"),"TRACE_FD":str(fd.fileno())}
        r=sp.run([cmd],cwd=OUT/"cwd",env=env,pass_fds=[fd.fileno()],preexec_fn=limit_descriptors(7),
                 stdin=sp.DEVNULL,capture_output=True,timeout=8)
        fd.seek(0)
        check((r.stdout,r.stderr,r.returncode,fd.read())==(b"",descriptor_refusal,125,b""),
              ("unsupported descriptor profile must not continue",r.args,r.stdout,r.stderr,r.returncode))
say("descriptor headroom 7: explicit Rust-only profile refusal x2, no child")

refusals={
 "nonconstant-command":lesson.read_bytes().replace(b'exec.Command("date")',b'exec.Command(fmt.Sprint("date"))',1),
 "argument-splat":lesson.read_bytes().replace(b'exec.Command("date", "-x")',b'exec.Command("date", []string{"-x"}...)',1),
 "wait-before-drain":lesson.read_bytes().replace(b'grepBytes, _ := io.ReadAll(grepOut)\n\tgrepCmd.Wait()',b'grepCmd.Wait()\n\tgrepBytes, _ := io.ReadAll(grepOut)'),
 "changed-pipe-data":lesson.read_bytes().replace(b'grepIn.Write([]byte("hello grep\\ngoodbye grep"))',b'grepIn.Write([]byte(fmt.Sprint("hello grep\\ngoodbye grep")))'),
 "different-AsType":other.replace(b'fail.AsType[*processes.Error]',b'fail.AsType[error]'),
 "relative-program":other.replace(b'processes.Command("never-present")',b'processes.Command("./never-present")'),
 "stdout-buffer-escapes":b'package main\nimport ("os/exec";"fmt")\nfunc main(){out,_:=exec.Command("rss-probe").Output(); alias:=out; out,_=exec.Command("rss-probe").Output(); fmt.Println(string(out),string(alias))}\n',
}
for label,data in refusals.items():
    d=create("reject-"+label,data)
    run(["go","test","-buildvcs=false","-run","^$","."],cwd=d)
    dest=OUT/("refusal-"+label)
    r=translate(NEW,d,dest)
    check(r.returncode!=0 and not dest.exists() and b"unsupported" in r.stdout+r.stderr,(label,r.stdout,r.stderr))
say(f"{len(rows)} runtime cases x2 Go-free Rust profiles; {len(refusals)} Go-valid compile refusals; no shell run.")
(OUT/"observations.json").write_text(json.dumps({"before":sha(OLD),"after":sha(NEW),"upstream":pin,"gnu_grep_sha256":grep_sha,"cases":rows,"refusals":list(refusals),"output_failure_unit_tests_per_rust_profile":3,"rust_only_descriptor_profile_refusal":{"rlimit_nofile":7,"exit":125,"profiles":2,"children":0}},indent=2)+"\n")
